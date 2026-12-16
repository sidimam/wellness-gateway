package server

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/sidimam/wellness-gateway/internal/engine"
	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/mywellness"
	"github.com/sidimam/wellness-gateway/internal/store"
)

// Vacanze e abbonamenti sospesi (0.2.26): periodi per profilo in cui il motore non prenota. Ogni utente li
// gestisce per i profili che vede: dall'app il proprio, dalla web UI l'amministratore anche quelli degli altri.
// Un periodo che vale anche per profili che l'utente non vede non si tocca per quei profili: modificarlo o
// toglierlo agisce solo sui profili dell'utente (il resto del periodo resta com'era).

type absenceProfile struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// absenceBooked è una lezione già prenotata che cade nel periodo: il gateway non la disdice da solo.
type absenceBooked struct {
	ProfileID     string    `json:"profileId"`
	ProfileLabel  string    `json:"profileLabel"`
	ClassID       string    `json:"classId"`
	PartitionDate int       `json:"partitionDate"`
	Name          string    `json:"name"`
	Start         time.Time `json:"start"`
}

type absenceOut struct {
	model.Absence
	Title    string           `json:"title"`    // «In vacanza» | «Abbonamento sospeso»
	Profiles []absenceProfile `json:"profiles"` // i profili del periodo che l'utente vede
	Affected int              `json:"affected"` // lezioni seguite ferme per questo periodo
	Booked   []absenceBooked  `json:"booked"`   // lezioni già prenotate nel periodo (da disdire a mano se serve)
}

type absenceInput struct {
	ProfileIDs []string `json:"profileIds"`
	From       string   `json:"from"`
	To         string   `json:"to"`
	Kind       string   `json:"kind"`
	Note       string   `json:"note"`
}

// visibleSet: i profili che l'utente vede, ID → nome.
func visibleSet(st *model.State, p principal) map[string]string {
	out := map[string]string{}
	for _, pr := range st.Profiles {
		if engine.Visible(pr, p.user.ID, p.seesAll()) {
			out[pr.ID] = pr.Label
		}
	}
	return out
}

// absenceView: il periodo come lo vede l'utente (solo i suoi profili); false se non ne vede nessuno.
func absenceView(st *model.State, a model.Absence, vis map[string]string) (absenceOut, bool) {
	o := absenceOut{Absence: a, Title: a.Title(), Profiles: []absenceProfile{}, Booked: []absenceBooked{}}
	o.ProfileIDs = []string{}
	for _, id := range a.ProfileIDs {
		if label, ok := vis[id]; ok {
			o.ProfileIDs = append(o.ProfileIDs, id)
			o.Profiles = append(o.Profiles, absenceProfile{ID: id, Label: label})
		}
	}
	if len(o.ProfileIDs) == 0 {
		return o, false
	}
	for _, it := range st.Items {
		if it.State == model.StateClosed && it.ClosureID == a.ID && contains(o.ProfileIDs, it.ProfileID) {
			o.Affected++
		}
	}
	return o, true
}

// addBooked aggiunge a ogni periodo le lezioni già prenotate che ci cadono, dal calendario del profilo (in cache
// per un minuto; i profili senza accesso a mywellness si saltano).
func (s *Server) addBooked(ctx context.Context, outs []absenceOut) {
	if s.Engine == nil || s.Engine.MW == nil {
		return
	}
	today := todayRome()
	horizon := time.Now().In(mywellness.Rome).AddDate(0, 0, 31).Format("2006-01-02")
	cache := map[string][]mywellness.ClassEvent{}
	now := time.Now()
	for i := range outs {
		a := outs[i].Absence
		if a.LastDay() < today || a.From > horizon { // il calendario arriva a pochi giorni: inutile chiederlo
			continue
		}
		for _, pr := range outs[i].Profiles {
			evs, ok := cache[pr.ID]
			if !ok {
				c, cancel := context.WithTimeout(ctx, 10*time.Second)
				evs, _ = s.Engine.Calendar(c, pr.ID, false)
				cancel()
				cache[pr.ID] = evs
			}
			for _, ev := range evs {
				if ev.IsParticipant && ev.Start().After(now) && a.Covers(pr.ID, ev.Start().In(mywellness.Rome)) {
					outs[i].Booked = append(outs[i].Booked, absenceBooked{ProfileID: pr.ID, ProfileLabel: pr.Label,
						ClassID: ev.ID, PartitionDate: ev.PartitionDate, Name: ev.Name, Start: ev.Start()})
				}
			}
		}
		sort.Slice(outs[i].Booked, func(x, y int) bool { return outs[i].Booked[x].Start.Before(outs[i].Booked[y].Start) })
	}
}

