// wellness-gateway: prenota le lezioni Technogym mywellness per più profili e avvisa l'app iOS via APNs.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/sidimam/wellness-gateway/internal/apns"
	"github.com/sidimam/wellness-gateway/internal/engine"
	"github.com/sidimam/wellness-gateway/internal/oidc"
	"github.com/sidimam/wellness-gateway/internal/people"
	"github.com/sidimam/wellness-gateway/internal/server"
	"github.com/sidimam/wellness-gateway/internal/store"
	"github.com/sidimam/wellness-gateway/internal/telegram"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// tighten porta a 600 un file segreto leggibile da altri (la chiave APNs copiata in /config con 644). 0.2.14.
func tighten(path string) {
	if path == "" {
		return
	}
	if st, err := os.Stat(path); err == nil && st.Mode().Perm()&0o077 != 0 {
		if err := os.Chmod(path, 0o600); err != nil {
			log.Printf("permessi di %s: %o (non riesco a portarli a 600: %v)", filepath.Base(path), st.Mode().Perm(), err)
		} else {
			log.Printf("permessi di %s portati da %o a 600", filepath.Base(path), st.Mode().Perm())
		}
	}
}

// healthcheck: GET /healthz sul proprio indirizzo (HEALTHCHECK del Dockerfile senza curl, 0.2.14).
func healthcheck(listen string) int {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return 1
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	c := &http.Client{Timeout: 4 * time.Second}
	resp, err := c.Get("http://" + net.JoinHostPort(host, port) + "/healthz")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func main() {
	log.SetFlags(log.Ldate | log.Ltime)
	dataDir := env("CONFIG_DIR", "/config")
	listen := env("LISTEN_ADDR", ":8585")
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck(listen))
	}
	trustProxy, _ := strconv.ParseBool(env("TRUST_PROXY", "false"))
	publicURL := strings.TrimRight(env("PUBLIC_URL", ""), "/")

	st, err := store.Open(dataDir)
	if err != nil {
		log.Fatalf("stato: %v", err)
	}

	var push *apns.Client
	cfg := apns.Config{
		KeyPath:  env("APNS_KEY_PATH", ""),
		KeyID:    env("APNS_KEY_ID", ""),
		TeamID:   env("APNS_TEAM_ID", "X5SR67A8AL"),
		BundleID: env("APNS_BUNDLE_ID", "com.sdimambro.wellness-booking"),
	}
	cfg.Production, _ = strconv.ParseBool(env("APNS_PRODUCTION", "true"))
	tighten(cfg.KeyPath)
	if cfg.Enabled() {
		if push, err = apns.New(cfg); err != nil {
			log.Printf("APNs disabilitato: %v", err)
			push = nil
		} else {
			log.Printf("APNs attivo (key %s, topic %s, production=%v)", cfg.KeyID, cfg.BundleID, cfg.Production)
		}
	} else {
		log.Printf("APNs non configurato: niente notifiche push (APNS_KEY_PATH, APNS_KEY_ID, APNS_TEAM_ID)")
	}

	eng := engine.New(st, push)
	eng.Version = server.Version
	eng.Telegram = telegram.New(env("TELEGRAM_TOKEN", ""), env("TELEGRAM_CHAT_ID", ""))
	eng.SummaryHour, _ = strconv.Atoi(env("TELEGRAM_SUMMARY_HOUR", "21"))
	if eng.Telegram != nil {
		log.Printf("Telegram attivo: avvisi di prenotazione e riepilogo alle %d:00", eng.SummaryHour)
	} else {
		log.Printf("Telegram non configurato (TELEGRAM_TOKEN, TELEGRAM_CHAT_ID)")
	}
	if pdb, err := people.Open(dataDir); err != nil {
		log.Printf("database soci non disponibile: %v", err)
	} else {
		eng.People = pdb
		defer pdb.Close()
	}
	srv := server.New(st, eng, trustProxy, push != nil, publicURL)
	if tp, err := server.ParseCIDRs(env("TRUSTED_PROXIES", server.DefaultTrustedProxies)); err != nil {
		log.Fatalf("TRUSTED_PROXIES: %v", err)
	} else {
		srv.TrustedProxies = tp
	}
	srv.ConfigDir, srv.APNSKeyPath = dataDir, cfg.KeyPath
	srv.HTTPTimeouts = server.HTTPTimeouts{ReadHeader: 10 * time.Second, Read: 30 * time.Second, Write: 120 * time.Second, Idle: 120 * time.Second}
	// Riepilogo del livello di sicurezza per Homepage (0.2.20): token in sola lettura, di solito da
	// --env-file=/boot/config/secrets/posture-wellness.env. Vuoto = GET /api/sicurezza/riepilogo risponde 404.
	srv.PostureToken = strings.TrimSpace(os.Getenv("POSTURE_TOKEN"))
	if srv.PostureToken != "" {
		log.Printf("riepilogo di sicurezza attivo: GET /api/sicurezza/riepilogo con POSTURE_TOKEN")
	}
	// Pocket ID (0.2.25): OIDC_ISSUER, OIDC_CLIENT_ID e OIDC_CLIENT_SECRET (il segreto da
	// --env-file=/boot/config/secrets/wellness-gateway-oidc.env). Con Pocket ID attivo da internet si entra solo
	// con Pocket ID; in casa e in VPN restano utente e password.
	srv.OIDC = oidc.New(os.Getenv("OIDC_ISSUER"), strings.TrimSpace(os.Getenv("OIDC_CLIENT_ID")), strings.TrimSpace(os.Getenv("OIDC_CLIENT_SECRET")))
	if srv.OIDC != nil {
		log.Printf("Pocket ID attivo (%s): da internet accesso solo con Pocket ID, in casa anche utente e password", srv.OIDC.Issuer)
	} else if os.Getenv("OIDC_ISSUER") != "" {
		log.Printf("OIDC_ISSUER impostato ma mancano OIDC_CLIENT_ID o OIDC_CLIENT_SECRET: Pocket ID spento")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go eng.Run(ctx)
	go eng.RunPeople(ctx)
	go eng.RunTelegramSummary(ctx)
	go srv.RunSessionCleanup(ctx) // sessioni della web UI scadute dopo 12 ore senza uso (0.2.29)

	// Timeout completi (0.2.14): prima c'era solo ReadHeaderTimeout. Write a 120 s perché una richiesta può fare più
	// chiamate a mywellness da 15 s (login, lezioni, nomi dei soci).
	t := srv.HTTPTimeouts
	hs := &http.Server{Addr: listen, Handler: srv.Handler(), ReadHeaderTimeout: t.ReadHeader, ReadTimeout: t.Read, WriteTimeout: t.Write, IdleTimeout: t.Idle}
	go func() {
		log.Printf("wellness-gateway %s in ascolto su %s (dati in %s)", server.Version, listen, dataDir)
		if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http: %v", err)
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = hs.Shutdown(shutdownCtx)
}
