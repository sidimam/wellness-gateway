// Package engine esegue scheduler e osservazione per tutti i profili mywellness.
package engine

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/sidimam/wellness-gateway/internal/apns"
	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/mywellness"
	"github.com/sidimam/wellness-gateway/internal/people"
	"github.com/sidimam/wellness-gateway/internal/store"
	"github.com/sidimam/wellness-gateway/internal/telegram"
)

// Engine coordina profili, calendario e prenotazioni.
type Engine struct {
	Store  *store.Store
	MW     *mywellness.Client
	Push   *apns.Client // può essere nil
	People *people.DB   // soci e classifiche (può essere nil)
	// Telegram: avvisi sul bot di casa (prenotazioni, liste d'attesa, errori) e riepilogo serale. Può essere nil.
	Telegram *telegram.Bot
	// SummaryHour: ora del riepilogo serale su Telegram (ora di Roma, -1 = mai).
	SummaryHour int
	// Version: versione del gateway mostrata nel riepilogo.
	Version string

	mu           sync.Mutex
	calendars    map[string]calendar  // per profilo: calendario autenticato (daysAhead)
	dayCache     map[string]calendar  // per profilo|giorno: ultima lettura dell'osservazione (condivisa tra le lezioni del giorno)
	sessOK       map[string]time.Time // per profilo: ultima verifica positiva della sessione (GetLoginStatus)
	nextPoll     map[string]time.Time
	probes       map[string]calendar        // per struttura|giorno: ultima lettura PUBBLICA (senza token) dell'osservazione
	lastAuth     map[string]time.Time       // per item: ultima lettura autenticata durante l'osservazione
	lastWarn     map[string]time.Time       // per item: ultimo avviso di rete nel registro
	peopleAt     map[string]time.Time       // per lezione: ultima lettura dei partecipanti
	limitBlocked map[string]bool            // per item: bloccato da un limite (settimanale), niente ritmo accelerato
	lbRead       map[string]LeaderboardRead // per centro|trend: esito dell'ultima lettura della classifica MOVEs
	pubKeysOnce  sync.Once                  // una volta per avvio: nomi dei campi del profilo pubblico nel registro
	lastFull     time.Time
	wake         chan struct{}
	NextWake     time.Time
	Started      time.Time
}

type calendar struct {
	events []mywellness.ClassEvent
	at     time.Time
}

// New crea il motore.
func New(st *store.Store, push *apns.Client) *Engine {
	return &Engine{Store: st, MW: mywellness.New(), Push: push, calendars: map[string]calendar{}, dayCache: map[string]calendar{}, sessOK: map[string]time.Time{}, nextPoll: map[string]time.Time{}, probes: map[string]calendar{}, lastAuth: map[string]time.Time{}, lastWarn: map[string]time.Time{}, peopleAt: map[string]time.Time{}, limitBlocked: map[string]bool{}, lbRead: map[string]LeaderboardRead{}, wake: make(chan struct{}, 1), Started: time.Now()}
}

// Kick sveglia il loop (dopo modifiche da API).
func (e *Engine) Kick() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

// settings: impostazioni predefinite (dell'amministratore).
func (e *Engine) settings() model.Settings {
	var s model.Settings
	e.Store.Read(func(st *model.State) { s = st.Settings })
	return s
}

// settingsFor: impostazioni che valgono per un profilo = quelle personali dell'utente a cui appartiene,
// altrimenti le predefinite. Ogni utente del gateway può avere il suo scheduler.
func (e *Engine) settingsFor(profileID string) model.Settings {
	var s model.Settings
	e.Store.Read(func(st *model.State) { s = st.SettingsForProfile(profileID) })
	return s
}

func (e *Engine) logf(level, profileID, format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	log.Printf("[%s] %s", level, text)
	e.Store.AddLog(level, profileID, text)
	e.telegramEvent(level, profileID, text)
}

// telegramEvent inoltra su Telegram gli eventi che contano, col nome dell'utente del profilo.
func (e *Engine) telegramEvent(level, profileID, text string) {
	if e.Telegram == nil {
		return
	}
	who := "Gateway"
	if p, ok := e.profile(profileID); ok {
		who = p.Label
	}
	if msg, ok := telegramText(level, who, text); ok {
		e.Telegram.Send(msg, 6*time.Hour)
	}
}

// telegramText decide se una riga del registro va su Telegram e come: solo ciò che serve all'utente
// (prenotazioni, posti liberi, liste d'attesa, lezioni perse, limiti, errori), mai le righe di servizio come
// "sessione mywellness scaduta: nuovo login" (contiene "scaduta:" ma non è una lezione persa).
func telegramText(level, who, text string) (string, bool) {
	notable := level == "error" || strings.HasPrefix(text, "scaduta:")
	for _, k := range []string{"✅", "🔔", "disdetta rilevata", "in lista d'attesa", "limite settimanale", "secondo tentativo"} {
		if strings.Contains(text, k) {
			notable = true
		}
	}
	if !notable {
		return "", false
	}
	icon := map[string]string{"error": "⚠️ ", "warn": "ℹ️ "}[level]
	if strings.HasPrefix(text, "scaduta:") {
		icon, text = "❌ ", "non prenotata, prenotazioni chiuse —"+strings.TrimPrefix(text, "scaduta:")
	}
	return fmt.Sprintf("%s%s · %s", icon, who, text), true
}

// Run esegue il loop finché il contesto non è annullato.
func (e *Engine) Run(ctx context.Context) {
	e.logf("info", "", "motore avviato")
	for ctx.Err() == nil {
		if time.Since(e.lastFull) > 10*time.Minute {
			e.RefreshAll(ctx)
		}
		wake := time.Now().Add(5 * time.Second)
		var items []model.Item
		var closures []model.Closure
		facility := map[string]string{} // profilo → centro
		e.Store.Read(func(st *model.State) {
			items = append(items, st.Items...)
			closures = st.EffectiveClosures(time.Now(), mywellness.Rome) // inserite + festività nazionali
			for _, p := range st.Profiles {
				facility[p.ID] = p.FacilityID
			}
		})
		now := time.Now()
		for _, it := range items {
			if e.applyClosure(it, closures, facility[it.ProfileID], now) {
				continue
			}
			if it.State.Terminal() || it.State == model.StateFailed {
				continue
			}
			if !now.Before(it.Start.Add(-5 * time.Minute)) {
				e.setItem(it.ID, func(x *model.Item) { x.State = model.StateExpired; x.LastMessage = "Prenotazioni chiuse" })
				e.logf("warn", it.ProfileID, "scaduta: %s %s", it.Name, fmtTime(it.Start))
				continue
			}
			s := e.settingsFor(it.ProfileID) // impostazioni personali dell'utente del profilo
			switch it.State {
			case model.StatePending:
				fire := fireAt(it, s)
				target := fire.Add(-time.Duration(s.LeadMilliseconds) * time.Millisecond)
				if !now.Before(target) {
					e.setItem(it.ID, func(x *model.Item) { x.State = model.StateBursting; x.Round = 0 })
					e.attempt(ctx, it.ID, "apertura prenotazioni")
					wake = minT(wake, time.Now().Add(1500*time.Millisecond))
				} else {
					wake = minT(wake, target)
				}
			case model.StateBursting:
				ts := fireTimes(it, s)
				fire := ts[min(it.Round, len(ts)-1)]
				if !now.After(fire.Add(time.Duration(s.BurstSeconds) * time.Second)) {
					e.attempt(ctx, it.ID, "ritentativo")
					wake = minT(wake, time.Now().Add(1500*time.Millisecond))
				} else {
					e.setItem(it.ID, func(x *model.Item) {
						x.State = model.StateWatching
						x.LastMessage = "Finestra di apertura conclusa, passo all'osservazione"
					})
					e.logf("info", it.ProfileID, "%s %s: osservazione attiva", it.Name, fmtTime(it.Start))
				}
			case model.StateWatching, model.StateWaitingList:
				// secondo (o terzo) tentativo di apertura: es. 07:01 dopo quello delle 05:01
				if it.State == model.StateWatching {
					if next, round, ok := nextRound(it, s, now); ok {
						if !now.Before(next.Add(-time.Duration(s.LeadMilliseconds) * time.Millisecond)) {
							e.setItem(it.ID, func(x *model.Item) { x.State = model.StateBursting; x.Round = round })
							e.logf("info", it.ProfileID, "%s %s: secondo tentativo di apertura (%s)", it.Name, fmtTime(it.Start), next.In(mywellness.Rome).Format("15:04"))
							e.attempt(ctx, it.ID, "secondo orario di apertura")
							wake = minT(wake, time.Now().Add(1500*time.Millisecond))
							continue
						}
						wake = minT(wake, next.Add(-time.Duration(s.LeadMilliseconds)*time.Millisecond))
					}
				}
				due, ok := e.nextPoll[it.ID]
				if !ok || !now.Before(due) {
					e.watch(ctx, it.ID)
					next := time.Now().Add(pollInterval(it, s))
					e.nextPoll[it.ID] = next
					wake = minT(wake, next)
				} else {
					wake = minT(wake, due)
				}
			}
		}
		e.NextWake = wake
		d := time.Until(wake)
		if d < 50*time.Millisecond {
			d = 50 * time.Millisecond
		}
		if d > 5*time.Second {
			d = 5 * time.Second
		}
		select {
		case <-ctx.Done():
		case <-time.After(d):
		case <-e.wake:
		}
	}
	e.logf("warn", "", "motore fermato")
}

// closureCovering restituisce la chiusura del centro che copre la lezione, se c'è.
func closureCovering(it model.Item, closures []model.Closure, facilityID string) (model.Closure, bool) {
	local := it.Start.In(mywellness.Rome)
	for _, c := range closures {
		if c.Covers(facilityID, local) {
			return c, true
		}
	}
	return model.Closure{}, false
}

// closedMessage è il messaggio della lezione ferma per chiusura.
func closedMessage(c model.Closure) string {
	if c.Note != "" {
		return "Centro chiuso: " + c.Note
	}
	return "Centro chiuso"
}

