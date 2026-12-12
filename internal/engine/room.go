package engine

import (
	"fmt"
	"strings"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/mywellness"
)

// Sala chiusa (0.2.25). Simone, 12/12/2026: il gateway provava a prenotare la Ginnastica Posturale di sabato 19 in
// Sala Fuoco tre volte ogni 15 secondi dalle 07:00 (8.283 tentativi in un giorno), ma la sala era chiusa: nell'app del
// centro tutte le lezioni di quella sala erano «Prenotazione non disponibile». «Quando è così incrocia i dati anche
// delle altre lezioni della stessa sala e se tutte nella stessa sala sono non disponibili smetti di provare e riprova
// il giorno successivo.»
//
// Il calendario pubblico (senza login) dice sempre «CanBook» se ci sono posti, anche per le lezioni passate: lo stato
// vero per l'utente c'è solo nel calendario letto con la sessione del profilo, che l'osservazione rilegge ogni 60 s.

// freePlaces: la lezione ha posti liberi secondo i numeri del calendario (non lo stato dell'utente).
func freePlaces(ev mywellness.ClassEvent) bool {
	if ev.AvailablePlaces > 0 {
		return true
	}
	return ev.MaxParticipants > 0 && ev.NumberOfParticipants < ev.MaxParticipants
}

// unavailableForUser: «Prenotazione non disponibile» come nell'app del centro. La lezione ha posti liberi e le
// prenotazioni sono aperte, l'utente non è iscritto né in lista d'attesa, ma il centro non gli permette di prenotare
// (stato diverso da «CanBook»). Una lezione piena non conta: «piena» vuol dire che la sala è aperta.
func unavailableForUser(ev mywellness.ClassEvent, now time.Time) bool {
	if ev.IsParticipant || ev.IsInWaitingList || !freePlaces(ev) {
		return false
	}
	if o := ev.OpensOn(); o != nil && now.Before(*o) {
		return false
	}
	bi := ev.BookingInfo
	return bi != nil && bi.BookingUserStatus != "" && bi.BookingUserStatus != "CanBook"
}

// roomClosed dice se la sala della lezione risulta chiusa quel giorno: la lezione stessa non è prenotabile (stato
// «non disponibile», o l'ultimo tentativo di prenotazione è fallito pur con posti liberi) e lo sono anche TUTTE le
// altre lezioni della stessa sala nello stesso giorno che non sono ancora iniziate. Serve almeno un'altra lezione
// della sala con cui incrociare i dati: da sola una lezione non basta a dire che la sala è chiusa.
// Restituisce quante altre lezioni della sala sono state confrontate.
func roomClosed(events []mywellness.ClassEvent, target mywellness.ClassEvent, targetFailed bool, now time.Time) (int, bool) {
	room := strings.TrimSpace(target.Room)
	if room == "" {
		return 0, false
	}
	open := target.OpensOn() == nil || !now.Before(*target.OpensOn())
	if !unavailableForUser(target, now) && !(targetFailed && open && freePlaces(target) && !target.IsParticipant && !target.IsInWaitingList) {
		return 0, false
	}
	day := target.Start().In(mywellness.Rome).Format("2006-01-02")
	others := 0
	for _, ev := range events {
		if ev.Key() == target.Key() || !strings.EqualFold(strings.TrimSpace(ev.Room), room) {
			continue
		}
		if ev.Start().In(mywellness.Rome).Format("2006-01-02") != day || !now.Before(ev.Start()) {
			continue // altro giorno, o già iniziata: a lezione passata il centro non fa più prenotare comunque
		}
		if !unavailableForUser(ev, now) {
			return others, false // un'altra lezione della sala si può prenotare (o è piena): la sala è aperta
		}
		others++
	}
	return others, others > 0
}

// nextDayRetry: il giorno dopo, all'ora in cui il centro apre le prenotazioni (dall'apertura comunicata, altrimenti
// dalla regola dello scheduler; 07:00 se non si sa niente).
func nextDayRetry(now time.Time, opens, rule *time.Time) time.Time {
	h, m := 7, 0
	if ref := opens; ref != nil {
		r := ref.In(mywellness.Rome)
		h, m = r.Hour(), r.Minute()
	} else if rule != nil {
		r := rule.In(mywellness.Rome)
		h, m = r.Hour(), r.Minute()
	}
	n := now.In(mywellness.Rome)
	return time.Date(n.Year(), n.Month(), n.Day()+1, h, m, 0, 0, mywellness.Rome)
}

// paused: la lezione è ferma fino a PausedUntil (sala chiusa) e in questo giro non va trattata.
func paused(it model.Item, now time.Time) bool {
	return it.PausedUntil != nil && now.Before(*it.PausedUntil)
}

// checkRoom applica la regola della sala chiusa dopo una lettura autenticata dell'osservazione. Se la sala risulta
// chiusa ferma la lezione fino al giorno dopo e restituisce true.
func (e *Engine) checkRoom(it model.Item, ev mywellness.ClassEvent, events []mywellness.ClassEvent) bool {
	now := time.Now()
	_, failed := e.failedAt[it.ID]
	others, closed := roomClosed(events, ev, failed, now)
	if !closed {
		return false
	}
	retry := nextDayRetry(now, ev.OpensOn(), fireAt(it, e.settingsFor(it.ProfileID)))
	if limit := it.Start.Add(-5 * time.Minute); retry.After(limit) {
		retry = limit // nessun giorno dopo utile: resta ferma fino alla chiusura delle prenotazioni
	}
	when := retry.In(mywellness.Rome)
	label := "domani alle " + when.Format("15:04")
	if when.YearDay() != now.In(mywellness.Rome).YearDay()+1 || when.Year() != now.In(mywellness.Rome).Year() {
		label = "il " + when.Format("2/1 alle 15:04")
	}
	day := ev.Start().In(mywellness.Rome).Format("2/1")
	msg := fmt.Sprintf("%s chiusa il %s? Questa e le altre %d lezioni della sala risultano «non disponibili»: smetto di provare e riprovo %s", strings.TrimSpace(ev.Room), day, others, label)
	if others == 1 {
		msg = fmt.Sprintf("%s chiusa il %s? Questa e l'altra lezione della sala risultano «non disponibili»: smetto di provare e riprovo %s", strings.TrimSpace(ev.Room), day, label)
	}
	e.setItem(it.ID, func(x *model.Item) { x.PausedUntil = &retry; x.LastMessage = msg })
	delete(e.nextPoll, it.ID)
	delete(e.failedAt, it.ID)
	e.logf("warn", it.ProfileID, "%s %s: %s", it.Name, fmtTime(it.Start), msg)
	return true
}
