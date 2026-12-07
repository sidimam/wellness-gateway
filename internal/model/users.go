package model

import "fmt"

// PruneUserRefs toglie dallo stato i riferimenti a utenti del gateway che non esistono più: l'utente a cui appartiene
// un profilo, i proprietari dei profili privati, i dispositivi collegati (accesso e push) e le impostazioni personali.
// La usano deleteUser e l'avvio (0.2.23), così un utente eliminato non lascia id orfani nello stato.
//
// Un profilo privato che resterebbe senza proprietari passa all'utente a cui appartiene o, se non ce n'è, agli
// amministratori: con la lista vuota diventerebbe «di famiglia» e le sue notifiche andrebbero a tutti i dispositivi.
//
// Restituisce cosa ha cambiato, solo con gli id (vuoto = niente). Senza utenti non tocca niente: uno stato appena
// creato non ha ancora nessuno a cui riferirsi.
func (st *State) PruneUserRefs() []string {
	if len(st.Users) == 0 {
		return nil
	}
	exists := make(map[string]bool, len(st.Users))
	var admins []string
	for _, u := range st.Users {
		exists[u.ID] = true
		if u.IsAdmin {
			admins = append(admins, u.ID)
		}
	}
	var changes []string
	for i := range st.Profiles {
		p := &st.Profiles[i]
		if p.UserID != "" && !exists[p.UserID] {
			changes = append(changes, fmt.Sprintf("profilo %s: utente %s tolto", p.ID, p.UserID))
			p.UserID = ""
		}
		if len(p.OwnerUserIDs) == 0 {
			continue
		}
		owners := make([]string, 0, len(p.OwnerUserIDs))
		for _, id := range p.OwnerUserIDs {
			if exists[id] {
				owners = append(owners, id)
			}
		}
		if len(owners) == len(p.OwnerUserIDs) {
			continue
		}
		if len(owners) == 0 {
			if p.UserID != "" {
				owners = []string{p.UserID}
			} else {
				owners = append(owners, admins...)
			}
		}
		changes = append(changes, fmt.Sprintf("profilo %s: proprietari %v → %v", p.ID, p.OwnerUserIDs, owners))
		p.OwnerUserIDs = owners
	}
	devs := st.Devices[:0]
	gone := map[string]int{}
	for _, d := range st.Devices {
		if exists[d.UserID] {
			devs = append(devs, d)
		} else {
			gone[d.UserID]++
		}
	}
	st.Devices = devs
	for id, n := range gone {
		changes = append(changes, fmt.Sprintf("%d dispositivi dell'utente %q tolti", n, id))
	}
	for id := range st.UserSettings {
		if !exists[id] {
			delete(st.UserSettings, id)
			changes = append(changes, fmt.Sprintf("impostazioni personali dell'utente %s tolte", id))
		}
	}
	return changes
}
