package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/engine"
	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/posture"
	"github.com/sidimam/wellness-gateway/internal/store"
)

func testServer(t *testing.T) (*Server, http.Handler) {
	t.Helper()
	t.Setenv("WG_SECRET_KEY", "")
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s := New(st, engine.New(st, nil), true, false, "")
	s.ConfigDir = dir
	return s, s.Handler()
}

func addUser(t *testing.T, s *Server, name, pw string, admin bool) model.User {
	t.Helper()
	h, salt, err := store.HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	u := model.User{ID: store.NewID(), Username: name, PasswordHash: h, Salt: salt, IsAdmin: admin, CreatedAt: time.Now()}
	_ = s.Store.Update(func(st *model.State) error { st.Users = append(st.Users, u); return nil })
	return u
}

func login(h http.Handler, remote, cf, user, pw string) int {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(fmt.Sprintf(`{"username":%q,"password":%q}`, user, pw)))
	r.RemoteAddr = remote
	if cf != "" {
		r.Header.Set("CF-Connecting-IP", cf)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

// M1 (0.2.14): gli header del proxy contano solo dalle reti fidate (cloudflared sulla rete Docker, loopback).
func TestProxiedIP(t *testing.T) {
	nets, err := ParseCIDRs(DefaultTrustedProxies)
	if err != nil {
		t.Fatal(err)
	}
	h := http.Header{}
	h.Set("CF-Connecting-IP", "203.0.113.9")
	cases := []struct {
		trust  bool
		remote string
		want   string
	}{
		{false, "172.17.0.5:1000", "172.17.0.5"},    // TRUST_PROXY spento
		{true, "172.17.0.5:1000", "203.0.113.9"},    // cloudflared sul bridge Docker
		{true, "127.0.0.1:1000", "203.0.113.9"},     // loopback
		{true, "192.168.0.50:1000", "192.168.0.50"}, // LAN: header falso ignorato
		{true, "[2001:db8::1]:1000", "2001:db8::1"},
	}
	for _, c := range cases {
		if got, _, _, _ := proxiedIP(c.trust, nets, c.remote, h); got != c.want {
			t.Errorf("trust=%v %s: %s, attesa %s", c.trust, c.remote, got, c.want)
		}
	}
	if _, err := ParseCIDRs("10.0.0.0/8, nonvalida"); err == nil {
		t.Error("CIDR non valido accettato")
	}
}

// M1: dalla LAN cambiare CF-Connecting-IP non azzera il blocco; 10 errori sullo stesso nome bloccano da ogni indirizzo.
func TestLoginLock(t *testing.T) {
	if testing.Short() {
		t.Skip("PBKDF2 da 600k iterazioni")
	}
	s, h := testServer(t)
	addUser(t, s, "mario", "giusta-123", true)
	for i := 0; i < ipFailLimit; i++ {
		if c := login(h, "192.168.0.50:1", fmt.Sprintf("198.51.100.%d", i), "mario", "sbagliata"); c != 401 {
			t.Fatalf("tentativo %d: %d", i, c)
		}
	}
	if c := login(h, "192.168.0.50:1", "198.51.100.99", "mario", "giusta-123"); c != 429 {
		t.Fatalf("LAN con header falso dopo 5 errori: %d, atteso 429", c)
	}
	// indirizzi diversi via cloudflared: blocco per nome utente al decimo errore
	s.mu.Lock()
	s.failures = map[string]*loginFail{}
	s.userFails = map[string]*loginFail{}
	s.mu.Unlock()
	for i := 0; i < userFailLimit; i++ {
		if c := login(h, "172.17.0.5:1", fmt.Sprintf("198.51.100.%d", i), "Mario", "sbagliata"); c != 401 {
			t.Fatalf("tentativo %d: %d", i, c)
		}
	}
	if c := login(h, "172.17.0.5:1", "198.51.100.200", "mario", "giusta-123"); c != 429 {
		t.Fatalf("nome utente bloccato: %d, atteso 429", c)
	}
	if c := login(h, "172.17.0.5:1", "198.51.100.201", "altro", "x"); c != 401 {
		t.Fatalf("un altro nome non è bloccato: %d", c)
	}
}

func TestFailMapCap(t *testing.T) {
	m := map[string]*loginFail{}
	now := time.Now()
	for i := 0; i < maxFailEntries+500; i++ {
		fail(m, fmt.Sprint(i), ipFailLimit, now.Add(-time.Hour))
	}
	fail(m, "nuovo", ipFailLimit, now)
	if len(m) > maxFailEntries {
		t.Fatalf("mappa oltre il tetto: %d", len(m))
	}
}

func TestAppBuild(t *testing.T) {
	for ua, want := range map[string]int{
		"Wellness%20Booking/27 CFNetwork/3826.400.120 Darwin/25.1.0": 27,
		"WellnessBookingWidget/26 CFNetwork/1 Darwin/25":             26,
		"Mozilla/5.0 (Macintosh) Safari/605.1.15":                    0,
		"": 0,
	} {
		if got := appBuild(ua); got != want {
			t.Errorf("%q: %d, atteso %d", ua, got, want)
		}
	}
}

// L'indicatore: solo amministratori; punteggio coerente con i fatti di un gateway appena configurato.
func TestSecurityEndpoint(t *testing.T) {
	s, h := testServer(t)
	s.HTTPTimeouts = HTTPTimeouts{Read: time.Second, Write: time.Second, Idle: time.Second}
	adm := addUser(t, s, "admin", "x", true)
	usr := addUser(t, s, "utente", "x", false)
	ta, tu := s.issueDevice(adm.ID, "Web UI", false), s.issueDevice(usr.ID, "Web UI", false)
	get := func(tok, ua string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/security", nil)
		r.Header.Set("Authorization", "Bearer "+tok)
		r.Header.Set("User-Agent", ua)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := get(tu, ""); w.Code != 403 {
		t.Fatalf("utente normale: %d", w.Code)
	}
	w := get(ta, "")
	if w.Code != 200 {
		t.Fatalf("admin: %d %s", w.Code, w.Body)
	}
	var rep posture.Report
	if err := json.Unmarshal(w.Body.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	byID := map[string]posture.Check{}
	for _, c := range rep.Checks {
		byID[c.ID] = c
	}
	for id, want := range map[string]string{"setup": posture.OK, "blocco": posture.OK, "header": posture.OK, "timeout": posture.OK,
		"chiave": posture.Warn, "token": posture.OK, "mwtoken": posture.OK, "aad": posture.OK, "file": posture.OK} {
		if byID[id].State != want {
			t.Errorf("%s: %s (%s), atteso %s", id, byID[id].State, byID[id].Detail, want)
		}
	}
	// la build dell'app viene letta dallo User-Agent
	tok := s.issueDevice(adm.ID, "iPhone", true)
	if w := get(tok, "Wellness%20Booking/26 CFNetwork/1 Darwin/25"); w.Code != 200 {
		t.Fatalf("admin dall'app: %d", w.Code)
	}
	var b int
	s.Store.Read(func(st *model.State) {
		for _, d := range st.Devices {
			if d.Token == store.HashToken(tok) {
				b = d.AppBuild
			}
		}
	})
	if b != 26 {
		t.Fatalf("build letta: %d", b)
	}
}

// 0.2.15: cambiando la propria password restano collegati solo il dispositivo in uso; reimpostandola l'amministratore,
// l'utente deve ricollegare tutti i suoi.
func TestPasswordChangeRevokes(t *testing.T) {
	s, h := testServer(t)
	adm := addUser(t, s, "admin", "vecchia-1", true)
	usr := addUser(t, s, "utente", "vecchia-2", false)
	a1, a2 := s.issueDevice(adm.ID, "Web UI", false), s.issueDevice(adm.ID, "iPhone", true)
	u1 := s.issueDevice(usr.ID, "iPhone", true)
	call := func(tok, method, path, body string) int {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := call(a1, "POST", "/api/v1/me/password", `{"oldPassword":"vecchia-1","newPassword":"nuova-123"}`); c != 200 {
		t.Fatalf("cambio password: %d", c)
	}
	if call(a1, "GET", "/api/v1/me", "") != 200 || call(a2, "GET", "/api/v1/me", "") != 401 {
		t.Fatal("dopo il cambio: deve restare solo il dispositivo in uso")
	}
	if c := call(a1, "POST", "/api/v1/users/"+usr.ID+"/password", `{"password":"reimpostata-1"}`); c != 200 {
		t.Fatalf("reimpostazione: %d", c)
	}
	if call(u1, "GET", "/api/v1/me", "") != 401 || call(a1, "GET", "/api/v1/me", "") != 200 {
		t.Fatal("dopo la reimpostazione: l'utente va ricollegato, l'amministratore no")
	}
	// stessa cosa dalla finestra dell'utente (PUT /users/{id} con la password)
	u2 := s.issueDevice(usr.ID, "Web UI", false)
	if c := call(a1, "PUT", "/api/v1/users/"+usr.ID, `{"displayName":"Utente"}`); c != 200 || call(u2, "GET", "/api/v1/me", "") != 200 {
		t.Fatal("senza password i dispositivi restano")
	}
	if c := call(a1, "PUT", "/api/v1/users/"+usr.ID, `{"password":"altra-123"}`); c != 200 || call(u2, "GET", "/api/v1/me", "") != 401 {
		t.Fatal("PUT /users con password: dispositivi non revocati")
	}
}
