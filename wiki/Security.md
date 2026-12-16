# Security

- mywellness passwords and session tokens are stored AES-256-GCM encrypted with the profile as additional data (since v0.2.15); the key lives in `/config/secret.key` (0600) or comes from `WG_SECRET_KEY` (`hex:` + 64 hex characters = raw key, otherwise a passphrase). Keeping the key in the template instead of `/config` means a copy of the appdata folder (backups included) is not enough to decrypt.
- Gateway user passwords: PBKDF2-SHA256, 600 000 iterations, random salt.
- Device tokens: 32 random bytes, stored only as SHA-256 (since v0.2.15); revocable by the admin (Devices) and revoked when the user's password changes. **Web UI sessions expire after 12 hours without use** (since v0.2.29): the token is rejected (401) and removed, and an hourly cleanup drops the expired ones from the state; the web UI's automatic refreshes (every 20 s, the status bell) are sent with `X-WG-Auto: 1` after 2 minutes without input and do not extend the session, so a tab left open still expires. Before v0.2.29 a web session never expired on the server: the browser lost the token when the tab closed, but the token stayed valid until someone pressed *Esci*. The iPhone, iPad and Watch app stay signed in (they need the notifications). Login lockout: 5 failures per address or 10 per username (from any address) → 15 minutes. The address comes from `CF-Connecting-IP` / `X-Forwarded-For` only when the connection arrives from `TRUSTED_PROXIES` (default: loopback and Docker networks, where cloudflared runs).
- No CORS, strict CSP on the web UI, security headers on every response, `/api/*` is `no-store`.
- Only the gateway talks to Technogym; the iOS app holds a gateway token only.
- Expose it over HTTPS (Cloudflare Tunnel or a reverse proxy). The gateway itself speaks plain HTTP on the LAN.
- Images are published only after a Trivy scan with no fixable HIGH/CRITICAL vulnerability, and rebuilt every week to pick up
  fixes (see [Operations](Operations#images-and-ci-since-6-dec-2026)).

- **Pocket ID** (since v0.2.25, optional): with `OIDC_*` set, the password login is refused from the internet (403) and only Pocket ID (passkeys) is accepted there; at home and over the VPN the password keeps working. The gateway is the OIDC client (stdlib only): PKCE S256 on both legs (app → gateway and gateway → provider), state bound to an HttpOnly cookie of the browser that started, nonce, ID token signature checked against the provider's JWKS (no `none`/HS), one-time codes of 60 s, users matched only by `sub`. The `sub` is never returned by the API.

- **Isolation**: the iOS app logs in with `selfOnly`, so every person (administrators included) sees only their own profile and bookings on the phone. Regular users see only their own data on the web too; only administrators in the web UI see the whole family and manage users.

## Security level (since v0.2.14)

Settings → **Livello di sicurezza** (administrators; `GET /api/v1/security`) computes a score from 0 to 100 every time it is opened, with the same model as iCloud Control: each check weighs 1–3, OK counts fully, *attenzione* half, *rischio* nothing; high from 90, medium from 65, a weight-3 risk always means low and any risk rules out high. Every row opens its details and the remedy. The facts are read from the running gateway, nothing is hard-coded:

| Area | Checks |
|---|---|
| Gateway | initial setup closed; web UI sessions (expire after 12 hours without use, tested on the real rule; warning while expired sessions are still in the state); login lockout (the proxy rule is tested with a fake header from a LAN address, the username lockout with the real functions; warns when proxy headers arrive only from untrusted addresses, i.e. cloudflared is not in `TRUSTED_PROXIES`); security headers and CSP (a real request to `/`); HTTP timeouts; member isolation (a member search with no visible club must return nobody); Telegram token redaction (tested with the real token); encryption key (`WG_SECRET_KEY` with 32+ characters, or `secret.key` next to the state = warning); device tokens and mywellness sessions in clear in `state.json` (read back from disk; fixed in 0.2.15); permissions of `state.json`, `secret.key`, `people.db` |
| Container | non-root process; Alpine base against its end-of-life date; `NoNewPrivs` and bounding capabilities from `/proc/self/status` (only CHOWN, SETUID, SETGID are needed); cgroup memory limit |
| iPhone app | devices not seen for 60 days; app build from the User-Agent (build 27 or later); APNs key permissions |

**Summary for Homepage** (v0.2.20): `GET /api/sicurezza/riepilogo` with `Authorization: Bearer <POSTURE_TOKEN>` returns the same score with only the numbers (score, level, checks per state, version, time), so the home dashboard can show it without admin credentials. The token is read-only and opens only that path; it lives in `/boot/config/secrets/posture-wellness.env` (600) on Unraid, loaded with `--env-file`. Empty token → 404; wrong token → 401, counted in the per-address login lockout. Common contract of the home services: RepoCasa `docs/sicurezza/riepilogo-homepage.md`.

