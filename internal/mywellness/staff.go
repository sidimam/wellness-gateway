package mywellness

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

// Staff è un trainer del centro con profilo pubblico, come lo mostra l'app ufficiale nel filtro «Trainer»
// (foto e nome). Sono dati del centro, non dei soci: dal JSON si tengono solo id, nome e foto.
type Staff struct {
	ID         string `json:"id"`
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastName"`
	PictureURL string `json:"pictureUrl,omitempty"`
}

// SearchStaff legge i trainer con profilo pubblico del centro (serve la sessione: da anonimo risponde 401).
func (c *Client) SearchStaff(ctx context.Context, facilityID string, sess *Session) ([]Staff, error) {
	if sess == nil || sess.Token == "" {
		return nil, ErrUnauthorized
	}
	q := url.Values{"facilityId": {facilityID}, "onlyWithPublicProfile": {"true"}}
	data, resp, err := c.do(ctx, http.MethodGet, coreURL, "/v2/enduser/staff/SearchStaff", q, nil, sess)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{Status: resp.StatusCode, Message: "errore elenco trainer"}
	}
	var list []Staff
	if err := json.Unmarshal(data, &list); err != nil {
		var wrapped struct {
			Data []Staff `json:"data"`
		}
		if err := json.Unmarshal(data, &wrapped); err != nil || wrapped.Data == nil {
			if errs := errorsIn(data); len(errs) > 0 {
				return nil, &APIError{Status: resp.StatusCode, Message: joinErrs(errs)}
			}
			return nil, &APIError{Status: resp.StatusCode, Message: "formato elenco trainer non riconosciuto"}
		}
		list = wrapped.Data
	}
	out := list[:0]
	for _, s := range list {
		if s.ID != "" {
			s.PictureURL = strings.Replace(s.PictureURL, "http://", "https://", 1)
			out = append(out, s)
		}
	}
	return out, nil
}
