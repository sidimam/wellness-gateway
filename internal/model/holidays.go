package model

import (
	"sort"
	"time"
)

// Holiday è una festività da proporre come possibile chiusura del centro.
type Holiday struct {
	Date string `json:"date"` // YYYY-MM-DD
	Name string `json:"name"`
}

// easter restituisce la domenica di Pasqua dell'anno (algoritmo gregoriano anonimo, Meeus/Jones/Butcher).
func easter(year int, loc *time.Location) time.Time {
	a := year % 19
	b, c := year/100, year%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := (h+l-7*m+114)%31 + 1
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, loc)
}

// ItalianHolidays restituisce le festività nazionali italiane da from (incluso) per i giorni indicati, in ordine
// di data. Le feste patronali (a Roma Santi Pietro e Paolo, 29/6) non ci sono: non sono nazionali.
func ItalianHolidays(from time.Time, days int, loc *time.Location) []Holiday {
	start := from.In(loc).Format("2006-01-02")
	end := from.In(loc).AddDate(0, 0, days).Format("2006-01-02")
	var out []Holiday
	for y := from.In(loc).Year(); y <= from.In(loc).AddDate(0, 0, days).Year(); y++ {
		fixed := []struct {
			m    time.Month
			d    int
			name string
		}{
			{time.January, 1, "Capodanno"},
			{time.January, 6, "Epifania"},
			{time.April, 25, "Festa della Liberazione"},
			{time.May, 1, "Festa dei lavoratori"},
			{time.June, 2, "Festa della Repubblica"},
			{time.August, 15, "Ferragosto"},
			{time.November, 1, "Ognissanti"},
			{time.December, 8, "Immacolata Concezione"},
			{time.December, 25, "Natale"},
			{time.December, 26, "Santo Stefano"},
		}
		for _, f := range fixed {
			out = append(out, Holiday{time.Date(y, f.m, f.d, 0, 0, 0, 0, loc).Format("2006-01-02"), f.name})
		}
		e := easter(y, loc)
		out = append(out, Holiday{e.Format("2006-01-02"), "Pasqua"}, Holiday{e.AddDate(0, 0, 1).Format("2006-01-02"), "Lunedì dell'Angelo"})
	}
	kept := out[:0]
	for _, h := range out {
		if h.Date >= start && h.Date <= end {
			kept = append(kept, h)
		}
	}
	sort.Slice(kept, func(i, j int) bool { return kept[i].Date < kept[j].Date })
	return kept
}

// HolidayID è l'identificativo della chiusura automatica di una festività (es. "holiday-2026-12-08").
func HolidayID(date string) string { return "holiday-" + date }

// HolidayClosures trasforma in chiusure del centro le festività nazionali tra from e from+days, tranne quelle
// che l'amministratore ha segnato aperte (open, date AAAA-MM-GG). Valgono per tutti i centri.
func HolidayClosures(from time.Time, days int, loc *time.Location, open []string) []Closure {
	skip := map[string]bool{}
	for _, d := range open {
		skip[d] = true
	}
	var out []Closure
	for _, h := range ItalianHolidays(from, days, loc) {
		if !skip[h.Date] {
			out = append(out, Closure{ID: HolidayID(h.Date), From: h.Date, Note: h.Name, Source: "holiday"})
		}
	}
	return out
}

// EffectiveClosures: le chiusure inserite più le festività nazionali da ieri a fra 400 giorni (in loc).
func (st *State) EffectiveClosures(now time.Time, loc *time.Location) []Closure {
	out := append([]Closure{}, st.Closures...)
	return append(out, HolidayClosures(now.In(loc).AddDate(0, 0, -1), 401, loc, st.HolidayOpen)...)
}