// applyClosure gestisce le chiusure del centro per un item. Restituisce true se l'item non va trattato oltre
// in questo giro: è (o diventa) fermo per chiusura. Una lezione già prenotata resta com'è (la disdetta, se
// serve, la decide il centro o l'utente); se la chiusura viene tolta, la lezione futura torna in attesa.
func (e *Engine) applyClosure(it model.Item, closures []model.Closure, facilityID string, now time.Time) bool {
	c, closed := closureCovering(it, closures, facilityID)
	if it.State == model.StateClosed {
		if !it.Start.After(now) { // lezione passata col centro chiuso: diventa scaduta in silenzio, col motivo
			e.setItem(it.ID, func(x *model.Item) { x.State = model.StateExpired })
			return true
		}
		if closed {
			if closed && it.ClosureID != c.ID { // chiusura sostituita (es. modificata): aggiorna il riferimento
				e.setItem(it.ID, func(x *model.Item) { x.ClosureID = c.ID; x.LastMessage = closedMessage(c) })
			}
			return true
		}
		e.setItem(it.ID, func(x *model.Item) {
			x.State, x.ClosureID, x.Round, x.Attempts = model.StatePending, "", 0, 0
			x.LastMessage = "Chiusura tolta: torno a seguirla"
		})
		delete(e.nextPoll, it.ID)
		e.logf("info", it.ProfileID, "%s %s: chiusura del centro tolta, torno a seguirla", it.Name, fmtTime(it.Start))
		return true
	}
	if !closed || it.State.Terminal() || !it.Start.After(now) {
		return false
	}
	e.setItem(it.ID, func(x *model.Item) {
		x.State, x.ClosureID = model.StateClosed, c.ID
		x.LastMessage = closedMessage(c)
	})
	delete(e.nextPoll, it.ID)
	e.logf("warn", it.ProfileID, "%s %s: %s, non provo a prenotare", it.Name, fmtTime(it.Start), strings.ToLower(closedMessage(c)[:1])+closedMessage(c)[1:])
	e.notify(it.ProfileID, "Centro chiuso", fmt.Sprintf("%s %s: %s. Non provo a prenotarla.", it.Name, fmtTime(it.Start), strings.ToLower(closedMessage(c)[:1])+closedMessage(c)[1:]), false)
	return true
}

// closureIn: come ClosureFor, dentro una lettura o modifica dello stato già in corso.
func closureIn(st *model.State, profileID string, start time.Time) (model.Closure, bool) {
	fac := ""
	for _, p := range st.Profiles {
		if p.ID == profileID {
			fac = p.FacilityID
		}
	}
	return st.ClosureAt(fac, start.In(mywellness.Rome))
}

// ClosureFor restituisce la chiusura che copre una lezione del profilo che inizia a start (per l'API).
func (e *Engine) ClosureFor(profileID string, start time.Time) (model.Closure, bool) {
	var c model.Closure
	var ok bool
	e.Store.Read(func(st *model.State) { c, ok = closureIn(st, profileID, start) })
	return c, ok
}

// nextRound: il prossimo tentativo di apertura dopo quello già fatto (it.Round), se non è già passato da più
// della finestra di raffica (i tentativi persi, ad esempio a gateway spento, non si recuperano a vuoto).
func nextRound(it model.Item, s model.Settings, now time.Time) (time.Time, int, bool) {
	ts := fireTimes(it, s)
	for i := it.Round + 1; i < len(ts); i++ {
		if now.Before(ts[i].Add(time.Duration(s.BurstSeconds) * time.Second)) {
			return ts[i], i, true
		}
	}
	return time.Time{}, 0, false
}

func minT(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

func fmtTime(t time.Time) string { return t.In(mywellness.Rome).Format("Mon 2 Jan 15:04") }

// fireTimes calcola i tentativi di apertura, in ordine. Il GIORNO viene dall'apertura comunicata dal centro se
// "segui il centro" è attivo e il centro la comunica, altrimenti da "giorni prima" della regola; l'ORA dalla regola
// valida in quel giorno, più il secondo orario della regola (AlsoAt) e, se il centro comunica un'apertura diversa,
// un minuto dopo quell'apertura. Esempio Reformer: il centro dichiara le 07:00 ma il 31/10 si prenotava già alle
// 05:00 → tentativi alle 05:01 e alle 07:01.
func fireTimes(it model.Item, s model.Settings) []time.Time {
	st := it.Start.In(mywellness.Rome)
	r := s.RuleOn(it.Name, st.Format("2006-01-02")) // solo per i "giorni prima"
	var day time.Time
	if s.FollowServerOpenTime && it.ServerOpensOn != nil {
		day = it.ServerOpensOn.In(mywellness.Rome)
	} else {
		day = time.Date(st.Year(), st.Month(), st.Day()-r.DaysBefore, 0, 0, 0, 0, mywellness.Rome)
	}
	r = s.RuleOn(it.Name, day.Format("2006-01-02"))
	ts := []time.Time{time.Date(day.Year(), day.Month(), day.Day(), r.Hour, r.Minute, 0, 0, mywellness.Rome)}
	if h, m, ok := r.AlsoHM(); ok {
		ts = append(ts, time.Date(day.Year(), day.Month(), day.Day(), h, m, 0, 0, mywellness.Rome))
	}
	if s.FollowServerOpenTime && it.ServerOpensOn != nil {
		ts = append(ts, it.ServerOpensOn.In(mywellness.Rome).Add(time.Minute))
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i].Before(ts[j]) })
	out := ts[:1]
	for _, t := range ts[1:] {
		if t.Sub(out[len(out)-1]) >= time.Minute {
			out = append(out, t)
		}
	}
	return out
}

// fireAt: il primo tentativo di apertura (vedi fireTimes).
func fireAt(it model.Item, s model.Settings) *time.Time {
	t := fireTimes(it, s)[0]
	return &t
}

// weekBounds: lunedì 00:00 e lunedì successivo (ora di Roma) della settimana di t.
func weekBounds(t time.Time) (time.Time, time.Time) {
	r := t.In(mywellness.Rome)
	mon := time.Date(r.Year(), r.Month(), r.Day()-(int(r.Weekday())+6)%7, 0, 0, 0, 0, mywellness.Rome)
	return mon, mon.AddDate(0, 0, 7)
}

// WeekCount conta le prenotazioni del profilo che ricadono nella regola e nella stessa settimana (lun-dom) di
// when, escludendo la lezione exclude (classId|partitionDate). Vale anche per quelle fatte dall'app Technogym.
func (e *Engine) WeekCount(profileID string, r model.OpenRule, when time.Time, exclude string) int {
	pat := strings.ToLower(strings.TrimSpace(r.Pattern))
	from, to := weekBounds(when)
	in := func(name string, t time.Time) bool {
		return !t.Before(from) && t.Before(to) && (pat == "*" || strings.Contains(strings.ToLower(name), pat))
	}
	seen := map[string]bool{}
	e.mu.Lock()
	if c, ok := e.calendars[profileID]; ok {
		for _, ev := range c.events {
			if ev.IsParticipant && ev.Key() != exclude && in(ev.Name, ev.Start()) {
				seen[ev.Key()] = true
			}
		}
	}
	e.mu.Unlock()
	e.Store.Read(func(st *model.State) {
		for _, it := range st.Items {
			k := it.ClassID + "|" + itoa(it.PartitionDate)
			if it.ProfileID == profileID && it.State == model.StateBooked && k != exclude && in(it.Name, it.Start) {
				seen[k] = true
			}
		}
	})
	return len(seen)
}

// RuleCount conta le prenotazioni attive del profilo che ricadono in una regola (per il limite per regola).
func (e *Engine) RuleCount(profileID string, r model.OpenRule) int {
	pat := strings.TrimSpace(r.Pattern)
	now := time.Now()
	seen := map[string]bool{}
	e.mu.Lock()
	if c, ok := e.calendars[profileID]; ok {
		for _, ev := range c.events {
			if ev.IsParticipant && ev.Start().After(now) && (pat == "*" || strings.Contains(strings.ToLower(ev.Name), strings.ToLower(pat))) {
				seen[ev.Key()] = true
			}
		}
	}
	e.mu.Unlock()
	e.Store.Read(func(st *model.State) {
		for _, it := range st.Items {
			if it.ProfileID == profileID && it.State == model.StateBooked && it.Start.After(now) &&
				(pat == "*" || strings.Contains(strings.ToLower(it.Name), strings.ToLower(pat))) {
				seen[it.ClassID+"|"+itoa(it.PartitionDate)] = true
			}
		}
	})
	return len(seen)
}

// pollInterval: l'osservazione legge il calendario pubblico (senza token) ogni PollSeconds (default 15 s)
// e ogni NearPollSeconds (default 3 s) nelle ultime NearHours ore, con una variazione casuale del ±15%.
func pollInterval(it model.Item, s model.Settings) time.Duration {
	base := time.Duration(max(5, s.PollSeconds)) * time.Second
	nearHours := s.NearHours
	if nearHours <= 0 {
		nearHours = 4
	}
	if time.Until(it.Start) < time.Duration(nearHours)*time.Hour {
		base = time.Duration(max(2, s.NearPollSeconds)) * time.Second
	}
	j := 0.85 + rand.Float64()*0.30
	return time.Duration(float64(base) * j)
}

func (e *Engine) setItem(id string, fn func(*model.Item)) {
	_ = e.Store.Update(func(st *model.State) error {
		for i := range st.Items {
			if st.Items[i].ID == id {
				fn(&st.Items[i])
				st.Items[i].FireAt = fireAt(st.Items[i], st.SettingsForProfile(st.Items[i].ProfileID))
				st.Items[i].FireTimes = fireTimes(st.Items[i], st.SettingsForProfile(st.Items[i].ProfileID))
			}
		}
		return nil
	})
}

func (e *Engine) item(id string) (model.Item, bool) {
	var out model.Item
	found := false
	e.Store.Read(func(st *model.State) {
		for _, it := range st.Items {
			if it.ID == id {
				out, found = it, true
			}
		}
	})
	return out, found
}

