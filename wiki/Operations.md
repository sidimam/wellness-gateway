# Operations

- **Update**: the template pins `:latest`; use Unraid's *Check for Updates* or the Auto Update plugin. State survives (it is in `/config`). Devices stay logged in.
- **Logs**: container log (`docker logs wellness-gateway`) and the in-app *Registro* (also `GET /api/v1/log`).
- **Backup**: copy `/mnt/user/appdata/wellness-gateway` (`state.json` + `secret.key`; without the key the stored passwords cannot be decrypted).
- **Health**: `GET /healthz` → `{"status":"ok","version":…}`. The image's `HEALTHCHECK` runs `wellness-gateway healthcheck` (no curl since v0.2.14): do not put a `--health-cmd` with curl in the Unraid Extra Parameters.
- **Security level**: Settings → Livello di sicurezza in the web UI (see [Security](Security)); after an update check that the login lockout row reports the cloudflared address as trusted.
- **Troubleshooting**
  - *login mywellness fallito*: wrong password or MFA enabled on the account → fix in Profili → Rifai login.
  - *Limite prenotazioni raggiunto*: the profile already has N active bookings (including ones made on mywellness).
  - *Non ancora aperta*: the server refused the Book before opening; the burst keeps retrying for `burstSeconds`.
  - No push: check `APNS_*` variables and that the iOS build matches `APNS_PRODUCTION` (TestFlight = true).

## Web UI behind Cloudflare
Static assets are served with `Cache-Control: no-store` and versioned URLs (`?v=<version>`), so a new release is picked up at the first reload. If a browser still shows an old UI, hard-reload (Cmd+Shift+R).

## Regression tests before a release
- `go test ./...` (engine rules, attempts, summary, people DB, Telegram, mywellness client).
- Web UI against fake data: `python3 scripts/mockui.py` → http://localhost:8599 (log in with anything): Lezioni (today's ended classes, click → participants), Persone (member card, photo zoom, member → class → member → "← Indietro"), Prenotazioni ("Prenoto … e alle …"), Impostazioni ("Anche alle", Telegram button).
- iOS app in the simulator against the same mock: Debug build launched with `-mockGateway http://localhost:8599`.
- The mock must return every field the app decodes: a missing field shows "Non è stato possibile leggere i dati perché non sono presenti" in the app. When the gateway adds a field the app requires, add it to `scripts/mockui.py` too.
