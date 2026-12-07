package people

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/mywellness"
)

// Nome e cognome: salvati per i profili pubblici, cercabili, cancellati quando il socio rende privato il profilo.
func TestNames(t *testing.T) {
	ctx := context.Background()
	d, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	meta := ClassMeta{ClassID: "c1", PartitionDate: 20261030, FacilityID: "f1", Name: "Reformer", Start: time.Now()}
	parts := []mywellness.Participant{{UserID: "a", NickName: "dani"}, {UserID: "b", NickName: "", Private: true}}
	if err := d.RecordParticipants(ctx, meta, parts); err != nil {
		t.Fatal(err)
	}
	if got := d.NeedName(ctx, []string{"a", "b"}); len(got) != 1 || got[0] != "a" {
		t.Fatalf("NeedName: %v", got)
	}
	if got := d.MissingNames(ctx, "f1", 10); len(got) != 1 || got[0] != "a" {
		t.Fatalf("MissingNames: %v", got)
	}
	if err := d.SetName(ctx, "a", "Daniela", "Manieri", false); err != nil {
		t.Fatal(err)
	}
	if got := d.NeedName(ctx, []string{"a"}); len(got) != 0 {
		t.Fatalf("nome appena letto non va riletto: %v", got)
	}
	ms, err := d.Members(ctx, []string{"f1"}, "manieri dan", 10)
	if err == nil && len(ms) == 0 {
		ms, err = d.Members(ctx, []string{"f1"}, "Manieri Daniela", 10)
	}
	if err != nil || len(ms) != 1 || ms[0].FirstName != "Daniela" || ms[0].LastName != "Manieri" {
		t.Fatalf("ricerca per nome: %+v %v", ms, err)
	}
	// il socio rende privato il profilo: alla lettura successiva dei partecipanti il nome sparisce
	parts[0].Private = true
	if err := d.RecordParticipants(ctx, meta, parts); err != nil {
		t.Fatal(err)
	}
	m, _, _, err := d.Member(ctx, "a", []string{"f1"})
	if err != nil || m.FirstName != "" || m.LastName != "" || !m.Private {
		t.Fatalf("privato: %+v %v", m, err)
	}
}

// Lezione senza partecipanti registrati: lista vuota, non nil (in JSON "[]" e non "null", che l'app non sa leggere).
func TestClassParticipantsEmpty(t *testing.T) {
	ctx := context.Background()
	d, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	ms, _, err := d.ClassParticipants(ctx, "nessuna", 20261130, []string{"f1"})
	if err != nil {
		t.Fatal(err)
	}
	if ms == nil {
		t.Fatal("ClassParticipants ha restituito nil: in JSON diventa null")
	}
	if b, _ := json.Marshal(map[string]any{"participants": ms}); string(b) != `{"participants":[]}` {
		t.Fatalf("JSON: %s", b)
	}
}

// Le build 29 e 30 dell'app decodificano la scheda del socio con `leaderboard` obbligatorio: anche senza classifica
// (in produzione la tabella è vuota) deve uscire `[]`, mai null né assente, anche ora che la web UI non la mostra.
func TestMemberLeaderboardNeverNull(t *testing.T) {
	ctx := context.Background()
	d, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	meta := ClassMeta{ClassID: "c1", PartitionDate: 20261201, FacilityID: "f1", Name: "Pilates", Start: time.Now()}
	if err := d.RecordParticipants(ctx, meta, []mywellness.Participant{{UserID: "a", NickName: "socio-a"}}); err != nil {
		t.Fatal(err)
	}
	ms, err := d.Members(ctx, []string{"f1"}, "", 50)
	if err != nil || len(ms) != 1 {
		t.Fatalf("soci: %d %v", len(ms), err)
	}
	m, att, lb, err := d.Member(ctx, ms[0].ID, []string{"f1"})
	if err != nil {
		t.Fatal(err)
	}
	// stessa mappa di peopleMember in internal/server
	b, _ := json.Marshal(map[string]any{"member": m, "attendance": att, "leaderboard": lb})
	var out map[string]json.RawMessage
	_ = json.Unmarshal(b, &out)
	if string(out["leaderboard"]) != "[]" {
		t.Fatalf("leaderboard nella scheda del socio: %s", out["leaderboard"])
	}
}
