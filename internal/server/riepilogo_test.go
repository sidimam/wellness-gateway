package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/posture"
)

func summaryReq(h http.Handler, remote, auth string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, "/api/sicurezza/riepilogo", nil)
	r.RemoteAddr = remote
	r.Host = "192.168.0.100:8585" // come lo chiama Homepage da Unraid
	if auth != "" {
		r.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// Riepilogo per Homepage (0.2.20): 404 senza POSTURE_TOKEN, 401 con token sbagliato o assente, 200 con i soli campi
// del contratto e gli stessi numeri di /api/v1/security.
func TestSecuritySummary(t *testing.T) {
	s, h := testServer(t)
	addUser(t, s, "admin", "password-lunga-1", true)
	const lan = "192.168.0.100:40000"

	if w := summaryReq(h, lan, "Bearer qualcosa"); w.Code != 404 {
		t.Fatalf("senza POSTURE_TOKEN: %d, atteso 404", w.Code)
	}

	s.PostureToken = "token-di-prova-0123456789abcdef"
	if w := summaryReq(h, lan, "Bearer sbagliato"); w.Code != 401 {
		t.Fatalf("token sbagliato: %d, atteso 401", w.Code)
	}
	if w := summaryReq(h, lan, ""); w.Code != 401 {
		t.Fatalf("senza Authorization: %d, atteso 401", w.Code)
	}
	if w := summaryReq(h, lan, s.PostureToken); w.Code != 401 { // senza «Bearer »
		t.Fatalf("token senza Bearer: %d, atteso 401", w.Code)
	}

	w := summaryReq(h, "192.168.0.101:40000", "Bearer "+s.PostureToken)
	if w.Code != 200 {
		t.Fatalf("token giusto: %d %s", w.Code, w.Body)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type %q", ct)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control %q, atteso no-store", cc)
	}
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if got, want := strings.Join(keys, ","), "app,attenzione,livello,ok,problemi,punteggio,quando,versione"; got != want {
		t.Fatalf("campi %s, attesi %s", got, want)
	}
	if m["app"] != "Wellness Gateway" || m["versione"] != Version {
		t.Errorf("app/versione: %v %v", m["app"], m["versione"])
	}
	if _, err := time.Parse(time.RFC3339, m["quando"].(string)); err != nil || !strings.HasSuffix(m["quando"].(string), "Z") {
		t.Errorf("quando %v", m["quando"])
	}
	// Stesso calcolo della card: confronto con posture.Evaluate sugli stessi fatti.
	rep := posture.Evaluate(s.postureFacts(httptest.NewRequest(http.MethodGet, "/", nil)), time.Now())
	if int(m["punteggio"].(float64)) != rep.Score || m["livello"] != rep.Level ||
		int(m["ok"].(float64)) != rep.Counts[posture.OK] || int(m["attenzione"].(float64)) != rep.Counts[posture.Warn] ||
		int(m["problemi"].(float64)) != rep.Counts[posture.Risk] {
		t.Errorf("riepilogo %v diverso dalla card: %d %s %v", m, rep.Score, rep.Level, rep.Counts)
	}
	if n := int(m["ok"].(float64) + m["attenzione"].(float64) + m["problemi"].(float64)); n != len(rep.Checks) {
		t.Errorf("conteggi %d, controlli %d", n, len(rep.Checks))
	}

	// Il token apre solo questo endpoint.
	r := httptest.NewRequest(http.MethodGet, "/api/v1/security", nil)
	r.Header.Set("Authorization", "Bearer "+s.PostureToken)
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, r)
	if w2.Code != 401 {
		t.Errorf("/api/v1/security con POSTURE_TOKEN: %d, atteso 401", w2.Code)
	}
}

// I 401 contano nel blocco per indirizzo: al quinto errore anche il token giusto riceve 429 per 15 minuti.
func TestSecuritySummaryLockout(t *testing.T) {
	s, h := testServer(t)
	s.PostureToken = "token-di-prova-0123456789abcdef"
	const ip = "192.168.0.60:1234"
	for i := 0; i < ipFailLimit; i++ {
		if w := summaryReq(h, ip, "Bearer no"); w.Code != 401 {
			t.Fatalf("tentativo %d: %d", i+1, w.Code)
		}
	}
	if w := summaryReq(h, ip, "Bearer "+s.PostureToken); w.Code != 429 {
		t.Fatalf("dopo %d errori: %d, atteso 429", ipFailLimit, w.Code)
	}
	if w := summaryReq(h, "192.168.0.61:1234", "Bearer "+s.PostureToken); w.Code != 200 {
		t.Fatalf("altro indirizzo: %d, atteso 200", w.Code)
	}
}
