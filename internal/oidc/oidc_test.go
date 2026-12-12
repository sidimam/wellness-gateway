package oidc_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/oidc"
	"github.com/sidimam/wellness-gateway/internal/oidc/oidctest"
)

func TestNewNeedsAllValues(t *testing.T) {
	if oidc.New("https://id.example", "id", "") != nil || oidc.New("", "id", "s") != nil {
		t.Fatal("senza issuer o segreto Pocket ID va considerato spento")
	}
}

// Giro completo contro il fornitore finto: authorize → scambio col segreto e PKCE → verifica dell'ID token.
func TestFlow(t *testing.T) {
	f := oidctest.New()
	defer f.Close()
	p := oidc.New(f.URL, f.ClientID, f.Secret)
	ctx := context.Background()
	verifier := oidc.Random(32)
	auth, err := p.AuthCodeURL(ctx, "https://gw.example/auth/oidc/callback", "st", "nn", oidc.Challenge(verifier))
	if err != nil {
		t.Fatal(err)
	}
	cl := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cl.Get(auth)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	loc, _ := url.Parse(resp.Header.Get("Location"))
	if loc.Query().Get("state") != "st" || loc.Query().Get("code") == "" {
		t.Fatalf("ritorno inatteso: %s", loc)
	}
	// verificatore sbagliato: Pocket ID rifiuta
	if _, err := p.Exchange(ctx, loc.Query().Get("code"), "https://gw.example/auth/oidc/callback", "altro"); err == nil {
		t.Fatal("PKCE sbagliato accettato")
	}
	resp, _ = cl.Get(auth)
	resp.Body.Close()
	loc, _ = url.Parse(resp.Header.Get("Location"))
	raw, err := p.Exchange(ctx, loc.Query().Get("code"), "https://gw.example/auth/oidc/callback", verifier)
	if err != nil {
		t.Fatal(err)
	}
	c, err := p.Verify(ctx, raw, "nn")
	if err != nil || c.Sub != "sub-simone" {
		t.Fatalf("verifica: %+v %v", c, err)
	}
	if _, err := p.Verify(ctx, raw, "altro"); err == nil {
		t.Fatal("nonce diverso accettato")
	}
	// segreto sbagliato
	bad := oidc.New(f.URL, f.ClientID, "sbagliato")
	resp, _ = cl.Get(auth)
	resp.Body.Close()
	loc, _ = url.Parse(resp.Header.Get("Location"))
	if _, err := bad.Exchange(ctx, loc.Query().Get("code"), "https://gw.example/auth/oidc/callback", verifier); err == nil {
		t.Fatal("segreto sbagliato accettato")
	}
}

func TestVerifyRejects(t *testing.T) {
	f := oidctest.New()
	defer f.Close()
	p := oidc.New(f.URL, f.ClientID, f.Secret)
	ctx := context.Background()
	now := time.Now()
	base := func() map[string]any {
		return map[string]any{"iss": f.URL, "aud": f.ClientID, "sub": "s1", "nonce": "n", "exp": now.Add(time.Hour).Unix(), "iat": now.Unix()}
	}
	if _, err := p.Verify(ctx, f.Sign(base()), "n"); err != nil {
		t.Fatalf("token buono rifiutato: %v", err)
	}
	cases := map[string]func(map[string]any){
		"altro emittente":   func(c map[string]any) { c["iss"] = "https://altro.example" },
		"altra app":         func(c map[string]any) { c["aud"] = "altra-app" },
		"scaduto":           func(c map[string]any) { c["exp"] = now.Add(-2 * time.Minute).Unix() },
		"emesso nel futuro": func(c map[string]any) { c["iat"] = now.Add(time.Hour).Unix() },
		"senza sub":         func(c map[string]any) { delete(c, "sub") },
		"azp diverso":       func(c map[string]any) { c["aud"] = []string{f.ClientID, "x"}; c["azp"] = "x" },
	}
	for name, mod := range cases {
		c := base()
		mod(c)
		if _, err := p.Verify(ctx, f.Sign(c), "n"); err == nil {
			t.Errorf("%s: accettato", name)
		}
	}
	// aud come elenco con l'app: va bene
	c := base()
	c["aud"] = []string{"x", f.ClientID}
	if _, err := p.Verify(ctx, f.Sign(c), "n"); err != nil {
		t.Errorf("aud in elenco: %v", err)
	}
	// firma manomessa e alg none
	tok := f.Sign(base())
	parts := strings.Split(tok, ".")
	other := base()
	other["sub"] = "intruso"
	ob, _ := json.Marshal(other)
	if _, err := p.Verify(ctx, parts[0]+"."+base64.RawURLEncoding.EncodeToString(ob)+"."+parts[2], "n"); err == nil {
		t.Error("contenuto cambiato con la firma vecchia accettato")
	}
	none, _ := json.Marshal(map[string]string{"alg": "none", "kid": f.Kid})
	if _, err := p.Verify(ctx, base64.RawURLEncoding.EncodeToString(none)+"."+parts[1]+".", "n"); err == nil {
		t.Error("alg none accettato")
	}
	// chiave EC non pubblicata dal fornitore
	ek, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	eh, _ := json.Marshal(map[string]string{"alg": "ES256", "kid": "k1"})
	in := base64.RawURLEncoding.EncodeToString(eh) + "." + parts[1]
	sum := sha256.Sum256([]byte(in))
	r, s, _ := ecdsa.Sign(rand.Reader, ek, sum[:])
	sig := append(r.FillBytes(make([]byte, 32)), s.FillBytes(make([]byte, 32))...)
	if _, err := p.Verify(ctx, in+"."+base64.RawURLEncoding.EncodeToString(sig), "n"); err == nil {
		t.Error("ES256 con una chiave estranea accettato")
	}
}
