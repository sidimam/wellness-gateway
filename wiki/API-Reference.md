# API Reference

Base path `/api/v1`, JSON. Authentication: `Authorization: Bearer <token>` obtained from `POST /auth/login`. Errors: `{"error":"message"}` with a meaningful HTTP status (400, 401, 403, 404, 409, 429, 502).

## Setup and auth
- `GET /setup` → `{needsSetup, version, push, publicUrl, oidc, passwordLogin, fromInternet}` (the last three since v0.2.25: Pocket ID configured, password sign-in allowed for this request, request seen as coming from the internet)
- `POST /setup` `{username, password, displayName, mywellness?: {username, password, facilityUrl, maxBookings}}` → `{token, user, profile?, profileError?}` (only while no users exist)
- `POST /auth/login` `{username, password, deviceName, selfOnly}` → `{token, user, version, push, selfOnly}`; with `selfOnly: true` the device sees only the person's own profile even if admin (the iOS app always sends it); 5 failures per address or 10 per username → 15 min lockout (429). Since v0.2.25, with Pocket ID configured, a request from the internet (Host = `PUBLIC_URL`, a `CF-Connecting-IP`/`CF-Ray` header, or a non-private client address) gets 403: there only Pocket ID is accepted
- `POST /auth/logout`, `GET /me` → `{user, device, version, push, myProfileId, oidc, oidcLinked}`, `POST /me/password` `{oldPassword, newPassword}` → `{ok, revoked}` (since v0.2.15 the user's other devices are signed out; admin `POST /users/{id}/password` and `PUT /users/{id}` with `password` do the same for that user)
- `POST /devices/apns` `{token}` registers the APNs token of the calling device; `POST /devices/test-notification`


## Pocket ID / OIDC (v0.2.25)
Only when `OIDC_ISSUER`, `OIDC_CLIENT_ID` and `OIDC_CLIENT_SECRET` are set (otherwise 404). Users are matched only by the provider's `sub`, saved when they link; never by name or e-mail.
- `GET /auth/oidc/start?client=web|app&challenge=<S256 PKCE challenge>` (outside `/api/v1`) → sets the `wg_oidc` cookie (state, 10 min) and redirects to the provider with its own PKCE and nonce. `?ticket=` instead of `client` links the provider account to the user who asked for the ticket.
- `GET /auth/oidc/callback` → checks state and cookie, exchanges the code (client_secret_post), verifies the ID token (RS256/ES256/EdDSA via JWKS; iss, aud, azp, exp, iat, nonce) and finds the user by `sub`. Then redirects to `/?oidc_code=<code>` (web) or `wellnessbooking://oidc?code=<code>` (app); a link ends at `/?oidc_linked=1` or `wellnessbooking://oidc?linked=1`, an error at `?oidc_error=` / `?error=`. The one-time code lives 60 s.
- `POST /auth/oidc/exchange` `{code, verifier, deviceName}` → `{token, user, version, push, selfOnly}`; the verifier must match the challenge sent to `start`. App devices are `selfOnly`, like the password login.
- `POST /me/oidc/link` → `{path}`: a `start?ticket=` path valid 5 minutes, to open in a browser or in the app's web session.
- `DELETE /me/oidc` unlinks the caller; `DELETE /users/{id}/oidc` (admin) unlinks a user. Users carry `oidcLinked`.

## Profiles
- `GET /items[?profile][&past=1]` → tracked classes of **today** (also when already ended) and the future (`past=1` includes the history). Items carry `fireAt` (first attempt), `fireTimes[]` (all opening attempts) and `round` (attempt in progress/done).
- `DELETE /items/{id}` (`?rule=1` for the recurrence) → removes the tracked class **and cancels it on mywellness** (unbook if booked, leave the waiting list if waiting); returns `{ok, removed, unbooked[], leftWaitingList[], errors[]}`. Classes whose cancellation fails are kept.
- `GET /profiles/{id}/classes/{classId}/{date}/participants[?live=0]` → `{participants[], observedAt, liveError}`; each participant: `id, nickName, pictureUrl, private, joinedOn, station, equipment, seenCount, classes[], bestWeekPosition, bestMonthPosition, extra`.
- `GET /people/members[?facility&q&limit]` → members seen in the caller's clubs (most frequent first; `q` matches nickname, first and last name). Member objects carry `firstName`/`lastName` for public profiles (read from the mywellness public profile; empty for private ones). `GET /people/members/{id}` → `{member, attendance[], leaderboard[]}`. `GET /people/leaderboard?facility&trend=week|month[&period]` → `{facilityId, trend, period, periods[], entries[{position, nickName, pictureUrl, moves, memberId}], lastRead}`; Since v0.2.24 the gateway no longer reads the leaderboard: the endpoint stays for app builds up to 30, `entries` holds only what was saved before (empty for Wellness Town, whose public leaderboard service always answered an empty list) and `lastRead` is always `null`; `leaderboard[]` in the member card is likewise always present and empty. `GET /people/stats` → `{members, classes, attendance, lastUpdate}`.
- Rules (`openRules[]`): `id, pattern, daysBefore, hour, minute, maxBookings, maxPerWeek, validFrom, alsoAt` (`alsoAt` = "HH:MM" second first attempt). `POST /telegram/test` (admin) sends the Telegram summary now; `GET /status` → `telegram: true|false`. `limits[]` in `GET /profiles`: `pattern, active, max, perWeek, thisWeek`.
- `GET /settings` → the caller's effective settings plus `custom` (true when the user has personal settings); `?scope=default` (admin) → the defaults. `PUT /settings` saves the caller's personal settings (`?scope=default`, admin: the defaults). `DELETE /settings` removes the personal settings (back to defaults).
- `POST /profiles` with `{facilityUrl, maxBookings, copyFromProfileId}` → adds another club for the mywellness account of profile `copyFromProfileId` (credentials, owner and visibility copied; label defaults to "<label> · <club>").
- `GET /profiles` → visible profiles (`id, label, username, displayName, firstName, lastName, nickName, email, pictureUrl, thumbUrl, identity, facilityUrl, facilityId, facilityName, maxBookings, ownerUserIds, lastLoginAt, lastLoginError, activeBookings, limits`); `identity` is the mywellness `userContext` object as returned at login (tokens and passwords removed); `card` is its normalized form (`fullName, nickName, email, gender, birthDate, culture, measurementSystem, memberSince, timeZoneWindowsId, userId, extra`) for readable profile pages
- `POST /profiles` `{label, username, password, facilityUrl, maxBookings, private, mine, userId}` — verifies the mywellness login before saving; `mine: true` makes it the caller's own profile, `userId` (admin) assigns it to another user
- `PUT /profiles/{id}` `{label?, password?, maxBookings?, private?}`, `DELETE /profiles/{id}`, `POST /profiles/{id}/relogin`
- `GET /profiles/{id}/classes?q=&refresh=1` → schedule for the next *daysAhead* days: upstream fields plus `start`, `end`, `opensOn`, `tracked` (item, if any); since v0.2.25 classes carry `staffId` when mywellness gives it
- `GET /profiles/{id}/staff` (v0.2.25) → the club's trainers with a public profile `[{id, firstName, lastName, pictureUrl}]` (https pictures, sorted by name, cached 12 h per club; on a mywellness error the last list is returned, 502 if there is none)
- `GET /profiles/{id}/bookings?refresh=1` → future classes with `isParticipant=true` (booked by the gateway **or** on mywellness)
- `POST /profiles/{id}/unbook` `{classId, partitionDate}` → cancels on mywellness (409 with a message when too late, i.e. less than 2 hours before); a tracked item becomes `cancelled`
- `POST /profiles/{id}/leave-waiting-list` `{classId, partitionDate, removeItem}` → leaves the mywellness waiting list; the tracked item becomes `cancelled` (or is removed with `removeItem: true`)

## Items (tracked classes)
- `GET /items?profile=` ; `POST /items` `{profileId, classId, partitionDate, recurring}` ; `DELETE /items/{id}?rule=1` (also stop the weekly rule) ; `POST /items/{id}/retry`
- Item: `id, profileId, classId, partitionDate, name, start, end, room, trainer, pictureUrl, serverOpensOn, fireAt, recurring, state, lastMessage, lastCheck, attempts, bookedAt, availablePlaces, maxParticipants, pausedUntil` (`pausedUntil`, v0.2.25: the room looked closed, no attempts before that time; `POST /items/{id}/retry` clears it)
- Item: also `closureId` when the item is on hold for a club closure
- States: `pending, bursting, watching, waitingList, booked, failed, expired, cancelled, closed` (`closed` since v0.2.16: no booking attempts on a club closure day; back to `pending` if the closure is removed, `expired` once the class has passed)
- Classes (`/profiles/{id}/classes`) and bookings carry `closure: {id, note}` when a club closure covers them

## Engine
- `GET /settings`, `PUT /settings` (admin), `GET /log?profile=&limit=`, `GET /status`
- `GET /log/summary[?since=RFC3339]` (since v0.2.24) → `{level, warnings, errors, since, latest}` over the log lines the caller can see (same rule as `/log`), newer than `since` and at most 24 h old: `level` is `error` if there is at least one error, `warn` if at least one warning, else `info`; `latest` is the newest warning or error line (`null` if none). An invalid `since` gives 400. The web UI and the app use it for the status bell.
- `GET /security` (administrators, also from the app) → `{punteggio, livello: alto|medio|basso, aree: {area: score}, elencoAree, conteggi: {ok, attenzione, rischio}, controlli: [{area, id, titolo, stato: ok|attenzione|rischio, peso, dettaglio, rimedio, inArrivo}], quando, versione}`
- `GET /api/sicurezza/riepilogo` (v0.2.20, **outside** `/api/v1`, for dashboards such as Homepage): `Authorization: Bearer <POSTURE_TOKEN>` → `{app: "Wellness Gateway", versione, punteggio, livello, ok, attenzione, problemi, quando}` (`no-store`). Same computation as `GET /security`; `ok`/`attenzione`/`problemi` count the checks by state (`rischio` → `problemi`), `quando` is UTC RFC 3339. No titles, details or remedies. 404 when `POSTURE_TOKEN` is empty; 401 for a missing or wrong token (constant-time compare), counted in the per-address login lockout (5 failures → 429 for 15 minutes). The token is not a device token: it opens only this path.

## Club closures (v0.2.16)
- `GET /closures` (every user) → `{closures: [{id, from, to, startTime, endTime, note, facilityId, source: manual|holiday|technogym, createdBy, createdAt, affected}], openHolidays: [{date, name}], canEdit}`. Lists current and future closures, Italian national holidays included (ids `holiday-YYYY-MM-DD`); `affected` = tracked classes on hold for that closure.
- `POST /closures` (administrators, also from the app) `{from, to?, startTime?, endTime?, note?}` → 201 with the closure. Dates `YYYY-MM-DD`, times `HH:MM`; empty `to` = one day, empty times = all day; at most 366 days, not in the past; note up to 120 characters. With only `from` on a holiday marked open, it closes it again; on a holiday still closed → 409. An identical closure → 409.
- `DELETE /closures/{id}` (administrators): removes a closure; on a `holiday-…` id marks that holiday **open** (the gateway books that day again).
- National holidays: 1/1, 6/1, Easter Sunday and Monday, 25/4, 1/5, 2/6, 15/8, 1/11, 8/12, 25/12, 26/12 (no local patron saints).

## Admin
- `GET /users` (with `profileId`/`profileLabel` of the person's own profile), `PUT /users/{id}` `{username?, displayName?, isAdmin?, password?}`, `POST /users` `{username, password, displayName, isAdmin, mywellness?}` (creates the person's own profile too), `DELETE /users/{id}` (since v0.2.23 it also removes the user from profile owners, devices and personal settings), `POST /users/{id}/password`, `GET /devices`, `DELETE /devices/{id}`
