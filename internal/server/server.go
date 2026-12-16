// Package server espone l'API HTTP (/api/v1) e la web UI embedded.
package server

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sidimam/wellness-gateway/internal/engine"
	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/mywellness"
	"github.com/sidimam/wellness-gateway/internal/oidc"
	"github.com/sidimam/wellness-gateway/internal/people"
	"github.com/sidimam/wellness-gateway/internal/store"
)

// Version è impostata a build time con -ldflags.
var Version = "dev"

//go:embed static/*
var static embed.FS

// Server è il server HTTP.
type Server struct {
	Store      *store.Store
	Engine     *engine.Engine
	TrustProxy bool
	PushOn     bool
	PublicURL  string
	// TrustedProxies: da quali indirizzi si credono CF-Connecting-IP / X-Forwarded-For (0.2.14, audit M1). Prima si
	// credevano da chiunque: dalla LAN bastava cambiare l'header per avere tentativi di login illimitati.
	TrustedProxies []*net.IPNet
	// HTTPTimeouts: i timeout del server HTTP impostati in main (per l'indicatore di sicurezza).
	HTTPTimeouts HTTPTimeouts
	// ConfigDir: cartella dei dati (per i permessi dei file nell'indicatore di sicurezza).
	ConfigDir string
	// APNSKeyPath: file .p8 della chiave APNs (permessi nell'indicatore di sicurezza).
	APNSKeyPath string
	// PostureToken: token in sola lettura di GET /api/sicurezza/riepilogo (0.2.20, Homepage). Vuoto = endpoint assente (404).
	PostureToken string
	// OIDC: Pocket ID (0.2.25). nil = non configurato: utente e password valgono ovunque come prima.
	OIDC *oidc.Provider

	mu        sync.Mutex
	failures  map[string]*loginFail // per indirizzo
	userFails map[string]*loginFail // per nome utente (0.2.14)
	proxy     proxySeen

	oidcFlows   map[string]oidcFlow  // per state: giri di Pocket ID in corso
	oidcCodes   map[string]oidcGrant // codici monouso dopo il ritorno da Pocket ID
	oidcTickets map[string]oidcGrant // biglietti di collegamento da una sessione aperta
}

// HTTPTimeouts riassume i timeout di http.Server.
type HTTPTimeouts struct {
	ReadHeader, Read, Write, Idle time.Duration
}

type loginFail struct {
	count int
	until time.Time
	last  time.Time
}

// proxySeen: da dove arrivano le richieste con un header del proxy (per l'indicatore di sicurezza).
type proxySeen struct {
	trustedPeer string // ultimo proxy fidato (cloudflared)
	trustedAt   time.Time
	ignoredPeer string // ultimo indirizzo non fidato che ha mandato un header del proxy (ignorato)
	ignoredAt   time.Time
	ignored     int
}

const (
	ipFailLimit    = 5                // errori per indirizzo prima del blocco
	userFailLimit  = 10               // errori per nome utente prima del blocco (da più indirizzi)
	failLock       = 15 * time.Minute // durata del blocco e finestra in cui si contano gli errori
	maxFailEntries = 10000            // tetto alle mappe dei tentativi
)

// DefaultTrustedProxies: loopback e reti Docker (cloudflared gira in un container sul bridge di Unraid).
const DefaultTrustedProxies = "127.0.0.0/8,::1/128,172.16.0.0/12"

// ParseCIDRs legge un elenco di reti separate da virgole (un indirizzo singolo vale /32 o /128).
func ParseCIDRs(list string) ([]*net.IPNet, error) {
	var out []*net.IPNet
	for _, f := range strings.Split(list, ",") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if !strings.Contains(f, "/") {
			if ip := net.ParseIP(f); ip != nil && ip.To4() != nil {
				f += "/32"
			} else {
				f += "/128"
			}
		}
		_, n, err := net.ParseCIDR(f)
		if err != nil {
			return nil, fmt.Errorf("rete non valida %q: %w", f, err)
		}
		out = append(out, n)
	}
	return out, nil
}

// New crea il server.
func New(st *store.Store, eng *engine.Engine, trustProxy, pushOn bool, publicURL string) *Server {
	tp, _ := ParseCIDRs(DefaultTrustedProxies)
	return &Server{Store: st, Engine: eng, TrustProxy: trustProxy, PushOn: pushOn, PublicURL: publicURL, TrustedProxies: tp,
		failures: map[string]*loginFail{}, userFails: map[string]*loginFail{},
		oidcFlows: map[string]oidcFlow{}, oidcCodes: map[string]oidcGrant{}, oidcTickets: map[string]oidcGrant{}}
}

type ctxKey int

const principalKey ctxKey = 1

type principal struct {
	user   model.User
	device model.Device
}

// seesAll: amministratore dalla web UI. I dispositivi dell'app (SelfOnly) vedono solo il proprio profilo.
func (p principal) seesAll() bool { return p.user.IsAdmin && !p.device.SelfOnly }

// Handler costruisce il router.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(static, "static")
	// Script e stili: niente cache (Cloudflare teneva app.js per 4 ore e la UI nuova girava con lo script vecchio);
	// in più index.html li richiama con ?v=<versione>, così ogni release ha URL nuovi.
	files := http.StripPrefix("/ui/", http.FileServer(http.FS(sub)))
	mux.Handle("GET /ui/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store, must-revalidate")
		files.ServeHTTP(w, r)
	}))
	index, _ := fs.ReadFile(sub, "index.html")
	index = []byte(strings.NewReplacer("/ui/app.css", "/ui/app.css?v="+Version, "/ui/theme.js", "/ui/theme.js?v="+Version, "/ui/i18n.js", "/ui/i18n.js?v="+Version, "/ui/app.js", "/ui/app.js?v="+Version).Replace(string(index)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' https: data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		w.Header().Set("Cache-Control", "no-store, must-revalidate")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(index)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"status": "ok", "version": Version})
	})
	mux.HandleFunc("GET /api/v1/setup", s.setupStatus)
	mux.HandleFunc("POST /api/v1/setup", s.setup)
	mux.HandleFunc("POST /api/v1/auth/login", s.login)
	mux.HandleFunc("GET /auth/oidc/start", s.oidcStart) // Pocket ID (0.2.25)
	mux.HandleFunc("GET /auth/oidc/callback", s.oidcCallback)
	mux.HandleFunc("POST /api/v1/auth/oidc/exchange", s.oidcExchange)

	auth := func(h func(http.ResponseWriter, *http.Request, principal)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			p, ok := s.authenticate(r)
			if !ok {
				w.Header().Set("WWW-Authenticate", `Bearer realm="wellness-gateway"`)
				writeErr(w, 401, "non autenticato")
				return
			}
			h(w, r, p)
		}
	}
	admin := func(h func(http.ResponseWriter, *http.Request, principal)) http.HandlerFunc {
		return auth(func(w http.ResponseWriter, r *http.Request, p principal) {
			if !p.user.IsAdmin {
				writeErr(w, 403, "riservato all'amministratore")
				return
			}
			if p.device.SelfOnly && !strings.HasPrefix(r.URL.Path, "/api/v1/settings") {
				writeErr(w, 403, "la gestione utenti si fa dalla web UI del gateway")
				return
			}
			h(w, r, p)
		})
	}

	mux.HandleFunc("POST /api/v1/auth/logout", auth(s.logout))
	mux.HandleFunc("GET /api/v1/me", auth(s.me))
	mux.HandleFunc("POST /api/v1/me/password", auth(s.changePassword))
	mux.HandleFunc("POST /api/v1/me/oidc/link", auth(s.oidcLinkStart))
	mux.HandleFunc("DELETE /api/v1/me/oidc", auth(s.oidcUnlink))
	mux.HandleFunc("POST /api/v1/devices/apns", auth(s.registerAPNS))
	mux.HandleFunc("POST /api/v1/devices/test-notification", auth(s.testNotification))
	mux.HandleFunc("GET /api/v1/status", auth(s.status))

	mux.HandleFunc("GET /api/v1/profiles", auth(s.listProfiles))
	mux.HandleFunc("POST /api/v1/profiles", auth(s.addProfile))
	mux.HandleFunc("PUT /api/v1/profiles/{id}", auth(s.updateProfile))
	mux.HandleFunc("DELETE /api/v1/profiles/{id}", auth(s.deleteProfile))
	mux.HandleFunc("POST /api/v1/profiles/{id}/relogin", auth(s.reloginProfile))
	mux.HandleFunc("GET /api/v1/profiles/{id}/classes", auth(s.classes))
	mux.HandleFunc("GET /api/v1/profiles/{id}/classes/{classId}/{date}/participants", auth(s.classParticipants))
	mux.HandleFunc("GET /api/v1/profiles/{id}/staff", auth(s.staff)) // trainer con foto per il filtro (0.2.25)
	mux.HandleFunc("GET /api/v1/people/members", auth(s.peopleMembers))
	mux.HandleFunc("GET /api/v1/people/members/{id}", auth(s.peopleMember))
	mux.HandleFunc("GET /api/v1/people/leaderboard", auth(s.peopleLeaderboard))
	mux.HandleFunc("GET /api/v1/people/stats", auth(s.peopleStats))
	mux.HandleFunc("POST /api/v1/telegram/test", auth(s.telegramTest))
	mux.HandleFunc("GET /api/v1/profiles/{id}/bookings", auth(s.bookings))
	mux.HandleFunc("POST /api/v1/profiles/{id}/unbook", auth(s.unbook))
	mux.HandleFunc("POST /api/v1/profiles/{id}/leave-waiting-list", auth(s.leaveWaitingList))

	mux.HandleFunc("GET /api/v1/items", auth(s.listItems))
	mux.HandleFunc("POST /api/v1/items", auth(s.addItem))
	mux.HandleFunc("DELETE /api/v1/items/{id}", auth(s.deleteItem))
	mux.HandleFunc("POST /api/v1/items/{id}/retry", auth(s.retryItem))

	mux.HandleFunc("GET /api/v1/settings", auth(s.getSettings))
	mux.HandleFunc("PUT /api/v1/settings", auth(s.putSettings))      // personali (tutti) o predefinite (?scope=default, admin)
	mux.HandleFunc("DELETE /api/v1/settings", auth(s.resetSettings)) // torna alle predefinite
	mux.HandleFunc("GET /api/v1/log", auth(s.getLog))
	mux.HandleFunc("GET /api/v1/log/summary", auth(s.logSummary))
	mux.HandleFunc("GET /api/v1/security", auth(s.security))          // livello di sicurezza (amministratori, anche dall'app)
	mux.HandleFunc("GET /api/sicurezza/riepilogo", s.securitySummary) // solo i numeri, con POSTURE_TOKEN (Homepage, 0.2.20)
	mux.HandleFunc("GET /api/v1/closures", auth(s.listClosures))      // chiusure del centro (0.2.16)
	mux.HandleFunc("POST /api/v1/closures", auth(s.addClosure))       // solo amministratori, anche dall'app
	mux.HandleFunc("DELETE /api/v1/closures/{id}", auth(s.deleteClosure))
	mux.HandleFunc("GET /api/v1/absences", auth(s.listAbsences)) // vacanze e abbonamenti sospesi per profilo (0.2.26)
	mux.HandleFunc("POST /api/v1/absences", auth(s.addAbsence))  // per i profili che l'utente vede
	mux.HandleFunc("PUT /api/v1/absences/{id}", auth(s.updateAbsence))
	mux.HandleFunc("DELETE /api/v1/absences/{id}", auth(s.deleteAbsence))

	mux.HandleFunc("GET /api/v1/users", admin(s.listUsers))
	mux.HandleFunc("POST /api/v1/users", admin(s.addUser))
	mux.HandleFunc("PUT /api/v1/users/{id}", admin(s.updateUser))
	mux.HandleFunc("DELETE /api/v1/users/{id}", admin(s.deleteUser))
	mux.HandleFunc("POST /api/v1/users/{id}/password", admin(s.setUserPassword))
	mux.HandleFunc("DELETE /api/v1/users/{id}/oidc", admin(s.oidcUnlinkUser))
	mux.HandleFunc("GET /api/v1/devices", admin(s.listDevices))
	mux.HandleFunc("DELETE /api/v1/devices/{id}", admin(s.deleteDevice))

	return recoverer(securityHeaders(accessLog(mux)))
}

