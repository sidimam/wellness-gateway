# Registro delle modifiche — Wellness Gateway

Una voce per ogni modifica, la più recente in alto, raggruppate per giorno. Serve a ricostruire lo stato del progetto
senza rileggere le conversazioni: ogni commit aggiunge qui la sua voce (cosa, perché, dove, come è stato provato).
Le voci fino al 16/11/2026 sono ricostruite dalla storia git (messaggio del commit e hash).

## 2026-11-30
- **README**: la sezione Cloudflare Access indica dove l'app iOS mette il service token (Altro › Header o il modulo «Collega al
  gateway») invece del vecchio «Altro › Server di casa». Nella wiki `Installation.md` tolto il rimando a «Connessione tramite
  Cloudflare Access», che dall'app 1.2.0 (26) non esiste più. Solo documentazione.
- **Mock API (`scripts/mockui.py`) allineato all'app iOS** (richiesta «sistema anche il gateway per il messaggio
  "Non è stato possibile leggere i dati perché non sono presenti"»). Il messaggio è l'errore di Swift per un campo
  obbligatorio mancante; nel simulatore compariva in walkthrough, Lezioni e Prenotazioni perché tre risposte del
  mock erano incomplete rispetto al gateway vero: `tracked` della lezione PILATES (solo `state`, ora un Item
  completo), `/settings` senza `priorityNotifications`, `/people/leaderboard` senza `facilityId` e `trend` (ora
  legge `trend` dalla query). Il gateway Go non aveva il problema: nessuna modifica al container, versione invariata
  (v0.2.13). Nuovo test `TestClassParticipantsEmpty` (`internal/people/people_test.go`): una lezione senza
  partecipanti dà `"participants": []` e non `null`, che l'app non saprebbe leggere.
  Prove: programma Swift con i modelli veri dell'app (`GatewayClient.swift`, `Models.swift`) contro il mock: 15
  endpoint su 15 decodificati (prima falliva su classes, settings e leaderboard); stesso controllo contro il gateway
  Go compilato in locale con dati vuoti: tutte le liste arrivano `[]`; `go test ./...` e `go vet` ok; app 1.2.0 (26)
  nel simulatore iPhone 18 Pro Max sul mock: Lezioni (2 lezioni), Prenotazioni e Scheduler senza messaggio; web UI
  del mock nel browser: Impostazioni («Notifiche prioritarie» attiva) e Persone (classifica) senza errori in console.

## 2026-11-16
- Nuovo `changelog.md`: storia ricostruita dai commit (strumento `tools/changelog_da_git.sh` della cartella Claude); da qui in poi ogni commit aggiunge la sua voce in cima.

## 2026-11-12
- Commento: iCloud Control al posto di iCloud Dashboard (`1612caf`)

## 2026-11-05
- v0.2.13: Telegram messages start with WELLNESS: (TELEGRAM_PREFIX) (`5d156ed`)

## 2026-11-02
- v0.2.12: no booking attempts before the reported opening while watching; Telegram skips session renewals; Reformer at 07:00 (`b817dd1`)

## 2026-10-31
- v0.2.11: fix Lezioni page error (ended used before definition); mock API server for UI/app regression tests (`9e85a56`)
- v0.2.10: two first attempts per rule (alsoAt), reported opening as extra attempt, Telegram notices with the user's name and daily summary, today's classes until midnight, participants and member/class navigation (`ae44ed3`)

## 2026-10-29
- v0.2.9: name and surname above the nickname, enlargeable member photos, faster name backfill (`6100989`)
- v0.2.8: members' first and last name from the mywellness public profile (public profiles only, erased when private; no weight/age/heart-rate data) (`3723591`)
- v0.2.7: hide past classes in GET /items; move or drop items when the club regenerates class identifiers; no duplicate recurrences (`4826467`)
- v0.2.6: never fire before the opening reported by the club (one minute after it when it is later than the rule time) (`6d0ac42`)
- v0.2.5: rules with validity date (opening time from the rule valid on the opening day) and weekly limit per rule; Reformer 07:00 from 1 November, max 2 per week (`aeaf01b`)

## 2026-10-22
- v0.2.4: users change their own gateway password from the web UI (current + new, POST /me/password); mywellness password untouched (`79ca8aa`)

## 2026-10-12
- v0.2.3: collect participants of all classes of today and tomorrow (people visible to users without bookings); admins see all clubs (`27b68fb`)
- v0.2.2: web UI assets with no-store and versioned URLs (Cloudflare was serving the old app.js) (`57ff73e`)
- v0.2.1: leaderboard date formats as in the official widget (week yyyymmdd Monday, month yyyymm), previous period too (`a4bd0d0`)
- Dockerfile: Go 1.26 (required by the SQLite driver) (`881044f`)
- v0.2.0: People — participants, classmates and MOVEs leaderboard in SQLite (people.db), API and Persone web page (`fb4a674`)

## 2026-10-10
- v0.1.19: normalized mywellness identity card in GET /profiles; readable profile block in the web user dialog (`1ea9b9f`)

## 2026-10-09
- v0.1.18: removing a tracked class or recurrence also cancels it on mywellness (unbook / leave waiting list), with outcome report (`5327f64`)

## 2026-10-08
- v0.1.17: per-user scheduler settings (admin settings become the defaults), DELETE /settings, scope=default (`5bea00b`)
- v0.1.16: several Technogym clubs per mywellness account (copyFromProfileId, web dialog with clubs) (`396b283`)
- Tests: login keeps the mywellness identity (no tokens), HasPlace signals (`605a96a`)
- v0.1.15: aggressive account-safe watching (public reads 15 s / 3 s near the class, quick retries), session check before cancellations, mywellness identity in profiles (`787ce46`)

## 2026-10-07
- v0.1.14: per-rule maximum is a separate quota, excluded from the profile limit (`98045db`)

## 2026-10-04
- v0.1.13: verify mywellness session (GetLoginStatus) and re-login on expired tokens (`a393d37`)
- v0.1.12: per-user isolation for app devices (selfOnly), user management web-only (`f3a7072`)
- v0.1.11: human-like polling (60 s / 30 s near class, jitter), shared day reads, browser UA (`f0a8250`)
- v0.1.10: rule time always applies, per-rule booking limits with counters (`bf68700`)

## 2026-10-03
- v0.1.9: named rules always decide the booking time (`7f96391`)
- v0.1.8: local-only administrators (`ee36487`)
- v0.1.7: reload identity for existing profiles (`2be00d7`)
- v0.1.6: fix Profile identity fields (`f043f7f`)
- v0.1.5: recurrence from chosen date, per-user dialog, admin role/delete rules (`c15feb9`)
- v0.1.4: leave waiting list, Unbook result codes, outline eye icon (`abd4cae`)
- v0.1.3: users = mywellness people (required credentials), per-profile edit, merged page (`00288d5`)
- v0.1.2: theme/language in Settings, password eye toggle (`ec91900`)
- v0.1.2: edit users, link mywellness account to existing user, own-profile hint (`fb8d3c1`)
- docs: Cloudflare Access with service token from the app (`cde63a3`)
- v0.1.1: web UI theme + languages (it/en/es/fr/de), auto-refresh, Web-UI wiki page (`3996c1b`)
- v0.1.1: users own their mywellness profile, per-profile web sections, log card and filters, rules preview, stale-view fix (`9b81e56`)
- v0.1.0: wellness-gateway — multi-profile mywellness booking engine (scheduler, waiting list, watching, recurrences, limit, external cancellation sync), APNs push, web UI with walkthrough, REST API, Unraid template, GHCR workflow (`73864b3`)
