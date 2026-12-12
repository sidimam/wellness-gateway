// oidc-dev: anteprima della web UI con un Pocket ID finto, per provare l'accesso senza il NAS. Dati sintetici in
// una cartella temporanea e motore FERMO (nessuna lettura né prenotazione su mywellness).
//
//	go run ./cmd/oidc-dev 8597
//
// http://localhost:8597 si comporta come l'indirizzo pubblico (solo Pocket ID), http://127.0.0.1:8597 come la
// rete di casa (utente e password). Utenti di prova: «prova» / «prova-1234» (amministratore) e «ospite» /
// «ospite-1234». Il Pocket ID finto fa entrare l'utente con sub «sub-prova».
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/sidimam/wellness-gateway/internal/engine"
	"github.com/sidimam/wellness-gateway/internal/model"
	"github.com/sidimam/wellness-gateway/internal/oidc"
	"github.com/sidimam/wellness-gateway/internal/oidc/oidctest"
	"github.com/sidimam/wellness-gateway/internal/server"
	"github.com/sidimam/wellness-gateway/internal/store"
)

func main() {
	port := "8597"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}
	dir, err := os.MkdirTemp("", "wg-oidc-dev-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	os.Setenv("WG_SECRET_KEY", "")
	st, err := store.Open(dir)
	if err != nil {
		log.Fatal(err)
	}
	for _, u := range []struct {
		name, pw string
		admin    bool
	}{{"prova", "prova-1234", true}, {"ospite", "ospite-1234", false}} {
		h, salt, err := store.HashPassword(u.pw)
		if err != nil {
			log.Fatal(err)
		}
		usr := model.User{ID: store.NewID(), Username: u.name, DisplayName: u.name, PasswordHash: h, Salt: salt, IsAdmin: u.admin, CreatedAt: time.Now()}
		_ = st.Update(func(s *model.State) error { s.Users = append(s.Users, usr); return nil })
	}
	fake := oidctest.New()
	defer fake.Close()
	fake.SetSub("sub-prova")
	srv := server.New(st, engine.New(st, nil), false, false, "http://localhost:"+port) // motore mai avviato
	srv.OIDC = oidc.New(fake.URL, fake.ClientID, fake.Secret)
	log.Printf("oidc-dev: Pocket ID finto su %s, web UI su http://localhost:%s (internet) e http://127.0.0.1:%s (casa)", fake.URL, port, port)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, srv.Handler()))
}
