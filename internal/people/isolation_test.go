package people

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sidimam/wellness-gateway/internal/mywellness"
)

// M2 (0.2.14): senza centri visibili non si vede nessun socio; con un centro si vedono solo i suoi.
func TestFacilityIsolation(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, x := range []struct{ fac, class, user string }{{"f1", "c1", "a"}, {"f2", "c2", "b"}} {
		meta := ClassMeta{ClassID: x.class, PartitionDate: 20261201, FacilityID: x.fac, Name: "Pilates", Start: time.Now()}
		if err := d.RecordParticipants(ctx, meta, []mywellness.Participant{{UserID: x.user, NickName: "socio-" + x.user}}); err != nil {
			t.Fatal(err)
		}
	}
	if ms, err := d.Members(ctx, nil, "", 50); err != nil || len(ms) != 0 {
		t.Fatalf("Members senza centri: %d soci, err %v", len(ms), err)
	}
	if ms, _ := d.Members(ctx, []string{"f1"}, "", 50); len(ms) != 1 || ms[0].ID != "a" {
		t.Fatalf("Members f1: %+v", ms)
	}
	if _, _, _, err := d.Member(ctx, "b", []string{"f1"}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("socio di un altro centro: err %v", err)
	}
	if _, _, _, err := d.Member(ctx, "a", nil); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("socio senza centri: err %v", err)
	}
	if ps, _, err := d.ClassParticipants(ctx, "c2", 20261201, []string{"f1"}); err != nil || len(ps) != 0 {
		t.Fatalf("partecipanti di un altro centro: %+v %v", ps, err)
	}
	if st := d.Stats(ctx, nil); st.Members != 0 || st.Classes != 0 {
		t.Fatalf("Stats senza centri: %+v", st)
	}
	if st := d.Stats(ctx, []string{"f1"}); st.Members != 1 || st.Classes != 1 {
		t.Fatalf("Stats f1: %+v", st)
	}
	if n := d.MemberCount(ctx); n != 2 {
		t.Fatalf("MemberCount: %d", n)
	}
	if fi, err := os.Stat(filepath.Join(dir, "people.db")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("permessi di people.db: %v %v", fi.Mode().Perm(), err)
	}
}