// ---- middleware

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				writeErr(w, 500, "errore interno")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(c int) { w.code = c; w.ResponseWriter.WriteHeader(c) }

func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		sw := &statusWriter{ResponseWriter: w, code: 200}
		t := time.Now()
		next.ServeHTTP(sw, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			log.Printf("%s %s → %d in %s", r.Method, r.URL.Path, sw.code, time.Since(t).Round(time.Millisecond))
		}
	})
}

// clientIP: l'indirizzo del client. Gli header del proxy contano solo se la connessione arriva da un proxy fidato
// (TrustedProxies); altrimenti vale l'indirizzo della connessione.
func (s *Server) clientIP(r *http.Request) string {
	ip, peer, hadHeader, trusted := proxiedIP(s.TrustProxy, s.TrustedProxies, r.RemoteAddr, r.Header)
	if hadHeader {
		s.mu.Lock()
		if trusted {
			s.proxy.trustedPeer, s.proxy.trustedAt = peer, time.Now()
		} else {
			s.proxy.ignoredPeer, s.proxy.ignoredAt = peer, time.Now()
			s.proxy.ignored++
		}
		s.mu.Unlock()
	}
	return ip
}

// proxiedIP è la regola senza effetti collaterali (la usa anche l'indicatore di sicurezza per provarla): con
// trustProxy e connessione da una rete fidata vale CF-Connecting-IP, poi X-Forwarded-For, poi X-Real-IP.
func proxiedIP(trustProxy bool, nets []*net.IPNet, remoteAddr string, h http.Header) (ip, peer string, hadHeader, trusted bool) {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	if !trustProxy {
		return host, host, false, false
	}
	fwd := h.Get("CF-Connecting-IP")
	if fwd == "" {
		if v := h.Get("X-Forwarded-For"); v != "" {
			fwd = strings.TrimSpace(strings.Split(v, ",")[0])
		}
	}
	if fwd == "" {
		fwd = h.Get("X-Real-IP")
	}
	if fwd == "" {
		return host, host, false, false
	}
	trusted = inNets(nets, host)
	if trusted {
		return strings.TrimSpace(fwd), host, true, true
	}
	return host, host, true, false
}

func inNets(nets []*net.IPNet, host string) bool {
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	for _, n := range nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// locked: true se la chiave è bloccata (errori recenti oltre il limite).
func locked(m map[string]*loginFail, key string, now time.Time) bool {
	f, ok := m[key]
	return ok && now.Before(f.until)
}

// fail conta un errore per la chiave; oltre limit blocca per failLock. Gli errori più vecchi di failLock non contano.
func fail(m map[string]*loginFail, key string, limit int, now time.Time) {
	if len(m) >= maxFailEntries {
		for k, f := range m {
			if now.After(f.until) && now.Sub(f.last) > failLock {
				delete(m, k)
			}
		}
		if len(m) >= maxFailEntries { // ancora pieno: si tengono solo i blocchi in corso
			for k, f := range m {
				if now.After(f.until) {
					delete(m, k)
				}
			}
		}
	}
	f := m[key]
	if f == nil || now.Sub(f.last) > failLock {
		f = &loginFail{}
		m[key] = f
	}
	f.count++
	f.last = now
	if f.count >= limit {
		f.until = now.Add(failLock)
		f.count = 0
	}
}

// ---- helpers

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	return dec.Decode(v)
}

func (s *Server) authenticate(r *http.Request) (principal, bool) {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return principal{}, false
	}
	tok := store.HashToken(strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))) // si cerca per impronta (0.2.15)
	var p principal
	found := false
	s.Store.Read(func(st *model.State) {
		for _, d := range st.Devices {
			if subtle.ConstantTimeCompare([]byte(d.Token), []byte(tok)) == 1 {
				for _, u := range st.Users {
					if u.ID == d.UserID {
						p = principal{user: u, device: d}
						found = true
					}
				}
			}
		}
	})
	if !found {
		return principal{}, false
	}
	now := time.Now()
	if webExpired(p.device, now) {
		s.dropDevice(tok) // sessione web ferma da più di WebIdle (0.2.29): si rientra con l'accesso
		return principal{}, false
	}
	// Le richieste automatiche della web UI (aggiornamento ogni 20 s, campanella) arrivano con X-WG-Auto: 1 e non
	// contano come uso: una scheda lasciata aperta scade comunque dopo WebIdle.
	seen := now.Sub(p.device.LastSeen) > time.Minute && !(p.device.Web && r.Header.Get("X-WG-Auto") == "1")
	build := appBuild(r.UserAgent())
	if seen || (build > 0 && build != p.device.AppBuild) {
		_ = s.Store.Update(func(st *model.State) error {
			for i := range st.Devices {
				if st.Devices[i].Token == tok {
					if seen {
						st.Devices[i].LastSeen = now
					}
					if build > 0 {
						st.Devices[i].AppBuild = build
					}
				}
			}
			return nil
		})
	}
	return p, true
}