func (e *Engine) profile(id string) (model.Profile, bool) {
	var out model.Profile
	found := false
	e.Store.Read(func(st *model.State) {
		for _, p := range st.Profiles {
			if p.ID == id {
				out, found = p, true
			}
		}
	})
	return out, found
}

// Session restituisce la sessione mywellness del profilo, facendo login se serve.
func (e *Engine) Session(ctx context.Context, profileID string, force bool) (*mywellness.Session, error) {
	p, ok := e.profile(profileID)
	if !ok {
		return nil, errors.New("profilo inesistente")
	}
	if !force && p.Token != "" && p.MWUserID != "" {
		return &mywellness.Session{Token: p.Token, UserID: p.MWUserID}, nil
	}
	pw, err := e.Store.ProfilePassword(p)
	if err != nil {
		return nil, err
	}
	res, err := e.MW.Login(ctx, p.Username, pw)
	now := time.Now()
	if err != nil {
		_ = e.Store.Update(func(st *model.State) error {
			for i := range st.Profiles {
				if st.Profiles[i].ID == profileID {
					st.Profiles[i].LastLoginErr = err.Error()
				}
			}
			return nil
		})
		e.logf("error", profileID, "login mywellness fallito per %s: %v", p.Label, err)
		return nil, err
	}
	_ = e.Store.Update(func(st *model.State) error {
		for i := range st.Profiles {
			if st.Profiles[i].ID == profileID {
				st.Profiles[i].Token = res.Session.Token
				st.Profiles[i].MWUserID = res.Session.UserID
				st.Profiles[i].DisplayName = res.DisplayName
				st.Profiles[i].FirstName, st.Profiles[i].LastName, st.Profiles[i].NickName = res.FirstName, res.LastName, res.NickName
				st.Profiles[i].Email, st.Profiles[i].PictureURL, st.Profiles[i].ThumbURL = res.Email, res.PictureURL, res.ThumbURL
				if len(res.Identity) > 0 {
					st.Profiles[i].Identity = res.Identity
				}
				st.Profiles[i].LastLoginAt = &now
				st.Profiles[i].LastLoginErr = ""
			}
		}
		return nil
	})
	e.mu.Lock()
	e.sessOK[profileID] = time.Now()
	e.mu.Unlock()
	e.logf("success", profileID, "login mywellness riuscito per %s (%s)", p.Label, res.DisplayName)
	return &res.Session, nil
}

// ensureSession restituisce una sessione VERIFICATA: controlla GetLoginStatus (al più ogni 5 minuti)
// e rifà il login se il token è scaduto. I token mywellness durano circa un'ora e le API con token
// scaduto rispondono come anonimo, quindi senza questo controllo isParticipant sarebbe sempre falso.
func (e *Engine) ensureSession(ctx context.Context, profileID string) (*mywellness.Session, error) {
	sess, err := e.Session(ctx, profileID, false)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	last := e.sessOK[profileID]
	e.mu.Unlock()
	if time.Since(last) < 5*time.Minute {
		return sess, nil
	}
	ok, err := e.MW.LoginStatus(ctx, sess)
	if err != nil {
		return nil, err
	}
	if !ok {
		e.logf("info", profileID, "sessione mywellness scaduta: nuovo login")
		if sess, err = e.Session(ctx, profileID, true); err != nil {
			return nil, err
		}
	}
	e.mu.Lock()
	e.sessOK[profileID] = time.Now()
	e.mu.Unlock()
	return sess, nil
}

// Calendar restituisce il calendario autenticato del profilo (cache 60 s, o forzato).
func (e *Engine) Calendar(ctx context.Context, profileID string, force bool) ([]mywellness.ClassEvent, error) {
	e.mu.Lock()
	c, ok := e.calendars[profileID]
	e.mu.Unlock()
	if ok && !force && time.Since(c.at) < 60*time.Second {
		return c.events, nil
	}
	p, found := e.profile(profileID)
	if !found {
		return nil, errors.New("profilo inesistente")
	}
	s := e.settingsFor(profileID)
	sess, err := e.ensureSession(ctx, profileID)
	if err != nil {
		return nil, err
	}
	from := time.Now()
	to := from.AddDate(0, 0, max(3, s.DaysAhead))
	events, err := e.MW.Search(ctx, p.FacilityID, from, to, sess)
	if errors.Is(err, mywellness.ErrUnauthorized) {
		e.mu.Lock()
		delete(e.sessOK, profileID)
		e.mu.Unlock()
		if sess, err = e.Session(ctx, profileID, true); err == nil {
			events, err = e.MW.Search(ctx, p.FacilityID, from, to, sess)
		}
	}
	if err != nil {
		return nil, err
	}
	// Se la risposta farebbe risultare disdetta una lezione prenotata, prima verifica DAVVERO la sessione:
	// un token scaduto fa rispondere mywellness come anonimo (isParticipant=false ovunque) e senza questo
	// controllo la prenotazione risulterebbe "disdetta" e poi di nuovo "prenotata" a ogni ora.
	if e.wouldCancel(profileID, events) {
		ok, lerr := e.MW.LoginStatus(ctx, sess)
		if lerr != nil {
			return nil, lerr
		}
		if !ok {
			e.logf("info", profileID, "risposta anonima da mywellness (token scaduto): nuovo login e rilettura")
			if sess, err = e.Session(ctx, profileID, true); err != nil {
				return nil, err
			}
			if events, err = e.MW.Search(ctx, p.FacilityID, from, to, sess); err != nil {
				return nil, err
			}
		}
	}
	sort.Slice(events, func(i, j int) bool { return events[i].Start().Before(events[j].Start()) })
	e.mu.Lock()
	e.calendars[profileID] = calendar{events: events, at: time.Now()}
	e.mu.Unlock()
	e.syncItems(profileID, events)
	e.attachRecurring(profileID, events)
	return events, nil
}

// wouldCancel: tra gli eventi letti c'è una lezione futura che il gateway ha come prenotata ma che
// risulta senza partecipazione (candidata a "disdetta rilevata").
func (e *Engine) wouldCancel(profileID string, events []mywellness.ClassEvent) bool {
	byKey := map[string]mywellness.ClassEvent{}
	for _, ev := range events {
		byKey[ev.Key()] = ev
	}
	now := time.Now()
	found := false
	e.Store.Read(func(st *model.State) {
		for _, it := range st.Items {
			if it.ProfileID != profileID || it.State != model.StateBooked || !it.Start.After(now) {
				continue
			}
			if ev, ok := byKey[it.ClassID+"|"+itoa(it.PartitionDate)]; ok && !ev.IsParticipant {
				found = true
			}
		}
	})
	return found
}

// RefreshAll aggiorna il calendario di ogni profilo.
func (e *Engine) RefreshAll(ctx context.Context) {
	var ids []string
	e.Store.Read(func(st *model.State) {
		for _, p := range st.Profiles {
			ids = append(ids, p.ID)
		}
	})
	for _, id := range ids {
		// profili creati prima della v0.1.6: ricarica l'identità mywellness (nome, foto) con un nuovo login
		if p, ok := e.profile(id); ok && p.FirstName == "" && p.PictureURL == "" && p.LastLoginAt != nil {
			_, _ = e.Session(ctx, id, true)
		}
		if _, err := e.Calendar(ctx, id, true); err != nil {
			e.logf("warn", id, "aggiornamento calendario fallito: %v", err)
		}
	}
	e.lastFull = time.Now()
}

// syncItems aggiorna posti, apertura e stato partecipante dagli eventi freschi; ricalcola le prenotazioni attive.
func (e *Engine) syncItems(profileID string, events []mywellness.ClassEvent) {
	byKey := map[string]mywellness.ClassEvent{}
	active := 0
	now := time.Now()
	settings := e.settingsFor(profileID)
	for _, ev := range events {
		byKey[ev.Key()] = ev
		// le lezioni con una quota propria (es. Reformer 3) non contano nel limite generale
		if _, own := settings.OwnQuota(ev.Name); ev.IsParticipant && ev.Start().After(now) && !own {
			active++
		}
	}
	bySlot := map[string]mywellness.ClassEvent{} // stessa lezione (nome + ora di inizio), anche con un nuovo identificativo
	for _, ev := range events {
		bySlot[slotKey(ev.Name, ev.Start())] = ev
	}
	var booked, cancelled, moved, dropped []model.Item
	_ = e.Store.Update(func(st *model.State) error {
		itemKeys := map[string]bool{}
		for _, it := range st.Items {
			if it.ProfileID == profileID {
				itemKeys[it.ClassID+"|"+itoa(it.PartitionDate)] = true
			}
		}
		drop := map[int]bool{}
		for i := range st.Items {
			it := &st.Items[i]
			if it.ProfileID != profileID {
				continue
			}
			ev, ok := byKey[it.ClassID+"|"+itoa(it.PartitionDate)]
			if !ok {
				// Il centro a volte rigenera il calendario: stessa lezione, stessa ora, nuovo identificativo.
				// La voce passa alla lezione nuova; se per quella c'è già una voce, questa è un doppione.
				ev2, same := bySlot[slotKey(it.Name, it.Start)]
				if !same || !it.Start.After(now) {
					continue
				}
				if itemKeys[ev2.Key()] {
					drop[i] = true
					dropped = append(dropped, *it)
					continue
				}
				delete(itemKeys, it.ClassID+"|"+itoa(it.PartitionDate))
				it.ClassID, it.PartitionDate = ev2.ID, ev2.PartitionDate
				it.ID = profileID + "|" + ev2.Key()
				itemKeys[ev2.Key()] = true
				moved = append(moved, *it)
				ev = ev2
			}
			ap, mp := ev.AvailablePlaces, ev.MaxParticipants
			it.Available, it.MaxPlaces = &ap, &mp
			if o := ev.OpensOn(); o != nil {
				it.ServerOpensOn = o
			}
			it.FireAt = fireAt(*it, st.SettingsForProfile(profileID))
			it.FireTimes = fireTimes(*it, st.SettingsForProfile(profileID))
			switch {
			case ev.IsParticipant && it.State != model.StateBooked:
				it.State = model.StateBooked
				it.LastMessage = "Risulti già iscritta/o sul calendario"
				it.BookedAt = &now
				booked = append(booked, *it)
			case !ev.IsParticipant && it.State == model.StateBooked && it.Start.After(now) &&
				(it.BookedAt == nil || now.Sub(*it.BookedAt) > 2*time.Minute):
				// disdetta fatta dall'app ufficiale o dal sito: non riprenotare
				it.State = model.StateCancelled
				it.LastMessage = "Disdetta da mywellness (app o web)"
				cancelled = append(cancelled, *it)
			case ev.IsInWaitingList && (it.State == model.StatePending || it.State == model.StateWatching):
				it.State = model.StateWaitingList
			}
		}
		for i := range st.Profiles {
			if st.Profiles[i].ID == profileID {
				st.Profiles[i].ActiveBookings = active
			}
		}
		if len(drop) > 0 {
			kept := st.Items[:0]
			for i, it := range st.Items {
				if !drop[i] {
					kept = append(kept, it)
				}
			}
			st.Items = kept
		}
		return nil
	})
	for _, it := range moved {
		e.logf("info", profileID, "%s %s: nuovo identificativo della lezione nel calendario del centro, voce aggiornata", it.Name, fmtTime(it.Start))
	}
	for _, it := range dropped {
		delete(e.nextPoll, it.ID)
		e.logf("info", profileID, "%s %s: doppione rimosso (stessa lezione con un nuovo identificativo)", it.Name, fmtTime(it.Start))
	}
	for _, it := range booked {
		e.logf("success", profileID, "%s %s: già prenotata sul calendario", it.Name, fmtTime(it.Start))
	}
	for _, it := range cancelled {
		e.logf("warn", profileID, "%s %s: disdetta rilevata da mywellness", it.Name, fmtTime(it.Start))
		e.notify(profileID, "Disdetta rilevata", fmt.Sprintf("%s %s è stata disdetta da mywellness.", it.Name, fmtTime(it.Start)), false)
	}
}

