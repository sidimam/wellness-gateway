// Package mywellness è il client per le API usate dalla web app Technogym mywellness
// (endpoint ricavati dal bundle di widgets.mywellness.com).
package mywellness

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	AppID      = "EC1D38D7-D359-48D0-A60C-D8C0B8FB9DF9"
	AppName    = "enduserweb"
	AppVersion = "1.0.0"
	Culture    = "it-IT"
)

// Indirizzi delle API (variabili, non costanti, per poterli sostituire nei test).
var (
	coreURL = "https://core.mywellness.com"
	calURL  = "https://calendar.mywellness.com"
	svcURL  = "https://services.mywellness.com"
	lbURL   = "https://leaderboards.mywellness.com"
)

// Rome è il fuso del centro.
var Rome = mustLoad("Europe/Rome")

func mustLoad(name string) *time.Location {
	l, err := time.LoadLocation(name)
	if err != nil {
		return time.FixedZone("CET", 3600)
	}
	return l
}

// Client è senza stato: token e userId sono passati a ogni chiamata (un profilo = una Session).
type Client struct {
	HTTP *http.Client
}

// New crea un client con timeout brevi (le chiamate devono essere rapide).
func New() *Client {
	return &Client{HTTP: &http.Client{Timeout: 15 * time.Second}}
}

// Session identifica un profilo autenticato.
type Session struct {
	Token  string
	UserID string
}

// APIError è un errore applicativo restituito dal server.
type APIError struct {
	Status  int
	Message string
	Field   string
}

func (e *APIError) Error() string { return fmt.Sprintf("mywellness %d: %s", e.Status, e.Message) }

// ErrUnauthorized indica token scaduto o credenziali rifiutate.
var ErrUnauthorized = errors.New("sessione mywellness non valida")

type apiErr struct {
	Type         string `json:"type"`
	ErrorMessage string `json:"errorMessage"`
	Message      string `json:"message"`
	Field        string `json:"field"`
	Details      string `json:"details"`
}

func (e apiErr) text() string {
	for _, s := range []string{e.ErrorMessage, e.Message, e.Details, e.Field, e.Type} {
		if s != "" {
			return s
		}
	}
	return "errore"
}

type errEnvelope struct {
	Errors []apiErr `json:"errors"`
}

