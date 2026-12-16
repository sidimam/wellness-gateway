# Changelog

## v0.2.29 (2026-12-16)
No change to the booking engine.
- **Web UI sessions expire after 12 hours without use.** Until now a web session never expired on the gateway: the browser forgot the token when the tab closed, but the token stayed valid until someone pressed *Esci* (35 web tokens had piled up, 12 unused for more than 60 days). Now a web token unused for 12 hours is rejected (401) and removed; an hourly cleanup removes the expired ones, all the old ones at the first start. The web UI's automatic refreshes carry `X-WG-Auto: 1` after 2 minutes without input and do not extend the session, so a tab left open expires too; the next click shows *Sessione scaduta: entra di nuovo.* The iPhone, iPad and Watch app are not affected. Devices carry a new `web` flag (`GET /me`).
- **Fix: Pocket ID web sessions** lost the admin view after every container restart (a v0.1.12 migration marked every device not named exactly *Web UI* as an app device). They are web sessions again.
- **Security page**: new check *Sessioni della web UI*.

## v0.2.28 (2026-12-16)
No change to the booking engine or the API.
- **Web UI status bell easier to see**: larger icon (21 px), a white outline with a thin shadow, and darker green and orange fills, so it reads on the light bar background of every app colour (it was hard to see on the light teal). The Wellness Booking app (build 40) draws the same icon.

## v0.2.27 (2026-12-16)
No change to the booking engine or the API.
- **Web UI status bell**: the button keeps the background of the other bar buttons and only the icon changes colour — green when there are no warnings or errors (it was blue), orange with warnings, red with errors — filled, with an outline in the bar text colour so it reads on every app colour. The Wellness Booking app (build 39) uses the same green.

## v0.2.26 (2026-12-16)
- **Vacations and suspended subscriptions**: per-profile periods (one day or a range, `vacation` or `suspension`, optional note) on which the gateway makes no booking attempts for that profile. Tracked classes on those days become `closed` with `closureKind` and the message *In vacanza: note* or *Abbonamento sospeso*, and go back to `pending` when the period is removed; no push, a log line only. Classes already booked inside the period are not cancelled: the API lists them (`booked`) and the web UI and the app (build 38) offer *Disdici*. New routes `GET/POST /absences`, `PUT/DELETE /absences/{id}`; every user manages the periods of the profiles they see (a period shared with hidden profiles is split on change). Classes carry `closure.kind`. Web UI: *Impostazioni → Vacanze e sospensioni*. See [API Reference](API-Reference) and [Web UI](Web-UI).

## v0.2.25 (2026-12-12)
- **Pocket ID sign-in** (optional): OpenID Connect with Pocket ID (or any OIDC provider), standard library only. With `OIDC_ISSUER`, `OIDC_CLIENT_ID` and `OIDC_CLIENT_SECRET` set, the password login is refused from the internet (public hostname, Cloudflare headers or a public client address → 403) and the login page there shows only *Accedi con Pocket ID*; at home and over the VPN username and password keep working. Users link their account once (*Impostazioni → Pocket ID*, or *Altro → Pocket ID* in the app from build 35) and are matched only by `sub`. New routes `/auth/oidc/start`, `/auth/oidc/callback`, `POST /auth/oidc/exchange`, `POST /me/oidc/link`, `DELETE /me/oidc`, `DELETE /users/{id}/oidc`; `/setup` and `/me` say whether Pocket ID is on and linked. See [Configuration](Configuration), [API Reference](API-Reference) and [Security](Security).
- **Closed room**: when a watched class and every other upcoming class in the same room that day are *not available*, the class is paused until the next day at the opening time instead of being retried every few seconds (`pausedUntil` on the item, *Riprova* clears it). On 12 Dec a closed room had produced 8,283 failed attempts in one day.
- **Trainers**: `GET /profiles/{id}/staff` lists the club's trainers with a public profile (name, https picture, cached 12 h); classes carry `staffId`. Used by the trainer filter with photos of the Wellness Booking app (build 35).

