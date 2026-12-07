package server

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sidimam/wellness-gateway/internal/model"
)

// 0.2.23: eliminare un utente lo toglie anche dai proprietari dei profili, dai dispositivi e dalle impostazioni
// personali; i profili di chi resta non cambiano e un profilo privato non diventa «di famiglia».
func TestDeleteUserCleansReferences(t *testing.T) {
	s, h := testServer(t)
	adm := addUser(t, s, "admin", "password-1", true)
	gone := addUser(t, s, "uscente", "password-2", false)
	stay := addUser(t, s, "resta", "password-3", false)
	at := s.issueDevice(adm.ID, "Web UI", false)
	gt := s.issueDevice(gone.ID, "iPhone", true)
	st3 := s.issueDevice(stay.ID, "iPhone", true)
	_ = s.Store.Update(func(st *model.State) error {
		st.Profiles = []model.Profile{
			{ID: "p-adm", UserID: adm.ID, OwnerUserIDs: []string{adm.ID}},
			{ID: "p-gone", UserID: gone.ID, OwnerUserIDs: []string{gone.ID}},
			{ID: "p-shared", UserID: stay.ID, OwnerUserIDs: []string{gone.ID, stay.ID}},
			{ID: "p-stay", UserID: stay.ID, OwnerUserIDs: []string{gone.ID}},
			{ID: "p-family", UserID: gone.ID},
		}
		st.UserSettings = map[string]model.Settings{gone.ID: model.DefaultSettings(), stay.ID: model.DefaultSettings()}
		return nil
	})
	call := func(tok, method, path string) int {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := call(at, http.MethodDelete, "/api/v1/users/"+adm.ID); c != 400 {
		t.Fatalf("eliminare se stessi: %d", c)
	}
	if c := call(st3, http.MethodDelete, "/api/v1/users/"+gone.ID); c != 403 {
		t.Fatalf("un utente normale non elimina: %d", c)
	}
	if c := call(at, http.MethodDelete, "/api/v1/users/"+gone.ID); c != 200 {
		t.Fatalf("eliminazione: %d", c)
	}
	if call(gt, http.MethodGet, "/api/v1/me") != 401 || call(st3, http.MethodGet, "/api/v1/me") != 200 {
		t.Fatal("dispositivi: quello dell'utente eliminato deve sparire, gli altri restare")
	}
	var got model.State
	s.Store.Read(func(st *model.State) { got = *st })
	want := map[string]struct {
		user   string
		owners []string
	}{
		"p-adm":    {adm.ID, []string{adm.ID}},   // non toccato
		"p-gone":   {"", []string{adm.ID}},       // senza utente: agli amministratori, resta privato
		"p-shared": {stay.ID, []string{stay.ID}}, // resta l'altro proprietario
		"p-stay":   {stay.ID, []string{stay.ID}}, // passa all'utente del profilo
		"p-family": {"", nil},                    // di famiglia: resta di famiglia
	}
	for _, p := range got.Profiles {
		w := want[p.ID]
		if p.UserID != w.user || !reflect.DeepEqual(p.OwnerUserIDs, w.owners) {
			t.Errorf("%s: utente %q proprietari %v, attesi %q %v", p.ID, p.UserID, p.OwnerUserIDs, w.user, w.owners)
		}
	}
	if _, ok := got.UserSettings[gone.ID]; ok {
		t.Error("impostazioni personali dell'utente eliminato ancora presenti")
	}
	if _, ok := got.UserSettings[stay.ID]; !ok {
		t.Error("impostazioni personali di chi resta perse")
	}
	for _, d := range got.Devices {
		if d.UserID == gone.ID {
			t.Error("dispositivo dell'utente eliminato ancora presente")
		}
	}
}