// attachRecurring aggancia le occorrenze future alle regole settimanali del profilo.
func (e *Engine) attachRecurring(profileID string, events []mywellness.ClassEvent) {
	var added []model.Item
	_ = e.Store.Update(func(st *model.State) error {
		rules := map[string]model.Item{} // regola → item ricorrente più vecchio (la ricorrenza parte da lì)
		known := map[string]bool{}
		slots := map[string]bool{} // nome + ora già seguiti (anche con un altro identificativo)
		for _, it := range st.Items {
			if it.ProfileID != profileID {
				continue
			}
			known[it.ID] = true
			slots[slotKey(it.Name, it.Start)] = true
			if it.Recurring {
				k := it.RuleKey(mywellness.Rome)
				if cur, ok := rules[k]; !ok || it.Start.Before(cur.Start) {
					rules[k] = it
				}
			}
		}
		if len(rules) == 0 {
			return nil
		}
		now := time.Now()
		for _, ev := range events {
			if !ev.Start().After(now) {
				continue
			}
			probe := itemFrom(profileID, ev, true, "")
			if known[probe.ID] || slots[slotKey(ev.Name, ev.Start())] {
				continue
			}
			if src, ok := rules[probe.RuleKey(mywellness.Rome)]; ok {
				if ev.Start().Before(src.Start) {
					continue // la ricorrenza vale dalla data scelta in poi
				}
				probe.CreatedBy = src.CreatedBy
				if ev.IsParticipant {
					probe.State = model.StateBooked
					probe.LastMessage = "Già prenotata"
				}
				probe.FireAt = fireAt(probe, st.SettingsForProfile(profileID))
				probe.FireTimes = fireTimes(probe, st.SettingsForProfile(profileID))
				st.Items = append(st.Items, probe)
				known[probe.ID] = true
				added = append(added, probe)
			}
		}
		sortItems(st.Items)
		return nil
	})
	for _, it := range added {
		e.logf("info", profileID, "ricorrenza: aggiunta %s %s", it.Name, fmtTime(it.Start))
	}
}

// slotKey identifica una lezione per nome e ora di inizio, indipendentemente dall'identificativo del centro.
func slotKey(name string, start time.Time) string {
	return strings.ToLower(strings.TrimSpace(name)) + "|" + start.UTC().Format(time.RFC3339)
}

func sortItems(items []model.Item) {
	sort.Slice(items, func(i, j int) bool { return items[i].Start.Before(items[j].Start) })
}

func itoa(i int) string { return fmt.Sprint(i) }

// itemFrom costruisce un Item da un evento.
func itemFrom(profileID string, ev mywellness.ClassEvent, recurring bool, createdBy string) model.Item {
	ap, mp := ev.AvailablePlaces, ev.MaxParticipants
	return model.Item{
		ID: profileID + "|" + ev.Key(), ProfileID: profileID, ClassID: ev.ID, PartitionDate: ev.PartitionDate,
		Name: ev.Name, Start: ev.Start(), End: ev.End(), Room: ev.Room, Trainer: ev.AssignedTo, PictureURL: ev.PictureURL,
		ServerOpensOn: ev.OpensOn(), Recurring: recurring, State: model.StatePending,
		Available: &ap, MaxPlaces: &mp, CreatedBy: createdBy, CreatedAt: time.Now(),
	}
}

// AddItem crea (o restituisce) l'item per una lezione del calendario del profilo.
func (e *Engine) AddItem(ctx context.Context, profileID, classID string, partitionDate int, recurring bool, createdBy string) (model.Item, error) {
	events, err := e.Calendar(ctx, profileID, false)
	if err != nil {
		return model.Item{}, err
	}
	var ev *mywellness.ClassEvent
	for i := range events {
		if events[i].ID == classID && events[i].PartitionDate == partitionDate {
			ev = &events[i]
		}
	}
	if ev == nil {
		return model.Item{}, errors.New("lezione non trovata in calendario")
	}
	var out model.Item
	_ = e.Store.Update(func(st *model.State) error {
		id := profileID + "|" + ev.Key()
		for i := range st.Items {
			if st.Items[i].ID == id {
				st.Items[i].Recurring = st.Items[i].Recurring || recurring
				out = st.Items[i]
				return nil
			}
		}
		it := itemFrom(profileID, *ev, recurring, createdBy)
		if ev.IsParticipant {
			it.State, it.LastMessage = model.StateBooked, "Già prenotata"
		} else if ev.IsInWaitingList {
			it.State = model.StateWaitingList
		} else if c, closed := closureIn(st, profileID, it.Start); closed {
			it.State, it.ClosureID, it.LastMessage = model.StateClosed, c.ID, closedMessage(c)
		}
		it.FireAt = fireAt(it, st.SettingsForProfile(profileID))
		it.FireTimes = fireTimes(it, st.SettingsForProfile(profileID))
		st.Items = append(st.Items, it)
		sortItems(st.Items)
		out = it
		return nil
	})
	e.logf("success", profileID, "aggiunta %s %s%s", out.Name, fmtTime(out.Start), map[bool]string{true: " (ogni settimana)", false: ""}[recurring])
	if recurring {
		e.attachRecurring(profileID, events)
	}
	e.Kick()
	return out, nil
}

// RemoveItem elimina un item; con rule=true toglie anche la ricorrenza dalle occorrenze non concluse.
// RemoveResult riassume cosa ha fatto RemoveItem.
type RemoveResult struct {
	Removed         int      `json:"removed"`
	Unbooked        []string `json:"unbooked"`
	LeftWaitingList []string `json:"leftWaitingList"`
	Errors          []string `json:"errors"`
}

// RemoveItem toglie una lezione seguita (e, con rule, tutta la ricorrenza) e la DISDICE anche su mywellness:
// se è prenotata fa Unbook, se è in lista d'attesa esce dalla lista. Se la disdetta non riesce (es. troppo
// tardi per disdire) la lezione resta nell'elenco e l'errore viene riportato.
func (e *Engine) RemoveItem(ctx context.Context, id string, rule bool, by string) RemoveResult {
	var res RemoveResult
	var targets []model.Item
	var key string
	e.Store.Read(func(st *model.State) {
		for _, it := range st.Items {
			if it.ID == id {
				key = it.ProfileID + "|" + it.RuleKey(mywellness.Rome)
			}
		}
		for _, it := range st.Items {
			if it.ID == id || (rule && key != "" && it.ProfileID+"|"+it.RuleKey(mywellness.Rome) == key && !it.State.Terminal()) {
				targets = append(targets, it)
			}
		}
	})
	if res.Unbooked == nil {
		res.Unbooked, res.LeftWaitingList, res.Errors = []string{}, []string{}, []string{}
	}
	keep := map[string]bool{} // lezioni da NON rimuovere perché la disdetta su mywellness è fallita
	now := time.Now()
	for _, it := range targets {
		label := it.Name + " " + fmtTime(it.Start)
		switch {
		case it.State == model.StateBooked && it.Start.After(now):
			if err := e.Unbook(ctx, it.ProfileID, it.ClassID, it.PartitionDate, by); err != nil {
				keep[it.ID] = true
				res.Errors = append(res.Errors, label+": disdetta non riuscita ("+err.Error()+")")
			} else {
				res.Unbooked = append(res.Unbooked, label)
			}
		case it.State == model.StateWaitingList && it.Start.After(now):
			if err := e.LeaveWaitingList(ctx, it.ProfileID, it.ClassID, it.PartitionDate, by); err != nil {
				keep[it.ID] = true
				res.Errors = append(res.Errors, label+": uscita dalla lista d'attesa non riuscita ("+err.Error()+")")
			} else {
				res.LeftWaitingList = append(res.LeftWaitingList, label)
			}
		}
	}
	_ = e.Store.Update(func(st *model.State) error {
		kept := st.Items[:0]
		for _, it := range st.Items {
			if it.ID == id && !keep[it.ID] {
				res.Removed++
				continue
			}
			if rule && key != "" && it.ProfileID+"|"+it.RuleKey(mywellness.Rome) == key {
				if !it.State.Terminal() && !keep[it.ID] {
					res.Removed++
					continue
				}
				it.Recurring = false // la ricorrenza si ferma anche se qualche lezione resta (disdetta fallita)
			}
			kept = append(kept, it)
		}
		st.Items = kept
		return nil
	})
	for _, it := range targets {
		delete(e.nextPoll, it.ID)
		delete(e.lastAuth, it.ID)
	}
	if rule {
		e.logf("info", "", "ricorrenza fermata da %s (%d lezioni rimosse)", by, res.Removed)
	}
	e.Kick()
	return res
}