func (c *Client) do(ctx context.Context, method, base, path string, query url.Values, body any, sess *Session) ([]byte, *http.Response, error) {
	if query == nil {
		query = url.Values{}
	}
	query.Set("_c", Culture)
	req, err := http.NewRequestWithContext(ctx, method, base+path+"?"+query.Encode(), nil)
	if err != nil {
		return nil, nil, err
	}
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
		req.Body = io.NopCloser(bytes.NewReader(b))
		req.ContentLength = int64(len(b))
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-MWAPPS-APPID", AppID)
	req.Header.Set("X-MWAPPS-CLIENT", AppName)
	req.Header.Set("X-MWAPPS-CLIENTVERSION", AppVersion+","+AppName)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Origin", "https://widgets.mywellness.com")
	req.Header.Set("Referer", "https://widgets.mywellness.com/")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15")
	if sess != nil && sess.Token != "" {
		req.Header.Set("Authorization", "Bearer "+sess.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
	return data, resp, err
}

func errorsIn(data []byte) []apiErr {
	var env errEnvelope
	if json.Unmarshal(data, &env) == nil && len(env.Errors) > 0 {
		return env.Errors
	}
	return nil
}

// LoginResult è l'esito del login, con i dati del profilo mywellness.
type LoginResult struct {
	Session     Session
	DisplayName string
	FirstName   string
	LastName    string
	NickName    string
	Email       string
	PictureURL  string
	ThumbURL    string
	Identity    map[string]any // userContext completo (senza token/password)
}

// HasPlace: la lezione ha un posto libero secondo il calendario (pubblico o autenticato).
func (e ClassEvent) HasPlace() bool {
	if e.AvailablePlaces > 0 {
		return true
	}
	if e.MaxParticipants > 0 && e.NumberOfParticipants < e.MaxParticipants {
		return true
	}
	return e.BookingInfo != nil && e.BookingInfo.BookingUserStatus == "CanBook"
}

// Login autentica con email/username e password.
func (c *Client) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	body := map[string]any{"username": username, "password": password, "keepMeLoggedIn": true}
	data, resp, err := c.do(ctx, http.MethodPost, coreURL, "/v2/enduser/authentication/login", nil, body, nil)
	if err != nil {
		return nil, err
	}
	var out struct {
		Result         string          `json:"result"`
		Token          string          `json:"token"`
		UserContextRaw json.RawMessage `json:"userContext"`
		UserContext    *struct {
			ID              json.RawMessage `json:"id"`
			FirstName       string          `json:"firstName"`
			LastName        string          `json:"lastName"`
			NickName        string          `json:"nickName"`
			Email           string          `json:"email"`
			PictureURL      string          `json:"pictureUrl"`
			ThumbPictureURL string          `json:"thumbPictureUrl"`
		} `json:"-"`
		AccountLockedInfo *struct {
			BlockedFor int `json:"blockedFor"`
		} `json:"accountLockedInfo"`
	}
	_ = json.Unmarshal(data, &out)
	if len(out.UserContextRaw) > 0 {
		_ = json.Unmarshal(out.UserContextRaw, &out.UserContext)
	}
	if errs := errorsIn(data); len(errs) > 0 {
		return nil, &APIError{Status: resp.StatusCode, Message: joinErrs(errs), Field: errs[0].Field}
	}
	if resp.StatusCode == http.StatusUnauthorized && strings.EqualFold(out.Result, "mfarequired") {
		return nil, &APIError{Status: 401, Message: "l'account richiede un codice MFA (verifica in due passaggi): non supportato"}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{Status: resp.StatusCode, Message: "login rifiutato (HTTP " + fmt.Sprint(resp.StatusCode) + ")"}
	}
	token := out.Token
	if token == "" {
		if h := resp.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
			token = strings.TrimPrefix(h, "Bearer ")
		}
	}
	if out.UserContext == nil || token == "" {
		if out.AccountLockedInfo != nil {
			return nil, &APIError{Status: resp.StatusCode, Message: fmt.Sprintf("account bloccato per %d minuti (troppi tentativi)", out.AccountLockedInfo.BlockedFor)}
		}
		msg := "credenziali non valide"
		if out.Result != "" {
			msg = "login fallito: " + out.Result
		}
		return nil, &APIError{Status: resp.StatusCode, Message: msg}
	}
	id := strings.Trim(string(out.UserContext.ID), `"`)
	name := strings.TrimSpace(out.UserContext.FirstName + " " + out.UserContext.LastName)
	if name == "" {
		name = out.UserContext.NickName
	}
	if name == "" {
		name = username
	}
	uc := out.UserContext
	pic := strings.Replace(uc.PictureURL, "http://", "https://", 1)
	thumb := strings.Replace(uc.ThumbPictureURL, "http://", "https://", 1)
	identity := map[string]any{}
	_ = json.Unmarshal(out.UserContextRaw, &identity)
	for k := range identity {
		l := strings.ToLower(k)
		if strings.Contains(l, "token") || strings.Contains(l, "password") || strings.Contains(l, "secret") {
			delete(identity, k)
		}
	}
	for _, k := range []string{"pictureUrl", "thumbPictureUrl"} {
		if v, ok := identity[k].(string); ok {
			identity[k] = strings.Replace(v, "http://", "https://", 1)
		}
	}
	return &LoginResult{Session: Session{Token: token, UserID: id}, DisplayName: name, FirstName: uc.FirstName, LastName: uc.LastName,
		NickName: uc.NickName, Email: uc.Email, PictureURL: pic, ThumbURL: thumb, Identity: identity}, nil
}

func joinErrs(errs []apiErr) string {
	parts := make([]string, 0, len(errs))
	for _, e := range errs {
		parts = append(parts, e.text())
	}
	return strings.Join(parts, "; ")
}

// LoginStatus verifica se il token è ancora valido (il widget lo fa ogni 10 minuti).
// Nota: con token scaduto le altre API rispondono 200 "come anonimo", quindi questo controllo è indispensabile.
func (c *Client) LoginStatus(ctx context.Context, sess *Session) (bool, error) {
	if sess == nil || sess.Token == "" {
		return false, nil
	}
	data, resp, err := c.do(ctx, http.MethodPost, svcURL, "/application/"+AppID+"/GetLoginStatus", nil, map[string]any{}, sess)
	if err != nil {
		return false, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return false, nil
	}
	for _, e := range errorsIn(data) {
		if e.Field == "TokenNotValid" || e.Details == "TokenNotValid" || e.ErrorMessage == "TokenNotValid" {
			return false, nil
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false, &APIError{Status: resp.StatusCode, Message: "stato sessione non disponibile"}
	}
	return true, nil
}

// Facility è un centro.
type Facility struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	City string `json:"city"`
	URL  string `json:"url"`
}

