// Package model contiene i tipi condivisi tra store, engine e API.
package model

import (
	"strings"
	"time"
)

// User è un utente locale del gateway (chi usa l'app iOS o la web UI).
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	DisplayName  string    `json:"displayName"`
	PasswordHash string    `json:"-"`
	Salt         string    `json:"-"`
	IsAdmin      bool      `json:"isAdmin"`
	CreatedAt    time.Time `json:"createdAt"`
	// OIDCSub: identificativo dell'utente in Pocket ID (claim «sub»), collegato dall'utente stesso da una sessione
	// aperta (0.2.25). Mai per nome o email. Fuori dalle risposte JSON come la password: lo salva lo store.
	OIDCSub string `json:"-"`
}

// Device è un dispositivo autenticato (token Bearer + token APNs).
type Device struct {
	Token     string    `json:"-"`
	UserID    string    `json:"userId"`
	Name      string    `json:"name"`
	APNSToken string    `json:"apnsToken,omitempty"`
	SelfOnly  bool      `json:"selfOnly"` // app iOS: vede solo il proprio profilo, anche se amministratore
	CreatedAt time.Time `json:"createdAt"`
	LastSeen  time.Time `json:"lastSeen"`
	AppBuild  int       `json:"appBuild,omitempty"` // build dell'app iOS letta dallo User-Agent (0.2.14)
	Web       bool      `json:"web,omitempty"`      // sessione della web UI: scade dopo 12 ore senza uso (0.2.29)
}

// Profile è un account Technogym mywellness gestito dal gateway.
type Profile struct {
	ID             string         `json:"id"`
	Label          string         `json:"label"`
	Username       string         `json:"username"`
	PasswordEnc    string         `json:"-"`
	Token          string         `json:"-"`
	MWUserID       string         `json:"-"`
	DisplayName    string         `json:"displayName"`
	FirstName      string         `json:"firstName,omitempty"`
	LastName       string         `json:"lastName,omitempty"`
	NickName       string         `json:"nickName,omitempty"`
	Email          string         `json:"email,omitempty"`
	PictureURL     string         `json:"pictureUrl,omitempty"`
	ThumbURL       string         `json:"thumbUrl,omitempty"`
	Identity       map[string]any `json:"identity,omitempty"` // tutto il userContext mywellness (senza token/password)
	FacilityURL    string         `json:"facilityUrl"`
	FacilityID     string         `json:"facilityId"`
	FacilityName   string         `json:"facilityName"`
	MaxBookings    int            `json:"maxBookings"`
	UserID         string         `json:"userId,omitempty"` // utente del gateway a cui appartiene (la "sua" persona)
	OwnerUserIDs   []string       `json:"ownerUserIds"`     // vuoto = visibile a tutti (famiglia)
	LastLoginAt    *time.Time     `json:"lastLoginAt,omitempty"`
	LastLoginErr   string         `json:"lastLoginError,omitempty"`
	ActiveBookings int            `json:"activeBookings"`
}

// OpenRule: le lezioni il cui nome contiene Pattern aprono DaysBefore giorni prima alle Hour:Minute.
// Pattern "*" = tutte le altre; pattern vuoto = ignorata.
type OpenRule struct {
	ID          string `json:"id"`
	Pattern     string `json:"pattern"`
	DaysBefore  int    `json:"daysBefore"`
	Hour        int    `json:"hour"`
	Minute      int    `json:"minute"`
	MaxBookings int    `json:"maxBookings"`          // 0 = nessun limite specifico per questa regola
	MaxPerWeek  int    `json:"maxPerWeek,omitempty"` // prenotazioni massime per settimana (lun-dom della lezione); 0 = nessun limite
	ValidFrom   string `json:"validFrom,omitempty"`  // YYYY-MM-DD: la regola vale per le aperture da questo giorno in poi (vuoto = sempre)
	AlsoAt      string `json:"alsoAt,omitempty"`     // HH:MM: secondo primo tentativo nello stesso giorno di apertura (es. 07:01), vuoto = nessuno
}