// Retry riporta un item fallito in attesa.
func (e *Engine) Retry(id string) {
	e.setItem(id, func(x *model.Item) { x.State = model.StatePending; x.LastMessage = ""; x.Attempts = 0 })
	delete(e.nextPoll, id)
	e.Kick()
}

// Unbook disdice una prenotazione (dell'item o fatta direttamente su mywellness) e segna l'item come disdetto.
func (e *Engine) Unbook(ctx context.Context, profileID, classID string, partitionDate int, by string) error {
	sess, err := e.ensureSession(ctx, profileID)
	if err != nil {
		return err
	}
	if err := e.MW.Unbook(ctx, sess, classID, partitionDate); err != nil {
		if errors.Is(err, mywellness.ErrUnauthorized) {
			if sess, err = e.Session(ctx, profileID, true); err == nil {
				err = e.MW.Unbook(ctx, sess, classID, partitionDate)
			}
		}
		if err != nil {
			return err
		}
	}
	id := profileID + "|" + classID + "|" + itoa(partitionDate)
	name := classID
	if it, ok := e.item(id); ok {
		name = it.Name + " " + fmtTime(it.Start)
		e.setItem(id, func(x *model.Item) { x.State = model.StateCancelled; x.LastMessage = "Disdetta da " + by })
		delete(e.nextPoll, id)
	}
	e.logf("warn", profileID, "disdetta (%s): %s", by, name)
	e.mu.Lock()
	delete(e.calendars, profileID)
	e.mu.Unlock()
	e.Kick()
	return nil
}

// LeaveWaitingList esce dalla lista d'attesa su mywellness e segna l'item come disdetto.
func (e *Engine) LeaveWaitingList(ctx context.Context, profileID, classID string, partitionDate int, by string) error {
	sess, err := e.ensureSession(ctx, profileID)
	if err != nil {
		return err
	}
	if err := e.MW.LeaveWaitingList(ctx, sess, classID, partitionDate); err != nil {
		if errors.Is(err, mywellness.ErrUnauthorized) {
			if sess, err = e.Session(ctx, profileID, true); err == nil {
				err = e.MW.LeaveWaitingList(ctx, sess, classID, partitionDate)
			}
		}
		if err != nil {
			return err
		}
	}
	id := profileID + "|" + classID + "|" + itoa(partitionDate)
	name := classID
	if it, ok := e.item(id); ok {
		name = it.Name + " " + fmtTime(it.Start)
		e.setItem(id, func(x *model.Item) {
			x.State = model.StateCancelled
			x.LastMessage = "Uscita dalla lista d'attesa (" + by + ")"
		})
		delete(e.nextPoll, id)
	}
	e.logf("warn", profileID, "uscita dalla lista d'attesa (%s): %s", by, name)
	e.mu.Lock()
	delete(e.calendars, profileID)
	e.mu.Unlock()
	e.Kick()
	return nil
}

// limitReached verifica il limite generale del profilo (default 5). Le lezioni coperte da una regola
// con un massimo proprio (es. Reformer 3) hanno una quota separata e sono escluse dal conteggio.
func (e *Engine) limitReached(profileID string) (bool, int, int) {
	var active, maxB int
	e.Store.Read(func(st *model.State) {
		for _, p := range st.Profiles {
			if p.ID == profileID {
				maxB = p.MaxBookings
			}
		}
		now := time.Now()
		seen := map[string]bool{}
		cfg := st.SettingsForProfile(profileID)
		e.mu.Lock()
		if c, ok := e.calendars[profileID]; ok {
			for _, ev := range c.events {
				if _, own := cfg.OwnQuota(ev.Name); ev.IsParticipant && ev.Start().After(now) && !own {
					seen[ev.Key()] = true
				}
			}
		}
		e.mu.Unlock()
		for _, it := range st.Items {
			if _, own := cfg.OwnQuota(it.Name); it.ProfileID == profileID && it.State == model.StateBooked && it.Start.After(now) && !own {
				seen[it.ClassID+"|"+itoa(it.PartitionDate)] = true
			}
		}
		active = len(seen)
	})
	if maxB <= 0 {
		maxB = 5
	}
	return active >= maxB, active, maxB
}

// attempt prova a prenotare un item.
func (e *Engine) attempt(ctx context.Context, id, reason string) {
	it, ok := e.item(id)
	if !ok || it.State == model.StateClosed {
		return
	}
	if c, closed := e.ClosureFor(it.ProfileID, it.Start); closed { // chiusura aggiunta un attimo fa
		e.setItem(id, func(x *model.Item) { x.State, x.ClosureID, x.LastMessage = model.StateClosed, c.ID, closedMessage(c) })
		return
	}
	// Una lezione con quota propria (es. Reformer: massimo 3) è soggetta SOLO a quella quota;
	// tutte le altre contano nel limite generale del profilo (default 5).
	// limite settimanale della regola (es. Reformer: massimo 2 a settimana), contando anche le prenotazioni
	// fatte dall'app o dal sito Technogym
	key := it.ClassID + "|" + itoa(it.PartitionDate)
	cfg := e.settingsFor(it.ProfileID)
	if r, ok := cfg.SpecificRule(it.Name); ok && r.MaxPerWeek > 0 {
		if n := e.WeekCount(it.ProfileID, r, it.Start, key); n >= r.MaxPerWeek {
			first := !e.limitBlocked[id]
			e.limitBlocked[id] = true
			from, _ := weekBounds(it.Start)
			e.setItem(id, func(x *model.Item) {
				x.Attempts++
				x.LastMessage = fmt.Sprintf("Limite settimanale \"%s\" raggiunto (%d/%d nella settimana del %s): riprovo se ne disdici una", r.Pattern, n, r.MaxPerWeek, from.Format("2/1"))
			})
			if first {
				e.logf("warn", it.ProfileID, "%s %s: limite settimanale %s (%d/%d) raggiunto", it.Name, fmtTime(it.Start), r.Pattern, n, r.MaxPerWeek)
			}
			return
		}
	}
	delete(e.limitBlocked, id)
	if r, own := cfg.OwnQuota(it.Name); own {
		if n := e.RuleCount(it.ProfileID, r); n >= r.MaxBookings {
			first := it.Attempts == 0
			e.setItem(id, func(x *model.Item) {
				x.Attempts++
				x.LastMessage = fmt.Sprintf("Limite \"%s\" raggiunto (%d/%d): riprovo quando se ne libera una", r.Pattern, n, r.MaxBookings)
			})
			if first {
				e.logf("warn", it.ProfileID, "%s %s: limite regola %s (%d/%d) raggiunto", it.Name, fmtTime(it.Start), r.Pattern, n, r.MaxBookings)
			}
			return
		}
	} else if reached, active, maxB := e.limitReached(it.ProfileID); reached {
		first := it.Attempts == 0
		e.setItem(id, func(x *model.Item) {
			x.Attempts++
			x.LastMessage = fmt.Sprintf("Limite di %d prenotazioni attive raggiunto (%d): riprovo quando se ne libera una", maxB, active)
		})
		if first {
			e.logf("warn", it.ProfileID, "%s %s: limite prenotazioni (%d/%d) raggiunto", it.Name, fmtTime(it.Start), active, maxB)
		}
		return
	}
	now := time.Now()
	e.setItem(id, func(x *model.Item) { x.Attempts++; x.LastCheck = &now })
	sess, err := e.ensureSession(ctx, it.ProfileID)
	if err != nil {
		e.setItem(id, func(x *model.Item) { x.LastMessage = "Login mywellness non riuscito" })
		return
	}
	res, err := e.MW.Book(ctx, sess, it.ClassID, it.PartitionDate)
	if err == nil && res.Outcome == mywellness.Unauthorized {
		if sess, err = e.Session(ctx, it.ProfileID, true); err == nil {
			res, err = e.MW.Book(ctx, sess, it.ClassID, it.PartitionDate)
		}
	}
	if err != nil {
		e.setItem(id, func(x *model.Item) { x.LastMessage = "Rete: " + err.Error() })
		e.logf("warn", it.ProfileID, "%s: errore di rete (%v)", it.Name, err)
		return
	}
	e.handle(it, res, reason)
}

func (e *Engine) handle(it model.Item, res mywellness.BookResult, reason string) {
	switch res.Outcome {
	case mywellness.Booked:
		e.markBooked(it, "Prenotata ("+reason+")")
	case mywellness.WaitingList:
		if it.State != model.StateWaitingList {
			e.setItem(it.ID, func(x *model.Item) { x.State = model.StateWaitingList; x.LastMessage = "In lista d'attesa" })
			e.logf("warn", it.ProfileID, "%s %s: classe piena, in lista d'attesa. Osservazione attiva.", it.Name, fmtTime(it.Start))
			e.notify(it.ProfileID, "Lista d'attesa", fmt.Sprintf("%s %s è piena: osservazione attiva, prenoto appena si libera un posto.", it.Name, fmtTime(it.Start)), false)
		} else {
			e.setItem(it.ID, func(x *model.Item) { x.LastMessage = "In lista d'attesa" })
		}
	case mywellness.Full:
		if it.State != model.StateWatching && it.State != model.StateWaitingList {
			e.setItem(it.ID, func(x *model.Item) { x.State = model.StateWatching; x.LastMessage = "Classe piena" })
			e.logf("warn", it.ProfileID, "%s %s: piena, osservazione attiva", it.Name, fmtTime(it.Start))
		}
	case mywellness.NotOpenYet:
		e.setItem(it.ID, func(x *model.Item) { x.LastMessage = "Non ancora aperta (" + res.Message + ")" })
	case mywellness.Unauthorized:
		e.setItem(it.ID, func(x *model.Item) { x.LastMessage = "Login non riuscito" })
	case mywellness.NoPermission:
		e.setItem(it.ID, func(x *model.Item) { x.State = model.StateFailed; x.LastMessage = "Non autorizzato: " + res.Message })
		e.logf("error", it.ProfileID, "%s: non autorizzato (%s)", it.Name, res.Message)
		e.notify(it.ProfileID, "Prenotazione rifiutata", it.Name+": "+res.Message, true)
	default:
		e.setItem(it.ID, func(x *model.Item) { x.LastMessage = "Tentativo fallito: " + res.Message })
		if it.State != model.StateBursting {
			e.logf("warn", it.ProfileID, "%s: %s", it.Name, res.Message)
		}
	}
}

