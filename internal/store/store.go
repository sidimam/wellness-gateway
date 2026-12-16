// Package store persiste lo stato in un file JSON (atomico) e cifra i segreti con AES-GCM.
package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/sidimam/wellness-gateway/internal/model"
)

// Store è thread-safe: ogni accesso passa da Read/Update.
type Store struct {
	mu    sync.RWMutex
	path  string
	key   []byte
	state model.State

	keySource string // "env" (frase in WG_SECRET_KEY), "env-raw" (WG_SECRET_KEY=hex:…) o "file" (secret.key)
	keyEnvLen int
	migrated  bool // 0.2.15: lo stato letto aveva segreti nel formato vecchio, da riscrivere
}

// Open carica (o crea) lo stato nella cartella dati. La chiave di cifratura dei segreti è letta da
// WG_SECRET_KEY oppure generata e salvata in <dir>/secret.key.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	key, err := loadOrCreateKey(dir)
	if err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "state.json"), key: key, keySource: "file"}
	if env := os.Getenv("WG_SECRET_KEY"); strings.HasPrefix(env, "hex:") {
		s.keySource, s.keyEnvLen = "env-raw", len(env)-4
	} else if env != "" {
		s.keySource, s.keyEnvLen = "env", len(env)
	}
	data, err := os.ReadFile(s.path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		s.state = model.State{Settings: model.DefaultSettings()}
		return s, s.flush()
	case err != nil:
		return nil, err
	}
	if err := s.unmarshal(data); err != nil {
		return nil, err
	}
	// 0.2.15 (audit M4): token dei dispositivi come SHA-256, sessioni mywellness cifrate, password con il profilo come
	// AAD. La conversione si fa una volta sola; prima si tiene una copia dello stato com'era.
	if s.migrated {
		bak := s.path + ".pre-0.2.15"
		if _, err := os.Stat(bak); errors.Is(err, os.ErrNotExist) {
			if err := os.WriteFile(bak, data, 0o600); err != nil {
				return nil, fmt.Errorf("copia prima della migrazione: %w", err)
			}
		}
		if err := s.flush(); err != nil {
			return nil, err
		}
		s.migrated = false
	}
	if len(s.state.Settings.OpenRules) == 0 {
		s.state.Settings = model.DefaultSettings()
	}
	// migrazione 0.2.29: le sessioni della web UI hanno il campo Web (scadono dopo 12 ore senza uso). Prima si
	// riconoscevano solo dal nome, e la migrazione v0.1.12 qui sotto, che cercava il nome esatto «Web UI», a ogni
	// avvio rendeva SelfOnly anche «Web UI (Pocket ID)»: l'amministratore entrato con Pocket ID vedeva solo il
	// proprio profilo dopo un riavvio del container.
	changed := false
	for i := range s.state.Devices {
		d := &s.state.Devices[i]
		if !d.Web && strings.HasPrefix(d.Name, "Web UI") {
			d.Web, d.SelfOnly = true, false
			changed = true
		}
	}
	// migrazione v0.1.12: i dispositivi dell'app vedono solo il proprio profilo
	for i := range s.state.Devices {
		if !s.state.Devices[i].Web && !s.state.Devices[i].SelfOnly {
			s.state.Devices[i].SelfOnly = true
			changed = true
		}
	}
	if changed {
		_ = s.flush()
	}
	// migrazione v0.1.15: l'osservazione legge il calendario PUBBLICO (senza token), quindi può essere
	// più frequente senza esporre l'account: 60 s (vecchio default) → 15 s, e 3 s nelle ultime 4 ore.
	if s.state.Settings.PollSeconds == 60 || s.state.Settings.PollSeconds < 5 {
		s.state.Settings.PollSeconds = 15
		_ = s.flush()
	}
	if s.state.Settings.NearPollSeconds <= 0 {
		s.state.Settings.NearPollSeconds = 3
		_ = s.flush()
	}
	if s.state.Settings.NearHours <= 0 {
		s.state.Settings.NearHours = 4
		_ = s.flush()
	}
	// 0.2.23: fino alla 0.2.22 eliminare un utente lo lasciava nei proprietari dei profili e nelle impostazioni
	// personali. All'avvio si tolgono gli id di utenti che non esistono più; si scrive e si annota solo se cambia qualcosa.
	if changes := s.state.PruneUserRefs(); len(changes) > 0 {
		log.Printf("stato: tolti i riferimenti a utenti che non esistono più: %s", strings.Join(changes, "; "))
		if err := s.flush(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func loadOrCreateKey(dir string) ([]byte, error) {
	env := os.Getenv("WG_SECRET_KEY")
	if h, ok := strings.CutPrefix(env, "hex:"); ok {
		// 0.2.15: chiave vera (32 byte in esadecimale, per esempio il contenuto di secret.key) usata così com'è
		k, err := hex.DecodeString(strings.TrimSpace(h))
		if err != nil || len(k) != 32 {
			return nil, errors.New("WG_SECRET_KEY=hex:… deve contenere 64 caratteri esadecimali")
		}
		return k, nil
	}
	if env != "" {
		sum := sha256.Sum256([]byte(env))
		return sum[:], nil
	}
	p := filepath.Join(dir, "secret.key")
	if b, err := os.ReadFile(p); err == nil {
		k, err := hex.DecodeString(string(b))
		if err == nil && len(k) == 32 {
			return k, nil
		}
	}
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return nil, err
	}
	return k, os.WriteFile(p, []byte(hex.EncodeToString(k)), 0o600)
}

// Read esegue fn con accesso in sola lettura allo stato.
func (s *Store) Read(fn func(st *model.State)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(&s.state)
}

// Update esegue fn con accesso in scrittura e salva su disco.
func (s *Store) Update(fn func(st *model.State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := fn(&s.state); err != nil {
		return err
	}
	return s.flush()
}

func (s *Store) flush() error {
	if len(s.state.Log) > 1000 {
		s.state.Log = s.state.Log[:1000]
	}
	p, err := s.statePersisted()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", " ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// statePersisted include anche i campi `json:"-"` tramite una copia con alias.
// In memoria Device.Token è già l'impronta SHA-256 del Bearer (0.2.15); Profile.Token è la sessione mywellness in
// chiaro, che sul disco va cifrata.
func (s *Store) statePersisted() (persisted, error) {
	p := persisted{Settings: s.state.Settings, UserSettings: s.state.UserSettings, Closures: s.state.Closures,
		HolidayOpen: s.state.HolidayOpen, Absences: s.state.Absences, Items: s.state.Items, Log: s.state.Log}
	for _, u := range s.state.Users {
		p.Users = append(p.Users, userP{User: u, PasswordHash: u.PasswordHash, Salt: u.Salt, OIDCSub: u.OIDCSub})
	}
	for _, d := range s.state.Devices {
		p.Devices = append(p.Devices, deviceP{Device: d, TokenHash: d.Token})
	}
	for _, pr := range s.state.Profiles {
		pp := profileP{Profile: pr, PasswordEnc: pr.PasswordEnc, MWUserID: pr.MWUserID}
		if pr.Token != "" {
			enc, err := s.EncryptFor(mwTokenAAD(pr.ID), pr.Token)
			if err != nil {
				return persisted{}, err
			}
			pp.TokenEnc = enc
		}
		p.Profiles = append(p.Profiles, pp)
	}
	return p, nil
}

// HashToken è l'impronta con cui si salva e si cerca il token di un dispositivo (0.2.15).
func HashToken(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:])
}

func profileAAD(id string) string { return "profile:" + id }
func mwTokenAAD(id string) string { return "mwtoken:" + id }

type userP struct {
	model.User
	PasswordHash string `json:"passwordHash"`
	Salt         string `json:"salt"`
	OIDCSub      string `json:"oidcSub,omitempty"` // Pocket ID (0.2.25)
}
type deviceP struct {
	model.Device
	Token     string `json:"token,omitempty"`     // fino alla 0.2.14: il Bearer in chiaro (solo lettura, per la migrazione)
	TokenHash string `json:"tokenHash,omitempty"` // dalla 0.2.15: SHA-256 del Bearer
}
type profileP struct {
	model.Profile
	PasswordEnc string `json:"passwordEnc"`
	Token       string `json:"token,omitempty"`    // fino alla 0.2.14: sessione mywellness in chiaro (solo lettura)
	TokenEnc    string `json:"tokenEnc,omitempty"` // dalla 0.2.15: sessione cifrata (AAD mwtoken:<id>)
	MWUserID    string `json:"mwUserId"`
}

// Ogni campo di model.State deve esserci anche qui (lo controlla TestPersistedHasEveryStateField): prima della
// 0.2.16 mancavano userSettings (impostazioni personali perse a ogni riavvio dalla 0.1.17) e le chiusure.
type persisted struct {
	Users        []userP                   `json:"users"`
	Devices      []deviceP                 `json:"devices"`
	Profiles     []profileP                `json:"profiles"`
	Items        []model.Item              `json:"items"`
	Settings     model.Settings            `json:"settings"`
	UserSettings map[string]model.Settings `json:"userSettings,omitempty"`
	Closures     []model.Closure           `json:"closures,omitempty"`
	HolidayOpen  []string                  `json:"holidayOpen,omitempty"`
	Absences     []model.Absence           `json:"absences,omitempty"` // vacanze e sospensioni (0.2.26)
	Log          []model.LogLine           `json:"log"`
}

// UnmarshalJSON ricompone lo stato dai campi persistiti.
func (s *Store) unmarshal(data []byte) error {
	var p persisted
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	s.state = model.State{Settings: p.Settings, UserSettings: p.UserSettings, Closures: p.Closures,
		HolidayOpen: p.HolidayOpen, Absences: p.Absences, Items: p.Items, Log: p.Log}
	for _, u := range p.Users {
		u.User.PasswordHash, u.User.Salt, u.User.OIDCSub = u.PasswordHash, u.Salt, u.OIDCSub
		s.state.Users = append(s.state.Users, u.User)
	}
	for _, d := range p.Devices {
		switch {
		case d.TokenHash != "":
			d.Device.Token = d.TokenHash
		case d.Token != "":
			d.Device.Token = HashToken(d.Token) // migrazione: il dispositivo resta collegato, sul disco resta solo l'impronta
			s.migrated = true
		}
		s.state.Devices = append(s.state.Devices, d.Device)
	}
	for _, pr := range p.Profiles {
		pr.Profile.PasswordEnc, pr.Profile.MWUserID = pr.PasswordEnc, pr.MWUserID
		switch {
		case pr.TokenEnc != "":
			if tok, err := s.DecryptFor(mwTokenAAD(pr.ID), pr.TokenEnc); err == nil {
				pr.Profile.Token = tok
			} // se non si decifra la sessione si rifà col login: nessun dato perso
		case pr.Token != "":
			pr.Profile.Token = pr.Token
			s.migrated = true
		}
		// password cifrate senza AAD (fino alla 0.2.14): si ricifrano col profilo come AAD; se non si decifrano
		// (chiave sbagliata) si lasciano come sono, per non perderle
		if pr.PasswordEnc != "" && !strings.HasPrefix(pr.PasswordEnc, encV2) {
			if pw, err := s.decryptRaw(pr.PasswordEnc, nil); err == nil {
				if enc, err := s.EncryptFor(profileAAD(pr.ID), pw); err == nil {
					pr.Profile.PasswordEnc = enc
					s.migrated = true
				}
			}
		}
		s.state.Profiles = append(s.state.Profiles, pr.Profile)
	}
	return nil
}

// KeyInfo dice da dove viene la chiave di cifratura ("env", "env-raw" o "file", con la lunghezza del valore) e se in
// /config c'è ancora secret.key (che con la chiave nel template non serve più).
func (s *Store) KeyInfo() (source string, envLen int, keyFile bool) {
	_, err := os.Stat(filepath.Join(filepath.Dir(s.path), "secret.key"))
	return s.keySource, s.keyEnvLen, err == nil
}

// Path è il percorso di state.json.
func (s *Store) Path() string { return s.path }

// AtRest rilegge state.json dal disco e conta i segreti ancora in chiaro: token dei dispositivi (campo "token"),
// sessioni mywellness (campo "token" dei profili) e password cifrate senza AAD.
func (s *Store) AtRest() (plainDevices, devices, plainMW, noAAD int, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	var p persisted
	if err := json.Unmarshal(data, &p); err != nil {
		return 0, 0, 0, 0, err
	}
	for _, d := range p.Devices {
		devices++
		if d.Token != "" {
			plainDevices++
		}
	}
	for _, pr := range p.Profiles {
		if pr.Token != "" {
			plainMW++
		}
		if pr.PasswordEnc != "" && !strings.HasPrefix(pr.PasswordEnc, encV2) {
			noAAD++
		}
	}
	return plainDevices, devices, plainMW, noAAD, nil
}

const encV2 = "v2:" // segreto cifrato con AAD (0.2.15)

// EncryptFor cifra un segreto con AES-256-GCM legandolo a aad (per esempio il profilo): copiato su un altro profilo non
// si decifra più.
func (s *Store) EncryptFor(aad, plain string) (string, error) {
	gcm, err := s.gcm()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return encV2 + base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(plain), []byte(aad))), nil
}

// DecryptFor decifra un segreto di EncryptFor; accetta anche il formato senza AAD delle versioni precedenti.
func (s *Store) DecryptFor(aad, enc string) (string, error) {
	if v2, ok := strings.CutPrefix(enc, encV2); ok {
		return s.decryptRaw(v2, []byte(aad))
	}
	return s.decryptRaw(enc, nil)
}

// ProfilePassword e SealProfilePassword: password mywellness di un profilo (AAD profile:<id>).
func (s *Store) ProfilePassword(p model.Profile) (string, error) {
	return s.DecryptFor(profileAAD(p.ID), p.PasswordEnc)
}
func (s *Store) SealProfilePassword(profileID, pw string) (string, error) {
	return s.EncryptFor(profileAAD(profileID), pw)
}

func (s *Store) gcm() (cipher.AEAD, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func (s *Store) decryptRaw(enc string, aad []byte) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	gcm, err := s.gcm()
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("segreto troppo corto")
	}
	out, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], aad)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *Store) AddLog(level, profileID, text string) {
	_ = s.Update(func(st *model.State) error {
		st.Log = append([]model.LogLine{{Time: time.Now(), Level: level, ProfileID: profileID, Text: text}}, st.Log...)
		return nil
	})
}