// AlsoHM restituisce ora e minuti di AlsoAt (ok=false se vuoto o non valido).
func (r OpenRule) AlsoHM() (int, int, bool) {
	t, err := time.Parse("15:04", strings.TrimSpace(r.AlsoAt))
	if err != nil {
		return 0, 0, false
	}
	return t.Hour(), t.Minute(), true
}

// appliesOn: la regola vale per un'apertura nel giorno day (YYYY-MM-DD).
func (r OpenRule) appliesOn(day string) bool { return r.ValidFrom == "" || r.ValidFrom <= day }

// today: il giorno corrente (il container gira con TZ=Europe/Rome).
func today() string { return time.Now().Format("2006-01-02") }

// Settings globali del motore.
type Settings struct {
	FollowServerOpenTime  bool       `json:"followServerOpenTime"`
	OpenRules             []OpenRule `json:"openRules"`
	LeadMilliseconds      int        `json:"leadMilliseconds"`
	BurstSeconds          int        `json:"burstSeconds"`
	PollSeconds           int        `json:"pollSeconds"`     // osservazione: lettura pubblica ogni N s (default 15)
	NearPollSeconds       int        `json:"nearPollSeconds"` // osservazione nelle ultime NearHours ore: ogni N s (default 3)
	NearHours             int        `json:"nearHours"`       // finestra "vicina" alla lezione (default 4)
	DaysAhead             int        `json:"daysAhead"`
	PriorityNotifications bool       `json:"priorityNotifications"`
}

// DefaultSettings restituisce i valori iniziali (Wellness Town).
func DefaultSettings() Settings {
	return Settings{
		FollowServerOpenTime:  true,
		OpenRules:             []OpenRule{{ID: "default", Pattern: "*", DaysBefore: 7, Hour: 5, Minute: 0}},
		LeadMilliseconds:      300,
		BurstSeconds:          120,
		PollSeconds:           15,
		NearPollSeconds:       3,
		NearHours:             4,
		DaysAhead:             14,
		PriorityNotifications: true,
	}
}

// SpecificRuleOn restituisce la regola non predefinita che corrisponde al nome e vale nel giorno day
// (YYYY-MM-DD). Tra più regole valide vince quella con la data di validità più recente; a parità, la prima.
func (s Settings) SpecificRuleOn(className, day string) (OpenRule, bool) {
	var best *OpenRule
	for i := range s.OpenRules {
		r := &s.OpenRules[i]
		p := trim(r.Pattern)
		if p == "" || p == "*" || !r.appliesOn(day) || !containsFold(className, p) {
			continue
		}
		if best == nil || r.ValidFrom > best.ValidFrom {
			best = r
		}
	}
	if best == nil {
		return OpenRule{}, false
	}
	return *best, true
}

// SpecificRule: come SpecificRuleOn, per oggi.
func (s Settings) SpecificRule(className string) (OpenRule, bool) {
	return s.SpecificRuleOn(className, today())
}

// OwnQuota restituisce la regola con un massimo proprio (es. Reformer 3) che copre la lezione:
// queste lezioni hanno una quota separata e NON contano nel limite generale del profilo.
func (s Settings) OwnQuota(className string) (OpenRule, bool) {
	r, ok := s.SpecificRule(className)
	if ok && r.MaxBookings > 0 {
		return r, true
	}
	return OpenRule{}, false
}

// RuleOn restituisce la regola applicabile a una lezione per un'apertura nel giorno day (YYYY-MM-DD):
// prima le regole con nome, poi la regola "*"; tra regole valide vince la data di validità più recente.
func (s Settings) RuleOn(className, day string) OpenRule {
	if r, ok := s.SpecificRuleOn(className, day); ok {
		return r
	}
	var def *OpenRule
	for i := range s.OpenRules {
		r := &s.OpenRules[i]
		if trim(r.Pattern) == "*" && r.appliesOn(day) && (def == nil || r.ValidFrom > def.ValidFrom) {
			def = r
		}
	}
	if def != nil {
		return *def
	}
	return OpenRule{Pattern: "*", DaysBefore: 7, Hour: 5}
}

