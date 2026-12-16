package store

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sidimam/wellness-gateway/internal/model"
)

// legacyEncrypt cifra come fino alla 0.2.14 (senza AAD, senza prefisso).
func legacyEncrypt(t *testing.T, s *Store, plain string) string {
	t.Helper()
	g, err := s.gcm()
	if err != nil {
		t.Fatal(err)
	}
	nonce := make([]byte, g.NonceSize())
	return base64.StdEncoding.EncodeToString(g.Seal(nonce, nonce, []byte(plain), nil))
}

// 0.2.15 (M4): uno stato della 0.2.14 si converte da solo, senza perdere niente, con una copia di com'era.
func TestMigrationFrom0214(t *testing.T) {
	t.Setenv("WG_SECRET_KEY", "")
	dir := t.TempDir()
	s0, err := Open(dir) // crea secret.key e uno stato vuoto
	if err != nil {
		t.Fatal(err)
	}
	bearer := NewToken()
	legacy := map[string]any{
		"users":    []any{map[string]any{"id": "u1", "username": "prova", "isAdmin": true, "passwordHash": "h", "salt": "s"}},
		"devices":  []any{map[string]any{"userId": "u1", "name": "iPhone", "selfOnly": true, "token": bearer}},
		"profiles": []any{map[string]any{"id": "p1", "label": "Prova", "username": "prova@example.com", "passwordEnc": legacyEncrypt(t, s0, "password-di-prova"), "token": "sessione-mw", "mwUserId": "mw1"}},
		"settings": model.DefaultSettings(),
	}
	data, _ := json.Marshal(legacy)
	if err := os.WriteFile(filepath.Join(dir, "state.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}

	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	var dev model.Device
	var pr model.Profile
	s.Read(func(st *model.State) { dev, pr = st.Devices[0], st.Profiles[0] })
	if dev.Token != HashToken(bearer) || !dev.SelfOnly {
		t.Fatalf("dispositivo: %+v", dev)
	}
	if pw, err := s.ProfilePassword(pr); err != nil || pw != "password-di-prova" {
		t.Fatalf("password dopo la migrazione: %q %v", pw, err)
	}
	if pr.Token != "sessione-mw" || !strings.HasPrefix(pr.PasswordEnc, encV2) {
		t.Fatalf("profilo: token %q, passwordEnc %q", pr.Token, pr.PasswordEnc[:3])
	}
	disk, _ := os.ReadFile(filepath.Join(dir, "state.json"))
	if strings.Contains(string(disk), bearer) || strings.Contains(string(disk), "sessione-mw") {
		t.Fatal("segreti in chiaro ancora su disco")
	}
	if pd, n, pmw, noAAD, err := s.AtRest(); err != nil || pd != 0 || n != 1 || pmw != 0 || noAAD != 0 {
		t.Fatalf("AtRest: %d/%d %d %d %v", pd, n, pmw, noAAD, err)
	}
	bak, err := os.ReadFile(filepath.Join(dir, "state.json.pre-0.2.15"))
	if err != nil || string(bak) != string(data) {
		t.Fatalf("copia prima della migrazione: %v", err)
	}
	if fi, _ := os.Stat(filepath.Join(dir, "state.json.pre-0.2.15")); fi.Mode().Perm() != 0o600 {
		t.Fatalf("permessi della copia: %o", fi.Mode().Perm())
	}
	// riapertura: niente da convertire, stessi valori
	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s2.Read(func(st *model.State) { pr = st.Profiles[0]; dev = st.Devices[0] })
	if pw, _ := s2.ProfilePassword(pr); pw != "password-di-prova" || pr.Token != "sessione-mw" || dev.Token != HashToken(bearer) {
		t.Fatal("seconda apertura diversa")
	}
	// AAD: la password di p1 copiata su un altro profilo non si decifra
	other := pr
	other.ID = "p2"
	if _, err := s2.ProfilePassword(other); err == nil {
		t.Fatal("password decifrata su un profilo diverso")
	}
}

func TestHexKey(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WG_SECRET_KEY", "")
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	enc, _ := s.SealProfilePassword("p1", "segreto")
	kf, _ := os.ReadFile(filepath.Join(dir, "secret.key"))
	// la stessa chiave spostata nel template come hex:… decifra le password esistenti
	t.Setenv("WG_SECRET_KEY", "hex:"+string(kf))
	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pw, err := s2.ProfilePassword(model.Profile{ID: "p1", PasswordEnc: enc}); err != nil || pw != "segreto" {
		t.Fatalf("hex: %q %v", pw, err)
	}
	if src, n, file := s2.KeyInfo(); src != "env-raw" || n != 64 || !file {
		t.Fatalf("KeyInfo: %s %d %v", src, n, file)
	}
	t.Setenv("WG_SECRET_KEY", "hex:non-valida")
	if _, err := Open(t.TempDir()); err == nil {
		t.Fatal("chiave hex non valida accettata")
	}
}

// 0.2.29: i dispositivi della web UI di prima prendono il campo Web dal nome; «Web UI (Pocket ID)» torna senza
// SelfOnly (la migrazione v0.1.12 glielo metteva a ogni avvio); i dispositivi dell'app restano SelfOnly.
func TestMigrationWebDevices(t *testing.T) {
	t.Setenv("WG_SECRET_KEY", "")
	dir := t.TempDir()
	s0, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	_ = s0.Update(func(st *model.State) error {
		st.Devices = []model.Device{
			{Token: HashToken(NewToken()), UserID: "u1", Name: "Web UI"},
			{Token: HashToken(NewToken()), UserID: "u1", Name: "Web UI (Pocket ID)", SelfOnly: true},
			{Token: HashToken(NewToken()), UserID: "u1", Name: "iPhone", SelfOnly: true},
			{Token: HashToken(NewToken()), UserID: "u1", Name: "iPad"},
		}
		return nil
	})
	s1, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][2]bool{ // nome → {Web, SelfOnly}
		"Web UI": {true, false}, "Web UI (Pocket ID)": {true, false}, "iPhone": {false, true}, "iPad": {false, true},
	}
	s1.Read(func(st *model.State) {
		if len(st.Devices) != len(want) {
			t.Fatalf("dispositivi: %d", len(st.Devices))
		}
		for _, d := range st.Devices {
			if w := want[d.Name]; d.Web != w[0] || d.SelfOnly != w[1] {
				t.Errorf("%s: Web=%v SelfOnly=%v, voluto %v %v", d.Name, d.Web, d.SelfOnly, w[0], w[1])
			}
		}
	})
}
