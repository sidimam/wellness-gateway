package model

import (
	"fmt"
	"testing"
	"time"
)

func TestClosureCovers(t *testing.T) {
	rome, _ := time.LoadLocation("Europe/Rome")
	at := func(day, hm string) time.Time {
		tt, _ := time.ParseInLocation("2006-01-02 15:04", day+" "+hm, rome)
		return tt
	}
	day := Closure{From: "2026-12-08", Note: "Immacolata"}
	span := Closure{From: "2026-12-24", To: "2026-12-26"}
	part := Closure{From: "2026-12-31", StartTime: "14:00"}
	other := Closure{From: "2026-12-08", FacilityID: "altro"}
	cases := []struct {
		c    Closure
		fac  string
		t    time.Time
		want bool
	}{
		{day, "wt", at("2026-12-08", "07:15"), true},
		{day, "wt", at("2026-12-08", "23:59"), true},
		{day, "wt", at("2026-12-09", "07:15"), false},
		{day, "wt", at("2026-12-07", "23:59"), false},
		{span, "wt", at("2026-12-25", "10:00"), true},
		{span, "wt", at("2026-12-26", "20:00"), true},
		{span, "wt", at("2026-12-27", "08:00"), false},
		{part, "wt", at("2026-12-31", "13:59"), false},
		{part, "wt", at("2026-12-31", "14:00"), true},
		{other, "wt", at("2026-12-08", "10:00"), false},
		{other, "", at("2026-12-08", "10:00"), true},
	}
	for i, c := range cases {
		if got := c.c.Covers(c.fac, c.t); got != c.want {
			t.Errorf("caso %d: Covers=%v, atteso %v", i, got, c.want)
		}
	}
}

func TestItalianHolidays(t *testing.T) {
	rome, _ := time.LoadLocation("Europe/Rome")
	if e := easter(2026, rome).Format("2006-01-02"); e != "2026-04-05" {
		t.Fatalf("Pasqua 2026 = %s", e)
	}
	if e := easter(2027, rome).Format("2006-01-02"); e != "2027-03-28" {
		t.Fatalf("Pasqua 2027 = %s", e)
	}
	hs := ItalianHolidays(time.Date(2026, 12, 6, 12, 0, 0, 0, rome), 365, rome)
	if len(hs) == 0 || hs[0].Date != "2026-12-08" || hs[0].Name != "Immacolata Concezione" {
		t.Fatalf("prima festività: %+v", hs[:1])
	}
	want := map[string]bool{"2027-03-29": false, "2027-06-02": false, "2027-08-15": false}
	for _, h := range hs {
		if _, ok := want[h.Date]; ok {
			want[h.Date] = true
		}
	}
	for d, ok := range want {
		if !ok {
			t.Errorf("manca %s", d)
		}
	}
	for i := 1; i < len(hs); i++ {
		if hs[i].Date < hs[i-1].Date {
			t.Fatal("non in ordine")
		}
	}
}

func TestHolidayClosures(t *testing.T) {
	rome, _ := time.LoadLocation("Europe/Rome")
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, rome)
	st := &State{}
	at := func(d string) time.Time {
		tt, _ := time.ParseInLocation("2006-01-02 15:04", d+" 17:30", rome)
		return tt
	}
	// ClosureAt guarda le festività da ieri in poi rispetto all'ora vera: prendo il prossimo 8 dicembre, così il
	// test non smette di passare quando la data è superata (successo il 12/12/2026)
	y := time.Now().In(rome).Year()
	if time.Now().In(rome).After(time.Date(y, 12, 7, 0, 0, 0, 0, rome)) {
		y++
	}
	immacolata := fmt.Sprintf("%d-12-08", y)
	if c, ok := st.ClosureAt("wt", at(immacolata)); !ok || c.ID != "holiday-"+immacolata || c.Note != "Immacolata Concezione" {
		t.Fatalf("8/12: %+v %v", c, ok)
	}
	if _, ok := st.ClosureAt("wt", at(fmt.Sprintf("%d-12-09", y))); ok {
		t.Fatal("9/12 non è festa")
	}
	if _, ok := st.ClosureAt("wt", at("2027-06-29")); ok {
		t.Fatal("29/6 non è festa nazionale")
	}
	st.HolidayOpen = []string{immacolata}
	if _, ok := st.ClosureAt("wt", at(immacolata)); ok {
		t.Fatal("festività segnata aperta")
	}
	if n := len(st.EffectiveClosures(now, rome)); n < 10 {
		t.Fatalf("festività dell'anno: %d", n)
	}
}
