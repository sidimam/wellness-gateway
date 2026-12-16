package engine

import (
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/mywellness"
	"github.com/sidimam/wellness-gateway/internal/store"
)

// Una vacanza del profilo ferma le sue lezioni seguite (come una chiusura, ma con il suo nome e senza notifica),
// lascia stare le prenotate e gli altri profili, e quando viene tolta le lezioni tornano in attesa.
func TestAbsenceStopsAndResumes(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := New(st, nil)
	day := time.Now().In(mywellness.Rome).AddDate(0, 0, 2)
	for len(model.ItalianHolidays(day, 1, mywellness.Rome)) > 0 {
		day = day.AddDate(0, 0, 1)
	}
	start := time.Date(day.Year(), day.Month(), day.Day(), 17, 30, 0, 0, mywellness.Rome)
	mk := func(id, profile string, s time.Time, state model.WatchState) model.Item {
		return model.Item{ID: id, ProfileID: profile, ClassID: id, PartitionDate: 1, Name: "Group Reformer", Start: s, End: s.Add(time.Hour), State: state}
	}
	abs := model.Absence{ID: "a1", ProfileIDs: []string{"p1"}, From: start.Format("2006-01-02"), Kind: model.AbsenceVacation, Note: "Mare"}
	_ = st.Update(func(s *model.State) error {
		s.Profiles = []model.Profile{{ID: "p1", Label: "Simone", FacilityID: "wt"}, {ID: "p2", Label: "Daniela", FacilityID: "wt"}}
		s.Items = []model.Item{mk("mine", "p1", start, model.StatePending), mk("booked", "p1", start.Add(-2*time.Hour), model.StateBooked),
			mk("other", "p2", start, model.StatePending), mk("after", "p1", start.AddDate(0, 0, 1), model.StatePending)}
		s.Absences = []model.Absence{abs}
		return nil
	})
	run := func() {
		var items []model.Item
		blocks := map[string][]model.Closure{}
		st.Read(func(s *model.State) {
			items = append(items, s.Items...)
			for _, p := range s.Profiles {
				blocks[p.ID] = s.AbsenceClosures(p.ID)
			}
		})
		for _, it := range items {
			e.applyClosure(it, blocks[it.ProfileID], "wt", time.Now())
		}
	}
	state := func(id string) model.Item { it, _ := e.item(id); return it }
	run()
	if it := state("mine"); it.State != model.StateClosed || it.ClosureID != "a1" || it.ClosureKind != model.AbsenceVacation || it.LastMessage != "In vacanza: Mare" {
		t.Fatalf("lezione in vacanza: %+v", it)
	}
	if state("booked").State != model.StateBooked || state("other").State != model.StatePending || state("after").State != model.StatePending {
		t.Fatal("prenotata, altro profilo o giorno dopo cambiati")
	}
	if c, ok := e.ClosureFor("p1", start); !ok || c.ID != "a1" {
		t.Fatal("ClosureFor con l'assenza")
	}
	if _, ok := e.ClosureFor("p2", start); ok {
		t.Fatal("ClosureFor per un profilo non in vacanza")
	}
	e.attempt(nil, "mine", "prova") // nessun tentativo per una lezione ferma (ctx nil: se provasse andrebbe in panico)
	// diventa sospensione: aggiorna tipo e messaggio
	_ = st.Update(func(s *model.State) error {
		s.Absences[0].Kind, s.Absences[0].Note = model.AbsenceSuspension, ""
		return nil
	})
	run()
	if it := state("mine"); it.ClosureKind != model.AbsenceSuspension || it.LastMessage != "Abbonamento sospeso" {
		t.Fatalf("sospensione: %+v", it)
	}
	_ = st.Update(func(s *model.State) error { s.Absences = nil; return nil })
	run()
	if it := state("mine"); it.State != model.StatePending || it.ClosureID != "" || it.ClosureKind != "" || it.LastMessage != "Sospensione dell'abbonamento tolta: torno a seguirla" {
		t.Fatalf("assenza tolta: %+v", it)
	}
	// un item nuovo creato nel periodo nasce fermo (come in AddItem)
	_ = st.Update(func(s *model.State) error { s.Absences = []model.Absence{abs}; return nil })
	var c model.Closure
	var ok bool
	st.Read(func(s *model.State) { c, ok = closureIn(s, "p1", start) })
	if !ok || closedMessage(c) != "In vacanza: Mare" || closedKind(c) != model.AbsenceVacation {
		t.Fatalf("closureIn: %+v %v", c, ok)
	}
}
