package server

import (
	"crypto/subtle"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/oidc"
)

// Accesso con Pocket ID (0.2.25). Simone, 12/12/2026: «in lan accesso utente e password e
// booking.manieridimambro.it con pocket id». Da internet (tunnel Cloudflare) niente password; in casa e in VPN
// utente e password come prima. Ogni utente collega il proprio account Pocket ID una volta, da una sessione già
// aperta (per «sub», mai per nome o email). Senza Pocket ID configurato non cambia niente.
//
// Giro di accesso:
//  1. il client (web o app) genera un verificatore PKCE suo e apre /auth/oidc/start?client=web|app&challenge=…
//  2. il gateway manda a Pocket ID (PKCE suo + nonce + state legato a un cookie del browser che ha iniziato)
//  3. /auth/oidc/callback scambia il codice col segreto, verifica l'ID token e trova l'utente per sub
//  4. crea un codice monouso di 60 s: web → /?oidc_code=…, app → wellnessbooking://oidc?code=…
//  5. POST /api/v1/auth/oidc/exchange {code, verifier}: il verificatore del passo 1 deve combaciare, poi token.

const (
	oidcStateTTL  = 10 * time.Minute
	oidcCodeTTL   = 60 * time.Second
	oidcTicketTTL = 5 * time.Minute
	oidcMaxFlows  = 500 // giri in sospeso al massimo (la pagina di avvio è pubblica)
	oidcCookie    = "wg_oidc"
	appCallback   = "wellnessbooking://oidc"
)

type oidcFlow struct {
	nonce, verifier, redirectURI string
	client                       string // "web" | "app"
	challenge                    string // sfida PKCE del client, per il codice monouso
	linkUser                     string // collegamento: utente a cui collegare l'account ("" = accesso)
	exp                          time.Time
}

type oidcGrant struct {
	userID, client, challenge string
	exp                       time.Time
}

// fromInternet: la richiesta arriva da internet (tunnel Cloudflare o un indirizzo pubblico), non dalla rete di
// casa o dalla VPN. Cloudflare aggiunge sempre CF-Connecting-IP; in casa la connessione arriva diretta da un
// indirizzo privato (DNAT di Docker, misurato il 6/12).
func (s *Server) fromInternet(r *http.Request) bool {
	if pub := hostOf(s.PublicURL); pub != "" && strings.EqualFold(hostOnly(r.Host), pub) {
		return true
	}
	if r.Header.Get("CF-Connecting-IP") != "" || r.Header.Get("CF-Ray") != "" {
		return true
	}
	ip := net.ParseIP(s.clientIP(r))
	return ip == nil || !(ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast())
}

// passwordAllowed: utente e password valgono in casa e in VPN; da internet solo se Pocket ID non è configurato.
func (s *Server) passwordAllowed(r *http.Request) bool {
	return s.OIDC == nil || !s.fromInternet(r)
}

func hostOf(u string) string {
	pu, err := url.Parse(strings.TrimSpace(u))
	if err != nil {
		return ""
	}
	return strings.ToLower(pu.Hostname())
}

func hostOnly(h string) string {
	if host, _, err := net.SplitHostPort(h); err == nil {
		return host
	}
	return h
}