// Rule: come RuleOn, per oggi.
func (s Settings) Rule(className string) OpenRule { return s.RuleOn(className, today()) }

// WatchState è lo stato di una lezione seguita.
type WatchState string

const (
	StatePending     WatchState = "pending"
	StateBursting    WatchState = "bursting"
	StateWatching    WatchState = "watching"
	StateWaitingList WatchState = "waitingList"
	StateBooked      WatchState = "booked"
	StateFailed      WatchState = "failed"
	StateExpired     WatchState = "expired"
	StateCancelled   WatchState = "cancelled" // disdetta dall'app ufficiale/web mywellness o dal gateway
	// StateClosed: il centro è chiuso quel giorno (vedi Closure). Niente tentativi; se la chiusura viene tolta
	// la lezione torna in attesa. Non è finale, così togliere la regola ricorrente la cancella come le altre.
	StateClosed WatchState = "closed"
)

// Terminal indica se lo stato è finale.
func (s WatchState) Terminal() bool {
	return s == StateBooked || s == StateExpired || s == StateCancelled
}

// Item è una lezione che il gateway deve prenotare per un profilo.
type Item struct {
	ID            string      `json:"id"` // profileID|classID|partitionDate
	ProfileID     string      `json:"profileId"`
	ClassID       string      `json:"classId"`
	PartitionDate int         `json:"partitionDate"`
	Name          string      `json:"name"`
	Start         time.Time   `json:"start"`
	End           time.Time   `json:"end"`
	Room          string      `json:"room,omitempty"`
	Trainer       string      `json:"trainer,omitempty"`
	PictureURL    string      `json:"pictureUrl,omitempty"`
	ServerOpensOn *time.Time  `json:"serverOpensOn,omitempty"`
	FireAt        *time.Time  `json:"fireAt,omitempty"`    // primo tentativo
	FireTimes     []time.Time `json:"fireTimes,omitempty"` // tutti i tentativi di apertura (orario della regola, secondo orario, apertura comunicata dal centro)
	Round         int         `json:"round,omitempty"`     // indice in FireTimes del tentativo di apertura in corso o già fatto
	Recurring     bool        `json:"recurring"`
	State         WatchState  `json:"state"`
	LastMessage   string      `json:"lastMessage"`
	LastCheck     *time.Time  `json:"lastCheck,omitempty"`
	Attempts      int         `json:"attempts"`
	BookedAt      *time.Time  `json:"bookedAt,omitempty"`
	Available     *int        `json:"availablePlaces,omitempty"`
	MaxPlaces     *int        `json:"maxParticipants,omitempty"`
	CreatedBy     string      `json:"createdBy"`
	CreatedAt     time.Time   `json:"createdAt"`
	ClosureID     string      `json:"closureId,omitempty"` // chiusura del centro che ferma questa lezione (stato closed)
	// PausedUntil: sala chiusa (0.2.25) — tutte le lezioni della sala quel giorno «non disponibili»: niente tentativi
	// fino a quest'ora (il giorno dopo, all'apertura delle prenotazioni).
	PausedUntil *time.Time `json:"pausedUntil,omitempty"`
	// ClosureKind: perché la lezione è ferma (stato closed) quando non è il centro chiuso (0.2.26):
	// "vacation" (in vacanza) o "suspension" (abbonamento sospeso). Vuoto = chiusura del centro.
	ClosureKind string `json:"closureKind,omitempty"`
}

// RuleKey identifica la ricorrenza settimanale (nome|giorno|ora).
func (it Item) RuleKey(loc *time.Location) string {
	t := it.Start.In(loc)
	return lower(it.Name) + "|" + itoa(int(t.Weekday())) + "|" + itoa(t.Hour()) + ":" + itoa(t.Minute())
}