func (e *Engine) markBooked(it model.Item, note string) {
	now := time.Now()
	e.setItem(it.ID, func(x *model.Item) { x.State = model.StateBooked; x.LastMessage = note; x.BookedAt = &now })
	delete(e.nextPoll, it.ID)
	delete(e.lastAuth, it.ID)
	e.mu.Lock()
	delete(e.calendars, it.ProfileID)
	e.mu.Unlock()
	e.logf("success", it.ProfileID, "✅ %s %s: %s", it.Name, fmtTime(it.Start), note)
	p, _ := e.profile(it.ProfileID)
	e.notify(it.ProfileID, "Prenotata ✅ · "+p.Label, fmt.Sprintf("%s · %s", it.Name, fmtTime(it.Start)), true)
}

// watch (osservazione) controlla i posti liberi di un item e prenota al volo.
// La lettura dei posti è PUBBLICA (senza token, condivisa tra tutti i profili e le lezioni dello stesso
// giorno) e quindi può essere frequente senza esporre l'account; ogni 60 s si fa anche una lettura
// autenticata per aggiornare partecipazione, lista d'attesa e stato "CanBook" dell'utente.
func (e *Engine) watch(ctx context.Context, id string) {
	it, ok := e.item(id)
	if !ok {
		return
	}
	now := time.Now()
	e.setItem(id, func(x *model.Item) { x.LastCheck = &now })
	p, found := e.profile(it.ProfileID)
	if !found {
		return
	}
	var ev *mywellness.ClassEvent
	authenticated := false
	if la := e.lastAuth[id]; time.Since(la) >= 60*time.Second {
		if events, err := e.dayEvents(ctx, it.ProfileID, it.Start); err == nil {
			e.lastAuth[id] = time.Now()
			authenticated = true
			ev = findEvent(events, it)
		} else {
			e.netWarn(it, err)
		}
	}
	if ev == nil {
		events, err := e.probe(ctx, p.FacilityID, it.Start)
		if err != nil {
			e.setItem(id, func(x *model.Item) { x.LastMessage = "Rete: " + err.Error() })
			e.netWarn(it, err)
			return
		}
		ev = findEvent(events, it)
	}
	if ev == nil {
		e.setItem(id, func(x *model.Item) { x.LastMessage = "Lezione non più in calendario" })
		return
	}
	ap, mp := ev.AvailablePlaces, ev.MaxParticipants
	e.setItem(id, func(x *model.Item) { x.Available, x.MaxPlaces = &ap, &mp })
	if authenticated && ev.IsParticipant {
		e.markBooked(it, "Posto confermato dal calendario")
		return
	}
	// prima dell'apertura comunicata dal centro i posti risultano liberi ma la prenotazione risponde HTTP 400:
	// niente tentativi a vuoto (il 2/11 la Reformer veniva tentata ogni 15 s dalle 05:03 alle 07:00)
	if o := ev.OpensOn(); o != nil && time.Now().Before(*o) {
		e.setItem(id, func(x *model.Item) {
			x.LastMessage = "Prenotazioni aperte dalle " + o.In(mywellness.Rome).Format("15:04 del 2/1")
		})
		return
	}
	if ev.HasPlace() {
		e.logf("success", it.ProfileID, "🔔 posto libero per %s %s (%d/%d): prenoto subito", it.Name, fmtTime(it.Start), ev.NumberOfParticipants, ev.MaxParticipants)
		// fino a 3 tentativi ravvicinati: il posto può sparire tra una lettura e la prenotazione
		for i := 0; i < 3; i++ {
			e.attempt(ctx, id, "posto liberato")
			cur, ok := e.item(id)
			if !ok || cur.State == model.StateBooked || cur.State == model.StateFailed {
				break
			}
			if i < 2 {
				time.Sleep(700 * time.Millisecond)
			}
		}
		if cur, ok := e.item(id); ok && cur.State != model.StateBooked && !e.limitBlocked[id] {
			e.nextPoll[id] = time.Now().Add(2 * time.Second)
			e.lastAuth[id] = time.Time{} // alla prossima lettura verifica subito se la prenotazione è passata
		}
		return
	}
	msg := fmt.Sprintf("Piena (%d/%d)", ev.NumberOfParticipants, ev.MaxParticipants)
	if ev.WaitingListCounter > 0 {
		msg += fmt.Sprintf(" · %d in lista d'attesa", ev.WaitingListCounter)
	}
	if authenticated && ev.IsInWaitingList {
		msg += " · tu in lista"
		if ev.WaitingListPosition > 0 {
			msg += fmt.Sprintf(" (posizione %d)", ev.WaitingListPosition)
		}
	} else if it.State == model.StateWaitingList {
		msg += " · tu in lista"
	}
	e.setItem(id, func(x *model.Item) { x.LastMessage = msg })
}

func findEvent(events []mywellness.ClassEvent, it model.Item) *mywellness.ClassEvent {
	for i := range events {
		if events[i].ID == it.ClassID && events[i].PartitionDate == it.PartitionDate {
			return &events[i]
		}
	}
	return nil
}

// netWarn scrive nel registro un errore di rete dell'osservazione al più ogni 10 minuti per lezione.
func (e *Engine) netWarn(it model.Item, err error) {
	if time.Since(e.lastWarn[it.ID]) < 10*time.Minute {
		return
	}
	e.lastWarn[it.ID] = time.Now()
	e.logf("warn", it.ProfileID, "%s %s: osservazione, errore di rete (%v)", it.Name, fmtTime(it.Start), err)
}

// probe legge il calendario PUBBLICO di un giorno (senza token), riusando per 2 s la lettura tra tutti i
// profili e le lezioni dello stesso giorno della stessa struttura.
func (e *Engine) probe(ctx context.Context, facilityID string, day time.Time) ([]mywellness.ClassEvent, error) {
	key := facilityID + "|" + day.In(mywellness.Rome).Format("2006-01-02")
	e.mu.Lock()
	c, ok := e.probes[key]
	e.mu.Unlock()
	if ok && time.Since(c.at) < 2*time.Second {
		return c.events, nil
	}
	events, err := e.MW.Search(ctx, facilityID, day, day, nil)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	e.probes[key] = calendar{events: events, at: time.Now()}
	if len(e.probes) > 200 {
		for k, v := range e.probes {
			if time.Since(v.at) > time.Minute {
				delete(e.probes, k)
			}
		}
	}
	e.mu.Unlock()
	return events, nil
}

// dayEvents legge il calendario di un giorno per un profilo, riusando per 10 s la lettura
// tra tutte le lezioni dello stesso giorno (una sola richiesta a mywellness).
func (e *Engine) dayEvents(ctx context.Context, profileID string, day time.Time) ([]mywellness.ClassEvent, error) {
	key := profileID + "|" + day.In(mywellness.Rome).Format("2006-01-02")
	e.mu.Lock()
	c, ok := e.dayCache[key]
	e.mu.Unlock()
	if ok && time.Since(c.at) < 10*time.Second {
		return c.events, nil
	}
	p, found := e.profile(profileID)
	if !found {
		return nil, errors.New("profilo inesistente")
	}
	sess, err := e.ensureSession(ctx, profileID)
	if err != nil {
		return nil, err
	}
	events, err := e.MW.Search(ctx, p.FacilityID, day, day, sess)
	if errors.Is(err, mywellness.ErrUnauthorized) {
		if sess, err = e.Session(ctx, profileID, true); err == nil {
			events, err = e.MW.Search(ctx, p.FacilityID, day, day, sess)
		}
	}
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	e.dayCache[key] = calendar{events: events, at: time.Now()}
	if len(e.dayCache) > 200 {
		for k, v := range e.dayCache {
			if time.Since(v.at) > time.Minute {
				delete(e.dayCache, k)
			}
		}
	}
	e.mu.Unlock()
	return events, nil
}

// notify manda una push a tutti i dispositivi degli utenti che vedono il profilo.
func (e *Engine) notify(profileID, title, body string, priority bool) {
	if e.Push == nil {
		return
	}
	var tokens []string
	prio := priority
	e.Store.Read(func(st *model.State) {
		if !st.SettingsForProfile(profileID).PriorityNotifications {
			prio = false
		}
		var owners []string
		for _, p := range st.Profiles {
			if p.ID == profileID {
				owners = p.OwnerUserIDs
			}
		}
		for _, d := range st.Devices {
			if d.APNSToken == "" {
				continue
			}
			if len(owners) == 0 || contains(owners, d.UserID) {
				tokens = append(tokens, d.APNSToken)
			}
		}
	})
	for _, tok := range tokens {
		go func(tok string) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			err := e.Push.Send(ctx, tok, apns.Notification{Title: title, Body: body, Priority: prio, Thread: "booking", Payload: map[string]any{"profileId": profileID}})
			if errors.Is(err, apns.ErrBadDeviceToken) {
				_ = e.Store.Update(func(st *model.State) error {
					for i := range st.Devices {
						if st.Devices[i].APNSToken == tok {
							st.Devices[i].APNSToken = ""
						}
					}
					return nil
				})
			} else if err != nil {
				log.Printf("APNs: %v", err)
			}
		}(tok)
	}
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// TestNotification invia una notifica di prova ai dispositivi di un utente.
func (e *Engine) TestNotification(userID string) int {
	if e.Push == nil {
		return 0
	}
	var tokens []string
	e.Store.Read(func(st *model.State) {
		for _, d := range st.Devices {
			if d.UserID == userID && d.APNSToken != "" {
				tokens = append(tokens, d.APNSToken)
			}
		}
	})
	for _, tok := range tokens {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		_ = e.Push.Send(ctx, tok, apns.Notification{Title: "Notifica di prova", Body: "Così ti avviso quando prenoto o si libera un posto.", Priority: true, Thread: "booking"})
		cancel()
	}
	return len(tokens)
}