// oidcBase: indirizzo del gateway visto dal browser, per il ritorno da Pocket ID (registrato nel client:
// l'indirizzo pubblico e quello di casa).
func (s *Server) oidcBase(r *http.Request) string {
	if s.fromInternet(r) && s.PublicURL != "" {
		return strings.TrimRight(s.PublicURL, "/")
	}
	scheme := "http"
	if r.TLS != nil || s.fromInternet(r) {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// pruneOIDC toglie i giri scaduti. Da chiamare con s.mu preso.
func (s *Server) pruneOIDC(now time.Time) {
	for k, f := range s.oidcFlows {
		if now.After(f.exp) {
			delete(s.oidcFlows, k)
		}
	}
	for k, g := range s.oidcCodes {
		if now.After(g.exp) {
			delete(s.oidcCodes, k)
		}
	}
	for k, g := range s.oidcTickets {
		if now.After(g.exp) {
			delete(s.oidcTickets, k)
		}
	}
}

func validChallenge(c string) bool {
	if len(c) != 43 {
		return false
	}
	for _, r := range c {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// oidcFail chiude un giro andato male: l'app riceve l'errore sul suo schema, la web UI lo mostra al login.
func (s *Server) oidcFail(w http.ResponseWriter, r *http.Request, client, msg string) {
	log.Printf("[warn] Pocket ID: %s", msg)
	if client == "app" {
		http.Redirect(w, r, appCallback+"?error="+url.QueryEscape(msg), http.StatusFound)
		return
	}
	http.Redirect(w, r, "/?oidc_error="+url.QueryEscape(msg), http.StatusFound)
}

// GET /auth/oidc/start?client=web|app&challenge=…  oppure  ?ticket=… (collegamento da una sessione aperta)
func (s *Server) oidcStart(w http.ResponseWriter, r *http.Request) {
	if s.OIDC == nil {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()
	now := time.Now()
	flow := oidcFlow{client: q.Get("client"), challenge: q.Get("challenge"), exp: now.Add(oidcStateTTL)}
	s.mu.Lock()
	s.pruneOIDC(now)
	if t := q.Get("ticket"); t != "" {
		g, ok := s.oidcTickets[t]
		delete(s.oidcTickets, t)
		if !ok {
			s.mu.Unlock()
			s.oidcFail(w, r, flow.client, "collegamento scaduto: riprova da Impostazioni")
			return
		}
		flow.linkUser, flow.client = g.userID, g.client
	}
	full := len(s.oidcFlows) >= oidcMaxFlows
	s.mu.Unlock()
	if flow.client != "web" && flow.client != "app" {
		writeErr(w, 400, "client non valido")
		return
	}
	if flow.linkUser == "" && !validChallenge(flow.challenge) {
		writeErr(w, 400, "sfida PKCE mancante o non valida")
		return
	}
	if full {
		w.Header().Set("Retry-After", "60")
		writeErr(w, 429, "troppi accessi in corso: riprova tra un minuto")
		return
	}
	state, nonce := oidc.Random(24), oidc.Random(24)
	flow.nonce, flow.verifier = nonce, oidc.Random(48)
	flow.redirectURI = s.oidcBase(r) + "/auth/oidc/callback"
	authURL, err := s.OIDC.AuthCodeURL(r.Context(), flow.redirectURI, state, nonce, oidc.Challenge(flow.verifier))
	if err != nil {
		s.oidcFail(w, r, flow.client, err.Error())
		return
	}
	s.mu.Lock()
	s.oidcFlows[state] = flow
	s.mu.Unlock()
	// il giro vale solo nel browser che l'ha iniziato (niente collegamenti o accessi «regalati» con un link)
	http.SetCookie(w, &http.Cookie{Name: oidcCookie, Value: state, Path: "/auth/oidc/", MaxAge: int(oidcStateTTL.Seconds()),
		HttpOnly: true, Secure: strings.HasPrefix(flow.redirectURI, "https://"), SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, authURL, http.StatusFound)
}

// GET /auth/oidc/callback?code=…&state=…
func (s *Server) oidcCallback(w http.ResponseWriter, r *http.Request) {
	if s.OIDC == nil {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()
	state := q.Get("state")
	s.mu.Lock()
	flow, ok := s.oidcFlows[state]
	delete(s.oidcFlows, state)
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: oidcCookie, Value: "", Path: "/auth/oidc/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	if !ok || time.Now().After(flow.exp) {
		s.oidcFail(w, r, flow.client, "accesso scaduto o già usato: riprova")
		return
	}
	if c, err := r.Cookie(oidcCookie); err != nil || subtle.ConstantTimeCompare([]byte(c.Value), []byte(state)) != 1 {
		s.oidcFail(w, r, flow.client, "accesso iniziato da un altro browser: riprova da qui")
		return
	}
	if e := q.Get("error"); e != "" {
		msg := "accesso annullato in Pocket ID"
		if e != "access_denied" {
			msg = "Pocket ID ha rifiutato l'accesso (" + e + ")"
		}
		s.oidcFail(w, r, flow.client, msg)
		return
	}
	raw, err := s.OIDC.Exchange(r.Context(), q.Get("code"), flow.redirectURI, flow.verifier)
	if err != nil {
		s.oidcFail(w, r, flow.client, err.Error())
		return
	}
	claims, err := s.OIDC.Verify(r.Context(), raw, flow.nonce)
	if err != nil {
		s.oidcFail(w, r, flow.client, err.Error())
		return
	}
	if flow.linkUser != "" {
		s.oidcLink(w, r, flow, claims.Sub)
		return
	}
	var user *model.User
	s.Store.Read(func(st *model.State) {
		for _, u := range st.Users {
			if u.OIDCSub != "" && subtle.ConstantTimeCompare([]byte(u.OIDCSub), []byte(claims.Sub)) == 1 {
				uu := u
				user = &uu
			}
		}
	})
	if user == nil {
		s.oidcFail(w, r, flow.client, "questo account Pocket ID non è collegato a un utente del gateway: entra una volta in casa con utente e password e collegalo da Impostazioni › Pocket ID")
		return
	}
	code := oidc.Random(32)
	s.mu.Lock()
	s.oidcCodes[code] = oidcGrant{userID: user.ID, client: flow.client, challenge: flow.challenge, exp: time.Now().Add(oidcCodeTTL)}
	s.mu.Unlock()
	if flow.client == "app" {
		http.Redirect(w, r, appCallback+"?code="+url.QueryEscape(code), http.StatusFound)
		return
	}
	http.Redirect(w, r, "/?oidc_code="+url.QueryEscape(code), http.StatusFound)
}

func (s *Server) oidcLink(w http.ResponseWriter, r *http.Request, flow oidcFlow, sub string) {
	var name string
	taken := false
	err := s.Store.Update(func(st *model.State) error {
		for _, u := range st.Users {
			if u.ID != flow.linkUser && u.OIDCSub == sub {
				taken = true
				return nil
			}
		}
		for i := range st.Users {
			if st.Users[i].ID == flow.linkUser {
				st.Users[i].OIDCSub = sub
				name = st.Users[i].Username
			}
		}
		return nil
	})
	switch {
	case err != nil:
		s.oidcFail(w, r, flow.client, "collegamento non salvato: "+err.Error())
		return
	case taken:
		s.oidcFail(w, r, flow.client, "questo account Pocket ID è già collegato a un altro utente del gateway")
		return
	case name == "":
		s.oidcFail(w, r, flow.client, "utente non trovato")
		return
	}
	s.Store.AddLog("info", "", "Pocket ID collegato all'utente "+name)
	log.Printf("[info] Pocket ID collegato all'utente %s", name)
	if flow.client == "app" {
		http.Redirect(w, r, appCallback+"?linked=1", http.StatusFound)
		return
	}
	http.Redirect(w, r, "/?oidc_linked=1", http.StatusFound)
}

// POST /api/v1/auth/oidc/exchange {code, verifier, deviceName}
func (s *Server) oidcExchange(w http.ResponseWriter, r *http.Request) {
	if s.OIDC == nil {
		http.NotFound(w, r)
		return
	}
	var in struct{ Code, Verifier, DeviceName string }
	if err := decode(r, &in); err != nil || in.Code == "" || in.Verifier == "" {
		writeErr(w, 400, "richiesta non valida")
		return
	}
	s.mu.Lock()
	g, ok := s.oidcCodes[in.Code]
	delete(s.oidcCodes, in.Code)
	s.mu.Unlock()
	if !ok || time.Now().After(g.exp) || subtle.ConstantTimeCompare([]byte(oidc.Challenge(in.Verifier)), []byte(g.challenge)) != 1 {
		writeErr(w, 401, "codice di accesso non valido o scaduto: riprova")
		return
	}
	var user *model.User
	s.Store.Read(func(st *model.State) {
		for _, u := range st.Users {
			if u.ID == g.userID {
				uu := u
				user = &uu
			}
		}
	})
	if user == nil {
		writeErr(w, 401, "utente non trovato")
		return
	}
	name := strings.TrimSpace(in.DeviceName)
	if name == "" {
		name = "Dispositivo"
	}
	selfOnly := g.client == "app" // l'app vede solo il proprio profilo anche da amministratore, come col login
	tok := s.issueDevice(user.ID, name, selfOnly)
	s.Store.AddLog("info", "", "accesso con Pocket ID: "+user.Username+" ("+name+")")
	writeJSON(w, 200, map[string]any{"token": tok, "user": publicUser(*user), "version": Version, "push": s.PushOn, "selfOnly": selfOnly})
}

// POST /api/v1/me/oidc/link {client} → {path}: biglietto monouso per collegare Pocket ID all'utente della sessione.
func (s *Server) oidcLinkStart(w http.ResponseWriter, r *http.Request, p principal) {
	if s.OIDC == nil {
		writeErr(w, 404, "Pocket ID non configurato")
		return
	}
	var in struct{ Client string }
	_ = decode(r, &in)
	if in.Client != "app" {
		in.Client = "web"
	}
	t := oidc.Random(24)
	s.mu.Lock()
	s.pruneOIDC(time.Now())
	s.oidcTickets[t] = oidcGrant{userID: p.user.ID, client: in.Client, exp: time.Now().Add(oidcTicketTTL)}
	s.mu.Unlock()
	writeJSON(w, 200, map[string]string{"path": "/auth/oidc/start?ticket=" + url.QueryEscape(t)})
}

// DELETE /api/v1/me/oidc: scollega Pocket ID dall'utente della sessione.
func (s *Server) oidcUnlink(w http.ResponseWriter, r *http.Request, p principal) {
	s.clearOIDC(w, p.user.ID)
}

// DELETE /api/v1/users/{id}/oidc: l'amministratore scollega Pocket ID da un utente.
func (s *Server) oidcUnlinkUser(w http.ResponseWriter, r *http.Request, p principal) {
	s.clearOIDC(w, r.PathValue("id"))
}

func (s *Server) clearOIDC(w http.ResponseWriter, userID string) {
	var name string
	_ = s.Store.Update(func(st *model.State) error {
		for i := range st.Users {
			if st.Users[i].ID == userID {
				st.Users[i].OIDCSub = ""
				name = st.Users[i].Username
			}
		}
		return nil
	})
	if name == "" {
		writeErr(w, 404, "utente non trovato")
		return
	}
	s.Store.AddLog("info", "", "Pocket ID scollegato dall'utente "+name)
	writeJSON(w, 200, map[string]bool{"ok": true})
}
