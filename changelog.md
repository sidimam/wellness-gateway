# Registro delle modifiche — Wellness Gateway

Una voce per ogni modifica, la più recente in alto, raggruppate per giorno. Serve a ricostruire lo stato del progetto
senza rileggere le conversazioni: ogni commit aggiunge qui la sua voce (cosa, perché, dove, come è stato provato).
Le voci fino al 16/11/2026 sono ricostruite dalla storia git (messaggio del commit e hash).

## 2026-12-16
- **0.2.29 in produzione su Unraid** (rilascio nel commit `69d5c48`, tag `v0.2.29`, CI `49823169688` verde; questa voce
  nel commit successivo). Immagine `ghcr.io/sidimam/wellness-gateway:0.2.29` con etichetta di revisione `69d5c48`. Prima
  del deploy: backup `state.json.bak-0.2.28-202612161547` e template `.bak-0.2.28-202612161547`; tolti i backup 0.2.26
  (restano gli ultimi due più `bak-owners-202612071004` e `pre-0.2.15`) e l'immagine 0.2.28. Stato prima: 44 dispositivi
  (35 «Web UI» tutti fermi da più di 12 ore, 3 «Web UI (Pocket ID)» di cui 2 con `selfOnly` messo dalla vecchia
  migrazione, 6 dell'app). All'avvio il log dice «sessioni della web UI scadute (più di 12 ore senza uso) tolte: 36»;
  restano 8 dispositivi: le 6 app (`selfOnly`, senza `web`) e 2 «Web UI (Pocket ID)» con `web` e senza `selfOnly`.
  Utenti 4, profili 4, lezioni seguite 61, assenze 1: invariati. Verifiche: container healthy con `no-new-privileges`,
  CapDrop ALL + CHOWN/SETUID/SETGID, 256 MB; `/healthz` → `v0.2.29` in LAN e su https://booking.manieridimambro.it;
  `app.js` servito con `X-WG-Auto`; riepilogo di sicurezza 96 «alto» (18 ok, 2 attenzione, 0 problemi). Kit: stato
  `state.json.backup-2026-12-16-0.2.29` e template di produzione, 0600.
- **Rilascio v0.2.29** (codice nel commit `f969c0c`; questa voce nel commit del tag). Voce `<Changes>` nel template
  Unraid. Il tag `v0.2.29` fa costruire a GitHub Actions `ghcr.io/sidimam/wellness-gateway:0.2.29`.
- **Le sessioni della web UI scadono dopo 12 ore senza uso.** Simone: «la sessione di wellness booking web non scade
  mai?», poi «Sì, fallo» alla proposta. Prima il token di una sessione web non scadeva mai sul gateway: il browser lo
  perdeva chiudendo la scheda (`sessionStorage`), ma sul server restava valido finché qualcuno non premeva «Esci»; nello
  stato di produzione c'erano 35 sessioni «Web UI», 12 ferme da più di 60 giorni. Ora:
  - `model.Device` ha il campo `web` (`omitempty`); `issueDevice` lo mette a ogni accesso senza `selfOnly` (primo
    avvio, web UI, Pocket ID con `client=web`). L'app manda sempre `selfOnly` e `client=app`, quindi resta fuori.
  - `authenticate`: una sessione web ferma da più di `WebIdle` (12 ore) risponde 401 e viene tolta. Le richieste con
    `X-WG-Auto: 1` non aggiornano l'ultimo accesso delle sessioni web.
  - `RunSessionCleanup` (avviata da `main.go`) toglie le sessioni web scadute all'avvio e poi ogni ora, con una riga nel
    log del container.
  - Web UI (`app.js`): conta come uso solo tocco, clic, tasti e rotella; dopo 2 minuti senza niente le richieste partono
    con `X-WG-Auto: 1`, così una scheda lasciata aperta con l'aggiornamento automatico scade comunque. Al 401 la pagina
    di accesso mostra «Sessione scaduta: entra di nuovo.» (tradotta in `i18n.js`).
  - **Correzione:** la migrazione v0.1.12 dello store, a ogni avvio, rendeva `selfOnly` ogni dispositivo che non si
    chiamasse esattamente «Web UI», compreso «Web UI (Pocket ID)»: chi entrava dalla web UI con Pocket ID perdeva la
    vista da amministratore dopo un riavvio. Ora i dispositivi «Web UI…» prendono `web` e tornano senza `selfOnly`.
  - Pagina Sicurezza: nuova voce «Sessioni della web UI» (peso 2), con prova sulla regola vera e avviso se restano
    sessioni scadute nello stato; `dur()` scrive anche le ore («12 ore»). Le sessioni web non contano più come app.
  - Wiki: Security, API-Reference, Web-UI, Architecture e Changelog (v0.2.29).
  File: `internal/model/model.go`, `internal/store/store.go`, `internal/server/server.go`, `internal/server/security.go`,
  `internal/posture/posture.go`, `cmd/wellness-gateway/main.go`, `internal/server/static/app.js`,
  `internal/server/static/i18n.js`, test in `internal/server/sessions_test.go`, `internal/store/migrate_test.go`,
  `internal/posture/posture_test.go`, pagine `wiki/`.
  Prove: `gofmt` pulito, `go vet` e `go test ./...` verdi (anche con `-count=1`), `node --check` su `app.js` e
  `i18n.js`. Nuovi test: sessione web scaduta → 401 e tolta, app ferma da un anno → 200; richieste automatiche che non
  allungano la sessione; login web e app marcati bene; pulizia; migrazione dei dispositivi vecchi (anche «Web UI (Pocket
  ID)» con `selfOnly`); voce della pagina Sicurezza. Immagine costruita in locale con Docker Desktop e avviata con le
  opzioni del template su una cartella dati vuota (porta 18585): all'avvio ha tolto la sessione portata a 13 ore fa e
  tenuto quella a 11 ore; una richiesta automatica non ha cambiato l'ultimo accesso, un clic vero su «Lezioni» sì; con
  la sessione a 13 ore, il clic successivo ha riportato alla pagina di accesso con «Sessione scaduta: entra di nuovo.».
  Container, immagine e cartella di prova tolti.
- **0.2.28 in produzione su Unraid** (rilascio nel commit `e11f8c9`, tag `v0.2.28`, CI `49786416002` verde; questa voce
  nel commit successivo). Immagine `ghcr.io/sidimam/wellness-gateway:0.2.28` con etichetta di revisione `e11f8c9`. Prima
  del deploy: backup `state.json.bak-0.2.27-202612161234` e template `.bak-0.2.27-202612161234`; tolti i backup 0.2.25
  (restano gli ultimi due più `bak-owners-202612071004` e `pre-0.2.15`) e l'immagine 0.2.27. Verifiche: container healthy
  con `no-new-privileges`, CapDrop ALL + CHOWN/SETUID/SETGID, 256 MB; `/healthz` → `v0.2.28` in LAN e su
  booking.manieridimambro.it; log di avvio regolare (APNs, Telegram, Pocket ID, motore, login mywellness riuscito);
  `/ui/app.css` servito col bordo bianco della campanella; stato invariato (4 utenti, 4 profili, 61 lezioni, 1 periodo).
  Wiki pubblicata (commit wiki `f2c3339`: Changelog, Web-UI). Kit: template di produzione e `state.json.backup-2026-12-16-0.2.28`.
- **Rilascio v0.2.28** (codice nel commit `e40ef15`, voce qui sotto; questa voce nel commit del rilascio, con il tag annotato
  `v0.2.28`). Si pubblica senza chiedere (regola del 16/12, skill `chiudi-modifica`). Documenti: wiki Changelog (Web-UI nel
  commit del codice), `<Changes>` nel template Unraid del repo; README invariato. Prove prima del tag: quelle della voce
  qui sotto, più l'immagine costruita in locale (`VERSION=0.2.28-local`) e avviata con le opzioni del template su una
  `/config` vuota: healthy, `/healthz` con la versione, `/ui/app.css` con il bordo bianco; container, immagine e cartella
  di prova tolti.
- **Web UI: campanella col bordino bianco, più visibile** (commit `e40ef15`, uscito con la 0.2.28). Simone: «L'icona verde, ma come anche
  quella arancione sullo sfondo celestino non ha un buon contrasto, quindi cerca di rendere l'icona più visibile, magari
  fagli un bordino bianco». `.tool.bell svg` da 18 a 21 px, bordo bianco (`stroke:#fff`, `stroke-width:3.6`,
  `paint-order:stroke`, così il bordo resta solo fuori dal riempimento) e `drop-shadow` nero al 50% di 1 px che stacca il
  bianco dal vetro chiaro; riempimenti fissi, uguali in chiaro e in scuro: verde `#1a9e45` e arancione `#f57c00` (più
  scuri di `--green` e `--orange`), rosso `#ff3b30`. L'app (build 40) disegna la stessa icona. File:
  `internal/server/static/app.css`, `wiki/Web-UI.md` (anche «turns it blue again» → green, rimasto dalla 0.2.24).
  Prova: `scripts/mockui.py` nel browser integrato, tre campanelle affiancate (copie temporanee via console) ingrandite 3×
  sui colori dell'app predefinito, verde, arancione e nero: bordo bianco e icona leggibili su tutti; a 375 px a grandezza
  reale icona 21×21 nel pulsante da 34 px; `node --check`, `go vet ./...`, `go test ./...` verdi, `gofmt -l` vuoto.
- **0.2.27 in produzione su Unraid** (rilascio nel commit `3d0f44e`, tag `v0.2.27`, CI `49777664422` verde; questa voce
  nel commit successivo). Immagine `ghcr.io/sidimam/wellness-gateway:0.2.27` con etichetta di revisione `3d0f44e`.
  Prima del deploy: backup `state.json.bak-0.2.26-202612161145` e template `.bak-0.2.26-202612161145`; tolti i backup
  0.2.24 (restano gli ultimi due più `bak-owners-202612071004`) e l'immagine 0.2.26. Verifiche: container healthy con
  `no-new-privileges`, CapDrop ALL + CHOWN/SETUID/SETGID, 256 MB; `/healthz` → `v0.2.27` in LAN e su
  booking.manieridimambro.it; log di avvio regolare (APNs, Telegram, Pocket ID, motore); `/ui/app.css` servito con le
  tre regole della campanella; stato invariato (4 utenti, 4 profili, 61 lezioni, 1 periodo di vacanza). Wiki pubblicata
  (commit wiki `31cdb08`: Changelog, Web-UI). Kit: template di produzione e `state.json.backup-2026-12-16-0.2.27`.
- **Rilascio v0.2.27** (codice nel commit `b78e83f`, voce qui sotto; questa voce nel commit del rilascio, con il tag
  annotato `v0.2.27`). Simone: «alla fine ricordati di pubblicare senza chiedermelo». Documenti: wiki Changelog (Web-UI già
  nel commit del codice), `<Changes>` nel template Unraid del repo; README invariato (non parla della campanella). Prove
  prima del tag: `node --check` di `app.js`, `go vet ./...`, `go test ./...` verdi, `gofmt -l` vuoto; immagine costruita in
  locale (`VERSION=0.2.27-local`) e avviata con le opzioni del template su una `/config` vuota: `/healthz` con la versione,
  `app.css` servito con la regola nuova; container, immagine e cartella di prova tolti.
- **Web UI: campanella senza sfondo colorato, cambia colore solo l'icona** (commit `b78e83f`, uscito con la 0.2.27). Simone, con lo screenshot della barra (campanella in un cerchio blu pieno): «non ci deve essere lo sfondo
  blu dietro la campanella, è l'icona della campanella che cambia, quindi blu quando è tutto a posto, verde o verde quando è
  tutto a posto, arancio quando c'è un alert, rosso quando c'è un errore». Il pulsante ha ora lo sfondo degli altri pulsanti
  della barra (come «Esci»); l'icona è piena del colore dello stato, **verde** quando è tutto a posto (dalla frase di Simone;
  prima blu, e nell'app è ancora blu), arancione con avvisi, rossa con errori, col bordo del colore del testo della barra,
  così si legge su ogni colore dell'app. Il numero resta bianco come gli altri pulsanti.
  - File: `internal/server/static/app.css`, commento in `internal/server/static/app.js`, `wiki/Web-UI.md`.
  - Prova: mock (`scripts/mockui.py`, porta 8599) nel browser integrato. A 1300 px stili calcolati: sfondo
    `rgba(255,255,255,0.2)` uguale a «Esci», riempimento `rgb(255,59,48)` con errori, bordo bianco. Icona rossa con «1»,
    arancione con «1», verde senza numero; colore dell'app verde, rosso e nero: icona sempre leggibile grazie al bordo. A
    375 px la campanella sta in alto accanto a Registro; un tocco apre il Registro filtrato su «Errori» e la campanella torna
    verde. Console senza errori.
- **0.2.26 in produzione su Unraid** (tag annotato `v0.2.26` su `71b1d51`; questa voce nel commit successivo).
  - **CI.** Run del tag `49768105809` verde (test e immagine, con Trivy). Immagine `0.2.26` con revisione `71b1d51`.
  - **Deploy.** Nessuna prenotazione in partenza prima del 19/12 alle 07:00. Backup `state.json.bak-0.2.25-202612161053`
    e `my-wellness-gateway.xml.bak-0.2.25-202612161053`; tolti quelli `-0.2.23-` (restano gli ultimi due, più
    `bak-owners-202612071004` e `pre-0.2.15`). Nel template solo il tag `0.2.25` → `0.2.26`; `docker pull`,
    `update_container wellness-gateway`.
  - **Verifica.** Container `healthy`, `no-new-privileges`, `CapDrop ALL` con CHOWN/SETUID/SETGID e 256 MB come prima; le
    variabili `OIDC_*`, `POSTURE_TOKEN` e `PUBLIC_URL` ci sono (solo i nomi controllati). Log di avvio: APNs, Telegram,
    riepilogo di sicurezza e Pocket ID attivi, «wellness-gateway v0.2.26 in ascolto». `/healthz` `v0.2.26` in LAN e su
    `booking.manieridimambro.it`; `GET /api/v1/absences` senza token → 401; web UI servita con `app.js?v=v0.2.26` e il
    riquadro nuovo. Stato prima e dopo: 61 lezioni, 4 profili, 4 utenti, nessun periodo; nessun avviso o errore nel log.
  - **Immagini.** Tolta `0.2.25`: sul NAS resta solo `0.2.26`.
  - **Wiki** pubblicata (commit `d90d952` della wiki: API-Reference, Architecture, Changelog, Web-UI).
  - Da fare per Simone: inserire la sospensione 23/12–4/1 (web UI › Impostazioni › Vacanze e sospensioni, o app build 38 ›
    Altro). In quei giorni ci sono Group Reformer del 24/12 e del 29/12 e Acqua Gym del 28/12 in attesa.
- **Mock: lezioni ferme contate come nel gateway** (`scripts/mockui.py`). Il riquadro di un periodo diceva «1 lezione ferma»
  mentre Prenotazioni ne mostrava due: il mock contava solo le lezioni seguite dentro il calendario, non tutte quelle di
  `/items`. Ora le lezioni seguite stanno in `items_now()`, usata sia da `/items` sia dal conteggio. Prova: `py_compile`,
  `GET /api/v1/absences` del mock → `affected: 2`; nell'app (build 38) «2 lezioni ferme».
- **Rilascio v0.2.26** (codice nel commit `c72e0f1`, voce qui sotto; questa voce nel commit del rilascio, con il tag
  annotato `v0.2.26`). Simone: «Sì, pubblica». Documenti: README (vacanze e abbonamenti sospesi), wiki API-Reference
  (rotte `/absences`, `closureKind`, `closure.kind`), Web-UI, Architecture, Changelog; `<Changes>` e `<Date>` nel template
  Unraid del repo. Prove prima del tag: `go vet ./...`, `go test ./...` verdi, `gofmt -l` vuoto; immagine costruita in
  locale con Docker Desktop (`VERSION=0.2.26-local`) e avviata con le opzioni del template (`no-new-privileges`,
  `--cap-drop ALL` + CHOWN/SETUID/SETGID, 256 MB) su una cartella `/config` vuota: `healthy`, `/healthz` con la versione,
  configurazione iniziale, `GET /api/v1/absences` → `{absences: [], profiles: []}`, POST senza profili → 400 «nessun profilo
  mywellness collegato», tipo errato → 400, `app.js` servito con il riquadro nuovo. Container, immagine e cartella di prova
  tolti.
- **Vacanze e abbonamenti sospesi per profilo: in quei giorni il gateway non prenota** (commit `c72e0f1`, uscito con la
  0.2.26). Simone: «fai in modo che nel gateway io possa inserire una sorta di calendario, ma anche
  nell'app, di quando sarò in vacanza e di quando ho interrotto l'abbonamento, in modo tale che tu non vai a fare le
  prenotazioni delle classi su TechnoGym» (esempio: abbonamento sospeso dal 23/12 al 4/1).
  - **Modello.** Nuovo `model.Absence` (`profileIds`, `from`, `to` facoltativo, `kind` = `vacation` | `suspension`, nota
    fino a 120 caratteri) in `State.Absences`, salvato nello stato (`persisted`, come chiede `TestPersistedHasEveryStateField`).
    Un periodo diventa una `Closure` con `Source` = tipo (`AsClosure`), così motore, API e app vecchie riusano la chiusura del
    centro: le lezioni di quei giorni passano a `state: closed`, con il nuovo campo `closureKind` sull'item.
    `State.BlockAt(profilo, centro, giorno)` guarda prima le chiusure del centro, poi i periodi del profilo.
  - **Motore.** Per ogni profilo, chiusure del centro più i suoi periodi. Lezione ferma con messaggio «In vacanza: <nota>» o
    «Abbonamento sospeso»; tolto il periodo torna in attesa con «Vacanza tolta: torno a seguirla» (o «Sospensione
    dell'abbonamento tolta», «Chiusura del centro tolta»). Per i periodi niente notifica push, solo una riga nel registro
    (sono decisi da chi li inserisce). Le lezioni **già prenotate non vengono disdette da sole**: le risposte dell'API le
    elencano (`booked`) e web UI e app offrono «Disdici» (rotta esistente `/profiles/{id}/unbook`).
  - **API.** `GET/POST /api/v1/absences`, `PUT/DELETE /api/v1/absences/{id}`. Ognuno vede e cambia solo i periodi dei
    profili che vede (le app dei dispositivi solo i propri, anche se admin). Senza profili indicati il periodo vale per tutti
    i profili visibili. Controlli: date AAAA-MM-GG, fine non prima dell'inizio, al massimo un anno, non già passato, niente
    doppioni (409). Un periodo condiviso con profili che l'utente non vede: modificandolo si stacca un periodo nuovo per i
    suoi profili, togliendolo si tolgono solo i suoi. I periodi finiti da più di 30 giorni si tolgono quando se ne aggiunge o se ne toglie uno. Togliendo un
    profilo si toglie dai periodi. `closures` delle lezioni ha il campo `kind` per i periodi.
  - **Web UI.** Nuovo riquadro «Vacanze e sospensioni» (prima di «Chiusure del centro»): elenco con data a riquadro (blu
    vacanza, arancione sospensione), giorni, profili e lezioni ferme; modulo per aggiungere e modificare con tipo, date,
    nota e profili; avviso arancione con le lezioni già prenotate e «Disdici». Lezioni e Prenotazioni mostrano «In vacanza»
    o «Abbonamento sospeso» al posto di «Centro chiuso». Traduzioni in en/es/fr/de.
  - **Mock** (`scripts/mockui.py`): periodi di prova, lezione prenotata dentro un periodo, rotte `/absences`.
  - File: `internal/model/model.go`, `internal/engine/engine.go`, `internal/server/server.go`, `internal/server/absences.go`
    (nuovo), `internal/store/store.go`, `internal/server/static/{app.js,app.css,i18n.js}`, `scripts/mockui.py`; prove nuove
    `internal/model/absence_test.go`, `internal/engine/absence_test.go`, `internal/server/absences_test.go`.
  - Prova: `go vet ./...`, `go test ./...` verdi, `gofmt -l` vuoto, `node --check` di `app.js` e `i18n.js`. Web UI nel browser
    integrato contro il mock (porta 8599): aggiunto 23/12/2026 → 04/01/2027 «Abbonamento sospeso · Vacanze di Natale» (13
    giorni, riquadro arancione); Modifica con un profilo solo e fine al 06/01 (15 giorni); «Disdici» toglie l'avviso; Elimina;
    Lezioni con «In vacanza · Montagna» senza «Prenota»; Prenotazioni con il chip blu accanto a «Centro chiuso»; a 375 px
    niente scorrimento orizzontale, console pulita. Non provato contro il gateway vero (regola: niente motore in locale sui
    profili veri).

## 2026-12-12
- **0.2.25 in produzione su Unraid** (tag annotato `v0.2.25` su `a54adf2`; questa voce nel commit successivo).
  - **CI.** Run del tag `49017712512` verde (test e immagine, con Trivy). Immagine `0.2.25` con revisione `a54adf2`.
  - **Deploy.** Nessuna prenotazione in partenza prima del 14/12 alle 05:01. Backup `state.json.bak-0.2.24-202612122045`
    e `my-wellness-gateway.xml.bak-0.2.24-202612122045`; tolti quelli `-0.2.22-` (restano gli ultimi due, più
    `bak-owners-202612071004` e `pre-0.2.15`). Nel template: tag `0.2.25`, `--env-file=/boot/config/secrets/wellness-gateway-oidc.env`
    accanto a quello di `posture-wellness.env`, variabili `OIDC_ISSUER=https://id.manieridimambro.it` e `OIDC_CLIENT_ID`
    del client «Wellness Gateway». `docker pull`, `update_container wellness-gateway`.
  - **Verifica.** Container `healthy`, `no-new-privileges` e `CapDrop ALL` come prima, nel container le variabili `OIDC_*`
    (solo i nomi controllati). Log: «Pocket ID attivo (https://id.manieridimambro.it): da internet accesso solo con Pocket
    ID, in casa anche utente e password». `/healthz` `v0.2.25` in LAN e su `booking.manieridimambro.it`. `/api/v1/setup`:
    in LAN `passwordLogin: true`, `fromInternet: false`; dal dominio pubblico `passwordLogin: false`, `fromInternet: true`.
    Login a password dal dominio pubblico (utente inesistente) → 403 col messaggio. `/auth/oidc/start` → 302 verso
    `id.manieridimambro.it/authorize` col client giusto, PKCE S256 e ritorno `https://booking.manieridimambro.it/auth/oidc/callback`
    (da LAN `http://192.168.0.100:8585/auth/oidc/callback`), cookie `wg_oidc` `HttpOnly; Secure; SameSite=Lax`.
  - **Sala chiusa in produzione.** Nove secondi dopo l'avvio, la Ginnastica Posturale di sabato 19 (Sala Fuoco) è andata in
    pausa fino al 13/12 alle 07:00 («Sala Fuoco chiusa il 19/12? Questa e l'altra lezione della sala risultano «non
    disponibili»»), invece dei tentativi ogni pochi secondi.
  - **Immagini.** Tolta `0.2.24`: sul NAS resta solo `0.2.25`.
  - **Wiki** pubblicata (commit `8d4cd1a` della wiki: API-Reference, Architecture, Changelog, Configuration, Security, Web-UI).
  - Da fare per ognuno della famiglia: collegare Pocket ID una volta (in casa dalla web UI › Impostazioni › Pocket ID, o
    dall'app build 35 › Altro › Pocket ID) prima di poter entrare da internet. Accesso vero con passkey non provato da qui.
- **Rilascio v0.2.25** (codice nei commit `52024af` e `d8c1da6`, voci qui sotto; questa voce nel commit del rilascio, con il
  tag annotato `v0.2.25`). Simone: «quando hai fatto pubblica su testflight i miglioramenti richiesti e il nuovo
  wellness-gateway». Documenti: README (sala chiusa, trainer, accesso con Pocket ID e come configurarlo), wiki
  Configuration (`OIDC_*`), API-Reference (rotte Pocket ID, campi nuovi di `/setup` e `/me`, 403 del login da internet,
  `/profiles/{id}/staff`, `staffId`, `pausedUntil`), Security, Web-UI, Architecture (sala chiusa), Changelog;
  `<Changes>` e due variabili `OIDC_ISSUER`/`OIDC_CLIENT_ID` nel template Unraid del repo. Client «Wellness Gateway» creato
  in Pocket ID (confidenziale, PKCE, ri-autenticazione, solo gruppo famiglia; ritorni pubblico e LAN; segreto in
  `/boot/config/secrets/wellness-gateway-oidc.env`, mai stampato; chiave API temporanea accesa e spenta con lo script di
  RepoCasa). Prove prima del tag: `go vet ./...`, `go test ./...` verdi, `gofmt -l` vuoto.
- **Mock: foto dei trainer in PNG** (commit solo locale). `scripts/mockui.py` dava le foto dei sei trainer di prova come
  SVG in data URL, che `AsyncImage` dell'app non disegna: ora sono PNG generati dal mock (`/mock/face/<colore>.png`,
  160×160, con `zlib` e `struct` della libreria standard) e `/api/v1/profiles/{id}/staff` li restituisce con indirizzo
  assoluto preso dall'Host della richiesta, come gli URL https veri di mywellness. Prova: `curl` dell'elenco (4 foto,
  2 trainer senza foto) e di una foto (200, `image/png`, PNG 160×160 valido); nell'app (build Debug, iPhone 18 Pro Max)
  la griglia «Trainer» mostra le foto. `go vet`, `go test ./...` e `gofmt -l` puliti.
- **Sala chiusa, trainer con foto, accesso con Pocket ID** (codice per la 0.2.25, commit solo locale finché non si pubblica).
  - **Sala chiusa.** Simone: «sembra che la sala fuoco sia chiusa infatti tutte le lezioni di quella sala non sono
    disponibili. quando è così incrocia i dati anche delle altre lezioni della stessa sala e se tutte nella stessa sala
    sono non disponibili smetti di provare e riprova il giorno successivo». In produzione dalle 07:00 del 12/12 il
    gateway aveva fatto 8.283 tentativi «Failed» sulla Ginnastica Posturale di sabato 19 (Sala Fuoco, 25/25 posti liberi:
    anche Total Body nella stessa sala era «non disponibile»). Nuovo `internal/engine/room.go`: durante l'osservazione,
    con la lettura autenticata del giorno (ogni 60 s), se la lezione è «non disponibile» per l'utente (o la prenotazione
    è fallita pur con posti liberi e prenotazioni aperte) e lo sono anche tutte le altre lezioni non ancora iniziate della
    stessa sala nello stesso giorno (almeno una; nessuna prenotabile né piena), la lezione si mette in pausa fino al giorno
    dopo all'ora di apertura del centro (o della regola, o alle 07:00), mai oltre 5 minuti prima dell'inizio, con un
    messaggio nel registro. `Item.PausedUntil` nello stato; «Riprova» toglie la pausa. Prove `room_test.go` (il caso del
    12/12, altra lezione prenotabile/piena/passata, lezione sola nella sala, tentativo fallito, prima dell'apertura,
    iscritto, calcolo del giorno dopo).
  - **Trainer.** `mywellness.SearchStaff` (core `/v2/enduser/staff/SearchStaff`, solo con la sessione: da anonimo 401),
    `staffId` negli eventi del calendario, cache per centro di 12 ore nel motore e `GET /api/v1/profiles/{id}/staff`
    (id, nome, cognome, foto in https). Servono al filtro «Trainer» con le foto dell'app, come nell'app ufficiale. Sono
    dati del centro (trainer con profilo pubblico), non dei soci. Prova `TestSearchStaff`.
  - **Pocket ID.** Simone: «implementa anche per gli utenti l'autenticazione con pocket id» e «in lan accesso utente e
    password e booking.manieridimambro.it con pocket id». Nuovo pacchetto `internal/oidc` con la sola libreria standard
    (discovery, PKCE S256, scambio col segreto in `client_secret_post`, verifica dell'ID token RS256/ES256/EdDSA con le
    JWKS, iss/aud/azp/exp/iat/nonce). `internal/server/oidc.go`: `/auth/oidc/start` (client web/app con la sua sfida PKCE,
    oppure biglietto di collegamento), `/auth/oidc/callback` (state legato a un cookie del browser che ha iniziato),
    codice monouso di 60 s verso `/?oidc_code=` o `wellnessbooking://oidc?code=`, `POST /api/v1/auth/oidc/exchange` col
    verificatore, `POST /api/v1/me/oidc/link`, `DELETE /api/v1/me/oidc`, `DELETE /api/v1/users/{id}/oidc`. Ogni utente
    collega il proprio account da una sessione aperta, per `sub` (salvato nello stato come la password, mai nelle risposte).
    Da internet (host pubblico o `CF-Connecting-IP`, o indirizzo non privato) `POST /auth/login` risponde 403: in casa e in
    VPN la password vale come prima. Senza `OIDC_ISSUER`/`OIDC_CLIENT_ID`/`OIDC_CLIENT_SECRET` non cambia niente.
    `/setup` dice `oidc`, `passwordLogin`, `fromInternet`; `/me` e gli utenti dicono `oidcLinked`. Web UI: pagina di accesso
    con il solo «Accedi con Pocket ID» da internet, sezione Impostazioni › Pocket ID (collega/scollega), badge negli utenti,
    traduzioni in 4 lingue. Prove: `internal/oidc` (giro completo, segreto e PKCE sbagliati, token manomessi, alg none,
    chiave estranea), `internal/server/oidc_test.go` (password solo in casa e in VPN, collegamento, accesso web e app,
    codice e biglietto monouso, verificatore sbagliato, stesso account su due utenti, scollegamento, cookie mancante,
    collegamento dopo il riavvio). Nel browser integrato con `cmd/oidc-dev` (nuovo: web UI con un Pocket ID finto, dati
    sintetici, motore fermo): vista da internet solo Pocket ID, errore «non collegato», accesso in casa con password,
    collegamento da Impostazioni, accesso da internet con Pocket ID riuscito, nessun errore in console.
  - **Mock** `scripts/mockui.py`: una settimana di lezioni sintetiche in 7 sale con trainer inventati e `staffId`, elenco
    dei trainer (foto finte o nessuna), Pocket ID simulato (`MOCK_PASSWORD=0` = accesso da internet).
  - **Test delle festività** che falliva dal 9/12: `ClosureAt` guarda le festività da ieri in poi rispetto all'ora vera, e
    il test usava l'8/12/2026; ora prende il prossimo 8 dicembre.
  - `go test ./...` e `go vet ./...` verdi.

## 2026-12-07
- **0.2.24 in produzione su Unraid** (tag annotato `v0.2.24` su `7227c7b`). Codice in `4d63c01`, rilascio in `7227c7b`;
  questa voce nel commit successivo. Pubblicata dopo il «Yes, publish both» di Simone.
  - **CI.** Run del tag `47811543750` verde (test e immagine). Immagine `0.2.24` con revisione `7227c7b`.
  - **Deploy.** Nessuna prenotazione in partenza prima del 12/12 (5 in attesa, prima apertura il 12/12 alle 05:01). Backup
    `state.json.bak-0.2.23-202612071238` e `my-wellness-gateway.xml.bak-0.2.23-202612071238`; tolti quelli `-0.2.21-`
    (restano gli ultimi due, più `bak-owners-202612071004` e `pre-0.2.15`, tenuti apposta). Tag `0.2.24` nel template,
    `docker pull`, `update_container wellness-gateway`.
  - **Verifica.** Container `healthy`; `/healthz` `{"status":"ok","version":"v0.2.24"}` in LAN e su
    `booking.manieridimambro.it`; `no-new-privileges` e `CapDrop ALL` come prima; log di avvio regolare (APNs, Telegram,
    riepilogo di sicurezza, motore avviato). `/api/v1/log/summary` senza token → 401 (la rotta c'è). Nel binario del
    container `leaderboards.mywellness` compare 0 volte (gli altri indirizzi mywellness sì, quindi la ricerca funziona).
  - **Immagini.** Tolta anche `0.2.23`, ora non più usata: sul NAS resta solo `0.2.24`, nessuna immagine senza tag.
  - **Wiki** pubblicata (commit `797ea41` della wiki: Architecture, API-Reference, Web-UI, Changelog).
- **Immagini vecchie tolte dal NAS** (Simone: «elimina eventuali immagini vecchie»): `docker rmi` di
  `ghcr.io/sidimam/wellness-gateway:0.2.22` e `:0.2.21` (circa 30 MB l'una; si riscaricano da GHCR se servisse tornare
  indietro). Resta `0.2.23`, quella del container in esecuzione; nessuna immagine senza tag (`dangling`). Dopo: container
  `healthy`, `/healthz` `{"status":"ok","version":"v0.2.23"}`.
- **Rilascio v0.2.24** (codice nel commit `4d63c01`, voce qui sotto; questa voce nel commit del rilascio, con il tag annotato
  `v0.2.24`). Documenti: README (People: la classifica non si legge più), wiki Architecture (raccoglitore senza classifica),
  API-Reference (`/log/summary`, `lastRead` sempre `null`), Web-UI (campanella, (i) di Persone), Changelog; `<Changes>` del
  template Unraid.
- **Niente più lettura oraria della classifica MOVEs; campanella dello stato del registro; testo di Persone dietro (i)**
  (codice per la 0.2.24, non ancora pubblicato). Simone: «ferma la lettura oraria della classifica. elimina eventuali immagini
  vecchie», poi, sulla card di Persone: «dovrebbe essere dietro a (i) icona. inoltre in alto vicino a Registro aggiungi la
  campanella dello status (info.alert,error) e relativi colori in gateway e app».
  - **Classifica.** Il raccoglitore delle persone non chiama più `leaderboards.mywellness.com`: tolti `collectLeaderboards`,
    `LeaderboardRead`, `SetLeaderboardRead`/`LastLeaderboardRead` (engine), `Client.Leaderboard` e l'indirizzo del servizio
    (mywellness), `RecordLeaderboard` (people). Il ciclo ogni 15 minuti legge solo iscritti e nomi. Restano per le build 26–30
    dell'app `GET /people/leaderboard` (ora sempre `entries: []` dei dati già salvati, che per Wellness Town sono vuoti, e
    `lastRead: null`) e `leaderboard: []` nella scheda del socio.
  - **`GET /api/v1/log/summary[?since=RFC3339]`** (nuovo): `{level, warnings, errors, since, latest}` sulle righe del registro
    che chi chiama può vedere (stessa regola di `/log`), dopo `since` e al più nelle ultime 24 ore. `level` = `error` se c'è un
    errore, `warn` se c'è un avviso, altrimenti `info`; `latest` = l'ultima riga di avviso o errore. `since` non valido → 400.
  - **Web UI.** Campanella prima di «Registro» nella barra in alto: blu (info), arancione (avvisi), rossa (errori), con il
    numero; si aggiorna ogni minuto e quando la pagina torna visibile. Toccarla apre il Registro già filtrato sul livello;
    aprire il Registro la riporta al blu (`localStorage` `wg.logSeen`). In Persone il testo «Il gateway legge gli iscritti…»
    sta in un riquadro che si apre dal pulsante (i) accanto ai numeri del centro.
  - **Mock.** `scripts/mockui.py` risponde a `/log` e `/log/summary` (variabile `MOCK_LOG=info|warn|error`, predefinita
    `error`).
  File: `internal/engine/engine.go`, `internal/mywellness/client.go`, `internal/people/people.go`, `internal/server/server.go`,
  `internal/server/leaderboard_test.go` (ora `TestLeaderboardWithoutReads`), `internal/server/logsummary_test.go` (nuovo),
  `internal/server/static/{index.html,app.css,app.js,i18n.js}`, `scripts/mockui.py`.
  Prova: `go vet` e `go test ./...` verdi; `TestLogSummary` copre un utente che vede solo il suo profilo (avviso, 1), l'admin
  (2 errori, 1 avviso), `since` recente (info), `since` di 72 ore (ridotto a 24), `since` nel futuro (info) e «ieri» (400).
  Gateway avviato in locale con una configurazione vuota: nessuna richiesta alle classifiche, il binario non contiene più
  `leaderboards.mywellness`. Web UI contro il mock nel browser integrato: campanella rossa con il numero, toccata apre il
  Registro filtrato sugli errori e torna blu, arancione con `MOCK_LOG=warn`; (i) di Persone apre e chiude il riquadro; desktop
  e larghezza iPhone, chiaro e scuro, italiano e inglese, nessun errore in console. App (build Debug) contro lo stesso mock:
  campanella rossa, arancione e blu.
- **0.2.23 in produzione su Unraid** (tag annotato `v0.2.23` su `c2a734a`). Codice in `f5a4799`, `0ae5540` e `d21bdf2`,
  rilascio in `c2a734a`; questa voce nel commit successivo. Pubblicata dalla sessione dell'app dopo il «Sì, pubblica» di Simone.
  - **CI.** Run del tag `47799057294` verde (test e immagine; Trivy non ha bloccato niente su amd64 e arm64). Immagine `0.2.23`
    con revisione `c2a734a`.
  - **Deploy.** Nessuna prenotazione in partenza prima del 12/12 (5 in attesa, prima apertura il 12/12 alle 05:01). Prima
    `state.json.bak-0.2.22-202612071123` (0600) e `my-wellness-gateway.xml.bak-0.2.22-202612071123`, poi nel template il tag
    `0.2.23` (il `diff` cambia solo `<Repository>`), `docker pull` e `update_container` lanciato da solo (exit 0).
  - **Verifica.** `healthy` dopo 5 s, `/healthz` `v0.2.23` in LAN e da booking.manieridimambro.it, «APNs attivo …
    production=true», «Telegram attivo», «riepilogo di sicurezza attivo»; `no-new-privileges`, `CapDrop ALL` +
    CHOWN/SETUID/SETGID come prima. La pulizia all'avvio non ha scritto niente (nessuna riga nel registro): proprietari dei
    profili, dispositivi, utenti e impostazioni uguali al backup (`jq` + `diff`). `app.js` servito dal dominio pubblico
    identico a quello del repo, senza codice della classifica.
  - **NAS.** Tolto `my-wellness-gateway.xml.bak-0.2.20-202612071010`; restano template `bak-0.2.21-…` e `bak-0.2.22-…`,
    stato `bak-0.2.21-…`, `bak-0.2.22-…`, `bak-owners-…` (unica copia con `admin`) e `pre-0.2.15`.
- **v0.2.23: deleteUser ripulisce proprietari, dispositivi e impostazioni; classifica MOVEs tolta dalla web UI.** Simone,
  nella sessione dell'app: «Sì, pubblica» (gateway 0.2.23 e app build 31 insieme). Codice in `f5a4799`, `0ae5540` e
  `d21bdf2` (voci più sotto); in questo commit il rilascio: `templates/wellness-gateway.xml` (v0.2.23 nelle Changes),
  `wiki/Changelog.md` (v0.2.23), `wiki/Web-UI.md` (voce Persone senza classifica), `wiki/API-Reference.md` (cosa toglie
  `DELETE /users/{id}`), `README.md` (voce People). Prova prima del push: `go test ./...` verde.
- **Prova: `leaderboard` nella scheda del socio resta `[]`, mai null.** La sessione dell'app: togliere la classifica solo
  da quello che mostra la web UI, non dalle risposte JSON, perché le build 29 e 30 decodificano `GET
  /people/members/{id}` con `leaderboard` obbligatorio. I commit `f5a4799` e `0ae5540` non toccano le API (solo file
  statici, `model`, `store` e `deleteUser`); `/people/members` tiene `bestWeekPosition`/`bestMonthPosition` e
  `/people/leaderboard` resta com'è. `people.Member` costruisce già `[]LeaderboardRow{}`: nuovo
  `TestMemberLeaderboardNeverNull` (`internal/people/people_test.go`) lo fissa con la stessa mappa di `peopleMember`.
  `go test ./...` verde.
- **Web UI: la classifica MOVEs non si vede più da nessuna parte** (per la 0.2.23, non pubblicato). Simone, sulla card
  «Classifica MOVEs settimanale» con (i) e «Classifica vuota.»: «non lo voglio più vedere né in web né in app».
  - **Cosa.** In Persone tolti la card intera (titolo, (i), riquadro del dettaglio, podio, elenco, selettore del
    periodo), `loadLB`, `lbShort`, `lbInfo`, `cap1` e i gestori di `#lbi` e `#pperiod`; nella frase introduttiva tolta
    «e la classifica MOVEs del centro (ogni ora)». Nelle schede dei soci tolti i badge 🏆 settimana/mese; nella scheda
    del socio tolta la tabella «Classifica MOVEs». In `app.css` tolte le regole `.ibtn` e `.lbinfo`; in `i18n.js` tolte
    le chiavi usate solo lì ('Classifica MOVEs', 'Classifica MOVEs settimanale', 'mese' e le nove della lettura
    oraria) e aggiornata la chiave della frase introduttiva nelle quattro lingue. 'settimana' resta (limiti settimanali).
  - **Non toccati.** `GET /people/leaderboard`, la lettura oraria (`collectLeaderboards`) e i campi
    `bestWeekPosition`/`bestMonthPosition`/`leaderboard` delle API: le build 29 e 30 dell'app li chiamano ancora. Costo:
    4 richieste autenticate a mywellness all'ora per centro (settimana e mese, corrente e precedente: 96 al giorno con un
    solo centro), con la sessione di un profilo già aperta per le prenotazioni; in produzione rispondono vuote
    (`leaderboard` in `people.db` ha 0 righe).
  - **Prove.** `scripts/mockui.py` sulla porta 8599 nel browser integrato, asset ricaricati senza cache: Persone senza
    card né elementi `#lb`/`#lbi`/`#lbinfo`/`#pperiod`/`#podium`, nessuna regola `.ibtn`/`.lbinfo` caricata, nessuna
    richiesta a `/people/leaderboard`, console senza errori. Con posizioni in classifica iniettate nelle risposte
    (`bestWeekPosition`, `leaderboard`): nessun 🏆 nelle schede e nella scheda del socio solo nome, prossime lezioni e
    lezioni passate. In inglese la frase introduttiva è tradotta. `node --check` di `app.js` e `i18n.js`, `go test ./...`
    verdi.
- **deleteUser: l'utente eliminato non resta più nei profili e nelle impostazioni** (per la 0.2.23, non pubblicato).
  Simone: «correggi deleteuser». Fino alla 0.2.22 eliminare un utente toglieva i suoi dispositivi e lo scollegava dal
  profilo (`userId`), ma lo lasciava in `ownerUserIds` dei profili privati e in `userSettings`.
  - **Cosa.** Nuovo `State.PruneUserRefs()` (`internal/model/users.go`): toglie gli id di utenti che non esistono più da
    `userId` dei profili, `ownerUserIds`, dispositivi (accesso e push) e `userSettings`. Un profilo privato che
    resterebbe senza proprietari passa all'utente del profilo o, se non c'è, agli amministratori: con la lista vuota
    diventerebbe «di famiglia» e le sue notifiche andrebbero a tutti i dispositivi. I profili di famiglia restano tali.
    `deleteUser` (`internal/server/server.go`) lo usa al posto dei suoi due cicli. `store.Open` lo lancia all'avvio e
    scrive (con una riga nel registro, solo id) solo se cambia qualcosa. `Item.createdBy` e `Closure.createdBy` (nome
    utente, solo storico) restano come sono.
  - **Produzione.** Letto in sola lettura `state.json` sul NAS: 4 utenti, 4 profili con `userId` e `ownerUserIds` tutti
    validi, dispositivi solo di utenti esistenti, `userSettings` vuoto. Alla 0.2.23 la pulizia all'avvio non cambierà
    niente e i proprietari riassegnati stamattina (Simone, Sofia, Daniela, Maria) restano come sono.
  - **Prove.** `TestDeleteUserCleansReferences` (`internal/server/users_test.go`: eliminare se stessi 400, utente
    normale 403, dispositivo dell'eliminato 401 e degli altri 200, cinque casi di profilo, impostazioni personali) e
    `TestStartupPrunesDeletedUsers` (`internal/store/prune_test.go`: stato con id orfani ripulito anche sul disco; stato
    già pulito non riscritto, byte per byte). `go vet` e `go test ./...` verdi.
- **0.2.22 in produzione su Unraid** (tag annotato `v0.2.22` su `3e30049`). Codice in `5e48166` e `148a042`, rilascio in
  `3e30049`; questa voce nel commit successivo. Il primo tentativo di push e tag, chiesto dalla sessione dell'app, è stato
  bloccato dal controllo dei permessi; pubblicato dopo il «Sì, pubblica» di Simone in questa sessione.
  - **CI.** Run di `main` `47789887729` e run del tag `47789891654` verdi; Trivy 0 vulnerabilità su amd64 e arm64
    (Alpine 3.24.4, binario Go). `0.2.22` = `latest` = `sha256:3b683262…`, revisione `3e30049`.
  - **Deploy.** Nessuna prenotazione in partenza prima del 12/12. Prima `state.json.bak-0.2.21-202612071029` (0600) e
    `my-wellness-gateway.xml.bak-0.2.21-202612071029`, poi nel template il tag `0.2.22` (il `diff` cambia solo
    `<Repository>`) e `update_container` lanciato da solo (exit 0).
  - **Verifica.** `healthy`, `/healthz` `v0.2.22` in LAN e dal dominio pubblico, «APNs attivo … production=true»,
    «Telegram attivo», «riepilogo di sicurezza attivo»; `no-new-privileges`, `CapDrop ALL` + CHOWN/SETUID/SETGID,
    256 MiB, `POSTURE_TOKEN` presente (valore mai stampato); `GET /api/sicurezza/riepilogo` `200`, `v0.2.22`, 92 «alto».
    Il dominio pubblico serve `app.js?v=v0.2.22` con il pulsante (i). Nel registro non c'è ancora la riga con i campi del
    profilo pubblico (nessun profilo riletto dalle 10:10).
  - **Pulizia.** Sul NAS tolti `state.json.bak-0.2.20-202612071010` e `my-wellness-gateway.xml.bak-20261207-posture`;
    `state.json.bak-owners-202612071004` resta apposta (unica copia con `admin`). Le immagini vecchie le ha tolte la
    pulizia Docker di un'altra sessione.
  - **Fuori dal repo.** Wiki (`44c8439`); kit (template di produzione `0.2.22`, stato dopo l'aggiornamento, template del
    repo, manuale rigenerato; voce in `WellnessBooking/changelog.md`); `WellnessGateway/README.md`; memoria, `RIPRESA.md`
    e copie; mirror sul NAS.
- **v0.2.22: in Persone il dettaglio dell'ultima lettura della classifica dietro (i).** Simone: «pubblica gateway e
  app» (via portato dalla sessione dell'app). Codice in `5e48166` e `148a042` (voci più sotto); in questo commit il
  rilascio: `templates/wellness-gateway.xml` (v0.2.22 nelle Changes), `wiki/Changelog.md` (v0.2.22), `wiki/Web-UI.md`
  (voce Persone). Il difetto di `deleteUser` resta da correggere: in questa versione non c'è.
- **Persone: la card della classifica torna, il dettaglio dell'ultima lettura sta dietro (i)** (non ancora rilasciata).
  Simone ha precisato la richiesta della voce qui sotto: «mettilo dietro la (i) icona». Annulla la rimozione del commit
  `5e48166` (file ripresi da `2b17971`, senza riscrivere la storia) e cambia solo la parte vuota della card.
  - **Cosa.** Con la classifica vuota la card mostra una riga breve: «Classifica vuota.», «Ultima lettura non riuscita.»
    o «Non ancora letta.». Il testo lungo di `lastRead` («Alle HH:MM mywellness ha risposto…», «Lettura delle … non
    riuscita: …», «Non ancora letta: …») compare solo toccando l'icona (i) accanto al titolo, in un riquadro sotto il
    titolo; un altro tocco lo richiude. L'icona è un `<button>` vero con `aria-expanded`/`aria-controls` (tocco su Safari
    iPhone e iPad, tastiera, niente passaggio del mouse) e c'è solo quando la classifica è vuota. Con dati: podio, tabella e
    selettore delle settimane come prima. Tolte di nuovo le traduzioni «Settimanale»/«Mensile», inutili dalla 0.2.21.
  - **File.** `internal/server/static/{app.js,app.css,i18n.js}`.
  - **Prove.** `gofmt`, `go vet`, `go test ./...` verdi, `node --check`. Mock (`scripts/mockui.py` su 8611, non
    modificato, cache svuotata, risposte della classifica iniettate nel browser): per i tre casi riga breve, icona
    visibile, riquadro chiuso; un clic lo apre col testo giusto (`aria-expanded=true`), un altro lo chiude; con una
    classifica di prova icona e riquadro nascosti, podio, tabella e settimane visibili. A 375 px con emulazione touch il
    tocco sull'icona apre il riquadro; niente scorrimento orizzontale, console senza errori.
- **Persone: tolta la card «Classifica MOVEs settimanale»** (non ancora rilasciata). Simone, con lo screenshot della card
  che diceva «Alle 10:14 mywellness ha risposto con una classifica vuota per questo centro…»: «toglilo.»
  - **Cosa.** Dalla pagina Persone spariscono titolo, podio, tabella, selettore delle settimane e messaggio di `lastRead`;
    la pagina non chiama più `/people/leaderboard`. Tolti `lbEmpty`, `loadLB` e le traduzioni usate solo lì (anche
    «Settimanale»/«Mensile», rimaste dalla 0.2.20). Il resto della pagina è invariato, compreso il testo introduttivo,
    che dice ancora che il gateway legge la classifica ogni ora (è vero).
  - **Restano.** `GET /people/leaderboard` e la lettura oraria, perché l'app 1.3.0 (29) la chiama ancora; nella scheda del
    socio la tabella «Classifica MOVEs» (compare solo se il socio ha posizioni salvate, oggi mai per Wellness Town) e i
    badge 🏆 settimana/mese nelle schede dei soci, che si basano sugli stessi dati.
  - **File.** `internal/server/static/app.js`, `internal/server/static/i18n.js`.
  - **Prove.** `gofmt`, `go vet`, `go test ./...` verdi, `node --check`. Mock (`scripts/mockui.py` su 8611, non
    modificato, cache del browser svuotata): Persone senza la card e senza richieste a `/people/leaderboard`, soci e
    conteggi caricati, scheda del socio che si apre, ricerca che chiama `/people/members?q=…`; 375 px senza scorrimento
    orizzontale; console senza errori.
- **0.2.21 in produzione su Unraid** (tag annotato `v0.2.21` su `7694665`). Codice in `cbdbc6b`, rilascio in `7694665`;
  questa voce nel commit successivo.
  - **CI.** Run di `main` `47786625087` e run del tag `47786628137` verdi; Trivy 0 vulnerabilità su amd64 e arm64
    (Alpine 3.24.4, binario Go). `0.2.21` = `latest` = `sha256:d72c35e9…`, revisione `7694665`.
  - **Deploy.** Nessuna prenotazione in partenza prima del 12/12. Prima `state.json.bak-0.2.20-202612071010` (0600) e
    `my-wellness-gateway.xml.bak-0.2.20-202612071010`, poi nel template di produzione il tag `0.2.21` (il `diff` col backup
    cambia solo `<Repository>`) e `update_container`. Il primo lancio, dentro `set -euo pipefail` con `| tail`, è uscito
    con 1 senza output e senza toccare il container (rimasto 0.2.20, sano); lanciato da solo ha aggiornato.
  - **Verifica.** `healthy`, `/healthz` `v0.2.21` in LAN e dal dominio pubblico, «APNs attivo … production=true»,
    «Telegram attivo», «riepilogo di sicurezza attivo», login mywellness riusciti per Simone e Sofia;
    `no-new-privileges`, `CapDrop ALL` + CHOWN/SETUID/SETGID, 256 MiB, `POSTURE_TOKEN` presente (valore mai stampato).
    `GET /api/sicurezza/riepilogo` col token del file: `200`, `versione` `v0.2.21`, punteggio 92 «alto» (16 ok, 3
    attenzione, 0 problemi). Il dominio pubblico serve `app.js?v=v0.2.21` con le sezioni richiudibili e la classifica
    settimanale.
  - **Pulizia.** Sul NAS tolti `state.json.bak-0.2.19-202612070835` e `my-wellness-gateway.xml.bak-0.2.18-202612061614`
    (ultimi due per file); restano stato `bak-0.2.20-…`, `bak-owners-…`, `pre-0.2.15` e template `bak-0.2.20-…`,
    `bak-20261207-posture`.
  - **Fuori dal repo.** Wiki (`a063565`: Changelog v0.2.21, Web UI con la voce Persone e le sezioni richiudibili); kit
    (template di produzione `0.2.21`, stato dopo l'aggiornamento senza `admin`, template del repo, manuale rigenerato;
    voce in `WellnessBooking/changelog.md`); `WellnessGateway/README.md`; memoria, `RIPRESA.md` e copie; mirror sul NAS.
- **v0.2.21: classifica solo settimanale, Impostazioni richiudibili, nomi dei campi del profilo pubblico nel
  registro.** Simone: «Sì, pubblica». Codice nel commit `cbdbc6b` (voce più sotto); in questo commit il rilascio:
  `templates/wellness-gateway.xml` (v0.2.21 nelle Changes), `wiki/Changelog.md` (v0.2.21), `wiki/Web-UI.md` (nuova voce
  **Persone**, sezioni richiudibili in Impostazioni). Il difetto di `deleteUser` (non toglie l'utente dagli
  `ownerUserIds`) resta da correggere: in questa versione non c'è.
- **Produzione: profili Simone e Sofia ai loro utenti, utente `admin` cancellato** (solo dati, nessuna nuova versione:
  resta la 0.2.20). Simone: «Simone va a sdimambro e Sofia va a sofdimambro (utente normale)», dopo aver approvato la
  cancellazione di `admin` e aver reso amministratore `sdimambro`.
  - **Perché a mano.** Dalla web UI l'opzione «privato» assegna il profilo a chi è collegato, quindi Sofia non si poteva
    dare a `sofdimambro` senza entrare come lei; e `deleteUser` non toglie l'utente dagli `ownerUserIds`.
  - **Cosa.** Nessuna prenotazione in partenza prima del 12/12. Container fermato, poi
    `state.json.bak-owners-202612071004` (600, nobody:users), poi con `jq`: profilo «Simone» `ownerUserIds` =
    `sdimambro`, profilo «Sofia» = `sofdimambro`, tolti l'utente `admin` e le sue 7 sessioni «Web UI» (nessuna con push;
    dispositivi 47 → 40). Prima di sostituire il file, controllo automatico: nessun riferimento rimasto all'id di `admin`,
    4 utenti, unico amministratore `sdimambro`, proprietari giusti. Poi permessi 600 nobody:users e `docker start`.
  - **Effetto.** Le push dei profili sono di nuovo per i loro utenti: «Simone» → iPhone e iPad di `sdimambro` (prima
    andavano solo ai dispositivi di `admin`, nessuno con APNs); «Sofia» → dispositivi di `sofdimambro` (oggi nessuno con
    push). Visibilità invariata: ognuno vede il suo profilo, `sdimambro` da admin li vede tutti.
  - **Verifica.** `healthy`, `/healthz` `v0.2.20` in LAN e dal dominio pubblico, «APNs attivo … production=true»,
    «Telegram attivo», «riepilogo di sicurezza attivo», `POSTURE_TOKEN` presente; `state.json` riletto dopo l'avvio con
    utenti e proprietari giusti.
  - **Pulizia.** Tolto `state.json.bak-0.2.18-202612061614` (ultimi due backup: `-0.2.19-…` e `-owners-…`; resta
    `state.json.pre-0.2.15`).
  - **Da fare alla prossima pubblicazione.** La copia dello stato nel kit ha ancora `admin` e i vecchi proprietari.
- **Persone e Impostazioni: una sola classifica, sezioni richiudibili** (non ancora rilasciata). Simone: «togli il
  selettore classifica settimana/mese tanto non serve. sezioni di "impostazioni" collassabili. introduci un selettore
  nelle persone chiamato "Nuovi iscritti" […]. elimina l'utente admin, ho reso sdimambro admin dell'app.»
  - **Classifica.** Niente più scelta settimana/mese: resta la settimanale («Classifica MOVEs settimanale», come la
    «Classifica settimanale» dell'app Technogym). Il selettore delle settimane salvate resta e compare solo se ce ne
    sono. Il messaggio della classifica vuota perde il prefisso «Classifica settimanale:», che ripeteva il titolo. Il
    gateway continua a salvare anche la mensile (API `?trend=month` invariata, la usa chi la chiede).
  - **Impostazioni richiudibili.** Aspetto e lingua, Livello di sicurezza (solo admin), Chiusure del centro, «Motore e
    regole di prenotazione», Stato: ognuna è un `<details>` nativo (Safari Mac, iPhone, iPad), con la freccia che ruota e
    il flex in uno span dentro `<summary>` (Safari non sempre lo applica a summary). A sezione chiusa si vedono il livello
    di sicurezza (chip «Medio · 88/100») e la versione. Partono chiuse; lo stato si ricorda in `localStorage`
    (`wg.folds`) con lettura e scrittura dentro try/catch: senza localStorage partono chiuse e si aprono lo stesso.
    `securityCard` e `closuresCard` scrivono nel corpo della sezione (il titolo sta nel sommario).
  - **«Nuovi iscritti»: non fatto.** I dati che mywellness dà sui soci non hanno una data d'iscrizione al centro: nei
    1228 soci di `people.db` i campi della lista partecipanti sono solo `addedFromExercise`, `extData` (vuoto),
    `hasParticipated`, `noShow`, `userId` (verificato oggi sul NAS, solo i nomi dei campi). `joinedOn` è l'ora in cui il
    socio si è iscritto alla *lezione*; `memberSince` c'è solo per i profili del gateway (login). Del profilo pubblico il
    gateway legge solo nome e cognome e non salva altro, quindi non si sa se abbia una data. Per saperlo senza leggere
    altri dati, il motore ora scrive una volta per avvio nel registro i **nomi** dei campi del profilo pubblico
    («profilo pubblico mywellness: campi …», mai i valori). Nessuna stima da altre fonti (prima comparsa nel gateway o
    in classifica) senza l'OK di Simone.
  - **Utente admin: non cancellato.** `sdimambro` è amministratore (verificato in `state.json` sul NAS), ma `admin` è
    l'unico proprietario (`ownerUserIds`) dei profili «Simone» e «Sofia» e ha 7 sessioni «Web UI» senza push (ultima
    9/10). Niente impostazioni personali, lezioni seguite o chiusure sue. `deleteUser` non toglie l'id dagli
    `ownerUserIds`, e `notify` manda le push solo ai dispositivi dei proprietari: oggi le notifiche di quei due profili
    vanno ai dispositivi di `admin`, che non ne ha con APNs, e non all'iPhone e all'iPad di `sdimambro`. Decide Simone
    a chi passano i due profili prima della cancellazione.
  - **File.** `internal/server/static/{app.js,app.css,i18n.js}`, `internal/engine/engine.go` (`pubKeysOnce`).
  - **Prove.** `gofmt`, `go vet`, `go test ./...` verdi; `node --check` su app.js e i18n.js. Mock (`scripts/mockui.py`
    su 8611, file non modificato): Impostazioni con tutte le sezioni chiuse, aperte, stato ricordato dopo il
    ricaricamento, e con `localStorage` che lancia errori (sezioni chiuse, apertura funzionante, nessun errore); Chiusure e
    Motore dentro le sezioni; Persone senza selettore settimana/mese con i tre messaggi (non letta, errore, vuota) e con
    una classifica di prova (podio, tabella, settimane); inglese («Weekly MOVEs leaderboard», «Engine and booking rules»);
    375 px senza scorrimento orizzontale; console senza errori.
- **0.2.20 in produzione su Unraid** (tag annotato `v0.2.20` su `2b69cfb`). Codice, template e documenti in `2b69cfb`;
  questa voce nel commit successivo.
  - **CI.** Run di `main` `47772528210` e run del tag `47773044264` verdi; Trivy 0 vulnerabilità su amd64 e arm64
    (Alpine 3.24.4, binario Go). `0.2.20` = `latest` = `sha256:f04bdb33…`, revisione `2b69cfb`.
  - **Deploy.** Prima `state.json.bak-0.2.19-202612070835` (0600) e `my-wellness-gateway.xml.bak-20261207-posture`, poi nel
    template di produzione tag `0.2.20` e `--env-file=/boot/config/secrets/posture-wellness.env` in coda agli Extra
    Parameters (il `diff` col backup cambia solo quelle due righe; nessuna variabile `POSTURE_TOKEN` nel template), e
    `update_container`. Esito: `healthy`, «APNs attivo … production=true», «Telegram attivo», «riepilogo di sicurezza
    attivo», `/healthz` `v0.2.20`; `no-new-privileges`, `CapDrop ALL` + CHOWN/SETUID/SETGID, 256 MiB; dentro il container
    `POSTURE_TOKEN` presente (64 caratteri, valore mai stampato).
  - **Prova finale da Unraid** con `Host: 192.168.0.100:8585` e il token letto dal file: `200`
    `{"app":"Wellness Gateway","versione":"v0.2.20","punteggio":92,"livello":"alto","ok":16,"attenzione":3,"problemi":0,…}`
    con `Content-Type: application/json` e `Cache-Control: no-store`; token `x` → 401, senza header → 401, il token su
    `/api/v1/security` → 401. Il token non compare nel log del container. Il punteggio della card non si è potuto leggere
    in produzione senza credenziali di amministratore: coincide per costruzione (stessa `posture.Evaluate` sugli stessi
    fatti, verificato dal test e dal confronto 97/97 nel container locale).
  - **Nota.** `versione` è `Version` com'è, quindi con la «v» (`v0.2.20`), come `/healthz` e la card; l'esempio del
    contratto scrive `0.2.20`.
  - **Pulizia.** Sul NAS tolti `state.json.bak-0.2.17-202612061321` e `my-wellness-gateway.xml.bak-0.2.17-202612061321`
    (ultimi due per file); resta `state.json.pre-0.2.15`.
  - **Fuori dal repo.** Wiki (`1ea3a50`: API Reference, Configuration, Security, Changelog v0.2.20); kit (template di
    produzione `0.2.20` con l'`--env-file`, stato dopo l'aggiornamento, template del repo, manuale rigenerato; voce in
    `WellnessBooking/changelog.md`); `WellnessGateway/README.md`.
- **v0.2.20: riepilogo del livello di sicurezza per Homepage** (`GET /api/sicurezza/riepilogo`). Simone: «fai una
  sezione che raccoglie le security posture di vari servizi (icloud control, unraid, wellness. ecc...) in basso per
  rendermi conto della situazione». Homepage legge ogni app con un token dedicato in sola lettura, mai con le credenziali
  di amministratore; il contratto comune è in RepoCasa `docs/sicurezza/riepilogo-homepage.md`.
  - **Cosa fa.** Con `Authorization: Bearer <POSTURE_TOKEN>` risponde `200` JSON `no-store` con
    `{app: "Wellness Gateway", versione, punteggio, livello, ok, attenzione, problemi, quando}`: stesso calcolo della
    card «Livello di sicurezza» (`posture.Evaluate(s.postureFacts(r), now)`, gli stessi fatti veri e la richiesta
    corrente), conteggi per stato (`rischio` → `problemi`), `quando` in UTC. Niente titoli, dettagli o rimedi.
    `POSTURE_TOKEN` vuoto o assente → 404 (l'endpoint non esiste, nessun interruttore a parte). Token assente o
    sbagliato → 401 con confronto a tempo costante sulle impronte SHA-256 (non rivela nemmeno la lunghezza) e l'errore
    conta nel blocco per indirizzo del login: 5 errori → 429 per 15 minuti, come per il login. Il token apre solo questo
    percorso (fuori da `/api/v1`, non è un token di dispositivo): `/api/v1/security` con lo stesso token resta 401.
  - **Controlli sul resto.** Il gateway non ha guardie sull'Host né CSRF: `Host: 192.168.0.100:8585` passa. La CSP
    riguarda solo le pagine; `securityHeaders` mette già `Cache-Control: no-store` su `/api/`. Il registro scrive solo
    metodo, percorso, codice e durata, mai gli header.
  - **Token.** Si legge dall'ambiente in `main.go` (con `TrimSpace`); in produzione arriva da
    `--env-file=/boot/config/secrets/posture-wellness.env` negli Extra Parameters del template di Unraid. Il template
    del repo (pubblico) **non** prende l'`--env-file`, che farebbe fallire l'avvio a chi non ha il file: ha invece la
    variabile `POSTURE_TOKEN` (avanzata, mascherata, vuota) con la nota di non usare insieme variabile e file, perché la
    variabile vuota passata da Unraid con `-e` vincerebbe sul file.
  - **Nella stessa versione** esce anche il commit `753edbf` del 6/12 (classifica MOVEs con l'esito dell'ultima
    lettura), che era solo in locale.
  - **File.** `internal/server/security.go` (gestore `securitySummary`), `internal/server/server.go` (campo
    `PostureToken`, rotta), `cmd/wellness-gateway/main.go`, nuovo `internal/server/riepilogo_test.go`,
    `templates/wellness-gateway.xml` (v0.2.20 nelle Changes, variabile `POSTURE_TOKEN`), `README.md`,
    `wiki/{API-Reference,Configuration,Security,Changelog}.md`.
  - **Prove.** `gofmt`, `go vet`, `go test ./...` verdi. Nuovi `TestSecuritySummary` (404 senza token; 401 con token
    sbagliato, senza header e senza «Bearer »; 200 con `Host: 192.168.0.100:8585`, `application/json`, `no-store`,
    esattamente gli 8 campi del contratto, numeri uguali a `posture.Evaluate` sugli stessi fatti, somma dei conteggi =
    numero dei controlli; il token su `/api/v1/security` → 401) e `TestSecuritySummaryLockout` (5 errori → 429 anche col
    token giusto dallo stesso indirizzo, 200 da un altro). Immagine costruita in locale con Docker Desktop
    (`VERSION=v0.2.20-local`) e avviata con le opzioni del template, un `--env-file` di prova nello scratchpad e
    `/config` vuota: `healthy`, log «riepilogo di sicurezza attivo» senza il token; 200 col JSON, 401 con token
    sbagliato e senza header, 401 col token su `/api/v1/security`. Dopo aver creato un amministratore di prova la card
    (`/api/v1/security`) dava 97 «alto» con 16 ok, 1 attenzione, 0 rischi e il riepilogo gli stessi numeri; senza
    `POSTURE_TOKEN` 404. Container, immagine, cartella e file di prova poi cancellati.

## 2026-12-06
- **Classifica MOVEs: la pagina Persone dice com'è andata l'ultima lettura** (non ancora rilasciata). Simone: «la
  classifica moves settimanali/mensili non cambia».
  - **Causa.** In produzione la tabella `leaderboard` di `people.db` è vuota: il servizio pubblico
    `leaderboards.mywellness.com` risponde `{"leaderboard":[]}` per Wellness Town (settimana e mese, correnti e
    precedenti, verificato anche oggi con `curl`), come già annotato nella v0.2.1. La «Classifica settimanale» dell'app
    Technogym viene da un altro servizio, ancora da identificare (non è documentato pubblicamente: servirebbe una cattura
    del traffico dell'app). La pagina però diceva «Nessuna classifica salvata ancora: il gateway la legge ogni ora» per
    entrambi i periodi, con un selettore del periodo vuoto («—»): sembrava rotta e non cambiava passando da settimanale a mensile.
  - **Correzione.** Il motore annota in memoria l'esito dell'ultima lettura per centro e periodo (`LeaderboardRead`:
    ora, righe ricevute, errore se nessuna lettura è riuscita, anche «nessuna sessione mywellness», prima taciuta);
    `GET /people/leaderboard` lo restituisce come `lastRead`. Quando non c'è niente di salvato la pagina scrive
    «Classifica settimanale/mensile» e cosa è successo: non ancora letta, letta alle HH:MM ma vuota (con la spiegazione
    del servizio pubblico) oppure lettura non riuscita con l'errore. Il selettore del periodo compare solo se ci sono periodi salvati.
  - **File.** `internal/engine/engine.go`, `internal/server/server.go`, `internal/server/static/{app.js,i18n.js}`
    (traduzioni nuove, tolta quella del vecchio messaggio), nuovo `internal/server/leaderboard_test.go`,
    `wiki/API-Reference.md` (campo `lastRead`).
  - **Prove.** `gofmt`, `go vet`, `go test ./...` verdi (nuovo `TestLeaderboardLastRead`: mai letta → `null`, vuota,
    errore, centro sconosciuto). Mock `scripts/mockui.py 8611` (non modificato) con `lastRead` iniettato nella scheda di
    prova: i tre messaggi, il passaggio settimanale ↔ mensile che cambia il testo, classifica con dati (podio, righe e
    selettore con i due periodi), 375 px senza scorrimento orizzontale, nessun errore in console.
  - **Livello di sicurezza** (stessa segnalazione: «manca ancora in impostazioni la security posture»): nessuna modifica.
    La card è riservata agli amministratori (API 403 per gli altri, come nell'app) e in produzione l'unico amministratore
    è l'utente `admin`; Simone entra come `sdimambro` o `dmanieri`. Come farla vedere lo decide Simone.
- **0.2.19 in produzione su Unraid** (tag annotato `v0.2.19` su `8062d51`). Codice in `a8844bf`, template e changelog in
  `8062d51`; questa voce nel commit successivo.
  - **Prova prima del push.** Immagine costruita in locale con Docker Desktop (`VERSION=v0.2.19-local`) e avviata con le
    opzioni del template (no-new-privileges, cap-drop ALL + CHOWN/SETUID/SETGID, 256 MiB, variabili del template senza
    segreti) e una cartella `/config` vuota nello scratchpad: `healthy`, `/healthz` giusto, CSP vera, `theme.js` servito
    con `?v=`, walkthrough con l'aspetto nuovo e nessun errore in console. Container, immagine e cartella poi cancellati.
  - **CI.** Run di `main` `47665093648` e run del tag `47665159411` verdi; Trivy 0 vulnerabilità su amd64 e arm64
    (Alpine 3.24.4, binario Go). `0.2.19` = `latest` = `sha256:69baf512…`.
  - **Deploy.** Prima `state.json.bak-0.2.18-202612061614` (0600) e `my-wellness-gateway.xml.bak-0.2.18-202612061614`,
    poi tag `0.2.19` nel template e `update_container`. Esito: `healthy`, «APNs attivo … production=true», «Telegram
    attivo», login mywellness riuscito, `/healthz` `v0.2.19` in LAN e dal dominio pubblico; `no-new-privileges`,
    `CapDrop ALL` + CHOWN/SETUID/SETGID, 256 MiB. Pagina di accesso pubblica controllata a 375 px: aspetto nuovo, nessuno
    scorrimento orizzontale, asset con `?v=v0.2.19` e `no-store`. Sul NAS tolti i `bak-0.2.16` di stato e template
    (ultimi due per file); resta `state.json.pre-0.2.15`.
  - **Nota.** Sul dominio pubblico la console mostra un errore CSP per uno script inline: è lo script `__CF$cv$params`
    che Cloudflare aggiunge in fondo alla pagina (rilevamento bot). In LAN la pagina ha solo i tre script del gateway.
    La CSP lo blocca da quando c'è, quindi c'era già con la 0.2.18; non tocca la web UI.
  - **Fuori dal repo.** Wiki (Changelog con la v0.2.19, Web-UI con l'aspetto nuovo); kit (template di produzione
    `0.2.19`, stato dopo l'aggiornamento, template del repo, manuale rigenerato; voce in `WellnessBooking/changelog.md`).
- **v0.2.19: template e changelog per il rilascio della nuova web UI.** Voce v0.2.19 nelle Changes del template e in
  `wiki/Changelog.md` (inglese); il codice è quello di `a8844bf`. Prima del push: immagine costruita in locale con
  Docker Desktop e avviata con le opzioni del template (vedi la voce del rilascio).
- **Web UI con l'aspetto dell'app Wellness Booking (build 28)** (commit `a8844bf`, rilasciata come v0.2.19).
  Simone voleva la web UI uguale all'app. Nessun cambio alle API né al motore; le funzioni restano le stesse.
  - **Intestazione.** Fascia con la sfumatura del colore dell'app e titolo grande della pagina, che scorre con la pagina;
    in alto resta una barra compatta colorata che, passato il titolo grande, mostra il titolo piccolo (come l'app con la
    fascia che scorre, in lavorazione nell'altra sessione). Fondo grigio raggruppato chiaro/scuro, schede con raggio 16.
  - **Schede delle lezioni.** Lezioni e Prenotazioni come le schede dell'app: immagine con il chip bianco dell'orario
    (figura al posto della foto se manca), nome in maiuscolo, riga di stato colorata, istruttore · sala, chip grigio della
    durata con l'orologio, pulsante a capsula **PRENOTA** («Prenota questa» diventa «Prenota»), «Ogni settimana» e 👥
    restano. Lezioni raggruppate per giorno in una griglia (1 colonna su iPhone, 2–3 su iPad e Mac).
  - **Chip di stato** con testo colorato su tinta al 16% e icona: prenotata verde, osservazione/lista d'attesa arancione,
    in corso blu, errore/scaduta/disdetta rosso, centro chiuso viola, in attesa grigio. Gli altri badge seguono lo stesso
    stile.
  - **Chiusure del centro** come gli avvisi del centro dell'app: riquadro data con la fascia del mese (viola per le
    chiusure, rosso per le festività) e il giorno grande, motivo, quando (con «tutto il giorno»), chip dell'origine e delle
    lezioni ferme; Elimina / Segna aperto nella riga dei chip. Il modulo «Aggiungi chiusura» è in una scheda.
  - **Colore app** (nuovo, Impostazioni → Aspetto e lingua): gli otto colori dell'app, compreso il **Nero** (intestazione
    quasi nera, testi e pulsanti verde acqua), salvato nel browser come tema e lingua.
  - **Safari.** `viewport-fit=cover` e `env(safe-area-inset-*)`; su iPhone e iPad verticale le sezioni sono una barra
    flottante in basso (su iPhone Registro passa nella barra in alto, Esci solo icona), da 1024 px pillole nella barra;
    campi a 16 px (niente zoom su iOS); finestre come fogli dal basso su iPhone; prefissi `-webkit-` dove servono
    (sticky, backdrop-filter, mask, appearance); tabelle larghe che scorrono dentro la scheda, nessuno scorrimento
    orizzontale a 375 px.
  - **Correzione.** Il tema scelto non si applicava all'apertura: lo script inline in `index.html` era bloccato dalla CSP
    (`default-src 'self'`). Ora tema e colore li applica `static/theme.js`, caricato in testa con `?v=<versione>`.
  - **File.** `internal/server/static/{index.html,app.css,app.js,i18n.js}`, nuovo `static/theme.js`,
    `internal/server/server.go` (versione nell'URL di `theme.js`), `wiki/Web-UI.md` (sezione Look, colore, chiusure).
    Traduzioni nuove in `i18n.js` prese dall'app (Prenota, Colore app, nomi dei colori, «tutto il giorno», lezioni ferme).
  - **Prove.** `go vet`, `gofmt`, `go test ./...` verdi; `node --check` sui tre script. Mock `scripts/mockui.py 8611` nel
    browser integrato a 375×812, 768×1024, 1024×768 e 1280×800, chiaro e scuro: tutte le pagine (accesso, walkthrough,
    Prenotazioni, Lezioni, Persone con finestra socio e partecipanti, Profili con finestra utente, Impostazioni con
    sicurezza, chiusure, regole, Registro); `scrollWidth` = larghezza della finestra ovunque. Provati accesso e uscita,
    PRENOTA, apertura partecipanti, aggiunta e rimozione di una chiusura, colore Nero, lingua tedesca (etichette che
    entrano a 375 e 1024 px). Lezioni prenotabili, utenti e registro iniettati solo nella scheda di prova (il mock non li
    ha; `mockui.py` non è cambiato perché lo usa l'altra sessione). Gateway vero con configurazione vuota nello
    scratchpad su 127.0.0.1:8612: con la CSP vera tema «Chiaro» e colore Viola si applicano all'apertura, nessun errore
    in console.
- **0.2.18 in produzione su Unraid** (tag annotato `v0.2.18` su `698c88f`). Codice nel commit `698c88f`; questa voce nel
  commit successivo.
  - **CI.** Run di `main` `47647963550`: test con Go 1.27 e le action nuove, build amd64 e arm64, Trivy pulito, nessun push.
    Run del tag `47648350006`: tutto verde anche nel percorso che le PR non provano, cioè login, pubblicazione multi-arch e
    `cache-from type=gha`. Trivy 0 vulnerabilità su amd64 e arm64 (Alpine 3.24.4). Nella pubblicazione tutti gli strati
    risultano `CACHED`, quindi sono gli stessi scansionati. `0.2.18` = `latest` = `sha256:a6ba37ff…`, revisione `698c88f`.
    Resta l'avviso Node 20 solo per setup-qemu e login.
  - **Deploy.** Prima del deploy `state.json.bak-0.2.17-202612061321` (0600) e `my-wellness-gateway.xml.bak-0.2.17-202612061321`.
    Poi tag `0.2.18` nel template e `update_container`. Esito: `healthy`, «APNs attivo … production=true», «Telegram
    attivo», `/healthz` `v0.2.18` in LAN e dal dominio pubblico; `no-new-privileges`, `CapDrop ALL` + CHOWN/SETUID/SETGID,
    256 MiB; `people.db` riaperto in WAL, nessun errore nel log. Sul NAS tolti i `bak-0.2.15` di stato e template (ultimi
    due per file); resta `state.json.pre-0.2.15`.
  - **PR.** Dopo il push su `main` Dependabot ha chiuso da solo le #2–#7 alle 12:14 UTC: «up-to-date now», per sqlite «no
    longer updatable». Non resta quindi nessuna versione da ignorare, come succederebbe chiudendole a mano. Ognuna ha
    ricevuto il commento con il commit e la release.
  - **Fuori dal repo.** Wiki (pagina Changelog con la v0.2.18); kit (template di produzione `0.2.18`, stato dopo
    l'aggiornamento, template del repo, manuale rigenerato; voce in `WellnessBooking/changelog.md`); RepoCasa
    `docs/sicurezza/sessioni/wellness.md` e `smart-home-pipeline.md` (`ca91148`).
- **v0.2.18: Go 1.27, driver SQLite 1.62.0 e action alla nuova major** (PR di Dependabot #2–#7 valutate e riportate a
  mano, mai unite). Nessun cambio al codice Go.
  - **#2 `golang` 1.26-alpine → 1.27-alpine** (stadio di build, oggi 1.27.4): presa. La 1.27.4 è la quarta correzione
    di una versione uscita ad agosto; la 1.26 resta supportata solo fino all'uscita della 1.28 (febbraio 2027), quindi
    il passaggio andava fatto comunque, e l'immagine cambia già per sqlite. `go.mod` resta `go 1.26.0`, così i default
    GODEBUG restano quelli della 1.26. Dalle note della 1.27 niente tocca il gateway in modo delicato. In HTTP/1
    `Response.Body` ora si svuota alla chiusura. Sono stati tolti GODEBUG TLS vecchi, che qui non si usano. gofmt corregge
    l'allineamento e vet controlla `%w` sui puntatori: con la 1.27 nessun file cambia e vet è pulito. Il job `test` passa a
    `go-version: "1.27"`, così prova lo stesso compilatore dell'immagine.
  - **#4 `modernc.org/sqlite` 1.60.1 → 1.62.0** (gruppo go-minor-patch): presa. Arrivano anche libc 1.80.1, quella
    fissata dal driver, x/sys 0.49.0, go-humanize 1.1.0 e go-strftime 1.1.0. Porta SQLite 3.54.1 (dalla 1.61.0). Le
    attese di lock (`busy_timeout`, `Commit`, `Rows`) ora si fermano quando finisce il context. La 1.61.0 ripianificava
    le istruzioni preparate a ogni esecuzione; la 1.61.1 lo ha corretto. Il gateway usa SQLite solo per `people.db` (WAL,
    `busy_timeout`, `foreign_keys`). `go get` + `go mod tidy` danno `go.mod` e `go.sum` identici alla PR.
  - **#3 checkout 4.4.0 → 7.0.1, #6 setup-go 5.6.0 → 7.1.0, #5 setup-buildx 3.12.0 → 4.4.1, #7 build-push 6.19.2 →
    7.4.0**: prese. Il cambio comune è Node 24 come runtime, ma i runner di GitHub forzano già Node 24 su queste action:
    la run `47636620319` di `main` dava «Node.js 20 is deprecated … forced to run on Node.js 24». Il resto non tocca il
    workflow:
    - checkout v6 salva le credenziali in un file a parte; v7 blocca il checkout delle PR da fork con
      `pull_request_target` o `workflow_run` (qui c'è solo `pull_request`);
    - setup-go v6 cambia la gestione della toolchain e la chiave della cache;
    - setup-buildx v4 toglie gli input `config`, `config-inline` e `install`, che qui non si usano;
    - build-push v7 toglie `DOCKER_BUILD_NO_SUMMARY` e `DOCKER_BUILD_EXPORT_RETENTION_DAYS`, che qui non si usano, e lascia
      gli input come prima (`load`, `platforms`, `cache-to`/`cache-from type=gha`, `no-cache`, `pull`).

    Ogni PR aveva già la CI verde: build amd64 e arm64 con `load: true` e `cache-to type=gha`, Trivy. Prese insieme alla
    release perché il percorso di pubblicazione (login, push multi-arch dalla cache gha) sulle PR non gira. Così la prima
    prova vera è la run del tag `v0.2.18`, seguita a mano, e non la ricostruzione della domenica. SHA verificate con
    `gh api`: tag leggeri, nessun tag annotato.
  - Restano a v3 setup-qemu e login, anche loro su Node 20 forzato a 24. Esistono la v4.4.0 e la v4.8.0, ma Dependabot
    non le ha ancora proposte.
  - **Prove** (Go 1.27.4 sul Mac): `gofmt -l` vuoto, `go vet` ok, `go test -race ./...` ok (8 pacchetti). Poi
    `docker build --no-cache --pull` arm64 e container con config vuota e le opzioni del template (`no-new-privileges`,
    `--cap-drop ALL` + CHOWN/SETUID/SETGID, `--memory=256m`). Esito: `healthy` in 8 s, `/healthz` con la versione,
    `/api/v1/closures` 401, Alpine 3.24.4 senza pacchetti indietro, `people.db` creato in WAL. `go version -m` sul
    binario dell'immagine dà `go1.27.4`, `modernc.org/sqlite v1.62.0` e `libc v1.80.1`.
  - **File**: `Dockerfile`, `.github/workflows/docker.yml`, `go.mod`, `go.sum`, `templates/wellness-gateway.xml`
    (Changes), `wiki/Changelog.md`, `changelog.md`.
- **0.2.17 in produzione su Unraid** (tag `v0.2.17` su `8751049`). Run del tag `47635928898`: test ok, amd64 e arm64
  scansionate, push di `0.2.17` e `latest` (digest `188ff977…`) tutto dalla cache delle build scansionate. Giro
  settimanale provato a mano (`workflow_dispatch`, run `47636210667`): test saltati, checkout di `v0.2.17`, build senza
  cache, Trivy pulito, push di `0.2.17`, `latest` e `0.2.17-r20261206` (digest `5a19bb43…`). Su Unraid prima
  `state.json.bak-0.2.16-202612061104` (0600) e `my-wellness-gateway.xml.bak-0.2.16-202612061104`, tag `0.2.17` nel
  template e `update_container`: healthy, «APNs attivo … production=true», «Telegram attivo», `/healthz` `v0.2.17` anche
  dal dominio pubblico, `no-new-privileges`, `CapDrop ALL`, 256 MiB, Alpine 3.24.4 con nessun pacchetto indietro; la
  lezione dell'8/12 resta `closed`. Attivati gli avvisi di Dependabot del repo (`PUT /vulnerability-alerts` → 204,
  0 avvisi). Wiki: pagina Changelog con la v0.2.17. Template `templates/wellness-gateway.xml`: voce v0.2.17 in «Changes»
  (copiato anche nel kit con il template di produzione e lo stato del 6/12 dopo l'aggiornamento).
- **v0.2.17: solo immagine e CI** (nessun cambio al codice Go). Serve perché la ricostruzione settimanale riparte
  dall'ultimo tag: con la 0.2.16 rifarebbe un Dockerfile senza `apk upgrade`. README («Images are built…»), wiki
  Operations (aggiornamento con tag numerico al posto del vecchio «the template pins `:latest`», nuova sezione «Images and
  CI») e Security, copiate anche nel clone della wiki.
  Prove della pipeline su GitHub: run `47635570912` su `main` (`8639bfc`) → test ok, build amd64 e arm64 senza cache,
  Trivy pulito su entrambe, nessun push; PR di prova #1 con base `alpine:3.18.0` senza `apk upgrade` → Trivy ferma il
  job (amd64: 9 vulnerabilità, 6 HIGH e 3 CRITICAL), login e pubblicazione saltati; PR chiusa senza unire e ramo
  cancellato. Dependabot ha aperto subito le PR #2–#7: `golang` 1.27-alpine, `modernc.org/sqlite` 1.62.0 (gruppo
  go-minor-patch), checkout 7.0.1, setup-go 7.1.0, setup-buildx 4.4.1, build-push 7.4.0 (le action a una nuova major:
  da valutare, mai unite così).
- **Pipeline come negli altri container** (piano dell'audit `RepoCasa/docs/sicurezza/sessioni/wellness.md`, passo 4,
  approvato da Simone con «ok parti»; schema comune della sessione «Smart Home», già usato da Raccoglitore il 5/12).
  - **Trivy prima del push** (`.github/workflows/docker.yml`): l'immagine si costruisce in locale per amd64 e per arm64,
    senza cache, e passa da Trivy (immagine ufficiale `aquasec/trivy:0.76.2` fissata per digest, non `trivy-action`)
    con `--severity HIGH,CRITICAL --ignore-unfixed`: se trova qualcosa il job fallisce e non si pubblica niente. La
    pubblicazione multi-arch rifà la build dalla cache delle due build scansionate.
  - **Tag**: `vX.Y.Z` → `X.Y.Z` e `latest`; **domenica alle 04:00 UTC** (e a mano con «Run workflow») ricostruzione
    dell'ultimo tag senza cache → `X.Y.Z`, `latest` e `X.Y.Z-rAAAAMMGG` per tornare indietro; `main` e PR solo build
    e scansione. Prima `latest` seguiva `main` e c'erano anche `X.Y` e `sha-…`: non si pubblicano più (Unraid usa il tag
    numerico).
  - **Action fissate per SHA** (checkout v4.4.0, setup-go v5.6.0, setup-qemu v3.7.0, setup-buildx v3.12.0,
    build-push v6.19.2, login v3.7.0); `packages: write` solo nel job dell'immagine.
  - **Dependabot** (`.github/dependabot.yml`): gomod, docker e github-actions il sabato, patch e minor raggruppate,
    `cooldown` di 14 giorni. Le PR non si uniscono: si riportano a mano come Simone.
  - **Dockerfile**: `apk upgrade --no-cache` prima di `apk add`, perché con la base fissata per digest la ricostruzione
    settimanale altrimenti non prenderebbe le correzioni dei pacchetti della base.
  - Prova in locale (Docker 29, arm64): build `--no-cache --pull`, container con config vuota e le opzioni del template
    (`no-new-privileges`, `--cap-drop ALL` + CHOWN/SETUID/SETGID, `--memory=256m`) → `healthy`, `/healthz` con la
    versione, `/api/v1/closures` 401, `apk version -l '<'` vuoto (nessun pacchetto indietro). YAML controllato con Ruby.
- **0.2.16 in produzione su Unraid** (commit `ea6b4cc`, tag `v0.2.16`, CI test + immagine ok). Prima
  `state.json.bak-0.2.15-202612061014` (0600) e `my-wellness-gateway.xml.bak-0.2.15-202612061014`; tag `0.2.16` nel
  template utente e `update_container`. Healthy, «APNs attivo», «Telegram attivo», `/healthz` pubblico `v0.2.16`.
  Alle 10:15:08 la Group Reformer dell'8/12 (in osservazione, 17.393 controlli) è diventata `closed` con
  `holiday-2026-12-08` e «Centro chiuso: Immacolata Concezione»; 30 secondi dopo i controlli erano fermi a 17.393. Le
  altre lezioni seguite (10, 14, 15, 17, 19/12) restano in attesa: nessuna cade in una festività.
- **v0.2.16: chiusure del centro, niente prenotazioni quando il centro è chiuso** (richieste «in gateway devi integrare le
  chiusure del centro in modo che non provi a prenotare quando il centro è chiuso», «le chiusure le deve prendere dal
  sito wellness di technogym» → scelta «Elenco ora, poi API», e «metti le festività nazionali italiane come chiusura del
  centro in modo che non prenota»).
  - **Perché**: il calendario pubblico mywellness elenca le lezioni anche nei giorni di chiusura (53 lezioni l'8/12, tutte
    «prenotabili»): in produzione il gateway osservava una Group Reformer dell'8/12 con 17.144 controlli e avrebbe potuto
    prenotare una lezione che non si fa, consumando la quota settimanale Reformer.
  - **Modello** (`internal/model/model.go`, nuovo `holidays.go`): `Closure` (giorno o intervallo, fascia oraria
    facoltativa, nota, centro, origine manual/holiday/technogym), `State.Closures` e `State.HolidayOpen`, stato
    `closed` (non terminale), `Item.ClosureID`. Festività nazionali calcolate (Pasqua con l'algoritmo di Meeus):
    1/1, 6/1, Pasqua e Pasquetta, 25/4, 1/5, 2/6, 15/8, 1/11, 8/12, 25/12, 26/12; niente patroni.
    `EffectiveClosures` = chiusure inserite + festività da ieri a 400 giorni, tranne quelle segnate aperte.
  - **Motore** (`internal/engine/engine.go`): a ogni giro, prima di tutto, una lezione seguita futura non prenotata in
    un giorno chiuso diventa `closed` (log, notifica non prioritaria «Centro chiuso»), niente tentativi né osservazione;
    torna `pending` se la chiusura viene tolta; passata la lezione diventa `expired` in silenzio col motivo. Le
    prenotate non si toccano. Anche `attempt` e `AddItem` controllano la chiusura.
  - **API** (`internal/server/closures.go`): `GET /closures` (tutti; con `affected` e `openHolidays`), `POST /closures`
    e `DELETE /closures/{id}` (amministratori, anche dall'app; su `holiday-…` segna aperta la festività, POST con la sola
    data la richiude). `closure: {id, note}` su lezioni e prenotazioni.
  - **Web UI**: scheda «Chiusure del centro» in Impostazioni (elenco, Elimina / Segna aperto / Richiudi, modulo per
    aggiungere; festività oltre 60 giorni in un elenco richiudibile), badge «Centro chiuso» in Lezioni e Prenotazioni,
    traduzioni in 4 lingue. `scripts/mockui.py` con chiusure finte e le rotte nuove.
  - **Difetto trovato nella prova in Docker e corretto**: lo store salva una struttura `persisted` con i campi elencati
    a mano, quindi le chiusure non finivano su disco. Mancava anche `userSettings`: **dalla 0.1.17 le impostazioni
    personali si perdevano a ogni riavvio** (in produzione `state.json` e i backup ne hanno 0). Aggiunti i tre campi e
    `internal/store/persist_test.go` (ogni campo di `model.State` deve essere in `persisted`; giro di andata e ritorno),
    che fallisce sul codice di prima e passa ora.
  - Prove: `go test -race ./...`, `go vet`, `gofmt`; test nuovi in model (copertura, festività, Pasqua 2026/2027), engine
    (ferma e riparte, festività, scaduta dopo la lezione), server (API con festività aperta e richiusa), store. Web UI
    nel browser con mockui (aggiungi, duplicato festività 409, segna aperto, richiudi, elimina, badge, inglese). Docker
    locale su config vuota, senza profili veri: API (201/409/400/401), chiusure, festività aperte e impostazioni
    personali presenti dopo `docker restart`, CSP invariata, `app.js` nuovo servito.
- **0.2.15 in produzione su Unraid** (commit `3507cf3`, tag `v0.2.15`, CI ok). Prima `state.json.bak-0.2.14-202612060932`
  e copia del template; tag `0.2.15` e `update_container`. All'avvio la conversione ha scritto `state.json.pre-0.2.15`
  e lo stato nuovo: 0 campi `token` in chiaro (erano 45: 41 dispositivi e 4 sessioni), 41 `tokenHash`, 4 `tokenEnc`, 4
  password `v2:`. Healthy, «APNs attivo», «Telegram attivo», `/healthz` `v0.2.15`. Le righe «Group Reformer: Failed»
  dopo il riavvio c'erano già prima (742 nel backup della 0.2.13: lezione in osservazione con 16.950 tentativi).
- **v0.2.15: credenziali più protette a riposo (audit M4)** (stesso piano approvato: «M4, la parte utile»).
  - **Token dei dispositivi**: in `state.json` resta solo lo SHA-256 (`tokenHash`); il Bearer si cerca per impronta con
    confronto a tempo costante. Migrazione automatica all'avvio: i dispositivi restano collegati.
  - **Sessioni mywellness** cifrate (`tokenEnc`, AAD `mwtoken:<id>`); se non si decifrano si rifà il login.
  - **Password mywellness con AAD** `profile:<id>` (formato `v2:`): copiate su un altro profilo non si decifrano più. Le
    vecchie si ricifrano all'avvio; se una non si decifra (chiave sbagliata) resta com'è, per non perderla.
  - **Copia automatica** `state.json.pre-0.2.15` (0600) prima della conversione, scritta una volta sola.
  - **Cambio password = dispositivi scollegati**: `POST /me/password` tiene solo il dispositivo in uso;
    `POST /users/{id}/password` e `PUT /users/{id}` con la password scollegano i dispositivi di quell'utente (tranne
    quello dell'amministratore, se è il suo). Le risposte dicono quanti (`revoked`).
  - **`WG_SECRET_KEY=hex:<64 esadecimali>`**: chiave vera usata così com'è (per esempio il contenuto di `secret.key`),
    così la chiave si sposta nel template senza reinserire le password; un valore senza `hex:` resta una frase
    (SHA-256, come prima).
  - **Indicatore**: «Token dei dispositivi» e «Sessioni mywellness» leggono il file vero; nuova riga «Password mywellness
    legate al proprio profilo»; la riga della chiave distingue frase, `hex:` e `secret.key` rimasto in `/config`.
  - **Tornare alla 0.2.14** dopo la conversione: rimettere `state.json.pre-0.2.15` (la 0.2.14 non legge impronte,
    sessioni cifrate e password `v2:`).
  - Prove: nuovi test (`internal/store/migrate_test.go`: stato 0.2.14 convertito senza perdite, copia identica
    all'originale, seconda apertura uguale, AAD che rifiuta un altro profilo, chiave `hex:` che decifra le password
    di `secret.key`, `hex:` non valida rifiutata; revoca da `/me/password`, `/users/{id}/password` e `PUT /users`;
    righe della chiave nell'indicatore); `go test ./...`, `go vet`, `gofmt`. **Copia dello stato vero** (backup del
    kit e `secret.key`, cartella temporanea, motore spento, stampati solo conteggi): 4 password su 4 identiche dopo la
    conversione, 41 dispositivi su 41 ritrovati per impronta con utente, selfOnly e token APNs, 5 utenti e 54 lezioni,
    0 segreti in chiaro sul disco; copia temporanea cancellata. In Docker: 0.2.14 con un dispositivo web e uno app,
    poi 0.2.15 sugli stessi dati → tutti e due 200, nessun token in chiaro, `state.json.pre-0.2.15`, indicatore 97/100
    (resta la chiave in `secret.key`), cambio password → app 401 e web 200; poi avvio con `WG_SECRET_KEY=hex:…` e
    `secret.key` tolto: parte e risponde.
- **0.2.14 in produzione su Unraid** (commit `3d989ed`, tag `v0.2.14`, CI test + immagine ok). Prima: copia
  `state.json.bak-0.2.13-202612060919` in appdata e del template (`my-wellness-gateway.xml.bak-0.2.13-202612060919`).
  Template utente: tag `0.2.14`, Extra Parameters senza `--health-cmd curl` e con no-new-privileges, cap-drop ALL +
  CHOWN/SETUID/SETGID, `--memory=256m` (il gateway usa ~55 MiB), voce `TRUSTED_PROXIES`; poi `update_container`.
  Verifiche: healthy col nuovo healthcheck, log «APNs attivo» e «Telegram attivo», `docker inspect` con le opzioni,
  `people.db*` passati da 644 a 600 all'avvio, `/healthz` pubblico `v0.2.14`, header di sicurezza presenti,
  `/api/v1/security` senza token → 401. cloudflared raggiunge il gateway da `172.17.0.1` (connessione vista con `ss`
  nel namespace del container), dentro le reti fidate; dalla LAN la regola DNAT di Docker conserva l'indirizzo vero,
  quindi un CF-Connecting-IP falso viene ignorato. Due login con corpo non valido (400, nessun errore contato), uno
  via cloudflared e uno dalla LAN con header falso, per riempire i fatti del proxy dell'indicatore.
- **v0.2.14: sicurezza (audit del 5/12) e indicatore «Livello di sicurezza»** (richiesta «ok parti e nelle impostazioni
  metti un indicatore di security posture come hai fatto per icloud controll», sul piano di
  `RepoCasa/docs/sicurezza/sessioni/wellness.md`).
  - **Base**: `alpine:3.20` (fuori supporto da aprile 2026, CVE HIGH di musl) → `alpine:3.24` fissata per digest
    (supportata fino al 1/6/2028; la 3.25 era uscita da due giorni). Niente più curl nell'immagine: l'HEALTHCHECK è
    `wellness-gateway healthcheck` (GET /healthz in 4 s). CI su Go 1.26 come `go.mod` (`docker.yml`).
  - **M1, blocco del login**: `CF-Connecting-IP`/`X-Forwarded-For`/`X-Real-IP` contano solo se la connessione arriva da
    `TRUSTED_PROXIES` (nuova variabile, predefinita `127.0.0.0/8,::1/128,172.16.0.0/12`: loopback e reti Docker, dove
    gira cloudflared). Prima dalla LAN bastava cambiare l'header per tentativi illimitati. Nuovo blocco anche per nome
    utente (10 errori in 15 minuti, da qualunque indirizzo); mappe dei tentativi con tetto (10.000) e finestra di 15
    minuti. `proxiedIP` è la regola senza effetti collaterali, provata anche dall'indicatore.
  - **M2, soci**: `Members`, `Stats`, `Member` e `ClassParticipants` filtrano sempre per i centri visibili; con nessun
    centro restituiscono 0 righe (prima: tutti i soci di tutti i centri). `peopleMember` non apre più un socio di un
    altro centro; partecipanti di una lezione solo del centro del profilo. Corretto anche `Stats`, che contava le
    presenze con `c.1=1`. `people.db` (e -wal, -shm) a 600.
  - **M3, Telegram**: gli errori di invio non contengono più l'URL `…/bot<token>/…` (log e risposta del pulsante di prova).
  - **Altro**: timeout HTTP completi (lettura 30 s, scrittura 120 s, inattività 120 s); `url.PathEscape` sul classID di
    RemoveFromWaitingList; registro senza profilo e `status` limitati a ciò che l'utente vede; la chiave APNs viene
    portata a 600 all'avvio se era leggibile da altri; i due `onclick` inline bloccati dalla CSP (link «Profili» della
    pagina senza profili, «Chiudi» dell'errore nella scheda socio) sostituiti con gestori JS.
  - **Livello di sicurezza** (`internal/posture`, `internal/server/security.go`, `GET /api/v1/security`, solo
    amministratori, anche dall'app): punteggio 0–100 pesato come iCloud Control (alto da 90, medio da 65, un rischio di
    peso 3 porta a basso), aree Gateway, Container e App iPhone, dettaglio e rimedio per ogni controllo. I fatti sono
    veri: prova della regola del proxy con un indirizzo LAN, prova del blocco per nome utente, header di una richiesta
    vera, ricerca dei soci senza centri, prova della redazione col token vero, chiave (env o file), token in chiaro in
    `state.json` riletto dal disco, permessi dei file, `/proc/self/status` (NoNewPrivs, CapBnd), limite di memoria del
    cgroup, `/etc/alpine-release` contro la tabella di fine supporto, dispositivi non visti da 60 giorni, build
    dell'app dallo User-Agent (`appBuild` del dispositivo; build 27 = Keychain e Siri più sicuri). Scheda nelle
    Impostazioni della web UI (tradotta nelle 5 lingue), risposta d'esempio nel mock.
  - **Template Unraid**: Extra Parameters senza `--health-cmd curl` (con l'immagine nuova sarebbe fallito) e con
    `--security-opt no-new-privileges:true --cap-drop ALL --cap-add CHOWN --cap-add SETUID --cap-add SETGID
    --memory=256m`; nuova voce `TRUSTED_PROXIES`. Stesse opzioni in `docker-compose.yml`.
  - Prove: `go test ./...` (nuovi test: proxy fidati, blocco per indirizzo e per nome con PBKDF2 vero, tetto delle
    mappe, isolamento dei soci, redazione del token con un errore di rete vero, build dallo User-Agent, endpoint
    solo admin, punteggi e parser dell'indicatore) anche con `-race`; `go vet`, `gofmt`. Immagine costruita in Docker
    sul Mac e avviata due volte: senza opzioni (88/100 «medio», 5 da migliorare) e con le opzioni del template
    (93/100 «alto»: restano chiave in `secret.key` e token in chiaro, cioè la 0.2.15); healthy col nuovo healthcheck,
    Alpine 3.24.4, CapBnd `c1`, NoNewPrivs 1, memoria 256 MiB, permessi di `people.db-wal` corretti all'avvio su dati
    esistenti, chiave APNs 644 → 600. Scheda provata nel browser sul gateway in Docker (italiano e inglese, chiaro e
    scuro, larghezza telefono, dettaglio di una riga, «Ricalcola»), link «Profili» della pagina senza profili.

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
