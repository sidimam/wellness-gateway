package server

import (
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/mywellness"
	"github.com/sidimam/wellness-gateway/internal/store"
)

// Chiusure del centro (0.2.16): giorni in cui il motore non prova a prenotare. Le vedono tutti, le cambiano gli
// amministratori (anche dall'app: per questo il controllo è qui e non nel wrapper admin, che esclude l'app).

var (
	reDay  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reHour = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
)

type closureOut struct {
	model.Closure
	Affected int `json:"affected"` // lezioni seguite ferme per questa chiusura
}

func todayRome() string { return time.Now().In(mywellness.Rome).Format("2006-01-02") }

// listClosures: chiusure in corso o future (inserite e festività nazionali) e le festività segnate aperte.
func (s *Server) listClosures(w http.ResponseWriter, r *http.Request, p principal) {
	today := todayRome()
	out := []closureOut{}
	open := []model.Holiday{}
	s.Store.Read(func(st *model.State) {
		for _, c := range st.EffectiveClosures(time.Now(), mywellness.Rome) {
			if c.LastDay() < today {
				continue
			}
			n := 0
			for _, it := range st.Items {
				if it.State == model.StateClosed && it.ClosureID == c.ID {
					n++
				}
			}
			out = append(out, closureOut{Closure: c, Affected: n})
		}
		isOpen := map[string]bool{}
		for _, d := range st.HolidayOpen {
			isOpen[d] = true
		}
		for _, h := range model.ItalianHolidays(time.Now(), 365, mywellness.Rome) {
			if isOpen[h.Date] {
				open = append(open, h)
			}
		}
	})
	sort.Slice(out, func(i, j int) bool { return out[i].From < out[j].From })
	writeJSON(w, 200, map[string]any{"closures": out, "openHolidays": open, "canEdit": p.user.IsAdmin})
}

// holidayName restituisce il nome della festività nazionale di quel giorno ("" se non lo è).
func holidayName(date string) string {
	t, err := time.ParseInLocation("2006-01-02", date, mywellness.Rome)
	if err != nil {
		return ""
	}
	for _, h := range model.ItalianHolidays(t, 0, mywellness.Rome) {
		if h.Date == date {
			return h.Name
		}
	}
	return ""
}

