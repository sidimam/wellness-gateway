package engine

import (
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/mywellness"
	"github.com/sidimam/wellness-gateway/internal/store"
)

// Una lezione seguita in un giorno di chiusura si ferma (niente tentativi), torna in attesa se la chiusura
// viene tolta; le prenotate e i giorni aperti non cambiano.
func TestClosureStopsAndResumes(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := New(st, nil)
	// un giorno feriale con il successivo feriale: le festività nazionali sono già chiusure automatiche
	day := time.Now().In(mywellness.Rome).AddDate(0, 0, 2)
	for len(model.ItalianHolidays(day, 1, mywellness.Rome)) > 0 {
		day = day.AddDate(0, 0, 1)
	}
	start := time.Date(day.Year(), day.Month(), day.Day(), 17, 30, 0, 0, mywellness.Rome)
	mk := func(id string, s time.Time, state model.WatchState) model.Item {
		return model.Item{ID: id, ProfileID: "p1", ClassID: id, PartitionDate: 1, Name: "Group Reformer", Start: s, End: s.Add(time.Hour), State: state}
	}
	closure := model.Closure{ID: "c1", From: start.Format("2006-01-02"), Note: "Immacolata", FacilityID: "wt"}
	_ = st.Update(func(s *model.State) error {
		s.Profiles = []model.Profile{{ID: "p1", Label: "Daniela", FacilityID: "wt"}}
		s.Items = []model.Item{mk("watch", start, model.StateWatching), mk("booked", start.Add(-2*time.Hour), model.StateBooked),
			mk("open", start.AddDate(0, 0, 1), model.StatePending)}
		s.Closures = []model.Closure{closure}
		return nil
	})
	run := func() {
		var items []model.Item
		var cl []model.Closure
		st.Read(func(s *model.State) { items = append(items, s.Items...); cl = append(cl, s.Closures...) })
		for _, it := range items {
			e.applyClosure(it, cl, "wt", time.Now())
		}
	}
	state := func(id string) model.Item { it, _ := e.item(id); return it }
	run()
	if it := state("watch"); it.State != model.StateClosed || it.ClosureID != "c1" || it.LastMessage != "Centro chiuso: Immacolata" {
		t.Fatalf("lezione nel giorno chiuso: %+v", it)
	}
	if state("booked").State != model.StateBooked || state("open").State != model.StatePending {
		t.Fatal("prenotata o giorno aperto cambiati")
	}
	e.attempt(nil, "watch", "prova") // nessun tentativo per una lezione ferma (ctx nil: se provasse andrebbe in panico)
	if c, ok := e.ClosureFor("p1", start); !ok || c.ID != "c1" {
		t.Fatal("ClosureFor")
	}
	_ = st.Update(func(s *model.State) error { s.Closures = nil; return nil })
	run()
	if it := state("watch"); it.State != model.StatePending || it.ClosureID != "" {
		t.Fatalf("chiusura tolta: %+v", it)
	}
	// passata la lezione col centro chiuso: scaduta in silenzio, col motivo (non resta «attiva» per sempre)
	_ = st.Update(func(s *model.State) error {
		s.Closures = []model.Closure{closure}
		return nil
	})
	run()
	if state("watch").State != model.StateClosed {
		t.Fatal("di nuovo chiusa")
	}
	var items []model.Item
	st.Read(func(s *model.State) { items = append(items, s.Items...) })
	for _, it := range items {
		if it.ID == "watch" {
			e.applyClosure(it, []model.Closure{closure}, "wt", start.Add(time.Minute))
		}
	}
	if it := state("watch"); it.State != model.StateExpired || it.LastMessage != "Centro chiuso: Immacolata" {
		t.Fatalf("lezione passata col centro chiuso: %+v", it)
	}
}

// Le festività nazionali fermano le lezioni senza inserirle a mano.
func TestHolidayStopsBooking(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := New(st, nil)
	h := model.ItalianHolidays(time.Now().AddDate(0, 0, 1), 365, mywellness.Rome)[0]
	d, _ := time.ParseInLocation("2006-01-02", h.Date, mywellness.Rome)
	start := d.Add(17*time.Hour + 30*time.Minute)
	_ = st.Update(func(s *model.State) error {
		s.Profiles = []model.Profile{{ID: "p1", FacilityID: "wt"}}
		s.Items = []model.Item{{ID: "x", ProfileID: "p1", Name: "Group Reformer", Start: start, End: start.Add(time.Hour), State: model.StatePending}}
		return nil
	})
	var cl []model.Closure
	var it model.Item
	st.Read(func(s *model.State) { cl = s.EffectiveClosures(time.Now(), mywellness.Rome); it = s.Items[0] })
	e.applyClosure(it, cl, "wt", time.Now())
	if got, _ := e.item("x"); got.State != model.StateClosed || got.ClosureID != model.HolidayID(h.Date) || got.LastMessage != "Centro chiuso: "+h.Name {
		t.Fatalf("festività %s: %+v", h.Date, got)
	}
}
