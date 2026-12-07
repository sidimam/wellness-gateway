package server

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
)

// 0.2.24: la campanella accanto a Registro. Il livello peggiore delle righe visibili dopo since (al più 24 ore),
// con i conteggi e la riga più recente; le righe di profili non visibili e quelle generali (per chi non è
// amministratore) non contano.
func TestLogSummary(t *testing.T) {
	s, h := testServer(t)
	usr := addUser(t, s, "utente", "password-2", false)
	adm := addUser(t, s, "capo", "password-3", true)
	now := time.Now()
	_ = s.Store.Update(func(st *model.State) error {
		st.Profiles = []model.Profile{{ID: "p1", UserID: usr.ID, Label: "Daniela", FacilityID: "wt", OwnerUserIDs: []string{usr.ID}},
			{ID: "p2", UserID: adm.ID, Label: "Altro", FacilityID: "wt", OwnerUserIDs: []string{adm.ID}}}
		st.Log = []model.LogLine{
			{Time: now.Add(-1 * time.Minute), Level: "info", ProfileID: "p1", Text: "lettura"},
			{Time: now.Add(-10 * time.Minute), Level: "warn", ProfileID: "p1", Text: "rete lenta"},
			{Time: now.Add(-2 * time.Hour), Level: "error", ProfileID: "p2", Text: "errore di un altro profilo"},
			{Time: now.Add(-3 * time.Hour), Level: "error", Text: "errore generale"},
			{Time: now.Add(-30 * time.Hour), Level: "error", ProfileID: "p1", Text: "errore vecchio"},
		}
		return nil
	})
	get := func(tok, since string, want int) map[string]any {
		q := ""
		if since != "" {
			q = "?since=" + url.QueryEscape(since)
		}
		r := httptest.NewRequest("GET", "/api/v1/log/summary"+q, nil)
		r.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("since %q: %d %s", since, w.Code, w.Body.String())
		}
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	ut := s.issueDevice(usr.ID, "Web UI", false)
	at := s.issueDevice(adm.ID, "Web UI", false)
	// utente: vede solo p1, niente righe generali; l'errore di 30 ore fa è fuori dalla finestra
	if out := get(ut, "", 200); out["level"] != "warn" || out["warnings"].(float64) != 1 || out["errors"].(float64) != 0 {
		t.Fatalf("utente: %v", out)
	} else if l := out["latest"].(map[string]any); l["text"] != "rete lenta" {
		t.Fatalf("utente, latest: %v", l)
	}
	// amministratore: vede tutto, quindi c'è un errore
	if out := get(at, "", 200); out["level"] != "error" || out["errors"].(float64) != 2 || out["warnings"].(float64) != 1 {
		t.Fatalf("admin: %v", out)
	} else if l := out["latest"].(map[string]any); l["text"] != "rete lenta" {
		t.Fatalf("admin, latest (la più recente tra avvisi ed errori): %v", l)
	}
	// Registro aperto 5 minuti fa: l'avviso di 10 minuti fa è già visto
	if out := get(ut, now.Add(-5*time.Minute).Format(time.RFC3339), 200); out["level"] != "info" || out["latest"] != nil {
		t.Fatalf("visto: %v", out)
	}
	// since più vecchio di 24 ore: conta lo stesso solo l'ultimo giorno
	if out := get(ut, now.Add(-72*time.Hour).Format(time.RFC3339), 200); out["errors"].(float64) != 0 {
		t.Fatalf("since vecchio: %v", out)
	}
	// since nel futuro (orologio avanti): niente, ma nessun errore
	if out := get(ut, now.Add(time.Hour).Format(time.RFC3339), 200); out["level"] != "info" {
		t.Fatalf("since futuro: %v", out)
	}
	get(ut, "ieri", 400)
}
