package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/posture"
)

// Livello di sicurezza (0.2.14): GET /api/v1/security raccoglie i fatti veri e li passa a posture.Evaluate.

var uaBuild = regexp.MustCompile(`Wellness(?:%20| )?Booking[^/\s]*/(\d+)`)

// appBuild legge la build dell'app dallo User-Agent di URLSession («Wellness%20Booking/27 CFNetwork/… Darwin/…»).
func appBuild(ua string) int {
	m := uaBuild.FindStringSubmatch(ua)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func (s *Server) security(w http.ResponseWriter, r *http.Request, p principal) {
	if !p.user.IsAdmin {
		writeErr(w, 403, "riservato all'amministratore")
		return
	}
	writeJSON(w, 200, posture.Evaluate(s.postureFacts(r), time.Now()))
}

func (s *Server) postureFacts(r *http.Request) posture.Facts {
	f := posture.Facts{Version: Version, TrustProxy: s.TrustProxy}
	var devices []model.Device
	users := map[string]string{}
	s.Store.Read(func(st *model.State) {
		f.Users = len(st.Users)
		devices = append(devices, st.Devices...)
		for _, u := range st.Users {
			users[u.ID] = u.Username
		}
	})

	// Blocco dei tentativi: si prova la regola vera con una richiesta dalla LAN che finge un altro indirizzo.
	fake := http.Header{}
	fake.Set("CF-Connecting-IP", "203.0.113.7")
	ip, _, _, _ := proxiedIP(s.TrustProxy, s.TrustedProxies, "192.168.0.50:50000", fake)
	f.LANHeaderBelieved = ip == "203.0.113.7"
	// ... e il blocco per nome utente con errori da indirizzi diversi (stesse funzioni del login, su una mappa a parte).
	m := map[string]*loginFail{}
	now := time.Now()
	for i := 0; i < userFailLimit; i++ {
		fail(m, "prova", userFailLimit, now)
	}
	f.UserLockWorks = locked(m, "prova", now)
	// Sessioni della web UI: prova sulla regola vera, senza toccare lo stato.
	f.WebIdle = WebIdle
	f.WebIdleWorks = webExpired(model.Device{Web: true, LastSeen: now.Add(-WebIdle - time.Minute)}, now) &&
		!webExpired(model.Device{Web: true, LastSeen: now.Add(-time.Minute)}, now) &&
		!webExpired(model.Device{SelfOnly: true, LastSeen: now.AddDate(-1, 0, 0)}, now)
	for _, d := range devices {
		if webExpired(d, now) {
			f.WebStale++
		} else if d.Web {
			f.WebOpen++
		}
	}
	s.mu.Lock()
	f.ProxyTrustedPeer, f.ProxyTrustedAt = s.proxy.trustedPeer, s.proxy.trustedAt
	f.ProxyIgnoredPeer, f.ProxyIgnored = s.proxy.ignoredPeer, s.proxy.ignored
	s.mu.Unlock()

	// Header: una richiesta vera alla pagina principale.
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	h := rec.Header()
	f.Headers.Frame = h.Get("X-Frame-Options") == "DENY"
	f.Headers.NoSniff = h.Get("X-Content-Type-Options") == "nosniff"
	f.Headers.CSP = h.Get("Content-Security-Policy") != ""
	f.Timeouts.Read, f.Timeouts.Write, f.Timeouts.Idle = s.HTTPTimeouts.Read, s.HTTPTimeouts.Write, s.HTTPTimeouts.Idle

	if db := s.Engine.People; db != nil {
		f.PeopleReady = true
		ms, err := db.Members(r.Context(), nil, "", 5)
		f.PeopleLeak = err == nil && len(ms) > 0
		f.PeopleMembers = db.MemberCount(r.Context())
	}
	if tg := s.Engine.Telegram; tg != nil {
		f.TelegramOn = true
		f.TelegramRedacted = tg.SelfTest()
	}

	f.KeySource, f.KeyEnvLen, f.KeyFile = s.Store.KeyInfo()
	if plainDev, nDev, plainMW, noAAD, err := s.Store.AtRest(); err == nil {
		f.TokensHashed = nDev == 0 || plainDev == 0
		f.PlainMWTokens, f.NoAAD = plainMW, noAAD
	}
	if s.ConfigDir != "" {
		f.Files = append(f.Files, posture.FileFact("state.json", s.Store.Path()))
		if f.KeyFile {
			f.Files = append(f.Files, posture.FileFact("secret.key", filepath.Join(s.ConfigDir, "secret.key")))
		}
		if f.PeopleReady {
			f.Files = append(f.Files, posture.FileFact("people.db", filepath.Join(s.ConfigDir, "people.db")))
		}
	}
	if s.APNSKeyPath != "" {
		k := posture.FileFact(filepath.Base(s.APNSKeyPath), s.APNSKeyPath)
		f.APNSKey = &k
	}

	posture.ReadSystem(&f)
	for _, d := range devices {
		f.Devices = append(f.Devices, posture.Device{Name: d.Name, User: users[d.UserID], App: d.SelfOnly && !d.Web, LastSeen: d.LastSeen, Build: d.AppBuild})
	}
	return f
}

// Riepilogo per Homepage (0.2.20, 7/12/2026): GET /api/sicurezza/riepilogo con «Authorization: Bearer <POSTURE_TOKEN>».
// Contratto comune ai servizi di casa (RepoCasa docs/sicurezza/riepilogo-homepage.md): stesso calcolo di
// /api/v1/security, ma solo i numeri, senza titoli, dettagli o rimedi. Il token apre solo questo endpoint.
//   - POSTURE_TOKEN vuoto: l'endpoint non esiste (404);
//   - token assente o sbagliato: 401, confronto a tempo costante, e conta come errore nel blocco per indirizzo del
//     login (5 errori → 15 minuti di blocco, 429 come per il login).

type securitySummary struct {
	App      string `json:"app"`
	Version  string `json:"versione"`
	Score    int    `json:"punteggio"`
	Level    string `json:"livello"`
	OK       int    `json:"ok"`
	Warn     int    `json:"attenzione"`
	Problems int    `json:"problemi"`
	At       string `json:"quando"`
}

func (s *Server) securitySummary(w http.ResponseWriter, r *http.Request) {
	if s.PostureToken == "" {
		http.NotFound(w, r)
		return
	}
	ip := s.clientIP(r)
	now := time.Now()
	s.mu.Lock()
	blocked := locked(s.failures, ip, now)
	s.mu.Unlock()
	if blocked {
		w.Header().Set("Retry-After", "900")
		writeErr(w, 429, "troppi tentativi: riprova tra 15 minuti")
		return
	}
	got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	// Impronte di lunghezza fissa: il confronto non rivela nemmeno la lunghezza del token.
	a, b := sha256.Sum256([]byte(strings.TrimSpace(got))), sha256.Sum256([]byte(s.PostureToken))
	if !ok || subtle.ConstantTimeCompare(a[:], b[:]) != 1 {
		s.mu.Lock()
		fail(s.failures, ip, ipFailLimit, now)
		s.mu.Unlock()
		w.Header().Set("WWW-Authenticate", `Bearer realm="wellness-gateway"`)
		writeErr(w, 401, "non autenticato")
		return
	}
	rep := posture.Evaluate(s.postureFacts(r), now)
	writeJSON(w, 200, securitySummary{
		App: "Wellness Gateway", Version: rep.Version, Score: rep.Score, Level: rep.Level,
		OK: rep.Counts[posture.OK], Warn: rep.Counts[posture.Warn], Problems: rep.Counts[posture.Risk],
		At: rep.At.UTC().Format(time.RFC3339),
	})
}
