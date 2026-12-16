/* Wellness Gateway web UI: walkthrough di primo avvio, login, prenotazioni, lezioni, profili, impostazioni, registro. */
const $ = s => document.querySelector(s);
const main = $('#main'), nav = $('#nav');
let token = sessionStorage.getItem('wg.token') || '';
let me = null, profiles = [], currentProfile = '';
const fmtD = d => new Date(d).toLocaleString('it-IT', { weekday: 'short', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
const fmtT = d => new Date(d).toLocaleTimeString('it-IT', { hour: '2-digit', minute: '2-digit' });
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const avatar = (pr, name, size = 32) => pr && (pr.thumbUrl || pr.pictureUrl) ? `<img class="avatar" src="${esc(pr.thumbUrl || pr.pictureUrl)}" alt="" style="width:${size}px;height:${size}px">` : `<span class="avatar" style="width:${size}px;height:${size}px;font-size:${Math.round(size / 2.4)}px">${esc((name || '?').trim().slice(0, 1).toUpperCase())}</span>`;
const STATE = { pending: 'In attesa', bursting: 'Prenotazione in corso', watching: 'Osservazione: piena', waitingList: "Lista d'attesa", booked: 'Prenotata', failed: 'Errore', expired: 'Scaduta', cancelled: 'Disdetta', closed: 'Centro chiuso' };

/* ---------- aspetto dell'app (build 28): icone, chip, titolo grande nell'intestazione ---------- */
const svg = (d, extra = '') => `<svg viewBox="0 0 24 24" aria-hidden="true" ${extra}>${d}</svg>`;
const ICON = {
  clock: svg('<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>'),
  people: svg('<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20c0-3.6 2.9-6 6.5-6s6.5 2.4 6.5 6M16 4.6a3.5 3.5 0 0 1 0 6.8M18 14.3c2.1.7 3.5 2.8 3.5 5.7"/>'),
  repeat: svg('<path d="m17 2.5 3 3-3 3M4 11.5V10a4.5 4.5 0 0 1 4.5-4.5H20M7 21.5l-3-3 3-3M20 12.5V14a4.5 4.5 0 0 1-4.5 4.5H4"/>'),
  figure: svg('<circle cx="12" cy="4.5" r="2"/><path d="M12 8v5.5l-3.2 7M12 13.5l3.6 7M6.5 10.8 12 8.6l5.5 2.2"/>', 'class="ph"'),
  pencil: svg('<path d="M4 20h4L19 9l-4-4L4 16z"/>'),
  flag: svg('<path d="M5 21V4h11l-2 4 2 4H5"/>'),
  speaker: svg('<path d="M3 10v4h3l6 4V6l-6 4zM16 9a4 4 0 0 1 0 6"/>'),
  pause: svg('<circle cx="12" cy="12" r="9.2"/><path d="M10 9v6M14 9v6"/>'),
  check: svg('<path d="m5 12.5 4.5 4.5L19 7.5"/>'),
  plane: svg('<path d="M10.5 13.5 3 11l1.5-1.5 7.5 1 4-4.5c.8-.8 2.2-.8 3 0s.8 2.2 0 3l-4.5 4 1 7.5L14 22l-2.5-7.5L8 18v2.5L6.5 22 5 18.5 1.5 17 3 15.5h2.5z"/>'),
};
// vacanze e abbonamenti sospesi (0.2.26): le lezioni ferme come in un giorno di chiusura, con un altro nome
const ABS = { vacation: 'In vacanza', suspension: 'Abbonamento sospeso' };
const ABS_CLS = { vacation: 'c-blue', suspension: 'c-orange' };
const STATE_ICON = {
  pending: ICON.clock, expired: ICON.clock,
  bursting: svg('<path d="M13 2 4.5 13.5H11L10 22l8.5-11.5H12z"/>'),
  watching: svg('<path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/>'),
  waitingList: ICON.people,
  booked: svg('<circle cx="12" cy="12" r="9.2"/><path d="m7.8 12.4 2.9 2.9 5.6-6.1"/>'),
  failed: svg('<path d="M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0zM12 9v4M12 17h.01"/>'),
  cancelled: svg('<circle cx="12" cy="12" r="9.2"/><path d="m9 9 6 6M15 9l-6 6"/>'),
  closed: svg('<path d="M5 21V4.5A1.5 1.5 0 0 1 6.5 3h11A1.5 1.5 0 0 1 19 4.5V21M3 21h18M14.5 12h.01"/>'),
};
// chip dello stato come nell'app: testo colorato su tinta al 16%
const stateChip = (s, kind) => s === 'closed' && ABS[kind]
  ? `<span class="badge closed ${esc(kind)}">${kind === 'vacation' ? ICON.plane : ICON.pause}${i18n.t(ABS[kind])}</span>`
  : `<span class="badge ${esc(s)}">${STATE_ICON[s] || ''}${STATE[s] || esc(s)}</span>`;
const minutes = (a, b) => Math.round((new Date(b) - new Date(a)) / 60000);
const durChip = (a, b) => { const m = minutes(a, b); return m > 0 ? `<span class="ichip">${ICON.clock}${m} min</span>` : ''; };
const longDay = d => { const s = new Date(d).toLocaleDateString('it-IT', { weekday: 'long', day: 'numeric', month: 'long' }); return s.charAt(0).toUpperCase() + s.slice(1); };
const classImg = (url, start) => `<div class="cimg">${url ? `<img src="${esc(url)}" alt="" loading="lazy">` : ICON.figure}<span class="tchip">${fmtT(start)}</span></div>`;
// titolo grande nell'intestazione (e piccolo nella barra quando l'intestazione è scorsa via)
function setTitle(t) {
  $('#ptitle').textContent = t; $('#btitle').textContent = t;
  document.title = (t === 'Wellness Gateway' ? '' : i18n.t(t) + ' · ') + 'Wellness Gateway';
}
// sezioni e pulsanti della barra: visibili solo dopo l'accesso
function setNav(on) { nav.hidden = !on; $('#tools').hidden = !on; document.body.classList.toggle('authed', on); }
// la barra compatta mostra il titolo piccolo quando quello grande le passa sotto
const onScroll = () => { const b = $('#bar').getBoundingClientRect().bottom; document.body.classList.toggle('scrolled', $('#ptitle').getBoundingClientRect().bottom < b + 2); };
window.addEventListener('scroll', onScroll, { passive: true });
window.addEventListener('resize', onScroll);
const VIEW_TITLE = { dashboard: 'Prenotazioni', classes: 'Lezioni', people: 'Persone', profiles: 'Profili', settings: 'Impostazioni', log: 'Registro attività' };

/* Sessioni (0.2.29): sul server una sessione della web UI scade dopo 12 ore senza uso. Conta come uso solo quello che
   fa la persona (tocco, clic, tasti, rotella): se da 2 minuti non c'è stato niente, le richieste partono con X-WG-Auto
   e non allungano la sessione, così una scheda lasciata aperta con l'aggiornamento automatico scade comunque. */
let lastInput = Date.now();
['pointerdown', 'keydown', 'wheel', 'touchstart'].forEach(ev => window.addEventListener(ev, () => { lastInput = Date.now(); }, { capture: true, passive: true }));
async function api(path, opts = {}) {
  const auto = Date.now() - lastInput > 120000 ? { 'X-WG-Auto': '1' } : {};
  const r = await fetch('/api/v1' + path, { ...opts, headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: 'Bearer ' + token } : {}), ...auto, ...(opts.headers || {}) }, body: opts.body ? JSON.stringify(opts.body) : undefined });
  const data = await r.json().catch(() => ({}));
  if (r.status === 401 && path !== '/auth/login') {
    if (token) flash = { text: i18n.t('Sessione scaduta: entra di nuovo.') };
    token = ''; sessionStorage.removeItem('wg.token'); render(); throw new Error('Sessione scaduta');
  }
  if (!r.ok) throw new Error(data.error || ('HTTP ' + r.status));
  return data;
}
const msg = (el, text, ok) => { el.innerHTML = text ? `<div class="msg ${ok ? 'ok' : 'err'}">${esc(text)}</div>` : ''; };

/* ---------- Pocket ID (0.2.25): da internet si entra solo con Pocket ID, in casa con utente e password ---------- */
let flash = null; // messaggio da mostrare dopo il ritorno da Pocket ID
const b64url = bytes => btoa(String.fromCharCode(...bytes)).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
async function pocketLogin() {
  if (!window.crypto || !crypto.subtle) { flash = { text: i18n.t('Per Pocket ID serve l\'indirizzo https del gateway.') }; return render(); }
  const verifier = b64url(crypto.getRandomValues(new Uint8Array(32)));
  const challenge = b64url(new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(verifier))));
  sessionStorage.setItem('wg.oidcVerifier', verifier);
  location.href = '/auth/oidc/start?client=web&challenge=' + challenge;
}
async function pocketLink() {
  const r = await api('/me/oidc/link', { method: 'POST', body: { client: 'web' } });
  location.href = r.path;
}
// ritorno da Pocket ID: ?oidc_code (accesso), ?oidc_linked (collegamento), ?oidc_error
async function pocketReturn() {
  const q = new URLSearchParams(location.search);
  if (![...q.keys()].some(k => k.startsWith('oidc_'))) return;
  history.replaceState(null, '', location.pathname + location.hash);
  if (q.get('oidc_error')) flash = { text: 'Pocket ID: ' + q.get('oidc_error') };
  if (q.get('oidc_linked')) { flash = { text: i18n.t('Pocket ID collegato: da internet ora entri con Pocket ID.'), ok: true }; location.hash = 'settings'; }
  if (q.get('oidc_code')) {
    const verifier = sessionStorage.getItem('wg.oidcVerifier') || '';
    sessionStorage.removeItem('wg.oidcVerifier');
    try {
      const r = await api('/auth/oidc/exchange', { method: 'POST', body: { code: q.get('oidc_code'), verifier, deviceName: 'Web UI (Pocket ID)' } });
      token = r.token; sessionStorage.setItem('wg.token', token);
    } catch (e) { flash = { text: 'Pocket ID: ' + e.message }; }
  }
}

async function render() {
  await pocketReturn();
  const st = await fetch('/api/v1/setup').then(r => r.json());
  $('#version').textContent = st.version;
  if (st.needsSetup) return walkthrough(st);
  if (!token) return loginView(st);
  try { me = await api('/me'); } catch { return loginView(st); }
  setNav(true); refreshBell();
  $('#version').textContent = `${st.version} · ${me.user.displayName}`;
  profiles = await api('/profiles');
  if (!profiles.some(p => p.id === currentProfile)) currentProfile = '';
  if (!currentProfile && profiles.length) currentProfile = (me.myProfileId && profiles.some(p => p.id === me.myProfileId)) ? me.myProfileId : profiles[0].id;
  showView(location.hash.slice(1) || 'dashboard');
}

