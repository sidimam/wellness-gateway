#!/usr/bin/env python3
"""Server di prova della web UI: serve internal/server/static e risponde alle API con dati finti.
Serve ai test di non regressione nel browser senza toccare il gateway vero (niente mywellness, niente prenotazioni).
Le risposte hanno tutti i campi che l'app iOS decodifica (un campo mancante dà «Non è stato possibile leggere i dati
perché non sono presenti»). Uso: python3 scripts/mockui.py [porta]   → http://localhost:8599 (login con qualunque utente/password)."""
import json, sys, os, re, struct, zlib, datetime as dt
from http.server import ThreadingHTTPServer, SimpleHTTPRequestHandler
from urllib.parse import urlparse, unquote

STATIC = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "internal", "server", "static")
PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8599
now = dt.datetime.now().astimezone()
now = now.replace(minute=0, second=0, microsecond=0)
def iso(h): return (now + dt.timedelta(hours=h)).isoformat(timespec="seconds")
def local(h): return (now + dt.timedelta(hours=h)).strftime("%Y-%m-%dT%H:%M:%S")   # come mywellness (ora locale)
PHOTO = "data:image/svg+xml;utf8," + "<svg xmlns='http://www.w3.org/2000/svg' width='400' height='400'><rect width='400' height='400' fill='%23e83e8c'/><circle cx='200' cy='160' r='90' fill='%23fff'/></svg>"
MEMBERS = {
    "m1": {"id": "m1", "nickName": "dani", "firstName": "Daniela", "lastName": "Prova", "pictureUrl": PHOTO, "private": False, "firstSeen": iso(-500), "lastSeen": iso(-1), "seenCount": 5, "classes": ["Group Reformer", "PILATES"]},
    "m2": {"id": "m2", "nickName": "giusi", "firstName": "Giusi", "lastName": "Esempio", "pictureUrl": "", "private": False, "firstSeen": iso(-300), "lastSeen": iso(-1), "seenCount": 2, "classes": ["PILATES"]},
    "m3": {"id": "m3", "nickName": "*******", "private": True, "firstSeen": iso(-30), "lastSeen": iso(-1), "seenCount": 1},
}
CLASSES = [
    {"id": "c1", "partitionDate": 20261031, "name": "Group Reformer", "start": iso(-3), "end": iso(-2), "startDate": local(-3), "endDate": local(-2), "numberOfParticipants": 3, "maxParticipants": 7, "availablePlaces": 4, "room": "Studio Reformer", "assignedTo": "ISTRUTTORE"},
    {"id": "c2", "partitionDate": 20261101, "name": "PILATES", "start": iso(20), "end": iso(21), "startDate": local(20), "endDate": local(21), "numberOfParticipants": 2, "maxParticipants": 12, "availablePlaces": 10,
     "tracked": {"id": "p1|c2|20261101", "profileId": "p1", "classId": "c2", "partitionDate": 20261101, "name": "PILATES", "start": iso(20), "end": iso(21), "state": "pending", "fireAt": iso(2), "recurring": False, "attempts": 0, "lastMessage": ""}},
]
ATT = {"m1": [("c2", 20261101, "PILATES", iso(20)), ("c1", 20261031, "Group Reformer", iso(-3))], "m2": [("c2", 20261101, "PILATES", iso(20))], "m3": [("c1", 20261031, "Group Reformer", iso(-3))]}
def participants(cid):
    found = [m for k, m in MEMBERS.items() if any(a[0] == cid for a in ATT[k])]
    return found or list(MEMBERS.values())   # lezioni del calendario vero: tutti i soci di prova