// addClosure: nuova chiusura (amministratori).
func (s *Server) addClosure(w http.ResponseWriter, r *http.Request, p principal) {
	if !p.user.IsAdmin {
		writeErr(w, 403, "le chiusure le cambia l'amministratore")
		return
	}
	var in model.Closure
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "richiesta non valida")
		return
	}
	in.From, in.To = strings.TrimSpace(in.From), strings.TrimSpace(in.To)
	in.StartTime, in.EndTime = strings.TrimSpace(in.StartTime), strings.TrimSpace(in.EndTime)
	in.Note = strings.TrimSpace(in.Note)
	if len([]rune(in.Note)) > 120 {
		in.Note = string([]rune(in.Note)[:120])
	}
	if in.To == in.From {
		in.To = ""
	}
	switch {
	case !reDay.MatchString(in.From) || !validDay(in.From):
		writeErr(w, 400, "data di inizio non valida (AAAA-MM-GG)")
		return
	case in.To != "" && (!reDay.MatchString(in.To) || !validDay(in.To)):
		writeErr(w, 400, "data di fine non valida (AAAA-MM-GG)")
		return
	case in.To != "" && in.To < in.From:
		writeErr(w, 400, "la data di fine viene prima di quella di inizio")
		return
	case in.To != "" && dayDiff(in.From, in.To) > 366:
		writeErr(w, 400, "chiusura più lunga di un anno")
		return
	case in.StartTime != "" && !reHour.MatchString(in.StartTime), in.EndTime != "" && !reHour.MatchString(in.EndTime):
		writeErr(w, 400, "orario non valido (HH:MM)")
		return
	case in.StartTime != "" && in.EndTime != "" && in.EndTime <= in.StartTime:
		writeErr(w, 400, "l'orario di fine viene prima di quello di inizio")
		return
	case in.LastDay() < todayRome():
		writeErr(w, 400, "la chiusura è già passata")
		return
	}
	if name := holidayName(in.From); name != "" && in.To == "" && in.StartTime == "" && in.EndTime == "" {
		// festività nazionale: è già una chiusura automatica, a meno che sia stata segnata aperta
		reopened := false
		_ = s.Store.Update(func(st *model.State) error {
			kept := st.HolidayOpen[:0]
			for _, d := range st.HolidayOpen {
				if d == in.From {
					reopened = true
					continue
				}
				kept = append(kept, d)
			}
			st.HolidayOpen = kept
			return nil
		})
		if !reopened {
			writeErr(w, 409, "è già chiusa: "+name+" (festività nazionale)")
			return
		}
		s.Engine.Kick()
		writeJSON(w, 201, model.Closure{ID: model.HolidayID(in.From), From: in.From, Note: name, Source: "holiday"})
		return
	}
	switch in.Source {
	case "technogym":
	default:
		in.Source = "manual"
	}
	c := model.Closure{ID: store.NewID(), From: in.From, To: in.To, StartTime: in.StartTime, EndTime: in.EndTime,
		Note: in.Note, Source: in.Source, CreatedBy: p.user.Username, CreatedAt: time.Now()}
	dup := false
	err := s.Store.Update(func(st *model.State) error {
		// un solo centro tra i profili: la chiusura vale per quello; altrimenti per tutti
		facs := map[string]bool{}
		for _, pr := range st.Profiles {
			if pr.FacilityID != "" {
				facs[pr.FacilityID] = true
			}
		}
		if len(facs) == 1 {
			for f := range facs {
				c.FacilityID = f
			}
		}
		for _, x := range st.Closures {
			if x.From == c.From && x.LastDay() == c.LastDay() && x.StartTime == c.StartTime && x.EndTime == c.EndTime {
				dup = true
				return nil
			}
		}
		st.Closures = append(pruneClosures(st.Closures), c)
		return nil
	})
	if err != nil {
		writeErr(w, 500, "salvataggio non riuscito")
		return
	}
	if dup {
		writeErr(w, 409, "questa chiusura c'è già")
		return
	}
	s.Engine.Kick()
	writeJSON(w, 201, c)
}

// deleteClosure: toglie una chiusura (amministratori); le lezioni ferme tornano in attesa al prossimo giro.
func (s *Server) deleteClosure(w http.ResponseWriter, r *http.Request, p principal) {
	if !p.user.IsAdmin {
		writeErr(w, 403, "le chiusure le cambia l'amministratore")
		return
	}
	id := r.PathValue("id")
	if date, ok := strings.CutPrefix(id, "holiday-"); ok {
		if holidayName(date) == "" {
			writeErr(w, 404, "chiusura non trovata")
			return
		}
		_ = s.Store.Update(func(st *model.State) error { // festività: il centro quel giorno è aperto
			limit := todayRome()
			kept := []string{date}
			for _, d := range st.HolidayOpen {
				if d != date && d >= limit {
					kept = append(kept, d)
				}
			}
			sort.Strings(kept)
			st.HolidayOpen = kept
			return nil
		})
		s.Engine.Kick()
		writeJSON(w, 200, map[string]bool{"ok": true})
		return
	}
	found := false
	_ = s.Store.Update(func(st *model.State) error {
		kept := st.Closures[:0]
		for _, c := range st.Closures {
			if c.ID == id {
				found = true
				continue
			}
			kept = append(kept, c)
		}
		st.Closures = pruneClosures(kept)
		return nil
	})
	if !found {
		writeErr(w, 404, "chiusura non trovata")
		return
	}
	s.Engine.Kick()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// pruneClosures toglie le chiusure finite da più di 30 giorni.
func pruneClosures(list []model.Closure) []model.Closure {
	limit := time.Now().In(mywellness.Rome).AddDate(0, 0, -30).Format("2006-01-02")
	out := list[:0]
	for _, c := range list {
		if c.LastDay() >= limit {
			out = append(out, c)
		}
	}
	return out
}

func validDay(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func dayDiff(a, b string) int {
	ta, _ := time.Parse("2006-01-02", a)
	tb, _ := time.Parse("2006-01-02", b)
	return int(tb.Sub(ta).Hours() / 24)
}
