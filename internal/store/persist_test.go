package store

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
)

// Ogni campo dello stato deve finire su disco: un campo nuovo in model.State che manca in persisted si perderebbe
// al riavvio senza errori (è successo a userSettings dalla 0.1.17 e alle chiusure prima di questo test).
func TestPersistedHasEveryStateField(t *testing.T) {
	keys := map[string]bool{}
	pt := reflect.TypeOf(persisted{})
	for i := 0; i < pt.NumField(); i++ {
		keys[strings.Split(pt.Field(i).Tag.Get("json"), ",")[0]] = true
	}
	st := reflect.TypeOf(model.State{})
	for i := 0; i < st.NumField(); i++ {
		if k := strings.Split(st.Field(i).Tag.Get("json"), ",")[0]; !keys[k] {
			t.Errorf("model.State.%s (%q) non viene salvato: aggiungilo a persisted, statePersisted e unmarshal", st.Field(i).Name, k)
		}
	}
}

// Chiusure, festività aperte e impostazioni personali sopravvivono a una riapertura dello store.
func TestStateRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	us := model.DefaultSettings()
	us.PollSeconds = 42
	c := model.Closure{ID: "c1", From: "2026-12-24", Note: "Vigilia", Source: "manual", CreatedBy: "admin", CreatedAt: time.Now().UTC().Truncate(time.Second)}
	if err := s.Update(func(st *model.State) error {
		st.UserSettings = map[string]model.Settings{"u1": us}
		st.Closures = []model.Closure{c}
		st.HolidayOpen = []string{"2026-12-26"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s2.Read(func(st *model.State) {
		if got := st.UserSettings["u1"].PollSeconds; got != 42 {
			t.Errorf("impostazioni personali perse: pollSeconds %d", got)
		}
		if len(st.Closures) != 1 || !reflect.DeepEqual(st.Closures[0], c) {
			t.Errorf("chiusure perse: %+v", st.Closures)
		}
		if !reflect.DeepEqual(st.HolidayOpen, []string{"2026-12-26"}) {
			t.Errorf("festività aperte perse: %v", st.HolidayOpen)
		}
	})
}