DAY1 = (now + dt.timedelta(days=1)).strftime("%Y-%m-%d")
CLOSURES = [{"id": "cl1", "from": DAY1, "note": "Club chiuso per manutenzione", "facilityId": "f1", "source": "manual", "createdBy": "admin", "createdAt": iso(-24)}]
OPEN_HOLIDAYS = []
def holiday_list():   # festività nazionali dei prossimi 12 mesi (date fisse: basta per la prova)
    out = []
    for y in (now.year, now.year + 1):
        for m, d, n in ((1, 1, "Capodanno"), (1, 6, "Epifania"), (4, 25, "Festa della Liberazione"), (5, 1, "Festa dei lavoratori"), (6, 2, "Festa della Repubblica"), (8, 15, "Ferragosto"), (11, 1, "Ognissanti"), (12, 8, "Immacolata Concezione"), (12, 25, "Natale"), (12, 26, "Santo Stefano")):
            ds = f"{y}-{m:02d}-{d:02d}"
            if now.strftime("%Y-%m-%d") <= ds <= (now + dt.timedelta(days=365)).strftime("%Y-%m-%d"): out.append({"date": ds, "name": n})
    return out
CLASSES.append({"id": "c3", "partitionDate": 20261102, "name": "Group Reformer", "start": iso(26), "end": iso(27), "startDate": local(26), "endDate": local(27), "numberOfParticipants": 0, "maxParticipants": 7, "availablePlaces": 7, "room": "Studio Reformer", "assignedTo": "ISTRUTTORE",
                "closure": {"id": "cl1", "note": "Club chiuso per manutenzione"},
                "tracked": {"id": "p1|c3|20261102", "profileId": "p1", "classId": "c3", "partitionDate": 20261102, "name": "Group Reformer", "start": iso(26), "end": iso(27), "state": "closed", "closureId": "cl1", "recurring": True, "attempts": 0, "lastMessage": "Centro chiuso: Club chiuso per manutenzione"}})
# Trainer di prova (nomi inventati, foto finte o nessuna foto) e una settimana di lezioni in più sale, per i filtri
# dell'app (0.2.25): «Orario di inizio», «Trainer» con le foto e «Stanza» come nell'app ufficiale.
# Le foto sono PNG servite dal mock (/mock/face/<colore>.png): AsyncImage dell'app non disegna gli SVG in data URL.
# Il percorso diventa assoluto in route() con l'Host della richiesta, come gli URL https veri di mywellness.
def face(color): return f"/mock/face/{color}.png"
def face_png(color):
    r, g, b = (int(color[i:i + 2], 16) for i in (0, 2, 4))
    w = h = 160
    rows = []
    for y in range(h):
        row = bytearray(b"\0")
        for x in range(w):
            white = (x - 80) ** 2 + (y - 64) ** 2 <= 36 ** 2 or (y >= 108 and ((x - 80) / 52) ** 2 + ((y - 152) / 44) ** 2 <= 1)
            row += b"\xff\xff\xff" if white else bytes((r, g, b))
        rows.append(bytes(row))
    def chunk(t, data): return struct.pack(">I", len(data)) + t + data + struct.pack(">I", zlib.crc32(t + data) & 0xffffffff)
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(b"".join(rows), 9)) + chunk(b"IEND", b"")
STAFF = [{"id": "s1", "firstName": "Anna", "lastName": "Prova", "pictureUrl": face("2a9d8f")},
         {"id": "s2", "firstName": "Bruno", "lastName": "Esempio", "pictureUrl": face("e76f51")},
         {"id": "s3", "firstName": "Carla", "lastName": "Demo", "pictureUrl": face("264653")},
         {"id": "s4", "firstName": "Dario", "lastName": "Test", "pictureUrl": ""},
         {"id": "s5", "firstName": "Elena", "lastName": "Finta", "pictureUrl": face("f4a261")},
         {"id": "s6", "firstName": "Trainer", "lastName": "", "pictureUrl": ""}]