// WebIdle (0.2.29, 16/12/2026): una sessione della web UI non usata da più di così non vale più. Prima non scadeva
// mai: il browser perdeva il token chiudendo la scheda, ma sul server restava valido finché qualcuno non premeva
// «Esci» (35 sessioni rimaste, 12 ferme da più di 60 giorni). Le app iPhone, iPad e Watch restano collegate: devono
// ricevere le notifiche.
const WebIdle = 12 * time.Hour

// webExpired: sessione della web UI ferma da più di WebIdle.
func webExpired(d model.Device, now time.Time) bool {
	return d.Web && now.Sub(d.LastSeen) > WebIdle
}

// dropDevice toglie il dispositivo con questa impronta di token.
func (s *Server) dropDevice(hash string) {
	_ = s.Store.Update(func(st *model.State) error {
		kept := st.Devices[:0]
		for _, d := range st.Devices {
			if d.Token != hash {
				kept = append(kept, d)
			}
		}
		st.Devices = kept
		return nil
	})
}

// PruneWebSessions toglie dallo stato le sessioni web scadute e dice quante.
func (s *Server) PruneWebSessions(now time.Time) int {
	n := 0
	s.Store.Read(func(st *model.State) {
		for _, d := range st.Devices {
			if webExpired(d, now) {
				n++
			}
		}
	})
	if n == 0 {
		return 0
	}
	n = 0
	_ = s.Store.Update(func(st *model.State) error {
		kept := st.Devices[:0]
		for _, d := range st.Devices {
			if webExpired(d, now) {
				n++
				continue
			}
			kept = append(kept, d)
		}
		st.Devices = kept
		return nil
	})
	return n
}

// RunSessionCleanup toglie le sessioni web scadute all'avvio e poi ogni ora (quelle scadute non entrano comunque:
// la pulizia tiene in ordine lo stato e l'elenco dei dispositivi).
func (s *Server) RunSessionCleanup(ctx context.Context) {
	clean := func() {
		if n := s.PruneWebSessions(time.Now()); n > 0 {
			log.Printf("sessioni della web UI scadute (più di %d ore senza uso) tolte: %d", int(WebIdle.Hours()), n)
		}
	}
	clean()
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			clean()
		}
	}
}

func publicUser(u model.User) map[string]any {
	return map[string]any{"id": u.ID, "username": u.Username, "displayName": u.DisplayName, "isAdmin": u.IsAdmin, "oidcLinked": u.OIDCSub != ""}
}

// ---- setup & auth

func (s *Server) setupStatus(w http.ResponseWriter, r *http.Request) {
	n := 0
	s.Store.Read(func(st *model.State) { n = len(st.Users) })
	// oidc / passwordLogin: cosa mostrare nella pagina di accesso (da internet solo Pocket ID, in casa la password)
	writeJSON(w, 200, map[string]any{"needsSetup": n == 0, "version": Version, "push": s.PushOn, "publicUrl": s.PublicURL, "telegram": s.Engine.Telegram != nil,
		"oidc": s.OIDC != nil, "passwordLogin": s.passwordAllowed(r), "fromInternet": s.fromInternet(r)})
}

func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username, Password, DisplayName string
		Mywellness                      *profileInput
	}
	if err := decode(r, &in); err != nil || strings.TrimSpace(in.Username) == "" || len(in.Password) < 6 {
		writeErr(w, 400, "nome utente e password (almeno 6 caratteri) obbligatori")
		return
	}
	var created *model.User
	err := s.Store.Update(func(st *model.State) error {
		if len(st.Users) > 0 {
			return errors.New("configurazione iniziale già eseguita")
		}
		hash, salt, err := store.HashPassword(in.Password)
		if err != nil {
			return err
		}
		u := model.User{ID: store.NewID(), Username: strings.ToLower(strings.TrimSpace(in.Username)), DisplayName: in.DisplayName, PasswordHash: hash, Salt: salt, IsAdmin: true, CreatedAt: time.Now()}
		if u.DisplayName == "" {
			u.DisplayName = u.Username
		}
		st.Users = append(st.Users, u)
		created = &u
		return nil
	})
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	tok := s.issueDevice(created.ID, "Web UI", false)
	out := map[string]any{"token": tok, "user": publicUser(*created)}
	if in.Mywellness != nil && in.Mywellness.Username != "" {
		if in.Mywellness.Label == "" {
			in.Mywellness.Label = created.DisplayName
		}
		if pr, _, err := s.createProfile(r.Context(), *in.Mywellness, *created, created.ID); err != nil {
			out["profileError"] = err.Error()
		} else {
			out["profile"] = pr
		}
	}
	writeJSON(w, 201, out)
}

// issueDevice crea un dispositivo e restituisce il suo Bearer: nello stato resta solo l'impronta SHA-256 (0.2.15).
func (s *Server) issueDevice(userID, name string, selfOnly bool) string {
	tok := store.NewToken()
	_ = s.Store.Update(func(st *model.State) error {
		// Web: ogni accesso senza SelfOnly viene dalla web UI (l'app manda sempre SelfOnly); scade dopo WebIdle.
		st.Devices = append(st.Devices, model.Device{Token: store.HashToken(tok), UserID: userID, Name: name, SelfOnly: selfOnly, Web: !selfOnly, CreatedAt: time.Now(), LastSeen: time.Now()})
		return nil
	})
	return tok
}

// revokeDevices toglie i dispositivi di un utente tranne keep (impronta del dispositivo da tenere, "" = nessuno).
func (s *Server) revokeDevices(userID, keep string) int {
	n := 0
	_ = s.Store.Update(func(st *model.State) error {
		kept := st.Devices[:0]
		for _, d := range st.Devices {
			if d.UserID == userID && d.Token != keep {
				n++
				continue
			}
			kept = append(kept, d)
		}
		st.Devices = kept
		return nil
	})
	return n
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if !s.passwordAllowed(r) {
		writeErr(w, 403, "da internet si entra con Pocket ID: utente e password valgono solo in casa o con la VPN")
		return
	}
	ip := s.clientIP(r)
	var in struct {
		Username, Password, DeviceName string
		SelfOnly                       bool // app iOS: isolamento per utente anche se amministratore
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "richiesta non valida")
		return
	}
	uname := strings.ToLower(strings.TrimSpace(in.Username))
	s.mu.Lock()
	if locked(s.failures, ip, time.Now()) || locked(s.userFails, uname, time.Now()) {
		s.mu.Unlock()
		w.Header().Set("Retry-After", "900")
		writeErr(w, 429, "troppi tentativi: riprova tra 15 minuti")
		return
	}
	s.mu.Unlock()
	var user *model.User
	s.Store.Read(func(st *model.State) {
		for _, u := range st.Users {
			if strings.EqualFold(u.Username, strings.TrimSpace(in.Username)) && store.VerifyPassword(in.Password, u.PasswordHash, u.Salt) {
				uu := u
				user = &uu
			}
		}
	})
	if user == nil {
		s.mu.Lock()
		now := time.Now()
		fail(s.failures, ip, ipFailLimit, now)
		if uname != "" {
			fail(s.userFails, uname, userFailLimit, now)
		}
		s.mu.Unlock()
		writeErr(w, 401, "credenziali non valide")
		return
	}
	s.mu.Lock()
	delete(s.failures, ip)
	delete(s.userFails, uname)
	s.mu.Unlock()
	name := in.DeviceName
	if name == "" {
		name = "Dispositivo"
	}
	tok := s.issueDevice(user.ID, name, in.SelfOnly)
	writeJSON(w, 200, map[string]any{"token": tok, "user": publicUser(*user), "version": Version, "push": s.PushOn, "selfOnly": in.SelfOnly})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, p principal) {
	s.dropDevice(p.device.Token)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, p principal) {
	var mine string
	s.Store.Read(func(st *model.State) {
		for _, pr := range st.Profiles {
			if pr.UserID == p.user.ID {
				mine = pr.ID
			}
		}
	})
	writeJSON(w, 200, map[string]any{"user": publicUser(p.user), "device": p.device, "version": Version, "push": s.PushOn, "myProfileId": mine, "selfOnly": p.device.SelfOnly,
		"oidc": s.OIDC != nil, "oidcLinked": p.user.OIDCSub != ""})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request, p principal) {
	var in struct{ OldPassword, NewPassword string }
	if err := decode(r, &in); err != nil || len(in.NewPassword) < 6 {
		writeErr(w, 400, "nuova password di almeno 6 caratteri")
		return
	}
	if !store.VerifyPassword(in.OldPassword, p.user.PasswordHash, p.user.Salt) {
		writeErr(w, 403, "password attuale errata")
		return
	}
	hash, salt, _ := store.HashPassword(in.NewPassword)
	_ = s.Store.Update(func(st *model.State) error {
		for i := range st.Users {
			if st.Users[i].ID == p.user.ID {
				st.Users[i].PasswordHash, st.Users[i].Salt = hash, salt
			}
		}
		return nil
	})
	// 0.2.15: cambiata la password, gli altri dispositivi dell'utente vanno ricollegati con quella nuova
	writeJSON(w, 200, map[string]any{"ok": true, "revoked": s.revokeDevices(p.user.ID, p.device.Token)})
}

