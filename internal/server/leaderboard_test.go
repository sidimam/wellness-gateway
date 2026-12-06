package server

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/engine"
	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/people"
)

// 0.2.20: la classifica vuota dice com'è andata l'ultima lettura (mai letta, vuota, errore) invece di «la legge ogni ora».
func TestLeaderboardLastRead(t *testing.T) {
	s, h := testServer(t)
	db, err := people.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s.Engine.People = db
	usr := addUser(t, s, "utente", "password-2", false)
	_ = s.Store.Update(func(st *model.State) error {
		st.Profiles = []model.Profile{{ID: "p1", UserID: usr.ID, Label: "Daniela", FacilityID: "wt"}}
		return nil
	})
	tok := s.issueDevice(usr.ID, "Web UI", false)
	get := func(trend string) map[string]any {
		r := httptest.NewRequest("GET", "/api/v1/people/leaderboard?facility=wt&trend="+trend, nil)
		r.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", trend, w.Code, w.Body.String())
		}
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	if out := get("week"); out["lastRead"] != nil || len(out["entries"].([]any)) != 0 {
		t.Fatalf("mai letta: %v", out)
	}
	at := time.Date(2026, 12, 6, 16, 14, 0, 0, time.UTC)
	s.Engine.SetLeaderboardRead("wt", "week", engine.LeaderboardRead{At: at})
	s.Engine.SetLeaderboardRead("wt", "month", engine.LeaderboardRead{At: at, Error: "HTTP 500"})
	w := get("week")["lastRead"].(map[string]any)
	if w["at"] != "2026-12-06T16:14:00Z" || w["entries"].(float64) != 0 || w["error"] != nil {
		t.Fatalf("settimana vuota: %v", w)
	}
	if m := get("month")["lastRead"].(map[string]any); m["error"] != "HTTP 500" {
		t.Fatalf("mese con errore: %v", m)
	}
	if lr, ok := s.Engine.LastLeaderboardRead("altro", "week"); ok || !lr.At.IsZero() {
		t.Fatalf("centro mai letto: %v %v", lr, ok)
	}
}
