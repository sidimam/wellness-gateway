package store

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sidimam/wellness-gateway/internal/model"
)

// 0.2.23: all'avvio spariscono gli id di utenti eliminati con la 0.2.22 o prima (proprietari, utente del profilo,
// dispositivi, impostazioni personali); uno stato già pulito non si riscrive.
func TestStartupPrunesDeletedUsers(t *testing.T) {
	t.Setenv("WG_SECRET_KEY", "")
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Update(func(st *model.State) error {
		st.Users = []model.User{{ID: "adm", Username: "admin", IsAdmin: true}, {ID: "u2", Username: "utente"}}
		st.Profiles = []model.Profile{
			{ID: "p1", UserID: "adm", OwnerUserIDs: []string{"adm"}},             // già giusto: non si tocca
			{ID: "p2", UserID: "u2", OwnerUserIDs: []string{"u2", "eliminato"}},  // resta u2
			{ID: "p3", UserID: "u2", OwnerUserIDs: []string{"eliminato"}},        // passa all'utente del profilo
			{ID: "p4", UserID: "eliminato", OwnerUserIDs: []string{"eliminato"}}, // nessun utente: agli amministratori
			{ID: "p5", UserID: "eliminato"},                                      // di famiglia: resta di famiglia
		}
		st.Devices = []model.Device{{Token: "t1", UserID: "adm", Name: "Web UI"}, {Token: "t2", UserID: "eliminato", Name: "iPhone", SelfOnly: true}}
		st.UserSettings = map[string]model.Settings{"u2": model.DefaultSettings(), "eliminato": model.DefaultSettings()}
		return nil
	})

	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got model.State
	s2.Read(func(st *model.State) { got = *st })
	want := map[string][]string{"p1": {"adm"}, "p2": {"u2"}, "p3": {"u2"}, "p4": {"adm"}, "p5": nil}
	for _, p := range got.Profiles {
		if !reflect.DeepEqual(p.OwnerUserIDs, want[p.ID]) {
			t.Errorf("%s: proprietari %v, attesi %v", p.ID, p.OwnerUserIDs, want[p.ID])
		}
		if p.UserID == "eliminato" {
			t.Errorf("%s: utente eliminato ancora assegnato", p.ID)
		}
	}
	if len(got.Devices) != 1 || got.Devices[0].UserID != "adm" {
		t.Errorf("dispositivi: %+v", got.Devices)
	}
	if _, ok := got.UserSettings["eliminato"]; ok || len(got.UserSettings) != 1 {
		t.Errorf("impostazioni personali: %v", got.UserSettings)
	}
	disk, _ := os.ReadFile(filepath.Join(dir, "state.json"))
	if strings.Contains(string(disk), "eliminato") {
		t.Error("l'id dell'utente eliminato è ancora nel file")
	}

	// stato pulito: la riapertura non cambia una virgola
	before, _ := os.ReadFile(filepath.Join(dir, "state.json"))
	if _, err := Open(dir); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "state.json"))
	if string(before) != string(after) {
		t.Error("uno stato già pulito è stato riscritto")
	}
}
