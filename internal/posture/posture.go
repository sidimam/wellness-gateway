// Package posture calcola il livello di sicurezza di gateway, container e app iPhone (0.2.14, richiesta di Simone del
// 6/12/2026: «nelle impostazioni metti un indicatore di security posture come hai fatto per iCloud Control»).
//
// Qui solo la logica: il server raccoglie i fatti veri (utenti, prove sul proprio codice, intestazioni di una risposta,
// permessi dei file, /proc del container, dispositivi collegati) ed Evaluate li trasforma in controlli con un punteggio.
// Nessun controllo è scritto «a mano»: se un fatto cambia, cambia anche il risultato. Riferimento: audit del 5/12/2026
// (RepoCasa docs/sicurezza/sessioni/wellness.md). Stesso schema di iCloud Control (gui/posture.py).
package posture

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"time"
)

// Stati di un controllo.
const (
	OK   = "ok"
	Warn = "attenzione"
	Risk = "rischio"
)

var val = map[string]float64{OK: 1, Warn: 0.5, Risk: 0}

// Aree, nell'ordine in cui si mostrano.
var Areas = []string{"Gateway", "Container", "App iPhone"}

// DeviceOldDays: un dispositivo non visto da più giorni di così va revocato.
const DeviceOldDays = 60

// MinAppBuild: prima build dell'app con Keychain solo sul dispositivo, redirect bloccati e Siri con sblocco.
const MinAppBuild = 27

// AlpineEOL: fine del supporto dei rami Alpine (https://alpinelinux.org/releases.json, letto il 6/12/2026).
var AlpineEOL = map[string]string{
	"3.19": "2025-11-01", "3.20": "2026-04-01", "3.21": "2026-11-01", "3.22": "2027-05-01",
	"3.23": "2027-11-01", "3.24": "2028-06-01", "3.25": "2028-11-01",
}

// Check è una riga dell'indicatore.
type Check struct {
	Area    string `json:"area"`
	ID      string `json:"id"`
	Title   string `json:"titolo"`
	State   string `json:"stato"`
	Weight  int    `json:"peso"`
	Detail  string `json:"dettaglio"`
	Remedy  string `json:"rimedio,omitempty"`
	Pending bool   `json:"inArrivo,omitempty"` // il rimedio è già pianificato in una versione successiva
}

// Report è il risultato completo.
type Report struct {
	Score    int            `json:"punteggio"`
	Level    string         `json:"livello"` // alto, medio, basso
	Checks   []Check        `json:"controlli"`
	Areas    map[string]int `json:"aree"`
	Counts   map[string]int `json:"conteggi"`
	At       time.Time      `json:"quando"`
	Version  string         `json:"versione"`
	AreaList []string       `json:"elencoAree"`
}

// Device è un dispositivo collegato (web UI o app).
type Device struct {
	Name     string
	User     string // nome dell'utente a cui appartiene
	App      bool   // app iOS (non la web UI)
	LastSeen time.Time
	Build    int // build dell'app dallo User-Agent; 0 = non nota
}

// File è un file di /config con i suoi permessi.
type File struct {
	Name   string
	Mode   os.FileMode
	Exists bool
}

