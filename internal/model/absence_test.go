package model

import (
	"testing"
	"time"
)

func TestAbsenceCoversAndBlockAt(t *testing.T) {
	rome, _ := time.LoadLocation("Europe/Rome")
	at := func(day, hm string) time.Time {
		tt, _ := time.ParseInLocation("2006-01-02 15:04", day+" "+hm, rome)
		return tt
	}
	a := Absence{ID: "a1", ProfileIDs: []string{"p1", "p2"}, From: "2026-12-23", To: "2027-01-04", Kind: AbsenceSuspension, Note: "Vacanze di Natale"}
	cases := []struct {
		profile string
		t       time.Time
		want    bool
	}{
		{"p1", at("2026-12-23", "07:00"), true},
		{"p2", at("2027-01-04", "20:30"), true},
		{"p1", at("2026-12-22", "23:59"), false},
		{"p1", at("2027-01-05", "07:00"), false},
		{"p3", at("2026-12-28", "10:00"), false},
	}
	for i, c := range cases {
		if got := a.Covers(c.profile, c.t); got != c.want {
			t.Errorf("caso %d: Covers=%v, atteso %v", i, got, c.want)
		}
	}
	if a.Title() != "Abbonamento sospeso" || (Absence{}).Title() != "In vacanza" {
		t.Fatal("titoli")
	}
	if c := a.AsClosure(); c.ID != "a1" || c.Source != AbsenceSuspension || c.LastDay() != "2027-01-04" || c.Note != "Vacanze di Natale" {
		t.Fatalf("AsClosure: %+v", c)
	}
	st := &State{Absences: []Absence{a}, Closures: []Closure{{ID: "c1", From: "2026-12-29", Note: "Manutenzione"}}}
	// la chiusura del centro vince sull'assenza; fuori dalla chiusura vale l'assenza; altri profili liberi
	if c, ok := st.BlockAt("p1", "wt", at("2026-12-29", "09:00")); !ok || c.ID != "c1" {
		t.Fatalf("chiusura del centro: %+v %v", c, ok)
	}
	if c, ok := st.BlockAt("p1", "wt", at("2026-12-28", "09:00")); !ok || c.ID != "a1" || c.Source != AbsenceSuspension {
		t.Fatalf("assenza: %+v %v", c, ok)
	}
	if c, ok := st.BlockAt("p3", "wt", at("2026-12-28", "09:00")); ok {
		t.Fatalf("profilo senza assenza: %+v", c)
	}
	if len(st.AbsenceClosures("p2")) != 1 || len(st.AbsenceClosures("p3")) != 0 {
		t.Fatal("AbsenceClosures")
	}
}