func (s *Server) registerAPNS(w http.ResponseWriter, r *http.Request, p principal) {
	var in struct{ Token string }
	if err := decode(r, &in); err != nil || in.Token == "" {
		writeErr(w, 400, "token mancante")
		return
	}
	_ = s.Store.Update(func(st *model.State) error {
		for i := range st.Devices {
			if st.Devices[i].Token == p.device.Token {
				st.Devices[i].APNSToken = in.Token
			}
		}
		return nil
	})
	writeJSON(w, 200, map[string]bool{"ok": true, "push": s.PushOn})
}

func (s *Server) testNotification(w http.ResponseWriter, r *http.Request, p principal) {
	n := s.Engine.TestNotification(p.user.ID)
	writeJSON(w, 200, map[string]any{"sent": n, "push": s.PushOn})
}

func (s *Server) status(w http.ResponseWriter, r *http.Request, p principal) {
	var profiles, items, active int
	s.Store.Read(func(st *model.State) {
		vis := map[string]bool{}
		for _, pr := range st.Profiles {
			if engine.Visible(pr, p.user.ID, p.seesAll()) {
				profiles++
				vis[pr.ID] = true
			}
		}
		for _, it := range st.Items {
			if !vis[it.ProfileID] { // solo le lezioni dei profili visibili (0.2.14)
				continue
			}
			items++
			if !it.State.Terminal() {
				active++
			}
		}
	})
	writeJSON(w, 200, map[string]any{"version": Version, "startedAt": s.Engine.Started, "nextWake": s.Engine.NextWake,
		"profiles": profiles, "items": items, "activeItems": active, "push": s.PushOn, "publicUrl": s.PublicURL, "telegram": s.Engine.Telegram != nil})
}

// ---- profili

func (s *Server) visibleProfile(p principal, id string) (model.Profile, bool) {
	var out model.Profile
	ok := false
	s.Store.Read(func(st *model.State) {
		for _, pr := range st.Profiles {
			if pr.ID == id && engine.Visible(pr, p.user.ID, p.seesAll()) {
				out, ok = pr, true
			}
		}
	})
	return out, ok
}

type limitInfo struct {
	Pattern  string `json:"pattern"`
	Active   int    `json:"active"`
	Max      int    `json:"max"`
	PerWeek  int    `json:"perWeek,omitempty"`  // massimo a settimana (0 = nessuno)
	ThisWeek int    `json:"thisWeek,omitempty"` // prenotate nella settimana corrente
}

type profileOut struct {
	model.Profile
	Limits []limitInfo   `json:"limits"`
	Card   *identityCard `json:"card,omitempty"` // dati mywellness normalizzati e ordinati per la scheda profilo
}

// identityCard: i dati del userContext mywellness in forma normalizzata (i client li formattano nella loro lingua).
type identityCard struct {
	FullName          string            `json:"fullName"`
	NickName          string            `json:"nickName,omitempty"`
	Email             string            `json:"email,omitempty"`
	Gender            string            `json:"gender,omitempty"`            // "M" / "F" / altro
	BirthDate         string            `json:"birthDate,omitempty"`         // YYYY-MM-DD
	Culture           string            `json:"culture,omitempty"`           // es. it-IT
	MeasurementSystem string            `json:"measurementSystem,omitempty"` // Metric / Imperial
	MemberSince       string            `json:"memberSince,omitempty"`       // RFC 3339
	TimeZoneWindowsID string            `json:"timeZoneWindowsId,omitempty"`
	UserID            string            `json:"userId,omitempty"`
	Extra             map[string]string `json:"extra,omitempty"` // altri campi non riconosciuti (tecnici)
}

func identityString(id map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := id[k]; ok && v != nil {
			switch t := v.(type) {
			case string:
				if strings.TrimSpace(t) != "" {
					return strings.TrimSpace(t)
				}
			case float64:
				return strconv.FormatInt(int64(t), 10)
			case bool:
				return strconv.FormatBool(t)
			}
		}
	}
	return ""
}

// buildCard normalizza il userContext mywellness: date in ISO, nome completo, campi tecnici in Extra.
func buildCard(pr model.Profile) *identityCard {
	id := pr.Identity
	if len(id) == 0 {
		return nil
	}
	c := &identityCard{Extra: map[string]string{}}
	first, last := identityString(id, "firstName"), identityString(id, "lastName")
	c.FullName = strings.TrimSpace(first + " " + last)
	if c.FullName == "" {
		c.FullName = pr.DisplayName
	}
	c.NickName = identityString(id, "nickName")
	c.Email = identityString(id, "email")
	if c.Email == "" {
		c.Email = identityString(id, "accountUsername")
	}
	c.Gender = identityString(id, "gender")
	if b := identityString(id, "birthDate", "dateOfBirth"); b != "" {
		if len(b) == 8 && !strings.Contains(b, "-") { // 19780319
			c.BirthDate = b[:4] + "-" + b[4:6] + "-" + b[6:8]
		} else if len(b) >= 10 {
			c.BirthDate = b[:10]
		}
	}
	c.Culture = identityString(id, "defaultCulture", "culture")
	if c.Culture == "" {
		if ci, ok := id["userCultureInfo"].(map[string]any); ok {
			c.Culture = identityString(ci, "name", "culture", "code")
		} else {
			c.Culture = identityString(id, "userCultureInfo")
		}
	}
	c.MeasurementSystem = identityString(id, "measurementSystem", "unitOfMeasure")
	if m := identityString(id, "createdOn", "memberSince"); m != "" {
		if t, err := time.Parse(time.RFC3339Nano, m); err == nil {
			c.MemberSince = t.Format(time.RFC3339)
		} else if t, err := time.Parse("2006-01-02T15:04:05", m); err == nil {
			c.MemberSince = t.Format(time.RFC3339)
		} else {
			c.MemberSince = m
		}
	}
	c.TimeZoneWindowsID = identityString(id, "timeZoneWindowsId", "timeZone")
	c.UserID = identityString(id, "id")
	known := map[string]bool{"firstName": true, "lastName": true, "nickName": true, "email": true, "accountUsername": true, "gender": true,
		"birthDate": true, "dateOfBirth": true, "displayBirthDate": true, "defaultCulture": true, "culture": true, "userCultureInfo": true,
		"measurementSystem": true, "unitOfMeasure": true, "createdOn": true, "memberSince": true, "timeZoneWindowsId": true, "timeZone": true,
		"id": true, "pictureUrl": true, "thumbPictureUrl": true, "credentialId": true, "canBeMultipleUser": true}
	for k, v := range id {
		if known[k] || v == nil {
			continue
		}
		switch t := v.(type) {
		case string:
			if strings.TrimSpace(t) != "" {
				c.Extra[k] = t
			}
		case float64, bool:
			c.Extra[k] = fmt.Sprint(t)
		default:
			if b, err := json.Marshal(t); err == nil && string(b) != "{}" && string(b) != "[]" && string(b) != "null" {
				c.Extra[k] = string(b)
			}
		}
	}
	if len(c.Extra) == 0 {
		c.Extra = nil
	}
	return c
}

func (s *Server) profileOut(pr model.Profile, settings model.Settings) profileOut {
	o := profileOut{Profile: pr, Limits: []limitInfo{}, Card: buildCard(pr)}
	seen := map[string]bool{}
	for _, r0 := range settings.OpenRules {
		pat := strings.TrimSpace(r0.Pattern)
		if pat == "" || pat == "*" || seen[strings.ToLower(pat)] {
			continue
		}
		seen[strings.ToLower(pat)] = true
		// la regola valida oggi per quel nome (con le date di validità può essercene più d'una)
		r, ok := settings.SpecificRule(pat)
		if !ok || (r.MaxBookings == 0 && r.MaxPerWeek == 0) {
			continue
		}
		li := limitInfo{Pattern: pat, Active: s.Engine.RuleCount(pr.ID, r), Max: r.MaxBookings, PerWeek: r.MaxPerWeek}
		if r.MaxPerWeek > 0 {
			li.ThisWeek = s.Engine.WeekCount(pr.ID, r, time.Now(), "")
		}
		o.Limits = append(o.Limits, li)
	}
	return o
}