_midnight = now.replace(hour=0)
def at(day, hh, mm): return _midnight + dt.timedelta(days=day, hours=hh, minutes=mm)
_SLOTS = [(7, 30, "Total Body", "Sala Fuoco", "s1"), (9, 0, "PILATES", "Sala Aria", "s3"), (10, 30, "Ginnastica Posturale", "Sala Fuoco", "s2"),
          (13, 15, "Acquagym", "Acqua alta", "s5"), (18, 0, "Group Cycle", "Sala Terra 2 Cycling", "s4"), (19, 30, "Group Reformer", "Studio Reformer", "s6"), (20, 45, "Hydrobike", "Acqua bassa", "s5")]
for d in range(0, 8):
    for i, (hh, mm, name, room, sid) in enumerate(_SLOTS):
        if (d + i) % 5 == 4: continue   # qualche buco, come nel calendario vero
        a = at(d, hh, mm); b = a + dt.timedelta(minutes=50)
        if b <= now: continue
        cap = 7 if "Reformer" in name else 20
        taken = (d * 7 + i * 3) % (cap + 1)
        st = next(x for x in STAFF if x["id"] == sid)
        CLASSES.append({"id": f"g{d}{i}", "partitionDate": int(a.strftime("%Y%m%d")), "name": name, "start": a.isoformat(timespec="seconds"), "end": b.isoformat(timespec="seconds"),
                        "startDate": a.strftime("%Y-%m-%dT%H:%M:%S"), "endDate": b.strftime("%Y-%m-%dT%H:%M:%S"), "numberOfParticipants": taken, "maxParticipants": cap,
                        "availablePlaces": cap - taken, "room": room, "assignedTo": (st["firstName"] + " " + st["lastName"]).strip(), "staffId": sid})
# Vacanze e sospensioni (0.2.26): un periodo di prova fra 3 e 5 giorni per Daniela e Simone, con una lezione già
# prenotata (da disdire) e una seguita ogni settimana che resta ferma «In vacanza».
def day(n): return (now + dt.timedelta(days=n)).strftime("%Y-%m-%d")
ABS_PROFILES = [{"id": "p1", "label": "Daniela"}, {"id": "p2", "label": "Simone"}]
ABSENCES = [{"id": "ab1", "profileIds": ["p1", "p2"], "from": day(3), "to": day(5), "kind": "vacation", "note": "Montagna", "createdBy": "admin", "createdAt": iso(-2)}]
ABS_TITLE = {"vacation": "In vacanza", "suspension": "Abbonamento sospeso"}
for c in CLASSES:
    if c["id"] == "g32": c["isParticipant"] = True
    if c["id"] == "g35": c["tracked"] = {"id": "p1|g35|%d" % c["partitionDate"], "profileId": "p1", "classId": "g35", "partitionDate": c["partitionDate"], "name": c["name"], "start": c["start"], "end": c["end"], "room": c["room"], "trainer": c["assignedTo"], "state": "pending", "recurring": True, "attempts": 0, "lastMessage": ""}
def absence_for(pid, start):
    d = start[:10]
    for a in ABSENCES:
        if pid in a["profileIds"] and a["from"] <= d <= (a.get("to") or a["from"]): return a
def tracked_now(t):   # come il motore: la lezione seguita in un periodo di assenza è ferma
    a = absence_for(t["profileId"], t["start"])
    if a: return dict(t, state="closed", closureId=a["id"], closureKind=a["kind"], lastMessage=ABS_TITLE[a["kind"]] + (": " + a["note"] if a.get("note") else ""))
    if t.get("closureKind"): return dict(t, state="pending", closureId="", closureKind="", lastMessage="")
    return t
def classes_now():
    out = []
    for c in CLASSES:
        if "closure" not in c:
            a = absence_for("p1", c["start"])
            if a: c = dict(c, closure={"id": a["id"], "note": a.get("note", ""), "kind": a["kind"]})
        if c.get("tracked"): c = dict(c, tracked=tracked_now(c["tracked"]))
        out.append(c)
    return out