## v0.2.24 (2026-12-07)
No change to the booking engine.
- **MOVEs leaderboard no longer read**: the people collector stops calling the mywellness leaderboard service every hour (it always answered an empty list for this club). `GET /people/leaderboard` stays for app builds up to 30, with the saved entries (empty) and `lastRead: null`; `leaderboard: []` stays in the member card.
- **New `GET /api/v1/log/summary[?since]`**: worst level (`info`/`warn`/`error`), counts and newest warning or error among the log lines the caller can see, at most 24 h back.
- **Web UI**: a status bell before *Registro* in the top bar — blue, orange or red with the count; tapping it opens the Registro filtered on that level, and opening the Registro turns it blue. In *Persone* the note on where the data comes from now opens from an **(i)** button.

## v0.2.23 (2026-12-07)
No change to the API replies or to the booking engine.
- **Deleting a user** (`DELETE /users/{id}`) now also removes them from the owners of private profiles (`ownerUserIds`), from the devices (login and push) and from personal settings. Up to 0.2.22 the id stayed in `ownerUserIds` and `userSettings`. A private profile that would be left without owners goes to the profile's own user or, if it has none, to the administrators: an empty list would turn it into a family profile whose notifications go to every device.
- **Clean-up at startup**: when it loads the state the gateway removes references to users that no longer exist and writes the state only if something changed (one log line, ids only).
- **Web UI, People**: the MOVEs leaderboard is gone (the card, the positions in the member card and the 🏆 badges); mywellness always returned it empty for this club. `GET /people/leaderboard`, the hourly read and the leaderboard fields of `/people/members` stay, because app builds up to 30 still read them.

## v0.2.22 (2026-12-07)
Web UI only; no change to the API or the booking engine.
- **People**: when the weekly MOVEs leaderboard is empty the card shows one short line (*Classifica vuota.*, *Ultima lettura non riuscita.* or *Non ancora letta.*). The full explanation of the last hourly read (`lastRead`) opens in a box under the title from an **(i)** button next to it, and closes with a second tap. It is a real button (`aria-expanded`), so it works with touch in Safari on iPhone and iPad and from the keyboard. With data the card shows podium, table and saved weeks as before.

## v0.2.21 (2026-12-07)
Web UI and one log line; no change to the API or the booking engine.
- **People**: only the weekly MOVEs leaderboard (*Classifica MOVEs settimanale*, like the Technogym app); the week/month selector is gone. The gateway still stores the monthly one and `GET /people/leaderboard?trend=month` still works.
- **Settings**: every section (Aspetto e lingua, Livello di sicurezza, Chiusure del centro, Motore e regole di prenotazione, Stato) folds open and closed (native `<details>`, works in Safari on Mac, iPhone and iPad). Sections start closed; the security level chip and the version stay visible in the closed headers. The browser remembers which are open (`localStorage` key `wg.folds`); without storage they simply start closed.
- **Public profile fields**: once per start the engine logs the *names* of the fields of the mywellness public profile (never the values), to find out whether it carries a club join date for a possible *Nuovi iscritti* list. The participant lists have none.

## v0.2.20 (2026-12-07)
- **Security level summary for Homepage**: `GET /api/sicurezza/riepilogo` with `Authorization: Bearer <POSTURE_TOKEN>` returns only the numbers of the security level (`app, versione, punteggio, livello, ok, attenzione, problemi, quando`), computed exactly like Settings → Livello di sicurezza. Read-only token from the environment (`POSTURE_TOKEN`, on Unraid via `--env-file`); empty → 404, wrong → 401 counted in the per-address login lockout. See [API Reference](API-Reference) and [Security](Security).
- **People**: the leaderboard card says what happened at the last hourly read (not read yet, read but empty, or the error) instead of an empty period selector; `GET /people/leaderboard` returns `lastRead`. mywellness's public leaderboard service still answers an empty list for Wellness Town.