func (s *Server) listProfiles(w http.ResponseWriter, r *http.Request, p principal) {
	var profiles []model.Profile
	var cfgs []model.Settings
	s.Store.Read(func(st *model.State) {
		for _, pr := range st.Profiles {
			if engine.Visible(pr, p.user.ID, p.seesAll()) {
				profiles = append(profiles, pr)
				cfgs = append(cfgs, st.SettingsForProfile(pr.ID)) // regole dell'utente a cui appartiene il profilo
			}
		}
	})
	out := []profileOut{}
	for i, pr := range profiles {
		out = append(out, s.profileOut(pr, cfgs[i]))
	}
	writeJSON(w, 200, out)
}

type profileInput struct {
	Label, Username, Password, FacilityURL string
	MaxBookings                            int
	Private                                bool
	Mine                                   bool   // il profilo appartiene all'utente chiamante
	UserID                                 string // (admin) il profilo appartiene a questo utente
	CopyFromProfileID                      string // altro centro per lo stesso account mywellness: credenziali e proprietario copiati da questo profilo
}

// createProfile verifica il login mywellness e salva il profilo. owner = utente a cui appartiene (può essere vuoto).
func (s *Server) createProfile(ctx context.Context, in profileInput, by model.User, owner string) (model.Profile, int, error) {
	// Più centri per lo stesso account: copia credenziali, proprietario e visibilità dal profilo sorgente.
	var src *model.Profile
	if in.CopyFromProfileID != "" {
		s.Store.Read(func(st *model.State) {
			for i := range st.Profiles {
				if st.Profiles[i].ID == in.CopyFromProfileID {
					c := st.Profiles[i]
					src = &c
				}
			}
		})
		if src == nil || !(by.IsAdmin || src.UserID == by.ID || engine.Visible(*src, by.ID, by.IsAdmin)) {
			return model.Profile{}, 404, errors.New("profilo sorgente non trovato")
		}
		pw, err := s.Store.ProfilePassword(*src)
		if err != nil {
			return model.Profile{}, 500, err
		}
		in.Username, in.Password = src.Username, pw
		owner = src.UserID
		in.Private = len(src.OwnerUserIDs) > 0
		if in.MaxBookings <= 0 {
			in.MaxBookings = src.MaxBookings
		}
	}
	if in.Username == "" || in.Password == "" {
		return model.Profile{}, 400, errors.New("email e password mywellness obbligatorie")
	}
	if in.FacilityURL == "" {
		in.FacilityURL = "wellnesstown"
	}
	if in.MaxBookings <= 0 {
		in.MaxBookings = 5
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	mw := mywellness.New()
	fac, err := mw.FacilityDetail(ctx, strings.ToLower(strings.TrimSpace(in.FacilityURL)))
	if err != nil {
		return model.Profile{}, 400, err
	}
	res, err := mw.Login(ctx, strings.TrimSpace(in.Username), in.Password)
	if err != nil {
		return model.Profile{}, 400, errors.New("login mywellness: " + err.Error())
	}
	id := store.NewID()
	enc, err := s.Store.SealProfilePassword(id, in.Password)
	if err != nil {
		return model.Profile{}, 500, err
	}
	now := time.Now()
	pr := model.Profile{ID: id, Label: in.Label, Username: strings.TrimSpace(in.Username), PasswordEnc: enc,
		Token: res.Session.Token, MWUserID: res.Session.UserID, DisplayName: res.DisplayName, UserID: owner,
		FirstName: res.FirstName, LastName: res.LastName, NickName: res.NickName, Email: res.Email, PictureURL: res.PictureURL, ThumbURL: res.ThumbURL,
		FacilityURL: fac.URL, FacilityID: fac.ID, FacilityName: fac.Name, MaxBookings: in.MaxBookings, LastLoginAt: &now}
	if pr.Label == "" && src != nil {
		pr.Label = src.Label + " · " + fac.Name
	}
	if pr.Label == "" {
		pr.Label = res.DisplayName
	}
	if src != nil && len(res.Identity) > 0 {
		pr.Identity = res.Identity
	}
	if in.Private && owner != "" {
		pr.OwnerUserIDs = []string{owner}
	} else if in.Private {
		pr.OwnerUserIDs = []string{by.ID}
	}
	err = s.Store.Update(func(st *model.State) error {
		for _, x := range st.Profiles {
			if strings.EqualFold(x.Username, pr.Username) && x.FacilityID == pr.FacilityID {
				return errors.New("profilo già presente")
			}
		}
		st.Profiles = append(st.Profiles, pr)
		return nil
	})
	if err != nil {
		return model.Profile{}, 409, err
	}
	s.Store.AddLog("success", pr.ID, "profilo aggiunto: "+pr.Label+" ("+pr.Username+") da "+by.Username)
	go func() { _, _ = s.Engine.Calendar(context.Background(), pr.ID, true) }()
	return pr, 201, nil
}

func (s *Server) addProfile(w http.ResponseWriter, r *http.Request, p principal) {
	var in profileInput
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "richiesta non valida")
		return
	}
	owner := ""
	if in.Mine || p.device.SelfOnly {
		owner = p.user.ID
	} else if in.UserID != "" && p.user.IsAdmin {
		owner = in.UserID
	}
	pr, code, err := s.createProfile(r.Context(), in, p.user, owner)
	if err != nil {
		writeErr(w, code, err.Error())
		return
	}
	writeJSON(w, code, pr)
}

func (s *Server) updateProfile(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	if _, ok := s.visibleProfile(p, id); !ok {
		writeErr(w, 404, "profilo non trovato")
		return
	}
	var in struct {
		Label       *string
		Password    *string
		MaxBookings *int
		Private     *bool
		UserID      *string
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "richiesta non valida")
		return
	}
	var out model.Profile
	err := s.Store.Update(func(st *model.State) error {
		for i := range st.Profiles {
			pr := &st.Profiles[i]
			if pr.ID != id {
				continue
			}
			if in.Label != nil {
				pr.Label = *in.Label
			}
			if in.UserID != nil && (p.user.IsAdmin || *in.UserID == p.user.ID) {
				pr.UserID = *in.UserID
			}
			if in.MaxBookings != nil && *in.MaxBookings > 0 {
				pr.MaxBookings = *in.MaxBookings
			}
			if in.Private != nil {
				if *in.Private {
					pr.OwnerUserIDs = []string{p.user.ID}
				} else {
					pr.OwnerUserIDs = nil
				}
			}
			if in.Password != nil && *in.Password != "" {
				enc, err := s.Store.SealProfilePassword(pr.ID, *in.Password)
				if err != nil {
					return err
				}
				pr.PasswordEnc, pr.Token, pr.MWUserID = enc, "", ""
			}
			out = *pr
		}
		return nil
	})
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if in.Password != nil {
		go func() { _, _ = s.Engine.Session(context.Background(), id, true) }()
	}
	writeJSON(w, 200, out)
}

func (s *Server) deleteProfile(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	pr, ok := s.visibleProfile(p, id)
	if !ok {
		writeErr(w, 404, "profilo non trovato")
		return
	}
	_ = s.Store.Update(func(st *model.State) error {
		kept := st.Profiles[:0]
		for _, x := range st.Profiles {
			if x.ID != id {
				kept = append(kept, x)
			}
		}
		st.Profiles = kept
		items := st.Items[:0]
		for _, it := range st.Items {
			if it.ProfileID != id {
				items = append(items, it)
			}
		}
		st.Items = items
		abs := st.Absences[:0] // il profilo esce dalle vacanze e sospensioni; quelle rimaste senza profili spariscono
		for _, a := range st.Absences {
			ids := []string{}
			for _, pid := range a.ProfileIDs {
				if pid != id {
					ids = append(ids, pid)
				}
			}
			if len(ids) > 0 {
				a.ProfileIDs = ids
				abs = append(abs, a)
			}
		}
		st.Absences = abs
		return nil
	})
	s.Store.AddLog("warn", "", "profilo rimosso: "+pr.Label+" da "+p.user.Username)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) reloginProfile(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	if _, ok := s.visibleProfile(p, id); !ok {
		writeErr(w, 404, "profilo non trovato")
		return
	}
	if _, err := s.Engine.Session(r.Context(), id, true); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	pr, _ := s.visibleProfile(p, id)
	writeJSON(w, 200, pr)
}

type classOut struct {
	mywellness.ClassEvent
	Start   time.Time   `json:"start"`
	End     time.Time   `json:"end"`
	OpensOn *time.Time  `json:"opensOn,omitempty"`
	Tracked *model.Item `json:"tracked,omitempty"`
	Closure *closureTag `json:"closure,omitempty"` // il centro è chiuso all'ora della lezione (0.2.16)
}

// closureTag è il riassunto della chiusura che copre una lezione.
type closureTag struct {
	ID   string `json:"id"`
	Note string `json:"note,omitempty"`
	Kind string `json:"kind,omitempty"` // vacation | suspension: assenza del profilo (0.2.26); vuoto = centro chiuso
}