// FacilityDetail risolve l'URL del widget (es. "wellnesstown").
func (c *Client) FacilityDetail(ctx context.Context, facilityURL string) (*Facility, error) {
	q := url.Values{"facilityUrl": {facilityURL}}
	data, resp, err := c.do(ctx, http.MethodGet, coreURL, "/v2/enduser/facility/detail", q, nil, nil)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{Status: resp.StatusCode, Message: "centro '" + facilityURL + "' non trovato"}
	}
	var f Facility
	if err := json.Unmarshal(data, &f); err != nil || f.ID == "" {
		return nil, &APIError{Status: resp.StatusCode, Message: "risposta centro non riconosciuta"}
	}
	return &f, nil
}

// BookingInfo sono le regole di prenotazione di una lezione.
type BookingInfo struct {
	BookingOpensOn               string `json:"bookingOpensOn"`
	CancellationMinutesInAdvance int    `json:"cancellationMinutesInAdvance"`
	BookingCloseMinutesInAdvance int    `json:"bookingCloseMinutesInAdvance"`
	BookingHasWaitingList        bool   `json:"bookingHasWaitingList"`
	BookingTimeInAdvanceValue    int    `json:"bookingTimeInAdvanceValue"`
	BookingUserStatus            string `json:"bookingUserStatus"`
	BookingAvailable             bool   `json:"bookingAvailable"`
	DayInAdvanceStartHour        int    `json:"dayInAdvanceStartHour"`
	DayInAdvanceStartMinutes     int    `json:"dayInAdvanceStartMinutes"`
}

// ClassEvent è un'occorrenza di lezione.
type ClassEvent struct {
	ID                   string       `json:"id"`
	Name                 string       `json:"name"`
	StartDate            string       `json:"startDate"`
	EndDate              string       `json:"endDate"`
	PartitionDate        int          `json:"partitionDate"`
	Room                 string       `json:"room"`
	AssignedTo           string       `json:"assignedTo"`
	MaxParticipants      int          `json:"maxParticipants"`
	NumberOfParticipants int          `json:"numberOfParticipants"`
	AvailablePlaces      int          `json:"availablePlaces"`
	IsParticipant        bool         `json:"isParticipant"`
	IsInWaitingList      bool         `json:"isInWaitingList"`
	WaitingListPosition  int          `json:"waitingListPosition"`
	WaitingListCounter   int          `json:"waitingListCounter"`
	PictureURL           string       `json:"pictureUrl"`
	BookingInfo          *BookingInfo `json:"bookingInfo"`
}

// Key identifica l'occorrenza.
func (e ClassEvent) Key() string { return fmt.Sprintf("%s|%d", e.ID, e.PartitionDate) }

// Start restituisce l'inizio (ora del centro).
func (e ClassEvent) Start() time.Time { return parseLocal(e.StartDate) }

// End restituisce la fine.
func (e ClassEvent) End() time.Time { return parseLocal(e.EndDate) }

// OpensOn restituisce l'apertura prenotazioni comunicata dal server, se presente.
func (e ClassEvent) OpensOn() *time.Time {
	if e.BookingInfo == nil || e.BookingInfo.BookingOpensOn == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339, e.BookingInfo.BookingOpensOn); err == nil {
		return &t
	}
	t := parseLocal(e.BookingInfo.BookingOpensOn)
	if t.IsZero() {
		return nil
	}
	return &t
}

func parseLocal(s string) time.Time {
	if len(s) >= 19 {
		s = s[:19]
	}
	t, err := time.ParseInLocation("2006-01-02T15:04:05", s, Rome)
	if err != nil {
		return time.Time{}
	}
	return t
}