// listAbsences: periodi in corso o futuri dei profili che l'utente vede, e i profili per il modulo.
func (s *Server) listAbsences(w http.ResponseWriter, r *http.Request, p principal) {
	today := todayRome()
	outs := []absenceOut{}
	profiles := []absenceProfile{}
	s.Store.Read(func(st *model.State) {
		vis := visibleSet(st, p)
		for _, pr := range st.Profiles {
			if _, ok := vis[pr.ID]; ok {
				profiles = append(profiles, absenceProfile{ID: pr.ID, Label: pr.Label})
			}
		}
		for _, a := range st.Absences {
			if a.LastDay() < today {
				continue
			}
			if o, ok := absenceView(st, a, vis); ok {
				outs = append(outs, o)
			}
		}
	})
	sort.Slice(outs, func(i, j int) bool { return outs[i].From < outs[j].From })
	s.addBooked(r.Context(), outs)
	writeJSON(w, 200, map[string]any{"absences": outs, "profiles": profiles})
}

// checkAbsence ripulisce e controlla i dati del periodo; ids sono i profili richiesti (vuoto = tutti quelli
// visibili). Restituisce il codice e il messaggio d'errore, 0 se va bene.
func checkAbsence(in *absenceInput, vis map[string]string) (int, string) {
	in.From, in.To, in.Kind = strings.TrimSpace(in.From), strings.TrimSpace(in.To), strings.TrimSpace(in.Kind)
	in.Note = strings.TrimSpace(in.Note)
	if len([]rune(in.Note)) > 120 {
		in.Note = string([]rune(in.Note)[:120])
	}
	if in.To == in.From {
		in.To = ""
	}
	if in.Kind == "" {
		in.Kind = model.AbsenceVacation
	}
	last := in.To
	if last == "" {
		last = in.From
	}
	switch {
	case !model.IsAbsenceKind(in.Kind):
		return 400, "tipo non valido (vacation o suspension)"
	case !reDay.MatchString(in.From) || !validDay(in.From):
		return 400, "data di inizio non valida (AAAA-MM-GG)"
	case in.To != "" && (!reDay.MatchString(in.To) || !validDay(in.To)):
		return 400, "data di fine non valida (AAAA-MM-GG)"
	case in.To != "" && in.To < in.From:
		return 400, "la data di fine viene prima di quella di inizio"
	case in.To != "" && dayDiff(in.From, in.To) > 366:
		return 400, "periodo più lungo di un anno"
	case last < todayRome():
		return 400, "il periodo è già passato"
	}
	seen := map[string]bool{}
	ids := []string{}
	for _, id := range in.ProfileIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		if _, ok := vis[id]; !ok {
			return 404, "profilo non trovato"
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		for id := range vis {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return 400, "nessun profilo mywellness collegato"
	}
	sort.Strings(ids)
	in.ProfileIDs = ids
	return 0, ""
}

// sameAbsence: stesso periodo, stesso tipo, stessi profili (per i doppioni).
func sameAbsence(a model.Absence, in absenceInput) bool {
	if a.From != in.From || a.To != in.To || a.Kind != in.Kind || len(a.ProfileIDs) != len(in.ProfileIDs) {
		return false
	}
	for _, id := range in.ProfileIDs {
		if !a.HasProfile(id) {
			return false
		}
	}
	return true
}

// addAbsence: nuovo periodo di vacanza o di abbonamento sospeso per i profili dell'utente.
func (s *Server) addAbsence(w http.ResponseWriter, r *http.Request, p principal) {
	var in absenceInput
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "richiesta non valida")
		return
	}
	code, msg, dup := 0, "", false
	var out absenceOut
	err := s.Store.Update(func(st *model.State) error {
		vis := visibleSet(st, p)
		if code, msg = checkAbsence(&in, vis); code != 0 {
			return nil
		}
		for _, x := range st.Absences {
			if sameAbsence(x, in) {
				dup = true
				return nil
			}
		}
		a := model.Absence{ID: store.NewID(), ProfileIDs: in.ProfileIDs, From: in.From, To: in.To, Kind: in.Kind,
			Note: in.Note, CreatedBy: p.user.Username, CreatedAt: time.Now()}
		st.Absences = append(pruneAbsences(st.Absences), a)
		out, _ = absenceView(st, a, vis)
		return nil
	})
	switch {
	case err != nil:
		writeErr(w, 500, "salvataggio non riuscito")
		return
	case code != 0:
		writeErr(w, code, msg)
		return
	case dup:
		writeErr(w, 409, "questo periodo c'è già")
		return
	}
	s.Engine.Kick()
	outs := []absenceOut{out}
	s.addBooked(r.Context(), outs)
	writeJSON(w, 201, outs[0])
}