// closureTags restituisce una funzione che, per l'inizio di una lezione del profilo, dà la chiusura che la copre.
func (s *Server) closureTags(profileID string) func(time.Time) *closureTag {
	var closures []model.Closure
	fac := ""
	s.Store.Read(func(st *model.State) {
		closures = append(st.EffectiveClosures(time.Now(), mywellness.Rome), st.AbsenceClosures(profileID)...)
		for _, p := range st.Profiles {
			if p.ID == profileID {
				fac = p.FacilityID
			}
		}
	})
	return func(start time.Time) *closureTag {
		local := start.In(mywellness.Rome)
		for _, c := range closures {
			if c.Covers(fac, local) {
				t := &closureTag{ID: c.ID, Note: c.Note}
				if model.IsAbsenceKind(c.Source) {
					t.Kind = c.Source
				}
				return t
			}
		}
		return nil
	}
}

func (s *Server) classes(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	if _, ok := s.visibleProfile(p, id); !ok {
		writeErr(w, 404, "profilo non trovato")
		return
	}
	force := r.URL.Query().Get("refresh") == "1"
	events, err := s.Engine.Calendar(r.Context(), id, force)
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	items := map[string]model.Item{}
	s.Store.Read(func(st *model.State) {
		for _, it := range st.Items {
			if it.ProfileID == id {
				items[it.ClassID+"|"+strconv.Itoa(it.PartitionDate)] = it
			}
		}
	})
	closedAt := s.closureTags(id)
	filter := strings.ToLower(r.URL.Query().Get("q"))
	out := make([]classOut, 0, len(events))
	for _, ev := range events {
		if filter != "" && !strings.Contains(strings.ToLower(ev.Name+" "+ev.AssignedTo+" "+ev.Room), filter) {
			continue
		}
		c := classOut{ClassEvent: ev, Start: ev.Start(), End: ev.End(), OpensOn: ev.OpensOn(), Closure: closedAt(ev.Start())}
		if it, ok := items[ev.Key()]; ok {
			itc := it
			c.Tracked = &itc
		}
		out = append(out, c)
	}
	writeJSON(w, 200, out)
}

// staff: i trainer con profilo pubblico del centro del profilo (id, nome, foto), per il filtro «Trainer» dell'app.
func (s *Server) staff(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	if _, ok := s.visibleProfile(p, id); !ok {
		writeErr(w, 404, "profilo non trovato")
		return
	}
	list, err := s.Engine.Staff(r.Context(), id)
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, 200, list)
}

// bookings: tutte le lezioni future a cui il profilo è iscritto (fatte dal gateway o da mywellness).
func (s *Server) bookings(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	if _, ok := s.visibleProfile(p, id); !ok {
		writeErr(w, 404, "profilo non trovato")
		return
	}
	events, err := s.Engine.Calendar(r.Context(), id, r.URL.Query().Get("refresh") == "1")
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	items := map[string]model.Item{}
	s.Store.Read(func(st *model.State) {
		for _, it := range st.Items {
			if it.ProfileID == id {
				items[it.ClassID+"|"+strconv.Itoa(it.PartitionDate)] = it
			}
		}
	})
	closedAt := s.closureTags(id)
	out := []classOut{}
	now := time.Now()
	for _, ev := range events {
		if !ev.IsParticipant || !ev.Start().After(now) {
			continue
		}
		c := classOut{ClassEvent: ev, Start: ev.Start(), End: ev.End(), OpensOn: ev.OpensOn(), Closure: closedAt(ev.Start())}
		if it, ok := items[ev.Key()]; ok {
			itc := it
			c.Tracked = &itc
		}
		out = append(out, c)
	}
	writeJSON(w, 200, out)
}

func (s *Server) unbook(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	if _, ok := s.visibleProfile(p, id); !ok {
		writeErr(w, 404, "profilo non trovato")
		return
	}
	var in struct {
		ClassID       string
		PartitionDate int
	}
	if err := decode(r, &in); err != nil || in.ClassID == "" || in.PartitionDate == 0 {
		writeErr(w, 400, "classId e partitionDate obbligatori")
		return
	}
	if err := s.Engine.Unbook(r.Context(), id, in.ClassID, in.PartitionDate, p.user.Username); err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) leaveWaitingList(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	if _, ok := s.visibleProfile(p, id); !ok {
		writeErr(w, 404, "profilo non trovato")
		return
	}
	var in struct {
		ClassID       string
		PartitionDate int
		RemoveItem    bool
	}
	if err := decode(r, &in); err != nil || in.ClassID == "" || in.PartitionDate == 0 {
		writeErr(w, 400, "classId e partitionDate obbligatori")
		return
	}
	if err := s.Engine.LeaveWaitingList(r.Context(), id, in.ClassID, in.PartitionDate, p.user.Username); err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	if in.RemoveItem {
		s.Engine.RemoveItem(r.Context(), id+"|"+in.ClassID+"|"+strconv.Itoa(in.PartitionDate), false, p.user.Username)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- items

func (s *Server) listItems(w http.ResponseWriter, r *http.Request, p principal) {
	pid := r.URL.Query().Get("profile")
	past := r.URL.Query().Get("past") == "1" // lo storico resta nello stato (serve alle ricorrenze) ma non si mostra
	// le lezioni di oggi restano visibili fino a mezzanotte, anche se già concluse
	n := time.Now().In(mywellness.Rome)
	midnight := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, mywellness.Rome)
	out := []model.Item{}
	s.Store.Read(func(st *model.State) {
		vis := map[string]bool{}
		for _, pr := range st.Profiles {
			vis[pr.ID] = engine.Visible(pr, p.user.ID, p.seesAll())
		}
		for _, it := range st.Items {
			if !past && it.Start.Before(midnight) {
				continue
			}
			if vis[it.ProfileID] && (pid == "" || it.ProfileID == pid) {
				out = append(out, it)
			}
		}
	})
	writeJSON(w, 200, out)
}

func (s *Server) addItem(w http.ResponseWriter, r *http.Request, p principal) {
	var in struct {
		ProfileID, ClassID string
		PartitionDate      int
		Recurring          bool
	}
	if err := decode(r, &in); err != nil || in.ProfileID == "" || in.ClassID == "" || in.PartitionDate == 0 {
		writeErr(w, 400, "profileId, classId e partitionDate obbligatori")
		return
	}
	if _, ok := s.visibleProfile(p, in.ProfileID); !ok {
		writeErr(w, 404, "profilo non trovato")
		return
	}
	it, err := s.Engine.AddItem(r.Context(), in.ProfileID, in.ClassID, in.PartitionDate, in.Recurring, p.user.Username)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 201, it)
}

func (s *Server) itemVisible(p principal, id string) (model.Item, bool) {
	var out model.Item
	ok := false
	s.Store.Read(func(st *model.State) {
		for _, it := range st.Items {
			if it.ID != id {
				continue
			}
			for _, pr := range st.Profiles {
				if pr.ID == it.ProfileID && engine.Visible(pr, p.user.ID, p.seesAll()) {
					out, ok = it, true
				}
			}
		}
	})
	return out, ok
}

func (s *Server) deleteItem(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	if _, ok := s.itemVisible(p, id); !ok {
		writeErr(w, 404, "lezione non trovata")
		return
	}
	// Rimuovere = anche disdire su mywellness (prenotazione o lista d'attesa); con ?rule=1 tutta la ricorrenza.
	res := s.Engine.RemoveItem(r.Context(), id, r.URL.Query().Get("rule") == "1", p.user.Username)
	writeJSON(w, 200, struct {
		OK bool `json:"ok"`
		engine.RemoveResult
	}{OK: len(res.Errors) == 0, RemoveResult: res})
}

func (s *Server) retryItem(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	if _, ok := s.itemVisible(p, id); !ok {
		writeErr(w, 404, "lezione non trovata")
		return
	}
	s.Engine.Retry(id)
	it, _ := s.itemVisible(p, id)
	writeJSON(w, 200, it)
}

// ---- impostazioni, log, utenti, dispositivi

// settingsOut: impostazioni + "custom" (l'utente ha valori personali diversi dalle predefinite).
type settingsOut struct {
	model.Settings
	Custom bool `json:"custom"`
}

