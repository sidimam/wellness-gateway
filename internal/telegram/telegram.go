// Package telegram invia i messaggi del gateway al bot Telegram di casa (solo invio: niente polling, il bot
// è letto da altri servizi).
package telegram

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Bot invia messaggi a una chat. Un Bot nil non fa nulla.
type Bot struct {
	token, chat string
	client      *http.Client
	base        string

	mu   sync.Mutex
	sent map[string]time.Time // testo → ultimo invio (niente doppioni ravvicinati)
}

// New restituisce nil se token o chat mancano.
func New(token, chat string) *Bot {
	token, chat = strings.TrimSpace(token), strings.TrimSpace(chat)
	if token == "" || chat == "" {
		return nil
	}
	return &Bot{token: token, chat: chat, client: &http.Client{Timeout: 15 * time.Second}, base: "https://api.telegram.org", sent: map[string]time.Time{}}
}

// Send invia il testo in background (3 tentativi). Lo stesso testo non viene ripetuto entro dedupe.
func (b *Bot) Send(text string, dedupe time.Duration) {
	if b == nil || strings.TrimSpace(text) == "" {
		return
	}
	b.mu.Lock()
	if last, ok := b.sent[text]; ok && dedupe > 0 && time.Since(last) < dedupe {
		b.mu.Unlock()
		return
	}
	b.sent[text] = time.Now()
	for k, t := range b.sent {
		if time.Since(t) > 24*time.Hour {
			delete(b.sent, k)
		}
	}
	b.mu.Unlock()
	go func() {
		for i := 0; i < 3; i++ {
			if err := b.SendNow(context.Background(), text); err == nil {
				return
			} else if i == 2 {
				log.Printf("telegram: invio fallito: %v", err)
			}
			time.Sleep(time.Duration(5*(i+1)) * time.Second)
		}
	}()
}

// Prefix apre ogni messaggio, così in chat si capisce chi scrive: in casa mandano messaggi anche Home Assistant, Unraid,
// Proxmox, Uptime Kuma e iCloud Control. Si cambia con TELEGRAM_PREFIX (vuota = nessun prefisso).
func Prefix() string {
	if v, ok := os.LookupEnv("TELEGRAM_PREFIX"); ok {
		return strings.TrimSpace(v)
	}
	return "WELLNESS:"
}

// withPrefix aggiunge il prefisso, una volta sola.
func withPrefix(text string) string {
	p := Prefix()
	if p == "" || strings.HasPrefix(text, p) {
		return text
	}
	return p + " " + text
}

// SendNow invia subito e restituisce l'errore.
func (b *Bot) SendNow(ctx context.Context, text string) error {
	if b == nil {
		return nil
	}
	form := url.Values{"chat_id": {b.chat}, "text": {withPrefix(text)}, "disable_web_page_preview": {"true"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.base+"/bot"+b.token+"/sendMessage", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := b.client.Do(req)
	if err != nil {
		return b.Redact(err)
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return &httpError{resp.StatusCode}
	}
	return nil
}

// Redact toglie il token del bot dal testo di un errore: l'errore di rete di Go contiene l'URL
// …/bot<token>/sendMessage, che finiva nel log del container e nella risposta all'amministratore (0.2.14, audit M3).
func (b *Bot) Redact(err error) error {
	if err == nil || b == nil || b.token == "" {
		return err
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		err = fmt.Errorf("telegram: %s: %v", ue.Op, ue.Err) // senza URL
	}
	if msg := err.Error(); strings.Contains(msg, b.token) {
		return errors.New(strings.ReplaceAll(msg, b.token, "<token>"))
	}
	return err
}

// SelfTest prova Redact con il token vero: un errore di rete come quello di net/http non deve più contenerlo.
func (b *Bot) SelfTest() bool {
	if b == nil || b.token == "" {
		return true
	}
	e := &url.Error{Op: "Post", URL: b.base + "/bot" + b.token + "/sendMessage", Err: errors.New("dial tcp: i/o timeout")}
	return !strings.Contains(b.Redact(e).Error(), b.token)
}

type httpError struct{ code int }

func (e *httpError) Error() string { return "telegram HTTP " + http.StatusText(e.code) }
