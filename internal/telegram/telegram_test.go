package telegram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendNow(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.URL.Path != "/botTOK/sendMessage" || r.Form.Get("chat_id") != "42" {
			http.Error(w, "no", 400)
			return
		}
		got = r.Form.Get("text")
	}))
	defer srv.Close()
	b := New("TOK", "42")
	b.base = srv.URL
	if err := b.SendNow(context.Background(), "✅ Daniela: Reformer"); err != nil || got != "WELLNESS: ✅ Daniela: Reformer" {
		t.Fatalf("invio: %v %q", err, got)
	}
	if New("", "42") != nil || New("TOK", "") != nil {
		t.Fatal("senza token o chat il bot deve essere nil")
	}
	var nilBot *Bot
	nilBot.Send("x", 0) // non deve andare in panic
}

func TestWithPrefix(t *testing.T) {
	t.Setenv("TELEGRAM_PREFIX", "WELLNESS:")
	if got := withPrefix("✅ Simone · prenotata"); got != "WELLNESS: ✅ Simone · prenotata" {
		t.Fatalf("prefisso mancante: %q", got)
	}
	if got := withPrefix("WELLNESS: già"); got != "WELLNESS: già" {
		t.Fatalf("prefisso doppio: %q", got)
	}
	t.Setenv("TELEGRAM_PREFIX", "")
	if got := withPrefix("testo"); got != "testo" {
		t.Fatalf("con prefisso vuoto il testo deve restare uguale: %q", got)
	}
}

// M3 (0.2.14): l'errore di rete di net/http contiene l'URL con il token; dopo Redact non più.
func TestRedactToken(t *testing.T) {
	b := New("123456:SEGRETO-di-prova", "42")
	b.base = "http://127.0.0.1:1" // porta chiusa: errore di rete vero
	err := b.SendNow(context.Background(), "ciao")
	if err == nil || strings.Contains(err.Error(), "SEGRETO-di-prova") {
		t.Fatalf("errore con il token: %v", err)
	}
	if !b.SelfTest() {
		t.Fatal("SelfTest fallito")
	}
}