// Visible indica se l'utente può vedere il profilo: gli amministratori vedono tutti,
// gli altri utenti solo il proprio profilo (e quelli esplicitamente condivisi con loro).
func Visible(p model.Profile, userID string, isAdmin bool) bool {
	return isAdmin || p.UserID == userID || contains(p.OwnerUserIDs, userID)
}

// Normalize ripulisce le impostazioni ricevute dall'API.
func Normalize(s *model.Settings) {
	if s.PollSeconds < 5 {
		s.PollSeconds = 5
	}
	if s.NearPollSeconds <= 0 {
		s.NearPollSeconds = 3
	}
	if s.NearPollSeconds < 2 {
		s.NearPollSeconds = 2
	}
	if s.NearHours <= 0 {
		s.NearHours = 4
	}
	if s.BurstSeconds < 10 {
		s.BurstSeconds = 10
	}
	if s.LeadMilliseconds < 0 {
		s.LeadMilliseconds = 0
	}
	if s.DaysAhead < 3 {
		s.DaysAhead = 3
	}
	hasDefault := false
	for i := range s.OpenRules {
		s.OpenRules[i].Pattern = strings.TrimSpace(s.OpenRules[i].Pattern)
		if vf := strings.TrimSpace(s.OpenRules[i].ValidFrom); vf != "" {
			if _, err := time.Parse("2006-01-02", vf); err != nil {
				vf = ""
			}
			s.OpenRules[i].ValidFrom = vf
		}
		if s.OpenRules[i].MaxPerWeek < 0 {
			s.OpenRules[i].MaxPerWeek = 0
		}
		if s.OpenRules[i].Pattern == "*" {
			hasDefault = true
		}
		if s.OpenRules[i].ID == "" {
			s.OpenRules[i].ID = store.NewID()
		}
	}
	if !hasDefault {
		s.OpenRules = append(s.OpenRules, model.OpenRule{ID: "default", Pattern: "*", DaysBefore: 7, Hour: 5})
	}
}

// ---- soci e classifiche (raccolta a bassa frequenza, separata dal motore di prenotazione) ----

// RunPeople raccoglie ogni 15 minuti i partecipanti di TUTTE le lezioni del centro di oggi e domani e di quelle
// seguite o prenotate nei prossimi 7 giorni (al più ogni 3 ore per lezione, più una lettura nei 40 minuti prima
// dell'inizio), e ogni ora la classifica MOVEs del centro. Così anche chi non prenota vede le persone del centro.
// Letture autenticate ma rade e distanziate di 2 s: non toccano i tempi della prenotazione.
func (e *Engine) RunPeople(ctx context.Context) {
	if e.People == nil {
		return
	}
	time.Sleep(20 * time.Second) // lascia partire prima il motore
	lastLB := time.Time{}
	for ctx.Err() == nil {
		e.collectParticipants(ctx)
		e.backfillNames(ctx)
		if time.Since(lastLB) > time.Hour {
			e.collectLeaderboards(ctx)
			lastLB = time.Now()
		}
		select {
		case <-ctx.Done():
		case <-time.After(15 * time.Minute):
		}
	}
}

