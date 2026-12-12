# Configuration

## Environment variables
| Variable | Default | Meaning |
|---|---|---|
| `LISTEN_ADDR` | `:8585` | Listen address |
| `CONFIG_DIR` | `/config` | State directory |
| `PUBLIC_URL` | | Address shown in the walkthrough |
| `TRUST_PROXY` | `false` | Trust `CF-Connecting-IP` / `X-Forwarded-For` |
| `TRUSTED_PROXIES` | `127.0.0.0/8,::1/128,172.16.0.0/12` | Networks those headers are believed from (cloudflared on a Docker network). Never add the LAN: anyone there could fake their address and bypass the login lockout |
| `APNS_KEY_PATH` / `APNS_KEY_ID` / `APNS_TEAM_ID` / `APNS_BUNDLE_ID` / `APNS_PRODUCTION` | team `X5SR67A8AL`, bundle `com.sdimambro.wellness-booking`, production `true` | Push |
| `WG_SECRET_KEY` | random in `secret.key` | Encryption key: `hex:` + 64 hex characters (raw key, e.g. the content of `secret.key`) or a passphrase |
| `POSTURE_TOKEN` | empty (off) | Read-only token for `GET /api/sicurezza/riepilogo`, the security level numbers for a dashboard (v0.2.20). Empty: the endpoint answers 404. On Unraid keep it in a 600 file loaded with `--env-file=/boot/config/secrets/posture-wellness.env` in *Extra Parameters*, not as a template variable (an empty template variable would override the file) |
| `TELEGRAM_TOKEN` / `TELEGRAM_CHAT_ID` | empty (off) | Telegram bot (send only, no polling): booking ✅, free spot 🔔, waiting list, missed class ❌, second attempt, weekly limit, errors — always with the **user's name** — plus a daily summary |
| `TELEGRAM_SUMMARY_HOUR` | `21` | Hour (Europe/Rome) of the daily summary: service status, bookings of the day, tomorrow's attempts with times, watched classes; `-1` = no summary. Admin button "Invia riepilogo su Telegram" in Impostazioni (`POST /api/v1/telegram/test`) |
| `OIDC_ISSUER` / `OIDC_CLIENT_ID` / `OIDC_CLIENT_SECRET` | empty (off) | Pocket ID (or any OIDC provider) sign-in, since v0.2.25. All three are needed; then from the internet only Pocket ID is accepted and username/password only from the LAN and the VPN. Keep the secret in a 600 file loaded with `--env-file=/boot/config/secrets/wellness-gateway-oidc.env`. `PUBLIC_URL` must be the public address (it builds the callback `PUBLIC_URL/auth/oidc/callback`); from the LAN the callback is `http://<host>/auth/oidc/callback`, so register both in the provider |
| `TZ` | `Europe/Rome` | Timezone |

## Engine settings (web UI → Impostazioni; personal for every user, defaults set by the admin)
- Each gateway user has **their own** scheduler settings, applied to the classes of their profiles; the values below are the defaults used until a user saves their own. The administrator edits the defaults with the scope selector ("Le impostazioni predefinite"); any user can go back to the defaults with "Torna alle predefinite" (web) or "Torna alle predefinite" (iOS).
- **Follow the club's opening time** (default on): the opening *day* comes from `bookingOpensOn` reported by mywellness; the *time of day* always comes from the matching rule. Off: day = class day − rule's days before.
- **Two first attempts** (v0.2.10): a rule can have a second time on the same opening day (`alsoAt`, "Anche alle", e.g. Reformer 05:01 **and** 07:01). After the first burst the class goes to watching and the gateway fires a second full burst at the second time if it is not booked yet. With "follow the club" on, the opening reported by mywellness + 1 minute is **an extra attempt** (it no longer replaces the rule's time: on 31/10/2026 the club reported 07:00 but Reformer was bookable at 05:00). Missed attempts (gateway off) are not replayed later.
- **Valid from** (`validFrom`): a rule can start on a given opening day; keep the old rule and add a new one with the same name and the date. The time of day comes from the rule valid on the opening day.
- **Max per week** (`maxPerWeek`): at most N bookings of that kind in the same Monday–Sunday week, bookings made directly on mywellness included (e.g. Reformer 2).
- **Per-rule limit (separate quota)**: a named rule can carry `maxBookings` (e.g. Reformer 3). Classes covered by such a rule have their **own quota**: they are checked only against the rule's maximum and are **not counted** in the profile-wide limit. A rule with `maxBookings` 0 has no quota of its own and its classes count in the profile limit.
- **Opening rules**: text contained in the class name → days before + time; `*` is the default rule. Example for Wellness Town: `Reformer` → 3 days 05:00, `*` → 7 days 05:00. Rules without a name are ignored.
- **Lead** (ms, default 300), **burst** (s, default 120), **days ahead** (default 14), **priority notifications**.
- **Watching cadence**: `pollSeconds` (default 15, minimum 5) between public schedule reads; `nearPollSeconds` (default 3, minimum 2) in the last `nearHours` hours (default 4); ±15% jitter. Reads are anonymous (no token), so the cadence does not expose the account; one authenticated read per class every 60 s keeps participation and waiting-list position up to date.

## People database
- `people.db` (SQLite) in the data dir, created automatically; tables `members` (nickname, picture, private flag, first/last name of public profiles), `classes`, `attendance`, `leaderboard`. Back it up with the data dir. Delete it to forget everything: it is rebuilt from the next reads.

## Per-profile
- A profile is one mywellness account **at one club**. The same account can be linked to several clubs: add them from the user dialog (web) or the profile page (iOS); each club keeps its own schedule, tracked classes and limits.
- **Max active bookings** (default 5) — the club's rule; bookings made on mywellness directly count too. Classes covered by a rule with its own `maxBookings` (e.g. Reformer 3) are excluded from this count.
- **Visibility**: family or private.