// Facts sono i fatti raccolti dal server.
type Facts struct {
	Version string
	Users   int

	// Blocco dei tentativi di accesso
	TrustProxy        bool
	LANHeaderBelieved bool      // prova: una richiesta dalla LAN con CF-Connecting-IP falso cambia l'indirizzo usato
	UserLockWorks     bool      // prova: 10 errori sullo stesso nome utente lo bloccano anche da indirizzi diversi
	ProxyTrustedPeer  string    // ultimo proxy fidato da cui è arrivata una richiesta (cloudflared)
	ProxyTrustedAt    time.Time // zero = nessuna richiesta via proxy fidato da quando il gateway è partito
	ProxyIgnoredPeer  string    // ultimo indirizzo non fidato che ha mandato header del proxy
	ProxyIgnored      int       // quante volte

	// Sessioni della web UI (0.2.29)
	WebIdle      time.Duration // dopo quanto scade una sessione web non usata; 0 = non scade
	WebIdleWorks bool          // prova: una sessione web ferma da più di WebIdle non vale, una dell'app sì
	WebOpen      int           // sessioni web valide adesso
	WebStale     int           // sessioni web scadute ancora nello stato (la pulizia oraria le toglie)

	Headers  struct{ Frame, NoSniff, CSP bool }
	Timeouts struct{ Read, Write, Idle time.Duration }

	PeopleReady   bool
	PeopleLeak    bool // prova: con nessun centro visibile la ricerca dei soci restituisce qualcuno
	PeopleMembers int  // soci nel database (solo per il dettaglio)

	TelegramOn       bool
	TelegramRedacted bool // prova: un errore di rete con l'URL del bot non contiene più il token

	KeySource     string // "env" (frase in WG_SECRET_KEY), "env-raw" (WG_SECRET_KEY=hex:…) o "file" (secret.key)
	KeyEnvLen     int
	KeyFile       bool // secret.key è in /config
	TokensHashed  bool
	PlainMWTokens int
	NoAAD         int // password mywellness cifrate senza il profilo come AAD
	Files         []File
	APNSKey       *File

	Linux      bool // i controlli del container hanno senso solo dentro Linux
	Root       bool
	NoNewPrivs *bool
	CapExtra   []string // capability oltre a quelle che servono a su-exec (nil = non letto)
	MemLimit   string   // "max" = nessun limite; "" = non letto
	Alpine     string   // ramo, es. "3.24"; "" = non Alpine

	Devices []Device
}

func (d Device) label() string {
	if d.User == "" {
		return d.Name
	}
	return d.Name + " (" + d.User + ")"
}