def items_now():   # le lezioni seguite come le dà /items (ferme nei periodi di assenza)
    return [tracked_now(x) if x["state"] in ("pending", "closed", "watching") else x for x in [{"id": "p1|c9|1", "profileId": "p1", "classId": "c9", "partitionDate": 20261105, "name": "Group Reformer", "start": iso(80), "end": iso(81), "state": "pending", "fireAt": iso(10), "fireTimes": [iso(10), iso(12)], "recurring": True, "attempts": 0, "lastMessage": ""},
            CLASSES[2]["tracked"],
            next(c for c in CLASSES if c["id"] == "g35")["tracked"],
            {"id": "p1|c1|20261031", "profileId": "p1", "classId": "c1", "partitionDate": 20261031, "name": "Group Reformer", "start": iso(-3), "end": iso(-2), "state": "booked", "recurring": True, "attempts": 1, "lastMessage": "Prenotata"}]]
def absence_out(a):
    last = a.get("to") or a["from"]
    booked = [{"profileId": "p1", "profileLabel": "Daniela", "classId": c["id"], "partitionDate": c["partitionDate"], "name": c["name"], "start": c["start"]}
              for c in CLASSES if c.get("isParticipant") and "p1" in a["profileIds"] and a["from"] <= c["start"][:10] <= last and c["start"] > iso(0)]
    affected = sum(1 for t in items_now() if t.get("closureId") == a["id"])
    return dict(a, title=ABS_TITLE[a["kind"]], profiles=[x for x in ABS_PROFILES if x["id"] in a["profileIds"]], affected=affected, booked=booked)
def absence_in(d, old=None):
    d = d or {}
    f, t, k = (d.get("from") or "").strip(), (d.get("to") or "").strip(), (d.get("kind") or "vacation")
    if not re.fullmatch(r"\d{4}-\d{2}-\d{2}", f): return None, (400, {"error": "data di inizio non valida (AAAA-MM-GG)"})
    if t == f: t = ""
    if t and t < f: return None, (400, {"error": "la data di fine viene prima di quella di inizio"})
    if (t or f) < day(0): return None, (400, {"error": "il periodo è già passato"})
    if k not in ABS_TITLE: return None, (400, {"error": "tipo non valido (vacation o suspension)"})
    ids = sorted(set(d.get("profileIds") or [x["id"] for x in ABS_PROFILES]))
    return dict(old or {}, profileIds=ids, **{"from": f}, to=t, kind=k, note=(d.get("note") or "").strip()[:120]), None

# Pocket ID simulato: MOCK_PASSWORD=0 = accesso da internet (solo Pocket ID), altrimenti come in casa (password)
PASSWORD_LOGIN = os.environ.get("MOCK_PASSWORD", "1") != "0"
BASE = ""
OIDC = {"linked": False}

# Registro: MOCK_LOG=info|warn|error sceglie la riga peggiore delle ultime ore (per provare i colori della campanella).
_LV = os.environ.get("MOCK_LOG", "error")
LOG = [{"time": iso(0), "level": "info", "profileId": "p1", "text": "Calendario aggiornato"},
       {"time": iso(-1), "level": "success", "profileId": "p1", "text": "Prenotata Group Reformer"}]
if _LV in ("warn", "error"): LOG.insert(0, {"time": iso(0), "level": "warn", "profileId": "p1", "text": "Rete lenta verso mywellness, riprovo"})
if _LV == "error": LOG.insert(0, {"time": iso(0), "level": "error", "profileId": "p1", "text": "Prenotazione non riuscita: posti esauriti"})
def log_summary(query):
    since = now - dt.timedelta(hours=24)
    for kv in query.split("&"):
        if kv.startswith("since="):
            try: since = max(since, dt.datetime.fromisoformat(unquote(kv[6:]).replace("Z", "+00:00")))
            except ValueError: return 400, {"error": "since non valido: serve una data RFC 3339"}
    rows = [l for l in LOG if dt.datetime.fromisoformat(l["time"]) > since]
    w = sum(l["level"] == "warn" for l in rows); e = sum(l["level"] == "error" for l in rows)
    bad = [l for l in rows if l["level"] in ("warn", "error")]
    return {"level": "error" if e else "warn" if w else "info", "warnings": w, "errors": e, "since": since.isoformat(), "latest": bad[0] if bad else None}
