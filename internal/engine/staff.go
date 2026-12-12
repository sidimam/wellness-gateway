package engine

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/sidimam/wellness-gateway/internal/mywellness"
)

// staffTTL: l'elenco dei trainer cambia di rado; l'app ufficiale lo tiene un'ora, qui basta rileggerlo due volte al giorno.
const staffTTL = 12 * time.Hour

type staffCache struct {
	list []mywellness.Staff
	at   time.Time
}

// Staff restituisce i trainer con profilo pubblico del centro del profilo (foto e nome per il filtro dell'app),
// letti con la sessione del profilo e tenuti in memoria per struttura.
func (e *Engine) Staff(ctx context.Context, profileID string) ([]mywellness.Staff, error) {
	p, found := e.profile(profileID)
	if !found {
		return nil, errors.New("profilo inesistente")
	}
	e.mu.Lock()
	c, ok := e.staff[p.FacilityID]
	e.mu.Unlock()
	if ok && time.Since(c.at) < staffTTL {
		return c.list, nil
	}
	sess, err := e.ensureSession(ctx, profileID)
	if err != nil {
		return nil, err
	}
	list, err := e.MW.SearchStaff(ctx, p.FacilityID, sess)
	if errors.Is(err, mywellness.ErrUnauthorized) {
		e.mu.Lock()
		delete(e.sessOK, profileID)
		e.mu.Unlock()
		if sess, err = e.Session(ctx, profileID, true); err == nil {
			list, err = e.MW.SearchStaff(ctx, p.FacilityID, sess)
		}
	}
	if err != nil {
		if ok { // meglio l'elenco vecchio che niente
			return c.list, nil
		}
		return nil, err
	}
	sort.SliceStable(list, func(i, j int) bool {
		return strings.ToLower(list[i].FirstName+" "+list[i].LastName) < strings.ToLower(list[j].FirstName+" "+list[j].LastName)
	})
	e.mu.Lock()
	e.staff[p.FacilityID] = staffCache{list: list, at: time.Now()}
	e.mu.Unlock()
	return list, nil
}