// list unisce i nomi, al massimo 6 (poi «e altri N»).
func list(names []string) string {
	if len(names) <= 6 {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s e altri %d", strings.Join(names[:6], ", "), len(names)-6)
}

func c(area, id, title, state string, weight int, detail, remedy string) Check {
	return Check{Area: area, ID: id, Title: title, State: state, Weight: weight, Detail: detail, Remedy: remedy}
}

// dur: «30 s», «2 min», «12 ore».
func dur(d time.Duration) string {
	if d >= time.Hour && d%time.Hour == 0 {
		return fmt.Sprintf("%d %s", int(d/time.Hour), pick(d == time.Hour, "ora", "ore"))
	}
	if d >= time.Minute && d%time.Minute == 0 {
		return fmt.Sprintf("%d min", int(d/time.Minute))
	}
	return fmt.Sprintf("%d s", int(d/time.Second))
}

func pick(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

func gateway(f Facts) []Check {
	const A = "Gateway"
	var out []Check
	out = append(out, c(A, "setup", "Configurazione iniziale chiusa", pick(f.Users > 0, OK, Risk), 3,
		pick(f.Users > 0, fmt.Sprintf("%d %s; il primo avvio (creazione dell'amministratore) non è più disponibile.", f.Users, pick(f.Users == 1, "utente", "utenti")),
			"Nessun utente: chi apre per primo la pagina crea l'amministratore."),
		pick(f.Users > 0, "", "Completa subito il primo avvio dalla web UI.")))

	// Blocco dei tentativi
	{
		st, det, rem := OK, "", ""
		switch {
		case f.LANHeaderBelieved:
			st = Risk
			det = "Una richiesta dalla LAN con un CF-Connecting-IP inventato cambia l'indirizzo usato dal blocco: si possono fare tentativi di password illimitati."
			rem = "Togli la LAN da TRUSTED_PROXIES: lì vanno solo gli indirizzi di cloudflared (predefinito: reti Docker)."
		case f.TrustProxy && f.ProxyIgnored > 0 && f.ProxyTrustedAt.IsZero():
			// header del proxy solo da indirizzi non fidati: probabilmente cloudflared non è nell'elenco
			st = Warn
			det = fmt.Sprintf("Arrivano header del proxy da %s, che non è tra i proxy fidati: vengono ignorati, quindi tutte le richieste che passano di lì contano come un solo indirizzo.", f.ProxyIgnoredPeer)
			rem = "Se " + f.ProxyIgnoredPeer + " è cloudflared, aggiungilo a TRUSTED_PROXIES nel template."
		default:
			det = "5 errori dallo stesso indirizzo o 10 sullo stesso nome utente bloccano l'accesso per 15 minuti; gli header del proxy contano solo se arrivano da cloudflared."
			if f.TrustProxy && !f.ProxyTrustedAt.IsZero() {
				det += fmt.Sprintf(" Ultimo accesso via proxy da %s (fidato).", f.ProxyTrustedPeer)
			}
			if f.TrustProxy && f.ProxyIgnored > 0 {
				det += fmt.Sprintf(" Header del proxy ignorati %d volte (ultima da %s): lì conta l'indirizzo vero.", f.ProxyIgnored, f.ProxyIgnoredPeer)
			}
		}
		if !f.UserLockWorks {
			if st == OK {
				st = Warn
			}
			det += " Il blocco per nome utente non funziona."
		}
		out = append(out, c(A, "blocco", "Blocco dei tentativi di accesso", st, 3, det, rem))
	}

	// Sessioni della web UI (0.2.29): prima non scadevano mai sul server.
	{
		st, det, rem := OK, "", ""
		switch {
		case f.WebIdle <= 0 || !f.WebIdleWorks:
			st = Warn
			det = "Le sessioni della web UI non scadono: un token copiato mentre la scheda è aperta vale finché qualcuno non preme «Esci»."
			rem = "Aggiorna il gateway alla 0.2.29 o successiva."
		case f.WebStale > 0:
			st = Warn
			det = fmt.Sprintf("Le sessioni scadono dopo %s senza uso, ma %d %s ancora nello stato.", dur(f.WebIdle), f.WebStale, pick(f.WebStale == 1, "sessione scaduta è", "sessioni scadute sono"))
			rem = "La pulizia passa ogni ora; se restano, riavvia il container."
		default:
			det = fmt.Sprintf("La web UI chiede di nuovo l'accesso dopo %s senza uso (gli aggiornamenti automatici della pagina non contano); le sessioni scadute si tolgono da sole ogni ora. Le app restano collegate per le notifiche. Sessioni web aperte: %d.", dur(f.WebIdle), f.WebOpen)
		}
		out = append(out, c(A, "sessioni", "Sessioni della web UI", st, 2, det, rem))
	}

	hok := f.Headers.Frame && f.Headers.NoSniff && f.Headers.CSP
	out = append(out, c(A, "header", "Header di sicurezza e CSP", pick(hok, OK, Warn), 1,
		pick(hok, "Ogni pagina vieta l'incorniciamento, il tipo dei file non si indovina e gli script vengono solo dal gateway (CSP).",
			"Manca un header: X-Frame-Options, X-Content-Type-Options o Content-Security-Policy."), ""))

	tok := f.Timeouts.Read > 0 && f.Timeouts.Write > 0 && f.Timeouts.Idle > 0
	out = append(out, c(A, "timeout", "Timeout delle connessioni", pick(tok, OK, Warn), 1,
		pick(tok, fmt.Sprintf("Lettura %s, scrittura %s, inattività %s: una connessione lenta non tiene occupato il server.", dur(f.Timeouts.Read), dur(f.Timeouts.Write), dur(f.Timeouts.Idle)),
			"Senza timeout di lettura e scrittura molte connessioni lente possono esaurire le risorse."), ""))

	if f.PeopleReady {
		out = append(out, c(A, "soci", "Soci visibili solo ai centri dei propri profili", pick(f.PeopleLeak, Risk, OK), 3,
			pick(f.PeopleLeak, "Un utente senza profili visibili vede i soci di tutti i centri.",
				fmt.Sprintf("%d soci nel database; ognuno vede solo quelli dei centri dei suoi profili, schede e partecipanti compresi.", f.PeopleMembers)),
			pick(f.PeopleLeak, "Aggiorna il gateway (correzione M2 della 0.2.14).", "")))
	}
	if f.TelegramOn {
		out = append(out, c(A, "telegram", "Token del bot Telegram fuori da log e risposte", pick(f.TelegramRedacted, OK, Risk), 2,
			pick(f.TelegramRedacted, "Gli errori di invio non contengono più l'URL con il token del bot.",
				"Un errore di rete scrive nel log l'URL …/bot<token>/sendMessage."),
			pick(f.TelegramRedacted, "", "Aggiorna il gateway (correzione M3 della 0.2.14) e rigenera il token con @BotFather.")))
	}

	// Segreti in /config
	keyRem := "Nel template metti WG_SECRET_KEY = «hex:» seguito dal contenuto di secret.key (dalla 0.2.15 la chiave si usa così com'è: le password restano valide), riavvia, controlla che i profili facciano il login e poi cancella secret.key da /config (una copia resta nel kit)."
	switch {
	case f.KeySource == "file":
		out = append(out, c(A, "chiave", "Chiave di cifratura delle password mywellness", Warn, 2,
			"La chiave è in /config/secret.key, accanto a state.json: chi ha una copia della cartella (backup compresi) può decifrare le password.", keyRem))
	case f.KeyFile:
		out = append(out, c(A, "chiave", "Chiave di cifratura delle password mywellness", Warn, 2,
			"La chiave arriva da WG_SECRET_KEY, ma in /config c'è ancora secret.key: se è la stessa chiave, una copia della cartella basta ancora per decifrare.",
			"Controlla che i profili facciano il login, poi cancella secret.key da /config."))
	case f.KeySource == "env-raw":
		out = append(out, c(A, "chiave", "Chiave di cifratura delle password mywellness", OK, 2,
			"Chiave casuale da 32 byte in WG_SECRET_KEY (hex:…), fuori da /config: una copia della cartella non basta per decifrare.", ""))
	default:
		ok := f.KeyEnvLen >= 32
		out = append(out, c(A, "chiave", "Chiave di cifratura delle password mywellness", pick(ok, OK, Warn), 2,
			pick(ok, fmt.Sprintf("WG_SECRET_KEY nel template (%d caratteri): non sta in /config, quindi una copia della cartella non basta per decifrare.", f.KeyEnvLen),
				fmt.Sprintf("WG_SECRET_KEY ha solo %d caratteri: la chiave è lo SHA-256 della frase, che si può indovinare.", f.KeyEnvLen)),
			pick(ok, "", "Usa una chiave casuale: WG_SECRET_KEY = «hex:» + 64 caratteri esadecimali (le password dei profili vanno poi reinserite).")))
	}
	out = append(out, c(A, "token", "Token dei dispositivi salvati come impronta", pick(f.TokensHashed, OK, Warn), 2,
		pick(f.TokensHashed, "In state.json c'è solo l'impronta SHA-256 dei token: chi copia il file non può entrare come i dispositivi collegati.",
			"I token di web UI e app sono in chiaro in state.json: chi copia il file entra come quei dispositivi."),
		pick(f.TokensHashed, "", "Riavvia il gateway (dalla 0.2.15 la conversione è automatica e i dispositivi restano collegati).")))
	out = append(out, c(A, "mwtoken", "Sessioni mywellness cifrate", pick(f.PlainMWTokens == 0, OK, Warn), 1,
		pick(f.PlainMWTokens == 0, "In state.json non c'è nessuna sessione mywellness in chiaro: sono cifrate come le password.",
			fmt.Sprintf("%d sessioni mywellness (durano circa un'ora) sono in chiaro in state.json.", f.PlainMWTokens)),
		pick(f.PlainMWTokens == 0, "", "Riavvia il gateway (dalla 0.2.15 la conversione è automatica).")))
	out = append(out, c(A, "aad", "Password mywellness legate al proprio profilo", pick(f.NoAAD == 0, OK, Warn), 1,
		pick(f.NoAAD == 0, "Ogni password cifrata vale solo per il suo profilo (AAD): spostata su un altro profilo non si decifra.",
			fmt.Sprintf("%d password cifrate senza il profilo come AAD (formato precedente alla 0.2.15).", f.NoAAD)),
		pick(f.NoAAD == 0, "", "Riavvia il gateway: la conversione è automatica; se resta, la chiave non è quella con cui erano state cifrate.")))

	var open []string
	for _, fl := range f.Files {
		if fl.Exists && fl.Mode.Perm()&0o077 != 0 {
			open = append(open, fmt.Sprintf("%s (%o)", fl.Name, fl.Mode.Perm()))
		}
	}
	names := []string{}
	for _, fl := range f.Files {
		if fl.Exists {
			names = append(names, fl.Name)
		}
	}
	out = append(out, c(A, "file", "Permessi dei file in /config", pick(len(open) == 0, OK, Warn), 2,
		pick(len(open) == 0, strings.Join(names, ", ")+": leggibili solo dal gateway (600).", "Leggibili anche da altri: "+strings.Join(open, ", ")),
		pick(len(open) == 0, "", "chmod 600 su questi file (il gateway li crea già così).")))
	return out
}

func container(f Facts, now time.Time) []Check {
	const A = "Container"
	if !f.Linux {
		return nil
	}
	var out []Check
	out = append(out, c(A, "utente", "Gira senza privilegi di root", pick(f.Root, Risk, OK), 2,
		pick(f.Root, "Il processo gira come root.", "Il processo gira come nobody (99:100); root serve solo all'avvio per sistemare i permessi di /config."),
		pick(f.Root, "Controlla entrypoint.sh (su-exec 99:100).", "")))
	if f.Alpine != "" {
		eol, known := AlpineEOL[f.Alpine]
		st, det, rem := OK, "", ""
		if !known {
			st, det = Warn, "Alpine "+f.Alpine+": data di fine supporto non nota a questa versione del gateway."
		} else {
			t, _ := time.Parse("2006-01-02", eol)
			days := int(math.Floor(t.Sub(now).Hours() / 24))
			switch {
			case days < 0:
				st, det, rem = Risk, fmt.Sprintf("Alpine %s è fuori supporto dal %s: niente più correzioni di sicurezza.", f.Alpine, eol), "Aggiorna il gateway (base Alpine nuova)."
			case days < 90:
				st, det, rem = Warn, fmt.Sprintf("Alpine %s esce dal supporto il %s (fra %d giorni).", f.Alpine, eol, days), "Aggiorna la base nel Dockerfile."
			default:
				det = fmt.Sprintf("Alpine %s, supportata fino al %s.", f.Alpine, eol)
			}
		}
		out = append(out, c(A, "base", "Immagine base supportata", st, 3, det, rem))
	}
	if f.NoNewPrivs != nil {
		out = append(out, c(A, "nnp", "Niente nuovi privilegi (no-new-privileges)", pick(*f.NoNewPrivs, OK, Warn), 1,
			pick(*f.NoNewPrivs, "Nessun programma del container può ottenere più privilegi di quelli con cui parte.",
				"Un programma setuid nel container potrebbe ottenere privilegi in più."),
			pick(*f.NoNewPrivs, "", "Negli Extra Parameters del template: --security-opt no-new-privileges:true")))
	}
	if f.CapExtra != nil {
		out = append(out, c(A, "cap", "Solo le capability necessarie", pick(len(f.CapExtra) == 0, OK, Warn), 1,
			pick(len(f.CapExtra) == 0, "Restano solo CHOWN, SETUID e SETGID (servono all'avvio per /config e su-exec).",
				fmt.Sprintf("Il container ha %d capability in più del necessario: %s.", len(f.CapExtra), strings.Join(f.CapExtra, ", "))),
			pick(len(f.CapExtra) == 0, "", "Negli Extra Parameters: --cap-drop ALL --cap-add CHOWN --cap-add SETUID --cap-add SETGID")))
	}
	if f.MemLimit != "" {
		out = append(out, c(A, "memoria", "Limite di memoria", pick(f.MemLimit == "max", Warn, OK), 1,
			pick(f.MemLimit == "max", "Nessun limite: un errore o un attacco può consumare la memoria del NAS.", "Limite di memoria: "+f.MemLimit+"."),
			pick(f.MemLimit == "max", "Negli Extra Parameters: --memory=256m", "")))
	}
	return out
}

func app(f Facts, now time.Time) []Check {
	const A = "App iPhone"
	var out []Check
	var old []string
	for _, d := range f.Devices {
		if now.Sub(d.LastSeen) > DeviceOldDays*24*time.Hour {
			old = append(old, d.label())
		}
	}
	sort.Strings(old)
	out = append(out, c(A, "dispositivi", "Dispositivi collegati in uso", pick(len(old) == 0, OK, Warn), 2,
		pick(len(old) == 0, fmt.Sprintf("%d dispositivi, tutti visti negli ultimi %d giorni.", len(f.Devices), DeviceOldDays),
			fmt.Sprintf("%d su %d non si collegano da più di %d giorni: %s.", len(old), len(f.Devices), DeviceOldDays, list(old))),
		pick(len(old) == 0, "", "Revocali da Utenti › scheda dell'utente › Dispositivi.")))
	var oldApp, unknown []string
	apps := 0
	for _, d := range f.Devices {
		if !d.App || now.Sub(d.LastSeen) > DeviceOldDays*24*time.Hour {
			continue
		}
		apps++
		switch {
		case d.Build == 0:
			unknown = append(unknown, d.label())
		case d.Build < MinAppBuild:
			oldApp = append(oldApp, fmt.Sprintf("%s: build %d", d.label(), d.Build))
		}
	}
	sort.Strings(oldApp)
	sort.Strings(unknown)
	st, det := OK, fmt.Sprintf("%d iPhone, tutti dalla build %d: credenziali nel Portachiavi solo su quel dispositivo, niente header verso altri server in caso di redirect, Avvia e Ferma da Siri solo a telefono sbloccato.", apps, MinAppBuild)
	if apps == 0 {
		det = "Nessun iPhone collegato."
	}
	if len(oldApp) > 0 || len(unknown) > 0 {
		st = Warn
		det = ""
		if len(oldApp) > 0 {
			det = fmt.Sprintf("Prima della build %d: %s.", MinAppBuild, list(oldApp))
		}
		if len(unknown) > 0 {
			det = strings.TrimSpace(det + " Build non ancora nota (si legge alla prossima apertura dell'app): " + list(unknown) + ".")
		}
	}
	ac := c(A, "build", "App aggiornata", st, 1, det, pick(st == OK, "", fmt.Sprintf("Aggiorna l'app da TestFlight (build %d o successiva).", MinAppBuild)))
	out = append(out, ac)
	if f.APNSKey != nil && f.APNSKey.Exists {
		ok := f.APNSKey.Mode.Perm()&0o077 == 0
		out = append(out, c(A, "apns", "Chiave delle notifiche push protetta", pick(ok, OK, Risk), 1,
			pick(ok, f.APNSKey.Name+" leggibile solo dal gateway (600).", fmt.Sprintf("Permessi di %s: %o.", f.APNSKey.Name, f.APNSKey.Mode.Perm())),
			pick(ok, "", "chmod 600 sulla chiave APNs.")))
	}
	return out
}

// Evaluate calcola il livello: punteggio 0–100 pesato, alto da 90, medio da 65; un rischio grave (peso ≥ 3) porta a
// «basso» e un qualunque rischio toglie «alto» (un rischio grave non si compensa con tanti controlli a posto).
func Evaluate(f Facts, now time.Time) Report {
	cs := append(append(gateway(f), container(f, now)...), app(f, now)...)
	score := func(items []Check) int {
		w, s := 0, 0.0
		for _, x := range items {
			w += x.Weight
			s += float64(x.Weight) * val[x.State]
		}
		if w == 0 {
			return 100
		}
		return int(math.Round(100 * s / float64(w)))
	}
	r := Report{Score: score(cs), Checks: cs, At: now, Version: f.Version, Areas: map[string]int{}, Counts: map[string]int{OK: 0, Warn: 0, Risk: 0}}
	for _, a := range Areas {
		var sub []Check
		for _, x := range cs {
			if x.Area == a {
				sub = append(sub, x)
			}
		}
		if len(sub) > 0 {
			r.Areas[a] = score(sub)
			r.AreaList = append(r.AreaList, a)
		}
	}
	for _, x := range cs {
		r.Counts[x.State]++
	}
	r.Level = "basso"
	if r.Score >= 90 {
		r.Level = "alto"
	} else if r.Score >= 65 {
		r.Level = "medio"
	}
	for _, x := range cs {
		if x.State == Risk && x.Weight >= 3 {
			r.Level = "basso"
			break
		}
		if x.State == Risk && r.Level == "alto" {
			r.Level = "medio"
		}
	}
	return r
}
