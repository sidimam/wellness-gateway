<p align="center"><img src="assets/icon.png" width="96" alt=""></p>

# wellness-gateway

**Always-on booking engine for Technogym mywellness classes**, built to run as a small container on an Unraid NAS (or any Docker host). It keeps several mywellness accounts (the whole family), books each class the instant booking opens, joins the waiting list when a class is full and keeps **watching** it to grab a freed spot immediately, 24/7. It detects cancellations made in the official app or website, enforces the club's active-bookings limit and sends **Time Sensitive push notifications** to the companion iOS app, [Wellness Booking](https://github.com/sidimam/wellness-booking).

Why a server? iOS never runs an app at an exact time in the background, and the mywellness waiting list only *notifies* when a spot frees up: somebody still has to click "book" first. The gateway is that somebody, every few seconds, for everyone in the house.

## Features

- **Multi-profile**: one entry per mywellness account (email + password, encrypted at rest with AES-256-GCM). The gateway logs in, keeps the session token and renews it when it expires. Profiles are visible to the whole family or to one gateway user only.
- **Scheduler**: books at the opening time reported by the club for each class (`bookingOpensOn`), with a configurable lead (ms) and a burst of retries after opening. Per-class **opening rules** (text contained in the class name → days before + time, `*` for everything else) are used when the club reports nothing or when you turn "follow the club" off.
- **Watching**: when a class is full the gateway joins the waiting list and polls the schedule every N seconds (tighter in the last useful hours before the 2-hour cancellation deadline). As soon as `availablePlaces > 0` it calls `Book`.
- **Recurrences**: "every Tuesday at 17:30" rules attach new occurrences as they appear in the schedule.
- **Club closures** (since v0.2.16): on closure days the gateway makes no booking attempts. Italian national holidays are closed automatically (Easter included; mark a holiday open if the club opens), other closures are added in Settings (one day or a range, optionally a time window, with a reason). Tracked classes on those days become *closed* and resume by themselves if the closure is removed.
- **Vacations and suspended subscriptions** (since v0.2.26): each person marks the days they are away or their subscription is paused (one day or a range, *vacation* or *subscription suspended*, an optional note), from the web UI (*Impostazioni → Vacanze e sospensioni*) or from the app (*Altro → Vacanze e sospensioni*). On those days the gateway makes no booking attempts for that profile; tracked classes show *In vacanza* or *Abbonamento sospeso* and resume when the period is removed. Classes already booked inside the period are **not** cancelled automatically: they are listed with a *Disdici* button.
- **Closed room** (since v0.2.25): when a watched class is *not available* for you and so is every other upcoming class in the same room that day (the room is closed, for example), the gateway stops trying and pauses that class until the next day at the opening time, with a line in the log, instead of retrying every few seconds. *Riprova* lifts the pause.
- **Trainers** (since v0.2.25): `GET /api/v1/profiles/{id}/staff` lists the club's trainers that have a public profile (name and picture, cached 12 h), used by the app's *Trainer* filter.
- **People**: participants of your classes (nickname, picture, how often seen) and classmates, stored in a SQLite database on the NAS; shown in the web UI and in the app. The club MOVEs leaderboard is no longer read since v0.2.24 (mywellness always returned it empty for this club); `GET /people/leaderboard` stays, empty, for older app builds.
- **Several clubs** per mywellness account (one profile per club, same credentials).
- **Watching**: free places read from the public schedule every 15 s and every 3 s in the last 4 hours (configurable), booked immediately with quick retries; account-safe because the reads are anonymous.
- **Limits**: default 5 active bookings per profile (club rule), counting bookings made directly on mywellness too; rules with their own maximum (e.g. Reformer 3) are a separate quota that does not count in the 5.
- **Two-way sync**: bookings made in the official app/website show up (and can be cancelled from here); a class cancelled there is marked *cancelled* and is **not** rebooked.
- **Push**: APNs HTTP/2 with JWT (ES256), `interruption-level: time-sensitive`, no third-party libraries.
- **Web UI** with a first-run walkthrough (admin → profiles → push → connect the app), bookings, schedule with class pictures, profiles, users, settings and activity log.
- **Users and devices**: local accounts with PBKDF2-SHA256 passwords, per-device bearer tokens, login rate limiting, admin role.
- **Pocket ID sign-in** (since v0.2.25, optional): OpenID Connect with any provider, built and tested with [Pocket ID](https://pocket-id.org) (passkeys). Once configured, from the internet (public hostname or Cloudflare) users sign in **only** with Pocket ID; username and password keep working at home and over the VPN. Every user links their Pocket ID account once, from the web UI at home (*Impostazioni → Pocket ID*) or from the app (*Altro → Pocket ID*).
- Standard library only, single static binary, ~10 MB image, runs as `nobody:users` (99:100).

## Install on Unraid

1. Docker → Add Container → *Template repositories* → add `https://github.com/sidimam/wellness-gateway` → choose **wellness-gateway**.
2. Keep port `8585` and appdata `/mnt/user/appdata/wellness-gateway`. Set **Public URL** to the address the iPhone will use (e.g. `https://booking.example.com`).
3. For push notifications copy your APNs key to `/mnt/user/appdata/wellness-gateway/AuthKey_APNS.p8` and fill **APNs key id** (team id and bundle id are pre-filled for the Wellness Booking app).
4. Apply, open the Web UI (`http://<nas>:8585`) and follow the walkthrough.

With Docker Compose see [docker-compose.yml](docker-compose.yml).

### Remote access (Cloudflare Tunnel)

Add a public hostname to your tunnel → service `HTTP`, URL `http://<nas-lan-ip>:8585`. Keep `TRUST_PROXY=true`. Optionally protect it with Cloudflare Access: allow by e-mail for the browser and add a *Service Auth* policy with a service token; the Wellness Booking app can send the token's `CF-Access-Client-Id`/`CF-Access-Client-Secret` headers (Altro → Header, or the *Collega al gateway* form).

### Sign-in with Pocket ID (OIDC)

1. In Pocket ID create a client: confidential, **PKCE on**, callback URLs `https://<public-host>/auth/oidc/callback` and `http://<nas-lan-ip>:8585/auth/oidc/callback`; restrict it to your family group if you like.
2. Set `PUBLIC_URL` (it must be the public address), `OIDC_ISSUER` (e.g. `https://id.example.com`) and `OIDC_CLIENT_ID`; put `OIDC_CLIENT_SECRET=…` in a 600 file loaded with `--env-file=/boot/config/secrets/wellness-gateway-oidc.env` in *Extra Parameters*.
3. Each user signs in at home with their password and links Pocket ID once (*Impostazioni → Pocket ID → Collega*). From then on the login page on the public address shows only *Accedi con Pocket ID*.

Without the three `OIDC_*` values nothing changes: username and password work everywhere.

## Security level

Settings in the web UI (administrators) show a **security level** from 0 to 100, like iCloud Control: weighted checks on the real state of the gateway (login lockout and trusted proxies tested on the running code, headers, member isolation, Telegram token redaction, encryption key, tokens at rest, file permissions), of the container (non-root, supported Alpine base, no-new-privileges, capabilities, memory limit) and of the connected iPhones (unused devices, app build). Each row opens its details and what to do. Recommended Unraid *Extra Parameters*: `--security-opt no-new-privileges:true --cap-drop ALL --cap-add CHOWN --cap-add SETUID --cap-add SETGID --memory=256m`.

**Read-only summary for dashboards** (since v0.2.20): with `POSTURE_TOKEN` set, `GET /api/sicurezza/riepilogo` with `Authorization: Bearer <POSTURE_TOKEN>` returns only the numbers of the same computation — `{"app":"Wellness Gateway","versione":"0.2.20","punteggio":97,"livello":"alto","ok":16,"attenzione":1,"problemi":0,"quando":"2026-12-07T10:00:00Z"}`, `no-store`, no titles, details or remedies — so a dashboard such as Homepage can show the level without admin credentials. The token opens nothing else. Without `POSTURE_TOKEN` the path answers 404; a missing or wrong token answers 401 and counts in the per-address login lockout (5 → 15 minutes, then 429). On Unraid keep the token out of the template: put `POSTURE_TOKEN=…` in a 600 file and add `--env-file=/boot/config/secrets/posture-wellness.env` to *Extra Parameters*.

## Configuration (environment)

| Variable | Default | Meaning |
|---|---|---|
| `LISTEN_ADDR` | `:8585` | Listen address |
| `CONFIG_DIR` | `/config` | State dir: `state.json`, `secret.key`, `people.db` (all 0600) |
| `PUBLIC_URL` | | Address shown in the walkthrough for the app |
| `TRUST_PROXY` | `false` | Use `CF-Connecting-IP` / `X-Forwarded-For` for login rate limiting |
| `TRUSTED_PROXIES` | `127.0.0.0/8,::1/128,172.16.0.0/12` | Networks the proxy headers are believed from (loopback and Docker networks, where cloudflared runs); from anywhere else the connection address counts |
| `APNS_KEY_PATH`, `APNS_KEY_ID`, `APNS_TEAM_ID`, `APNS_BUNDLE_ID` | team `X5SR67A8AL`, bundle `com.sdimambro.wellness-booking` | Push configuration; push is disabled when the key is missing |
| `APNS_PRODUCTION` | `true` | Production APNs host (TestFlight/App Store); `false` for Xcode debug builds |
| `WG_SECRET_KEY` | | Encryption key for mywellness passwords and sessions: `hex:` + 64 hex characters is used as the raw 32-byte key (e.g. the content of `secret.key`, so you can move it out of `/config` without re-entering passwords); any other value is a passphrase (SHA-256). Empty: a random key is stored in `/config/secret.key` |
| `POSTURE_TOKEN` | | Read-only token for `GET /api/sicurezza/riepilogo` (security level numbers for a dashboard). Empty: the endpoint does not exist (404) |
| `TELEGRAM_PREFIX` | `WELLNESS:` | Text at the start of every Telegram message (empty = none) |
| `TZ` | `Europe/Rome` | Timezone |

## API (for the iOS app)

All endpoints are under `/api/v1`, JSON, `Authorization: Bearer <device token>`. Errors are `{"error":"…"}`.

| Method | Path | Purpose |
|---|---|---|
| GET/POST | `/setup` | First admin (only when no users exist) |
| POST | `/auth/login` `{username,password,deviceName}` → `{token,user}` | Device token |
| POST | `/auth/logout` · GET `/me` · POST `/me/password` | Session |
| POST | `/devices/apns` `{token}` · POST `/devices/test-notification` | Push registration |
| GET | `/profiles` · POST `/profiles` · PUT/DELETE `/profiles/{id}` · POST `/profiles/{id}/relogin` | mywellness accounts |
| GET | `/profiles/{id}/classes[?q=&refresh=1]` | Schedule (with `isParticipant`, `pictureUrl`, `tracked`) |
| GET | `/profiles/{id}/bookings` · POST `/profiles/{id}/unbook` `{classId,partitionDate}` | Active bookings (gateway + mywellness) and cancellation |
| GET | `/items[?profile=]` · POST `/items` `{profileId,classId,partitionDate,recurring}` · DELETE `/items/{id}[?rule=1]` · POST `/items/{id}/retry` | Tracked classes |
| GET/PUT | `/settings` · GET `/log` · GET `/status` | Engine |
| GET | `/security` | Security level (admins): score, areas, checks with details and remedies |
| GET · POST · DELETE | `/closures` · `/closures/{id}` | Club closures (everyone reads, admins change; national holidays included) |
| GET/POST/DELETE | `/users…` · GET/DELETE `/devices…` | Admin |
| GET | `/healthz` | No auth |
| GET | `/api/sicurezza/riepilogo` (outside `/api/v1`) | Security level numbers only, `Authorization: Bearer <POSTURE_TOKEN>`; 404 when `POSTURE_TOKEN` is empty |

## mywellness endpoints used

Derived from the official widget bundle (`widgets.mywellness.com`): `POST core.mywellness.com/v2/enduser/authentication/login`, `GET core.mywellness.com/v2/enduser/facility/detail`, `GET calendar.mywellness.com/v2/enduser/class/Search`, `POST calendar.mywellness.com/v2/enduser/class/Book`, `POST …/class/Unbook`, with headers `X-MWAPPS-APPID`, `X-MWAPPS-CLIENT: enduserweb`, `Authorization: Bearer`. Full table in the [wiki](https://github.com/sidimam/wellness-gateway/wiki/API-mywellness).

## Development

```bash
go build ./... && go vet ./... && gofmt -l .
CONFIG_DIR=/tmp/wg LISTEN_ADDR=:8585 go run ./cmd/wellness-gateway
docker build --build-arg VERSION=dev -t wellness-gateway:dev .
```

Images are built by GitHub Actions for `linux/amd64` and `linux/arm64` and pushed to `ghcr.io/sidimam/wellness-gateway` only if
Trivy finds no fixable HIGH/CRITICAL vulnerability: `X.Y.Z` and `latest` from a `vX.Y.Z` tag, plus a weekly rebuild of the latest
tag (Sunday 04:00 UTC) that republishes `X.Y.Z` and `latest` and adds `X.Y.Z-rYYYYMMDD`. Pushes to `main` and pull requests are only
built and scanned. Dependabot proposes updates for Go modules, the Docker base and the actions (pinned by SHA).

## License

MIT © 2026 Simone Di Mambro. Not affiliated with Technogym.