/* ---------- walkthrough di primo avvio ---------- */
function walkthrough(st) {
  setNav(false); setTitle('Wellness Gateway');
  let step = 0;
  const steps = [
    () => `<h1>Benvenuto in Wellness Gateway</h1>
      <p>Questo container prenota da solo le lezioni Technogym mywellness per tutta la famiglia: all'apertura delle prenotazioni e, se una classe è piena, appena si libera un posto (osservazione continua). L'app iPhone <b>Wellness Booking</b> serve per scegliere cosa prenotare e ricevere le notifiche.</p>
      <p class="mut">Quattro passi: amministratore → profili mywellness → notifiche push → app.</p>
      <button class="primary" id="next">Inizia</button>`,
    () => `<h1>1 · Amministratore</h1><p class="mut">L'utente con cui entrerai nella web UI e nell'app. Potrai aggiungere gli altri familiari dopo.</p>
      <label>Nome utente</label><input id="su" placeholder="simone" autocomplete="username">
      <label>Nome visualizzato</label><input id="sd" placeholder="Simone">
      <label>Password (almeno 6 caratteri)</label><input id="sp" type="password" autocomplete="new-password">
      <h2 style="margin-top:16px">Il tuo account mywellness <small class="mut">(opzionale, puoi farlo dopo)</small></h2>
      <p class="mut">Se anche tu prenoti al centro, inserisci qui le tue credenziali Technogym mywellness: diventano il tuo profilo personale.</p>
      <div class="grid"><div><label>Email mywellness</label><input id="smu" autocomplete="off"></div><div><label>Password mywellness</label><input id="smp" type="password" autocomplete="new-password"></div><div><label>Centro (URL widget)</label><input id="smf" value="wellnesstown"></div></div>
      <div id="m"></div><p><button class="primary" id="next">Crea amministratore</button></p>`,
    () => `<h1>2 · Profili mywellness</h1><p class="mut">Ogni profilo è un account Technogym mywellness (email e password con cui si prenota al centro). Le password restano cifrate sul NAS; il gateway fa il login e rinnova la sessione da solo. Puoi aggiungerne altri dopo da "Profili".</p>
      ${profileForm()}<div id="m"></div><div id="plist"></div>
      <p><button class="primary" id="addp">Aggiungi profilo</button> <button class="small" id="next">Avanti</button></p>`,
    () => `<h1>3 · Notifiche push</h1>
      <p>${st.push ? '✅ APNs configurato: l\'app riceverà notifiche prioritarie (prenotata, posto libero, disdetta).' : '⚠️ APNs non configurato. Per le notifiche sull\'iPhone imposta nel container le variabili <code>APNS_KEY_PATH</code> (file .p8 montato), <code>APNS_KEY_ID</code>, <code>APNS_TEAM_ID</code>. Senza, l\'app mostra comunque lo stato quando la apri.'}</p>
      <p class="mut">La chiave APNs si crea su developer.apple.com → Keys → "+" → Apple Push Notifications service.</p>
      <p><button class="primary" id="next">Avanti</button></p>`,
    () => `<h1>4 · Collega l'app</h1>
      <p>Su iPhone apri <b>Wellness Booking</b> → Altro → <b>Server</b> e inserisci:</p>
      <table><tr><th>Indirizzo</th><td><code>${esc(st.publicUrl || location.origin)}</code></td></tr><tr><th>Utente</th><td>quello creato al passo 1 (o un familiare)</td></tr></table>
      <p class="mut">Da casa puoi usare anche l'indirizzo LAN del NAS. Fuori casa serve il tunnel Cloudflare (es. booking.manieridimambro.it).</p>
      <p><button class="primary" id="next">Vai al pannello</button></p>`,
  ];
  const draw = () => {
    main.innerHTML = `<div class="card"><div class="steps">${steps.map((_, i) => `<span class="${i <= step ? 'on' : ''}"></span>`).join('')}</div>${steps[step]()}</div>`;
    $('#next')?.addEventListener('click', async () => {
      if (step === 1) {
        try {
          msg($('#m'), 'Creazione in corso…', true);
          const mw = $('#smu').value ? { username: $('#smu').value, password: $('#smp').value, facilityUrl: $('#smf').value, maxBookings: 5 } : undefined;
          const r = await api('/setup', { method: 'POST', body: { username: $('#su').value, password: $('#sp').value, displayName: $('#sd').value, mywellness: mw } });
          token = r.token; sessionStorage.setItem('wg.token', token);
          if (r.profileError) { alert('Amministratore creato, ma il profilo mywellness no: ' + r.profileError + '. Potrai aggiungerlo al passo 2.'); }
        } catch (e) { return msg($('#m'), e.message); }
      }
      if (step === steps.length - 1) { location.hash = 'dashboard'; return render(); }
      step++; draw();
    });
    $('#addp')?.addEventListener('click', () => addProfileFromForm($('#m'), async () => { profiles = await api('/profiles'); $('#plist').innerHTML = profiles.map(p => `<div class="badge booked">${esc(p.label)} · ${esc(p.facilityName)}</div> `).join(''); }));
    if (step === 2) api('/profiles').then(ps => { profiles = ps; $('#plist').innerHTML = ps.map(p => `<div class="badge booked">${esc(p.label)} · ${esc(p.facilityName)}</div> `).join(''); }).catch(() => {});
  };
  draw();
}

function profileForm() {
  return `<div class="grid">
    <div><label>Etichetta (es. Daniela)</label><input id="pl"></div>
    <div><label>Email mywellness</label><input id="pu" autocomplete="off"></div>
    <div><label>Password mywellness</label><input id="pp" type="password" autocomplete="new-password"></div>
    <div><label>Centro (URL widget)</label><input id="pf" value="wellnesstown"></div>
    <div><label>Massimo prenotazioni attive</label><input id="pm" type="number" value="5" min="1"></div>
    <div><label>Visibilità</label><select id="pv"><option value="0">Famiglia (tutti gli utenti)</option><option value="1">Solo io</option></select></div>
    <div><label>Di chi è</label><select id="pw"><option value="1">È il mio account mywellness</option><option value="0">Di un familiare senza utente</option></select></div>
  </div>`;
}
async function addProfileFromForm(m, done) {
  msg(m, 'Verifica login mywellness…', true);
  try {
    await api('/profiles', { method: 'POST', body: { label: $('#pl').value, username: $('#pu').value, password: $('#pp').value, facilityUrl: $('#pf').value, maxBookings: +$('#pm').value, private: $('#pv').value === '1', mine: $('#pw').value === '1' } });
    msg(m, 'Profilo aggiunto e verificato.', true); $('#pp').value = ''; $('#pu').value = ''; $('#pl').value = '';
    await done();
  } catch (e) { msg(m, e.message); }
}

/* ---------- login ---------- */
function loginView(st) {
  setNav(false); setTitle('Accedi');
  const showFlash = () => { if (flash) { msg($('#m'), flash.text, flash.ok); flash = null; } };
  if (st && st.oidc && st.passwordLogin === false) {
    // da internet: solo Pocket ID (Simone, 12/12/2026)
    main.innerHTML = `<div class="card login">
      <p>Da internet si entra con Pocket ID (passkey).</p>
      <div id="m"></div><p><button class="primary" id="pid">Accedi con Pocket ID</button></p>
      <p class="mut" style="margin-bottom:0">Utente e password valgono solo in casa o con la VPN. La prima volta collega Pocket ID da Impostazioni › Pocket ID, entrando in casa o dall'app già collegata.</p></div>`;
    $('#pid').onclick = () => pocketLogin();
    showFlash();
    return;
  }
  main.innerHTML = `<div class="card login">
    <label style="margin-top:4px">Nome utente</label><input id="lu" autocomplete="username"><label>Password</label><input id="lp" type="password" autocomplete="current-password">
    <div id="m"></div><p><button class="primary" id="go">Entra</button></p></div>`;
  showFlash();
  const go = async () => {
    try { const r = await api('/auth/login', { method: 'POST', body: { username: $('#lu').value, password: $('#lp').value, deviceName: 'Web UI' } }); token = r.token; sessionStorage.setItem('wg.token', token); render(); }
    catch (e) { msg($('#m'), e.message); }
  };
  $('#go').onclick = go; $('#lp').onkeydown = e => { if (e.key === 'Enter') go(); };
}
$('#logout').onclick = async () => { try { await api('/auth/logout', { method: 'POST' }); } catch {} token = ''; sessionStorage.removeItem('wg.token'); render(); };
document.querySelectorAll('#bar button[data-view]').forEach(b => b.onclick = () => { location.hash = b.dataset.view; showView(b.dataset.view); });

let viewId = 0, autoTimer = null;
function showView(v) {
  viewId++;
  if (autoTimer) { clearInterval(autoTimer); autoTimer = null; }
  document.querySelectorAll('#bar button[data-view]').forEach(b => { b.classList.toggle('active', b.dataset.view === v); if (b.dataset.view === v) b.setAttribute('aria-current', 'page'); else b.removeAttribute('aria-current'); });
  setTitle(VIEW_TITLE[v] || VIEW_TITLE.dashboard); onScroll(); if (v !== 'log') refreshBell();
  ({ dashboard, classes, people: peopleView, profiles: profilesView, settings, log }[v] || dashboard)();
}
const stillHere = id => id === viewId;
/* autorefresh: ogni 20 s e quando la scheda torna visibile */
function autoRefresh(myView, fn) {
  if (autoTimer) clearInterval(autoTimer);
  autoTimer = setInterval(() => { if (stillHere(myView) && document.visibilityState === 'visible') fn(); }, 20000);
}
document.addEventListener('visibilitychange', () => { if (document.visibilityState === 'visible' && typeof window.__refreshNow === 'function') window.__refreshNow(); });
/* campanella dello stato del registro (0.2.24, Simone: «in alto vicino a Registro aggiungi la campanella dello status»):
   il livello peggiore delle righe del registro dall'ultima apertura del Registro in questo browser, al più 24 ore
   (GET /log/summary). Icona verde = info, arancione = avvisi, rossa = errori, con il numero; aprire il Registro la riporta al
   verde. Lo sfondo è quello degli altri pulsanti della barra (16/12/2026). */
const BELL_LABEL = { info: 'Nessun avviso né errore', warn: 'Avvisi', error: 'Errori' };
let bellLevel = '';
const logSeen = () => { try { return localStorage.getItem('wg.logSeen') || ''; } catch { return ''; } };
const markLogSeen = () => { try { localStorage.setItem('wg.logSeen', new Date().toISOString()); } catch {} };
async function refreshBell() {
  const b = $('#bell'); if (!b || !token) return;
  let s; try { s = await api('/log/summary' + (logSeen() ? '?since=' + encodeURIComponent(logSeen()) : '')); } catch { b.hidden = true; return; }
  const n = s.level === 'error' ? s.errors : s.level === 'warn' ? s.warnings : 0;
  b.dataset.level = s.level; b.hidden = false;
  const c = b.querySelector('.bcount'); c.textContent = n ? String(n) : ''; c.hidden = !n;
  const t = `${i18n.t('Stato del registro')}: ${i18n.t(BELL_LABEL[s.level] || s.level)}${s.latest ? ' · ' + s.latest.text : ''}`;
  b.title = t; b.setAttribute('aria-label', t);
}
$('#bell').onclick = () => { bellLevel = ['warn', 'error'].includes($('#bell').dataset.level) ? $('#bell').dataset.level : ''; location.hash = 'log'; showView('log'); };
setInterval(() => { if (document.visibilityState === 'visible' && !nav.hidden) refreshBell(); }, 60000);
document.addEventListener('visibilitychange', () => { if (document.visibilityState === 'visible' && !nav.hidden) refreshBell(); });
const profileSelect = () => `${avatar(profiles.find(p => p.id === currentProfile), '', 28)}<select id="psel" style="width:auto" title="Profilo mywellness">${profiles.map(p => `<option value="${p.id}" ${p.id === currentProfile ? 'selected' : ''}>${esc(p.label)}${p.userId === me?.user?.id ? ' (io)' : ''}</option>`).join('')}</select>`;
const bindProfileSelect = cb => { const s = $('#psel'); if (s) s.onchange = () => { currentProfile = s.value; cb(); }; };
// scheda di una lezione seguita o prenotata, come nell'elenco Prenotazioni dell'app: immagine con l'orario, nome,
// giorno e ora, righe di stato, chip dello stato e azioni
const itemCard = (it, actions) => `<div class="cc sm${['closed', 'expired', 'cancelled'].includes(it.state) ? ' dim' : ''}">${classImg(it.pictureUrl, it.start)}<div class="cbody">
  <div class="cname">${esc(it.name)}${it.recurring ? `<span title="Ogni settimana" style="line-height:0">${ICON.repeat}</span>` : ''}</div>
  <div class="cline b">${longDay(it.start)} · ${fmtT(it.start)}–${fmtT(it.end)}</div>
  ${it.room || it.trainer ? `<div class="cline">${[it.trainer, it.room].filter(Boolean).map(esc).join(' · ')}</div>` : ''}
  ${it.state === 'pending' && it.fireAt ? `<div class="cline">Prenoto ${fmtD(it.fireAt)}${(it.fireTimes || []).slice(1).map(t => ` ${i18n.t('e alle')} ${fmtT(t)}`).join('')}</div>` : ''}
  ${it.state === 'watching' && (it.fireTimes || []).length > (it.round || 0) + 1 && new Date(it.fireTimes[(it.round || 0) + 1]) > new Date() ? `<div class="cline">${i18n.t('Nuovo tentativo alle')} ${fmtT(it.fireTimes[(it.round || 0) + 1])}</div>` : ''}
  ${it.lastMessage ? `<div class="cline${it.state === 'closed' ? ' ' + (ABS_CLS[it.closureKind] || 'c-purple') : it.state === 'failed' ? ' c-red' : ''}">${esc(it.lastMessage)}</div>` : ''}
  ${it.lastCheck && !['booked', 'expired', 'cancelled', 'closed'].includes(it.state) ? `<div class="cline t">Ultimo controllo ${fmtT(it.lastCheck)} · tentativi ${it.attempts}</div>` : ''}
  <div class="cfoot">${stateChip(it.state, it.closureKind)}${durChip(it.start, it.end)}</div>
  ${actions.trim() ? `<div class="cacts">${actions}</div>` : ''}</div></div>`;