// Ogni utente ha le SUE impostazioni dello scheduler (regole, anticipo, osservazione…), amministratore o no.
// Le predefinite (st.Settings) sono quelle che valgono per chi non ha personalizzato nulla e le modifica solo l'admin
// con ?scope=default.
func (s *Server) getSettings(w http.ResponseWriter, r *http.Request, p principal) {
	var out settingsOut
	def := r.URL.Query().Get("scope") == "default"
	s.Store.Read(func(st *model.State) {
		if def {
			out.Settings = st.Settings
		} else {
			out.Settings, out.Custom = st.SettingsForUser(p.user.ID), st.HasUserSettings(p.user.ID)
		}
	})
	writeJSON(w, 200, out)
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request, p principal) {
	var in model.Settings
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "richiesta non valida")
		return
	}
	engine.Normalize(&in)
	def := r.URL.Query().Get("scope") == "default"
	if def && !p.user.IsAdmin {
		writeErr(w, 403, "solo l'amministratore modifica le impostazioni predefinite")
		return
	}
	_ = s.Store.Update(func(st *model.State) error {
		if def {
			st.Settings = in
		} else {
			if st.UserSettings == nil {
				st.UserSettings = map[string]model.Settings{}
			}
			st.UserSettings[p.user.ID] = in
		}
		return nil
	})
	s.Store.AddLog("info", "", "impostazioni "+map[bool]string{true: "predefinite", false: "personali"}[def]+" salvate da "+p.user.Username)
	s.Engine.Kick()
	writeJSON(w, 200, settingsOut{Settings: in, Custom: !def})
}

// resetSettings elimina le impostazioni personali dell'utente: tornano a valere le predefinite.
func (s *Server) resetSettings(w http.ResponseWriter, r *http.Request, p principal) {
	var out settingsOut
	_ = s.Store.Update(func(st *model.State) error {
		if st.UserSettings != nil {
			delete(st.UserSettings, p.user.ID)
		}
		out.Settings = st.Settings
		return nil
	})
	s.Engine.Kick()
	writeJSON(w, 200, out)
}

func (s *Server) getLog(w http.ResponseWriter, r *http.Request, p principal) {
	pid := r.URL.Query().Get("profile")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	out := []model.LogLine{}
	s.Store.Read(func(st *model.State) {
		visible := logVisibility(st, p)
		for _, l := range st.Log {
			if !visible(l) {
				continue
			}
			if pid != "" && l.ProfileID != pid {
				continue
			}
			out = append(out, l)
			if len(out) >= limit {
				break
			}
		}
	})
	writeJSON(w, 200, out)
}

// logVisibility dice quali righe del registro vede il chiamante: quelle dei profili visibili e, solo all'amministratore,
// le righe generali (utenti, email, avvio; 0.2.14). La usano il registro e il riepilogo della campanella.
func logVisibility(st *model.State, p principal) func(model.LogLine) bool {
	vis := map[string]bool{}
	for _, pr := range st.Profiles {
		vis[pr.ID] = engine.Visible(pr, p.user.ID, p.seesAll())
	}
	all := p.seesAll()
	return func(l model.LogLine) bool {
		if l.ProfileID == "" {
			return all
		}
		return vis[l.ProfileID]
	}
}

// logSummaryWindow è quanto indietro guarda la campanella quando il Registro non è mai stato aperto.
const logSummaryWindow = 24 * time.Hour

// logSummary (0.2.24) dà lo stato della campanella accanto a Registro, nella web UI e nell'app: il livello peggiore tra
// le righe visibili al chiamante dopo since. since (RFC 3339) è l'ultima apertura del Registro su quel dispositivo; se
// manca, o è più vecchio di 24 ore, si guardano le ultime 24 ore. level = "error" con almeno un errore, "warn" con almeno
// un avviso, altrimenti "info". latest è l'avviso o l'errore più recente (null se non ce ne sono).
func (s *Server) logSummary(w http.ResponseWriter, r *http.Request, p principal) {
	now := time.Now()
	since := now.Add(-logSummaryWindow)
	if v := r.URL.Query().Get("since"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			writeErr(w, 400, "since non valido: serve una data RFC 3339")
			return
		}
		if t.After(now) {
			t = now
		}
		if t.After(since) {
			since = t
		}
	}
	var warnings, errs int
	var latest *model.LogLine
	s.Store.Read(func(st *model.State) {
		visible := logVisibility(st, p)
		for _, l := range st.Log {
			if !l.Time.After(since) || !visible(l) {
				continue
			}
			switch l.Level {
			case "warn":
				warnings++
			case "error":
				errs++
			default:
				continue
			}
			if latest == nil || l.Time.After(latest.Time) {
				c := l
				latest = &c
			}
		}
	})
	level := "info"
	if errs > 0 {
		level = "error"
	} else if warnings > 0 {
		level = "warn"
	}
	writeJSON(w, 200, map[string]any{"level": level, "warnings": warnings, "errors": errs, "since": since.UTC(), "latest": latest})
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request, p principal) {
	out := []map[string]any{}
	s.Store.Read(func(st *model.State) {
		for _, u := range st.Users {
			if !p.seesAll() && u.ID != p.user.ID {
				continue
			}
			m := publicUser(u)
			for _, pr := range st.Profiles {
				if pr.UserID == u.ID {
					m["profileId"] = pr.ID
					m["profileLabel"] = pr.Label
				}
			}
			out = append(out, m)
		}
	})
	writeJSON(w, 200, out)
}

func (s *Server) addUser(w http.ResponseWriter, r *http.Request, p principal) {
	var in struct {
		Username, Password, DisplayName string
		IsAdmin                         bool
		Mywellness                      *profileInput
	}
	if err := decode(r, &in); err != nil || strings.TrimSpace(in.Username) == "" || len(in.Password) < 6 {
		writeErr(w, 400, "nome utente e password (almeno 6 caratteri) obbligatori")
		return
	}
	hash, salt, _ := store.HashPassword(in.Password)
	u := model.User{ID: store.NewID(), Username: strings.ToLower(strings.TrimSpace(in.Username)), DisplayName: in.DisplayName, PasswordHash: hash, Salt: salt, IsAdmin: in.IsAdmin, CreatedAt: time.Now()}
	if u.DisplayName == "" {
		u.DisplayName = u.Username
	}
	err := s.Store.Update(func(st *model.State) error {
		for _, x := range st.Users {
			if x.Username == u.Username {
				return errors.New("nome utente già in uso")
			}
		}
		st.Users = append(st.Users, u)
		return nil
	})
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	out := publicUser(u)
	if in.Mywellness != nil && in.Mywellness.Username != "" {
		if in.Mywellness.Label == "" {
			in.Mywellness.Label = u.DisplayName
		}
		if pr, _, err := s.createProfile(r.Context(), *in.Mywellness, p.user, u.ID); err != nil {
			out["profileError"] = err.Error()
		} else {
			out["profile"] = pr
		}
	}
	writeJSON(w, 201, out)
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	var in struct {
		DisplayName *string
		IsAdmin     *bool
		Password    *string
		Username    *string
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "richiesta non valida")
		return
	}
	if in.Password != nil && len(*in.Password) < 6 {
		writeErr(w, 400, "password di almeno 6 caratteri")
		return
	}
	var out map[string]any
	err := s.Store.Update(func(st *model.State) error {
		for i := range st.Users {
			u := &st.Users[i]
			if u.ID != id {
				continue
			}
			if in.Username != nil && strings.TrimSpace(*in.Username) != "" {
				nu := strings.ToLower(strings.TrimSpace(*in.Username))
				for _, x := range st.Users {
					if x.ID != id && x.Username == nu {
						return errors.New("nome utente già in uso")
					}
				}
				u.Username = nu
			}
			if in.DisplayName != nil && *in.DisplayName != "" {
				u.DisplayName = *in.DisplayName
			}
			if in.IsAdmin != nil {
				if !*in.IsAdmin {
					admins := 0
					for _, x := range st.Users {
						if x.IsAdmin && x.ID != id {
							admins++
						}
					}
					if admins == 0 {
						return errors.New("deve restare almeno un amministratore")
					}
				}
				u.IsAdmin = *in.IsAdmin
			}
			if in.Password != nil {
				hash, salt, err := store.HashPassword(*in.Password)
				if err != nil {
					return err
				}
				u.PasswordHash, u.Salt = hash, salt
			}
			out = publicUser(*u)
		}
		if out == nil {
			return errors.New("utente non trovato")
		}
		return nil
	})
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	if in.Password != nil && *in.Password != "" {
		// 0.2.15: password cambiata → i dispositivi di quell'utente si ricollegano (tranne quello in uso, se è il suo)
		out["revoked"] = s.revokeDevices(id, p.device.Token)
	}
	writeJSON(w, 200, out)
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	if id == p.user.ID {
		writeErr(w, 400, "non puoi eliminare l'utente con cui sei collegato: entra con un altro amministratore")
		return
	}
	err := s.Store.Update(func(st *model.State) error {
		admins := 0
		for _, u := range st.Users {
			if u.IsAdmin && u.ID != id {
				admins++
			}
		}
		if admins == 0 {
			return errors.New("deve restare almeno un amministratore")
		}
		users := st.Users[:0]
		for _, u := range st.Users {
			if u.ID != id {
				users = append(users, u)
			}
		}
		st.Users = users
		// 0.2.23: il profilo mywellness resta, senza l'utente; l'utente sparisce anche dai proprietari dei profili, dai
		// dispositivi e dalle impostazioni personali (prima restava in ownerUserIds e userSettings)
		st.PruneUserRefs()
		return nil
	})
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) setUserPassword(w http.ResponseWriter, r *http.Request, p principal) {
	var in struct{ Password string }
	if err := decode(r, &in); err != nil || len(in.Password) < 6 {
		writeErr(w, 400, "password di almeno 6 caratteri")
		return
	}
	hash, salt, _ := store.HashPassword(in.Password)
	id := r.PathValue("id")
	_ = s.Store.Update(func(st *model.State) error {
		for i := range st.Users {
			if st.Users[i].ID == id {
				st.Users[i].PasswordHash, st.Users[i].Salt = hash, salt
			}
		}
		return nil
	})
	// 0.2.15: password reimpostata dall'amministratore → i dispositivi di quell'utente si ricollegano (resta solo il
	// dispositivo da cui l'amministratore la sta cambiando, se è la sua)
	writeJSON(w, 200, map[string]any{"ok": true, "revoked": s.revokeDevices(id, p.device.Token)})
}