// updateAbsence cambia date, tipo, nota e profili di un periodo. Se il periodo vale anche per profili che
// l'utente non vede, quelli restano nel periodo com'era e la modifica diventa un periodo nuovo per i suoi.
func (s *Server) updateAbsence(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	var in absenceInput
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "richiesta non valida")
		return
	}
	code, msg, found := 0, "", false
	var out absenceOut
	err := s.Store.Update(func(st *model.State) error {
		vis := visibleSet(st, p)
		for i := range st.Absences {
			a := &st.Absences[i]
			if a.ID != id {
				continue
			}
			var hidden []string
			mine := false
			for _, pid := range a.ProfileIDs {
				if _, ok := vis[pid]; ok {
					mine = true
				} else {
					hidden = append(hidden, pid)
				}
			}
			if !mine {
				return nil
			}
			found = true
			if code, msg = checkAbsence(&in, vis); code != 0 {
				return nil
			}
			if len(hidden) == 0 {
				a.ProfileIDs, a.From, a.To, a.Kind, a.Note = in.ProfileIDs, in.From, in.To, in.Kind, in.Note
				out, _ = absenceView(st, *a, vis)
				return nil
			}
			a.ProfileIDs = hidden
			n := model.Absence{ID: store.NewID(), ProfileIDs: in.ProfileIDs, From: in.From, To: in.To, Kind: in.Kind,
				Note: in.Note, CreatedBy: p.user.Username, CreatedAt: time.Now()}
			st.Absences = append(st.Absences, n)
			out, _ = absenceView(st, n, vis)
			return nil
		}
		return nil
	})
	switch {
	case err != nil:
		writeErr(w, 500, "salvataggio non riuscito")
		return
	case !found:
		writeErr(w, 404, "periodo non trovato")
		return
	case code != 0:
		writeErr(w, code, msg)
		return
	}
	s.Engine.Kick()
	outs := []absenceOut{out}
	s.addBooked(r.Context(), outs)
	writeJSON(w, 200, outs[0])
}

// deleteAbsence toglie il periodo per i profili dell'utente; le lezioni ferme tornano in attesa al prossimo giro.
func (s *Server) deleteAbsence(w http.ResponseWriter, r *http.Request, p principal) {
	id := r.PathValue("id")
	found := false
	_ = s.Store.Update(func(st *model.State) error {
		vis := visibleSet(st, p)
		kept := st.Absences[:0]
		for _, a := range st.Absences {
			if a.ID != id {
				kept = append(kept, a)
				continue
			}
			var hidden []string
			for _, pid := range a.ProfileIDs {
				if _, ok := vis[pid]; ok {
					found = true
				} else {
					hidden = append(hidden, pid)
				}
			}
			if found && len(hidden) > 0 { // resta per i profili che l'utente non gestisce
				a.ProfileIDs = hidden
			}
			if !found || len(hidden) > 0 {
				kept = append(kept, a)
			}
		}
		st.Absences = pruneAbsences(kept)
		return nil
	})
	if !found {
		writeErr(w, 404, "periodo non trovato")
		return
	}
	s.Engine.Kick()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// pruneAbsences toglie i periodi finiti da più di 30 giorni.
func pruneAbsences(list []model.Absence) []model.Absence {
	limit := time.Now().In(mywellness.Rome).AddDate(0, 0, -30).Format("2006-01-02")
	out := list[:0]
	for _, a := range list {
		if a.LastDay() >= limit {
			out = append(out, a)
		}
	}
	return out
}