RULES = [{"id": "r", "pattern": "Reformer", "daysBefore": 3, "hour": 5, "minute": 1, "alsoAt": "07:01", "maxBookings": 3, "maxPerWeek": 2},
         {"id": "default", "pattern": "*", "daysBefore": 7, "hour": 5, "minute": 1, "maxBookings": 0}]

# Livello di sicurezza: risposta vera di un gateway 0.2.14 in Docker senza le opzioni di sicurezza del template.
SECURITY = json.loads('{"punteggio": 88, "livello": "medio", "controlli": [{"area": "Gateway", "id": "setup", "titolo": "Configurazione iniziale chiusa", "stato": "ok", "peso": 3, "dettaglio": "1 utente; il primo avvio (creazione dell\'amministratore) non è più disponibile."}, {"area": "Gateway", "id": "blocco", "titolo": "Blocco dei tentativi di accesso", "stato": "ok", "peso": 3, "dettaglio": "5 errori dallo stesso indirizzo o 10 sullo stesso nome utente bloccano l\'accesso per 15 minuti; gli header del proxy contano solo se arrivano da cloudflared."}, {"area": "Gateway", "id": "header", "titolo": "Header di sicurezza e CSP", "stato": "ok", "peso": 1, "dettaglio": "Ogni pagina vieta l\'incorniciamento, il tipo dei file non si indovina e gli script vengono solo dal gateway (CSP)."}, {"area": "Gateway", "id": "timeout", "titolo": "Timeout delle connessioni", "stato": "ok", "peso": 1, "dettaglio": "Lettura 30 s, scrittura 2 min, inattività 2 min: una connessione lenta non tiene occupato il server."}, {"area": "Gateway", "id": "soci", "titolo": "Soci visibili solo ai centri dei propri profili", "stato": "ok", "peso": 3, "dettaglio": "0 soci nel database; ognuno vede solo quelli dei centri dei suoi profili, schede e partecipanti compresi."}, {"area": "Gateway", "id": "chiave", "titolo": "Chiave di cifratura delle password mywellness", "stato": "attenzione", "peso": 2, "dettaglio": "La chiave è in /config/secret.key, accanto a state.json: chi ha una copia della cartella (backup compresi) può decifrare le password.", "rimedio": "Metti la chiave in WG_SECRET_KEY nel template (32+ caratteri casuali) e reinserisci le password dei profili."}, {"area": "Gateway", "id": "token", "titolo": "Token dei dispositivi salvati come impronta", "stato": "attenzione", "peso": 2, "dettaglio": "I token di web UI e app sono in chiaro in state.json: chi copia il file entra come quei dispositivi.", "rimedio": "In arrivo con la 0.2.15 (impronta SHA-256, migrazione automatica, nessun nuovo accesso).", "inArrivo": true}, {"area": "Gateway", "id": "mwtoken", "titolo": "Sessioni mywellness cifrate", "stato": "ok", "peso": 1, "dettaglio": "In state.json non c\'è nessuna sessione mywellness in chiaro."}, {"area": "Gateway", "id": "file", "titolo": "Permessi dei file in /config", "stato": "ok", "peso": 2, "dettaglio": "state.json, secret.key, people.db: leggibili solo dal gateway (600)."}, {"area": "Container", "id": "utente", "titolo": "Gira senza privilegi di root", "stato": "ok", "peso": 2, "dettaglio": "Il processo gira come nobody (99:100); root serve solo all\'avvio per sistemare i permessi di /config."}, {"area": "Container", "id": "base", "titolo": "Immagine base supportata", "stato": "ok", "peso": 3, "dettaglio": "Alpine 3.24, supportata fino al 2028-06-01."}, {"area": "Container", "id": "nnp", "titolo": "Niente nuovi privilegi (no-new-privileges)", "stato": "attenzione", "peso": 1, "dettaglio": "Un programma setuid nel container potrebbe ottenere privilegi in più.", "rimedio": "Negli Extra Parameters del template: --security-opt no-new-privileges:true"}, {"area": "Container", "id": "cap", "titolo": "Solo le capability necessarie", "stato": "attenzione", "peso": 1, "dettaglio": "Il container ha 11 capability in più del necessario: DAC_OVERRIDE, FOWNER, FSETID, KILL, SETPCAP, NET_BIND_SERVICE, NET_RAW, SYS_CHROOT, MKNOD, AUDIT_WRITE, SETFCAP.", "rimedio": "Negli Extra Parameters: --cap-drop ALL --cap-add CHOWN --cap-add SETUID --cap-add SETGID"}, {"area": "Container", "id": "memoria", "titolo": "Limite di memoria", "stato": "attenzione", "peso": 1, "dettaglio": "Nessun limite: un errore o un attacco può consumare la memoria del NAS.", "rimedio": "Negli Extra Parameters: --memory=256m"}, {"area": "App iPhone", "id": "dispositivi", "titolo": "Dispositivi collegati in uso", "stato": "ok", "peso": 2, "dettaglio": "3 dispositivi, tutti visti negli ultimi 60 giorni."}, {"area": "App iPhone", "id": "build", "titolo": "App aggiornata", "stato": "ok", "peso": 1, "dettaglio": "Nessun iPhone collegato."}], "aree": {"App iPhone": 100, "Container": 81, "Gateway": 89}, "conteggi": {"attenzione": 5, "ok": 11, "rischio": 0}, "versione": "mock", "elencoAree": ["Gateway", "Container", "App iPhone"]}')

