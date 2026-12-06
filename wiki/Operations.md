# Operations

- **Update**: the template pins a numeric tag (`ghcr.io/sidimam/wellness-gateway:X.Y.Z`; Unraid shows `latest` from GHCR as "not available"). Back up `state.json` and the template first, change the tag, then *Apply* (or `update_container wellness-gateway`). State survives (it is in `/config`). Devices stay logged in.
- **Logs**: container log (`docker logs wellness-gateway`) and the in-app *Registro* (also `GET /api/v1/log`).
- **Backup**: copy `/mnt/user/appdata/wellness-gateway` (`state.json` + `secret.key`; without the key the stored passwords cannot be decrypted).
- **Health**: `GET /healthz` → `{"status":"ok","version":…}`. The image's `HEALTHCHECK` runs `wellness-gateway healthcheck` (no curl since v0.2.14): do not put a `--health-cmd` with curl in the Unraid Extra Parameters.
- **Security level**: Settings → Livello di sicurezza in the web UI (see [Security](Security)); after an update check that the login lockout row reports the cloudflared address as trusted.
- **Troubleshooting**
  - *login mywellness fallito*: wrong password or MFA enabled on the account → fix in Profili → Rifai login.
  - *Limite prenotazioni raggiunto*: the profile already has N active bookings (including ones made on mywellness).
  - *Non ancora aperta*: the server refused the Book before opening; the burst keeps retrying for `burstSeconds`.
  - No push: check `APNS_*` variables and that the iOS build matches `APNS_PRODUCTION` (TestFlight = true).

## Images and CI (since 6 Dec 2026)
- Every image is built without cache for `linux/amd64` and `linux/arm64` and scanned by Trivy (official image pinned by digest,
  `--severity HIGH,CRITICAL --ignore-unfixed`) **before** it is pushed: if the scan finds something, nothing is published.
- Tags: `vX.Y.Z` → `X.Y.Z` and `latest`. Every **Sunday at 04:00 UTC** (or by hand with *Run workflow*) the latest tag is rebuilt
  without cache and republished as `X.Y.Z` and `latest`, plus `X.Y.Z-rYYYYMMDD` to roll back. `apk upgrade` in the Dockerfile
  makes the rebuild pick up package fixes even though the Alpine base is pinned by digest.
- Pushes to `main` and pull requests are built and scanned only. Older `X.Y`, `sha-…` and main-built `latest` tags are no longer
  published.
- Actions are pinned by SHA; Dependabot (Saturdays, 14-day cooldown) proposes Go modules, Docker base and action updates. Its pull
  requests are never merged as they are: the change is redone by hand, tested and committed by the maintainer.

## Web UI behind Cloudflare
Static assets are served with `Cache-Control: no-store` and versioned URLs (`?v=<version>`), so a new release is picked up at the first reload. If a browser still shows an old UI, hard-reload (Cmd+Shift+R).

## Regression tests before a release
- `go test ./...` (engine rules, attempts, summary, people DB, Telegram, mywellness client).
- Web UI against fake data: `python3 scripts/mockui.py` → http://localhost:8599 (log in with anything): Lezioni (today's ended classes, click → participants), Persone (member card, photo zoom, member → class → member → "← Indietro"), Prenotazioni ("Prenoto … e alle …"), Impostazioni ("Anche alle", Telegram button).
- iOS app in the simulator against the same mock: Debug build launched with `-mockGateway http://localhost:8599`.
- The mock must return every field the app decodes: a missing field shows "Non è stato possibile leggere i dati perché non sono presenti" in the app. When the gateway adds a field the app requires, add it to `scripts/mockui.py` too.