// Search restituisce le lezioni tra due date (incluse). Con sessione popola IsParticipant.
func (c *Client) Search(ctx context.Context, facilityID string, from, to time.Time, sess *Session) ([]ClassEvent, error) {
	q := url.Values{
		"eventTypes": {"Class"},
		"facilityId": {facilityID},
		"fromDate":   {from.In(Rome).Format("2006-01-02")},
		"toDate":     {to.In(Rome).Format("2006-01-02")},
	}
	data, resp, err := c.do(ctx, http.MethodGet, calURL, "/v2/enduser/class/Search", q, nil, sess)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{Status: resp.StatusCode, Message: "errore calendario"}
	}
	var list []ClassEvent
	if err := json.Unmarshal(data, &list); err == nil {
		return list, nil
	}
	var wrapped struct {
		Data []ClassEvent `json:"data"`
	}
	if err := json.Unmarshal(data, &wrapped); err == nil && wrapped.Data != nil {
		return wrapped.Data, nil
	}
	if errs := errorsIn(data); len(errs) > 0 {
		return nil, &APIError{Status: resp.StatusCode, Message: joinErrs(errs)}
	}
	return nil, &APIError{Status: resp.StatusCode, Message: "formato calendario non riconosciuto"}
}

// Outcome è l'esito di una prenotazione.
type Outcome string

const (
	Booked       Outcome = "booked"
	WaitingList  Outcome = "waitingList"
	Full         Outcome = "full"
	NotOpenYet   Outcome = "notOpenYet"
	Unauthorized Outcome = "unauthorized"
	NoPermission Outcome = "noPermission"
	Failed       Outcome = "failed"
)

// BookResult è esito + messaggio del server.
type BookResult struct {
	Outcome Outcome
	Message string
}