def route(method, path, query="", body=None):
    p = path
    if p == "/api/v1/setup": return {"version": "mock", "needsSetup": False, "oidc": True, "passwordLogin": PASSWORD_LOGIN, "fromInternet": not PASSWORD_LOGIN}
    USER = {"id": "u1", "username": "admin", "displayName": "Prova", "isAdmin": True}
    if p in ("/healthz", "/api/v1/healthz"): return {"status": "ok", "version": "mock"}
    if p == "/api/v1/auth/login":
        if not PASSWORD_LOGIN: return 403, {"error": "da internet si entra con Pocket ID: utente e password valgono solo in casa o con la VPN"}
        return {"token": "mock", "user": USER, "version": "mock", "push": False}
    if p == "/api/v1/auth/oidc/exchange":
        if not body or body.get("code") != "mock-code" or not body.get("verifier"): return 401, {"error": "codice di accesso non valido o scaduto: riprova"}
        OIDC["linked"] = True
        return {"token": "mock", "user": dict(USER, oidcLinked=True), "version": "mock", "push": False, "selfOnly": True}
    if p == "/api/v1/me/oidc/link": return {"path": "/auth/oidc/start?ticket=mock-ticket"}
    if p == "/api/v1/me/oidc" and method == "DELETE":
        OIDC["linked"] = False
        return {"ok": True}
    if p == "/api/v1/me": return {"user": dict(USER, oidcLinked=OIDC["linked"]), "version": "mock", "push": False, "myProfileId": "p1", "oidc": True, "oidcLinked": OIDC["linked"]}
    if p.endswith("/staff"): return [dict(x, pictureUrl=BASE + x["pictureUrl"]) if x["pictureUrl"] else x for x in STAFF]
    if p == "/api/v1/profiles": return [{"id": "p1", "userId": "u1", "label": "Daniela", "username": "prova@example.com", "facilityUrl": "https://example.com", "facilityId": "f1", "facilityName": "Wellness Town", "activeBookings": 1, "maxBookings": 5, "limits": [{"pattern": "Reformer", "active": 1, "max": 3, "perWeek": 2, "thisWeek": 1}]}]
    if p == "/api/v1/status": return {"version": "mock", "startedAt": iso(-5), "nextWake": iso(0), "profiles": 1, "items": 2, "activeItems": 1, "push": False, "telegram": True}
    if p == "/api/v1/log/summary": return log_summary(query)
    if p.startswith("/api/v1/log"): return LOG
    if p.startswith("/api/v1/items"): return items_now()
    if p.endswith("/bookings"): return [c for c in classes_now() if c.get("isParticipant") and c["start"] > iso(0)]
    if p.endswith("/unbook") and method == "POST":
        for c in CLASSES:
            if c["id"] == (body or {}).get("classId"): c["isParticipant"] = False
        return {"ok": True}
    if p == "/api/v1/absences" and method == "POST":
        a, err = absence_in(body)
        if err: return err
        a.update(id="ab%d" % (len(ABSENCES) + 10), createdBy="admin", createdAt=iso(0))
        ABSENCES.append(a); return 201, absence_out(a)
    if p.startswith("/api/v1/absences/") and method in ("PUT", "DELETE"):
        aid = p.rsplit("/", 1)[1]
        cur = next((a for a in ABSENCES if a["id"] == aid), None)
        if not cur: return 404, {"error": "periodo non trovato"}
        if method == "DELETE": ABSENCES.remove(cur); return {"ok": True}
        a, err = absence_in(body, cur)
        if err: return err
        cur.clear(); cur.update(a); return absence_out(cur)
    if p == "/api/v1/absences":
        return {"absences": [absence_out(a) for a in sorted(ABSENCES, key=lambda a: a["from"]) if (a.get("to") or a["from"]) >= day(0)], "profiles": ABS_PROFILES}
    if "/classes/" in p and p.endswith("/participants"):
        cid = p.split("/classes/")[1].split("/")[0]
        return {"participants": participants(cid), "observedAt": iso(-1), "liveError": ""}
    if p.endswith("/classes"): return classes_now()
    if p.startswith("/api/v1/people/members/"):
        mid = p.rsplit("/", 1)[1]
        return {"member": MEMBERS[mid], "attendance": [{"classId": a[0], "partitionDate": a[1], "name": a[2], "start": a[3]} for a in ATT[mid]], "leaderboard": []}
    if p.startswith("/api/v1/people/members"): return list(MEMBERS.values())
    if p.startswith("/api/v1/people/leaderboard"): return {"facilityId": "f1", "trend": "month" if "trend=month" in query else "week", "period": "", "periods": [], "entries": []}
    if p.startswith("/api/v1/people/stats"): return {"members": 3, "classes": 2, "attendance": 4}
    if p == "/api/v1/settings": return {"followServerOpenTime": True, "openRules": RULES, "leadMilliseconds": 300, "burstSeconds": 120, "pollSeconds": 15, "nearPollSeconds": 3, "nearHours": 4, "daysAhead": 14, "priorityNotifications": True, "custom": False}
    if p == "/api/v1/users": return []
    if p == "/api/v1/telegram/test": return {"ok": True}
    if p == "/api/v1/security": return dict(SECURITY, quando=iso(0))
    if p == "/api/v1/closures" and method == "POST":
        d = body or {}
        if not d.get("from"): return 400, {"error": "data di inizio non valida (AAAA-MM-GG)"}
        hol = {h["date"]: h["name"] for h in holiday_list()}
        if d["from"] in OPEN_HOLIDAYS and not d.get("to") and not d.get("startTime"):
            OPEN_HOLIDAYS.remove(d["from"]); return 201, {"id": "holiday-" + d["from"], "from": d["from"], "note": hol.get(d["from"], ""), "source": "holiday"}
        if d["from"] in hol and not d.get("to") and not d.get("startTime"): return 409, {"error": "è già chiusa: " + hol[d["from"]] + " (festività nazionale)"}
        c = {"id": "cl%d" % (len(CLOSURES) + 10), "from": d["from"], "to": d.get("to") or "", "startTime": d.get("startTime") or "", "endTime": d.get("endTime") or "", "note": d.get("note") or "", "facilityId": "f1", "source": "manual", "createdBy": "admin", "createdAt": iso(0)}
        CLOSURES.append(c); return 201, c
    if p.startswith("/api/v1/closures/") and method == "DELETE":
        cid = p.rsplit("/", 1)[1]
        if cid.startswith("holiday-"): OPEN_HOLIDAYS.append(cid[8:]); return {"ok": True}
        CLOSURES[:] = [c for c in CLOSURES if c["id"] != cid]; return {"ok": True}
    if p == "/api/v1/closures":
        hol = [h for h in holiday_list() if h["date"] not in OPEN_HOLIDAYS]
        lst = [dict(c, affected=1 if c["id"] == "cl1" else 0) for c in CLOSURES] + [{"id": "holiday-" + h["date"], "from": h["date"], "note": h["name"], "source": "holiday", "affected": 0} for h in hol]
        return {"closures": sorted(lst, key=lambda c: c["from"]), "openHolidays": [h for h in holiday_list() if h["date"] in OPEN_HOLIDAYS], "canEdit": True}
    return {}