func (s *Server) listDevices(w http.ResponseWriter, r *http.Request, p principal) {
	out := []map[string]any{}
	s.Store.Read(func(st *model.State) {
		for _, d := range st.Devices {
			out = append(out, map[string]any{"id": d.Token[:12], "userId": d.UserID, "name": d.Name, "push": d.APNSToken != "", "createdAt": d.CreatedAt, "lastSeen": d.LastSeen})
		}
	})
	writeJSON(w, 200, out)
}

func (s *Server) deleteDevice(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	_ = s.Store.Update(func(st *model.State) error {
		kept := st.Devices[:0]
		for _, d := range st.Devices {
			if !strings.HasPrefix(d.Token, id) {
				kept = append(kept, d)
			}
		}
		st.Devices = kept
		return nil
	})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- soci e classifiche (dati pubblici dei soci raccolti dal gateway in /config/people.db)

// facilitiesOf: i centri dei profili visibili al chiamante (per limitare cosa può leggere); l'amministratore
// vede tutti i centri anche senza un profilo mywellness proprio.
func (s *Server) facilitiesOf(p principal) []string {
	seen := map[string]bool{}
	out := []string{}
	s.Store.Read(func(st *model.State) {
		for _, pr := range st.Profiles {
			if (p.user.IsAdmin || engine.Visible(pr, p.user.ID, p.seesAll())) && pr.FacilityID != "" && !seen[pr.FacilityID] {
				seen[pr.FacilityID] = true
				out = append(out, pr.FacilityID)
			}
		}
	})
	return out
}

// nameProfile: un profilo visibile al chiamante con cui leggere i profili pubblici dei soci.
func (s *Server) nameProfile(p principal) string {
	out := ""
	s.Store.Read(func(st *model.State) {
		for _, pr := range st.Profiles {
			if out == "" && pr.FacilityID != "" && (p.user.IsAdmin || engine.Visible(pr, p.user.ID, p.seesAll())) {
				out = pr.ID
			}
		}
	})
	return out
}

// namelessIDs: i soci pubblici ancora senza nome (FillNames salta da solo quelli letti da poco).
func namelessIDs(ms []people.MemberView) []string {
	out := []string{}
	for _, m := range ms {
		if !m.Private && m.FirstName == "" && m.LastName == "" {
			out = append(out, m.ID)
		}
	}
	return out
}

func (s *Server) peopleReady(w http.ResponseWriter) bool {
	if s.Engine.People == nil {
		writeErr(w, 503, "database soci non attivo")
		return false
	}
	return true
}

// classParticipants: iscritti di una lezione, letti dal vivo (live=1, default) e arricchiti con lo storico.
func (s *Server) classParticipants(w http.ResponseWriter, r *http.Request, p principal) {
	if !s.peopleReady(w) {
		return
	}
	id := r.PathValue("id")
	prof, ok := s.visibleProfile(p, id)
	if !ok {
		writeErr(w, 404, "profilo non trovato")
		return
	}
	facs := []string{prof.FacilityID} // solo le lezioni del centro di quel profilo (0.2.14)
	classID := r.PathValue("classId")
	date, _ := strconv.Atoi(r.PathValue("date"))
	if classID == "" || date == 0 {
		writeErr(w, 400, "lezione non valida")
		return
	}
	var liveErr string
	if r.URL.Query().Get("live") != "0" {
		if _, err := s.Engine.FetchParticipants(r.Context(), id, classID, date); err != nil {
			liveErr = err.Error()
		}
	}
	members, observed, err := s.Engine.People.ClassParticipants(r.Context(), classID, date, facs)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if missing := namelessIDs(members); len(missing) > 0 {
		if s.Engine.FillNames(r.Context(), id, missing) == nil {
			members, observed, _ = s.Engine.People.ClassParticipants(r.Context(), classID, date, facs)
		}
	}
	writeJSON(w, 200, map[string]any{"participants": members, "observedAt": observed, "liveError": liveErr})
}

func (s *Server) peopleMembers(w http.ResponseWriter, r *http.Request, p principal) {
	if !s.peopleReady(w) {
		return
	}
	facs := s.facilitiesOf(p)
	if f := r.URL.Query().Get("facility"); f != "" {
		if !contains(facs, f) {
			writeErr(w, 404, "centro non visibile")
			return
		}
		facs = []string{f}
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	members, err := s.Engine.People.Members(r.Context(), facs, r.URL.Query().Get("q"), limit)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, members)
}

func (s *Server) peopleMember(w http.ResponseWriter, r *http.Request, p principal) {
	if !s.peopleReady(w) {
		return
	}
	facs := s.facilitiesOf(p) // solo i soci dei centri dei profili visibili (0.2.14, audit M2)
	m, att, lb, err := s.Engine.People.Member(r.Context(), r.PathValue("id"), facs)
	if err != nil {
		writeErr(w, 404, "socio non trovato")
		return
	}
	if pid := s.nameProfile(p); pid != "" && len(namelessIDs([]people.MemberView{*m})) > 0 {
		if s.Engine.FillNames(r.Context(), pid, []string{m.ID}) == nil {
			if m2, att2, lb2, err := s.Engine.People.Member(r.Context(), m.ID, facs); err == nil {
				m, att, lb = m2, att2, lb2
			}
		}
	}
	writeJSON(w, 200, map[string]any{"member": m, "attendance": att, "leaderboard": lb})
}

func (s *Server) peopleLeaderboard(w http.ResponseWriter, r *http.Request, p principal) {
	if !s.peopleReady(w) {
		return
	}
	facs := s.facilitiesOf(p)
	f := r.URL.Query().Get("facility")
	if f == "" && len(facs) > 0 {
		f = facs[0]
	}
	if !contains(facs, f) {
		writeErr(w, 404, "centro non visibile")
		return
	}
	trend := r.URL.Query().Get("trend")
	if trend != "month" {
		trend = "week"
	}
	rows, period, err := s.Engine.People.Leaderboard(r.Context(), f, trend, r.URL.Query().Get("period"))
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	periods, _ := s.Engine.People.Periods(r.Context(), f, trend)
	// Dalla 0.2.24 il gateway non legge più la classifica: restano le righe già salvate in people.db (per Wellness Town
	// nessuna) e lastRead è sempre null. L'endpoint resta per le build 26–30 dell'app, che lo chiamano ancora.
	writeJSON(w, 200, map[string]any{"facilityId": f, "trend": trend, "period": period, "periods": periods, "entries": rows, "lastRead": nil})
}

func (s *Server) peopleStats(w http.ResponseWriter, r *http.Request, p principal) {
	if !s.peopleReady(w) {
		return
	}
	writeJSON(w, 200, s.Engine.People.Stats(r.Context(), s.facilitiesOf(p)))
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// telegramTest (amministratore): manda subito il riepilogo sul bot Telegram, per provare la configurazione.
func (s *Server) telegramTest(w http.ResponseWriter, r *http.Request, p principal) {
	if !p.user.IsAdmin {
		writeErr(w, 403, "solo amministratore")
		return
	}
	if s.Engine.Telegram == nil {
		writeErr(w, 400, "Telegram non configurato (TELEGRAM_TOKEN, TELEGRAM_CHAT_ID)")
		return
	}
	if err := s.Engine.Telegram.SendNow(r.Context(), s.Engine.Summary()); err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}