// Book prenota una lezione (o entra in lista d'attesa se piena).
func (c *Client) Book(ctx context.Context, sess *Session, classID string, partitionDate int) (BookResult, error) {
	if sess == nil || sess.Token == "" || sess.UserID == "" {
		return BookResult{Outcome: Unauthorized}, nil
	}
	body := map[string]any{"partitionDate": partitionDate, "userId": sess.UserID, "classId": classID, "station": nil}
	data, resp, err := c.do(ctx, http.MethodPost, calURL, "/v2/enduser/class/Book", nil, body, sess)
	if err != nil {
		return BookResult{}, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return BookResult{Outcome: Unauthorized}, nil
	}
	if errs := errorsIn(data); len(errs) > 0 {
		for _, e := range errs {
			if e.Type == "Security" && (e.Field == "TokenNotValid" || e.Details == "TokenNotValid") {
				return BookResult{Outcome: Unauthorized}, nil
			}
		}
		field := errs[0].Field + " " + errs[0].Details
		msg := joinErrs(errs)
		if strings.Contains(field, "NoPermissionsForUserException") {
			return BookResult{Outcome: NoPermission, Message: msg}, nil
		}
		l := strings.ToLower(msg + " " + field)
		if strings.Contains(l, "not open") || strings.Contains(l, "non ancora") || strings.Contains(l, "notopen") ||
			strings.Contains(l, "tooearly") || strings.Contains(l, "inadvance") || strings.Contains(l, "aperta") {
			return BookResult{Outcome: NotOpenYet, Message: msg}, nil
		}
		return BookResult{Outcome: Failed, Message: msg}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return BookResult{Outcome: Failed, Message: fmt.Sprintf("HTTP %d", resp.StatusCode)}, nil
	}
	var out struct {
		Result  string `json:"result"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(data, &out)
	switch out.Result {
	case "Booked":
		return BookResult{Outcome: Booked}, nil
	case "UserAddedToWaitingList":
		return BookResult{Outcome: WaitingList}, nil
	case "PlaceNotAvailable", "ToMuchParticipants":
		return BookResult{Outcome: Full, Message: out.Result}, nil
	default:
		return BookResult{Outcome: Failed, Message: strings.TrimSpace(out.Result + " " + out.Message)}, nil
	}
}

// Unbook cancella una prenotazione. Esiti del server: UnBooked, TooLate, BookingNotAvailable, EventNotExists, UserNotExists, Failed.
func (c *Client) Unbook(ctx context.Context, sess *Session, classID string, partitionDate int) error {
	body := map[string]any{"partitionDate": partitionDate, "userId": sess.UserID, "classId": classID}
	data, resp, err := c.do(ctx, http.MethodPost, calURL, "/v2/enduser/class/Unbook", nil, body, sess)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if errs := errorsIn(data); len(errs) > 0 {
		return &APIError{Status: resp.StatusCode, Message: joinErrs(errs)}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{Status: resp.StatusCode, Message: "disdetta rifiutata"}
	}
	var out struct {
		Result  string `json:"result"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(data, &out)
	switch out.Result {
	case "", "UnBooked":
		return nil
	case "TooLate":
		return &APIError{Status: 409, Message: "troppo tardi per disdire (la cancellazione è consentita fino a 2 ore prima)"}
	case "BookingNotAvailable":
		return &APIError{Status: 409, Message: "disdetta non disponibile per questa lezione"}
	default:
		return &APIError{Status: 409, Message: "disdetta rifiutata: " + strings.TrimSpace(out.Result+" "+out.Message)}
	}
}

// LeaveWaitingList esce dalla lista d'attesa. Esiti: Removed, UserNotInWaitingList, Failed.
func (c *Client) LeaveWaitingList(ctx context.Context, sess *Session, classID string, partitionDate int) error {
	body := map[string]any{"partitionDate": fmt.Sprint(partitionDate), "userId": sess.UserID}
	data, resp, err := c.do(ctx, http.MethodPost, svcURL, "/core/calendarevent/"+url.PathEscape(classID)+"/RemoveFromWaitingList", nil, body, sess)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if errs := errorsIn(data); len(errs) > 0 {
		return &APIError{Status: resp.StatusCode, Message: joinErrs(errs)}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{Status: resp.StatusCode, Message: "uscita dalla lista d'attesa rifiutata"}
	}
	var wrapped struct {
		Data json.RawMessage `json:"data"`
	}
	raw := strings.Trim(string(data), "\" \n")
	if json.Unmarshal(data, &wrapped) == nil && len(wrapped.Data) > 0 {
		raw = strings.Trim(string(wrapped.Data), "\"")
	}
	switch raw {
	case "Removed", "UserNotInWaitingList", "":
		return nil
	default:
		return &APIError{Status: 409, Message: "uscita dalla lista d'attesa fallita: " + raw}
	}
}

// ---- partecipanti e classifica (dati PUBBLICI dei soci: nickname, foto, profilo privato) ----

// Participant è un iscritto a una lezione come lo espone GetParticipants (stessi dati dell'app ufficiale).
type Participant struct {
	UserID     string         `json:"userId"`
	NickName   string         `json:"nickName"`
	PictureURL string         `json:"pictureUrl"`
	Private    bool           `json:"private"`
	JoinedOn   string         `json:"joinedOn,omitempty"`
	Station    string         `json:"station,omitempty"`
	Equipment  string         `json:"equipment,omitempty"`
	Extra      map[string]any `json:"extra,omitempty"` // ogni altro campo restituito (extData, ecc.)
}

// Participants legge gli iscritti di una lezione (serve la sessione: anonimo risponde 401).
func (c *Client) Participants(ctx context.Context, sess *Session, classID string, partitionDate int) ([]Participant, error) {
	if sess == nil || sess.Token == "" {
		return nil, ErrUnauthorized
	}
	d := fmt.Sprintf("%08d", partitionDate)
	q := url.Values{"classId": {classID}, "date": {d[:4] + "-" + d[4:6] + "-" + d[6:8]}}
	data, resp, err := c.do(ctx, http.MethodGet, calURL, "/v2/enduser/class/GetParticipants", q, nil, sess)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{Status: resp.StatusCode, Message: "errore partecipanti"}
	}
	var raw []map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		var wrapped struct {
			Data []map[string]any `json:"data"`
		}
		if err2 := json.Unmarshal(data, &wrapped); err2 != nil || wrapped.Data == nil {
			if errs := errorsIn(data); len(errs) > 0 {
				return nil, &APIError{Status: resp.StatusCode, Message: joinErrs(errs)}
			}
			return nil, &APIError{Status: resp.StatusCode, Message: "formato partecipanti non riconosciuto"}
		}
		raw = wrapped.Data
	}
	out := make([]Participant, 0, len(raw))
	for _, r := range raw {
		p := Participant{Extra: map[string]any{}}
		if u, ok := r["user"].(map[string]any); ok {
			p.UserID = str(u["id"])
			p.NickName = str(u["nickName"])
			p.PictureURL = strings.Replace(firstStr(u, "pictureHttps", "pictureUrl", "thumbPictureUrl"), "http://", "https://", 1)
			p.Private, _ = u["hasPrivateProfile"].(bool)
			for k, v := range u {
				switch k {
				case "id", "nickName", "pictureHttps", "pictureUrl", "thumbPictureUrl", "hasPrivateProfile":
				default:
					if v != nil {
						p.Extra["user."+k] = v
					}
				}
			}
		}
		p.JoinedOn = str(r["joinedOn"])
		p.Station = str(r["station"])
		if eq, ok := r["bookedEquipment"].(map[string]any); ok {
			p.Equipment = strings.TrimSpace(str(eq["label"]) + " " + str(eq["serial"]))
		}
		for k, v := range r {
			switch k {
			case "user", "joinedOn", "station", "bookedEquipment":
			default:
				if v != nil {
					p.Extra[k] = v
				}
			}
		}
		if len(p.Extra) == 0 {
			p.Extra = nil
		}
		out = append(out, p)
	}
	return out, nil
}

