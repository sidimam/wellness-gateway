package posture

import (
	"strings"
	"testing"
	"time"
)

func good() Facts {
	nnp := true
	return Facts{Version: "test", Users: 2, TrustProxy: true, UserLockWorks: true, WebIdle: 12 * time.Hour, WebIdleWorks: true,
		Headers:   struct{ Frame, NoSniff, CSP bool }{true, true, true},
		Timeouts:  struct{ Read, Write, Idle time.Duration }{time.Second, time.Second, time.Second},
		KeySource: "env", KeyEnvLen: 48, TokensHashed: true, Files: []File{{Name: "state.json", Mode: 0o600, Exists: true}},
		Linux: true, NoNewPrivs: &nnp, CapExtra: []string{}, MemLimit: "256 MiB", Alpine: "3.24"}
}

func TestEvaluateLevels(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	r := Evaluate(good(), now)
	if r.Score != 100 || r.Level != "alto" {
		t.Fatalf("tutto a posto: %d %s", r.Score, r.Level)
	}
	f := good()
	f.LANHeaderBelieved = true // rischio grave: sempre «basso»
	if r := Evaluate(f, now); r.Level != "basso" {
		t.Fatalf("rischio grave: %s (%d)", r.Level, r.Score)
	}
	f = good()
	f.Root = true // rischio di peso 2: niente «alto»
	if r := Evaluate(f, now); r.Level == "alto" {
		t.Fatalf("un rischio con livello alto (%d)", r.Score)
	}
	f = good()
	f.Alpine = "3.20" // fuori supporto da aprile 2026
	if r := Evaluate(f, now); r.Level != "basso" {
		t.Fatalf("base EOL: %s", r.Level)
	}
	f = good()
	f.Alpine = "3.21" // EOL 1/11/2026
	r = Evaluate(f, now)
	for _, c := range r.Checks {
		if c.ID == "base" && c.State != Risk {
			t.Fatalf("3.21 a dicembre 2026: %s", c.State)
		}
	}
}

func TestDevicesAndBuild(t *testing.T) {
	now := time.Now()
	f := good()
	f.Devices = []Device{
		{Name: "Web UI", User: "admin", LastSeen: now},
		{Name: "iPhone", User: "a", App: true, LastSeen: now, Build: 26},
		{Name: "iPhone", User: "b", App: true, LastSeen: now},
		{Name: "Web UI", User: "c", LastSeen: now.AddDate(0, 0, -90)},
	}
	r := Evaluate(f, now)
	st := map[string]Check{}
	for _, c := range r.Checks {
		st[c.ID] = c
	}
	if st["dispositivi"].State != Warn || st["build"].State != Warn {
		t.Fatalf("dispositivi %s, build %s", st["dispositivi"].State, st["build"].State)
	}
	if want := "Prima della build 27: iPhone (a): build 26. Build non ancora nota (si legge alla prossima apertura dell'app): iPhone (b)."; st["build"].Detail != want {
		t.Fatalf("dettaglio build: %q", st["build"].Detail)
	}
}

func TestParsers(t *testing.T) {
	nnp, extra := ParseProcStatus("Name:\tx\nNoNewPrivs:\t1\nCapBnd:\t00000000000000c1\n")
	if nnp == nil || !*nnp || len(extra) != 0 {
		t.Fatalf("CHOWN+SETGID+SETUID: %v %v", nnp, extra)
	}
	_, extra = ParseProcStatus("CapBnd:\t00000000a80425fb\n") // predefinite di Docker
	if len(extra) != 11 {
		t.Fatalf("capability di Docker in più: %v", extra)
	}
	for in, want := range map[string]string{"max\n": "max", "268435456\n": "256 MiB", "2147483648": "2 GiB", "9223372036854771712": "max", "": ""} {
		if got := ParseMemLimit(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
	if ParseAlpine("3.24.1\n") != "3.24" {
		t.Error("ParseAlpine")
	}
}

func TestProxyFacts(t *testing.T) {
	now := time.Now()
	st := func(f Facts) string {
		for _, c := range Evaluate(f, now).Checks {
			if c.ID == "blocco" {
				return c.State
			}
		}
		return ""
	}
	f := good()
	f.ProxyIgnored, f.ProxyIgnoredPeer = 3, "192.168.0.20" // header solo da indirizzi non fidati: cloudflared non riconosciuto
	if s := st(f); s != Warn {
		t.Fatalf("cloudflared non fidato: %s", s)
	}
	f.ProxyTrustedPeer, f.ProxyTrustedAt = "172.17.0.9", now // cloudflared fidato: gli header falsi dalla LAN sono solo ignorati
	if s := st(f); s != OK {
		t.Fatalf("header falsi ignorati: %s", s)
	}
}

func TestKeyCheck(t *testing.T) {
	now := time.Now()
	st := func(f Facts) string {
		for _, c := range Evaluate(f, now).Checks {
			if c.ID == "chiave" {
				return c.State
			}
		}
		return ""
	}
	for _, x := range []struct {
		src  string
		n    int
		file bool
		want string
	}{{"file", 0, true, Warn}, {"env-raw", 64, true, Warn}, {"env-raw", 64, false, OK}, {"env", 12, false, Warn}, {"env", 40, false, OK}, {"env", 40, true, Warn}} {
		f := good()
		f.KeySource, f.KeyEnvLen, f.KeyFile = x.src, x.n, x.file
		if got := st(f); got != x.want {
			t.Errorf("%s/%d/file=%v: %s, atteso %s", x.src, x.n, x.file, got, x.want)
		}
	}
}

// 0.2.29: «Sessioni della web UI» è a posto solo se le sessioni scadono e non ne restano di scadute nello stato.
func TestWebSessionsCheck(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	state := func(f Facts) (string, string) {
		for _, c := range Evaluate(f, now).Checks {
			if c.ID == "sessioni" {
				return c.State, c.Detail
			}
		}
		t.Fatal("controllo «sessioni» mancante")
		return "", ""
	}
	f := good()
	f.WebOpen = 2
	if st, det := state(f); st != OK || !strings.Contains(det, "12 ore") {
		t.Fatalf("a posto: %s %q", st, det)
	}
	f = good()
	f.WebIdle = 0
	if st, _ := state(f); st != Warn {
		t.Fatalf("sessioni che non scadono: %s", st)
	}
	f = good()
	f.WebIdleWorks = false
	if st, _ := state(f); st != Warn {
		t.Fatalf("prova fallita: %s", st)
	}
	f = good()
	f.WebStale = 3
	if st, det := state(f); st != Warn || !strings.Contains(det, "3 sessioni scadute") {
		t.Fatalf("sessioni scadute nello stato: %s %q", st, det)
	}
}