/* ---------- prenotazioni ---------- */
async function dashboard() {
  if (!profiles.length) { main.innerHTML = `<div class="card"><h2>Nessun profilo</h2><p>Aggiungi un profilo mywellness da <a href="#profiles" id="gopr">Profili</a>.</p></div>`; $('#gopr').onclick = () => showView('profiles'); return; }   // niente onclick inline: la CSP lo blocca
  main.innerHTML = `<div class="card tb"><div class="row">${profileSelect()}<span class="sp"></span><button class="small" id="rf" title="Si aggiorna da solo ogni 20 secondi">Aggiorna</button></div><div id="m"></div><div id="st" class="mut"></div></div>
    <section class="sec"><h2>Lezioni seguite</h2><div id="items" class="cards"></div></section>
    <section class="sec"><h2>Prenotate su mywellness</h2><p class="mut">Tutte le prenotazioni attive del profilo, fatte dal gateway o dall'app/sito Technogym. Da qui puoi disdire.</p><div id="bk" class="cards"></div></section>
    <section class="sec"><h2>Ultime attività</h2><div class="card"><div id="mini" class="log"></div><p style="margin-bottom:0"><a href="#log" id="golog">Registro completo →</a></p></div></section>`;
  const myView = viewId;
  const load = async (refresh) => {
    let items, bookings, status, lines;
    try { [items, bookings, status, lines] = await Promise.all([api('/items?profile=' + currentProfile), api(`/profiles/${currentProfile}/bookings${refresh ? '?refresh=1' : ''}`), api('/status'), api('/log?limit=10&profile=' + currentProfile)]); }
    catch (e) { if (stillHere(myView)) msg($('#m'), e.message); return; }
    if (!stillHere(myView)) return;
    $('#mini').innerHTML = lines.map(l => `<div><span class="mut">${fmtD(l.time)}</span> <span class="lv-${l.level}">●</span> ${esc(l.text)}</div>`).join('') || '<p class="mut">Nessuna attività per questo profilo.</p>';
    $('#golog').onclick = e => { e.preventDefault(); location.hash = 'log'; showView('log'); };
    const p = profiles.find(x => x.id === currentProfile) || {};
    $('#st').textContent = `Prenotazioni attive ${p.activeBookings ?? 0}/${p.maxBookings ?? 5}${(p.limits || []).map(l => ` · ${l.pattern} ${l.max ? `${l.active}/${l.max}` : ''}${l.perWeek ? ` (${i18n.t('settimana')} ${l.thisWeek || 0}/${l.perWeek})` : ''}`).join('')} · motore attivo, prossimo controllo ${fmtT(status.nextWake)}`;
    $('#items').innerHTML = items.length ? items.map(it => itemCard(it, `
      ${it.state === 'failed' ? `<button class="small" data-retry="${it.id}">Riprova</button>` : ''}
      ${it.state === 'booked' ? `<button class="danger" data-unbook="${it.classId}|${it.partitionDate}">Disdici</button>` : ''}
      ${it.state === 'waitingList' ? `<button class="danger" data-leave="${it.classId}|${it.partitionDate}">Esci dalla lista d'attesa</button>` : ''}
      <button class="small" data-del="${it.id}">Rimuovi</button>${it.recurring ? `<button class="small" data-delrule="${it.id}">Stop ricorrenza</button>` : ''}`)).join('') : '<p class="mut">Nessuna lezione seguita: vai in Lezioni.</p>';
    $('#bk').innerHTML = bookings.length ? bookings.map(b => itemCard({ ...b, name: b.name, room: b.room, trainer: b.assignedTo, state: 'booked', lastMessage: b.tracked ? 'Prenotata dal gateway' : 'Prenotata da mywellness (app/web)' }, `<button class="danger" data-unbook="${b.id}|${b.partitionDate}">Disdici</button>`)).join('') : '<p class="mut">Nessuna prenotazione attiva.</p>';
    const removeMsg = (r) => { const parts = []; if (r.unbooked && r.unbooked.length) parts.push(i18n.t('Disdette su mywellness:') + ' ' + r.unbooked.join(', ')); if (r.leftWaitingList && r.leftWaitingList.length) parts.push(i18n.t("Uscite dalla lista d'attesa:") + ' ' + r.leftWaitingList.join(', ')); if (r.errors && r.errors.length) parts.push(i18n.t('Non riuscito:') + ' ' + r.errors.join('; ')); if (parts.length) alert(parts.join('\n')); };
    main.querySelectorAll('[data-del]').forEach(b => b.onclick = async () => { if (!confirm(i18n.t("Rimuovere la lezione? Se è prenotata viene disdetta anche su mywellness; se è in lista d'attesa ne esce."))) return; const r = await api('/items/' + encodeURIComponent(b.dataset.del), { method: 'DELETE' }); removeMsg(r); load(); });
    main.querySelectorAll('[data-delrule]').forEach(b => b.onclick = async () => { if (!confirm(i18n.t("Fermare la ricorrenza? Tutte le lezioni future di questa serie vengono rimosse e, se prenotate o in lista d'attesa, disdette su mywellness."))) return; const r = await api('/items/' + encodeURIComponent(b.dataset.delrule) + '?rule=1', { method: 'DELETE' }); removeMsg(r); load(); });
    main.querySelectorAll('[data-retry]').forEach(b => b.onclick = async () => { await api('/items/' + encodeURIComponent(b.dataset.retry) + '/retry', { method: 'POST' }); load(); });
    main.querySelectorAll('[data-leave]').forEach(b => b.onclick = async () => {
      if (!confirm(i18n.t("Uscire dalla lista d'attesa su mywellness? La lezione non verrà più seguita."))) return;
      const [classId, pd] = b.dataset.leave.split('|');
      try { await api(`/profiles/${currentProfile}/leave-waiting-list`, { method: 'POST', body: { classId, partitionDate: +pd, removeItem: true } }); msg($('#m'), i18n.t("Uscita dalla lista d'attesa."), true); load(true); } catch (e) { msg($('#m'), e.message); }
    });
    main.querySelectorAll('[data-unbook]').forEach(b => b.onclick = async () => {
      if (!confirm(i18n.t('Disdire la prenotazione su mywellness?'))) return;
      const [classId, pd] = b.dataset.unbook.split('|');
      try { await api(`/profiles/${currentProfile}/unbook`, { method: 'POST', body: { classId, partitionDate: +pd } }); msg($('#m'), 'Disdetta inviata.', true); load(true); } catch (e) { msg($('#m'), e.message); }
    });
  };
  bindProfileSelect(load); $('#rf').onclick = () => load(true); load();
  autoRefresh(myView, () => load(false)); window.__refreshNow = () => stillHere(myView) && load(false);
}

/* ---------- lezioni ---------- */
async function classes() {
  if (!profiles.length) return dashboard();
  main.innerHTML = `<div class="card tb"><div class="row">${profileSelect()}<input id="q" placeholder="Cerca lezione, istruttore, sala" style="flex:1 1 200px;max-width:360px"><button class="small" id="rf">Aggiorna</button></div><div id="m"></div></div><div id="list"></div>`;
  let all = [];
  const myView = viewId;
  // scheda di una lezione come nell'app: immagine con l'orario, NOME, riga di stato colorata, istruttore · sala,
  // durata e PRENOTA (oppure il chip dello stato se la lezione è già seguita)
  const card = c => {
    const ended = new Date(c.end) < new Date();
    const bi = c.bookingInfo || {};
    const [cls, text, tip] = ended ? ['c-mut', i18n.t('conclusa')] : c.closure ? [ABS_CLS[c.closure.kind] || 'c-purple', `${i18n.t(ABS[c.closure.kind] || 'Centro chiuso')}${c.closure.note ? ' · ' + esc(c.closure.note) : ''}`, c.closure.note || ''] : c.isParticipant ? ['c-green', 'Prenotata'] : c.isInWaitingList ? ['c-orange', 'In lista d\'attesa'] : bi.bookingAvailable === false ? ['c-mut', 'Non prenotabile online'] : c.opensOn && new Date(c.opensOn) > new Date() ? ['c-mut', `Apre ${fmtD(c.opensOn)}`] : c.availablePlaces <= 0 ? ['c-orange', 'Piena · lista d\'attesa'] : ['c-green', `${c.availablePlaces} liberi su ${c.maxParticipants}`];
    const who = `<button class="small" data-who="${c.id}|${c.partitionDate}" title="Chi partecipa">${ICON.people}${c.numberOfParticipants || 0}</button>`;
    const acts = ended ? '' : c.tracked ? (c.tracked.state === 'closed' && c.closure ? '' : stateChip(c.tracked.state, c.tracked.closureKind)) : `<button class="small" data-addr="${c.id}|${c.partitionDate}">Ogni settimana</button>${c.closure ? '' : `<button class="cta" data-add="${c.id}|${c.partitionDate}">Prenota</button>`}`;
    return `<div class="cc${ended ? ' ended dim' : ''}" data-open="${c.id}|${c.partitionDate}" title="${i18n.t('Chi partecipa')}">${classImg(c.pictureUrl, c.start)}<div class="cbody">
      <div class="cname">${esc(c.name)}</div>
      <div class="cstat ${cls}"${tip ? ` title="${esc(tip)}"` : ''}>${text}</div>
      ${c.assignedTo || c.room ? `<div class="cline">${[c.assignedTo, c.room].filter(Boolean).map(esc).join(' · ')}</div>` : ''}
      <div class="cfoot">${durChip(c.start, c.end)}${who}${acts ? `<span class="row" style="gap:6px;margin-left:auto;justify-content:flex-end">${acts}</span>` : ''}</div></div></div>`;
  };
  const draw = () => {
    if (!stillHere(myView) || !$('#q')) return;
    const q = $('#q').value.toLowerCase();
    const midnight = new Date(); midnight.setHours(0, 0, 0, 0);
    const list = all.filter(c => new Date(c.start) >= midnight && (!q || (c.name + ' ' + (c.assignedTo || '') + ' ' + (c.room || '')).toLowerCase().includes(q)));
    const days = [];
    for (const c of list) {
      const d = new Date(c.start).toLocaleDateString('it-IT', { weekday: 'long', day: 'numeric', month: 'long' });
      if (!days.length || days[days.length - 1].d !== d) days.push({ d, items: [] });
      days[days.length - 1].items.push(c);
    }
    $('#list').innerHTML = days.length ? days.map(g => `<div class="day">${g.d}</div><div class="cards">${g.items.map(card).join('')}</div>`).join('') : '<div class="cards"><p class="mut">Nessuna lezione.</p></div>';
    const add = (b, rec) => async () => { try { await api('/items', { method: 'POST', body: { profileId: currentProfile, classId: b.split('|')[0], partitionDate: +b.split('|')[1], recurring: rec } }); msg($('#m'), 'Aggiunta alle prenotazioni automatiche.', true); load(); } catch (e) { msg($('#m'), e.message); } };
    main.querySelectorAll('[data-add]').forEach(b => b.onclick = add(b.dataset.add, false));
    main.querySelectorAll('[data-addr]').forEach(b => b.onclick = add(b.dataset.addr, true));
    const openC = key => { const c = all.find(x => `${x.id}|${x.partitionDate}` === key); if (c) participantsDialog(currentProfile, c); };
    main.querySelectorAll('[data-who]').forEach(b => b.onclick = ev => { ev.stopPropagation(); openC(b.dataset.who); });
    main.querySelectorAll('[data-open]').forEach(el => el.onclick = ev => { if (ev.target.closest('button')) return; openC(el.dataset.open); });
  };
  const load = async (refresh) => { msg($('#m'), ''); try { all = await api(`/profiles/${currentProfile}/classes${refresh ? '?refresh=1' : ''}`); draw(); } catch (e) { if (stillHere(myView) && $('#m')) msg($('#m'), e.message); } };
  $('#q').oninput = draw; $('#rf').onclick = () => load(true); bindProfileSelect(load); load();
  autoRefresh(myView, () => load(false)); window.__refreshNow = () => stillHere(myView) && load(false);
}

/* ---------- persone: partecipanti e compagni di corso (dati pubblici dei soci, db SQLite del gateway) ---------- */
const fmtDay = d => { const t = new Date(d); return isNaN(t) ? (d || '') : t.toLocaleDateString('it-IT', { day: 'numeric', month: 'short', year: 'numeric' }); };
const seenBadge = m => m.seenCount > 1 ? `<span class="badge booked" title="${i18n.t('lezioni insieme a te o seguite dal gateway')}">${i18n.t('visto')} ${m.seenCount}×</span>` : `<span class="badge">${i18n.t('nuovo')}</span>`;
const fullName = m => [m.firstName, m.lastName].filter(Boolean).join(' ');
const memberTitle = m => m.private ? `<i class="mut">${i18n.t('Profilo privato')}</i>` : (fullName(m) ? `${esc(fullName(m))}${m.nickName ? `<div class="nick">${esc(m.nickName)}</div>` : ''}` : esc(m.nickName || '—'));
// foto del socio ingrandibile: un clic apre la versione grande (Esc o clic per chiudere)
const zoomAvatar = (m, size) => !m.private && m.pictureUrl ? `<span class="zoomable" data-zoom="${esc(m.pictureUrl)}" title="${i18n.t('Ingrandisci')}">${avatar({ pictureUrl: m.pictureUrl }, fullName(m) || m.nickName, size)}</span>` : avatar({}, m.private ? '?' : (fullName(m) || m.nickName), size);
function showPhoto(url) {
  let z = $('#zdlg'); if (!z) { z = document.createElement('dialog'); z.id = 'zdlg'; document.body.appendChild(z); z.onclick = () => z.close(); }
  z.innerHTML = `<img src="${esc(url)}" alt="">`; z.showModal();
}
function bindZoom(root) { root.querySelectorAll('[data-zoom]').forEach(el => el.onclick = ev => { ev.stopPropagation(); showPhoto(el.dataset.zoom); }); }
const memberCard = m => `<div class="item" data-member="${esc(m.id)}" style="cursor:pointer">${zoomAvatar(m, 48)}<div class="body"><div class="title">${memberTitle(m)}</div>
  <div class="sub">${(m.classes || []).slice(0, 3).map(esc).join(' · ')}${m.joinedOn ? ` · ${i18n.t('iscritto')} ${fmtD(m.joinedOn)}` : ''}${m.station ? ` · ${i18n.t('postazione')} ${esc(m.station)}` : ''}</div>
  <div class="row" style="margin-top:4px">${seenBadge(m)}</div></div></div>`;
function bindMemberCards(root) { root.querySelectorAll('[data-member]').forEach(el => el.onclick = () => memberDialog(el.dataset.member)); bindZoom(root); }
function ensureDialog() { let d = $('#pdlg'); if (!d) { d = document.createElement('dialog'); d.id = 'pdlg'; document.body.appendChild(d); d.addEventListener('close', () => { navStack = []; }); } return d; }
// navigazione ciclica lezione → socio → lezione…: ogni schermata si mette in pila, "Indietro" torna alla precedente
let navStack = [];
const navPush = fn => { navStack.push(fn); fn(); };
const navBack = () => { navStack.pop(); const prev = navStack[navStack.length - 1]; if (prev) prev(); else ensureDialog().close(); };
const backBtn = () => navStack.length > 1 ? `<button type="button" class="small" data-back>← ${i18n.t('Indietro')}</button>` : '';
function bindNav(dlg) { dlg.querySelectorAll('[data-back]').forEach(b => b.onclick = navBack); dlg.querySelectorAll('[data-close]').forEach(b => b.onclick = () => dlg.close()); }
function participantsDialog(profileId, c) { const dlg = ensureDialog(); if (!dlg.open) { navStack = []; dlg.showModal(); } navPush(() => drawParticipants(profileId, c)); }
async function drawParticipants(profileId, c) {
  const dlg = ensureDialog();
  dlg.innerHTML = `<div class="dlg">${backBtn()}<h2 style="margin:6px 0 4px">${esc(c.name)}</h2><p class="mut" style="margin:0 0 10px">${fmtD(c.start)}${c.room ? ' · ' + esc(c.room) : ''}${c.assignedTo ? ' · ' + esc(c.assignedTo) : ''}</p><p class="mut" id="pd-m">${i18n.t('Lettura degli iscritti da mywellness…')}</p><div id="pd-list" class="grid"></div><p class="row" style="margin-top:12px">${backBtn()}<button type="button" class="small" data-close>Chiudi</button></p></div>`;
  bindNav(dlg);
  try {
    const r = await api(`/profiles/${profileId}/classes/${c.id}/${c.partitionDate}/participants`);
    $('#pd-m').textContent = `${r.participants.length} ${i18n.t('iscritti')} · ${i18n.t('aggiornato')} ${r.observedAt ? fmtD(r.observedAt) : '—'}${r.liveError ? ' · ' + r.liveError : ''}`;
    $('#pd-list').innerHTML = r.participants.map(memberCard).join('') || `<p class="mut">${i18n.t('Nessun iscritto visibile.')}</p>`;
    bindMemberCards(dlg);
  } catch (e) { $('#pd-m').textContent = e.message; }
}
function memberDialog(id) { const dlg = ensureDialog(); if (!dlg.open) { navStack = []; dlg.showModal(); } navPush(() => drawMember(id)); }
async function drawMember(id) {
  const dlg = ensureDialog();
  dlg.innerHTML = `<div class="dlg"><p class="mut">${i18n.t('Caricamento…')}</p></div>`;
  try {
    const r = await api('/people/members/' + encodeURIComponent(id)); const m = r.member;
    dlg.innerHTML = `<div class="dlg"><div class="row" style="gap:12px">${zoomAvatar(m, 96)}<div><h2 style="margin:0">${m.private ? i18n.t('Profilo privato') : esc(fullName(m) || m.nickName || '—')}</h2>${!m.private && fullName(m) && m.nickName ? `<div class="mut">${esc(m.nickName)}</div>` : ''}<small class="mut">${i18n.t('visto')} ${m.seenCount}× · ${i18n.t('dal')} ${fmtDay(m.firstSeen)} · ${i18n.t('ultima volta')} ${fmtDay(m.lastSeen)}</small></div></div>
      ${(m.classes || []).length ? `<p>${i18n.t('Lezioni frequentate')}: ${m.classes.map(esc).join(', ')}</p>` : ''}
      ${(() => { const now = new Date(); const row = a => `<tr data-class="${esc(a.classId)}|${a.partitionDate}" style="cursor:pointer" title="${i18n.t('Chi partecipa')}"><td>${fmtD(a.start)}</td><td><b>${esc(a.name)}</b></td><td class="mut">${esc(a.room || '')}${a.station ? ' · ' + esc(a.station) : ''}</td><td>👥 →</td></tr>`;
        const next = r.attendance.filter(a => new Date(a.start) >= now).reverse(), past = r.attendance.filter(a => new Date(a.start) < now);
        return `<h3>${i18n.t('Iscritto alle prossime lezioni')} (${next.length})</h3><table>${next.map(row).join('') || `<tr><td class="mut">—</td></tr>`}</table>
        <h3>${i18n.t('Lezioni passate')} (${past.length})</h3><table>${past.map(row).join('') || `<tr><td class="mut">—</td></tr>`}</table>`; })()}
      ${m.extra ? `<details style="margin-top:8px"><summary class="mut" style="cursor:pointer">ⓘ ${i18n.t('Dati tecnici')}</summary><pre style="font-size:11px;white-space:pre-wrap">${esc(JSON.stringify(m.extra, null, 1))}</pre></details>` : ''}
      <p class="row" style="margin-top:12px">${backBtn()}<button type="button" class="small" data-close>Chiudi</button></p></div>`;
    bindNav(dlg); bindZoom(dlg);
    dlg.querySelectorAll('[data-class]').forEach(tr => tr.onclick = () => { const [cid, pd] = tr.dataset.class.split('|'); const a = r.attendance.find(x => x.classId === cid && String(x.partitionDate) === pd); navPush(() => drawParticipants(currentProfile, { id: cid, partitionDate: +pd, name: a.name, start: a.start, room: a.room, assignedTo: a.trainer })); });
  } catch (e) { dlg.innerHTML = `<div class="dlg"><p class="msg err">${esc(e.message)}</p><button type="button" class="small" id="zclose">Chiudi</button></div>`; dlg.querySelector('#zclose').onclick = () => dlg.close(); }
}
async function peopleView() {
  if (!profiles.length) return dashboard();
  const myView = viewId;
  const facs = [...new Map(profiles.map(p => [p.facilityId, p.facilityName])).entries()];
  // la classifica MOVEs non si mostra più, né qui né nella scheda del socio (Simone, 7/12/2026: «non lo voglio più
  // vedere né in web né in app»). Dalla 0.2.24 il gateway non la legge più; /people/leaderboard resta per le build 26–30.
  let fac = (profiles.find(p => p.id === currentProfile) || profiles[0]).facilityId;
  main.innerHTML = `<div class="card"><div class="row">${facs.length > 1 ? `<select id="pf" style="width:auto">${facs.map(([id, n]) => `<option value="${id}" ${id === fac ? 'selected' : ''}>${esc(n)}</option>`).join('')}</select>` : `<span class="mut">${esc(facs[0][1])}</span>`}<span id="pstats" class="mut"></span><button type="button" class="ibtn" id="pinfob" aria-expanded="false" aria-controls="pinfo" aria-label="Da dove vengono questi dati" title="Da dove vengono questi dati">${svg('<circle cx="12" cy="12" r="9"/><path d="M12 11v6M12 7.5h.01"/>')}</button></div>
    <p class="infobox" id="pinfo" hidden>Il gateway legge gli iscritti delle lezioni che segui o hai prenotato (ogni poche ore, e poco prima dell'inizio). Sono gli stessi dati pubblici che mostra l'app Technogym: nickname, foto, nome e cognome del profilo pubblico; chi ha il profilo privato resta anonimo (e se lo rende privato il nome viene cancellato). Tutto resta nel database del gateway (people.db).</p></div>
    <section class="sec"><div class="sec-h"><h2>Compagni di corso</h2><input id="pq" placeholder="Cerca nome o nickname" style="flex:1 1 200px;max-width:300px"></div><div id="members" class="cards"></div></section>`;
  const loadMembers = async () => {
    try {
      const list = await api(`/people/members?facility=${encodeURIComponent(fac)}&q=${encodeURIComponent($('#pq').value)}&limit=300`);
      if (!stillHere(myView)) return;
      $('#members').innerHTML = list.map(memberCard).join('') || `<p class="mut">${i18n.t('Nessun socio ancora registrato: apri una lezione in Lezioni → 👥 oppure aspetta la prossima lettura automatica.')}</p>`;
      bindMemberCards(main);
      const st = await api('/people/stats'); if (stillHere(myView)) $('#pstats').textContent = `${st.members} ${i18n.t('soci')} · ${st.classes} ${i18n.t('lezioni')} · ${st.attendance} ${i18n.t('presenze')}`;
    } catch (e) { if (stillHere(myView)) $('#members').innerHTML = `<p class="msg err">${esc(e.message)}</p>`; }
  };
  // spiegazione dei dati dietro la (i) (Simone, 7/12/2026: «dovrebbe essere dietro a (i) icona»)
  $('#pinfob').onclick = () => { const box = $('#pinfo'), open = box.hidden; box.hidden = !open; $('#pinfob').setAttribute('aria-expanded', String(open)); };
  if ($('#pf')) $('#pf').onchange = () => { fac = $('#pf').value; loadMembers(); };
  let t; $('#pq').oninput = () => { clearTimeout(t); t = setTimeout(loadMembers, 250); };
  loadMembers();
}

/* ---------- scheda profilo mywellness (dati normalizzati dal gateway, formattati nella lingua della UI) ---------- */
const WIN_TZ = { 'W. Europe Standard Time': 'Europe/Rome', 'Central Europe Standard Time': 'Europe/Budapest', 'Central European Standard Time': 'Europe/Warsaw', 'Romance Standard Time': 'Europe/Paris', 'GMT Standard Time': 'Europe/London', 'UTC': 'UTC', 'E. Europe Standard Time': 'Europe/Bucharest', 'GTB Standard Time': 'Europe/Athens', 'Eastern Standard Time': 'America/New_York', 'Pacific Standard Time': 'America/Los_Angeles' };
function profileCardHTML(c) {
  const loc = { it: 'it-IT', en: 'en-GB', es: 'es-ES', fr: 'fr-FR', de: 'de-DE' }[i18n.lang] || 'it-IT';
  const longDate = d => { const t = new Date(d); return isNaN(t) ? d : t.toLocaleDateString(loc, { day: 'numeric', month: 'long', year: 'numeric' }); };
  const language = code => { try { const n = new Intl.DisplayNames([loc], { type: 'language' }).of(code); return n ? n.charAt(0).toUpperCase() + n.slice(1) : code; } catch (e) { return code; } };
  const tz = id => { const iana = WIN_TZ[id]; if (!iana) return id; try { const p = new Intl.DateTimeFormat(loc, { timeZone: iana, timeZoneName: 'long' }).formatToParts(new Date()).find(x => x.type === 'timeZoneName'); return p ? `${p.value} (${iana})` : iana; } catch (e) { return iana; } };
  const gender = g => g === 'M' ? i18n.t('Uomo') : g === 'F' ? i18n.t('Donna') : g;
  const units = u => /metric/i.test(u) ? i18n.t('Metrico') : /imperial/i.test(u) ? i18n.t('Imperiale') : u;
  const age = d => { const b = new Date(d); if (isNaN(b)) return ''; const n = new Date(); let a = n.getFullYear() - b.getFullYear(); if (n < new Date(n.getFullYear(), b.getMonth(), b.getDate())) a--; return ` (${a} ${i18n.t('anni')})`; };
  const rows = [];
  if (c.fullName) rows.push([i18n.t('Nome e cognome'), c.fullName]);
  if (c.nickName) rows.push([i18n.t('Nickname'), c.nickName]);
  if (c.email) rows.push([i18n.t('Email'), c.email]);
  if (c.gender) rows.push([i18n.t('Genere'), gender(c.gender)]);
  if (c.birthDate) rows.push([i18n.t('Data di nascita'), longDate(c.birthDate) + age(c.birthDate)]);
  if (c.culture) rows.push([i18n.t('Lingua'), language(c.culture)]);
  if (c.measurementSystem) rows.push([i18n.t('Unità di misura'), units(c.measurementSystem)]);
  if (c.memberSince) rows.push([i18n.t('Iscritto dal'), longDate(c.memberSince)]);
  if (c.timeZoneWindowsId) rows.push([i18n.t('Fuso orario'), tz(c.timeZoneWindowsId)]);
  const extra = Object.entries(c.extra || {});
  return `<div class="card" style="margin:8px 0 14px"><table>${rows.map(([k, v]) => `<tr><th style="width:38%">${esc(k)}</th><td>${esc(v)}</td></tr>`).join('')}</table>
    ${c.userId || extra.length ? `<details style="margin-top:8px"><summary class="mut" style="cursor:pointer">ⓘ ${i18n.t('Dati tecnici')}</summary><table>${c.userId ? `<tr><th style="width:38%">${i18n.t('ID utente')}</th><td style="font-family:ui-monospace,Menlo,monospace;font-size:12px">${esc(c.userId)}</td></tr>` : ''}${extra.map(([k, v]) => `<tr><th>${esc(k)}</th><td>${esc(v)}</td></tr>`).join('')}</table></details>` : ''}</div>`;
}

/* ---------- utenti e account mywellness ---------- */
async function profilesView() {
  const admin = me.user.isAdmin;
  main.innerHTML = `<div class="card"><div class="row"><h2 style="margin:0">Utenti e account mywellness</h2><span class="sp"></span>${admin ? '<button class="primary" id="newu">+ Nuovo utente</button>' : ''}</div>
    <p class="mut">Ogni utente entra con nome utente e password del gateway in casa e con la VPN, con Pocket ID da internet. Un utente normale ha il suo account Technogym mywellness e vede solo quello; un amministratore vede e gestisce tutti i profili e può anche essere solo locale, senza account mywellness. Tocca un utente per modificare tutti i suoi parametri.</p>
    <div id="m"></div><div id="ulist"></div></div>
    <div class="card"><h2>Account mywellness senza utente</h2><p class="mut">Account rimasti senza persona (per esempio dopo l'eliminazione di un utente): assegnali a un utente dalla sua finestra, oppure rimuovili.</p><div id="orph"></div></div>
    <dialog id="udlg"></dialog>`;
  let users = [];
  const load = async () => {
    profiles = await api('/profiles');
    users = admin ? await api('/users') : [me.user];
    $('#ulist').innerHTML = `<div class="tw"><table class="utable"><tr><th>Nome utente</th><th>Nome</th><th>Ruolo</th><th>Account mywellness</th><th>Centro</th><th>Attive</th><th>Login mywellness</th></tr>${users.map(u => { const mineAll = profiles.filter(p => p.userId === u.id); const pr = mineAll[0]; return `<tr class="urow" data-u="${u.id}" style="cursor:pointer"><td><div class="row" style="gap:8px">${avatar(pr, u.displayName)}<b>${esc(u.username)}</b></div></td><td>${esc(u.displayName)}${pr && pr.displayName ? `<br><small class="mut">${esc(pr.displayName)}${pr.nickName ? ' · ' + esc(pr.nickName) : ''}</small>` : ''}</td><td>${u.isAdmin ? '<span class="badge bursting">admin</span>' : '<span class="badge">utente</span>'}${u.oidcLinked ? ' <span class="badge booked">Pocket ID</span>' : ''}</td>
      <td>${pr ? `${esc(pr.username)}${pr.ownerUserIds && pr.ownerUserIds.length ? ' 🔒' : ''}` : '<span class="badge failed">nessuno</span>'}</td><td>${mineAll.map(p => esc(p.facilityName)).join('<br>')}</td><td>${mineAll.map(p => `${p.activeBookings}/${p.maxBookings}`).join('<br>')}</td>
      <td>${pr ? (pr.lastLoginError ? `<span class="lv-error">${esc(pr.lastLoginError)}</span>` : pr.lastLoginAt ? `<span class="lv-success">ok ${fmtD(pr.lastLoginAt)}</span>` : '—') : ''}</td></tr>`; }).join('')}</table></div>`;
    main.querySelectorAll('.urow').forEach(r => r.onclick = () => openUser(users.find(u => u.id === r.dataset.u)));
    const orph = profiles.filter(p => !p.userId);
    $('#orph').innerHTML = orph.length ? `<div class="tw"><table>${orph.map(p => `<tr><td>${esc(p.label)}</td><td>${esc(p.username)}</td><td>${esc(p.facilityName)}</td><td class="row"><button class="small" data-relogin="${p.id}">Rifai login</button><button class="danger" data-delp="${p.id}">Rimuovi</button></td></tr>`).join('')}</table></div>` : '<p class="mut">Nessuno.</p>';
    main.querySelectorAll('[data-relogin]').forEach(b => b.onclick = async () => { try { await api(`/profiles/${b.dataset.relogin}/relogin`, { method: 'POST' }); load(); } catch (e) { msg($('#m'), e.message); } });
    main.querySelectorAll('[data-delp]').forEach(b => b.onclick = async () => { if (confirm(i18n.t('Rimuovere il profilo e le sue lezioni seguite?'))) { await api('/profiles/' + b.dataset.delp, { method: 'DELETE' }); load(); } });
  };

  /* finestra utente: accesso + ruolo + account mywellness (uno o più centri) */
  const openUser = (u) => {
    const isNew = !u; u = u || { username: '', displayName: '', isAdmin: false };
    const mine = isNew ? [] : profiles.filter(p => p.userId === u.id);   // un profilo per ogni centro
    const pr = mine[0] || null;
    const orph = profiles.filter(p => !p.userId);
    const canEdit = admin || (!isNew && u.id === me.user.id);
    const dlg = $('#udlg');
    const centerRows = mine.map(p => `<div class="grid" data-c="${p.id}" style="border-top:1px solid var(--line);padding-top:8px;margin-top:8px">
        <div><label>Centro</label><input value="${esc(p.facilityName)}" disabled></div>
        <div><label>Etichetta</label><input data-cl="${p.id}" value="${esc(p.label)}"></div>
        <div><label>Massimo prenotazioni attive</label><input data-cm="${p.id}" type="number" min="1" value="${p.maxBookings}"></div>
        <div><label>Prenotazioni attive</label><input value="${p.activeBookings}/${p.maxBookings}${(p.limits || []).map(l => ` · ${l.pattern} ${l.active}/${l.max}`).join('')}" disabled></div>
        <div style="grid-column:1/-1" class="row"><small class="mut">${p.lastLoginError ? `<span class="lv-error">${esc(p.lastLoginError)}</span>` : p.lastLoginAt ? `<span class="lv-success">login ok ${fmtD(p.lastLoginAt)}</span>` : ''}</small><span style="flex:1"></span>
          <button type="button" class="small" data-relogin2="${p.id}">Rifai login mywellness</button>${mine.length > 1 ? `<button type="button" class="danger" data-delc="${p.id}">Rimuovi centro</button>` : ''}</div>
      </div>`).join('');
    dlg.innerHTML = `<form method="dialog" class="dlg"><div class="row" style="gap:12px">${isNew ? '' : avatar(pr, u.displayName, 56)}<div><h2 style="margin:0">${isNew ? 'Nuovo utente' : esc(u.displayName || u.username)}</h2>${pr ? `<small class="mut">${esc(pr.displayName || '')}${pr.email ? ' · ' + esc(pr.email) : ''}</small>` : ''}</div></div>
      <h3>Accesso al gateway</h3><div class="grid">
        <div><label>Nome utente (per entrare)</label><input id="d-u" value="${esc(u.username)}" autocomplete="off" ${canEdit ? '' : 'disabled'}></div>
        <div><label>Nome</label><input id="d-d" value="${esc(u.displayName)}" ${canEdit ? '' : 'disabled'}></div>
        <div><label>${isNew ? 'Password gateway (almeno 6 caratteri)' : 'Nuova password gateway (vuoto = invariata)'}</label><input id="d-p" type="password" autocomplete="new-password" ${canEdit ? '' : 'disabled'}></div>
        ${!isNew && !admin && canEdit ? `<div><label>Password gateway attuale (per cambiarla)</label><input id="d-op" type="password" autocomplete="current-password"></div>` : ''}
        <div><label>Ruolo</label><select id="d-a" ${admin ? '' : 'disabled'}><option value="0" ${u.isAdmin ? '' : 'selected'}>Utente</option><option value="1" ${u.isAdmin ? 'selected' : ''}>Amministratore</option></select></div>
      </div>
      <h3>Account mywellness</h3>
      ${pr && pr.card ? profileCardHTML(pr.card) : ''}
      ${pr ? `<div class="grid">
        <div><label>Email mywellness</label><input value="${esc(pr.username)}" disabled></div>
        <div><label>Nuova password mywellness (vuoto = invariata)</label><input id="d-mp" type="password" autocomplete="new-password"></div>
        <div><label>Visibilità</label><select id="d-mv"><option value="0" ${pr.ownerUserIds && pr.ownerUserIds.length ? '' : 'selected'}>Famiglia (tutti gli utenti)</option><option value="1" ${pr.ownerUserIds && pr.ownerUserIds.length ? 'selected' : ''}>Solo questa persona</option></select></div></div>
        <h3>Centri Technogym (${mine.length})</h3>
        <p class="mut">Lo stesso account mywellness può essere iscritto a più centri: ogni centro ha il suo calendario, le sue lezioni seguite e il suo limite di prenotazioni. Nell'app si passa da un centro all'altro con il menu in alto.</p>
        ${centerRows}
        <div class="grid" style="border-top:1px solid var(--line);padding-top:8px;margin-top:8px"><div><label>Aggiungi centro (URL widget, es. wellnesstown)</label><input id="d-newc" placeholder="es. wellnesstown"></div><div><label>Massimo prenotazioni attive</label><input id="d-newcm" type="number" min="1" value="${pr.maxBookings}"></div>
        <div style="align-self:end"><button type="button" class="small" id="d-addc">+ Aggiungi centro</button></div></div>
        <p class="row" style="margin-top:12px"><button type="button" class="small" id="d-unlink">Scollega account</button><button type="button" class="danger" id="d-delp">Rimuovi account</button></p>`
      : `<p class="mut">${isNew ? "Obbligatorio per gli utenti normali (senza account non vedrebbero nulla); facoltativo per un amministratore solo locale, che vede e gestisce tutti i profili." : 'Nessun account collegato.'}</p>
        ${orph.length && !isNew ? `<label>Assegna un account esistente</label><select id="d-orph"><option value="">— nuovo account qui sotto —</option>${orph.map(p => `<option value="${p.id}">${esc(p.label)} · ${esc(p.username)}</option>`).join('')}</select>` : ''}
        <div class="grid" id="d-newmw">
        <div><label>Email mywellness</label><input id="d-mu" autocomplete="off"></div><div><label>Password mywellness</label><input id="d-mpw" type="password" autocomplete="new-password"></div>
        <div><label>Centro (URL widget)</label><input id="d-mf" value="wellnesstown"></div><div><label>Massimo prenotazioni attive</label><input id="d-mm2" type="number" min="1" value="5"></div>
        <div><label>Visibilità</label><select id="d-mv2"><option value="0">Famiglia (tutti gli utenti)</option><option value="1">Solo questa persona</option></select></div></div>`}
      <div id="d-msg"></div>
      <p class="row"><button type="button" class="primary" id="d-save">${isNew ? 'Crea utente' : 'Salva'}</button><button type="button" class="small" id="d-close">Chiudi</button>${!isNew && admin && u.id !== me.user.id ? `<span style="flex:1"></span><button type="button" class="danger" id="d-del">Elimina utente</button>` : ''}</p>
    </form>`;
    i18n.apply(dlg); i18n.addEyes(dlg);
    dlg.showModal();
    $('#d-close').onclick = () => dlg.close();
    const m = $('#d-msg');
    if ($('#d-orph')) $('#d-orph').onchange = () => { $('#d-newmw').style.display = $('#d-orph').value ? 'none' : ''; };
    $('#d-save').onclick = async () => {
      try {
        msg(m, i18n.t('Salvataggio…'), true);
        let userId = u.id;
        if (isNew) {
          const hasMw = $('#d-mu').value && $('#d-mpw').value;
          if (!hasMw && $('#d-a').value !== '1') { msg(m, i18n.t('Un utente normale deve avere il suo account mywellness (altrimenti non vedrebbe nulla). Per un account solo locale scegli il ruolo Amministratore.')); return; }
          const r = await api('/users', { method: 'POST', body: { username: $('#d-u').value, displayName: $('#d-d').value, password: $('#d-p').value, isAdmin: $('#d-a').value === '1',
            mywellness: hasMw ? { label: $('#d-d').value, username: $('#d-mu').value, password: $('#d-mpw').value, facilityUrl: $('#d-mf').value, maxBookings: +$('#d-mm2').value, private: $('#d-mv2').value === '1' } : undefined } });
          if (r.profileError) { msg(m, i18n.t('Utente creato, ma profilo mywellness non aggiunto:') + ' ' + r.profileError); await load(); return; }
        } else {
          if (canEdit) {
            const body = { username: $('#d-u').value, displayName: $('#d-d').value };
            if (admin) body.isAdmin = $('#d-a').value === '1';
            if ($('#d-p').value) body.password = $('#d-p').value;
            if (admin) await api('/users/' + userId, { method: 'PUT', body });
            else if ($('#d-p').value) {
              // Self-service (0.2.4): the gateway password alone, the mywellness one stays as it is.
              if (!$('#d-op') || !$('#d-op').value) { msg(m, i18n.t('Inserisci anche la password gateway attuale.')); return; }
              await api('/me/password', { method: 'POST', body: { oldPassword: $('#d-op').value, newPassword: $('#d-p').value } });
              msg(m, i18n.t('Password gateway aggiornata.'), true);
            }
          }
          if (pr) {
            for (const p of mine) {
              const body = { label: dlg.querySelector(`[data-cl="${p.id}"]`).value, maxBookings: +dlg.querySelector(`[data-cm="${p.id}"]`).value, private: $('#d-mv').value === '1' };
              if ($('#d-mp').value) body.password = $('#d-mp').value;   // stessa password per tutti i centri dell'account
              await api('/profiles/' + p.id, { method: 'PUT', body });
            }
          } else if ($('#d-orph') && $('#d-orph').value) {
            await api('/profiles/' + $('#d-orph').value, { method: 'PUT', body: { userId } });
          } else if ($('#d-mu') && $('#d-mu').value) {
            const body = { label: $('#d-d').value || u.displayName, username: $('#d-mu').value, password: $('#d-mpw').value, facilityUrl: $('#d-mf').value, maxBookings: +$('#d-mm2').value, private: $('#d-mv2').value === '1' };
            if (userId === me.user.id) body.mine = true; else body.userId = userId;
            await api('/profiles', { method: 'POST', body });
          }
        }
        dlg.close(); await load();
      } catch (e) { msg(m, e.message); }
    };
    if ($('#d-del')) $('#d-del').onclick = async () => { if (!confirm(i18n.t('Eliminare utente?'))) return; try { await api('/users/' + u.id, { method: 'DELETE' }); dlg.close(); load(); } catch (e) { msg(m, e.message); } };
    dlg.querySelectorAll('[data-relogin2]').forEach(b => b.onclick = async () => { try { await api(`/profiles/${b.dataset.relogin2}/relogin`, { method: 'POST' }); msg(m, i18n.t('Login mywellness riuscito.'), true); } catch (e) { msg(m, e.message); } });
    dlg.querySelectorAll('[data-delc]').forEach(b => b.onclick = async () => { if (!confirm(i18n.t('Rimuovere questo centro e le sue lezioni seguite?'))) return; try { await api('/profiles/' + b.dataset.delc, { method: 'DELETE' }); dlg.close(); await load(); openUser(users.find(x => x.id === u.id)); } catch (e) { msg(m, e.message); } });
    if ($('#d-addc')) $('#d-addc').onclick = async () => {
      const url = $('#d-newc').value.trim(); if (!url) { msg(m, i18n.t('Scrivi l\'URL del centro (quello del widget mywellness).')); return; }
      try { msg(m, i18n.t('Verifica del centro e login…'), true); await api('/profiles', { method: 'POST', body: { facilityUrl: url, maxBookings: +$('#d-newcm').value, copyFromProfileId: pr.id } }); dlg.close(); await load(); openUser(users.find(x => x.id === u.id)); } catch (e) { msg(m, e.message); }
    };
    if ($('#d-unlink')) $('#d-unlink').onclick = async () => { try { for (const p of mine) await api('/profiles/' + p.id, { method: 'PUT', body: { userId: '' } }); dlg.close(); load(); } catch (e) { msg(m, e.message); } };
    if ($('#d-delp')) $('#d-delp').onclick = async () => { if (!confirm(i18n.t('Rimuovere il profilo e le sue lezioni seguite?'))) return; try { for (const p of mine) await api('/profiles/' + p.id, { method: 'DELETE' }); dlg.close(); load(); } catch (e) { msg(m, e.message); } };
  };
  if (admin) $('#newu').onclick = () => openUser(null);
  load();
}

/* ---------- impostazioni ---------- */
// colore dell'app come nell'app iPhone (cerchi; il Nero ha l'anello verde acqua): vale per questo browser
const colorPicker = () => `<div class="swatches" id="color">${wgColor.list.map(c => `<button type="button" class="sw${c.key === 'nero' ? ' ring' : ''}" style="--c:${c.hdr};--t:${c.tint}" data-color="${c.key}" title="${c.label}" aria-pressed="${wgColor.get() === c.key}">${ICON.check}<span class="sr-only">${c.label}</span></button>`).join('')}</div>`;
/* ---------- sezioni richiudibili delle Impostazioni: <details> nativo (Safari Mac, iPhone, iPad). Lo stato aperto/chiuso si
   ricorda in questo browser quando localStorage c'è; senza (navigazione privata, dati bloccati) ogni sezione parte chiusa. ---------- */
const FOLD_KEY = 'wg.folds';
function foldState() { try { return JSON.parse(localStorage.getItem(FOLD_KEY) || '{}') || {}; } catch { return {}; } }
function fold(id, title, body, opts = {}) {
  const open = foldState()[id] === true;
  return `<details class="card fold" data-fold="${id}"${open ? ' open' : ''}><summary><span class="fold-h"><h2>${title}</h2>${opts.extra || ''}<span class="chev">${svg('<path d="m9 6 6 6-6 6"/>')}</span></span></summary>
    <div class="fold-b"${opts.bodyId ? ` id="${opts.bodyId}"` : ''}>${body}</div></details>`;
}
function bindFolds(root) {
  root.querySelectorAll('details.fold').forEach(d => d.addEventListener('toggle', () => {
    try { const s = foldState(); s[d.dataset.fold] = d.open; localStorage.setItem(FOLD_KEY, JSON.stringify(s)); } catch { /* senza localStorage la sezione resta com'è finché resti sulla pagina */ }
  }));
}
function bindColorPicker() {
  const bs = main.querySelectorAll('#color [data-color]');
  bs.forEach(b => b.onclick = () => { wgColor.set(b.dataset.color); bs.forEach(x => x.setAttribute('aria-pressed', String(x === b))); });
}
async function settings(scope) {
  scope = scope || 'mine';
  const q = scope === 'default' ? '?scope=default' : '';
  const s = await api('/settings' + q); const st = await api('/status');
  const ro = false; // ogni utente modifica le PROPRIE impostazioni; l'amministratore anche le predefinite (scope=default)
  main.innerHTML = `${fold('look', 'Aspetto e lingua', `<div class="grid">
      <div><label>Tema</label><select id="theme"><option value="system">Sistema</option><option value="light">Chiaro</option><option value="dark">Scuro</option></select></div>
      <div><label>Lingua</label><select id="lang"><option value="it">Italiano</option><option value="en">English</option><option value="es">Español</option><option value="fr">Français</option><option value="de">Deutsch</option></select></div>
      <div><label>Colore app</label>${colorPicker()}</div>
    </div><p class="mut" style="margin-bottom:0">Valgono per questo browser.</p>`)}
    ${me.oidc ? fold('pocketid', '🔑 <span>Pocket ID</span>', me.oidcLinked
      ? `<p><span class="badge booked">Collegato</span> Da internet entri con Pocket ID (passkey); in casa e con la VPN anche con utente e password.</p>
         <div id="pidmsg"></div><p class="row" style="margin-bottom:0"><button type="button" class="small" id="pidrelink">Collega un altro account</button><button type="button" class="danger" id="pidunlink">Scollega Pocket ID</button></p>`
      : `<p><span class="badge">Non collegato</span> Da internet si entra solo con Pocket ID: collegalo una volta qui. Ti chiederà la passkey e poi tornerai su questa pagina.</p>
         <div id="pidmsg"></div><p style="margin-bottom:0"><button type="button" class="primary" id="pidlink">Collega Pocket ID</button></p>`, { extra: me.oidcLinked ? '' : '<span class="badge failed">da fare</span>' }) : ''}
    ${me.user.isAdmin ? fold('security', '🛡️ <span>Livello di sicurezza</span>','<p class="mut">Calcolo in corso…</p>', { bodyId: 'seccard', extra: '<span class="badge" id="secbadge" hidden></span>' }) : ''}
    ${fold('absences', 'Vacanze e sospensioni', '<p class="mut">Caricamento…</p>', { bodyId: 'abscard', extra: '<span class="badge" id="absbadge" hidden></span>' })}
    ${fold('closures', 'Chiusure del centro', '<p class="mut">Caricamento…</p>', { bodyId: 'closecard' })}
    ${fold('engine', 'Motore e regole di prenotazione', `
    <p class="mut">${me.user.isAdmin ? `<label>Stai modificando</label><select id="scope"><option value="mine" ${scope === 'mine' ? 'selected' : ''}>Le mie impostazioni</option><option value="default" ${scope === 'default' ? 'selected' : ''}>Le impostazioni predefinite (per chi non ha le sue)</option></select>` : ''}
    ${me?.user?.isAdmin ? `<span class="row" style="gap:8px"><button type="button" class="small" id="tgtest">📨 ${i18n.t('Invia riepilogo su Telegram')}</button><span id="tgmsg" class="mut"></span></span><br>` : ''}
    ${scope === 'mine' ? (s.custom ? 'Queste sono le tue impostazioni personali: valgono per le tue lezioni. <button type="button" class="small" id="reset">Torna alle predefinite</button>' : 'Stai usando le impostazioni predefinite: salvando diventano le tue impostazioni personali.') : 'Valgono per tutti gli utenti che non hanno impostazioni personali.'}</p>
    <label><input type="checkbox" id="fs" ${s.followServerOpenTime ? 'checked' : ''} ${ro ? 'disabled' : ''} style="width:auto"> Segui l'orario di apertura comunicato dal centro</label>
    <h3 style="margin-top:14px">Regole di prenotazione (quanti giorni prima apre ogni tipo di lezione)</h3>
    <p class="mut">Puoi avere tutte le regole che vuoi: in ogni riga scrivi il testo da cercare nel nome della lezione (es. <b>Reformer</b> → 3 giorni prima alle 05:01, massimo 3 prenotazioni attive); la prima regola che corrisponde decide, la riga <b>*</b> vale per tutte le altre. L'<b>ora</b> viene sempre dalla regola; con "Segui l'orario del centro" attivo il <b>giorno</b> di apertura è quello comunicato da mywellness, altrimenti "giorni prima". "Max prenotazioni" è una <b>quota separata</b> per quel tipo di lezione (es. Reformer 3): quelle lezioni non contano nel limite del profilo (0 = nessuna quota propria, contano nel limite del profilo). "Max a settimana" limita le prenotazioni di quel tipo nella stessa settimana (lunedì–domenica), comprese quelle fatte dall'app Technogym. "Valida dal" fa partire una regola da un giorno di apertura (es. Reformer alle 07:01 dal 1° novembre): per lo stesso nome vale la regola con la data più recente già raggiunta.</p>
    <div id="rules"></div>${ro ? '' : '<p><button class="primary" id="addr">+ Aggiungi regola</button></p>'}
    <div class="grid" style="margin-top:14px">
      <div><label>Anticipo (ms)</label><input id="lead" type="number" value="${s.leadMilliseconds}" ${ro ? 'disabled' : ''}></div>
      <div><label>Insisti dopo l'apertura (s)</label><input id="burst" type="number" value="${s.burstSeconds}" ${ro ? 'disabled' : ''}></div>
      <div><label>Osservazione: controlla ogni (s)</label><input id="poll" type="number" min="5" value="${s.pollSeconds}" ${ro ? 'disabled' : ''} title="Lettura pubblica del calendario (senza token): non espone l'account"></div>
      <div><label>Osservazione vicino alla lezione: ogni (s)</label><input id="npoll" type="number" min="2" value="${s.nearPollSeconds || 3}" ${ro ? 'disabled' : ''}></div>
      <div><label>Vicino alla lezione = ultime (ore)</label><input id="nhours" type="number" min="1" value="${s.nearHours || 4}" ${ro ? 'disabled' : ''}></div>
      <div><label>Giorni di calendario</label><input id="days" type="number" value="${s.daysAhead}" ${ro ? 'disabled' : ''}></div>
    </div>
    <label><input type="checkbox" id="prio" ${s.priorityNotifications ? 'checked' : ''} ${ro ? 'disabled' : ''} style="width:auto"> Notifiche prioritarie (Time Sensitive)</label>
    <div id="m"></div>${ro ? '<p class="mut">Solo l\'amministratore può modificare le impostazioni.</p>' : '<p style="margin-bottom:0"><button class="primary" id="save">Salva</button></p>'}`)}
    ${fold('status', 'Stato', `<table><tr><th>Versione</th><td>${esc(st.version)}</td></tr><tr><th>Avviato</th><td>${fmtD(st.startedAt)}</td></tr><tr><th>Push APNs</th><td>${st.push ? 'attivo' : 'non configurato'}</td></tr><tr><th>Lezioni seguite</th><td>${st.activeItems} in corso su ${st.items}</td></tr><tr><th>Indirizzo pubblico</th><td>${esc(st.publicUrl || '—')}</td></tr></table>
    <p style="margin-bottom:0"><button class="small" id="tn">Invia notifica di prova ai miei dispositivi</button> <span id="tnm" class="mut"></span></p>`, { extra: `<span class="mut fold-x">${esc(st.version)}</span>` })}`;
  i18n.bindPrefs(); bindColorPicker(); bindFolds(main);
  if ($('#seccard')) securityCard($('#seccard'), $('#secbadge'));
  for (const id of ['pidlink', 'pidrelink']) if ($('#' + id)) $('#' + id).onclick = async () => { try { await pocketLink(); } catch (e) { msg($('#pidmsg'), e.message); } };
  if ($('#pidunlink')) $('#pidunlink').onclick = async () => {
    if (!confirm(i18n.t('Scollegare Pocket ID? Da internet non potrai più entrare finché non lo ricolleghi (in casa resta la password).'))) return;
    try { await api('/me/oidc', { method: 'DELETE' }); render(); } catch (e) { msg($('#pidmsg'), e.message); }
  };
  if (flash && $('#pidmsg')) { msg($('#pidmsg'), flash.text, flash.ok); const d = main.querySelector('[data-fold="pocketid"]'); if (d) d.open = true; flash = null; }
  absencesCard($('#abscard'), $('#absbadge'));
  closuresCard($('#closecard'));
  let rules = s.openRules.slice();
  if (!ro && rules.length === 1) rules.unshift({ pattern: '', daysBefore: 3, hour: 5, minute: 0 });   // riga d'esempio da completare
  let classNames = [];
  try { if (currentProfile) classNames = [...new Set((await api(`/profiles/${currentProfile}/classes`)).map(c => c.name))]; } catch {}
  const matches = (pat) => { pat = pat.trim().toLowerCase(); if (!pat || pat === '*') return []; return classNames.filter(n => n.toLowerCase().includes(pat)); };
  const drawRules = () => {
    const today = new Date().toISOString().slice(0, 10);
    const active = (r) => !r.validFrom || r.validFrom <= today;
    $('#rules').innerHTML = `<div class="tw"><table><tr><th>Testo nel nome</th><th>Valida dal</th><th>Giorni prima</th><th>Ora</th><th>Anche alle</th><th>Max prenotazioni</th><th>Max a settimana</th><th>Lezioni intercettate</th><th></th></tr>${rules.map((r, i) => `<tr${active(r) ? '' : ' style="opacity:.75"'}><td><input data-p="${i}" value="${esc(r.pattern)}" ${ro || r.pattern === '*' ? 'disabled' : ''} placeholder="es. Reformer"></td><td><input data-vf="${i}" type="date" value="${esc(r.validFrom || '')}" ${ro ? 'disabled' : ''} style="width:150px" title="Vuoto = sempre; altrimenti la regola vale per le aperture da questo giorno">${active(r) ? '' : `<div class="mut" style="font-size:11px">${i18n.t('dal')} ${esc(r.validFrom)}</div>`}</td><td><input data-d="${i}" type="number" min="0" value="${r.daysBefore}" ${ro ? 'disabled' : ''} style="width:80px"></td><td><input data-t="${i}" type="time" value="${String(r.hour).padStart(2, '0')}:${String(r.minute).padStart(2, '0')}" ${ro ? 'disabled' : ''} style="width:110px"></td><td><input data-aa="${i}" type="time" value="${esc(r.alsoAt || '')}" ${ro ? 'disabled' : ''} style="width:110px" title="${i18n.t('Secondo orario di primo tentativo nello stesso giorno (vuoto = nessuno)')}"></td><td>${r.pattern === '*' ? '<span class="mut" style="font-size:12px">limite del profilo</span>' : `<input data-mx="${i}" type="number" min="0" value="${r.maxBookings || 0}" ${ro ? 'disabled' : ''} style="width:80px" title="0 = conta nel limite del profilo; >0 = quota separata che non conta nel limite del profilo">`}</td><td>${r.pattern === '*' ? '' : `<input data-mw="${i}" type="number" min="0" value="${r.maxPerWeek || 0}" ${ro ? 'disabled' : ''} style="width:80px" title="0 = nessun limite settimanale">`}</td><td class="mut matchcell" style="font-size:12px">${r.pattern === '*' ? 'tutte le altre' : (matches(r.pattern).join(', ') || (r.pattern.trim() ? 'nessuna lezione in calendario' : 'scrivi un testo'))}</td><td>${!ro && r.pattern !== '*' ? `<button class="danger" data-x="${i}">Elimina</button>` : ''}</td></tr>`).join('')}</table></div>`;
    main.querySelectorAll('[data-p]').forEach(i => i.oninput = () => { rules[+i.dataset.p].pattern = i.value; const td = i.closest('tr').querySelector('.matchcell'); td.textContent = matches(i.value).join(', ') || (i.value.trim() ? 'nessuna lezione in calendario' : 'scrivi un testo'); });
    main.querySelectorAll('[data-vf]').forEach(i => i.oninput = () => { rules[+i.dataset.vf].validFrom = i.value || undefined; });
    main.querySelectorAll('[data-mw]').forEach(i => i.oninput = () => rules[+i.dataset.mw].maxPerWeek = +i.value);
    main.querySelectorAll('[data-aa]').forEach(i => i.oninput = () => { rules[+i.dataset.aa].alsoAt = i.value || undefined; });
    main.querySelectorAll('[data-d]').forEach(i => i.oninput = () => rules[+i.dataset.d].daysBefore = +i.value);
    main.querySelectorAll('[data-mx]').forEach(i => i.oninput = () => rules[+i.dataset.mx].maxBookings = +i.value);
    main.querySelectorAll('[data-t]').forEach(i => i.oninput = () => { const [h, m] = i.value.split(':'); rules[+i.dataset.t].hour = +h; rules[+i.dataset.t].minute = +m; });
    main.querySelectorAll('[data-x]').forEach(b => b.onclick = () => { rules.splice(+b.dataset.x, 1); drawRules(); });
  };
  drawRules();
  $('#addr') && ($('#addr').onclick = () => { rules.splice(Math.max(0, rules.length - 1), 0, { pattern: '', daysBefore: 3, hour: 5, minute: 0 }); drawRules(); });
  if ($('#scope')) $('#scope').onchange = () => settings($('#scope').value);
  if ($('#tgtest')) $('#tgtest').onclick = async () => { try { await api('/telegram/test', { method: 'POST' }); $('#tgmsg').textContent = i18n.t('Inviato.'); } catch (e) { $('#tgmsg').textContent = e.message; } };
  if ($('#reset')) $('#reset').onclick = async () => { if (!confirm(i18n.t('Tornare alle impostazioni predefinite?'))) return; await api('/settings', { method: 'DELETE' }); settings('mine'); };
  $('#save') && ($('#save').onclick = async () => {
    try { await api('/settings' + q, { method: 'PUT', body: { followServerOpenTime: $('#fs').checked, openRules: rules.filter(r => r.pattern.trim()), leadMilliseconds: +$('#lead').value, burstSeconds: +$('#burst').value, pollSeconds: +$('#poll').value, nearPollSeconds: +$('#npoll').value, nearHours: +$('#nhours').value, daysAhead: +$('#days').value, priorityNotifications: $('#prio').checked } }); msg($('#m'), 'Impostazioni salvate.', true); } catch (e) { msg($('#m'), e.message); }
  });
  $('#tn').onclick = async () => { const r = await api('/devices/test-notification', { method: 'POST' }); $('#tnm').textContent = r.push ? `inviata a ${r.sent} dispositivi` : 'APNs non configurato'; };
}

/* ---------- livello di sicurezza (0.2.14, come in iCloud Control) ---------- */
const SEC_ICON = {
  ok: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>',
  warn: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/><path d="M12 9v4M12 17h.01"/></svg>',
};
// el = corpo della sezione richiudibile; badge = chip nel titolo, così il livello si vede anche a sezione chiusa
async function securityCard(el, badge) {
  let r;
  try { r = await api('/security'); } catch (e) { el.innerHTML = `<div class="msg err">${esc(e.message)}</div>`; if (badge) badge.hidden = true; return; }
  const LV = { alto: 'Alto', medio: 'Medio', basso: 'Basso' };
  const COL = { alto: 'ok', medio: 'warn', basso: 'err' };
  const k = r.conteggi || {};
  if (badge) { badge.className = `badge lv-${r.livello}`; badge.textContent = `${i18n.t(LV[r.livello])} · ${r.punteggio}/100`; badge.hidden = false; }
  el.innerHTML = `<details style="margin-top:0"><summary class="mut" style="cursor:pointer">ⓘ ${i18n.t('Gateway, container e app iPhone')}</summary>
      <p class="mut">${i18n.t("Un punteggio da 0 a 100 calcolato ogni volta da controlli sullo stato vero: utenti e accessi, prove sul codice del gateway, intestazioni delle risposte, permessi dei file con password e token, container (utente, base, privilegi, memoria), dispositivi collegati. Ogni controllo pesa da 1 a 3: a posto vale tutto, «attenzione» metà, «rischio» niente. Livello alto da 90, medio da 65; un rischio grave porta sempre a basso. Tocca una riga per il dettaglio e cosa fare.")}</p></details>
    <div class="meter" role="meter" aria-valuemin="0" aria-valuemax="100" aria-valuenow="${r.punteggio}" aria-label="${i18n.t('Livello di sicurezza')}"><div style="width:${r.punteggio}%;background:var(--${COL[r.livello]})"></div></div>
    <span class="mut" style="font-size:13px">${k.ok || 0} ${i18n.t('a posto')} · ${k.attenzione || 0} ${i18n.t('da migliorare')} · ${k.rischio || 0} ${i18n.t('a rischio')}</span>
    ${(r.elencoAree || []).map(a => `<div class="sec-area">${i18n.t(a)} <span class="mut" style="font-weight:400">· ${r.aree[a]}/100</span></div>
      ${r.controlli.filter(c => c.area === a).map(c => `<details class="sec-row"><summary><span class="st-${c.stato}" aria-hidden="true">${SEC_ICON[c.stato === 'ok' ? 'ok' : 'warn']}</span>
        <span style="flex:1">${esc(i18n.t(c.titolo))}<span class="sr-only"> — ${esc(i18n.t(c.stato))}</span></span>${c.inArrivo ? `<span class="badge">${i18n.t('in arrivo')}</span>` : ''}<span class="mut">ⓘ</span></summary>
        <div class="d">${esc(i18n.t(c.dettaglio))}${c.rimedio ? `<br><b>${i18n.t('Cosa fare:')}</b> ${esc(i18n.t(c.rimedio))}` : ''}</div></details>`).join('')}`).join('')}
    <p class="mut" style="font-size:12px;margin-top:10px">${i18n.t('Calcolato')} ${fmtD(r.quando)} · ${i18n.t('versione')} ${esc(r.versione)} <button class="small" id="secrf">${i18n.t('Ricalcola')}</button></p>`;
  $('#secrf').onclick = () => securityCard(el, badge);
}

/* ---------- chiusure del centro (0.2.16): niente tentativi di prenotazione in quei giorni ---------- */
const CL_SRC = { manual: 'inserita a mano', holiday: 'festività nazionale', technogym: 'avviso del centro' };
const fmtDayL = d => new Date(d + 'T12:00:00').toLocaleDateString('it-IT', { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric' });
async function closuresCard(el) {
  if (!el) return;
  let r;
  try { r = await api('/closures'); } catch (e) { el.innerHTML = `<div class="msg err">${esc(e.message)}</div>`; return; }
  const edit = r.canEdit;
  const when = c => `${fmtDayL(c.from)}${c.to && c.to !== c.from ? ' → ' + fmtDayL(c.to) : ''}${c.startTime || c.endTime ? ` · ${esc(c.startTime || '00:00')}–${esc(c.endTime || '24:00')}` : ''}`;
  // una chiusura come negli avvisi del centro dell'app: riquadro data (mese in alto, giorno grande; rosso per le festività),
  // motivo, quando, chip di origine e delle lezioni ferme
  const SRC_ICON = { manual: ICON.pencil, holiday: ICON.flag, technogym: ICON.speaker };
  const tile = c => { const d = new Date(c.from + 'T12:00:00'); return `<div class="dtile${c.source === 'holiday' ? ' hol' : ''}" aria-hidden="true"><span class="m">${d.toLocaleDateString('it-IT', { month: 'short' }).replace('.', '')}</span><span class="d">${d.getDate()}</span></div>`; };
  const row = c => `<div class="clo">${tile(c)}<div class="cbody"><div class="ctitle">${esc(c.note || i18n.t('Centro chiuso'))}</div>
    <div class="cline">${when(c)}${c.startTime || c.endTime ? '' : ' · ' + i18n.t('tutto il giorno')}</div>
    <div class="cfoot"><span class="ichip">${SRC_ICON[c.source] || ICON.pencil}<span class="cap">${i18n.t(CL_SRC[c.source] || c.source)}</span></span>${c.affected ? `<span class="ichip">${ICON.pause}${c.affected} ${i18n.t(c.affected === 1 ? 'lezione ferma' : 'lezioni ferme')}</span>` : ''}${edit ? `<button class="${c.source === 'holiday' ? 'small' : 'danger'}" style="margin-left:auto" data-cdel="${esc(c.id)}">${c.source === 'holiday' ? i18n.t('Segna aperto') : i18n.t('Elimina')}</button>` : ''}</div></div></div>`;
  // le festività oltre i prossimi 60 giorni (senza lezioni ferme) stanno in un elenco richiudibile
  const horizon = new Date(Date.now() + 60 * 864e5).toISOString().slice(0, 10);
  const near = r.closures.filter(c => c.source !== 'holiday' || c.from <= horizon || c.affected), later = r.closures.filter(c => !near.includes(c));
  const today = new Date(); const iso = d => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
  el.innerHTML = `<p class="mut" style="margin-top:0">${i18n.t('Nei giorni di chiusura il gateway non prova a prenotare: le lezioni seguite restano ferme come «Centro chiuso» e ripartono da sole se la chiusura viene tolta. Le festività nazionali italiane sono chiuse in automatico; se il centro quel giorno apre, segnala aperta.')}</p>
    ${r.closures.length ? `<div class="cards">${near.map(row).join('')}</div>
      ${later.length ? `<details class="more"><summary>${i18n.t('Altre festività nazionali')} (${later.length})</summary><div class="cards">${later.map(row).join('')}</div></details>` : ''}` : `<div class="cards"><p class="mut">${i18n.t('Nessuna chiusura in programma.')}</p></div>`}
    ${r.openHolidays && r.openHolidays.length ? `<p class="mut note" style="margin-top:12px">${i18n.t('Festività in cui il centro è aperto:')} ${r.openHolidays.map(h => `${fmtDayL(h.date)} (${esc(h.name)})${edit ? ` <button class="small" data-creo="${esc(h.date)}">${i18n.t('Richiudi')}</button>` : ''}`).join(' · ')}</p>` : ''}
    ${edit ? `<div class="card" style="margin-top:16px"><h2>${i18n.t('Aggiungi chiusura')}</h2><div class="grid">
      <div><label>${i18n.t('Dal')}</label><input id="cl-f" type="date" min="${iso(today)}" value="${iso(today)}"></div>
      <div><label>${i18n.t('Al (vuoto = un giorno)')}</label><input id="cl-t" type="date" min="${iso(today)}"></div>
      <div><label>${i18n.t('Dalle (vuoto = tutto il giorno)')}</label><input id="cl-s" type="time"></div>
      <div><label>${i18n.t('Alle')}</label><input id="cl-e" type="time"></div>
      <div style="grid-column:1/-1"><label>${i18n.t('Motivo')}</label><input id="cl-n" maxlength="120" placeholder="${i18n.t('es. Club chiuso per manutenzione')}"></div>
    </div><div id="cl-m"></div><p style="margin-bottom:0"><button class="primary" id="cl-add">${i18n.t('Aggiungi chiusura')}</button></p></div>` : `<p class="mut note" style="margin-top:12px">${i18n.t('Le chiusure le cambia l\'amministratore.')}</p>`}`;
  el.querySelectorAll('[data-cdel]').forEach(b => b.onclick = async () => {
    const hol = b.dataset.cdel.startsWith('holiday-');
    if (!confirm(i18n.t(hol ? 'Segnare il centro aperto in questa festività? Il gateway tornerà a prenotare quel giorno.' : 'Togliere questa chiusura? Le lezioni ferme tornano in prenotazione.'))) return;
    try { await api('/closures/' + encodeURIComponent(b.dataset.cdel), { method: 'DELETE' }); closuresCard(el); } catch (e) { alert(e.message); }
  });
  el.querySelectorAll('[data-creo]').forEach(b => b.onclick = async () => { try { await api('/closures', { method: 'POST', body: { from: b.dataset.creo } }); closuresCard(el); } catch (e) { alert(e.message); } });
  if ($('#cl-add')) $('#cl-add').onclick = async () => {
    try { await api('/closures', { method: 'POST', body: { from: $('#cl-f').value, to: $('#cl-t').value, startTime: $('#cl-s').value, endTime: $('#cl-e').value, note: $('#cl-n').value } }); closuresCard(el); }
    catch (e) { msg($('#cl-m'), e.message); }
  };
}

/* ---------- vacanze e abbonamenti sospesi (0.2.26): niente prenotazioni per quei profili in quei giorni ---------- */
async function absencesCard(el, badge, editing) {
  if (!el) return;
  let r;
  try { r = await api('/absences'); } catch (e) { el.innerHTML = `<div class="msg err">${esc(e.message)}</div>`; return; }
  const today = new Date(); const iso = d => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
  const now = r.absences.filter(a => a.from <= iso(today));
  if (badge) { badge.hidden = !r.absences.length; badge.className = 'badge ' + (now.length ? 'watching' : ''); badge.textContent = now.length ? i18n.t(now[0].title) : `${r.absences.length} ${i18n.t('in programma')}`; }
  const days = a => Math.round((new Date((a.to || a.from) + 'T12:00:00') - new Date(a.from + 'T12:00:00')) / 864e5) + 1;
  const when = a => `${fmtDayL(a.from)}${a.to && a.to !== a.from ? ' → ' + fmtDayL(a.to) : ''} · ${days(a)} ${i18n.t(days(a) === 1 ? 'giorno' : 'giorni')}`;
  const tile = a => { const d = new Date(a.from + 'T12:00:00'); return `<div class="dtile ${a.kind === 'suspension' ? 'sus' : 'vac'}" aria-hidden="true"><span class="m">${d.toLocaleDateString('it-IT', { month: 'short' }).replace('.', '')}</span><span class="d">${d.getDate()}</span></div>`; };
  const many = r.profiles.length > 1;
  const row = a => `<div class="clo">${tile(a)}<div class="cbody"><div class="ctitle">${i18n.t(a.title)}${a.note ? ' · ' + esc(a.note) : ''}</div>
    <div class="cline">${when(a)}</div>
    <div class="cfoot">${a.kind === 'suspension' ? `<span class="ichip">${ICON.pause}<span class="cap">${i18n.t('abbonamento sospeso')}</span></span>` : `<span class="ichip">${ICON.plane}<span class="cap">${i18n.t('vacanza')}</span></span>`}
      ${many || a.profiles.length > 1 ? a.profiles.map(p => `<span class="ichip">${ICON.people}${esc(p.label)}</span>`).join('') : ''}
      ${a.affected ? `<span class="ichip">${ICON.pause}${a.affected} ${i18n.t(a.affected === 1 ? 'lezione ferma' : 'lezioni ferme')}</span>` : ''}
      <span class="row" style="gap:6px;margin-left:auto"><button class="small" data-aedit="${esc(a.id)}">${i18n.t('Modifica')}</button><button class="danger" data-adel="${esc(a.id)}">${i18n.t('Elimina')}</button></span></div>
    ${a.booked && a.booked.length ? `<div class="msg warn" style="margin:10px 0 0">${i18n.t('Già prenotate in questo periodo: il gateway non le disdice da solo.')}
      ${a.booked.map(b => `<div class="row" style="gap:8px;margin-top:6px"><span style="flex:1">${many ? `<b>${esc(b.profileLabel)}</b> · ` : ''}${esc(b.name)} · ${fmtD(b.start)}</span><button class="small danger" data-unbook="${esc(b.profileId)}|${esc(b.classId)}|${b.partitionDate}">${i18n.t('Disdici')}</button></div>`).join('')}</div>` : ''}
    </div></div>`;
  const ed = editing ? r.absences.find(a => a.id === editing) : null;
  const checked = id => ed ? ed.profileIds.includes(id) : true;
  el.innerHTML = `<p class="mut" style="margin-top:0">${i18n.t('Quando sei in vacanza o hai sospeso l\'abbonamento il gateway non prenota le lezioni di quei profili: restano ferme e ripartono da sole quando il periodo finisce o lo togli. Le lezioni già prenotate restano: disdicile qui se non ci vai.')}</p>
    <div class="cards">${r.absences.length ? r.absences.map(row).join('') : `<p class="mut">${i18n.t('Nessun periodo in programma.')}</p>`}</div>
    <div class="card" style="margin-top:16px" id="ab-form"><h2>${i18n.t(ed ? 'Modifica periodo' : 'Aggiungi periodo')}</h2><div class="grid">
      <div><label>${i18n.t('Dal')}</label><input id="ab-f" type="date" min="${iso(today)}" value="${ed ? ed.from : iso(today)}"></div>
      <div><label>${i18n.t('Al (vuoto = un giorno)')}</label><input id="ab-t" type="date" min="${iso(today)}" value="${ed ? (ed.to || '') : ''}"></div>
      <div><label>${i18n.t('Tipo')}</label><select id="ab-k"><option value="vacation">${i18n.t('In vacanza')}</option><option value="suspension" ${ed && ed.kind === 'suspension' ? 'selected' : ''}>${i18n.t('Abbonamento sospeso')}</option></select></div>
      <div><label>${i18n.t('Nota')}</label><input id="ab-n" maxlength="120" value="${ed ? esc(ed.note || '') : ''}" placeholder="${i18n.t('es. Vacanze di Natale')}"></div>
      ${many ? `<div style="grid-column:1/-1"><label>${i18n.t('Per chi')}</label><div class="row" style="gap:14px">${r.profiles.map(p => `<label style="display:inline-flex;gap:6px;align-items:center;margin:0;font-weight:500"><input type="checkbox" data-abp="${esc(p.id)}" ${checked(p.id) ? 'checked' : ''} style="width:auto">${esc(p.label)}</label>`).join('')}</div></div>` : ''}
    </div><div id="ab-m"></div><p style="margin-bottom:0"><button class="primary" id="ab-save">${i18n.t(ed ? 'Salva modifiche' : 'Aggiungi periodo')}</button>${ed ? ` <button class="small" id="ab-cancel">${i18n.t('Annulla')}</button>` : ''}</p></div>`;
  el.querySelectorAll('[data-adel]').forEach(b => b.onclick = async () => {
    if (!confirm(i18n.t('Togliere questo periodo? Le lezioni ferme tornano in prenotazione.'))) return;
    try { await api('/absences/' + encodeURIComponent(b.dataset.adel), { method: 'DELETE' }); absencesCard(el, badge); } catch (e) { alert(e.message); }
  });
  el.querySelectorAll('[data-aedit]').forEach(b => b.onclick = async () => { await absencesCard(el, badge, b.dataset.aedit); $('#ab-form').scrollIntoView({ behavior: 'smooth', block: 'center' }); });
  el.querySelectorAll('[data-unbook]').forEach(b => b.onclick = async () => {
    const [pid, classId, pd] = b.dataset.unbook.split('|');
    if (!confirm(i18n.t('Disdire questa lezione su mywellness?'))) return;
    b.disabled = true;
    try { await api(`/profiles/${encodeURIComponent(pid)}/unbook`, { method: 'POST', body: { classId, partitionDate: +pd } }); absencesCard(el, badge, editing); } catch (e) { b.disabled = false; alert(e.message); }
  });
  if ($('#ab-cancel')) $('#ab-cancel').onclick = () => absencesCard(el, badge);
  $('#ab-save').onclick = async () => {
    const body = { from: $('#ab-f').value, to: $('#ab-t').value, kind: $('#ab-k').value, note: $('#ab-n').value,
      profileIds: [...el.querySelectorAll('[data-abp]')].filter(c => c.checked).map(c => c.dataset.abp) };
    if (many && !body.profileIds.length) { msg($('#ab-m'), i18n.t('Scegli almeno un profilo.')); return; }
    try {
      const a = await api('/absences' + (ed ? '/' + encodeURIComponent(ed.id) : ''), { method: ed ? 'PUT' : 'POST', body });
      await absencesCard(el, badge);
      if (a.booked && a.booked.length) alert(i18n.t('Attenzione: in questo periodo ci sono lezioni già prenotate. Il gateway non le disdice da solo: trovi il pulsante Disdici sotto il periodo.'));
    } catch (e) { msg($('#ab-m'), e.message); }
  };
}

/* ---------- registro ---------- */
async function log() {
  const names = Object.fromEntries(profiles.map(p => [p.id, p.label]));
  main.innerHTML = `<div class="card"><div class="row">
    <select id="lsel" style="width:auto"><option value="">Tutti i profili</option>${profiles.map(p => `<option value="${p.id}" ${p.id === currentProfile ? 'selected' : ''}>${esc(p.label)}</option>`).join('')}</select>
    <select id="llev" style="width:auto"><option value="">Tutti i livelli</option><option value="success">Successi</option><option value="warn">Avvisi</option><option value="error">Errori</option></select>
    <span class="sp"></span><button class="small" id="rf">Aggiorna</button></div><div id="loglist" class="log" style="margin-top:12px"></div></div>`;
  const myView = viewId;
  if (bellLevel) { $('#llev').value = bellLevel; bellLevel = ''; } // aperto dalla campanella: solo avvisi o solo errori
  const load = async () => {
    const pid = $('#lsel').value, lev = $('#llev').value;
    let lines; try { lines = await api('/log?limit=500' + (pid ? '&profile=' + pid : '')); } catch (e) { return; }
    if (!stillHere(myView)) return;
    markLogSeen(); refreshBell();
    lines = lines.filter(l => !lev || l.level === lev);
    $('#loglist').innerHTML = lines.map(l => `<div><span class="mut">${fmtD(l.time)}</span> <span class="lv-${l.level}">●</span> ${l.profileId ? `<b>${esc(names[l.profileId] || '')}</b> ` : ''}${esc(l.text)}</div>`).join('') || '<p class="mut">Nessuna attività.</p>';
  };
  $('#lsel').onchange = load; $('#llev').onchange = load; $('#rf').onclick = load; load();
  autoRefresh(myView, load); window.__refreshNow = () => stillHere(myView) && load();
}

render();
