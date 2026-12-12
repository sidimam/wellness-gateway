package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/oidc"
	"github.com/sidimam/wellness-gateway/internal/oidc/oidctest"
	"github.com/sidimam/wellness-gateway/internal/store"
)

// richiesta da internet: arriva da cloudflared (rete Docker) con CF-Connecting-IP, sull'host pubblico
func fromCF(r *http.Request) *http.Request {
	r.RemoteAddr = "172.17.0.1:5000"
	r.Header.Set("CF-Connecting-IP", "203.0.113.7")
	r.Host = "booking.example.it"
	return r
}

// richiesta di casa: diretta da un indirizzo della LAN
func fromLAN(r *http.Request) *http.Request {
	r.RemoteAddr = "192.168.0.42:5000"
	r.Host = "192.168.0.100:8585"
	return r
}

func oidcServer(t *testing.T) (*Server, http.Handler, *oidctest.Fake) {
	t.Helper()
	s, _ := testServer(t)
	s.PublicURL = "https://booking.example.it"
	f := oidctest.New()
	t.Cleanup(f.Close)
	f.Redirects = []string{"https://booking.example.it/auth/oidc/callback", "http://192.168.0.100:8585/auth/oidc/callback"}
	s.OIDC = oidc.New(f.URL, f.ClientID, f.Secret)
	return s, s.Handler(), f
}

