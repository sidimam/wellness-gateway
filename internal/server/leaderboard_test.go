package server

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/people"
)

// 0.2.24: il gateway non legge più la classifica MOVEs, ma /people/leaderboard resta per le build 26–30 dell'app:
// risponde 200 con entries vuote (mai null) e lastRead null, per settimana e mese.
func TestLeaderboardWithoutReads(t *testing.T) {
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
	for _, trend := range []string{"week", "month"} {
		r := httptest.NewRequest("GET", "/api/v1/people/leaderboard?facility=wt&trend="+trend, nil)
		r.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", trend, w.Code, w.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		entries, ok := out["entries"].([]any)
		if !ok || len(entries) != 0 {
			t.Fatalf("%s: entries %v", trend, out["entries"])
		}
		if v, present := out["lastRead"]; !present || v != nil {
			t.Fatalf("%s: lastRead %v (presente: %v)", trend, v, present)
		}
		if out["trend"] != trend {
			t.Fatalf("%s: trend %v", trend, out["trend"])
		}
	}
}
