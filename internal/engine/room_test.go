package engine

import (
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/mywellness"
)

// lezione di prova: inizio in ora di Roma, sala, posti liberi e stato dell'utente nel calendario autenticato
func roomEv(id string, start time.Time, room string, free int, status string) mywellness.ClassEvent {
	loc := start.In(mywellness.Rome)
	opens := loc.AddDate(0, 0, -7).Format("2006-01-02T") + "07:00:00+01:00"
	return mywellness.ClassEvent{
		ID: id, Name: id, PartitionDate: 20261219, Room: room,
		StartDate: loc.Format("2006-01-02T15:04:05"), EndDate: loc.Add(45 * time.Minute).Format("2006-01-02T15:04:05"),
		MaxParticipants: 25, AvailablePlaces: free, NumberOfParticipants: 25 - free,
		BookingInfo: &mywellness.BookingInfo{BookingUserStatus: status, BookingAvailable: true, BookingOpensOn: opens},
	}
}

// Il caso di Simone del 12/12: Ginnastica Posturale e Total Body di sabato in Sala Fuoco, entrambe con 25 posti
// liberi ma «non disponibili» per l'utente, mentre le altre sale si prenotano.
func TestRoomClosedWhenAllRoomClassesUnavailable(t *testing.T) {
	now := time.Date(2026, 12, 12, 19, 56, 0, 0, mywellness.Rome)
	sat := time.Date(2026, 12, 19, 10, 30, 0, 0, mywellness.Rome)
	posturale := roomEv("posturale", sat, "Sala Fuoco", 25, "CannotBook")
	total := roomEv("total", sat.Add(time.Hour), "Sala Fuoco", 25, "CannotBook")
	reformer := roomEv("reformer", sat, "Studio Reformer", 3, "CanBook")
	day := []mywellness.ClassEvent{posturale, reformer, total}

	n, closed := roomClosed(day, posturale, false, now)
	if !closed || n != 1 {
		t.Fatalf("sala fuoco: atteso chiusa con 1 altra lezione, avuto %v %d", closed, n)
	}
	// la stessa regola vale partendo dall'altra lezione della sala
	if _, closed := roomClosed(day, total, false, now); !closed {
		t.Fatal("total body: attesa sala chiusa")
	}
	// una lezione prenotabile di un'altra sala non c'entra; la Reformer stessa non è chiusa
	if _, closed := roomClosed(day, reformer, false, now); closed {
		t.Fatal("studio reformer: la sala è aperta")
	}
}

func TestRoomOpenCases(t *testing.T) {
	now := time.Date(2026, 12, 12, 19, 56, 0, 0, mywellness.Rome)
	sat := time.Date(2026, 12, 19, 10, 30, 0, 0, mywellness.Rome)
	target := roomEv("posturale", sat, "Sala Fuoco", 25, "CannotBook")

	cases := []struct {
		name   string
		events []mywellness.ClassEvent
	}{
		// un'altra lezione della sala si può prenotare: la sala è aperta (il problema è solo di questa lezione)
		{"altra prenotabile", []mywellness.ClassEvent{target, roomEv("total", sat.Add(time.Hour), "Sala Fuoco", 25, "CanBook")}},
		// un'altra lezione della sala è piena: qualcuno ha prenotato, la sala è aperta
		{"altra piena", []mywellness.ClassEvent{target, roomEv("total", sat.Add(time.Hour), "Sala Fuoco", 0, "CannotBook")}},
		// da sola una lezione non basta per dire che la sala è chiusa
		{"sola nella sala", []mywellness.ClassEvent{target, roomEv("reformer", sat, "Studio Reformer", 3, "CanBook")}},
		// le lezioni della sala già iniziate non contano (a lezione passata il centro non fa prenotare comunque)
		{"altra già passata", []mywellness.ClassEvent{target, roomEv("mattina", now.Add(-2*time.Hour), "Sala Fuoco", 20, "CannotBook")}},
	}
	for _, c := range cases {
		if _, closed := roomClosed(c.events, target, false, now); closed {
			t.Errorf("%s: la sala non va considerata chiusa", c.name)
		}
	}

	// la lezione stessa prenotabile e nessun tentativo fallito: niente sala chiusa
	ok := roomEv("posturale", sat, "Sala Fuoco", 25, "CanBook")
	other := roomEv("total", sat.Add(time.Hour), "Sala Fuoco", 25, "CannotBook")
	if _, closed := roomClosed([]mywellness.ClassEvent{ok, other}, ok, false, now); closed {
		t.Error("lezione prenotabile senza tentativi falliti: la sala non è chiusa")
	}
	// …ma se la prenotazione è fallita pur con posti liberi conta come «non disponibile»
	if _, closed := roomClosed([]mywellness.ClassEvent{ok, other}, ok, true, now); !closed {
		t.Error("tentativo fallito + altra lezione non disponibile: attesa sala chiusa")
	}
	// prima dell'apertura delle prenotazioni niente decisioni
	early := time.Date(2026, 12, 12, 6, 0, 0, 0, mywellness.Rome)
	if _, closed := roomClosed([]mywellness.ClassEvent{target, other}, target, true, early); closed {
		t.Error("prima delle 07:00 di apertura la sala non va giudicata")
	}
	// iscritto o in lista d'attesa: non è «non disponibile»
	in := target
	in.IsParticipant = true
	if _, closed := roomClosed([]mywellness.ClassEvent{in, other}, in, false, now); closed {
		t.Error("iscritto: la sala non è chiusa")
	}
}

func TestNextDayRetry(t *testing.T) {
	now := time.Date(2026, 12, 12, 19, 56, 0, 0, mywellness.Rome)
	opens := time.Date(2026, 12, 12, 7, 0, 0, 0, mywellness.Rome)
	rule := time.Date(2026, 12, 12, 5, 1, 0, 0, mywellness.Rome)
	if got := nextDayRetry(now, &opens, &rule); !got.Equal(time.Date(2026, 12, 13, 7, 0, 0, 0, mywellness.Rome)) {
		t.Errorf("con l'apertura del centro: atteso domani 07:00, avuto %v", got)
	}
	if got := nextDayRetry(now, nil, &rule); !got.Equal(time.Date(2026, 12, 13, 5, 1, 0, 0, mywellness.Rome)) {
		t.Errorf("con la regola: atteso domani 05:01, avuto %v", got)
	}
	if got := nextDayRetry(now, nil, nil); !got.Equal(time.Date(2026, 12, 13, 7, 0, 0, 0, mywellness.Rome)) {
		t.Errorf("senza riferimenti: atteso domani 07:00, avuto %v", got)
	}
}

func TestPausedItem(t *testing.T) {
	now := time.Now()
	later := now.Add(time.Hour)
	before := now.Add(-time.Minute)
	if !paused(model.Item{PausedUntil: &later}, now) {
		t.Error("pausa nel futuro: la lezione resta ferma")
	}
	if paused(model.Item{PausedUntil: &before}, now) || paused(model.Item{}, now) {
		t.Error("pausa scaduta o assente: la lezione riparte")
	}
}
