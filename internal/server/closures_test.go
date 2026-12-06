package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/mywellness"
)

func TestClosuresAPI(t *testing.T) {
	s, h := testServer(t)
	adm := addUser(t, s, "admin", "password-1", true)
	usr := addUser(t, s, "utente", "password-2", false)
	_ = s.Store.Update(func(st *model.State) error {
		st.Profiles = []model.Profile{{ID: "p1", UserID: usr.ID, Label: "Daniela", FacilityID: "wt"}}
		return nil
	})
	aw, ai, ut := s.issueDevice(adm.ID, "Web UI", false), s.issueDevice(adm.ID, "iPhone", true), s.issueDevice(usr.ID, "iPhone", true)
	call := func(tok, method, path, body string) (int, map[string]any) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	day := time.Now().In(mywellness.Rome).AddDate(0, 0, 3).Format("2006-01-02")
	if c, _ := call(ut, "POST", "/api/v1/closures", `{"from":"`+day+`"}`); c != 403 {
		t.Fatalf("utente normale: %d", c)
	}
	c, out := call(ai, "POST", "/api/v1/closures", `{"from":"`+day+`","note":"Prova"}`) // amministratore dall'app: ammesso
	if c != 201 || out["facilityId"] != "wt" || out["source"] != "manual" {
		t.Fatalf("aggiunta: %d %v", c, out)
	}
	id, _ := out["id"].(string)
	if c, _ := call(aw, "POST", "/api/v1/closures", `{"from":"`+day+`"}`); c != 409 {
		t.Fatalf("doppione: %d", c)
	}
	for _, bad := range []string{`{"from":"8/12/2026"}`, `{"from":"2026-02-30"}`, `{"from":"2020-01-01"}`,
		`{"from":"` + day + `","to":"2020-01-01"}`, `{"from":"` + day + `","startTime":"25:00"}`,
		`{"from":"` + day + `","startTime":"14:00","endTime":"10:00"}`} {
		if c, _ := call(aw, "POST", "/api/v1/closures", bad); c != 400 {
			t.Errorf("%s: %d", bad, c)
		}
	}
	c, out = call(ut, "GET", "/api/v1/closures", "")
	if c != 200 || out["canEdit"] != false || len(out["closures"].([]any)) < 2 { // la nostra + le festività
		t.Fatalf("elenco: %d %v", c, out)
	}
	if c, _ := call(ut, "DELETE", "/api/v1/closures/"+id, ""); c != 403 {
		t.Fatal("utente normale non deve togliere")
	}
	if c, _ := call(aw, "DELETE", "/api/v1/closures/"+id, ""); c != 200 {
		t.Fatal("togliere")
	}
	if c, _ := call(aw, "DELETE", "/api/v1/closures/"+id, ""); c != 404 {
		t.Fatal("già tolta")
	}
	// festività nazionali: chiusure automatiche; togliere = segnare aperto, aggiungere = richiudere
	hol := model.ItalianHolidays(time.Now().AddDate(0, 0, 1), 365, mywellness.Rome)[0]
	if c, _ := call(aw, "POST", "/api/v1/closures", `{"from":"`+hol.Date+`"}`); c != 409 {
		t.Fatalf("festività già chiusa: %d", c)
	}
	if c, _ := call(aw, "DELETE", "/api/v1/closures/holiday-"+hol.Date, ""); c != 200 {
		t.Fatalf("segna aperta: %d", c)
	}
	if c, _ := call(aw, "DELETE", "/api/v1/closures/holiday-2026-12-09", ""); c != 404 {
		t.Fatalf("non è una festività: %d", c)
	}
	_, out = call(aw, "GET", "/api/v1/closures", "")
	if oh := out["openHolidays"].([]any); len(oh) != 1 || oh[0].(map[string]any)["date"] != hol.Date {
		t.Fatalf("aperte: %v", out["openHolidays"])
	}
	for _, c := range out["closures"].([]any) {
		if c.(map[string]any)["id"] == "holiday-"+hol.Date {
			t.Fatal("la festività aperta è ancora tra le chiusure")
		}
	}
	if c, out := call(aw, "POST", "/api/v1/closures", `{"from":"`+hol.Date+`"}`); c != 201 || out["source"] != "holiday" {
		t.Fatalf("richiudi: %d %v", c, out)
	}
	_ = http.StatusOK
}
