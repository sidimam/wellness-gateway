// Package oidctest è un Pocket ID finto per le prove: discovery, authorize, token (con controllo di segreto e
// PKCE) e JWKS con una chiave RSA generata al volo. Lo importano solo i test.
package oidctest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"time"
)

// Fake è il fornitore finto. Sub è l'utente che «entra» al prossimo authorize.
type Fake struct {
	*httptest.Server
	ClientID, Secret string
	Key              *rsa.PrivateKey
	Kid              string

	mu    sync.Mutex
	Sub   string
	codes map[string]grant
	// Redirects: indirizzi di ritorno registrati (vuoto = tutti)
	Redirects []string
}

type grant struct{ redirect, challenge, nonce, sub string }

// New avvia il fornitore finto.
func New() *Fake {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	f := &Fake{ClientID: "client-wg", Secret: "segreto-di-prova", Key: key, Kid: "k1", Sub: "sub-simone", codes: map[string]grant{}}
	mux := http.NewServeMux()
	f.Server = httptest.NewServer(mux)
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"issuer": f.URL, "authorization_endpoint": f.URL + "/authorize",
			"token_endpoint": f.URL + "/api/oidc/token", "jwks_uri": f.URL + "/.well-known/jwks.json"})
	})
	mux.HandleFunc("GET /.well-known/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{"kty": "RSA", "kid": f.Kid, "use": "sig", "alg": "RS256",
			"n": b64(f.Key.N.Bytes()), "e": b64(big.NewInt(int64(f.Key.E)).Bytes())}}})
	})
	mux.HandleFunc("GET /authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("client_id") != f.ClientID || q.Get("code_challenge_method") != "S256" || q.Get("response_type") != "code" {
			http.Error(w, "richiesta non valida", 400)
			return
		}
		if !f.allowed(q.Get("redirect_uri")) {
			http.Error(w, "redirect_uri non registrato", 400)
			return
		}
		code := Random()
		f.mu.Lock()
		f.codes[code] = grant{redirect: q.Get("redirect_uri"), challenge: q.Get("code_challenge"), nonce: q.Get("nonce"), sub: f.Sub}
		f.mu.Unlock()
		u, _ := url.Parse(q.Get("redirect_uri"))
		v := u.Query()
		v.Set("code", code)
		v.Set("state", q.Get("state"))
		u.RawQuery = v.Encode()
		http.Redirect(w, r, u.String(), http.StatusFound)
	})
	mux.HandleFunc("POST /api/oidc/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		fail := func(e string) { w.WriteHeader(400); _ = json.NewEncoder(w).Encode(map[string]string{"error": e}) }
		if r.Form.Get("client_id") != f.ClientID || r.Form.Get("client_secret") != f.Secret {
			fail("invalid_client")
			return
		}
		f.mu.Lock()
		g, ok := f.codes[r.Form.Get("code")]
		delete(f.codes, r.Form.Get("code"))
		f.mu.Unlock()
		h := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if !ok || g.redirect != r.Form.Get("redirect_uri") || b64(h[:]) != g.challenge {
			fail("invalid_grant")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at", "token_type": "Bearer",
			"id_token": f.Sign(map[string]any{"iss": f.URL, "aud": f.ClientID, "sub": g.sub, "nonce": g.nonce,
				"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(), "email": "utente@example.invalid"})})
	})
	return f
}

func (f *Fake) allowed(u string) bool {
	if len(f.Redirects) == 0 {
		return true
	}
	for _, r := range f.Redirects {
		if r == u {
			return true
		}
	}
	return false
}

// SetSub cambia l'utente che entra al prossimo authorize.
func (f *Fake) SetSub(sub string) { f.mu.Lock(); f.Sub = sub; f.mu.Unlock() }

// Sign firma un ID token RS256 con la chiave del fornitore finto.
func (f *Fake) Sign(claims map[string]any) string {
	h, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": f.Kid, "typ": "JWT"})
	c, _ := json.Marshal(claims)
	in := b64(h) + "." + b64(c)
	sum := sha256.Sum256([]byte(in))
	sig, err := rsa.SignPKCS1v15(rand.Reader, f.Key, crypto.SHA256, sum[:])
	if err != nil {
		panic(err)
	}
	return in + "." + b64(sig)
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// Random: 16 byte casuali in base64url.
func Random() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return b64(b)
}