func (e *Engine) collectParticipants(ctx context.Context) {
	type target struct {
		profileID string
		ev        mywellness.ClassEvent
	}
	var targets []target
	now := time.Now()
	e.Store.Read(func(st *model.State) {
		tracked := map[string]bool{}
		for _, it := range st.Items {
			if !it.State.Terminal() && it.Start.After(now) {
				tracked[it.ProfileID+"|"+it.ClassID+"|"+itoa(it.PartitionDate)] = true
			}
		}
		// fine di domani (ora di Roma): tutte le lezioni fino a lì, per ogni centro (un profilo per centro)
		rome := now.In(mywellness.Rome)
		endTomorrow := time.Date(rome.Year(), rome.Month(), rome.Day()+2, 0, 0, 0, 0, mywellness.Rome)
		facilityDone := map[string]bool{}
		e.mu.Lock()
		for _, p := range st.Profiles {
			c, ok := e.calendars[p.ID]
			if !ok {
				continue
			}
			allOfFacility := !facilityDone[p.FacilityID]
			facilityDone[p.FacilityID] = true
			for _, ev := range c.events {
				if ev.Start().Before(now) || ev.Start().After(now.Add(7*24*time.Hour)) {
					continue
				}
				if (allOfFacility && ev.Start().Before(endTomorrow)) || ev.IsParticipant || ev.IsInWaitingList || tracked[p.ID+"|"+ev.Key()] {
					targets = append(targets, target{p.ID, ev})
				}
			}
		}
		e.mu.Unlock()
	})
	seen := map[string]bool{}
	for _, t := range targets {
		if seen[t.ev.Key()] {
			continue
		}
		seen[t.ev.Key()] = true
		last := e.peopleAt[t.ev.Key()]
		soon := time.Until(t.ev.Start()) < 40*time.Minute
		if time.Since(last) < 3*time.Hour && !(soon && time.Since(last) > 20*time.Minute) {
			continue
		}
		if _, err := e.FetchParticipants(ctx, t.profileID, t.ev.ID, t.ev.PartitionDate); err != nil {
			e.logf("warn", t.profileID, "%s %s: lettura partecipanti fallita (%v)", t.ev.Name, fmtTime(t.ev.Start()), err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

// FetchParticipants legge dal vivo gli iscritti di una lezione con la sessione del profilo e li salva nel database.
func (e *Engine) FetchParticipants(ctx context.Context, profileID, classID string, partitionDate int) ([]mywellness.Participant, error) {
	if e.People == nil {
		return nil, errors.New("database soci non attivo")
	}
	p, ok := e.profile(profileID)
	if !ok {
		return nil, errors.New("profilo inesistente")
	}
	sess, err := e.ensureSession(ctx, profileID)
	if err != nil {
		return nil, err
	}
	parts, err := e.MW.Participants(ctx, sess, classID, partitionDate)
	if errors.Is(err, mywellness.ErrUnauthorized) {
		if sess, err = e.Session(ctx, profileID, true); err == nil {
			parts, err = e.MW.Participants(ctx, sess, classID, partitionDate)
		}
	}
	if err != nil {
		return nil, err
	}
	meta := people.ClassMeta{ClassID: classID, PartitionDate: partitionDate, FacilityID: p.FacilityID}
	e.mu.Lock()
	if c, ok := e.calendars[profileID]; ok {
		for _, ev := range c.events {
			if ev.ID == classID && ev.PartitionDate == partitionDate {
				meta.Name, meta.Start, meta.Room, meta.Trainer = ev.Name, ev.Start(), ev.Room, ev.AssignedTo
				meta.MaxParticipants, meta.Waiting = ev.MaxParticipants, ev.WaitingListCounter
			}
		}
	}
	e.mu.Unlock()
	if meta.Name == "" {
		if it, ok := e.item(profileID + "|" + classID + "|" + itoa(partitionDate)); ok {
			meta.Name, meta.Start, meta.Room, meta.Trainer = it.Name, it.Start, it.Room, it.Trainer
			if it.MaxPlaces != nil {
				meta.MaxParticipants = *it.MaxPlaces
			}
		}
	}
	if meta.Name == "" {
		// lezione non in cache: leggila dal calendario pubblico del giorno
		d := fmt.Sprintf("%08d", partitionDate)
		if day, perr := time.ParseInLocation("20060102", d, mywellness.Rome); perr == nil {
			if evs, perr := e.probe(ctx, p.FacilityID, day); perr == nil {
				for _, ev := range evs {
					if ev.ID == classID && ev.PartitionDate == partitionDate {
						meta.Name, meta.Start, meta.Room, meta.Trainer = ev.Name, ev.Start(), ev.Room, ev.AssignedTo
						meta.MaxParticipants, meta.Waiting = ev.MaxParticipants, ev.WaitingListCounter
					}
				}
			}
		}
	}
	if err := e.People.RecordParticipants(ctx, meta, parts); err != nil {
		return parts, err
	}
	e.peopleAt[classID+"|"+itoa(partitionDate)] = time.Now()
	ids := make([]string, 0, len(parts))
	for _, pt := range parts {
		if pt.UserID != "" && !pt.Private {
			ids = append(ids, pt.UserID)
		}
	}
	if err := e.FillNames(ctx, profileID, ids); err != nil {
		e.logf("warn", profileID, "nomi dei partecipanti non letti (%v)", err)
	}
	return parts, nil
}

// backfillNames completa a blocchi (al più 400 soci ogni giro di 15 minuti) i nomi dei soci già nel database,
// con la sessione di un profilo dello stesso centro.
func (e *Engine) backfillNames(ctx context.Context) {
	byFacility := map[string]string{}
	e.Store.Read(func(st *model.State) {
		for _, p := range st.Profiles {
			if _, ok := byFacility[p.FacilityID]; !ok && p.FacilityID != "" {
				byFacility[p.FacilityID] = p.ID
			}
		}
	})
	for fac, pid := range byFacility {
		ids := e.People.MissingNames(ctx, fac, 400)
		if len(ids) == 0 {
			continue
		}
		if err := e.FillNames(ctx, pid, ids); err != nil {
			e.logf("warn", pid, "nomi dei soci non letti (%v)", err)
		}
	}
}

// LeaderboardRead è l'esito dell'ultima lettura della classifica MOVEs di un centro (solo in memoria): la web UI lo mostra
// quando non c'è niente di salvato, per distinguere «mai letta» da «letta, ma mywellness risponde vuota» (Wellness Town
// dalla 0.2.1) e da «lettura fallita».
type LeaderboardRead struct {
	At      time.Time `json:"at"`
	Entries int       `json:"entries"`         // righe ricevute (il massimo tra periodo corrente e precedente)
	Error   string    `json:"error,omitempty"` // solo se nessuna delle letture è riuscita
}

// SetLeaderboardRead annota l'esito di una lettura della classifica (lo usa collectLeaderboards; esportata per i test).
func (e *Engine) SetLeaderboardRead(facilityID, trend string, r LeaderboardRead) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.lbRead == nil {
		e.lbRead = map[string]LeaderboardRead{}
	}
	e.lbRead[facilityID+"|"+trend] = r
}

// LastLeaderboardRead: esito dell'ultima lettura della classifica di un centro per trend ("week" o "month").
func (e *Engine) LastLeaderboardRead(facilityID, trend string) (LeaderboardRead, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	r, ok := e.lbRead[facilityID+"|"+trend]
	return r, ok
}

// collectLeaderboards legge la classifica MOVEs (settimana e mese) di ogni centro con la sessione di un profilo.
// mywellness vuole la data come intero yyyymmdd: si provano oggi, il lunedì della settimana e il primo del mese.
func (e *Engine) collectLeaderboards(ctx context.Context) {
	byFacility := map[string]string{}
	e.Store.Read(func(st *model.State) {
		for _, p := range st.Profiles {
			if _, ok := byFacility[p.FacilityID]; !ok && p.FacilityID != "" {
				byFacility[p.FacilityID] = p.ID
			}
		}
	})
	now := time.Now().In(mywellness.Rome)
	monday := now.AddDate(0, 0, -((int(now.Weekday()) + 6) % 7))
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, mywellness.Rome)
	ymd := func(t time.Time) int { y, m, d := t.Date(); return y*10000 + int(m)*100 + d }
	for fid, pid := range byFacility {
		sess, err := e.ensureSession(ctx, pid)
		if err != nil {
			for _, t := range []string{"week", "month"} {
				e.SetLeaderboardRead(fid, t, LeaderboardRead{At: time.Now(), Error: "nessuna sessione mywellness: " + err.Error()})
			}
			continue
		}
		// Formati del widget ufficiale: settimana = lunedì ISO come yyyymmdd, mese = yyyymm. Si leggono il
		// periodo corrente e quello precedente (la classifica "settimanale" dell'app può riferirsi a entrambi).
		type want struct {
			trend  string
			date   int
			period string
		}
		lastMonday := monday.AddDate(0, 0, -7)
		prevMonth := first.AddDate(0, -1, 0)
		ym := func(t time.Time) int { y, m, _ := t.Date(); return y*100 + int(m) }
		wants := []want{
			{"week", ymd(monday), monday.Format("2006-01-02")},
			{"week", ymd(lastMonday), lastMonday.Format("2006-01-02")},
			{"month", ym(first), first.Format("2006-01")},
			{"month", ym(prevMonth), prevMonth.Format("2006-01")},
		}
		res := map[string]*LeaderboardRead{}
		for _, w := range wants {
			r := res[w.trend]
			if r == nil {
				r = &LeaderboardRead{}
				res[w.trend] = r
			}
			entries, err := e.MW.Leaderboard(ctx, sess, fid, w.trend, w.date)
			if err != nil {
				e.logf("warn", pid, "classifica %s %s: %v", w.trend, w.period, err)
				if r.At.IsZero() {
					r.Error = err.Error()
				}
				continue
			}
			r.At, r.Error = time.Now(), ""
			r.Entries = max(r.Entries, len(entries))
			if len(entries) > 0 {
				_ = e.People.RecordLeaderboard(ctx, fid, w.trend, w.period, entries)
			}
		}
		for t, r := range res {
			if r.At.IsZero() {
				r.At = time.Now()
			}
			e.SetLeaderboardRead(fid, t, *r)
		}
	}
}

// FillNames legge nome e cognome dal profilo pubblico mywellness dei soci indicati (solo profili pubblici, solo se
// il nome manca o ha più di people.NameMaxAge) con la sessione di un profilo dello stesso centro: è il dato che
// l'app Technogym mostra a chiunque tocchi un partecipante. Quattro richieste alla volta (tempo massimo 20 s + 0,2 s per socio).
func (e *Engine) FillNames(ctx context.Context, profileID string, ids []string) error {
	if e.People == nil || len(ids) == 0 {
		return nil
	}
	ids = e.People.NeedName(ctx, ids)
	if len(ids) == 0 {
		return nil
	}
	sess, err := e.ensureSession(ctx, profileID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second+time.Duration(len(ids))*200*time.Millisecond)
	defer cancel()
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		sem    = make(chan struct{}, 4)
		first  error
		logged bool
	)
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			pn, err := e.MW.PublicProfile(ctx, sess, id)
			if err == nil {
				if !pn.Private {
					// Solo i NOMI dei campi, mai i valori: servono a sapere se mywellness dà anche una data d'iscrizione
					// al centro (richiesta «Nuovi iscritti» del 7/12/2026) senza leggere né salvare altri dati dei soci.
					e.pubKeysOnce.Do(func() {
						keys := append([]string(nil), pn.Keys...)
						sort.Strings(keys)
						e.logf("info", profileID, "profilo pubblico mywellness: campi %s (solo i nomi, nessun valore)", strings.Join(keys, ", "))
					})
				}
				if !pn.Private && pn.FirstName == "" && pn.LastName == "" {
					mu.Lock()
					if !logged {
						logged = true
						sort.Strings(pn.Keys)
						e.logf("warn", profileID, "profilo pubblico senza nome: campi %s", strings.Join(pn.Keys, ", "))
					}
					mu.Unlock()
				}
				err = e.People.SetName(ctx, id, pn.FirstName, pn.LastName, pn.Private)
			}
			if err != nil {
				mu.Lock()
				if first == nil {
					first = err
				}
				mu.Unlock()
			}
		}(id)
	}
	wg.Wait()
	return first
}

// RunTelegramSummary manda ogni giorno, all'ora SummaryHour (Roma), il riepilogo sul bot di casa.
func (e *Engine) RunTelegramSummary(ctx context.Context) {
	if e.Telegram == nil || e.SummaryHour < 0 {
		return
	}
	for {
		n := time.Now().In(mywellness.Rome)
		next := time.Date(n.Year(), n.Month(), n.Day(), e.SummaryHour, 0, 0, 0, mywellness.Rome)
		if !next.After(n) {
			next = next.AddDate(0, 0, 1)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
		}
		if err := e.Telegram.SendNow(ctx, e.Summary()); err != nil {
			log.Printf("telegram: riepilogo non inviato: %v", err)
		}
	}
}

// Summary: stato del servizio, prenotazioni fatte oggi, lezioni in osservazione e tentativi di domani,
// sempre col nome dell'utente.
func (e *Engine) Summary() string {
	n := time.Now().In(mywellness.Rome)
	today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, mywellness.Rome)
	tomorrow := today.AddDate(0, 0, 1)
	var b strings.Builder
	fmt.Fprintf(&b, "🏋️ Wellness Gateway %s — %s\n", e.Version, n.Format("02/01 15:04"))
	fmt.Fprintf(&b, "🟢 Servizio attivo su Unraid da %s", e.Started.In(mywellness.Rome).Format("02/01 15:04"))
	var booked, errs, watch, next []string
	e.Store.Read(func(st *model.State) {
		names := map[string]string{}
		for _, p := range st.Profiles {
			names[p.ID] = p.Label
		}
		who := func(id string) string {
			if l := names[id]; l != "" {
				return l
			}
			return "Gateway"
		}
		for _, l := range st.Log {
			if l.Time.Before(today) {
				break // il registro è dal più recente
			}
			if strings.Contains(l.Text, "✅") {
				booked = append(booked, "• "+who(l.ProfileID)+" — "+strings.TrimSpace(strings.TrimPrefix(l.Text, "✅")))
			}
			if l.Level == "error" {
				errs = append(errs, "• "+who(l.ProfileID)+" — "+l.Text)
			}
		}
		items := append([]model.Item(nil), st.Items...)
		sort.Slice(items, func(i, j int) bool { return items[i].Start.Before(items[j].Start) })
		for _, it := range items {
			switch it.State {
			case model.StateWatching, model.StateWaitingList:
				watch = append(watch, fmt.Sprintf("• %s — %s %s · %s", who(it.ProfileID), it.Name, fmtTime(it.Start), map[model.WatchState]string{model.StateWatching: "osservazione", model.StateWaitingList: "lista d'attesa"}[it.State]))
			case model.StatePending:
				ts := fireTimes(it, st.SettingsForProfile(it.ProfileID))
				if !ts[0].Before(tomorrow) && ts[0].Before(tomorrow.AddDate(0, 0, 1)) {
					hh := []string{}
					for _, t := range ts {
						hh = append(hh, t.In(mywellness.Rome).Format("15:04"))
					}
					next = append(next, fmt.Sprintf("• %s — %s %s · tentativi alle %s", who(it.ProfileID), it.Name, fmtTime(it.Start), strings.Join(hh, " e ")))
				}
			}
		}
	})
	section := func(title string, lines []string, empty string) {
		fmt.Fprintf(&b, "\n\n%s\n", title)
		if len(lines) == 0 {
			b.WriteString(empty)
			return
		}
		b.WriteString(strings.Join(lines, "\n"))
	}
	section("Prenotate oggi:", booked, "nessuna")
	section("Domani provo a prenotare:", next, "nessuna apertura")
	section("In osservazione / lista d'attesa:", watch, "nessuna")
	if len(errs) > 0 {
		section("⚠️ Errori di oggi:", errs, "")
	}
	return b.String()
}