func str(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	}
	return ""
}

func firstStr(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s := str(m[k]); s != "" {
			return s
		}
	}
	return ""
}

// LeaderboardEntry è una riga della classifica MOVEs del centro (quella dell'app Technogym → Sfide).
type LeaderboardEntry struct {
	Position   int    `json:"position"`
	NickName   string `json:"nickName"`
	PictureURL string `json:"pictureUrl"`
	Moves      int    `json:"moves"`
}

// Leaderboard legge la classifica MOVEs di un centro: trend "week" o "month", date = yyyymmdd (intero).
func (c *Client) Leaderboard(ctx context.Context, sess *Session, facilityID, trend string, date int) ([]LeaderboardEntry, error) {
	path := fmt.Sprintf("/leaderboard/%s/moves/%s/%d", facilityID, trend, date)
	data, resp, err := c.do(ctx, http.MethodGet, lbURL, path, url.Values{"limit": {"100"}}, nil, sess)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{Status: resp.StatusCode, Message: "errore classifica: " + strings.TrimSpace(string(data))}
	}
	var out struct {
		Leaderboard []LeaderboardEntry `json:"leaderboard"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, &APIError{Status: resp.StatusCode, Message: "formato classifica non riconosciuto"}
	}
	for i := range out.Leaderboard {
		out.Leaderboard[i].PictureURL = strings.Replace(out.Leaderboard[i].PictureURL, "http://", "https://", 1)
	}
	return out.Leaderboard, nil
}

// PublicName è il nome di un socio come lo mostra il suo profilo pubblico mywellness (quello che vede
// chiunque tocchi il socio nell'app Technogym). Il profilo pubblico contiene anche peso, età, sesso e
// frequenza cardiaca massima: sono dati sanitari di terzi e qui non vengono nemmeno letti.
type PublicName struct {
	FirstName string
	LastName  string
	Private   bool
	Keys      []string // chiavi presenti nella risposta (solo i nomi, per la diagnosi se mancano i campi)
}

// PublicProfile legge nome e cognome dal profilo pubblico di un socio (servono la sessione e un profilo pubblico).
func (c *Client) PublicProfile(ctx context.Context, sess *Session, userID string) (PublicName, error) {
	if sess == nil || sess.Token == "" {
		return PublicName{}, ErrUnauthorized
	}
	data, resp, err := c.do(ctx, http.MethodPost, svcURL, "/Core/User/"+url.PathEscape(userID)+"/PublicProfile", nil, map[string]any{}, sess)
	if err != nil {
		return PublicName{}, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return PublicName{}, ErrUnauthorized
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return PublicName{}, &APIError{Status: resp.StatusCode, Message: "errore profilo pubblico"}
	}
	var out struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(data, &out); err != nil || out.Data == nil {
		if errs := errorsIn(data); len(errs) > 0 {
			return PublicName{}, &APIError{Status: resp.StatusCode, Message: joinErrs(errs)}
		}
		return PublicName{}, &APIError{Status: resp.StatusCode, Message: "formato profilo pubblico non riconosciuto"}
	}
	pn := PublicName{}
	pn.Private, _ = out.Data["hasPrivateProfile"].(bool)
	if !pn.Private {
		pn.FirstName = strings.TrimSpace(firstStr(out.Data, "firstName", "name"))
		pn.LastName = strings.TrimSpace(firstStr(out.Data, "lastName", "surname"))
	}
	for k := range out.Data {
		pn.Keys = append(pn.Keys, k)
	}
	return pn, nil
}