class H(SimpleHTTPRequestHandler):
    def __init__(self, *a, **k): super().__init__(*a, directory=STATIC, **k)
    def log_message(self, *a): pass
    def _api(self, method):
        u = urlparse(self.path)
        n = int(self.headers.get("Content-Length") or 0)
        try: inp = json.loads(self.rfile.read(n) or b"null") if n else None
        except ValueError: inp = None
        global BASE
        BASE = "http://" + self.headers.get("Host", f"localhost:{PORT}")
        out = route(method, u.path, u.query, inp)
        code = 200
        if isinstance(out, tuple): code, out = out
        body = json.dumps(out).encode()
        self.send_response(code); self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(body))); self.end_headers(); self.wfile.write(body)
    def _redirect(self, to):
        self.send_response(302); self.send_header("Location", to); self.end_headers()
    def do_GET(self):
        u = urlparse(self.path)
        if u.path == "/auth/oidc/start":   # Pocket ID simulato: torna subito all'app (o alla web UI)
            q = dict(kv.split("=", 1) for kv in u.query.split("&") if "=" in kv)
            if "ticket" in q:
                OIDC["linked"] = True
                return self._redirect("wellnessbooking://oidc?linked=1")
            if len(q.get("challenge", "")) != 43: return self._redirect("wellnessbooking://oidc?error=sfida+PKCE+mancante")
            return self._redirect("wellnessbooking://oidc?code=mock-code" if q.get("client") == "app" else "/?oidc_code=mock-code")
        m = re.fullmatch(r"/mock/face/([0-9a-f]{6})\.png", u.path)
        if m:
            img = face_png(m.group(1))
            self.send_response(200); self.send_header("Content-Type", "image/png"); self.send_header("Content-Length", str(len(img))); self.end_headers()
            return self.wfile.write(img)
        if u.path.startswith("/api/") or u.path == "/healthz": return self._api("GET")
        if u.path.startswith("/ui/"): self.path = u.path[3:]
        elif u.path == "/": self.path = "/index.html"
        return super().do_GET()
    def end_headers(self):
        self.send_header("Cache-Control", "no-store"); super().end_headers()
    def do_POST(self): self._api("POST")
    def do_PUT(self): self._api("PUT")
    def do_DELETE(self): self._api("DELETE")

print(f"mock web UI su http://localhost:{PORT}")
ThreadingHTTPServer(("127.0.0.1", PORT), H).serve_forever()