func serve(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// giro completo nel «browser»: start → Pocket ID finto → callback; restituisce la Location finale.
func runFlow(t *testing.T, h http.Handler, side func(*http.Request) *http.Request, start string) string {
	t.Helper()
	w := serve(h, side(httptest.NewRequest("GET", start, nil)))
	if w.Code != http.StatusFound {
		t.Fatalf("start %s: %d %s", start, w.Code, w.Body.String())
	}
	var cookie *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == oidcCookie {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("start senza cookie del giro")
	}
	cl := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cl.Get(w.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	back, _ := url.Parse(resp.Header.Get("Location"))
	if back.Path != "/auth/oidc/callback" {
		t.Fatalf("Pocket ID non torna al gateway: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
	r := side(httptest.NewRequest("GET", back.RequestURI(), nil))
	r.AddCookie(cookie)
	w = serve(h, r)
	if w.Code != http.StatusFound {
		t.Fatalf("callback: %d %s", w.Code, w.Body.String())
	}
	return w.Header().Get("Location")
}

func TestPasswordOnlyAtHome(t *testing.T) {
	if testing.Short() {
		t.Skip("PBKDF2")
	}
	s, h, _ := oidcServer(t)
	addUser(t, s, "simone", "giusta-123", true)
	if c := login(h, "192.168.0.42:1", "", "simone", "giusta-123"); c != 200 {
		t.Fatalf("password in casa: %d", c)
	}
	if c := login(h, "10.253.0.2:1", "", "simone", "giusta-123"); c != 200 {
		t.Fatalf("password in VPN: %d", c)
	}
	if c := login(h, "172.17.0.1:1", "203.0.113.7", "simone", "giusta-123"); c != 403 {
		t.Fatalf("password da internet: %d, atteso 403", c)
	}
	// stato per la pagina di accesso
	status := func(side func(*http.Request) *http.Request) map[string]any {
		var m map[string]any
		_ = json.Unmarshal(serve(h, side(httptest.NewRequest("GET", "/api/v1/setup", nil))).Body.Bytes(), &m)
		return m
	}
	if m := status(fromCF); m["oidc"] != true || m["passwordLogin"] != false || m["fromInternet"] != true {
		t.Fatalf("setup da internet: %v", m)
	}
	if m := status(fromLAN); m["passwordLogin"] != true || m["fromInternet"] != false {
		t.Fatalf("setup in casa: %v", m)
	}
	// senza Pocket ID configurato la password vale anche da internet (nessuno resta chiuso fuori)
	s.OIDC = nil
	if c := login(h, "172.17.0.1:1", "203.0.113.8", "simone", "giusta-123"); c != 200 {
		t.Fatalf("senza Pocket ID da internet: %d", c)
	}
}

func TestOIDCLinkAndLogin(t *testing.T) {
	s, h, f := oidcServer(t)
	u := addUser(t, s, "simone", "giusta-123", true)
	other := addUser(t, s, "daniela", "altra-1234", false)
	tok := s.issueDevice(u.ID, "Web UI", false)

	// prima del collegamento: Pocket ID non porta a nessun utente
	verifier := oidc.Random(32)
	loc := runFlow(t, h, fromCF, "/auth/oidc/start?client=web&challenge="+oidc.Challenge(verifier))
	if !strings.HasPrefix(loc, "/?oidc_error=") {
		t.Fatalf("account non collegato: %s", loc)
	}

	// collegamento dalla sessione aperta (in casa: il ritorno va sull'indirizzo di casa)
	r := fromLAN(httptest.NewRequest("POST", "/api/v1/me/oidc/link", strings.NewReader(`{"client":"web"}`)))
	r.Header.Set("Authorization", "Bearer "+tok)
	w := serve(h, r)
	var link struct{ Path string }
	_ = json.Unmarshal(w.Body.Bytes(), &link)
	if w.Code != 200 || !strings.HasPrefix(link.Path, "/auth/oidc/start?ticket=") {
		t.Fatalf("link: %d %s", w.Code, w.Body.String())
	}
	if loc := runFlow(t, h, fromLAN, link.Path); loc != "/?oidc_linked=1" {
		t.Fatalf("collegamento: %s", loc)
	}
	// il biglietto vale una volta sola
	if w := serve(h, fromLAN(httptest.NewRequest("GET", link.Path, nil))); !strings.Contains(w.Header().Get("Location"), "oidc_error") {
		t.Fatalf("biglietto riusato: %d %s", w.Code, w.Header().Get("Location"))
	}
	s.Store.Read(func(st *model.State) {
		for _, x := range st.Users {
			if x.ID == u.ID && x.OIDCSub != "sub-simone" {
				t.Errorf("sub non salvato: %q", x.OIDCSub)
			}
		}
	})
	// il collegamento resta dopo un riavvio (stato riletto dal disco)
	st2, err := store.Open(s.ConfigDir)
	if err != nil {
		t.Fatal(err)
	}
	st2.Read(func(st *model.State) {
		for _, x := range st.Users {
			if x.ID == u.ID && x.OIDCSub != "sub-simone" {
				t.Errorf("sub perso al riavvio: %q", x.OIDCSub)
			}
		}
	})
	// il sub non esce nelle risposte
	r = httptest.NewRequest("GET", "/api/v1/me", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	if body := serve(h, r).Body.String(); strings.Contains(body, "sub-simone") || !strings.Contains(body, `"oidcLinked":true`) {
		t.Fatalf("me: %s", body)
	}

	// accesso dal web da internet
	verifier = oidc.Random(32)
	loc = runFlow(t, h, fromCF, "/auth/oidc/start?client=web&challenge="+oidc.Challenge(verifier))
	if !strings.HasPrefix(loc, "/?oidc_code=") {
		t.Fatalf("accesso web: %s", loc)
	}
	code := strings.TrimPrefix(loc, "/?oidc_code=")
	exchange := func(code, verifier string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"code": code, "verifier": verifier, "deviceName": "Safari"})
		return serve(h, fromCF(httptest.NewRequest("POST", "/api/v1/auth/oidc/exchange", strings.NewReader(string(body)))))
	}
	if w := exchange(code, "verificatore-sbagliato"); w.Code != 401 {
		t.Fatalf("verificatore sbagliato: %d", w.Code)
	}
	// il codice è bruciato anche dal tentativo sbagliato: serve un giro nuovo
	loc = runFlow(t, h, fromCF, "/auth/oidc/start?client=web&challenge="+oidc.Challenge(verifier))
	code = strings.TrimPrefix(loc, "/?oidc_code=")
	w = exchange(code, verifier)
	var out struct {
		Token    string
		SelfOnly bool
		User     map[string]any
	}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if w.Code != 200 || out.Token == "" || out.SelfOnly || out.User["username"] != "simone" {
		t.Fatalf("scambio web: %d %s", w.Code, w.Body.String())
	}
	if w := exchange(code, verifier); w.Code != 401 {
		t.Fatalf("codice riusato: %d", w.Code)
	}

	// accesso dall'app: ritorno sullo schema dell'app, dispositivo «solo il proprio profilo»
	verifier = oidc.Random(32)
	loc = runFlow(t, h, fromCF, "/auth/oidc/start?client=app&challenge="+oidc.Challenge(verifier))
	if !strings.HasPrefix(loc, appCallback+"?code=") {
		t.Fatalf("accesso app: %s", loc)
	}
	pu, _ := url.Parse(loc)
	w = exchange(pu.Query().Get("code"), verifier)
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if w.Code != 200 || !out.SelfOnly {
		t.Fatalf("scambio app: %d %s", w.Code, w.Body.String())
	}

	// lo stesso account Pocket ID non si collega a un secondo utente
	tok2 := s.issueDevice(other.ID, "iPhone", true)
	r = fromCF(httptest.NewRequest("POST", "/api/v1/me/oidc/link", strings.NewReader(`{"client":"app"}`)))
	r.Header.Set("Authorization", "Bearer "+tok2)
	_ = json.Unmarshal(serve(h, r).Body.Bytes(), &link)
	if loc := runFlow(t, h, fromCF, link.Path); !strings.HasPrefix(loc, appCallback+"?error=") {
		t.Fatalf("doppio collegamento: %s", loc)
	}
	f.SetSub("sub-daniela")
	r = fromCF(httptest.NewRequest("POST", "/api/v1/me/oidc/link", strings.NewReader(`{"client":"app"}`)))
	r.Header.Set("Authorization", "Bearer "+tok2)
	_ = json.Unmarshal(serve(h, r).Body.Bytes(), &link)
	if loc := runFlow(t, h, fromCF, link.Path); loc != appCallback+"?linked=1" {
		t.Fatalf("collegamento di daniela: %s", loc)
	}

	// scollegare: poi Pocket ID non porta più all'utente
	r = httptest.NewRequest("DELETE", "/api/v1/me/oidc", nil)
	r.Header.Set("Authorization", "Bearer "+tok2)
	if w := serve(h, r); w.Code != 200 {
		t.Fatalf("scollega: %d", w.Code)
	}
	loc = runFlow(t, h, fromCF, "/auth/oidc/start?client=web&challenge="+oidc.Challenge(verifier))
	if !strings.HasPrefix(loc, "/?oidc_error=") {
		t.Fatalf("dopo lo scollegamento: %s", loc)
	}
}

func TestOIDCCallbackGuards(t *testing.T) {
	_, h, _ := oidcServer(t)
	// sfida mancante o client sbagliato
	if w := serve(h, fromCF(httptest.NewRequest("GET", "/auth/oidc/start?client=web", nil))); w.Code != 400 {
		t.Fatalf("senza sfida: %d", w.Code)
	}
	if w := serve(h, fromCF(httptest.NewRequest("GET", "/auth/oidc/start?client=x&challenge="+oidc.Challenge("v"), nil))); w.Code != 400 {
		t.Fatalf("client sbagliato: %d", w.Code)
	}
	// ritorno con uno state sconosciuto
	if w := serve(h, fromCF(httptest.NewRequest("GET", "/auth/oidc/callback?code=x&state=y", nil))); !strings.Contains(w.Header().Get("Location"), "oidc_error") {
		t.Fatalf("state sconosciuto: %s", w.Header().Get("Location"))
	}
	// ritorno senza il cookie del browser che ha iniziato
	w := serve(h, fromCF(httptest.NewRequest("GET", "/auth/oidc/start?client=web&challenge="+oidc.Challenge("v"), nil)))
	au, _ := url.Parse(w.Header().Get("Location"))
	if au.Query().Get("redirect_uri") != "https://booking.example.it/auth/oidc/callback" {
		t.Fatalf("ritorno da internet: %s", au.Query().Get("redirect_uri"))
	}
	state := au.Query().Get("state")
	if w := serve(h, fromCF(httptest.NewRequest("GET", "/auth/oidc/callback?code=x&state="+state, nil))); !strings.Contains(w.Header().Get("Location"), "altro+browser") {
		t.Fatalf("senza cookie: %s", w.Header().Get("Location"))
	}
	// senza Pocket ID le pagine non esistono
	s2, _ := testServer(t)
	if w := serve(s2.Handler(), httptest.NewRequest("GET", "/auth/oidc/start?client=web&challenge="+oidc.Challenge("v"), nil)); w.Code != 404 {
		t.Fatalf("start senza Pocket ID: %d", w.Code)
	}
}
