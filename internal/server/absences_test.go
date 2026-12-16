package server

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/mywellness"
)

// Vacanze e sospensioni: ognuno per i profili che vede; un periodo condiviso si modifica o si toglie solo per i
// propri profili.
func TestAbsencesAPI(t *testing.T) {
	s, h := testServer(t)
	adm := addUser(t, s, "admin", "password-1", true)
	usr := addUser(t, s, "utente", "password-2", false)
	_ = s.Store.Update(func(st *model.State) error {
		st.Profiles = []model.Profile{{ID: "p1", UserID: adm.ID, Label: "Simone", FacilityID: "wt"},
			{ID: "p2", UserID: usr.ID, Label: "Daniela", FacilityID: "wt"}}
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
	ids := func(out map[string]any) string {
		var l []string
		for _, x := range out["profileIds"].([]any) {
			l = append(l, x.(string))
		}
		return strings.Join(l, ",")
	}
	d := func(n int) string { return time.Now().In(mywellness.Rome).AddDate(0, 0, n).Format("2006-01-02") }
	from, to := d(7), d(19)

	// amministratore dalla web UI, senza profili: valgono tutti quelli che vede (entrambi)
	c, out := call(aw, "POST", "/api/v1/absences", `{"from":"`+from+`","to":"`+to+`","kind":"suspension","note":"Natale"}`)
	if c != 201 || ids(out) != "p1,p2" || out["title"] != "Abbonamento sospeso" || out["kind"] != "suspension" {
		t.Fatalf("aggiunta: %d %v", c, out)
	}
	shared := out["id"].(string)
	if c, _ := call(aw, "POST", "/api/v1/absences", `{"from":"`+from+`","to":"`+to+`","kind":"suspension","profileIds":["p2","p1"]}`); c != 409 {
		t.Fatalf("doppione: %d", c)
	}
	// l'utente dall'app vede solo il suo profilo e non può inserirne per altri
	if c, _ := call(ut, "POST", "/api/v1/absences", `{"from":"`+d(2)+`","profileIds":["p1"]}`); c != 404 {
		t.Fatalf("profilo di un altro: %d", c)
	}
	c, out = call(ut, "POST", "/api/v1/absences", `{"from":"`+d(2)+`","note":"Influenza"}`)
	if c != 201 || ids(out) != "p2" || out["kind"] != "vacation" || out["title"] != "In vacanza" {
		t.Fatalf("aggiunta dell'utente: %d %v", c, out)
	}
	own := out["id"].(string)
	// anche l'amministratore dall'app (dispositivo limitato al suo profilo) vede solo il suo
	c, out = call(ai, "GET", "/api/v1/absences", "")
	if c != 200 || len(out["absences"].([]any)) != 1 || len(out["profiles"].([]any)) != 1 {
		t.Fatalf("elenco dall'app dell'amministratore: %d %v", c, out)
	}
	for _, bad := range []string{`{"from":"23/12/2026"}`, `{"from":"2026-02-30"}`, `{"from":"2020-01-01"}`,
		`{"from":"` + from + `","to":"` + d(1) + `"}`, `{"from":"` + from + `","kind":"altro"}`,
		`{"from":"` + from + `","to":"` + d(500) + `"}`} {
		if c, _ := call(ut, "POST", "/api/v1/absences", bad); c != 400 {
			t.Errorf("%s: %d", bad, c)
		}
	}
	// l'utente vede il periodo condiviso solo col suo profilo
	_, out = call(ut, "GET", "/api/v1/absences", "")
	list := out["absences"].([]any)
	if len(list) != 2 || ids(list[1].(map[string]any)) != "p2" || len(out["profiles"].([]any)) != 1 {
		t.Fatalf("elenco dell'utente: %v", out)
	}
	// l'utente cambia le date del periodo condiviso: per lui diventa un periodo nuovo, Simone resta com'era
	c, out = call(ut, "PUT", "/api/v1/absences/"+shared, `{"from":"`+from+`","to":"`+d(10)+`","kind":"vacation"}`)
	if c != 200 || out["id"] == shared || ids(out) != "p2" || out["to"] != d(10) {
		t.Fatalf("modifica dell'utente: %d %v", c, out)
	}
	var abs []model.Absence
	s.Store.Read(func(st *model.State) { abs = append(abs, st.Absences...) })
	for _, a := range abs {
		if a.ID == shared && (strings.Join(a.ProfileIDs, ",") != "p1" || a.To != to || a.Kind != "suspension") {
			t.Fatalf("periodo di Simone cambiato: %+v", a)
		}
	}
	// l'utente non vede più il periodo di Simone: non può toglierlo
	if c, _ := call(ut, "DELETE", "/api/v1/absences/"+shared, ""); c != 404 {
		t.Fatalf("togliere il periodo di un altro: %d", c)
	}
	// l'amministratore dalla web UI lo modifica tutto (i profili li vede tutti)
	if c, out := call(aw, "PUT", "/api/v1/absences/"+shared, `{"from":"`+from+`","to":"`+d(20)+`","kind":"suspension","profileIds":["p1"]}`); c != 200 || out["id"] != shared || out["to"] != d(20) {
		t.Fatalf("modifica dell'amministratore: %d %v", c, out)
	}
	if c, _ := call(ut, "DELETE", "/api/v1/absences/"+own, ""); c != 200 {
		t.Fatal("togliere il proprio")
	}
	if c, _ := call(ut, "DELETE", "/api/v1/absences/"+own, ""); c != 404 {
		t.Fatal("già tolto")
	}
	// un periodo condiviso tolto dall'utente resta per gli altri profili
	_, out = call(aw, "POST", "/api/v1/absences", `{"from":"`+d(30)+`","kind":"vacation"}`)
	both := out["id"].(string)
	if c, _ := call(ut, "DELETE", "/api/v1/absences/"+both, ""); c != 200 {
		t.Fatal("togliere il condiviso")
	}
	s.Store.Read(func(st *model.State) { abs = append(abs[:0], st.Absences...) })
	for _, a := range abs {
		if a.ID == both && strings.Join(a.ProfileIDs, ",") != "p1" {
			t.Fatalf("condiviso tolto dall'utente: %+v", a)
		}
	}
	// le lezioni del calendario nel periodo hanno il tipo di assenza; quelle di Daniela no
	start, _ := time.ParseInLocation("2006-01-02 15:04", d(30)+" 18:00", mywellness.Rome)
	if tag := s.closureTags("p1")(start); tag == nil || tag.ID != both || tag.Kind != "vacation" {
		t.Fatalf("closureTags p1: %+v", tag)
	}
	if tag := s.closureTags("p2")(start); tag != nil && tag.Kind != "" {
		t.Fatalf("closureTags p2: %+v", tag)
	}
}
