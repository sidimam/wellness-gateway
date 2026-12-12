// Package oidc è un client OpenID Connect minimo per Pocket ID, scritto con la sola libreria standard (nessun
// modulo nuovo): discovery, indirizzo di autorizzazione con PKCE S256, scambio del codice col segreto del client
// e verifica dell'ID token (firma RS256/ES256/EdDSA con le chiavi JWKS, iss, aud, exp, nonce).
package oidc

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Provider è il fornitore di identità (Pocket ID) visto dal gateway, che è un client confidenziale.
type Provider struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	HTTP         *http.Client
	Now          func() time.Time // per i test

	mu      sync.Mutex
	meta    *metadata
	metaAt  time.Time
	keys    map[string]crypto.PublicKey
	keysAt  time.Time
	keysTry time.Time
}

type metadata struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	JWKSURI               string `json:"jwks_uri"`
}

// Claims sono i campi dell'ID token che servono al gateway. Il collegamento agli utenti usa solo Sub.
type Claims struct {
	Sub               string `json:"sub"`
	Email             string `json:"email"`
	Name              string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
}

// New restituisce nil se manca uno dei tre valori: senza Pocket ID il gateway resta con utente e password.
func New(issuer, clientID, clientSecret string) *Provider {
	issuer = strings.TrimRight(strings.TrimSpace(issuer), "/")
	if issuer == "" || clientID == "" || clientSecret == "" {
		return nil
	}
	return &Provider{Issuer: issuer, ClientID: clientID, ClientSecret: clientSecret, HTTP: &http.Client{
		Timeout: 15 * time.Second,
		// niente redirect seguiti in silenzio verso altri host
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (p *Provider) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

func (p *Provider) getJSON(ctx context.Context, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := p.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: HTTP %d", u, resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

// discover legge (e tiene per un'ora) la configurazione del fornitore.
func (p *Provider) discover(ctx context.Context) (*metadata, error) {
	p.mu.Lock()
	if p.meta != nil && p.now().Sub(p.metaAt) < time.Hour {
		m := p.meta
		p.mu.Unlock()
		return m, nil
	}
	p.mu.Unlock()
	var m metadata
	if err := p.getJSON(ctx, p.Issuer+"/.well-known/openid-configuration", &m); err != nil {
		return nil, fmt.Errorf("configurazione di Pocket ID non leggibile: %w", err)
	}
	if strings.TrimRight(m.Issuer, "/") != p.Issuer || m.AuthorizationEndpoint == "" || m.TokenEndpoint == "" || m.JWKSURI == "" {
		return nil, errors.New("configurazione di Pocket ID incompleta o con un issuer diverso")
	}
	p.mu.Lock()
	p.meta, p.metaAt = &m, p.now()
	p.mu.Unlock()
	return &m, nil
}

// AuthCodeURL è l'indirizzo di Pocket ID a cui mandare il browser.
func (p *Provider) AuthCodeURL(ctx context.Context, redirectURI, state, nonce, challenge string) (string, error) {
	m, err := p.discover(ctx)
	if err != nil {
		return "", err
	}
	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {p.ClientID},
		"redirect_uri":          {redirectURI},
		"scope":                 {"openid profile email"},
		"state":                 {state},
		"nonce":                 {nonce},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
	}
	sep := "?"
	if strings.Contains(m.AuthorizationEndpoint, "?") {
		sep = "&"
	}
	return m.AuthorizationEndpoint + sep + q.Encode(), nil
}

// Exchange scambia il codice con i token e restituisce l'ID token grezzo. Il segreto va nel corpo
// (client_secret_post): Pocket ID legge l'header Basic solo se nel corpo non c'è client_id.
func (p *Provider) Exchange(ctx context.Context, code, redirectURI, verifier string) (string, error) {
	m, err := p.discover(ctx)
	if err != nil {
		return "", err
	}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"code_verifier": {verifier},
		"client_id":     {p.ClientID},
		"client_secret": {p.ClientSecret},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := p.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("Pocket ID non raggiungibile: %w", err)
	}
	defer resp.Body.Close()
	var out struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
		Desc    string `json:"error_description"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out)
	if resp.StatusCode != http.StatusOK || out.IDToken == "" {
		msg := out.Error
		if out.Desc != "" {
			msg += ": " + out.Desc
		}
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return "", fmt.Errorf("scambio del codice rifiutato da Pocket ID (%s)", msg)
	}
	return out.IDToken, nil
}

// Verify controlla firma e campi dell'ID token e restituisce i claims.
func (p *Provider) Verify(ctx context.Context, raw, nonce string) (*Claims, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return nil, errors.New("ID token non valido")
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := decodeSegment(parts[0], &hdr); err != nil {
		return nil, errors.New("intestazione dell'ID token non valida")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, errors.New("firma dell'ID token non valida")
	}
	key, err := p.key(ctx, hdr.Kid)
	if err != nil {
		return nil, err
	}
	if err := verifySig(hdr.Alg, key, []byte(parts[0]+"."+parts[1]), sig); err != nil {
		return nil, err
	}
	var c struct {
		Claims
		Iss   string          `json:"iss"`
		Aud   json.RawMessage `json:"aud"`
		Azp   string          `json:"azp"`
		Exp   float64         `json:"exp"`
		Iat   float64         `json:"iat"`
		Nonce string          `json:"nonce"`
	}
	if err := decodeSegment(parts[1], &c); err != nil {
		return nil, errors.New("contenuto dell'ID token non valido")
	}
	now := p.now()
	switch {
	case strings.TrimRight(c.Iss, "/") != p.Issuer:
		return nil, errors.New("ID token di un altro emittente")
	case !audienceHas(c.Aud, p.ClientID) || (c.Azp != "" && c.Azp != p.ClientID):
		return nil, errors.New("ID token destinato a un'altra applicazione")
	case c.Exp == 0 || now.After(time.Unix(int64(c.Exp), 0).Add(time.Minute)):
		return nil, errors.New("ID token scaduto")
	case c.Iat != 0 && time.Unix(int64(c.Iat), 0).After(now.Add(5*time.Minute)):
		return nil, errors.New("ID token emesso nel futuro")
	case nonce == "" || c.Nonce != nonce:
		return nil, errors.New("ID token con nonce diverso")
	case c.Sub == "":
		return nil, errors.New("ID token senza utente")
	}
	return &c.Claims, nil
}

func audienceHas(raw json.RawMessage, id string) bool {
	var one string
	if json.Unmarshal(raw, &one) == nil {
		return one == id
	}
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		for _, a := range many {
			if a == id {
				return true
			}
		}
	}
	return false
}

func decodeSegment(seg string, out any) error {
	b, err := base64.RawURLEncoding.DecodeString(seg)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func verifySig(alg string, key crypto.PublicKey, signed, sig []byte) error {
	bad := errors.New("firma dell'ID token non valida")
	switch alg {
	case "RS256":
		k, ok := key.(*rsa.PublicKey)
		if !ok {
			return bad
		}
		h := sha256.Sum256(signed)
		if rsa.VerifyPKCS1v15(k, crypto.SHA256, h[:], sig) != nil {
			return bad
		}
	case "ES256":
		k, ok := key.(*ecdsa.PublicKey)
		if !ok || len(sig) != 64 {
			return bad
		}
		h := sha256.Sum256(signed)
		r, s := new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])
		if !ecdsa.Verify(k, h[:], r, s) {
			return bad
		}
	case "EdDSA":
		k, ok := key.(ed25519.PublicKey)
		if !ok || !ed25519.Verify(k, signed, sig) {
			return bad
		}
	default: // "none", HS256 e qualunque altro: rifiutati
		return fmt.Errorf("algoritmo di firma %q non accettato", alg)
	}
	return nil
}

// key restituisce la chiave pubblica con quel kid, rileggendo le JWKS se manca (al più una volta al minuto).
func (p *Provider) key(ctx context.Context, kid string) (crypto.PublicKey, error) {
	p.mu.Lock()
	k, ok := p.lookup(kid)
	fresh := p.keys != nil && p.now().Sub(p.keysAt) < 12*time.Hour
	canRetry := p.now().Sub(p.keysTry) > time.Minute
	p.mu.Unlock()
	if ok && fresh {
		return k, nil
	}
	if !canRetry && p.keys != nil {
		if ok {
			return k, nil
		}
		return nil, errors.New("chiave dell'ID token sconosciuta")
	}
	m, err := p.discover(ctx)
	if err != nil {
		return nil, err
	}
	var set struct {
		Keys []jwk `json:"keys"`
	}
	p.mu.Lock()
	p.keysTry = p.now()
	p.mu.Unlock()
	if err := p.getJSON(ctx, m.JWKSURI, &set); err != nil {
		if ok {
			return k, nil
		}
		return nil, fmt.Errorf("chiavi di Pocket ID non leggibili: %w", err)
	}
	keys := map[string]crypto.PublicKey{}
	for _, j := range set.Keys {
		if j.Use != "" && j.Use != "sig" {
			continue
		}
		if pk, err := j.public(); err == nil {
			keys[j.Kid] = pk
		}
	}
	p.mu.Lock()
	p.keys, p.keysAt = keys, p.now()
	k, ok = p.lookup(kid)
	p.mu.Unlock()
	if !ok {
		return nil, errors.New("chiave dell'ID token sconosciuta")
	}
	return k, nil
}

// lookup: con kid vuoto vale solo se c'è un'unica chiave. Da chiamare con p.mu preso.
func (p *Provider) lookup(kid string) (crypto.PublicKey, bool) {
	if kid == "" {
		if len(p.keys) == 1 {
			for _, k := range p.keys {
				return k, true
			}
		}
		return nil, false
	}
	k, ok := p.keys[kid]
	return k, ok
}

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Crv string `json:"crv"`
	N   string `json:"n"`
	E   string `json:"e"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

func (j jwk) public() (crypto.PublicKey, error) {
	b := func(s string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(s) }
	switch j.Kty {
	case "RSA":
		n, err1 := b(j.N)
		e, err2 := b(j.E)
		if err1 != nil || err2 != nil || len(n) < 256 { // almeno RSA 2048
			return nil, errors.New("chiave RSA non valida")
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}, nil
	case "EC":
		if j.Crv != "P-256" {
			return nil, errors.New("curva non gestita")
		}
		x, err1 := b(j.X)
		y, err2 := b(j.Y)
		if err1 != nil || err2 != nil || len(x) != 32 || len(y) != 32 {
			return nil, errors.New("chiave EC non valida")
		}
		raw := append([]byte{4}, append(x, y...)...)
		k, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), raw)
		if err != nil {
			return nil, err
		}
		return k, nil
	case "OKP":
		x, err := b(j.X)
		if j.Crv != "Ed25519" || err != nil || len(x) != ed25519.PublicKeySize {
			return nil, errors.New("chiave OKP non valida")
		}
		return ed25519.PublicKey(x), nil
	}
	return nil, errors.New("tipo di chiave non gestito")
}

// Random restituisce n byte casuali in base64url (state, nonce, verificatori, codici monouso).
func Random(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Challenge è la sfida PKCE S256 di un verificatore.
func Challenge(verifier string) string {
	h := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(h[:])
}
