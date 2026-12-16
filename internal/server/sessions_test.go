package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/store"
)

// 0.2.29: una sessione della web UI scade dopo WebIdle senza uso; i dispositivi dell'app no.

func setLastSeen(s *Server, tok string, at time.Time) {
	h := store.HashToken(tok)
	_ = s.Store.Update(func(st *model.State) error {
		for i := range st.Devices {
			if st.Devices[i].Token == h {
				st.Devices[i].LastSeen = at
			}
		}
		return nil
	})
}

func lastSeen(s *Server, tok string) (time.Time, bool) {
	h := store.HashToken(tok)
	var at time.Time
	ok := false
	s.Store.Read(func(st *model.State) {
		for _, d := range st.Devices {
			if d.Token == h {
				at, ok = d.LastSeen, true
			}
		}
	})
	return at, ok
}

func me(h http.Handler, tok string, auto bool) int {
	r := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	if auto {
		r.Header.Set("X-WG-Auto", "1")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

func TestWebSessionExpiresAppDoesNot(t *testing.T) {
	s, h := testServer(t)
	u := addUser(t, s, "admin", "password-1", true)
	web := s.issueDevice(u.ID, "Web UI", false)
	app := s.issueDevice(u.ID, "iPhone", true)
	setLastSeen(s, web, time.Now().Add(-WebIdle-time.Minute))
	setLastSeen(s, app, time.Now().AddDate(-1, 0, 0))
	if c := me(h, web, false); c != 401 {
		t.Fatalf("sessione web ferma da più di %s: %d, voluto 401", WebIdle, c)
	}
	if _, ok := lastSeen(s, web); ok {
		t.Fatal("la sessione web scaduta deve sparire dallo stato")
	}
	if c := me(h, app, false); c != 200 {
		t.Fatalf("l'app ferma da un anno resta collegata: %d", c)
	}
}

func TestWebSessionAutoRequestsDoNotExtend(t *testing.T) {
	s, h := testServer(t)
	u := addUser(t, s, "admin", "password-1", true)
	web := s.issueDevice(u.ID, "Web UI", false)
	old := time.Now().Add(-WebIdle + time.Hour).Truncate(time.Second)
	setLastSeen(s, web, old)
	if c := me(h, web, true); c != 200 {
		t.Fatalf("richiesta automatica entro %s: %d", WebIdle, c)
	}
	if at, _ := lastSeen(s, web); !at.Equal(old) {
		t.Fatalf("una richiesta automatica non deve allungare la sessione: %v → %v", old, at)
	}
	if c := me(h, web, false); c != 200 {
		t.Fatalf("richiesta della persona: %d", c)
	}
	if at, _ := lastSeen(s, web); time.Since(at) > time.Minute {
		t.Fatalf("una richiesta della persona deve allungare la sessione: %v", at)
	}
	// l'app manda X-WG-Auto? Non conta: per i dispositivi dell'app ogni richiesta aggiorna l'ultimo accesso
	app := s.issueDevice(u.ID, "iPhone", true)
	setLastSeen(s, app, old)
	_ = me(h, app, true)
	if at, _ := lastSeen(s, app); at.Equal(old) {
		t.Fatal("dispositivo dell'app: ultimo accesso non aggiornato")
	}
}

func TestLoginAndPocketIDMarkWebSessions(t *testing.T) {
	s, h := testServer(t)
	addUser(t, s, "simone", "password-1", true)
	for _, c := range []struct {
		body string
		web  bool
	}{
		{`{"username":"simone","password":"password-1","deviceName":"Web UI"}`, true},
		{`{"username":"simone","password":"password-1","deviceName":"iPhone","selfOnly":true}`, false},
	} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(c.body))
		r.RemoteAddr = "192.168.0.20:5000"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("login %s: %d %s", c.body, w.Code, w.Body.String())
		}
	}
	var webs, apps int
	s.Store.Read(func(st *model.State) {
		for _, d := range st.Devices {
			switch {
			case d.Web && !d.SelfOnly && d.Name == "Web UI":
				webs++
			case !d.Web && d.SelfOnly && d.Name == "iPhone":
				apps++
			}
		}
	})
	if webs != 1 || apps != 1 {
		t.Fatalf("web %d, app %d: voluto 1 e 1", webs, apps)
	}
}

func TestPruneWebSessions(t *testing.T) {
	s, _ := testServer(t)
	u := addUser(t, s, "admin", "password-1", true)
	oldWeb := s.issueDevice(u.ID, "Web UI", false)
	newWeb := s.issueDevice(u.ID, "Web UI (Pocket ID)", false)
	oldApp := s.issueDevice(u.ID, "iPhone", true)
	setLastSeen(s, oldWeb, time.Now().Add(-WebIdle-time.Minute))
	setLastSeen(s, oldApp, time.Now().AddDate(0, -3, 0))
	if n := s.PruneWebSessions(time.Now()); n != 1 {
		t.Fatalf("tolte %d, voluta 1", n)
	}
	for tok, want := range map[string]bool{oldWeb: false, newWeb: true, oldApp: true} {
		if _, ok := lastSeen(s, tok); ok != want {
			t.Fatalf("dopo la pulizia: presente=%v, voluto %v", ok, want)
		}
	}
	if n := s.PruneWebSessions(time.Now()); n != 0 {
		t.Fatalf("seconda pulizia: %d", n)
	}
}

func TestSecurityShowsWebSessions(t *testing.T) {
	s, _ := testServer(t)
	u := addUser(t, s, "admin", "password-1", true)
	s.issueDevice(u.ID, "Web UI", false)
	stale := s.issueDevice(u.ID, "Web UI", false)
	setLastSeen(s, stale, time.Now().Add(-WebIdle-time.Hour))
	f := s.postureFacts(httptest.NewRequest(http.MethodGet, "/api/v1/security", nil))
	if f.WebIdle != WebIdle || !f.WebIdleWorks || f.WebOpen != 1 || f.WebStale != 1 {
		t.Fatalf("fatti: idle %s, prova %v, aperte %d, scadute %d", f.WebIdle, f.WebIdleWorks, f.WebOpen, f.WebStale)
	}
}