// LogLine è una riga del registro attività.
type LogLine struct {
	Time      time.Time `json:"time"`
	Level     string    `json:"level"` // info | success | warn | error
	ProfileID string    `json:"profileId,omitempty"`
	Text      string    `json:"text"`
}

// State è l'intero stato persistito.
type State struct {
	Users        []User              `json:"users"`
	Devices      []Device            `json:"devices"`
	Profiles     []Profile           `json:"profiles"`
	Items        []Item              `json:"items"`
	Settings     Settings            `json:"settings"`               // impostazioni predefinite (le modifica l'amministratore)
	UserSettings map[string]Settings `json:"userSettings,omitempty"` // impostazioni personali per utente del gateway (ID utente → impostazioni)
	Closures     []Closure           `json:"closures,omitempty"`     // giorni di chiusura del centro (0.2.16)
	HolidayOpen  []string            `json:"holidayOpen,omitempty"`  // festività nazionali in cui il centro è aperto (AAAA-MM-GG)
	Absences     []Absence           `json:"absences,omitempty"`     // vacanze e abbonamenti sospesi per profilo (0.2.26)
	Log          []LogLine           `json:"log"`
}

// Closure è un giorno (o un periodo) in cui il centro è chiuso: il motore non prova a prenotare le lezioni che
// cadono lì, anche se il calendario di mywellness le mostra prenotabili (succede: l'8/12/2026 ne elencava 53).
type Closure struct {
	ID         string    `json:"id"`
	From       string    `json:"from"`                 // primo giorno, YYYY-MM-DD
	To         string    `json:"to,omitempty"`         // ultimo giorno incluso (vuoto = solo From)
	StartTime  string    `json:"startTime,omitempty"`  // HH:MM: chiuso da quest'ora (vuoto = da inizio giornata)
	EndTime    string    `json:"endTime,omitempty"`    // HH:MM: chiuso fino a quest'ora esclusa (vuoto = fino a fine giornata)
	Note       string    `json:"note,omitempty"`       // es. «Immacolata Concezione»
	FacilityID string    `json:"facilityId,omitempty"` // vuoto = tutti i centri
	Source     string    `json:"source,omitempty"`     // manual | holiday | technogym; vacation | suspension per le assenze (0.2.26)
	CreatedBy  string    `json:"createdBy,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}

// LastDay è l'ultimo giorno della chiusura (YYYY-MM-DD).
func (c Closure) LastDay() string {
	if c.To != "" {
		return c.To
	}
	return c.From
}

// Covers dice se la chiusura copre una lezione del centro facilityID che inizia a local (ora del centro).
func (c Closure) Covers(facilityID string, local time.Time) bool {
	if c.FacilityID != "" && facilityID != "" && c.FacilityID != facilityID {
		return false
	}
	day := local.Format("2006-01-02")
	if day < c.From || day > c.LastDay() {
		return false
	}
	hm := local.Format("15:04")
	if c.StartTime != "" && hm < c.StartTime {
		return false
	}
	if c.EndTime != "" && hm >= c.EndTime {
		return false
	}
	return true
}

// ClosureAt restituisce la chiusura (inserita o festività) che copre una lezione del centro facilityID che
// inizia a local, se c'è.
func (st *State) ClosureAt(facilityID string, local time.Time) (Closure, bool) {
	for _, c := range st.EffectiveClosures(time.Now(), local.Location()) {
		if c.Covers(facilityID, local) {
			return c, true
		}
	}
	return Closure{}, false
}

// Tipi di assenza (0.2.26).
const (
	AbsenceVacation   = "vacation"   // in vacanza
	AbsenceSuspension = "suspension" // abbonamento sospeso
)

// IsAbsenceKind dice se k è un tipo di assenza (e non una chiusura del centro).
func IsAbsenceKind(k string) bool { return k == AbsenceVacation || k == AbsenceSuspension }

// Absence è un periodo in cui uno o più profili non vanno al centro (0.2.26): una vacanza o l'abbonamento
// sospeso. Il motore tratta le loro lezioni di quei giorni come in un giorno di chiusura (stato closed, niente
// tentativi); le lezioni già prenotate restano, la disdetta la decide l'utente.
type Absence struct {
	ID         string    `json:"id"`
	ProfileIDs []string  `json:"profileIds"`
	From       string    `json:"from"`         // primo giorno, YYYY-MM-DD
	To         string    `json:"to,omitempty"` // ultimo giorno incluso (vuoto = solo From)
	Kind       string    `json:"kind"`         // vacation | suspension
	Note       string    `json:"note,omitempty"`
	CreatedBy  string    `json:"createdBy,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}

// LastDay è l'ultimo giorno dell'assenza (YYYY-MM-DD).
func (a Absence) LastDay() string {
	if a.To != "" {
		return a.To
	}
	return a.From
}

// HasProfile dice se l'assenza vale per il profilo.
func (a Absence) HasProfile(profileID string) bool {
	for _, id := range a.ProfileIDs {
		if id == profileID {
			return true
		}
	}
	return false
}

// Covers dice se l'assenza copre una lezione del profilo che inizia a local (ora del centro).
func (a Absence) Covers(profileID string, local time.Time) bool {
	if !a.HasProfile(profileID) {
		return false
	}
	day := local.Format("2006-01-02")
	return day >= a.From && day <= a.LastDay()
}

// Title è il nome dell'assenza: «In vacanza» o «Abbonamento sospeso».
func (a Absence) Title() string { return AbsenceTitle(a.Kind) }

// AbsenceTitle è il nome di un tipo di assenza.
func AbsenceTitle(kind string) string {
	if kind == AbsenceSuspension {
		return "Abbonamento sospeso"
	}
	return "In vacanza"
}

// AsClosure presenta l'assenza come una chiusura (Source = tipo), così motore e API la trattano allo stesso modo.
func (a Absence) AsClosure() Closure {
	return Closure{ID: a.ID, From: a.From, To: a.To, Note: a.Note, Source: a.Kind, CreatedBy: a.CreatedBy, CreatedAt: a.CreatedAt}
}

// AbsenceClosures: le assenze del profilo presentate come chiusure.
func (st *State) AbsenceClosures(profileID string) []Closure {
	var out []Closure
	for _, a := range st.Absences {
		if a.HasProfile(profileID) {
			out = append(out, a.AsClosure())
		}
	}
	return out
}

// BlockAt restituisce ciò che ferma una lezione del profilo (centro facilityID) che inizia a local: prima le
// chiusure del centro (festività comprese), poi le assenze del profilo.
func (st *State) BlockAt(profileID, facilityID string, local time.Time) (Closure, bool) {
	if c, ok := st.ClosureAt(facilityID, local); ok {
		return c, true
	}
	for _, a := range st.Absences {
		if a.Covers(profileID, local) {
			return a.AsClosure(), true
		}
	}
	return Closure{}, false
}

// SettingsForUser restituisce le impostazioni personali dell'utente, o quelle predefinite se non ne ha.
func (st *State) SettingsForUser(userID string) Settings {
	if userID != "" && st.UserSettings != nil {
		if s, ok := st.UserSettings[userID]; ok {
			return s
		}
	}
	return st.Settings
}

// HasUserSettings: l'utente ha impostazioni personali diverse dalle predefinite.
func (st *State) HasUserSettings(userID string) bool {
	if st.UserSettings == nil {
		return false
	}
	_, ok := st.UserSettings[userID]
	return ok
}

// SettingsForProfile: le impostazioni dell'utente a cui appartiene il profilo (o le predefinite).
func (st *State) SettingsForProfile(profileID string) Settings {
	for _, p := range st.Profiles {
		if p.ID == profileID {
			return st.SettingsForUser(p.UserID)
		}
	}
	return st.Settings
}