## v0.2.19 (2026-12-06)
Web UI only: it now looks like the Wellness Booking iOS app (build 28). No change to the API or the booking engine.
- **Header**: a gradient in the app colour with the large page title scrolls with the page; a slim coloured bar stays at the top and shows the small title once the large one has scrolled away. Grouped grey background in light and dark mode, rounded cards (radius 16).
- **Class cards** like the app: image with a white time chip, bold uppercase name, coloured status line, instructor · room, grey duration chip, filled **PRENOTA** capsule. Classes are grouped by day in a grid (one column on iPhone, two or three on iPad and Mac).
- **State chips**: coloured text on a 16% tint with an icon (booked green, watching or waiting list orange, bursting blue, failed/expired/cancelled red, club closed purple, pending grey).
- **Club closures** as date tiles (purple month band for closures, red for holidays), with the source and the number of stopped classes; Delete / Mark open in the chip row.
- **App colour** in Settings → Appearance and language: the eight colours of the app, Nero included, saved in the browser like theme and language.
- **Safari**: `viewport-fit=cover` and safe-area insets, a floating tab bar at the bottom below 1024 px, 16 px inputs (no zoom on iOS), dialogs as bottom sheets on iPhone, no horizontal scrolling at 375 px.
- **Fix**: the saved theme was never applied when the page opened, because the Content-Security-Policy blocked the inline script. Theme and colour are now set by `/ui/theme.js`.

## v0.2.18 (2026-12-06)
Image and CI only, no change to the gateway code (Dependabot pull requests #2–#7, ported by hand).
- **Go 1.27** (1.27.4) builds the binary; the CI tests run on Go 1.27 too. `go.mod` stays at `go 1.26.0`, so the GODEBUG defaults do not change.
- **SQLite driver `modernc.org/sqlite` 1.62.0** (SQLite 3.54.1, `modernc.org/libc` 1.80.1). It is used only for `people.db`. Waits for a lock now stop when the request's context ends.
- **GitHub Actions on their Node 24 major versions**: checkout 7.0.1, setup-go 7.1.0, setup-buildx 4.4.1, build-push 7.4.0, still pinned by SHA. The runners already forced them onto Node 24. None of the removed inputs was used.

## v0.2.17 (2026-12-06)
Image and CI only, no change to the gateway code.
- **Trivy before every push**: images are built without cache for `linux/amd64` and `linux/arm64` and published only if Trivy finds no fixable HIGH/CRITICAL vulnerability. Pull requests and `main` are built and scanned, never pushed.
- **Weekly rebuild** of the latest tag every Sunday at 04:00 UTC (or by hand): republishes `X.Y.Z` and `latest` and adds `X.Y.Z-rYYYYMMDD` to roll back. `apk upgrade` in the Dockerfile makes it pick up package fixes on the pinned Alpine base.
- Actions pinned by SHA, Dependabot for Go modules, Docker base and actions. `latest` now follows release tags instead of `main`; `X.Y` and `sha-…` tags are no longer published.
- The iOS app 1.3.0 (build 28) shows closures in its new *Club* tab and the `closed` state in purple.

## v0.2.16 (2026-12-06)
Club closures: no booking attempts when the club is closed.
- **Italian national holidays are closures automatically** (1/1, 6/1, Easter and Easter Monday, 25/4, 1/5, 2/6, 15/8, 1/11, 8/12, 25/12, 26/12). If the club opens on a holiday, *Segna aperto* in Settings.
- **Closures in Settings** (*Chiusure del centro*, administrators; everyone can see them): one day or a range, optionally a time window, with a reason. API `GET/POST /closures`, `DELETE /closures/{id}` — see [API Reference](API-Reference).
- **New item state `closed`**: a tracked class on a closure day stops (no checks, no booking, no waiting list) with the message "Centro chiuso: <reason>" and a normal notification. It goes back to *pending* if the closure is removed, and becomes *expired* quietly once the class has passed. Bookings already made are not touched. Classes and bookings carry `closure: {id, note}`.
- Why: the public schedule lists classes on closed days as bookable, so the gateway kept watching a Group Reformer on 8 December (17,000+ checks) and could have booked a class that would not take place, using up the weekly Reformer quota.
- **Fix: personal settings survive restarts.** Since v0.1.17 `userSettings` was kept only in memory and lost at every container restart or update; now it is saved in `state.json` (as are closures). A new test fails if a state field is not saved.
- Older iOS app builds show a `closed` item as an error with the "Centro chiuso: …" message; the next build shows it properly.

## v0.2.15 (2026-12-06)
Credentials at rest (audit M4).
- **Device tokens stored as SHA-256** (`tokenHash`), looked up in constant time; converted automatically at start-up, devices stay signed in.
- **mywellness sessions encrypted** (`tokenEnc`); **passwords bound to their profile** with AES-GCM additional data (`v2:` format), so a ciphertext moved to another profile no longer decrypts. Old values are re-encrypted at start-up; one that cannot be decrypted is left untouched.
- **Automatic copy `state.json.pre-0.2.15`** (0600) before the one-time conversion. To go back to 0.2.14, restore that file.
- **Changing a password signs out the other devices** of that user (`POST /me/password` keeps the current one; admin `POST /users/{id}/password` and `PUT /users/{id}` with a password sign out the user's devices). Responses report `revoked`.
- **`WG_SECRET_KEY=hex:<64 hex>`** uses the raw 32-byte key, e.g. the content of `secret.key`: move it to the template, restart, then delete `secret.key`.
- Security level: tokens and sessions read from the file on disk, new row for passwords bound to their profile, key row aware of `hex:` and of a leftover `secret.key`.

## v0.2.14 (2026-12-06)
Security fixes from the 5/12 audit and a **security level** in Settings.
- **Base image**: `alpine:3.20` (end of life since April 2026, musl HIGH CVE) → `alpine:3.24` pinned by digest (supported until 1 June 2028). No curl in the image: the `HEALTHCHECK` runs `wellness-gateway healthcheck`. CI on Go 1.26.
- **Login lockout can no longer be bypassed from the LAN**: proxy headers (`CF-Connecting-IP`, `X-Forwarded-For`, `X-Real-IP`) count only when the connection comes from `TRUSTED_PROXIES` (default `127.0.0.0/8,::1/128,172.16.0.0/12`, loopback and Docker networks where cloudflared runs). New lockout per username too (10 failures in 15 minutes from any address); bounded failure maps.
- **Members isolated per club**: member lists, stats, member cards and class participants are always filtered by the clubs of the profiles you can see; no visible club → no members (before: everyone). Stats attendance count fixed. `people.db` is 0600.
- **Telegram token kept out of errors** (log and the admin's test button).
- Full HTTP timeouts (read 30 s, write 120 s, idle 120 s); `classID` escaped in RemoveFromWaitingList; general log lines and status counts limited to what the user can see; APNs key set to 0600 at start-up; two inline `onclick` handlers blocked by the CSP replaced.
- **Security level** (`GET /api/v1/security`, Settings card for administrators): score 0–100, areas Gateway / Container / iPhone app, details and remedies — see [Security](Security).
- **Unraid template**: Extra Parameters without the curl health command (it would fail on the new image) and with `--security-opt no-new-privileges:true --cap-drop ALL --cap-add CHOWN --cap-add SETUID --cap-add SETGID --memory=256m`; new `TRUSTED_PROXIES` entry.

## Unreleased (2026-11-30, no new image, commit 2ff7e78)
- Docs: README and Installation point to the iOS app's **Headers** page (since app build 26) for the Cloudflare Access service token.
- **Mock API aligned with the iOS app**: `scripts/mockui.py` now returns every field the app decodes. Three responses were incomplete (`tracked` of a class, `priorityNotifications` in `/settings`, `facilityId`/`trend` in `/people/leaderboard`), so the app in the simulator showed "Non è stato possibile leggere i dati perché non sono presenti" (Swift's error for a missing field). The real gateway was not affected; the container is unchanged (v0.2.13).
- New test: a class without recorded participants returns `"participants": []`, never `null`.

## v0.2.13 (2026-11-05)
- **Telegram messages start with `WELLNESS:`** so the sender is clear in the family chat, where Home Assistant, Unraid, Proxmox, Uptime Kuma and iCloud Dashboard also write. Change it with `TELEGRAM_PREFIX` (empty = no prefix). Nothing else changes.

## v0.2.12 (2026-11-02)
- **Reformer opens at 07:00**: on 2/11 the 05:01 attempt and the watching got HTTP 400 every 15 s until 07:00, and the booking went through at 07:00:08. The Wellness Town Reformer rule is now a single attempt at **07:00** (lead 300 ms, 120 s burst: it covers 07:00:00–07:02), without the 05:01 time.
- **No attempts before the reported opening while watching**: when mywellness reports a future `bookingOpensOn`, watching no longer tries to book (places look free but booking answers HTTP 400) and shows "Prenotazioni aperte dalle …". The rule attempts are unchanged.
- **Telegram**: the "sessione mywellness scaduta: nuovo login" lines are no longer sent (they matched the "class missed" filter); filter moved to `telegramText` with tests.

## v0.2.11 (2026-10-31)
- **Fix (web UI, Lezioni)**: the page stopped with "Cannot access 'ended' before initialization" (variable used before its definition in 0.2.10), so classes, participants and member photos could not be opened from it. Ended classes no longer show the free places badge.
- `scripts/mockui.py`: local mock of the API (fake data, no mywellness, no bookings) to regression-test the web UI in a browser and the iOS app in the simulator (Debug launch argument `-mockGateway http://localhost:8599`).

## v0.2.10 (2026-10-31)
- **Two first attempts per rule** (`alsoAt`, web column "Anche alle"): Reformer now tries at **05:01 and 07:01** of the opening day. On 31/10 mywellness reported the Reformer opening at 07:00 but the gateway booked at 05:00:59, so the reported opening is now an extra attempt instead of replacing the rule time. Wellness Town rules migrated: one Reformer rule 3 days before, 05:01 + 07:01, max 3, max 2 per week.
- **Telegram** on the home bot (`TELEGRAM_TOKEN`, `TELEGRAM_CHAT_ID`): booking, free spot, waiting list, class missed, second attempt, weekly limit and errors, always with the **user's name**; daily summary at 21:00 (`TELEGRAM_SUMMARY_HOUR`) with service status, bookings of the day, tomorrow's attempts and watched classes; admin button to send it now.
- **Today's classes stay visible until midnight** (Prenotazioni and Lezioni), ended ones greyed with "conclusa".
- **Participants everywhere**: clicking a class in Lezioni opens its participants; in a member card the classes are split into "Iscritto alle prossime lezioni" and "Lezioni passate", each opening the class participants, from which you open another member and so on (cyclic navigation with "← Indietro").

## v0.2.9 (2026-10-29)
- Web UI: members appear as **first and last name** with the **nickname on the line below**; member photos can be **enlarged** (click the photo in the lists or in the member card; click or Esc to close).
- Faster name backfill for members already in `people.db`: up to 400 per 15-minute round (was 120), timeout 20 s + 0.2 s per member.

## v0.2.8 (2026-10-29)
- **Members' first and last name**: the gateway reads them from the member's mywellness **public profile** (`POST services.mywellness.com/Core/User/{id}/PublicProfile`, with the session of a profile of the same club), the same name the Technogym app shows when you tap a participant. Read for every public member of the participant lists it reads, and in blocks of 120 per 15-minute round for members already in `people.db`; refreshed every 7 days.
- **Privacy**: private profiles never get a name; when a member turns the profile private the name is erased at the next participant read (or name refresh). The public profile also returns weight, age, gender and maximum heart rate: these are **not read or stored**.
- `people.db`: `members` gains `first_name`, `last_name`, `name_checked` (added automatically). API: `firstName`/`lastName` in member objects; `GET /people/members?q=` also searches first and last name.
- Web UI and iOS app (build 23): name and surname in participant lists, classmates and member card (nickname below); search by name.

## v0.2.7 (2026-10-29)
- **Past classes hidden**: `GET /items` returns only classes that have not ended yet (`?past=1` for the history). Past items stay in the state because recurrences start from the oldest recurring item.
- **Fix (duplicates after the club regenerates its calendar)**: the same class and time can get a new identifier on mywellness; the tracked item stayed on the old one (e.g. "Lezione non più in calendario", watched for nothing) while the recurrence attached a second item for the new one. Now a future item whose class disappeared is moved to the class with the same name and start time, or dropped if an item for it already exists; recurrences never attach a class whose name and time are already tracked.

## v0.2.6 (2026-10-29)
- **Never before the club's opening**: with "follow the club's opening time", if mywellness reports an opening later than the rule's time on that day, the gateway fires one minute after the reported opening (e.g. rule 05:01 but the club opens at 07:00 → 07:01). The rule time still wins when it is later than the reported opening.

## v0.2.5 (2026-10-29)
- **Rules with a validity date** (`validFrom`, YYYY-MM-DD): a rule applies to openings from that day on; for the same class name the rule with the most recent date already reached wins. The opening time is taken from the rule valid on the **opening day** (not the class day). Used for the Wellness Town change of 1 November 2026: Reformer still opens 3 days before but at **07:00** instead of 05:00 (gateway rule 07:01 from 2026-11-01, 05:01 until 31 October).
- **Weekly limit per rule** (`maxPerWeek`): at most N bookings of that kind of class in the same week (Monday–Sunday of the class, Europe/Rome), counting bookings made in the Technogym app or website too. Reformer: 2 per week. A class blocked by the weekly limit is retried only when one of the week is cancelled, without the fast 2 s watching pace.
- `GET /profiles` → `limits[]` gains `perWeek` and `thisWeek`, and lists each rule name once (the rule valid today).
- Web UI: "Valida dal" and "Max a settimana" columns in the rules table; fixed the class preview overwriting the "Max prenotazioni" cell while typing. iOS app build 21 keeps and edits the new fields.

## v0.2.4 (2026-10-22)
- Web UI: a non-admin user can change **their own gateway password** from their card (new field *Current gateway password*; `POST /api/v1/me/password`, which already existed for the app). Until now the web UI only showed "use the app or ask an administrator", and the mywellness password was the only one that could be changed there. The mywellness password is untouched.

## v0.2.3 (2026-10-12)
- **People for everyone**: the collector now reads the participants of **all** classes of the club for today and tomorrow (one profile per club, ≤ 1 read per class every 3 hours, 2 s apart), besides the tracked/booked classes of the next 7 days. Users without bookings (and administrators without their own mywellness profile) see the club's people and leaderboard too.

## v0.2.2 (2026-10-12)
- **Fix (web UI behind Cloudflare)**: `app.js`, `i18n.js` and `app.css` are now served with `Cache-Control: no-store` and referenced with `?v=<version>` from `index.html`. Cloudflare was caching the old `app.js` for 4 hours, so after an update the page (new) ran with the old script: the new "Persone" page and the 👥 button did not work until the cache expired.

## v0.2.1 (2026-10-12)
- Leaderboard reads use the official widget's date formats (ISO-week Monday `yyyymmdd`, month `yyyymm`) and also read the previous week/month. Note: for Wellness Town the public leaderboard API answers an empty list even when authenticated; the "Classifica Settimanale" of the mobile app comes from an endpoint not present in the web widget, still to be identified.

## v0.2.0 (2026-10-12)
- **People** (new, separate from the booking engine): the gateway keeps a **SQLite** database (`/config/people.db`, pure-Go driver, no cgo) with the **public** member data mywellness exposes — nickname, picture, "private profile" flag — plus attendance and the club's **MOVEs leaderboard**. A low-frequency collector reads the participants of the classes you track or booked (every 15 minutes it checks; at most one read per class every 3 hours, plus one in the 40 minutes before the start) and the weekly/monthly leaderboard hourly. Reads are authenticated but rare and do not touch the booking timing.
- API: `GET /profiles/{id}/classes/{classId}/{date}/participants` (live read + history: seen count, classes attended, best leaderboard positions), `GET /people/members[?facility&q]`, `GET /people/members/{id}` (attendance history, leaderboard rows), `GET /people/leaderboard?facility&trend=week|month[&period]`, `GET /people/stats`. Visibility follows the caller's profiles (club).
- Web UI: new **Persone** page (podium + leaderboard with past periods, classmates with search, member card); a 👥 button on every class in Lezioni opens the live participant list. iOS app 1.2.0 (build 20): Participants section in the class sheet, "Persone del centro" in Altro.
- Privacy: only data the Technogym app already shows to every member; private profiles stay anonymous; no personal data of third parties beyond that is collected.

## v0.1.19 (2026-10-10)
- **Readable profile card**: `GET /profiles` returns `card`, the mywellness identity normalized (`fullName, nickName, email, gender, birthDate YYYY-MM-DD, culture, measurementSystem, memberSince RFC 3339, timeZoneWindowsId, userId, extra`), so clients can format dates, language, units and time zone in the user's language. The web user dialog shows the card (name, nickname, email, gender, date of birth with age, language, units, member since, time zone) with the user ID and other technical fields in a collapsible "Dati tecnici"; the iOS app (build 19) shows the same layout.

## v0.1.18 (2026-10-09)
- **Removing a tracked class now cancels it on mywellness too**: `DELETE /items/{id}` unbooks a booked class and leaves the waiting list for a waiting-list class before removing it; with `?rule=1` the whole recurrence is stopped and every future booked/waiting class of the series is cancelled. The response reports `removed`, `unbooked`, `leftWaitingList` and `errors`; a class whose cancellation fails (e.g. past the cancellation deadline) stays in the list with the error. Web UI and iOS app (build 18) confirm before removing and show the outcome. Before, "Rimuovi" only dropped the gateway entry and the booking stayed on Technogym.

## v0.1.17 (2026-10-08)
- **Per-user scheduler settings**: every gateway user, administrator or not, has their own settings (opening rules with per-rule quota, lead, burst, watching cadence, days ahead, priority notifications). They apply to the classes of that user's profiles. The administrator's old global settings become the **defaults** for users who have not customised anything. `GET/PUT /settings` now read/write the caller's own settings (`custom` tells whether they differ from the defaults), `DELETE /settings` goes back to the defaults, `?scope=default` (admin) edits the defaults. Web UI: Impostazioni editable by everyone, with a scope selector for the administrator; iOS: Scheduler e osservazione editable by everyone, with "Torna alle predefinite".

## v0.1.16 (2026-10-08)
- **Several Technogym clubs per mywellness account**: a profile is "one account at one club"; `POST /profiles` with `copyFromProfileId` adds another club for the same account, copying credentials, owner and visibility (no password needed). The web user dialog lists every club of the account (label, limit, counters, re-login, remove) with "+ Add club"; the iOS app shows a club switcher at the top of Classes and Bookings and a Clubs section in the profile page.
- `GET /profiles` also returns `identity` on profiles created as additional clubs.

## v0.1.15 (2026-10-08)
- **Watching ("Osservazione") is now aggressive and account-safe**: free places are read from the **public** schedule (no token, one request per club and day shared by every profile and class) every `pollSeconds` (default **15 s**, minimum 5) and every `nearPollSeconds` (default **3 s**, minimum 2) in the last `nearHours` hours (default 4). An authenticated read every 60 s still updates participation and waiting-list position. A place is taken when `availablePlaces > 0`, `numberOfParticipants < maxParticipants` or the user's `bookingUserStatus` is `CanBook`; the booking is retried up to 3 times 0.7 s apart. Existing settings at the old default (60 s) are migrated to 15 s. Background: on 8 October a Reformer place freed, mywellness notified the waiting list, and the 30 s polling lost the race.
- **Fix (false cancellations)**: when a schedule read would turn a booked class into "cancelled", the session is verified first (`GetLoginStatus`) and re-read after a new login if the token had expired. This stops the hourly "disdetta rilevata"/"già prenotata" flapping.
- **Profile identity**: the whole mywellness `userContext` (minus tokens/passwords) is stored at login and returned as `identity` in `GET /profiles`, for the profile page of the iOS app.
- Watching network errors are logged (at most every 10 minutes per class); `waitingListCounter` shown in the class status.

## v0.1.14 (2026-10-07)
- **Fix (limits)**: classes covered by a rule with its own `maxBookings` (e.g. Reformer 3) now have a **separate quota**: they are no longer counted in the profile-wide limit (default 5) and are checked only against their own rule. Before, a profile with 5 active bookings including Reformer classes could not book anything else, and vice versa; this blocked the Reformer booking of 5 October at the Wellness Town club. `activeBookings` in `GET /profiles` now excludes classes with their own quota; `limits` keeps the per-rule counters.

## v0.1.13 (2026-10-04)
- **Fix**: mywellness session tokens expire after about an hour and the schedule API then answers as an anonymous user (no `isParticipant`), so active bookings dropped to 0 and limits/cancellation detection were wrong. The gateway now verifies the session with `GetLoginStatus` (at most every 5 minutes) before authenticated reads, books, cancellations and waiting-list operations, and logs in again automatically when the token is invalid.

## v0.1.12 (2026-10-04)
- User isolation: devices that log in with `selfOnly: true` (the iOS app) see only the signed-in person's profile, items, bookings and log, even for administrators; user management is web-only. Existing app devices are migrated. Regular users are isolated on the web too; administrators keep the family view in the web UI.

## v0.1.11 (2026-10-04)
- Human-like traffic: watching every 60 s by default (minimum 15), 30 s in the 4 hours before the class, ±15% jitter; one schedule request per profile and day shared by all tracked classes of that day (10 s cache); browser User-Agent. Existing settings below 30 s are migrated to 60 s.

## v0.1.10 (2026-10-04)
- Booking time always comes from the matching rule (hour:minute); "follow the club" now decides only the opening day. Fixes rules set to 05:01 still showing 05:00.
- Per-rule active-bookings limit (`maxBookings` on a rule, e.g. Reformer 3) in addition to the per-profile limit; `GET /profiles` returns `limits` counters.

## v0.1.9 (2026-10-03)
- Opening rules: a named rule always decides the booking time (even with "follow the club" on); the club's reported opening time applies only to classes covered by `*`.

## v0.1.8 (2026-10-03)
- Local-only administrators (no mywellness account) can be created; the mywellness account is required only for regular users.

## v0.1.7 (2026-10-03)
- Profiles created before 0.1.6 reload their mywellness identity (name, picture) automatically at the first refresh.

## v0.1.6 (2026-10-03)
- Visibility: non-admin users see only their own profile (and profiles explicitly shared with them); administrators see every profile and can switch between them in the app and the web UI.
- Profile identity from mywellness (`firstName`, `lastName`, `nickName`, `email`, `pictureUrl`, `thumbUrl`) stored at login and exposed in `GET /profiles`; avatars in the web UI.

## v0.1.5 (2026-10-03)
- Recurrences attach only occurrences on or after the chosen class.
- Users: per-user dialog (gateway access, role, mywellness account with link/re-login/unlink/remove, assign an orphan account); role changes and deletion allowed for any admin as long as one admin remains; deleting a user keeps their mywellness account as orphan.

## v0.1.4 (2026-10-03)
- Leave the mywellness waiting list from the gateway (`POST /profiles/{id}/leave-waiting-list` `{classId, partitionDate, removeItem}` → item becomes `cancelled`); Unbook result codes handled (`TooLate` = less than 2 hours before, `BookingNotAvailable`); outline eye icon on password fields.

## v0.1.3 (2026-10-03)
- Web UI: "Utenti e account mywellness" merges users and profiles: adding a user requires their mywellness email/password and creates the person's profile; every profile has *Modifica* (label, mywellness password, max bookings, visibility, owner user); link an account to an existing user.

## v0.1.2 (2026-10-03)
- Theme and language selectors moved into Settings; eye toggle on password fields.
- Edit existing users (`PUT /users/{id}`: username, displayName, isAdmin, password) and link a mywellness account to an existing user from the users table; `GET /users` returns `profileId`/`profileLabel`; hint on the Profiles page when the signed-in person has no own profile.

## v0.1.1 (2026-10-03)
- Web UI: theme (system/light/dark) and language (it/en/es/fr/de) selectors in the header; automatic refresh (20 s, and on tab focus) of bookings, classes and log.
- Gateway users can own their mywellness profile (`userId`): created with the user (setup / add user with optional mywellness credentials) or linked with `mine: true`; `GET /me` returns `myProfileId` and clients default to it.
- Web UI: profile selector in every section, "Ultime attività" card on the bookings page, log filters (profile, level), opening-rules table with matched-classes preview and explicit add/delete, stale-view fix.

## v0.1.0 (2026-10-03)
- First release: multi-profile engine (scheduler at opening time, waiting list, continuous watching of freed spots, weekly recurrences, per-club booking limit), external cancellation sync, APNs Time Sensitive push, web UI with walkthrough, REST API for the Wellness Booking iOS app, Unraid template, GHCR multi-arch image.
