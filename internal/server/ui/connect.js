// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo apps' connect page (connect.html, docs/app.md): the
// servers the app keeps, sorted by the name shown, each probed at its LAN
// and its remote address, marked where the app holds a session, and
// opened in the app by a tap, the app asking for the fingerprint first
// where a login is kept; the list's ☰ in the header (the app's version,
// Add server…, Sign out of all, Forget all stored credentials, App
// settings, Exit); the servers discovery finds and an address
// typed, probed before they are added, in a card shown while the list is
// empty or from the ☰; the fingerprint sheet of a self-signed
// certificate; a server's settings with Open at start, its session, its
// certificate, its login by fingerprint with Store login, which asks for
// the password in the page's dialog where the server asks for it first,
// and the keys and
// sessions of the phone's left valid there, and the row's sign-in icon
// that opens its sign-in card; the app's
// own settings, its appearance; a server's settings or App settings open at
// the start where a server's ☰ asked for them; a server whose page failed
// to load said not to answer; Back, which the app sends as an event while
// the page has told it that something is open, and which closes the layers
// in turn, the topmost first (syncBack, closeTop);
// a pull down in the app, which checks every server again as ↻ does; the
// server on the phone where the app has
// it built in; what an action came to, as a message at the page's foot. Everything
// goes through the app's bridge, window.massimo, whose calls answer with
// promises and whose events arrive as "massimo" events on window; a
// browser has no bridge and sees a line saying that the page is the
// app's. Loaded after i18n.js and components.js, without app.js.
"use strict";

const $ = (id) => document.getElementById(id);

// SEARCH_MS is how long a search for servers on the LAN runs.
const SEARCH_MS = 5000;

// DEFAULT_PORT is serve's port, tried for an address that names none
// (README.md, "Server").
const DEFAULT_PORT = 8099;

// APPEARANCES are the app's appearances (docs/app.md, `settings`), as
// the system's the default.
const APPEARANCES = ["system", "light", "dark"];

// APP_HASH is the page's address's fragment while App settings are open,
// so that the page the app loads again once it took a new appearance
// opens them again; the app loads the page with it from a server's ☰,
// App settings (contract version 5).
const APP_HASH = "#app-settings";

// SETTINGS_HASH is the fragment the app loads the page with from a
// server's ☰, This server's settings (contract version 5): that server's
// settings open at the page's start (openFromAddress).
const SETTINGS_HASH = /^#settings=([A-Za-z0-9_.~-]{1,64})$/;

// UNREACHABLE_HASH is the fragment the app loads the page with where a
// server's page failed to load (contract version 7; AP MobileApp, D108-A):
// that server is probed at the page's start and said not to answer
// (unreachableFromAddress).
const UNREACHABLE_HASH = /^#unreachable=([A-Za-z0-9_.~-]{1,64})$/;

const conn = {
  bridge: null, // window.massimo
  servers: [], // as the app keeps them: {id, name, node, lan, remote, fp, login, login_key, login_bound, clock_off, ask, push, start, session, trusted_at, unrevoked, unended}
  probes: {}, // by server id: {state, url, fingerprint, cert, bind, reveal, appMin, features, error}, the state probing, lan, remote, cert or offline
  probeSeq: {}, // by server id: the latest probe, whose answer alone counts
  seen: {}, // by node: the URL discovery found it at
  moveAsking: false, // the move sheet shows (askMove)
  moveNo: new Set(), // "<id> <url>": a move answered Not now, not asked again until the page loads again
  remoteTried: new Set(), // the ids of the servers whose link was read for a public address this page load (askRemote)
  remoteAsking: false, // the question of a public address shows or waits (askRemote)
  heard: {}, // by node: the name discovery heard for it, "" for none
  found: [], // the servers discovery found that are not in the list: {name, url, node}
  searching: false,
  searchError: "",
  page: null, // the page chosen, "servers", "add" or "app"; null for the first page (firstPage), which a server saved or removed moves
  links: null, // the row of page links (MassimoParts.pageLinks), once drawn
  app: { appearance: "system" }, // the app's settings, as settings() said
  open: null, // the id of the server whose settings are open
  opening: false, // a server being opened, its prompt perhaps shown (openServer)
  panel: null, // their form
  form: null, // its tabs and Connection's form, which MassimoParts.connection draws (ui/src/connection.tsx)
  panels: [], // the panels open, "settings" for a server's (closeTop)
  can: true, // the phone has a strong biometric enrolled, as about() said (Store login)
  version: "", // the app's version, as about() said (the ☰'s first row), "" for none
  menu: null, // the list's ☰ (MassimoParts.menu), once drawn
  toast: {}, // the messages that say a server does not answer, by its id (say), which its probe takes back
  linking: false, // a link an intent carried is being asked about (takeLinks)
  linkWaits: false, // one may wait with the app since it was last asked (takeLinks)
  listed: false, // the list of servers is read: a link may be checked against it
  signingOut: new Map(), // by server id: the running sign-out (signOut; AP AppPages v2.2, Block 32)
  signingOutAll: false, // Sign out of all runs, and waits for those running (signedOutAll)
  lineFailures: new Map(), // by a settings line (its element): the failure failed wrote there, {id, action, takeBack}, for failureGone to take back (AP AppPages v2.2, Block 32, D49-A, D51-A)
  core: null, // the server on the phone's status as the app last gave it (core.status(), the event core), null before it did
  coreFailed: "", // why the app did not give it, where its status could not be read
  coreSeq: 0, // counts the statuses the card was drawn from, so that a reading that was overtaken is dropped (readCore)
  coreOwn: {}, // the one value of the card a call is saving, shown meanwhile: {mode}, {boot} or {lan}
  coreBusy: false, // a change of the card is being sent (coreSet)
  coreAsking: false, // "always" is being asked about (onCoreMode)
};

// back is what the page last told the app (backOpen, contract version 10;
// AP AppPages v1.1, Block 3): whether anything is open that Back closes
// (anyOpen). While it is true the app's back callback is on and sends the
// event back (onBack), which closes the top layer; while it is false Back
// leaves the app; null before the first telling, which each load makes, so
// that a state the app kept from the page before is told over. The page
// keeps no history entry of its own.
const back = { told: null };

// theBridge is the app's bridge on this page, null in a browser.
function theBridge() {
  const b = window.massimo;
  return b && typeof b.servers === "function" && typeof b.probe === "function" ? b : null;
}

function serverById(id) {
  return conn.servers.find((s) => s.id === id) || null;
}

// can reports whether the app's bridge has a call of contract version 3
// or later (docs/app.md): the page tests for what it uses.
function can(name) {
  return !!conn.bridge && typeof conn.bridge[name] === "function";
}

// say shows what an action on the list or the add form came to as a
// message at the page's foot (showToast of components.js), of kind,
// "success" where not given: "error" for what failed, "warning" where a key
// or a session stays valid or listed and the user may act, "info" where the
// app ends it later by itself. server is the id of the server the message
// says does not answer: a newer one of the same server takes its place, and
// its probe takes it back once the server answers (probeServer).
function say(text, { kind = "success", server = null } = {}) {
  const toast = showToast(text, { kind, key: server ? "unreachable|" + server : undefined });
  if (server) conn.toast[server] = toast;
}

// takeBack takes away the message that says the server id does not answer.
function takeBack(id) {
  if (conn.toast[id]) conn.toast[id].cancel();
  delete conn.toast[id];
}

// --- addresses ----------------------------------------------------------

// parseURL makes a server's address of a URL: http or https, a host, no
// user, no query, ending in /; null for anything else.
function parseURL(s) {
  let u;
  try {
    u = new URL(s);
  } catch (e) {
    return null;
  }
  if ((u.protocol !== "https:" && u.protocol !== "http:") || !u.hostname || u.username || u.password) return null;
  u.search = "";
  u.hash = "";
  if (!u.pathname.endsWith("/")) u.pathname += "/";
  return u.href;
}

// addressURLs are the URLs an address typed is probed at, in the order
// in which the first answer wins (docs/app.md, "How the page uses it"):
// a URL as it is, host:port by HTTPS and then HTTP, a host alone at the
// usual ports and then at serve's.
function addressURLs(text) {
  const s = text.trim();
  if (/^[a-z][a-z0-9+.-]*:\/\//i.test(s)) {
    const u = parseURL(s);
    return u ? [u] : [];
  }
  const m = /^(\[[0-9a-f:.]+\]|[^\s/:?#[\]@]+)(?::(\d{1,5}))?(\/[^\s?#]*)?$/i.exec(s);
  if (!m) return [];
  const at = (scheme, port) => parseURL(scheme + "://" + m[1] + (port ? ":" + port : "") + (m[3] || "/"));
  const urls = m[2] ? [at("https", m[2]), at("http", m[2])] : [at("https"), at("http"), at("https", DEFAULT_PORT), at("http", DEFAULT_PORT)];
  return [...new Set(urls.filter(Boolean))];
}

// hostOf is the host and port of an address, for the page to show.
function hostOf(url) {
  try {
    return new URL(url).host;
  } catch (e) {
    return url || "";
  }
}

// isPrivateHost reports whether a host is on the home network: the
// private IPv4 ranges (RFC 1918), loopback, link-local, IPv6 unique
// local and link-local addresses, a .local name or a name without a dot.
function isPrivateHost(host) {
  const h = String(host).toLowerCase().replace(/^\[|\]$/g, "");
  if (h === "localhost" || h.endsWith(".local") || (!h.includes(".") && !h.includes(":"))) return true;
  const v4 = /^(\d+)\.(\d+)\.\d+\.\d+$/.exec(h);
  if (v4) {
    const a = Number(v4[1]);
    const b = Number(v4[2]);
    return a === 10 || a === 127 || (a === 172 && b >= 16 && b <= 31) || (a === 192 && b === 168) || (a === 169 && b === 254);
  }
  if (h.includes(":")) return h === "::1" || /^f[cd]/.test(h) || /^fe[89ab]/.test(h);
  return false;
}

// plainOutside reports a plain-HTTP address outside the home network,
// where anyone on the way reads the sign-in and can change the page.
function plainOutside(url) {
  try {
    const u = new URL(url);
    return u.protocol === "http:" && !isPrivateHost(u.hostname);
  } catch (e) {
    return false;
  }
}

// plainHTTP reports an address of plain HTTP, the home network's included,
// where the app makes no key and sends none (AP ServerTrust, D26-A, D27-A:
// Kotlin Origins.keyAllowed); an address it cannot read counts as one.
function plainHTTP(url) {
  try {
    return new URL(url).protocol !== "https:";
  } catch (e) {
    return true;
  }
}

// hasCA reports a server that has shown a CA, the app holding its key,
// confirmed or learned (AP ServerTrust): never reached over plain HTTP.
function hasCA(s) {
  return !!(s && (s.ca_fingerprint || s.ca_learned));
}

// serviceURL is the address of a server discovery found.
function serviceURL(svc) {
  const host = String(svc.host || "");
  return parseURL((svc.tls ? "https" : "http") + "://" + (host.includes(":") ? "[" + host + "]" : host) + ":" + Number(svc.port) + "/");
}

// --- the servers ----------------------------------------------------------

async function loadServers() {
  try {
    conn.servers = (await conn.bridge.servers()) || [];
  } catch (e) {
    conn.servers = [];
    say(t("connect.loadFailed", { error: e.message }), { kind: "error" });
  }
}

// keepServer puts a server as the app saved it in the list.
function keepServer(saved) {
  const i = conn.servers.findIndex((s) => s.id === saved.id);
  if (i >= 0) conn.servers[i] = saved;
  else conn.servers.push(saved);
  return saved;
}

// certOf is what a probe result tells of the certificate at its address
// (docs/app.md, "A probe result"), null for plain HTTP.
function certOf(r) {
  if (!r || !r.fingerprint) return null;
  return {
    fingerprint: r.fingerprint,
    self_signed: !!r.self_signed,
    subject: String(r.subject || ""),
    issuer: String(r.issuer || ""),
    names: Array.isArray(r.names) ? r.names.map(String) : [],
    not_before: String(r.not_before || ""),
    not_after: String(r.not_after || ""),
    // the box's CA, where it signed the certificate (contract version 11)
    ca: String(r.ca || ""),
    ca_names: Array.isArray(r.ca_names) ? r.ca_names.concat(r.ca_addresses || []).map(String) : [],
    ca_excluded: Array.isArray(r.ca_excluded) ? r.ca_excluded.map(String) : [],
  };
}

// APP_NEEDS are the features of a server's /healthz that this app needs of it, by name, which a server must list for the app to say
// nothing of it (AP AppPages v1.4, Block 22, D30-A). The app names a feature when it starts to need one; none today.
const APP_NEEDS = [];

// versionNote is what a server's last answer says cannot work with this app: old, where the app's contract number (massimo.version)
// is below the answer's app_contract.min, and lacks, the features of APP_NEEDS the answer's list does not hold. It only shows a
// message (the unsigned /healthz is no proof) and blocks nothing; an answer that did not come says nothing.
function versionNote(p) {
  const answered = p && (p.state === "lan" || p.state === "remote");
  const number = conn.bridge && typeof conn.bridge.version === "number" ? conn.bridge.version : null;
  const lacks = answered ? APP_NEEDS.filter((name) => !p.features || !Object.prototype.hasOwnProperty.call(p.features, name)) : [];
  return { old: !!answered && number !== null && p.appMin > number, lacks };
}

// probeState reads a server's probe: the first address that answered
// with the server's node, the LAN one first, with its certificate and the
// server's version (AP MobileApp v1.7, D163-A); else a certificate that is
// not the one trusted, with its fingerprint; else another server that
// answers at an address with a node of its own, its node and version
// (D164-C, F50), which the user may take on (takeOn): an answer without a
// node has none to take, and is none; else nothing.
// A server with a CA, pinned or learned, is never reached over plain
// HTTP (AP ServerTrust, D3-A): a plain address's answer counts for nothing.
// url is what a tap opens, and send, where the calls go that take what
// the app holds there, the same address; reveal is the password_reveal of
// that address's own answer (AP AppPages v1.4, Block 18), which the password
// dialog's eye follows (askPassword): never stored, only this probe's. asked
// are the addresses the page had probed: a result at another is one of the
// box's in the home network that the app learned of (AP ServerTrust, D45-A).
function probeState(s, probed, asked) {
  const results = hasCA(s) ? probed.filter((r) => !(r && r.ok && plainHTTP(r.moved_to || r.url))) : probed;
  const answered = results.filter((r) => r && r.ok && (!s.node || r.node === s.node));
  // moved_to: the address a redirect led to, which answered and is opened
  const at = (r) => r.moved_to || r.url;
  const r = answered[0];
  if (r) {
    // bind: the server can bind a login to the phone (healthz's feature key_proof; AP MobileApp v1.7, Block 22)
    return { state: r.url === s.lan || !asked.includes(r.url) ? "lan" : "remote", url: at(r), send: at(r), cert: certOf(r), bind: r.key_proof === true, version: String(r.version || ""), reveal: r.password_reveal === true,
      // app_contract.min and the features of the answer (AP AppPages v1.4, Block 22): they only show a message, versionNote
      appMin: Number.isInteger(r.app_min) && r.app_min > 0 ? r.app_min : 0, features: r.features && typeof r.features === "object" ? r.features : {} };
  }
  const cert = results.find((r) => r && r.trusted === false && r.fingerprint);
  if (cert) {
    return { state: "cert", url: cert.moved_to || cert.url, fingerprint: cert.fingerprint, ca: String(cert.ca || ""), from: cert.moved_to ? cert.url : "" };
  }
  const other = results.find((r) => r && r.ok && typeof r.node === "string" && r.node);
  if (other) return { state: "other", url: other.url, node: other.node, version: String(other.version || "") };
  const failed = results.find((r) => r && r.error);
  return { state: "offline", error: failed ? failed.error : "" };
}

// probeServer probes a server at its two addresses with its pinned
// fingerprint, and keeps what it found; a later probe of the same
// server wins over one still running. A server that answers takes back
// the message that said it does not, and has the session the app holds
// for it checked there (checkSession).
async function probeServer(s) {
  if (!s) return;
  const seq = (conn.probeSeq[s.id] || 0) + 1;
  conn.probeSeq[s.id] = seq;
  // what the last probe found, kept while this one runs: its state (shownDown) and all of it (seenProbe)
  const prev = conn.probes[s.id];
  const last = prev && prev.state === "probing" ? prev.last : prev;
  conn.probes[s.id] = { state: "probing", was: last ? last.state : undefined, last };
  renderServers();
  const urls = [s.lan, s.remote].filter(Boolean);
  let results = [];
  try {
    results = urls.length ? (await conn.bridge.probe(urls, s.fp || "", s.id)) || [] : [];
  } catch (e) {
    results = [{ ok: false, error: e.message }];
  }
  if (conn.probeSeq[s.id] !== seq) return;
  // the app may have pinned the server's CA or saved the address it moved to: the list read again
  if (results.some((r) => r && (r.moved_to || (r.ok && r.ca && r.ca !== s.ca_fingerprint)))) {
    await loadServers();
    if (conn.probeSeq[s.id] !== seq) return;
  }
  // the record as it is now: the probe may have pinned the CA
  const p = probeState(serverById(s.id) || s, results, urls);
  conn.probes[s.id] = p;
  const answers = p.state === "lan" || p.state === "remote";
  if (answers) takeBack(s.id);
  renderServers();
  if (answers) checkSession(s.id, p.send, seq);
  maybeMoveLan(serverById(s.id));
}

// checkSession asks the app who the session it holds for a server is,
// checked at the address its probe found (session, docs/app.md), the
// app posting the server's revoke codes there first (contract version 6):
// the row's badge and the settings' line follow; a session the server
// refused the app has forgotten. A call that fails leaves what the app
// said before; a newer probe's check alone counts.
async function checkSession(id, url, seq) {
  if (!can("session")) return;
  let user;
  try {
    user = (await conn.bridge.session(id, url)) || null;
  } catch (e) {
    return;
  }
  const s = serverById(id);
  if (!s || conn.probeSeq[id] !== seq) return;
  // a code the server took ends its entry: the list read again, so that
  // its line goes (a session found reads it again below, which the keys it
  // revokes need too)
  if (hasPending(s)) {
    await loadServers();
    renderServers();
    return;
  }
  // a user found: the list read again, as the app now holds the session and what it may do (`capabilities`, AP AppPages v1.4,
  // Block 20, D32-A), which a fresh process has none of until its first check; a role changed since the last check shows too.
  // Reading the list starts no probe, so no check follows this one.
  if (user) {
    await loadServers();
    if (conn.probeSeq[id] !== seq) return;
    renderServers();
    askRemote(id, url);
    return;
  }
  if ((s.session || null) === user) return;
  s.session = user;
  renderServers();
}

function probeAll() {
  return Promise.all(conn.servers.map(probeServer));
}

// moveableLan reports whether url may become s's LAN address without
// weakening the server: a private host's; http where its saved lan is
// http itself (the owner's choice of 2026-12-11: plain at home beside a
// TLS proxy outside; a pin covers only https), else only where it has no
// pin and no https address; https with its pinned certificate where it
// has one and no CA, the app's own check where it has one; and it
// answered with the server's node, with no redirect on the way.
async function moveableLan(s, url) {
  let u;
  try {
    u = new URL(url);
  } catch (e) {
    return false;
  }
  const https = u.protocol === "https:";
  if (!isPrivateHost(u.hostname)) return false;
  const lanPlain = String(s.lan || "").startsWith("http://");
  // a plain announcement moves no address of a server with a CA (AP ServerTrust, D3-A)
  if (!https && hasCA(s)) return false;
  if (!https && !lanPlain && (s.fp || [s.lan, s.remote].some((a) => String(a || "").startsWith("https://")))) return false;
  const pin = https ? s.fp || "" : "";
  let r;
  try {
    [r] = (await conn.bridge.probe([url], pin, s.id)) || [];
  } catch (e) {
    return false;
  }
  return !!r && r.ok === true && !r.moved_to && r.node === s.node && (!pin || !!s.ca_fingerprint || r.fingerprint === pin);
}

// maybeMoveLan takes the address discovery found a saved server at as
// its LAN address, where the one it had did not answer: a LAN address
// that changed is found again, where moveableLan allows it. The move goes
// to the server as it is saved once that probe answered, and only while
// its LAN address, pin and node are as they were and it still does not
// answer there. A pinned server moves at once to an https address, its
// certificate or CA proving it; any other move waits for the user's tap
// (askMove, H7-move: A), a pinned server's to http too, which its pin
// does not cover.
async function maybeMoveLan(s) {
  const url = s && s.node && conn.seen[s.node];
  const p = (s && conn.probes[s.id]) || {};
  if (!url || url === s.lan || (p.state !== "offline" && p.state !== "remote")) return;
  const proven = !!(s.ca_fingerprint || s.fp) && url.startsWith("https://");
  if (!proven && (conn.moveAsking || conn.moveNo.has(s.id + " " + url))) return;
  if (!(await moveableLan(s, url))) return;
  const now = serverById(s.id);
  const q = (now && conn.probes[now.id]) || {};
  if (!now || now.lan !== s.lan || now.fp !== s.fp || now.node !== s.node || conn.seen[now.node] !== url) return;
  if (q.state !== "offline" && q.state !== "remote") return;
  if (hasCA(now) && plainHTTP(url)) return; // the CA came while the address was asked
  if (proven) saveMove(now, url);
  else askMove(now, url);
}

// saveMove saves url as s's LAN address and probes it there.
function saveMove(s, url) {
  conn.bridge
    .save(Object.assign({}, s, { lan: url }))
    .then((saved) => probeServer(keepServer(saved)))
    .catch(() => {});
}

// --- the sheets' queue (AP AppPages v2.2, Block 33) ---------------------------

// The three sheets (fp-dialog, move-dialog, link-dialog) are asked one at a
// time: a sheet asked while one is asked or open waits in this queue, in the
// order asked, and opens when the open one has closed, whichever way, its
// ask settling as it always did. Every ask's promise settles. The open sheet
// shows what waits (paintSheets). The move sheet never queues: askMove does
// not ask while a sheet is asked, open or waiting.
const sheets = {
  active: false, // a sheet is asked: from its turn until its promise settled
  id: "", // the open sheet's dialog id
  waiting: [], // {id, show, resolve, reject}, in the order asked
  joined: 0, // the asks that had to wait, which the frames pulse for
};

// inSheets asks the sheet id, show being the function that draws it and
// shows it, returning its promise; it is called at the sheet's turn, at once
// where no sheet is asked. An error of show reaches the caller of inSheets.
function inSheets(id, show) {
  return new Promise((resolve, reject) => {
    sheets.waiting.push({ id, show, resolve, reject });
    nextSheet();
    if (sheets.waiting.length) sheets.joined++; // it waits: the frames pulse
    paintSheets();
  });
}

// nextSheet opens the next sheet that waits, where none is asked.
function nextSheet() {
  if (sheets.active || !sheets.waiting.length) return;
  const next = sheets.waiting.shift();
  sheets.active = true;
  sheets.id = next.id;
  const done = (settle, v) => {
    sheets.active = false;
    sheets.id = "";
    settle(v);
    nextSheet();
    paintSheets();
    syncBack(); // what anyOpen held open while the sheets changed over is told as it is now
  };
  try {
    next.show().then((v) => done(next.resolve, v), (e) => done(next.reject, e));
  } catch (e) {
    done(next.reject, e);
  }
}

// paintSheets shows the open sheet how many wait behind it: the frames and
// the line (MassimoParts.sheetWaiting), none on the others; the frames pulse
// for each ask that joined the queue (sheets.joined), not for a sheet that
// opens while others wait.
function paintSheets() {
  const parts = window.MassimoParts;
  if (!parts || typeof parts.sheetWaiting !== "function") return;
  const n = sheets.waiting.length;
  for (const id of ["fp-dialog", "move-dialog", "link-dialog"]) {
    const mine = id === sheets.id ? n : 0;
    parts.sheetWaiting($(id.replace("-dialog", "-wait")), mine, mine ? tn("connect.sheetWaits", mine) : "", sheets.joined);
  }
}

// askMove asks whether a server takes the LAN address discovery found it
// at, which no pinned certificate proves its own, only the node it
// answered with (the move sheet). One sheet at a time, and none
// while another sheet is asked or shows, or waits (the sheets' queue): such
// a move is dropped, and never queues (AP AppPages v2.2, Block 33), asked at
// the server's next probe (probeServer), as a network event, ↻ or a search
// brings it. Not now, Escape and Back change nothing, and the same
// address is not asked again for the server until the page loads again;
// Use it saves it, where the server, its LAN address, pin and node are
// still as they were.
async function askMove(s, url) {
  const key = s.id + " " + url;
  if (conn.moveAsking || conn.moveNo.has(key) || sheets.active || sheets.waiting.length || document.querySelector("dialog[open]")) return;
  conn.moveAsking = true;
  let yes;
  try {
    yes = await inSheets("move-dialog", () => moveSheet(s, url));
  } finally {
    conn.moveAsking = false;
  }
  if (!yes) {
    conn.moveNo.add(key);
    return;
  }
  const now = serverById(s.id);
  if (!now || now.lan !== s.lan || now.fp !== s.fp || now.node !== s.node || (hasCA(now) && plainHTTP(url))) return;
  saveMove(now, url);
}

// moveSheet shows the move sheet for s and the address found, and
// resolves true at Use it. While it shows, Back closes it as Not now
// does (syncBack, closeTop).
async function moveSheet(s, url) {
  const text = s.lan
    ? t("connect.moveText", { found: hostOf(url), saved: hostOf(s.lan) })
    : t("connect.moveTextNone", { found: hostOf(url) });
  return (await askSheet({ title: t("connect.moveTitle", { name: s.name }), text, yes: t("connect.moveYes"), no: t("connect.moveNo") })) === "yes";
}

// askSheet shows the move sheet, a title, a text and two buttons, [what]'s
// {title, text, yes, no}, and resolves "yes" or "no" for the button pressed,
// "" for Escape or Back, which close it as the No button does without an
// answer; the buttons' words are the move sheet's again once it closed.
function askSheet(what) {
  const dlg = $("move-dialog");
  $("move-title").textContent = what.title;
  $("move-text").textContent = what.text;
  $("move-yes").textContent = what.yes;
  $("move-no").textContent = what.no;
  return new Promise((resolve) => {
    let answer = "";
    $("move-yes").onclick = () => {
      answer = "yes";
      dlg.close();
    };
    $("move-no").onclick = () => {
      answer = "no";
      dlg.close();
    };
    dlg.onclose = () => {
      $("move-yes").onclick = null;
      $("move-no").onclick = null;
      dlg.onclose = null;
      $("move-yes").textContent = t("connect.moveYes");
      $("move-no").textContent = t("connect.moveNo");
      resolve(answer);
      syncBack();
    };
    dlg.showModal();
    $("move-no").focus();
    syncBack(); // Back closes the sheet as its No does (closeTop)
  });
}

// askRemote asks the user once whether a server added from the LAN, which has no
// public address, also takes the one its link lists, when away from home (AP
// ServerTrust v1.4, Block 13, D57-B). The app reads the link over the session it
// holds (remoteOffer) and offers the one public https address it lists, none
// where the server has one, the link lists none or several, or the user said No
// to it; the question names the host as the app dials it, and in its own
// letters beside it where it has others. The address is used after Yes alone:
// the app saves it as the server's remote address and learns its home
// addresses (remoteAnswer), which it does for the address it offered alone; No
// keeps that it was declined, so that it is not asked again; Escape and Back
// answer nothing, and it is asked again when the page loads again. One link is
// read for a server each page load. As the move sheet, the question never
// queues: where a sheet is asked, open or waiting, or another dialog is open, or
// another server's question shows, nothing is asked, and the server's turn
// comes at a later check (remoteTried forgets it).
async function askRemote(id, url) {
  if (!can("remoteOffer") || !can("remoteAnswer") || conn.remoteTried.has(id) || sheetsBusy()) return;
  const s = serverById(id);
  if (!s || s.remote || !String(url).startsWith("https://")) return;
  conn.remoteTried.add(id);
  let offer;
  try {
    offer = await conn.bridge.remoteOffer(id, url);
  } catch (e) {
    conn.remoteTried.delete(id); // the next check reads the link again
    return;
  }
  if (!offer || !offer.address || !offer.host) return;
  const now = serverById(id);
  if (!now || now.remote) return;
  if (now.node !== s.node) {
    conn.remoteTried.delete(id); // another node took the place: the new one is asked at a later check
    return;
  }
  if (sheetsBusy()) {
    conn.remoteTried.delete(id); // asked at a later check, once the question or the sheet shown is answered
    return;
  }
  let text = t("connect.remoteText", { host: offer.host });
  if (offer.unicode) text += " " + t("connect.remoteIdn", { host: offer.host, unicode: offer.unicode });
  conn.remoteAsking = true;
  let answer;
  try {
    answer = await inSheets("move-dialog", () => {
      // at the sheet's turn the server must still be as it was offered for
      const cur = serverById(id);
      if (cur && !cur.remote && cur.node !== s.node) conn.remoteTried.delete(id); // asked at a later check, as the node it is now
      if (!cur || cur.remote || cur.node !== s.node) return Promise.resolve("");
      return askSheet({ title: t("connect.remoteTitle", { name: cur.name }), text, yes: t("connect.remoteYes"), no: t("connect.remoteNo") });
    });
  } finally {
    conn.remoteAsking = false;
  }
  if (answer !== "yes" && answer !== "no") return;
  try {
    const saved = await conn.bridge.remoteAnswer(id, offer.address, answer === "yes", url);
    if (saved) await probeServer(keepServer(saved));
  } catch (e) {
    say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
  }
}

// sheetsBusy reports whether a question of a public address may not be put now: another server's is asked, from the moment its
// link was read until it is answered (the links of two servers may be read at once, and the first to be read asks), a sheet is
// asked or waits (the sheets' queue), or a dialog is open, as askMove asks it.
function sheetsBusy() {
  return conn.remoteAsking || sheets.active || sheets.waiting.length > 0 || !!document.querySelector("dialog[open]");
}

// rowBadge is a badge as the row's head takes it, data (MassimoParts.serverHead).
function rowBadge(text, kind) {
  return { kind, text };
}

// stateBadge says what a server's probe found, as a badge's data.
function stateBadge(state) {
  switch (state) {
    case "lan":
      return rowBadge(t("connect.state.lan"), "ok");
    case "remote":
      return rowBadge(t("connect.state.remote"), "ok");
    case "cert":
      return rowBadge(t("connect.state.cert"), "warn");
    case "other":
      return rowBadge(t("connect.state.other"), "warn");
    case "offline":
      return rowBadge(t("connect.state.offline"), "bad");
    default:
      return rowBadge(t("connect.state.probing"), "mode");
  }
}

// ASKS are the choices of when the fingerprint is asked (docs/app.md,
// "The login by fingerprint"), "start" the app's default.
const ASKS = ["return", "start", "logout"];

// shownName is the name a server is shown by: its name, else the host of
// its address.
function shownName(s) {
  return s.name || hostOf(s.lan || s.remote);
}

// savedAt names the addresses a saved server is kept at, the public one
// first, as "known, not changed" says them (AP ServerTrust, Block 16, D67-A).
function savedAt(s) {
  return [s.remote, s.lan].filter(Boolean).join(", ");
}

// byName are the servers in the order the list shows them (AP MobileApp,
// D95-A): by the name shown, in the collation of the page's language, case
// and accents ignored and numbers by their value, "server 9" before
// "server 10"; the order the app keeps them in stays as it is.
function byName(servers) {
  const c = new Intl.Collator(i18n.lang, { sensitivity: "base", numeric: true });
  return [...servers].sort((a, b) => c.compare(shownName(a), shownName(b)));
}

// rowMenus are the heads of the rows (MassimoParts.serverHead), by row.
const rowMenus = new WeakMap();

// serverRow is a server's row, wired by its id: a tap opens the server,
// the app asking for the fingerprint first where a login is kept, as its
// rule says (open, contract version 5); a long press (the context menu)
// opens the row's ⋯ (AP AppPages v1.2, Block 12; the row's head is the
// shared list row's, Block 14), whose items open the
// server as the tap does or at its sign-in card ({signIn: true}), sign
// out, forget the login, open the settings at a tab or remove the server.
function serverRow(id) {
  const li = fromTemplate("tpl-server");
  li.dataset.id = id;
  const host = li.querySelector(".server-head");
  const menu = window.MassimoParts.serverHead(host, {
    tap: () => openServer(id),
    open: () => menu.run(() => openServer(id)),
    signIn: () => menu.run(() => openServer(id, { signIn: true })),
    page: (hash) => menu.run(() => openServer(id, undefined, hash)),
    signOut: () => menu.run(() => signOut(id, null, null)),
    forget: () => turnOff(id, null, null, menu),
    tab: (tab) => toggleSettings(id, tab),
    remove: () => askRemove(id, menu),
    leaveTo: () => {
      const link = document.querySelector(`#page-links .page-link[data-view="${pageNow()}"]`);
      return conn.servers.length ? [menuButton(), link] : [link, menuButton()]; // the Add card's link where the list is empty now
    },
  });
  rowMenus.set(li, menu);
  // a long press on the row's button (not on the ⋯, nor on the settings under the head)
  host.addEventListener("contextmenu", (ev) => {
    if (!ev.target.closest(".server-open")) return;
    ev.preventDefault();
    menu.open();
  });
  return li;
}

// rowMenuState says what a server's ⋯ holds (serverhead.tsx, D21-A): where a
// login is kept or a session held, Open as the session's user, else the
// login's, its icon saying how Open goes, which the app's rule answers
// (`opening`, within contract version 10: ask, login and trade ask for the
// fingerprint first, open opens at once with the kept login's key or the
// session held); an app before it gives none, and the item has no icon.
// The app's tap then makes two exceptions by the address it opens, which
// the app cannot know when it lists the servers (the probe chose it):
// over any plain HTTP, the home network's included, the key is not sent
// (D36-A, AP ServerTrust D26-A), so that a login opens the card with no
// prompt (no icon) and a trade opens the page at once with the session held. A login kept before binding at a
// server that can bind (D155-C) also opens the card with no prompt; the
// page cannot tell, and shows the fingerprint. Sign out is drawn off while a
// sign-out of the server runs, and while Sign out of all does (AP AppPages
// v2.2, Block 32, D44-A).
function rowMenuState(s) {
  const user = s.session || s.login || "";
  const p = conn.probes[s.id] || {};
  const plain = !!p.url && plainHTTP(p.url);
  let rule = s.opening;
  if (rule === "trade" && plain) rule = "open";
  const how = !user || !rule || (rule === "login" && plain) ? "" : rule !== "open" ? "fingerprint" : s.login ? "key" : "person";
  // the server's pages (AP AppPages v1.4, Block 20, D32-A): what the app's check of the session held found it may do; none
  // for a server with no session held, and for one whose session has not been checked since the app started
  return { as: !!user, user, how, signOut: !!s.session && !conn.signingOut.has(s.id) && !conn.signingOutAll, forget: !!s.login, capabilities: s.session && Array.isArray(s.capabilities) ? s.capabilities : null };
}

// showWhere writes a found row's address, or leaves it out where it is the
// row's name already, as for a server named by its address.
function showWhere(el, where, name) {
  el.textContent = where === name ? "" : where;
  el.classList.toggle("hidden", where === name);
}

// shownDown reports whether a server is shown as one that does not answer
// (AP MobileApp, F42, D105-A): its probe found it at neither address,
// another server answering there among it (D164-C); a probe still running
// keeps what the last one found, and the first, which has found nothing
// yet, shows none down.
function shownDown(p) {
  const st = p.state === "probing" ? p.was : p.state;
  return st !== undefined && st !== "lan" && st !== "remote";
}

// fillRow hands a server's name, address, state and session to its row's
// head (serverhead.tsx), and its settings under it while they are open; the session's badge
// is grey while the server is shown down (shownDown).
function fillRow(li, s) {
  const p = conn.probes[s.id] || { state: "probing" };
  const name = shownName(s);
  const where = hostOf(p.url || s.lan || s.remote);
  const badges = [stateBadge(p.state)];
  // a server without a CA works as before and is marked over plain HTTP, at home too; one with a CA is never there
  if (p.url && plainHTTP(p.url)) badges.push(rowBadge(t("connect.state.plain"), "warn"));
  // what cannot work together, before the server is opened; a tap still opens it (AP AppPages v1.4, Block 22)
  const note = versionNote(p);
  if (note.old) badges.push(rowBadge(t("connect.state.updateApp"), "warn"));
  if (note.lacks.length) badges.push(rowBadge(t("connect.state.serverTooOld"), "warn"));
  if (s.session) badges.push(rowBadge(t("connect.signedIn", { name: s.session }), (shownDown(p) ? "mode" : "fill-ok") + " session-badge"));
  rowMenus.get(li).show({ ...rowMenuState(s), name, where: where === name ? "" : where, badges });
  if (conn.open === s.id && conn.panel && conn.panel.parentNode !== li) li.appendChild(conn.panel);
  if (conn.open === s.id && conn.panel) fillFacts(conn.panel, s);
  if (conn.open !== s.id) {
    const panel = li.querySelector(".server-panel");
    if (panel) panel.remove();
  }
}

// renderMenu tells the ☰ (MassimoParts.menu) what it holds: the app's
// version where the bridge gave it, Sign out of all where there is a
// server, Forget all stored credentials where a login is kept, Exit where
// the app has it; the ☰ draws no button where it holds nothing. Add server
// and App settings are the page links' (renderPages).
function renderMenu() {
  if (!conn.menu) return;
  conn.menu.show({
    version: conn.version,
    signOutAll: conn.servers.length > 0 && can("signOutAll"),
    forgetAll: conn.servers.some((s) => s.login),
    exit: can("exit"),
  });
}

// renderServers brings the list up to date row by row, in the order of
// the names shown (byName), so that a probe that answers keeps the focus
// and what is typed in the settings; then the ☰ and the page shown, and what
// the app is told is open (syncBack).
function renderServers() {
  const list = $("server-list");
  const rows = new Map([...list.children].map((li) => [li.dataset.id, li]));
  // the rows that went are taken first, while the rows stand as they were, so that the focus goes on to the row beside
  const kept = new Set(conn.servers.map((s) => s.id));
  for (const [id, li] of rows) {
    if (kept.has(id)) continue;
    rows.delete(id);
    rowMenus.get(li)?.destroy(); // while the row is still in the page, so that the focus goes on from it
    li.remove();
  }
  let prev = null;
  for (const s of byName(conn.servers)) {
    let li = rows.get(s.id);
    if (!li) li = serverRow(s.id);
    fillRow(li, s);
    const at = prev ? prev.nextElementSibling : list.firstElementChild;
    if (at !== li) list.insertBefore(li, at);
    prev = li;
  }
  $("servers-empty").classList.toggle("hidden", conn.servers.length > 0);
  renderMenu();
  renderPages();
}

// openServer opens a server in the app at the address its probe found,
// the app asking for the fingerprint first where its rule says so, and
// with opts {signIn: true} at its sign-in card without a prompt
// (docs/app.md, contract version 5), and at hash, My profile's
// `#profile?key=<id>`, with a key marked (contract version 4), or one of the
// six pages of the server's ☰ (`#log`, `#cube`, `#system`, `#maintenance`,
// `#info`, `#me`; AP AppPages v1.4, Block 20); one opening
// at a time, so that a second tap while the prompt shows asks nothing; a
// certificate that is not the one trusted asks first, and a server that
// did not answer is probed again, and said not to answer until a probe
// finds it, or that another server answers there (sayDown; D164-C), which
// opens nothing. A kept login the server refused, or that the phone no
// longer opens, is gone from the list afterwards.
async function openServer(id, opts, hash) {
  const s = serverById(id);
  const p = conn.probes[id] || {};
  if (!s || p.state === "probing") return;
  if (p.state === "lan" || p.state === "remote") {
    if (conn.opening) return;
    const url = p.url + (hash || "");
    conn.opening = true;
    let unreached = false;
    try {
      if (opts) await conn.bridge.open(s.id, url, opts);
      else await conn.bridge.open(s.id, url);
    } catch (e) {
      // the app's check of a server with a CA did not reach the address (contract version 11)
      unreached = e.code === "unreached";
      if (!unreached) say(t("connect.openFailed", { name: shownName(s), error: e.message }), { kind: "error" });
      if (s.login) {
        await loadServers();
        renderServers();
      }
    } finally {
      conn.opening = false;
    }
    // as after a page that failed to load: the server is probed again, and said not to answer
    if (unreached) {
      probeServer(serverById(id));
      await sayUnreachable(id);
    }
    return;
  }
  if (p.state === "cert") {
    // a server with a CA, confirmed or learned, gets no certificate question (AP ServerTrust, D39-D): another CA, or a
    // certificate that does not fit it, is an error and nothing else; no sheet, no Trust. The row still shows both
    // certificates as information, and the bridge refuses a trust for it too.
    if (hasCA(s)) {
      say(caNotGoneOn(s, p.url), { kind: "error", server: s.id });
      return;
    }
    const old = p.ca ? s.ca_fingerprint || s.fp : s.fp;
    if (!(await askTrust({ url: p.url, old, fresh: p.ca || p.fingerprint, ca: !!p.ca, from: p.from }))) return;
    try {
      await conn.bridge.trust(s.id, p.fingerprint);
    } catch (e) {
      if (e.code !== "ca_kept") {
        say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
        return;
      }
      // the app holds a CA of the server that this list did not show yet: the same error, nothing else
      await loadServers();
      renderServers();
      say(caNotGoneOn(serverById(id) || s, p.url), { kind: "error", server: s.id });
      return;
    }
    await loadServers();
    renderServers();
  }
  await probeServer(serverById(id));
  const q = conn.probes[id] || {};
  if (q.state === "lan" || q.state === "remote" || (q.state === "cert" && p.state !== "cert")) return openServer(id, opts, hash);
  sayDown(s, q);
}

// caNotGoneOn is the error of an address of a server with a CA that shows a certificate the app does not go on with
// (AP ServerTrust, D39-D, D40-A): another CA than the one the user confirmed, or, where the app holds a key nobody
// confirmed, a certificate not proven to be the server's, which a key learned at the public address does not vouch for
// at a LAN address; no question, nothing to trust.
function caNotGoneOn(s, url) {
  return t(s.ca_fingerprint ? "connect.caOther" : "connect.caLearned", { address: hostOf(url) });
}

// sayDown says in a message that the server s does not answer at its
// addresses, with the probe q's reason, or that another server answers
// there (AP MobileApp v1.7, D164-C), whose settings say which and take it
// on; the message tied to the server, so that a probe that finds it takes
// it back (say).
function sayDown(s, q) {
  const name = shownName(s);
  const text = q.state === "other" ? t("connect.otherAnswers", { name }) : t("connect.unreachable", { name }) + (q.error ? " " + q.error : "");
  say(text, { kind: "error", server: s.id });
}

// --- a server's settings ----------------------------------------------

// toggleSettings opens a server's settings under its row, closing any
// other, or closes them. The open settings take the focus themselves,
// not their name's field, so that a phone's keyboard stays closed until
// a field is touched.
function toggleSettings(id, tab) {
  if (id && conn.open === id && tab && conn.panel) showSection(conn.panel, tab); // a way in at a tab: the panel stays
  else if (!id || conn.open === id) settingsClosed();
  else {
    if (conn.form) conn.form.destroy(); // another server's settings were open
    dropPanelLine(conn.panel);
    conn.open = id;
    conn.panel = settingsPanel(serverById(id), tab);
    panelShown("settings", true);
    askCan();
  }
  renderServers();
  if (conn.panel) conn.panel.focus();
}

// dropPanelLine lets go of the line of the settings panel that goes (the
// login section's), so that its element, detached with the panel, holds no
// part and runs no time (dropResult, components.js).
function dropPanelLine(panel) {
  const line = panel && panel.querySelector(".server-login .server-msg");
  if (!line) return;
  dropResult(line);
  conn.lineFailures.delete(line); // the record would keep the panel alive
}

// settingsClosed notes that the open settings are gone, closed, or their
// server saved or removed: none open, and what the app is told is open
// brought up to date (panelShown), so that Back does not reach them.
function settingsClosed() {
  dropPanelLine(conn.panel);
  conn.open = null;
  conn.panel = null;
  if (conn.form) conn.form.destroy();
  conn.form = null;
  panelShown("settings", false);
}

// closeSettings closes the open settings without asking, the focus on
// their server's ⋯.
function closeSettings() {
  const id = conn.open;
  if (!id) return;
  toggleSettings(id);
  const row = document.querySelector(`.server-row[data-id="${CSS.escape(id)}"]`);
  const dots = row && rowMenus.get(row)?.button();
  if (dots) dots.focus();
}

// keptValues are what the app keeps of a server s as Connection's fields
// show it: the name, the two addresses, Open at start, when the
// fingerprint is asked, notifications.
function keptValues(s) {
  return { name: s.name || "", lan: s.lan || "", remote: s.remote || "", start: !!s.start, ask: ASKS.includes(s.ask) ? s.ask : "start", push: !!s.push };
}

// connectionDiffers reports whether the open settings' fields differ from
// what the app keeps of their server, field by field (AP MobileApp,
// D93-A). The fields are drafts of what is kept (useDraft): one the user
// has not changed follows what the app keeps, as a name discovery heard or
// a LAN address found again, saved while the settings are open
// (takeHeardName, maybeMoveLan), is no change of the user's; one the user
// changed keeps the change. Save and Cancel are off while none differs
// (D94-A), and Connection's tab is marked.
function connectionDiffers() {
  return !!conn.form && conn.form.differs();
}

// showSection shows one section of a server's settings, key connection,
// login or info (AP MobileApp, D111-A, D163-A), and hides the others,
// its tab filled and selected (the tabs and Connection are the part's,
// show); the draft, the focus and the lines drawn in place outlive a
// switch, every section staying built.
function showSection(panel, key) {
  if (conn.form) conn.form.show(key);
  for (const sec of panel.querySelectorAll(".server-section")) {
    if (sec.dataset.section !== "connection") sec.classList.toggle("hidden", sec.dataset.section !== key);
  }
}

// closeSettingsAsked closes the open settings as Back does and as their ✕
// does, asking once where Connection's fields differ from what is kept
// (D93-A, D94-A): Connection shown first where another section is, the
// question a warning in the shared box under the panel's ✕ (A3), Stay its
// Cancel and the focus on it (D14-A), Discard closes them, Stay keeps
// them. A question asked already is not asked again (the handle), and
// Back closes it as its Stay (closeTop).
function closeSettingsAsked() {
  const s = serverById(conn.open);
  if (!s || !conn.panel || !connectionDiffers()) {
    closeSettings();
    return;
  }
  showSection(conn.panel, "connection");
  const close = conn.panel.querySelector(".server-close");
  close.focus(); // asked by Back from a field: the box takes the focus from its anchor alone
  window.MassimoParts.confirm(close, {
    kind: "warning",
    text: t("connect.discardQuestion", { name: shownName(s) }),
    yes: t("connect.discard"),
    no: t("leave.stay"),
    focusNo: true,
    onYes: () => closeSettings(),
    onNo: () => syncBack(),
  });
}

// sectionSeq numbers the settings' sections and their take-on, for their ids.
let sectionSeq = 0;

// settingsPanel is a server's settings (AP MobileApp, D111-A), a panel
// with a head, the server's name and a labelled ✕, which closes it as
// Back does; a row of tabs, built with the roles of a tab list; and three
// sections, all built as it opens and hidden but the one shown, Connection
// first or the tab given: Connection, the form, with the name, the two
// addresses, Open at start, notifications where the app has push, when
// the fingerprint is asked, the message line, Cancel and Save, off while
// it holds what is kept; Login, its session with Sign out, the login by
// fingerprint kept with its user, its key's id and Forget login, or Store
// login, and the keys and sessions left valid there, each acting at once
// (fillLogin); Info (AP MobileApp v1.7, D163-A), the server's version and
// id under Server (fillServer), the certificate in place under
// Certificate (fillCert) and, signed in, the link that adds the server to
// another phone (fillAppLink). The tabs and Connection are drawn by the shared
// parts (MassimoParts.connection, AP AppPages v1.1, Block 8); Login and
// Info are plain. While another server answers at its addresses (D164-C),
// Connection holds the take-on above its form (fillTakeOn). The panel
// itself takes the focus (toggleSettings).
function settingsPanel(s, tab) {
  const lineOf = () => {
    const m = textEl("p", "", "small cubes-msg server-msg hidden");
    m.setAttribute("role", "status");
    return m;
  };
  const n = ++sectionSeq;
  const first = ["connection", "login", "info"].includes(tab) ? tab : "connection";
  const host = document.createElement("div");
  host.style.display = "contents"; // takes no place in the panel: its tabs and Connection are the panel's own children
  conn.form = window.MassimoParts.connection(host, {
    kept: keptValues(s),
    asks: ASKS,
    push: !!conn.bridge.push,
    n,
    tab: first,
    pick: (key) => showSection(conn.panel, key),
    save: () => saveSettings(s.id),
  });
  // Login and Info are no forms: Enter in a field saves Connection alone
  const login = elem("div", "server-section server-login", elem("div", "server-facts"), lineOf());
  // Info: the server, then its certificate, each under a heading of its own (D163-A)
  const info = elem("div", "server-section server-info",
    textEl("h4", t("connect.info.server"), "caption server-info-head"), elem("div", "server-node-facts"),
    textEl("h4", t("connect.info.certificate"), "caption server-info-head"), elem("div", "server-certificate"),
    elem("div", "server-app-link"));
  const panel = elem("div", "panel server-panel");
  panel.tabIndex = -1;
  panel.setAttribute("aria-label", t("connect.settingsOf", { name: s.name }));
  const close = button("×", { cls: "icon-btn card-close server-close", aria: t("action.close"), icon: true }, () => closeSettingsAsked());
  const head = elem("div", "server-panel-head", textEl("h3", shownName(s), "server-panel-title"), close);
  for (const [key, sec] of [["login", login], ["info", info]]) {
    sec.id = `server-section-${n}-${key}`;
    sec.dataset.section = key;
    sec.setAttribute("role", "tabpanel");
    sec.setAttribute("aria-labelledby", `server-tab-${n}-${key}`);
  }
  panel.append(head, host, login, info);
  conn.panel = panel; // pick reads it, and fillFacts asks which panel is open
  showSection(panel, first);
  fillFacts(panel, s);
  return panel;
}

// failed says the failure of an action started from a server's settings
// (AP AppPages v2.2, Block 32, D46-A, D47-A, D48-A): on the line msg while
// that line can be seen (lineSeen), that is while its panel is the open one,
// its section the one shown and the list the page shown, else (✕ or Back
// closed the panel, other settings opened meanwhile, a switch to another tab
// hid the section, another page hid the list, or the call came from a row's
// ⋯) in a toast that names the server, whose text has the key `ofKey`. The
// line is the panel's own for as long as it is open: no redraw
// replaces it. A null `key` writes the error as it is, a text already worded
// (D48-A).
//
// What it writes on a line is recorded, per line, with the server, the action
// ("signOut", "forget" or "keep") and showResult's takeBack, so that a later
// success of the same action for the same server takes the line back
// (failureGone) while the line still says it (D49-A), and a Sign out that
// works takes a failed Store login's line too, which speaks of a session the
// app no longer holds (D51-A). A failed Save is said
// on Connection's own line (form.say), which the settings take along as they
// close on a Save that works.
function failed(msg, s, action, key, ofKey, error) {
  if (lineSeen(msg)) {
    const takeBack = showResult(msg, key ? t(key, { error }) : error, false);
    conn.lineFailures.set(msg, { id: s ? s.id : "", action, takeBack });
    return;
  }
  const now = (s && serverById(s.id)) || s; // as the list holds it now: a rename saved meanwhile shows
  const name = now ? now.name || hostOf(now.lan || now.remote) : "";
  say(t(ofKey, { name, error }), { kind: "error" });
}

// failureGone takes back the open settings' failure line of any of the
// actions given, which a success has just made untrue: the action that
// worked, and after a Sign out "keep" too, a failed Store login's line
// speaking of a session the app no longer holds (D51-A). It does so for the
// server id (any server where id is not given: Sign out of all, Forget all),
// while the line still says it: a message the line was given since stays, and one
// its × closed is gone already. A line in a section not shown is taken back
// too (AP AppPages v2.2, Block 32, D49-A).
function failureGone(actions, id) {
  for (const [msg, f] of conn.lineFailures) {
    const gone = !conn.panel || !conn.panel.contains(msg); // a line of settings that are gone
    if (!gone && (!actions.includes(f.action) || (id && f.id !== id))) continue;
    conn.lineFailures.delete(msg);
    if (!gone) f.takeBack();
  }
}

// lineSeen reports whether an element of the open settings, a message line
// or Connection's form, can be seen: its panel is the open one and nothing
// that holds it is hidden, neither its section (another tab shown) nor the
// list around it (another page shown, Add server or Settings, which leaves
// the settings open: renderPages). The element's own `hidden` does not count:
// a line with nothing to say has it.
function lineSeen(el) {
  if (!el || !conn.panel || !conn.panel.contains(el)) return false;
  return !el.parentElement.closest(".hidden");
}

async function saveSettings(id) {
  const s = serverById(id);
  const form = conn.form;
  const f = form.values();
  const lan = f.lan ? parseURL(f.lan) : "";
  const remote = f.remote ? parseURL(f.remote) : "";
  if (lan === null || remote === null) return form.say(t("connect.badURL"), false);
  if (!lan && !remote) return form.say(t("connect.noAddress"), false);
  const name = f.name || hostOf(lan || remote);
  const want = Object.assign({}, s, {
    name,
    lan,
    remote,
    start: f.start,
    ask: ASKS.includes(f.ask) ? f.ask : "start",
    push: f.push,
  });
  try {
    keepServer(await conn.bridge.save(want));
    // Open at start on here is off at every other server
    if (want.start && !s.start) await loadServers();
  } catch (e) {
    // the settings this save was made for may have closed meanwhile, others
    // opened, or another tab shown: the toast names the server (AP AppPages
    // v2.2, Block 32, D46-A, D48-A)
    if (conn.form !== form || !lineSeen(conn.panel.querySelector(".server-connection"))) return failed(null, s, "save", null, "connect.saveFailedOf", e.message);
    return form.say(t("connect.saveFailed", { error: e.message }), false);
  }
  // Only the settings this save was made for close: those of another server
  // opened while it ran stay (AP AppPages v2.2, Block 32, D42-A).
  if (conn.open === id) settingsClosed();
  say(t("connect.saved", { name }));
  probeServer(serverById(id));
}

// MAX_KEY_ID is the largest id a key left may have: 15 digits, as My
// profile's address takes it (ui/src/profile/index.tsx).
const MAX_KEY_ID = 999999999999999;

// keysLeft are the keys of the phone's that Forget login or Forget all could
// not revoke at a server, each {user, id} (`unrevoked`, contract version
// 4), with `refused: true` where the server refused the key's own revoke
// (AP MobileApp, D139-A); none from an app before it.
function keysLeft(s) {
  const good = (k) => k && Number.isInteger(k.id) && k.id > 0 && k.id <= MAX_KEY_ID && typeof k.user === "string";
  return s && Array.isArray(s.unrevoked) ? s.unrevoked.filter(good) : [];
}

// sessionsLeft are the sessions the app forgot at a server without the
// server ending them, each {user, id} (`unended`, contract version 5),
// which the next session there for that user revokes; none from an app
// before it.
function sessionsLeft(s) {
  const good = (x) => x && Number.isInteger(x.id) && x.id > 0 && x.id <= MAX_KEY_ID && typeof x.user === "string";
  return s && Array.isArray(s.unended) ? s.unended.filter(good) : [];
}

// hasPending reports whether a key or a session left at a server waits for
// its revoke code (`pending`, contract version 6; AP MobileApp, D112-A),
// which the app posts at the next contact.
function hasPending(s) {
  return keysLeft(s).some((k) => k.pending === true) || sessionsLeft(s).some((x) => x.pending === true);
}

// storesLogin reports whether a server's settings offer Store login (AP
// MobileApp, Block 19): the app holds a session there and keeps no login,
// and its bridge has keep (contract version 7); where the phone has no
// strong biometric enrolled (about's can) it is shown, off, its title
// saying so (showsKeys).
function storesLogin(s) {
  return can("keep") && !!s.session && !s.login;
}

// fillFacts writes what a server's open settings say of it as it stands:
// the take-on of another server answering
// at its addresses (fillTakeOn), the Login section (fillLogin), the Info
// section's server (fillServer) and certificate (fillCert), the name in
// the head, and what Connection's untouched fields take of what is kept now
// (kept of the part, whose drafts follow it).
function fillFacts(panel, s) {
  fillTakeOn(panel, s);
  fillLogin(panel, s);
  fillServer(panel, s);
  fillCert(panel, s);
  fillAppLink(panel, s);
  const title = panel.querySelector(".server-panel-title");
  if (title && title.textContent !== shownName(s)) title.textContent = shownName(s);
  if (panel !== conn.panel) return;
  conn.form.kept(keptValues(s));
}

// fillLogin writes the Login section of a server's open settings (AP
// MobileApp, D111-A): the session the app holds there, with Sign out,
// which says while the server does not answer that Sign out ends it there
// the next time the app reaches the server (F42, D105-A), the login by
// fingerprint kept there, with its user, its key's id and Forget login, or,
// where the app holds a session and keeps no login, Store login,
// each key of the phone's left valid there, with Show in My profile,
// which opens the server's page at My profile with that key marked, off
// while the server does not answer, its title saying why (AP MobileApp,
// F33), and each session of the phone's left valid there, a key or a
// session whose revoke code waits saying that it ends the next time the app
// reaches the server (`pending`, contract version 6), and a line where
// there is none of these; each acts at once, and none touches
// Connection's draft. While a key or a session is left there, Login's tab
// carries a dot, named for a screen reader. Drawn again only
// where it changed, whether the server is shown down among it (shownDown,
// which a probe still running leaves as it was), which over plain HTTP
// nothing else in it tells, so that a probe that answers keeps the focus,
// the buttons Show in My profile and Store login turned on and off in
// place.
function fillLogin(panel, s) {
  const box = panel.querySelector(".server-login .server-facts");
  if (!box) return;
  const p = conn.probes[s.id] || {};
  // a refused key left has no line (AP MobileApp, D142-A): the app cannot tell whether it lives
  const left = keysLeft(s).filter((k) => k.refused !== true);
  const unended = sessionsLeft(s);
  const down = shownDown(p);
  const msg = () => panel.querySelector(".server-login .server-msg");
  if (conn.form && panel === conn.panel) conn.form.left(!!left.length || !!unended.length);
  // bound: where the kept login is bound to the phone, kept before binding at a server that can bind it, or at one that cannot
  // (AP MobileApp v1.7, Block 22); known of the latter two only while the server answers
  const answers = p.state === "lan" || p.state === "remote";
  const clock = Number.isInteger(s.clock_off) && s.clock_off !== 0 ? s.clock_off : 0;
  const bind = !s.login ? "" : s.login_bound === true ? "bound" : answers ? (p.bind === true ? "unbound" : "old") : "";
  const key = JSON.stringify([s.session || "", s.login || "", s.login_key || 0, storesLogin(s), down, left, unended, bind, clock]);
  if (box.dataset.key === key) {
    showsKeys(box, p);
    return;
  }
  box.dataset.key = key;
  clear(box);
  if (s.session) {
    const out = button(t("connect.signOut"), "server-sign-out", () => signOut(s.id, out, msg()));
    // drawn anew while a sign-out runs, it is busy as the button tapped is (AP AppPages v2.2, Block 32, D44-A)
    if (conn.signingOut.has(s.id) || conn.signingOutAll) setBusy(out, true);
    const line = down ? t("connect.sessionDown", { name: s.session }) : t("connect.sessionLine", { name: s.session });
    box.appendChild(elem("p", "server-fact server-session", line, " ", out));
  }
  if (s.login) {
    const off = button(t("connect.loginOff"), "server-login-off", () => turnOff(s.id, off, msg()));
    // the kept key's id whenever the app knows it (login_key, contract version 5; AP MobileApp, D66-A)
    const id = Number.isInteger(s.login_key) && s.login_key > 0 && s.login_key <= MAX_KEY_ID ? s.login_key : 0;
    const text = id ? t("connect.loginKeptKey", { name: s.login, id }) : t("connect.loginKept", { name: s.login });
    box.appendChild(elem("p", "server-login-kept", text, " ", off));
    if (bind === "bound") box.appendChild(textEl("p", t("connect.loginBound"), "server-fact server-login-bound"));
    else if (bind === "unbound") box.appendChild(textEl("p", t("connect.loginUnbound"), "muted server-fact server-login-unbound"));
    else if (bind === "old") box.appendChild(textEl("p", t("connect.bindOld"), "muted server-fact server-login-bind-old"));
  }
  // the phone's time for the server found off by the server (a 401 clock_off the app could not correct): said with its sign
  if (clock) {
    const how = t(clock > 0 ? "connect.clockAhead" : "connect.clockBehind");
    box.appendChild(textEl("p", t("connect.clockOff", { offset: Math.abs(clock), how }), "server-fact server-clock-off"));
  }
  if (storesLogin(s)) {
    const store = button(t("connect.storeLogin"), "server-store-login", () => storeLogin(s.id, store, msg()));
    box.appendChild(elem("p", "server-fact server-store", store));
  }
  for (const k of left) {
    const show = button(t("connect.keyLeftShow"), { cls: "server-key-show", aria: t("connect.keyLeftShowLabel", { id: k.id }) },
      () => showInProfile(s.id, k.id, show));
    const text = k.pending === true ? t("connect.keyPending", { id: k.id, name: k.user }) : t("connect.keyLeft", { id: k.id, name: k.user });
    box.appendChild(elem("p", "server-fact server-key-left", text, " ", show));
  }
  for (const x of unended) {
    const text = x.pending === true ? t("connect.sessionPending", { id: x.id, name: x.user }) : t("connect.sessionLeft", { id: x.id, name: x.user });
    box.appendChild(elem("p", "server-fact server-session-left", text));
  }
  if (!box.firstChild) box.appendChild(textEl("p", t("connect.loginNone"), "muted server-fact server-login-none"));
  showsKeys(box, p);
}

// showsKeys turns each Show in My profile of the open settings on where
// the server answers, else off with its title saying why: the page it
// opens is the server's (AP MobileApp, F33); and Store login so, which is
// also off where the phone has no strong biometric enrolled (conn.can)
// and at an address of plain HTTP, the home network's included, where the
// app makes and sends no key (D36-A, D27-A), its title saying what it does
// where it is on.
function showsKeys(box, p) {
  const answers = p.state === "lan" || p.state === "remote";
  const why = answers ? "" : t("connect.keyLeftShowOff");
  for (const b of box.querySelectorAll(".server-key-show")) {
    setOff(b, !answers);
    if (b.title !== why) b.title = why;
  }
  const store = box.querySelector(".server-store-login");
  if (store) {
    // p.send where the probe gave one: another server's answer taken on has none
    const plain = answers && plainHTTP(p.send || p.url);
    let title = t("connect.storeLoginTitle");
    if (!conn.can) title = t("connect.storeLoginNoBiometric");
    else if (!answers) title = why;
    else if (plain) title = t("login.fingerprintPlain");
    setOff(store, !conn.can || !answers || plain);
    if (store.title !== title) store.title = title;
  }
}

// probed waits until the latest probe of the server id has answered: a
// newer probe replaces one still running (probeSeq), whose answer then
// counts for nothing; 10 s at most, a probe taking 4 s at an address.
async function probed(id) {
  for (let i = 0; i < 200 && (conn.probes[id] || {}).state === "probing"; i++) await new Promise((resolve) => setTimeout(resolve, 50));
}

// showInProfile opens a server's page at My profile with the key keyId
// marked (`#profile?key=<id>`, contract version 4), once a probe has found
// the server now, the latest where a newer one replaced its own (probed)
// (AP MobileApp, D108-A, F48): the list's last probe may be older than
// the server's fall. Where it does not answer, the toast says
// so with the probe's reason, the button off with its title (showsKeys);
// a certificate that changed asks first, as a tap does (openServer).
async function showInProfile(id, keyId, btn) {
  await whileBusy(btn, async () => {
    await probeServer(serverById(id));
    await probed(id);
  });
  const s = serverById(id);
  const q = conn.probes[id] || {};
  if (!s) return;
  if (q.state === "lan" || q.state === "remote" || q.state === "cert") return openServer(id, null, "#profile?key=" + keyId);
  sayDown(s, q);
}

// storeLogin keeps the login by fingerprint for the session the app holds
// at a server (keep, contract version 7; AP MobileApp, Block 19), at the
// address the probe found: the app makes a key of the session's user with
// it and asks for the fingerprint once, as a server's page's sign-in that
// keeps the login does; a prompt not passed revokes the key again. Where
// the server asks for the password first, no password having been entered
// on the session in the last 5 minutes (403 password_needed, AP KeyLife
// v1.3, D30-A), the page asks for it in its dialog (askPassword) and keeps
// again with its proof, once (AP MobileApp, D162-A); Cancel, and a way the
// dialog cannot answer at once, keep nothing, the refusal said in plain
// words, as a server's page's askedAgain ends (app.js). The list read again
// shows the login kept; the toast says how it went, and a failure is said
// in the settings while they are open as they were, else in a toast naming
// the server (AP AppPages v2.2, Block 32, D48-A).
async function storeLogin(id, btn, msg) {
  const s = serverById(id);
  const p = conn.probes[id] || {};
  if (!s || !(p.state === "lan" || p.state === "remote")) return;
  const url = p.send;
  let kept;
  try {
    kept = await whileBusy(btn, async () => {
      try {
        return await conn.bridge.keep(id, url);
      } catch (e) {
        if (!asksPassword(e)) throw e;
        const answer = await askPassword(id, url, e.params);
        if (!answer || !answer.proof) throw storeAsked(e, s);
        try {
          return await conn.bridge.keep(id, url, answer.proof);
        } catch (again) {
          // asked again, or the proof did not stand: the refusal in plain words, once
          throw asksPassword(again) || (again && again.code === "password_proof_wrong") ? storeAsked(again, s) : again;
        }
      }
    });
  } catch (e) {
    // a text already worded (e.said) is the line's as it stands, and the
    // toast's after the server's name; any other error has login.keepError
    if (e.said) failed(msg, s, "keep", null, "connect.keepSaidOf", e.said);
    else failed(msg, s, "keep", "login.keepError", "connect.keepFailedOf", e.message);
    return;
  }
  if (kept === undefined) return; // a second tap while the first runs
  await loadServers();
  renderServers();
  if (kept === true) {
    failureGone(["keep"], id);
    say(t("connect.storeLoginDone", { name: shownName(s) }));
  } else say(t("login.keepFailed"), { kind: "error" });
}

// --- the password asked again (AP MobileApp, D162-A) ----------------------

// asksPassword reports whether a refusal the bridge passed on is the
// server's ask for the password (403 password_needed, its code and params
// on the Error, contract version 7), which the page answers where its
// bridge carries a proof's messages (proofStart, proofFinish), and the
// second step's (proofSecond) for a user with a second factor.
function asksPassword(e) {
  return !!e && e.code === "password_needed" && can("proofStart") && can("proofFinish");
}

// storeAsked is the Error Store login ends with where the password was not
// given, or the server asked again: the refusal in plain words, the user's
// name in them (e.said), never the server's own text.
function storeAsked(e, s) {
  const p = (e && e.params) || {};
  const user = typeof p.user === "string" && p.user ? p.user : s.session || "";
  const err = new Error(t("connect.storeLoginAsked", { user }));
  err.said = err.message;
  return err;
}

// askPassword asks for the password of a refusal password_needed's user,
// params' user, in the shared dialog of a server's page (MassimoParts.askPassword,
// src/shared/passwordask.tsx; AP AppPages v1.1, Block 5), its words, its
// classes and its forms the same, by the refusal's way, and resolves to the
// proof of the password for the server id at url (askHost), or null: Cancel,
// Close, Escape and Back, and at once for a way the host does not answer. The
// dialog is one of the shared parts' boxes, which Back reads (boxes,
// closeTop): it closes as Cancel does, but not while it is held, where a
// request is under way or a code is shown that is shown once (D13-A).
function askPassword(id, url, params) {
  const parts = window.MassimoParts;
  if (!parts || typeof parts.askPassword !== "function") return Promise.resolve(null);
  // the eye, at each opening: where the probe's current answer of the address the password goes to says so, else none (AP AppPages v1.4, Block 18)
  const p = conn.probes[id] || {};
  if (typeof parts.reveal === "function") parts.reveal((p.state === "lan" || p.state === "remote") && p.send === url && p.reveal === true);
  return parts.askPassword(params, askHost(id, url));
}

// ASK_WAYS are the ways of the dialog the app answers: the password, a
// provider's sign-in (which the app's WebView cannot make: the dialog says
// to sign out and in again), none (who can give the user a password), and the
// one-time code. Not the server's first password (first): the page cannot
// answer it at once.
const ASK_WAYS = ["password", "provider", "none", "code"];

// askHost is the page's end of the dialog for the server id at url (host.ts,
// AskHost): what the dialog asks of its page goes through the bridge, which
// carries the proof's messages (proofStart, proofFinish) and the second
// step's (proofSecond), so that the password stays in the page, and the
// one-time code's way (secondFactor, oneTimeCode), which the app makes with
// the session it holds, never given to the page. The pending step carries the
// server's clock less the phone's that the app noted from the answers' Date
// (skew), which the host's skew() gives the step's note of a clock that differs. A refusal reaches the dialog
// with its code and params and its words the page's (stepFailed).
function askHost(id, url) {
  // the server's clock less the phone's the app noted, which the pending
  // step carries (skew, AP AppPages, Block 13 (D25-A))
  let skewMs = 0;
  const noted = (r) => {
    if (r && typeof r === "object" && typeof r.skew === "number") skewMs = r.skew;
    return r;
  };
  const bridged = (call) => call().catch((e) => {
    throw stepFailed(e);
  });
  return {
    ways: ASK_WAYS,
    prove: (user, password, second) => makeProof(id, url, user, password, (step) => second(noted(step))),
    // a step's answer: the proof as it ends (a session none holds, so no token), or the next step
    send: (body) => bridged(async () => {
      const r = await conn.bridge.proofSecond(id, url, body.pending, body.code);
      return typeof r === "string" ? { token: "", proof: r } : noted(r);
    }),
    oneTimeCode: (code, factorCode) => bridged(() => conn.bridge.oneTimeCode(id, url, code, factorCode)),
    factor: () => (can("secondFactor") ? conn.bridge.secondFactor(id, url) : false),
    skew: () => skewMs, // the server's clock less the phone's, as a server's page's (serverSkew), from the step's skew
    signedOut: () => false,
    inApp: () => true,
  };
}

// stepFailed is a refusal the bridge passed on, kept with its code, its
// params and, for a wrong password, its status as the dialog reads a
// server's page's (src/shared/passwordask.tsx failedText): its words the
// page's (refusalSaid), a wrong password the sign-in's.
function stepFailed(e) {
  if (!e || typeof e !== "object" || e.said) return e;
  e.message = refusalSaid(e);
  if (e.code === "login_wrong") e.status = 401;
  return e;
}

// makeProof makes a proof of user's password for the server id at url, as
// a server's page's sign-in with the purpose proof does (login.js signIn):
// the OPAQUE client runs here, so the password stays in the page, and the
// bridge carries its two messages (proofStart, proofFinish; D162-A). A
// user with a second factor gets a pending step in place of the proof, which
// second asks the code for and answers what the server then gave, null where
// the user left (a cancelled error, as login.js secondStep throws it). A
// password the client cannot open the server's answer with ends the
// server's sign-in at once (NO_KE3), so that the address is free again,
// and is said wrong, or, where the server still takes the password sign-in
// (v1), of the old kind, which the app does not send: a server's page signs
// in with it and makes it of the new kind.
async function makeProof(id, url, user, password, second) {
  const opaque = await opaqueModule();
  const start = opaque.client.startLogin({ password });
  let started;
  try {
    started = await conn.bridge.proofStart(id, url, user, start.startLoginRequest);
  } catch (e) {
    throw stepFailed(e);
  }
  const done = opaque.client.finishLogin({
    clientLoginState: start.clientLoginState,
    loginResponse: started.ke2,
    password,
    keyStretching: keyStretching(started.ksf),
  });
  if (done) {
    let end;
    try {
      end = await conn.bridge.proofFinish(id, url, started.login, done.finishLoginRequest);
    } catch (e) {
      throw stepFailed(e);
    }
    if (typeof end === "string") return { proof: end };
    const passed = await second(end);
    if (!passed) {
      const err = new Error(t("second.cancelled"));
      err.cancelled = true;
      throw err;
    }
    return { proof: passed.proof };
  }
  try {
    await conn.bridge.proofFinish(id, url, started.login, NO_KE3);
  } catch (e) {
    // refused as a wrong password, as it is meant to be
  }
  const err = new Error(t(started.v1 ? "connect.passwordAskOld" : "passwordAsk.wrongOrOld"));
  err.said = err.message;
  throw err;
}

// refusalSaid is a refusal the bridge passed on in the page's words: its
// code's text where the texts have one (err.<code>, as app.js' refusalText
// says a refusal on a server's page), else the bridge's words.
function refusalSaid(e) {
  const code = e && typeof e.code === "string" ? e.code : "";
  const key = "err." + code;
  if (code && t(key) !== key) return t(key, e.params || {});
  return (e && e.message) || "";
}

// signOut signs the app out of a server, at the address the probe chose
// (signOut, docs/app.md, the session ended there and forgotten in the
// app); the open settings lose the session's line, show it left where the
// server did not end it (the list read again: its unended, contract
// version 5) and keep what is typed in them, and the toast says whether
// the server ended it, and where it did not whether its revoke code ends
// it the next time the app reaches the server (`pending`, version 6); a
// server that did not end it is probed again (AP MobileApp, D108-A). From
// the row's ⋯ (no button, no line) the ⋯ shows the work and a failure goes
// to the toast.
async function signOut(id, btn, msg) {
  // one at a time for a server, whichever button or call asks again, and
  // not while Sign out of all runs (AP AppPages v2.2, Block 32, D44-A): the
  // busy state is the button's, and a redraw makes another
  if (conn.signingOut.has(id) || conn.signingOutAll) return;
  const run = signOutRun(id, btn, msg);
  conn.signingOut.set(id, run);
  // the ⋯'s Sign out is drawn off while any sign-out of the server runs, and
  // from the ⋯ the open settings' own is busy; drawn in a task of its own, for
  // a ⋯'s item taken out of the page in its own click is not seen by the menu
  // that closes on it (shared/menu.tsx)
  setTimeout(() => {
    if (conn.signingOut.has(id)) renderServers();
  }, 0);
  if (!btn && conn.open === id) signOutBusy(true);
  try {
    await run;
  } finally {
    conn.signingOut.delete(id);
    renderServers();
    // the button on the page now, drawn busy meanwhile, is free again, but
    // while Sign out of all runs
    if (conn.open === id) signOutBusy(conn.signingOutAll);
  }
}

// signOutBusy turns the open settings' Sign out busy or free.
function signOutBusy(on) {
  if (conn.panel) setBusy(conn.panel.querySelector(".server-sign-out"), on);
}

async function signOutRun(id, btn, msg) {
  const s = serverById(id);
  const p = conn.probes[id] || {};
  const url = p.state === "lan" || p.state === "remote" ? p.send : "";
  let res;
  try {
    res = await (btn ? whileBusy(btn, () => conn.bridge.signOut(id, url)) : conn.bridge.signOut(id, url));
  } catch (e) {
    failed(msg, s, "signOut", "connect.signOutFailed", "connect.signOutFailedOf", e.message);
    return;
  }
  const name = s ? s.name : "";
  if (s) s.session = null;
  await loadServers();
  renderServers();
  failureGone(["signOut", "keep"], id);
  if (res && res.ended) say(t("connect.signedOut", { name }));
  else if (res && res.pending === true) say(t("connect.signedOutPending", { name }), { kind: "info" });
  else say(t("connect.signedOutLocal", { name }), { kind: "info" });
  // the server did not answer: probed again, so that what needs it turns off at once (D108-A)
  if (!(res && res.ended)) probeServer(serverById(id));
}

// signOutAll signs the app out of every server (signOutAll), from the ☰,
// once the user confirmed it in the shared box, a warning under the ☰
// (AP AppPages v1.1, D17-A).
function signOutAll() {
  window.MassimoParts.confirm(menuButton(), {
    kind: "warning",
    text: t("connect.signOutAllQuestion"),
    yes: t("connect.signOutAll"),
    onYes: signedOutAll,
  });
}

// signedOutAll is signOutAll's action: the sessions dropped, the list drawn again.
// Once at a time, and after the sign-outs that run (AP AppPages v2.2,
// Block 32, D44-A); none starts while it runs.
async function signedOutAll() {
  if (conn.signingOutAll) return;
  conn.signingOutAll = true;
  renderServers(); // the ⋯'s Sign out is drawn off
  signOutBusy(true);
  try {
    await Promise.allSettled([...conn.signingOut.values()]);
    try {
      await conn.bridge.signOutAll();
    } catch (e) {
      say(t("connect.signOutFailed", { error: e.message }), { kind: "error" });
      return;
    }
    for (const s of conn.servers) s.session = null;
    await loadServers();
    renderServers();
    failureGone(["signOut", "keep"]);
    say(t("connect.signedOutAll"));
  } finally {
    conn.signingOutAll = false;
    renderServers();
    signOutBusy(false);
  }
}

// fmtWhen is a time the app gives (RFC 3339) as a day and the time of
// day in the page's language. Anything else stays as it is.
function fmtWhen(iso) {
  const d = new Date(iso);
  return isNaN(d) ? String(iso || "") : new Intl.DateTimeFormat(i18n.lang, { dateStyle: "medium", timeStyle: "short" }).format(d);
}

// seenProbe is what the last probe that has finished found of the server
// s, kept while a newer one runs (probeServer); another server's answer
// whose node s has taken on since (takeOn) is its own, until the next
// probe says.
function seenProbe(s) {
  const p = conn.probes[s.id] || {};
  const q = (p.state === "probing" ? p.last : p) || {};
  if (q.state === "other" && q.node === s.node) return Object.assign({}, q, { state: q.url === s.lan ? "lan" : "remote" });
  return q;
}

// fillServer writes the Info section's Server of a server's open settings
// (AP MobileApp v1.7, D163-A): the version the last probe found it at, and
// its id, the node saved for it (the instance id of /healthz, which the
// server's Maintenance shows as its node); where it does not answer, the
// id saved and that the version is unknown until it answers; where
// another server answers at its addresses (D164-C), a line that says so,
// the id saved and the id of the one answering, each labelled as the
// certificate's two fingerprints are, and the version of the one
// answering. Drawn again only where it changed; a probe still running
// keeps what the last one found (seenProbe).
function fillServer(panel, s) {
  const box = panel.querySelector(".server-node-facts");
  if (!box) return;
  const p = seenProbe(s);
  const answers = p.state === "lan" || p.state === "remote";
  const other = p.state === "other";
  const plain = answers && plainHTTP(p.url);
  const note = answers ? versionNote(p) : { old: false, lacks: [] };
  const key = JSON.stringify([answers ? "answers" : other ? "other" : "down", s.node || "", other ? p.node : "", answers || other ? p.version || "" : "", plain, note]);
  if (box.dataset.key === key) return;
  box.dataset.key = key;
  clear(box);
  const none = "—";
  if (other) {
    box.appendChild(textEl("p", t("connect.info.otherAnswers"), "server-fact warn-text server-node-other"));
    box.appendChild(infoFacts([
      { name: t("connect.info.nodeOld"), value: s.node || none, mono: true, cls: "server-node-old" },
      { name: t("connect.info.nodeNew"), value: p.node, mono: true, cls: "server-node-new" },
      { name: t("connect.info.versionOther"), value: p.version || none, cls: "server-version" },
    ]));
    return;
  }
  const version = answers ? { value: p.version || none, cls: "server-version" } : { value: t("connect.info.versionUnknown"), cls: "muted server-version" };
  box.appendChild(infoFacts([
    { name: t("connect.info.version"), ...version },
    { name: t("connect.info.node"), value: s.node || none, mono: true, cls: "server-node" },
  ]));
  if (plain) box.appendChild(textEl("p", t("connect.info.notPrivate"), "server-fact warn-text server-not-private"));
  if (note.old) box.appendChild(textEl("p", t("connect.info.updateApp"), "server-fact warn-text server-app-old"));
  if (note.lacks.length) box.appendChild(textEl("p", t("connect.info.serverTooOld", { features: note.lacks.join(", ") }), "server-fact warn-text server-too-old"));
}

// infoFacts returns the shared list of facts (ui/src/connect.tsx, facts) that
// draws Info's rows: each a name and a value, its class on the value, the
// value monospaced with mono, or with fingerprint the certificate's
// fingerprint, which copies itself.
function infoFacts(rows) {
  const host = document.createElement("div");
  window.MassimoParts.facts(host, rows);
  return host;
}

// fillAppLink writes the Info section's link that adds the server to
// another phone (AP ServerTrust, Block 10; contract version 12), there
// while the app holds a session at a server that answers: a fold, which
// asks the server for the link and its code as it opens (appLink,
// GET /api/v1/app-link), and again where it is closed and opened after a
// failure. Drawn anew only for another session or address.
function fillAppLink(panel, s) {
  const box = panel.querySelector(".server-app-link");
  if (!box) return;
  const p = seenProbe(s);
  const url = can("appLink") && s.session && (p.state === "lan" || p.state === "remote") ? p.url : "";
  const key = url ? JSON.stringify([url, s.session]) : "";
  if ((box.dataset.key || "") === key) return;
  box.dataset.key = key;
  clear(box);
  if (!url) return;
  const body = elem("div", "server-app-link-body");
  const fold = elem("details", "server-app-link-fold", textEl("summary", t("applink.title"), "connect-sub server-info-head"), body);
  let held = false;
  fold.addEventListener("toggle", async () => {
    if (!fold.open || held) return;
    held = true;
    held = await askAppLink(body, s.id, url);
  });
  box.appendChild(fold);
}

// askAppLink writes into body the server id's link and its code, asked at
// url, and reports whether the server answered. Both are the server's: the
// link a text, never followed from here, the code shown only where it is a
// PNG's data URL.
async function askAppLink(body, id, url) {
  const line = (text, cls) => body.replaceChildren(textEl("p", text, "server-fact " + cls));
  line(t("applink.loading"), "muted");
  let v;
  try {
    v = await conn.bridge.appLink(id, url);
  } catch (e) {
    line(t("applink.failed", { error: e.message }), "warn-text");
    return false;
  }
  // none without a session, which ended since the fold was drawn
  if (!v) {
    line(t("applink.signIn"), "muted");
    return false;
  }
  if (v.unsupported) {
    line(t("applink.unsupported"), "muted");
    return true;
  }
  if (!v.link) {
    line(t("applink.none"), "muted");
    return true;
  }
  const code = elem("img", "app-link-qr");
  code.alt = t("applink.qrAlt");
  if (String(v.qr).startsWith("data:image/png;base64,")) code.src = v.qr;
  body.replaceChildren(textEl("p", t("applink.intro"), "server-fact"), code,
    infoFacts([{ name: t("applink.link"), value: v.link, copy: { cls: "app-link-text" } }]));
  return true;
}

// fillTakeOn puts the take-on of another server at the server id's
// addresses (AP MobileApp v1.7, D164-C) above Connection's form in a
// server's open settings while the last probe found another server at its
// addresses and the app can take it on (takeNode, contract version 9), the
// id of the one answering to copy, and takes it away once none does; a
// probe still running keeps what the last one found (seenProbe). The form
// is the shared TypedConfirm of ui/src/shared/typedconfirm.tsx, drawn by
// connect-parts.js (MassimoParts.takeOn, connect.tsx; AP AppPages v1.1,
// Block 7), as the sign-in card's confirmation that keeps a server open
// is: the warning first, what taking it on means, the id of the server
// answering as a text that copies itself with one tap, a field to enter it
// into, and Take on, off until the field holds that id, spaces at its ends
// aside, the line under the field saying where it differs; a failure is
// said under it. A form of its own above Connection's, so that Enter in
// Connection's fields never takes a server on, and Enter in its field with
// another id sends nothing; the field is no part of Connection's draft.
// What is typed stays while the form stays.
function fillTakeOn(panel, s) {
  const connection = panel.querySelector(".server-connection");
  if (!connection) return;
  const p = seenProbe(s);
  const node = p.state === "other" && can("takeNode") ? p.node : "";
  let host = panel.querySelector(".server-take-on-host");
  if (!node) {
    if (host) {
      window.MassimoParts.takeOn(host, null);
      host.remove();
    }
    return;
  }
  if (!host) {
    host = elem("div", "server-take-on-host");
    host.dataset.n = String(++sectionSeq);
    connection.before(host);
  }
  window.MassimoParts.takeOn(host, { n: Number(host.dataset.n), node, onTake: (typed, taken) => takeOn(s.id, typed, taken) });
}

// takeOn takes on the server that answers at the server id's addresses
// with the node typed (takeNode, contract version 9; AP MobileApp v1.7,
// D164-C): the app asks the addresses again, saves the new node and ends
// on the phone what was bound to the old one, the login kept with its key,
// the session held, and the keys and sessions left there; the certificate
// stays, one that changed too trusted by its own step. taken tells the
// form that it did; the list is read again, the toast says so, and the
// server is probed again. A refusal, the server saved answering again or
// the one typed no longer, is said under the field by the form (this
// fails with it), and the server probed again.
async function takeOn(id, node, taken) {
  try {
    await conn.bridge.takeNode(id, node);
  } catch (e) {
    probeServer(serverById(id));
    throw e;
  }
  taken();
  await loadServers();
  renderServers();
  const s = serverById(id);
  if (s) say(t("connect.takeOn.done", { name: shownName(s) }));
  probeServer(s);
}

// fillCert writes the Info section's Certificate of a server's open
// settings (AP MobileApp, D111-A; D163-A, which leaves it as the
// Certificate section had it), what the certificate's dialog showed, in
// place (a list of facts, infoFacts): until a probe has answered, that the
// certificate shows once the server answers; where the certificate changed, the one trusted and
// the new one; where the server answers over HTTPS, the certificate the
// probe found at the address in use, its subject, issuer, names, validity
// and fingerprint, and since when it is trusted: since the user compared
// its fingerprint (trust), or by the phone, a certificate authority
// having signed it; where it does not answer, the fingerprint pinned and
// since when (connect.certPinned), or where none is pinned that the
// certificate shows once it answers (connect.certWaiting); over plain
// HTTP, that there is none (connect.certPlain); another server answering
// at its addresses (D164-C) is none that answers. Drawn again only where it
// changed; a probe still running keeps what the last one found.
function fillCert(panel, s) {
  const box = panel.querySelector(".server-certificate");
  if (!box) return;
  const p = conn.probes[s.id] || {};
  let st = p.state;
  if (st === undefined || st === "probing") {
    if (box.dataset.key) return;
    // the settings open while a probe runs: what the last one found, where it is not lost with it, else waiting
    st = p.was === "offline" || p.was === "other" ? "offline" : "probing";
  }
  const answers = st === "lan" || st === "remote";
  const c = answers ? p.cert : null;
  const plain = (answers && !c) || (!answers && !s.fp && !hasCA(s) && [s.lan, s.remote].filter(Boolean).every((u) => u.startsWith("http:")));
  let kind = c ? "cert" : plain ? "plain" : s.fp ? "pinned" : "waiting";
  if (st === "probing" && kind !== "plain") kind = "waiting"; // plain HTTP alone, nothing pinned: none, whatever the probe finds
  if (st === "cert") kind = "changed";
  const key = JSON.stringify([kind, c, answers ? p.url : "", s.fp || "", s.ca_fingerprint || "", s.trusted_at || "", kind === "changed" ? p.ca || p.fingerprint : ""]);
  if (box.dataset.key === key) return;
  box.dataset.key = key;
  clear(box);
  if (kind === "changed") {
    // the server shows another certificate than the one trusted: both, the trusted one first
    const row = (name, fp, cls) => ({ name, value: fp, fingerprint: { cls: cls + (keyForm(fp) ? " ca-key" : ""), name: t(cls === "cert-fp-old" ? "connect.fpCopyOld" : "connect.fpCopyNew") } });
    box.appendChild(textEl("p", t("connect.fpChangedTitle"), "server-fact warn-text server-cert-changed"));
    const old = p.ca ? s.ca_fingerprint || s.fp : s.fp;
    box.appendChild(infoFacts([...(old ? [row(t("connect.fpOld"), old, "cert-fp-old")] : []), row(t(p.ca ? "connect.fpCA" : "connect.fpNew"), p.ca || p.fingerprint || "", "cert-fp-new")]));
    return;
  }
  if (kind === "plain") {
    box.appendChild(textEl("p", t("connect.certPlain"), "muted server-fact server-cert-none"));
    return;
  }
  if (kind === "waiting") {
    box.appendChild(textEl("p", t("connect.certWaiting"), "muted server-fact server-cert-none"));
    return;
  }
  const sinceTrusted = () => (s.trusted_at ? t("connect.cert.trustedSince", { when: fmtWhen(s.trusted_at) }) : t("connect.cert.trustedPinned"));
  const fingerprint = (fp) => ({ name: t("connect.cert.fingerprint"), value: fp, fingerprint: { cls: "cert-fp", name: t("copy.what", { what: t("connect.cert.fingerprint") }) } });
  // the CA the app pins, else the one the probe saw
  const ca = s.ca_fingerprint || (c && c.ca) || "";
  const caRows = ca ? [{ name: t("connect.cert.ca"), value: ca, fingerprint: { cls: "cert-ca ca-key", name: t("connect.fpCopyCA") } }] : [];
  const facts = elem("div", "server-cert");
  if (kind === "pinned") {
    // the server does not answer: the fingerprint pinned, and since when
    facts.append(textEl("p", t("connect.certPinned"), "muted small server-cert-pinned"),
      infoFacts([...caRows, fingerprint(s.fp), { name: t("connect.cert.trusted"), value: sinceTrusted(), cls: "cert-trusted" }]));
  } else {
    const none = "—";
    const pinned = (s.fp && s.fp.toUpperCase() === c.fingerprint.toUpperCase()) || (!!s.ca_fingerprint && c.ca === s.ca_fingerprint);
    if (c.ca && c.ca === ca) {
      if (c.ca_names.length) caRows.push({ name: t("connect.cert.caNames"), value: c.ca_names.join(", "), mono: true, cls: "cert-ca-names" });
      if (c.ca_excluded.length) caRows.push({ name: t("connect.cert.caExcluded"), value: c.ca_excluded.join(", "), mono: true, cls: "cert-ca-excluded" });
    }
    facts.append(textEl("p", hostOf(p.url), "cert-address cert-of-probe muted small mono"), infoFacts([
      { name: t("connect.cert.subject"), value: c.subject || none, mono: true, cls: "cert-subject" },
      { name: t("connect.cert.issuer"), value: c.self_signed ? t("connect.cert.selfSigned") : c.issuer || none, mono: true, cls: "cert-issuer" },
      { name: t("connect.cert.names"), value: c.names.length ? c.names.join(", ") : none, mono: true, cls: "cert-names" },
      { name: t("connect.cert.from"), value: c.not_before ? fmtWhen(c.not_before) : none, cls: "cert-from" },
      { name: t("connect.cert.until"), value: c.not_after ? fmtWhen(c.not_after) : none, cls: "cert-until" },
      fingerprint(c.fingerprint),
      ...caRows,
      { name: t("connect.cert.trusted"), value: pinned ? sinceTrusted() : t("connect.cert.trustedSystem"), cls: "cert-trusted" },
    ]));
  }
  box.appendChild(facts);
}

// turnOff asks, in the shared box under its button, a warning, whether to
// forget a server's login by fingerprint (AP AppPages v1.1, D17-A, D22-A),
// and forgets it (forgetLogin) on Yes. The box lives beside the button: a
// redraw of the Login section that removes the button takes it away too.
// From the row's ⋯ (menu, AP AppPages v1.2, Block 12) the box floats from
// the ⋯, which turns while the login is forgotten, a failure going to the
// toast.
function turnOff(id, btn, msg, menu) {
  const s = serverById(id);
  window.MassimoParts.confirm(menu ? menu.button() : btn, {
    kind: "warning",
    text: t("connect.loginOffQuestion", { name: s ? s.name : "" }),
    yes: t("connect.loginOffYes"),
    onYes: () => (menu ? menu.run(() => forgetLogin(id, null, null)) : forgetLogin(id, btn, msg)),
  });
}

// forgetLogin forgets a server's login by fingerprint (forget, which
// revokes the key at the address the probe chose, with the session the
// app holds there or with the key itself after the fingerprint, and
// signs the app out there); the open settings lose its line and the
// session's, drawn again from the list read again (fillFacts), and keep
// what is typed in them, and the toast says whether
// the server revoked the key, or whether this Forget login left it, to revoke
// at the next sign-in there (`left`, contract version 4), or by its revoke
// code the next time the app reaches the server (`pending`, version 6), or
// whether the server refused the key, revoked or given a new secret elsewhere,
// which its words say no more of (`refused`, AP MobileApp D137-A, D142-A); a
// server that did not revoke it is probed again (AP MobileApp, D108-A).
async function forgetLogin(id, btn, msg) {
  const s = serverById(id);
  const p = conn.probes[id] || {};
  const url = p.state === "lan" || p.state === "remote" ? p.send : "";
  let res;
  try {
    res = await (btn ? whileBusy(btn, () => conn.bridge.forget(id, url)) : conn.bridge.forget(id, url));
  } catch (e) {
    failed(msg, s, "forget", "connect.loginOffFailed", "connect.loginOffFailedOf", e.message);
    return;
  }
  await loadServers();
  renderServers();
  failureGone(["forget"], id);
  const name = s ? s.name : "";
  if (res && res.revoked) say(t("connect.loginOffDone", { name }));
  else if (res && res.refused === true) say(t("connect.loginOffRefused", { name })); // D137-A, D142-A: what happened, no more
  else if (res && res.pending === true) say(t("connect.loginOffPending", { name }), { kind: "info" });
  else if (res && res.left === true) say(t("connect.loginOffLeft", { name }), { kind: "warning" });
  else say(t("connect.loginOffLocal", { name }), { kind: "warning" });
  // the server did not revoke the key: probed again (D108-A)
  if (!(res && res.revoked)) probeServer(serverById(id));
}

// menuButton is the summary of the list's ☰, in the header, where the
// focus goes back to once what it opened is done.
function menuButton() {
  return conn.menu ? conn.menu.button() : null;
}

// forgetAll forgets every kept login, from the ☰, once the user
// confirmed it in the shared box, a warning under the ☰ (AP AppPages v1.1,
// D17-A): each key revoked at its server as Forget login
// revokes it and the app signed out there, the fingerprint asked once per
// server where the app holds no session there, then forgotten on the phone
// (forgetAll, contract version 4); the toast names the servers that keep a
// key: left, which the app revokes at its next sign-in there as the same
// user, or forgotten on the phone alone; a key the server refused says nothing
// here (D142-A). An app before version 4 answers
// without them, and forgot on the phone alone.
function forgetAll() {
  window.MassimoParts.confirm(menuButton(), { kind: "warning", text: t("connect.forgetAllQuestion"), yes: t("connect.forgetAll"), onYes: async () => {
    const names = new Map(conn.servers.map((s) => [s.id, s.name || hostOf(s.lan || s.remote)]));
    const named = (ids) => ids.map((id) => names.get(id) || id).join(", ");
    let res;
    try {
      res = await conn.bridge.forgetAll();
    } catch (e) {
      // some may be off already: the list as it stands
      await loadServers();
      renderServers();
      say(t("connect.loginOffFailed", { error: e.message }), { kind: "error" });
      return;
    }
    await loadServers();
    renderServers();
    failureGone(["forget"]);
    if (!res || !Array.isArray(res.revoked) || !Array.isArray(res.left) || !Array.isArray(res.local)) {
      say(t("connect.forgotAllPhone"));
      return;
    }
    // a refused key adds no sentence (AP MobileApp, D142-A), but "its key revoked" is not said where one was refused
    if (!res.left.length && !res.local.length) {
      say(t(Array.isArray(res.refused) && res.refused.length ? "connect.forgotAllPhone" : "connect.forgotAll"));
      return;
    }
    let text = t("connect.forgotAllPhone");
    if (res.left.length) text += " " + tn("connect.forgotKeysLeft", res.left.length, { names: named(res.left) });
    if (res.local.length) text += " " + tn("connect.forgotKeysLocal", res.local.length, { names: named(res.local) });
    say(text, { kind: "warning" });
  } });
}

// askRemove asks, in the shared box, a warning, floating from the row's ⋯
// (AP AppPages v1.2, Block 12, D23-A), whether to remove a server, and
// removes it (removeServer) on Yes, the ⋯ turning meanwhile. The question
// says what Remove does: the server leaves the list, and where it answers
// the app is signed out there, the kept login's key revoked first where
// one is kept; it warns of a key or a session left.
function askRemove(id, menu) {
  const s = serverById(id);
  if (!s) return;
  const left = keysLeft(s).filter((k) => k.refused !== true);
  const refused = keysLeft(s).filter((k) => k.refused === true);
  const unended = sessionsLeft(s);
  let question = s.login ? t("connect.removeQuestionLogin", { name: s.name }) : t("connect.removeQuestion", { name: s.name });
  if (left.length) question += " " + tn("connect.removeKeysLeft", left.length, { ids: left.map((k) => k.id).join(", ") });
  if (refused.length) question += " " + tn("connect.removeKeysRefused", refused.length, { ids: refused.map((k) => k.id).join(", "), name: s.name }); // D142-A
  if (unended.length) question += " " + tn("connect.removeSessionsLeft", unended.length, { ids: unended.map((x) => x.id).join(", ") });
  window.MassimoParts.confirm(menu.button(), { kind: "warning", text: question, yes: t("connect.remove"), onYes: () => menu.run(() => removeServer(id)) });
}

// removeServer forgets a server, its certificate, its session and its
// kept login, the login forgotten first as Forget login does, else the session
// signed out, at the address the probe chose (remove, contract version 5),
// and says so in the toast: the login's key revoked, the ids of the phone's
// keys and sessions still valid there, whether their revoke codes end them
// the next time the app reaches the server (`pending`, contract version 6),
// and a key listed at the server alone, to revoke under My profile. An
// error is said in a toast naming the server, the list read again for what
// the app did before it. The row's ⋯ hands the focus on as the row goes (serverhead.tsx).
async function removeServer(id) {
  const s = serverById(id);
  const p = conn.probes[id] || {};
  const url = p.state === "lan" || p.state === "remote" ? p.send : "";
  let res;
  try {
    res = await conn.bridge.remove(id, url);
  } catch (e) {
    failed(null, s, "remove", null, "connect.removeFailedOf", e.message); // no line: the ⋯'s toast names the server
    await loadServers();
    renderServers();
    probeServer(serverById(id)); // the server stays, perhaps gone since the last probe (D108-A)
    return;
  }
  conn.servers = conn.servers.filter((x) => x.id !== id);
  delete conn.probes[id];
  takeBack(id); // what said it does not answer goes with it
  if (conn.open === id) settingsClosed(); // another server's settings may be open: the ⋯ removes any
  renderServers();
  const name = s ? s.name || hostOf(s.lan || s.remote) : "";
  const ids = (list) => (Array.isArray(list) ? list.filter((k) => Number.isInteger(k) && k > 0 && k <= MAX_KEY_ID) : []);
  const keys = ids(res && res.keys);
  const refused = ids(res && res.refused); // the keys the server refused (D139-A, D142-A)
  const unended = ids(res && res.sessions);
  let text = res && res.revoked === true ? t("connect.removedRevoked", { name }) : t("connect.removed", { name });
  if (keys.length) text += " " + tn("connect.removedKeys", keys.length, { ids: keys.join(", ") });
  if (refused.length) text += " " + tn("connect.removedKeysRefused", refused.length, { ids: refused.join(", "), name }); // D142-A
  if (unended.length) text += " " + tn("connect.removedSessions", unended.length, { ids: unended.join(", ") });
  if (res && res.pending === true) text += " " + t("connect.removedPending");
  if (res && res.local === true) text += " " + t("connect.removedKeyListed");
  if (res && res.refusedUnknown === true) text += " " + t("connect.removedKeyRefusedUnknown", { name }); // D142-A
  // a key or a session refused or listed there is the user's to act on; where the app ends what is left later by itself
  // (pending, whose keys and sessions the answer lists too), the message only says so
  const listed = refused.length || (res && (res.local === true || res.refusedUnknown === true));
  const waits = !listed && res && res.pending === true;
  say(text, { kind: waits ? "info" : listed || keys.length || unended.length ? "warning" : "success" });
}

// --- the page links: Servers, Add server and Settings -----------------

// PAGE_VIEWS are the list's pages, in the row's order (src/connect.tsx):
// the Servers card's list, the Add card, and App settings, whose link the
// app has where it keeps settings.
const PAGE_VIEWS = ["servers", "add", "app"];

// firstPage is the page the list opens at, and Back returns to: Servers
// once a server is saved, Add server while none is.
function firstPage() {
  return conn.servers.length > 0 ? "servers" : "add";
}

// pageNow is the page shown: the one chosen, else the first; App settings
// only where the app has them.
function pageNow() {
  const p = conn.page;
  if (p === "app" && !can("settings")) return firstPage();
  return PAGE_VIEWS.includes(p) ? p : firstPage();
}

// renderPages shows the page chosen: the Servers card's list and its ↻
// for Servers, the Add card, or App settings, the row of page links with
// the one shown marked; and tells the app what is open (syncBack).
function renderPages() {
  const now = pageNow();
  $("servers-body").classList.toggle("hidden", now !== "servers");
  $("probe-btn").classList.toggle("hidden", now !== "servers");
  $("add").classList.toggle("hidden", now !== "add");
  $("app-card").classList.toggle("hidden", now !== "app");
  if (conn.links) conn.links.show(now, can("settings"));
  syncBack();
}

// initPages draws the row of page links into the Servers card's head,
// where the bundle has it; a link chosen shows its page (showPage).
function initPages() {
  const parts = window.MassimoParts;
  if (!parts || typeof parts.pageLinks !== "function") return;
  conn.links = parts.pageLinks($("page-links"), showPage);
}

// focusLinks gives the focus to the link of the page shown (found by its
// view, the row being drawn again a moment later), where a page
// closed or a server removed leaves it nowhere.
function focusLinks() {
  const link = document.querySelector(`#page-links .page-link[data-view="${pageNow()}"]`);
  if (link) link.focus();
}

// showPage shows a page: a link chosen, Back, a server added; null is the
// first page. The Add page starts discovery, as it opens from a link; App
// settings are noted in the page's address, which the app loads again once
// it took another appearance (initApp), and the note goes with them. A page
// other than the first counts as open for Back (anyOpen); no page takes the
// focus, which stays on the link chosen.
function showPage(view) {
  const was = pageNow();
  conn.page = view && view !== firstPage() ? view : null;
  const now = pageNow();
  if (now === was) {
    renderPages();
    return;
  }
  if (was === "add") showResult($("add-msg"), "", false);
  if (was === "app") {
    showResult($("app-msg"), "", false);
    history.replaceState(history.state, "", location.pathname + location.search);
  }
  if (now === "app") history.replaceState(history.state, "", location.pathname + location.search + APP_HASH);
  renderPages();
  if (now === "add") search();
}

// applyAppearance gives the page the app's appearance, as theme.js gives
// the web UI its mode: data-theme on <html>, and the browser's own
// controls with it; the app gives the same to every server's page set to
// "as the system", through the phone's mode it sets for itself.
function applyAppearance(a) {
  const root = document.documentElement;
  if (a === "light" || a === "dark") {
    root.dataset.theme = a;
    root.style.colorScheme = a;
  } else {
    root.removeAttribute("data-theme");
    root.style.colorScheme = "";
  }
}

// saveAppearance keeps the appearance chosen (saveSettings) and gives it
// to the page; one the app refused is said in the card, the choice as
// it was.
async function saveAppearance() {
  const sel = $("app-appearance");
  const want = Object.assign({}, conn.app, { appearance: sel.value });
  let saved;
  try {
    saved = await whileBusy(sel, () => conn.bridge.saveSettings(want));
  } catch (e) {
    sel.value = conn.app.appearance;
    showResult($("app-msg"), t("connect.saveFailed", { error: e.message }), false);
    return;
  }
  conn.app = Object.assign({ appearance: "system" }, saved || want);
  applyAppearance(conn.app.appearance);
  showResult($("app-msg"), "", true);
}

// initApp reads the app's settings where it has them and gives the page
// its appearance, which App settings offer to change only once the read
// is over, as the system where it failed; App settings open again where
// the address says they were open when the app loaded the page anew.
async function initApp() {
  if (!can("settings")) return;
  try {
    conn.app = Object.assign({ appearance: "system" }, (await conn.bridge.settings()) || {});
  } catch (e) {
    conn.app = { appearance: "system" };
  }
  if (!APPEARANCES.includes(conn.app.appearance)) conn.app.appearance = "system";
  $("app-appearance").value = conn.app.appearance;
  $("app-appearance").disabled = false;
  applyAppearance(conn.app.appearance);
  if (location.hash === APP_HASH) showPage("app");
}

// initMenu draws the list's ☰ in the header, the shared menu
// (MassimoParts.menu, src/listmenu.tsx), its entries calling the page's
// actions; what it holds is told at renderMenu.
function initMenu() {
  const parts = window.MassimoParts;
  if (parts && typeof parts.menu === "function") {
    conn.menu = parts.menu($("list-menu"), { signOutAll, forgetAll, exit: exitApp });
  }
  $("app-appearance").addEventListener("change", saveAppearance);
}

// initVersion notes the app's version where the bridge gives it (about,
// contract version 7), and whether the phone has a strong biometric
// enrolled (its can, conn.can); the ☰'s first row shows it, Massimo's mark,
// the version and its copy icon, a tap on either copying the whole version
// and closing the ☰ (VersionRow, src/shared/server.tsx; AP MobileApp,
// D115-D). No row where the bridge has no about, or it gives no version.
async function initVersion() {
  if (!can("about")) return;
  let v = "";
  try {
    const a = (await conn.bridge.about()) || {};
    v = typeof a.version === "string" ? a.version.trim() : "";
    conn.can = a.can !== false;
  } catch (e) {
    return;
  }
  conn.version = v;
  renderMenu();
}

// askCan reads again whether the phone has a strong biometric enrolled
// (about's can, contract version 7), as a server's settings open, since
// the user may have enrolled one meanwhile: Store login follows.
async function askCan() {
  if (!can("about")) return;
  let a;
  try {
    a = (await conn.bridge.about()) || {};
  } catch (e) {
    return;
  }
  const c = a.can !== false;
  if (c === conn.can) return;
  conn.can = c;
  renderServers();
}

// exitApp ends the app as a swipe from the recent apps does (exit,
// contract version 7; AP MobileApp, D91-A): the sessions held in memory
// dropped, each one recorded as held left to its revoke code at the next
// start's contact, nothing sent to a server, the app out of the recent
// apps.
async function exitApp() {
  try {
    await conn.bridge.exit();
  } catch (e) {
    say(e.message, { kind: "error" });
  }
}

// --- Back -------------------------------------------------------------

// panelShown notes that a server's settings panel ("settings") was opened,
// or closed, and tells the app what is open (syncBack).
function panelShown(name, on) {
  conn.panels = conn.panels.filter((x) => x !== name);
  if (on) conn.panels.push(name);
  syncBack();
}

// boxes is the number of floating boxes open (MassimoParts.open of
// src/shared/popup.ts): a question that floats from a button, a dialog of
// the shared parts; 0 where the bundle is not loaded.
function boxes() {
  const parts = window.MassimoParts;
  return parts && typeof parts.open === "function" ? parts.open() : 0;
}

// anyOpen reports whether anything is open that Back closes: a box (the ☰
// is one), a dialog (the fingerprint sheet, the move sheet, the link's; the
// password's is a box of the shared parts), a sheet asked or waiting (the
// queue, AP AppPages v2.2, Block 33: one that closed leaves it open until the
// next has opened, so that Back is never told nothing is open between two
// sheets), a panel, the settings' question among them, a page other than
// the first.
function anyOpen() {
  return boxes() > 0 || $("fp-dialog").open || $("move-dialog").open || $("link-dialog").open || sheets.active || sheets.waiting.length > 0 || pageNow() !== firstPage() ||
    conn.panels.length > 0;
}

// syncBack tells the app, through backOpen (contract version 10), whether
// anything is open, ahead of the Back that would reach it: the app's back
// callback is on while it is, and leaves the app while it is not. Told when
// the state changes alone, and once at the first call; a call that failed
// is told again at the next change.
function syncBack() {
  if (!can("backOpen")) return;
  const open = anyOpen();
  if (open === back.told) return;
  back.told = open;
  conn.bridge.backOpen(open).catch(() => {
    if (back.told === open) back.told = null;
  });
}

// onBack takes the app's event back, its Back with the page's state open:
// the top layer closes (closeTop), and the page tells its state again, as
// a layer that stays (a box held, the settings asking) leaves it open.
function onBack() {
  closeTop();
  syncBack();
}

// closeTop closes what Back closes, the topmost first: the sheet that is
// open (one at a time, AP AppPages v2.2, Block 33), the fingerprint sheet as
// its Cancel does (askTrust resolves false), the move sheet as its Not now
// does, the link's as its Cancel does, the next that waits then opening;
// while one closes and the next is not open yet, Back does nothing more; then
// a floating box, among them the password's dialog
// and the ☰, as Escape closes it (MassimoParts.closeTop; askPassword
// resolves null), the focus going back to the button where it was in the box
// or on the button, a held one staying, before the panel under it (D3-A,
// D13-A); else a page other than the first, which Back shows the first page
// instead (Servers once a server is
// saved); else a server's settings, with changes asking first, the focus
// where its own close puts it.
function closeTop() {
  for (const id of ["fp-dialog", "move-dialog", "link-dialog"]) {
    if ($(id).open) {
      $(id).close();
      return;
    }
  }
  if (sheets.active) return; // the hand-over: a sheet closed, the next not open yet
  if (boxes() > 0) {
    window.MassimoParts.closeTop();
    return;
  }
  if (pageNow() !== firstPage()) {
    showPage(null);
    focusLinks();
    return;
  }
  if (!conn.panels.includes("settings")) return;
  if (!conn.open) panelShown("settings", false); // gone by other means: nothing to close
  else closeSettingsAsked();
}

// initBack wires Back: the floating boxes' (MassimoParts.watch), the ☰
// among them, opening and closing tell the app what is open.
function initBack() {
  const parts = window.MassimoParts;
  if (parts && typeof parts.watch === "function") parts.watch(syncBack);
}

// --- adding a server --------------------------------------------------

// keyForm reports whether fp is a CA key's fingerprint, `SHA256:` and
// base64, as `massimo tls show` writes it, and not a certificate's, hex
// pairs between colons.
function keyForm(fp) {
  return !!fp && fp.split(":").length === 2;
}

// showFingerprint writes a fingerprint into an element so that a line
// breaks only after one of its colons, never inside a pair of digits,
// and a copy of it is the fingerprint as it is.
function showFingerprint(el, fp) {
  clear(el);
  el.classList.toggle("ca-key", keyForm(fp));
  const parts = (fp || "").split(":");
  parts.forEach((part, i) => {
    el.append(i < parts.length - 1 ? part + ":" : part);
    if (i < parts.length - 1) el.appendChild(document.createElement("wbr"));
  });
}

// fingerprintCopy makes the fingerprint shown in el copy what get()
// returns, the colon form, on a tap as the sign-in card's does (its text
// stays the bare fingerprint, its breaks in it), and returns its copy
// icon. The icon is named name; the fingerprint keeps its own text as its
// accessible name, which a user compares before trusting it, and has name
// as its tooltip only (fingerprintName).
function fingerprintCopy(el, get, name) {
  copyable(el, get, name);
  fingerprintName(el, name);
  return copyIcon(get, name);
}

// fingerprintName gives the fingerprint el the tooltip name, without an
// aria-label, which would replace its text as its accessible name.
function fingerprintName(el, name) {
  el.removeAttribute("aria-label");
  el.title = name;
}

// The fingerprints the sheet shows now, which its copy icons (the markup's)
// copy.
const fpSheetCopy = { old: "", fresh: "" };

// initFingerprintSheet puts a copy icon beside each fingerprint of the
// sheet, the markup's boxes (.copy-pair), once; they copy the fingerprints
// askTrust has set (fpSheetCopy).
function initFingerprintSheet() {
  $("fp-old").after(fingerprintCopy($("fp-old"), () => fpSheetCopy.old, ""));
  $("fp-new").after(fingerprintCopy($("fp-new"), () => fpSheetCopy.fresh, ""));
  nameFingerprintSheet();
}

// nameFingerprintSheet names the sheet's fingerprints and their icons in
// the page's language of the time.
function nameFingerprintSheet() {
  // the new one is the certificate's, or the CA key's, as its label says (askTrust)
  const fresh = $("fp-new-ca").classList.contains("hidden") ? "connect.fpCopyNew" : "connect.fpCopyCA";
  for (const [id, key] of [["fp-old", "connect.fpCopyOld"], ["fp-new", fresh]]) {
    fingerprintName($(id), t(key));
    copyLabel($(id).nextElementSibling, t(key));
  }
}

// askTrust shows the fingerprint sheet for the server at url and
// resolves true when the user trusts the certificate: fresh, the
// server's, for the first time, or in place of old, the one trusted
// until now, whose change it warns of. With ca, fresh is the fingerprint
// of the key of the box's CA that signed the certificate, which is what
// the app then pins; from is the address a redirect led here from, which
// the sheet names beside url; with trusted, a redirect's target whose
// certificate the phone trusts, where the question is the address. While
// it shows, Back closes it as Cancel does (syncBack, closeTop). A sheet that
// is asked while another is asked or open waits its turn (inSheets).
function askTrust(ask) {
  return inSheets("fp-dialog", () => trustSheet(ask));
}

// trustSheet draws and shows askTrust's sheet, at its turn in the queue.
function trustSheet({ url, old, fresh, ca, from, trusted }) {
  const dlg = $("fp-dialog");
  const params = { address: hostOf(url) };
  $("fp-title").textContent = old ? t("connect.fpChangedTitle") : trusted ? t("connect.movedTitle") : t("connect.fpTitle");
  const text = trusted ? "connect.movedText" : old ? (ca ? "connect.fpCaChangedText" : "connect.fpChangedText") : ca ? "connect.fpCaText" : "connect.fpText";
  const moved = from ? t("connect.fpMoved", { from, address: url }) + " " : "";
  $("fp-text").textContent = moved + t(text, params);
  // the label of the two that the sheet holds, each translated with the page
  $("fp-new-cert").classList.toggle("hidden", !!ca);
  $("fp-new-ca").classList.toggle("hidden", !ca);
  // the command on the box is code and copies itself, inside the sentence (AP MobileApp, D194-D)
  $("fp-compare").replaceChildren(...tNodes(ca ? "connect.fpCaCompare" : "connect.fpCompare", { command: copyEl("massimo tls show", { icon: true, cls: "mono tls-command" }) }));
  $("fp-old-row").classList.toggle("hidden", !old);
  showFingerprint($("fp-old"), old);
  showFingerprint($("fp-new"), fresh);
  fpSheetCopy.old = old;
  fpSheetCopy.fresh = fresh;
  nameFingerprintSheet();
  dlg.classList.toggle("fp-changed", !!old);
  return new Promise((resolve) => {
    let trusted = false;
    $("fp-trust").onclick = () => {
      trusted = true;
      dlg.close();
    };
    $("fp-cancel").onclick = () => dlg.close();
    dlg.onclose = () => {
      $("fp-trust").onclick = null;
      $("fp-cancel").onclick = null;
      dlg.onclose = null;
      resolve(trusted);
      syncBack();
    };
    dlg.showModal();
    $("fp-cancel").focus();
    syncBack(); // Back closes the sheet as its Cancel does (closeTop)
  });
}

// addServer probes the addresses of a server to add and adds it at the
// first that answers, after the fingerprint sheet where its certificate
// is not one the phone trusts; what happened goes to the toast. A server
// already in the list by its node is left as it is (saveNew), with keep,
// a link's, not even an empty address of it filled. Where none answers,
// follow, the https:// address typed, is asked whether it redirects to a
// link (addLink). It resolves whether the server is in the list now.
//
// An address that redirects (D25-C) gives its target's address to the
// server only where it moved for good on the same host, over TLS from an
// address that passed, and the target passed its check. Else the address
// typed is saved, and unless it moved so, the user is asked first, naming
// both addresses: on the sheet of the target's certificate, or, where the
// phone trusts that one, about the redirect itself, whose certificate the
// server then trusts for that target (movedFp).
async function addServer(urls, { name, node, keep, follow }) {
  let results;
  try {
    results = (await conn.bridge.probe(urls, "")) || [];
  } catch (e) {
    say(t("connect.noAnswer", { address: hostOf(urls[0]) }) + " " + e.message, { kind: "error" });
    return false;
  }
  // the step down from https:// to http:// is none for a node known with a CA (AP ServerTrust, D3-A)
  const caOverPlain = (x) => (x && x.ok && x.node && plainHTTP(x.moved_to || x.url) && conn.servers.find((s) => s.node === x.node && hasCA(s))) || null;
  const r = results.find((x) => x && !caOverPlain(x) && (x.ok || (x.trusted === false && x.fingerprint)));
  if (!r) {
    const known = results.map(caOverPlain).find(Boolean);
    if (known) {
      say(t("connect.knownPlain", { name: shownName(known) }), { kind: "error" });
      return false;
    }
    const link = follow && conn.bridge.followLink ? await conn.bridge.followLink(follow).catch(() => null) : null;
    if (link) return addLink(link);
    const failed = results.find((x) => x && x.error);
    say(t("connect.noAnswer", { address: hostOf(urls[0]) }) + (failed ? " " + failed.error : ""), { kind: "error" });
    return false;
  }
  let answer = r;
  let fp = "";
  let movedFp = "";
  const sheet = (x, trusted) => ({ url: x.moved_to || x.url, old: "", fresh: x.ca || x.fingerprint, ca: !!x.ca, from: x.moved_to ? x.url : "", trusted });
  const no = (key) => {
    say(t(key), { kind: "error" });
    return false;
  };
  if (!r.ok) {
    if (!(await askTrust(sheet(r, false)))) return no("connect.notTrusted");
    fp = r.fingerprint;
    // the address typed is asked again with what was trusted, and has to lead where the sheet said
    try {
      [answer] = (await conn.bridge.probe([r.url], fp)) || [];
    } catch (e) {
      answer = { ok: false, error: e.message };
    }
    if (!answer || !answer.ok || (r.moved_to && answer.moved_to !== r.moved_to)) {
      say(t("connect.noAnswer", { address: hostOf(r.url) }) + (answer && answer.error ? " " + answer.error : ""), { kind: "error" });
      return false;
    }
  }
  // a target the first sheet did not name
  if (answer.moved_to && !takes(answer) && !(fp && r.moved_to)) {
    if (!(await askTrust(sheet(answer, true)))) return no("connect.movedNotAdded");
    // a server with a CA passes its check at every target; one without trusts the target's certificate beside its own
    if (!(fp && r.ca) && answer.fingerprint !== fp) movedFp = answer.fingerprint;
  }
  const url = takes(answer) ? answer.moved_to : answer.url || r.url;
  return saveNew({ name, url, node: answer.node || node || "", fp, movedFp, keep });
}

// takes says whether a probe's redirect gives its target to the server:
// it moved for good on the same host (D25-C).
function takes(x) {
  return !!x.moved_to && x.moved_for_good === true && new URL(x.moved_to).hostname === new URL(x.url).hostname;
}

// --- the link that adds a server (contract version 12) --------------------

// askLink shows the server a link names, its name and addresses as the
// link gives them, and resolves true when the user adds it; Back closes it
// as Cancel does (syncBack, closeTop). A link that comes while another sheet
// is asked or open waits its turn (inSheets). With skip, a function that
// finds the link's server saved at its turn, the sheet is not shown, and the
// answer is null; turn is called at the turn, before the sheet is drawn.
function askLink(link, { skip, turn } = {}) {
  return inSheets("link-dialog", () => {
    if (turn) turn();
    return skip && skip() ? Promise.resolve(null) : linkSheet(link);
  });
}

// linkSheet draws and shows askLink's sheet, at its turn in the queue.
function linkSheet(link) {
  const dlg = $("link-dialog");
  $("link-name").textContent = link.name || hostOf(link.addresses[0]);
  clear($("link-addresses"));
  for (const a of link.addresses) $("link-addresses").appendChild(textEl("li", a));
  return new Promise((resolve) => {
    let add = false;
    $("link-add").onclick = () => {
      add = true;
      dlg.close();
    };
    $("link-cancel").onclick = () => dlg.close();
    dlg.onclose = () => {
      $("link-add").onclick = null;
      $("link-cancel").onclick = null;
      dlg.onclose = null;
      resolve(add);
      syncBack();
    };
    dlg.showModal();
    $("link-cancel").focus();
    syncBack();
  });
}

// addLink adds the server of a link, after asking (AP ServerTrust, "The
// link and its code"). A link of a node the list has changes nothing of the
// saved server and sends nothing. Nothing of the link's addresses is asked
// before the user adds. No fingerprint is compared where an address answers
// with the link's node and a CA of the link's fingerprint, or with the
// link's node over a certificate the phone trusts; else the server is added
// as at an address typed, its trust question asked. Where the link has a
// `ca` and the address answered over a certificate the phone trusts, the key
// of the address's signed answer must be the link's (checkLinkCa): a server
// whose key is another's is not added, and one whose key is the link's takes
// the link's other addresses and has the key pinned as confirmed. It resolves
// whether the server was added. turn, where given, is called as the link's turn comes:
// at its sheet's turn in the queue, or at once where no sheet is asked
// (takeLinks shows the first page then, AP AppPages v2.2, Block 33). A link
// that waited behind another asks again whether its node is in the list now.
async function addLink(link, turn) {
  if (link.error) {
    if (turn) turn();
    say(t(link.error === "newer" ? "connect.link.newer" : "connect.link.none"), { kind: "error" });
    return false;
  }
  const known = () => conn.servers.find((s) => s.node === link.node);
  const knownSaid = () => say(t("connect.knownNotChanged", { name: shownName(known()), address: savedAt(known()) }), { kind: "error" });
  if (known()) {
    if (turn) turn();
    knownSaid();
    return false;
  }
  const asked = await askLink(link, { skip: known, turn });
  if (asked === null) {
    knownSaid();
    return false;
  }
  if (!asked) return false;
  // the sheet that was open before this one may have added the same server, its save still on its way as this one opened
  if (known()) {
    knownSaid();
    return false;
  }
  let results;
  try {
    results = (await conn.bridge.probe(link.addresses, "")) || [];
  } catch (e) {
    say(t("connect.noAnswer", { address: hostOf(link.addresses[0]) }) + " " + e.message, { kind: "error" });
    return false;
  }
  // the addresses that are the link's server without a question, and the fingerprint its CA signed
  const ours = [];
  let fp = "";
  for (const r of results) {
    if (!r) continue;
    let answer = r;
    let pinned = "";
    if (!r.ok) {
      if (!(r.trusted === false && r.fingerprint && link.ca && r.ca === link.ca)) continue;
      [answer] = (await conn.bridge.probe([r.url], r.fingerprint).catch(() => [])) || [];
      pinned = r.fingerprint;
    }
    if (!answer || !answer.ok || answer.node !== link.node || (answer.moved_to && !takes(answer))) continue;
    ours.push(takes(answer) ? answer.moved_to : answer.url || r.url);
    if (!fp) fp = pinned;
  }
  if (!ours.length) return addServer(link.addresses, { name: "", node: "", keep: true });
  // an address the phone trusts answered: the link's `ca` is compared with the key it proves (the app pins the key on a match)
  let linkCa = "";
  if (!fp && link.ca && conn.bridge.linkKey) {
    const checked = await checkLinkCa(link, ours);
    if (checked === false) return false;
    if (checked) linkCa = link.ca;
  }
  const where = (url) => (isPrivateHost(new URL(url).hostname) ? "lan" : "remote");
  const urls = { lan: "", remote: "" };
  // the addresses that answered first; then, where a CA is pinned, which alone can answer at them, the link's others
  for (const u of fp || linkCa ? [...ours, ...link.addresses] : ours) urls[where(u)] = urls[where(u)] || u;
  return saveNew({ name: link.name, url: ours[0], node: link.node, fp, linkCa, keep: true, urls });
}

// checkLinkCa compares the link's `ca` with the key that the signed answer of
// the first of urls the app asks proves (linkKey): true for a match, which
// the app keeps for the save, false for no match or an address that did not
// prove itself, said as such, nothing added, and null where no address is
// asked (plain, or written as a number), so that the link's `ca` stays unused
// as it was.
async function checkLinkCa(link, urls) {
  for (const url of urls) {
    let r;
    try {
      r = await conn.bridge.linkKey(url, link.node, link.ca);
    } catch (e) {
      say(t("connect.link.unproven", { address: hostOf(url) }), { kind: "error" });
      return false;
    }
    if (!r) continue;
    if (!r.match) {
      say(t("connect.link.caOther", { address: hostOf(url) }), { kind: "error" });
      return false;
    }
    return true;
  }
  return null;
}

// takeLinks asks about the link an intent carried, and about those that
// arrive meanwhile, one after the other. One whose event comes while the
// app's answer that none waits is still on its way is asked for again.
async function takeLinks() {
  if (!conn.bridge.takeLink) return;
  conn.linkWaits = true;
  if (conn.linking) return; // the loop under way sees linkWaits
  conn.linking = true;
  try {
    while (conn.linkWaits) {
      conn.linkWaits = false;
      const link = await conn.bridge.takeLink();
      if (!link) continue;
      await addLink(link, () => showPage(null));
      conn.linkWaits = true; // the app keeps one link: another may have come
    }
  } catch (e) {
    say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
  } finally {
    conn.linking = false;
  }
}

// fillsKnown reports whether Add may give a server already in the list
// the address url: only into its empty slot where, an https address that
// answers with the server's node and passes the check of its CA, or shows
// the very certificate pinned for it where it has none.
// Anything else (another certificate, http, an address in place of one it
// has, a server with no pin) is changed in its settings by hand.
async function fillsKnown(known, where, url) {
  if (!known.fp || known[where] || !url.startsWith("https://")) return false;
  let r;
  try {
    [r] = (await conn.bridge.probe([url], known.fp, known.id)) || [];
  } catch (e) {
    return false;
  }
  return !!r && r.ok === true && !r.moved_to && r.node === known.node && (!!known.ca_fingerprint || r.fingerprint === known.fp);
}

// saveNew keeps a server that answered: a new one named as discovery
// heard its node where it did, else by its address, until discovery
// hears it (takeHeardName), opened at start where it is the first; one
// in the list by its node changes nothing of it (fillsKnown aside, and
// never with keep), and says where its address and certificate are
// changed. urls, a link's, are both addresses of a new one. The Add card
// closes, and the server's row takes the focus.
async function saveNew({ name, url, node, fp, linkCa, movedFp, keep, urls }) {
  const where = isPrivateHost(new URL(url).hostname) ? "lan" : "remote";
  const known = node ? conn.servers.find((s) => s.node === node) : null;
  const heard = node ? conn.heard[node] : "";
  let saved;
  try {
    if (known) {
      if (keep || !(await fillsKnown(known, where, url))) {
        say(t("connect.knownNotChanged", { name: known.name, address: savedAt(known) }), { kind: "error" });
        return false;
      }
      saved = await conn.bridge.save(Object.assign({}, known, { [where]: url }));
    } else {
      const at = urls || { lan: where === "lan" ? url : "", remote: where === "remote" ? url : "" };
      saved = await conn.bridge.save({ name: name || heard || hostOf(url), node, ...at, fp: "", ask: "start", push: false, start: conn.servers.length === 0, ...(linkCa ? { link_ca: linkCa } : {}) });
      if (fp) await conn.bridge.trust(saved.id, fp, true);
      if (movedFp) await conn.bridge.trust(saved.id, movedFp);
    }
  } catch (e) {
    say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
    return false;
  }
  await loadServers();
  conn.found = conn.found.filter((f) => !(node && f.node === node) && f.url !== url);
  renderFound();
  showPage(null);
  renderServers();
  say(known ? t("connect.known", { name: saved.name }) : t("connect.added", { name: saved.name }));
  const open = document.querySelector(`.server-row[data-id="${CSS.escape(saved.id)}"] .server-open`);
  if (open) open.focus();
  probeServer(serverById(saved.id));
  return true;
}

// addAddress adds the server at the address typed; one that is not an
// address is said under the field, where it is typed.
async function addAddress() {
  const input = $("add-address");
  const msg = $("add-msg");
  const text = input.value.trim();
  const button = $("add-form").querySelector("button[type=submit]");
  // a pasted link, read by its form alone, which sends nothing
  const link = conn.bridge.readLink ? await conn.bridge.readLink(text).catch(() => null) : null;
  let add;
  if (link) add = () => addLink(link);
  else {
    const urls = addressURLs(text);
    if (!urls.length) {
      showResult(msg, t("connect.badAddress"), false, true);
      input.focus();
      return;
    }
    add = () => addServer(urls, { follow: /^https:\/\//i.test(text) ? text : "" });
  }
  showResult(msg, "", false);
  if (await whileBusy(button, add)) {
    input.value = "";
    warnPlain();
  }
}

// warnPlain warns under the address of a plain-HTTP URL typed outside
// the home network.
function warnPlain() {
  const urls = addressURLs($("add-address").value);
  $("add-warn").classList.toggle("hidden", !(urls.length === 1 && plainOutside(urls[0])));
}

// --- discovery ----------------------------------------------------------

// search asks the app to look for servers on the LAN; they arrive as
// found events while it runs.
async function search() {
  if (conn.searching) return;
  conn.searching = true;
  conn.searchError = "";
  renderFound();
  try {
    await conn.bridge.discover(SEARCH_MS);
  } catch (e) {
    conn.searchError = e.message;
  }
  conn.searching = false;
  renderFound();
}

// namedByAddress reports whether a server is still named by one of its
// addresses, as the page names a server added by its address (saveNew)
// or saved without a name (saveSettings): not by a name the user gave.
function namedByAddress(s) {
  return [s.lan, s.remote].some((u) => u && s.name === hostOf(u));
}

// takeHeardName names a saved server by the name discovery heard for its
// node while it is still named by its address; a name the user gave it
// stays. It resolves the server as it stands.
async function takeHeardName(s, name) {
  if (!name || name === s.name || !namedByAddress(s)) return s;
  try {
    keepServer(await conn.bridge.save(Object.assign({}, s, { name })));
  } catch (e) {
    return s; // named again at the next search
  }
  renderServers();
  return serverById(s.id) || s;
}

// onFound takes a server discovery found: a saved one by its node takes
// the name heard where it is named by its address (takeHeardName), then
// is noted for its LAN address (maybeMoveLan); any other is offered.
function onFound(svc) {
  const url = svc && serviceURL(svc);
  if (!url) return;
  const node = String(svc.node || "");
  const name = String(svc.name || "");
  const saved = node ? conn.servers.find((s) => s.node === node) : null;
  if (node) {
    conn.seen[node] = url;
    conn.heard[node] = name;
  }
  if (saved) {
    // an entry left at this address, or for this node, is a server saved now
    // (AP AppPages v2.2, Block 32, D43-A)
    const left = (x) => x.node === node || x.url === url;
    if (conn.found.some(left)) {
      conn.found = conn.found.filter((x) => !left(x));
      renderFound();
    }
    takeHeardName(saved, name).then(maybeMoveLan);
    return;
  }
  const f = { name: name || hostOf(url), url, node };
  // One entry an address and one a server (AP AppPages v2.2, Block 32,
  // D43-A): what is heard replaces the entry with its node or its address
  // where the list has one, and an entry left at that address by an older
  // announcement goes.
  const same = (x) => (node && x.node === node) || x.url === url;
  const at = conn.found.findIndex(same);
  const found = conn.found.filter((x) => !same(x));
  found.splice(at < 0 ? found.length : at, 0, f);
  conn.found = found;
  renderFound();
}

function foundRow(f) {
  const li = fromTemplate("tpl-found");
  li.dataset.url = f.url;
  const add = li.querySelector(".found-add");
  // Add adds the entry the list holds for the row's address at the tap, with
  // the name and the node last heard (AP AppPages v2.2, Block 32, D43-A).
  add.addEventListener("click", () =>
    whileBusy(add, () => {
      const now = conn.found.find((x) => x.url === li.dataset.url);
      return now ? addServer([now.url], { name: now.name, node: now.node }) : undefined;
    }));
  return li;
}

// plainState says a neutral state in its element (the search's, the server
// on the phone's): a result line of a state, with neither colour nor ×, nor
// end, in the colours of the element's own classes (showResult), taken back
// where there is no text; said only where the text changed, so that a
// screen reader is not told the same state at every render.
function plainState(el, text) {
  if (el.textContent !== text) showResult(el, text, true, true, null, true);
}

// renderFound brings the found servers up to date row by row, and says
// how the search goes.
function renderFound() {
  const list = $("found-list");
  const rows = new Map([...list.children].map((li) => [li.dataset.url, li]));
  for (const f of conn.found) {
    let li = rows.get(f.url);
    rows.delete(f.url);
    if (!li) {
      li = foundRow(f);
      list.appendChild(li);
    }
    li.querySelector(".found-name").textContent = f.name;
    showWhere(li.querySelector(".found-where"), hostOf(f.url), f.name);
  }
  for (const li of rows.values()) li.remove();
  let state = "";
  if (conn.searching) state = t("connect.searching");
  else if (conn.searchError) state = t("connect.searchFailed", { error: conn.searchError });
  else if (!conn.found.length) state = t("connect.foundNone");
  plainState($("found-state"), state);
  setBusy($("search-btn"), conn.searching);
}

// --- the server on the phone (AP MobileApp v2.0, Block 7) ---------------

// CORE_MODES are the modes the core runs in, the app's `mode` (docs/app.md,
// "The server on the phone's status"): off, the app a client only; foreground,
// while the app is open; permanent, always, in the background.
const CORE_MODES = ["off", "foreground", "permanent"];

// coreModeOf is the mode a status names, off for a status without one.
function coreModeOf(s) {
  return s && CORE_MODES.includes(s.mode) ? s.mode : "off";
}

// CORE_ADDON is what the card says in place of the state where the add-on app
// that runs the server, "Massimo Server", is not fine (the status's `addon`,
// docs/app.md, "The server on the phone's status"), and whether it offers the
// add-on's download (core.install()). "ok", like a status without the field,
// is none of these.
const CORE_ADDON = {
  absent: { text: "connect.coreAbsent", get: true },
  untrusted: { text: "connect.coreUntrusted" },
  update_addon: { text: "connect.coreUpdateAddon", get: true },
  update_app: { text: "connect.coreUpdateApp" },
  unreachable: { text: "connect.coreUnreachable" },
};

// renderCore draws the card from the status the app last gave (a call's
// answer, a `core` event), or from the last one where none is given: the
// add-on's state and what to do about it where it is not fine (CORE_ADDON),
// with nothing of the server to choose; else the mode chosen, each mode's
// switches and hints, the status line, the setup that Always still needs
// (needs_setup, core.setup()), and the way to the server's page where it runs.
// A control a call is saving shows the value chosen meanwhile (conn.coreOwn),
// as every setting saved at once does. st null is a status the app did not
// give (failed: the words), which leaves the card's controls off, since the
// app's state is not known.
function renderCore(st, failed) {
  if (st !== undefined) {
    conn.core = st && typeof st === "object" ? st : null;
    conn.coreFailed = conn.core ? "" : failed || "";
    conn.coreSeq++;
  }
  const read = !!conn.core;
  const s = conn.core || {};
  const addon = CORE_ADDON[s.addon];
  const mode = addon ? "off" : coreModeOf(s);
  const own = conn.coreOwn;
  const shown = own.mode || mode;
  for (const r of $("core-modes").querySelectorAll("input")) {
    r.checked = r.value === shown;
    r.disabled = !read;
  }
  $("core-boot").checked = (own.boot === undefined ? s.boot : own.boot) === true;
  $("core-boot").disabled = !read;
  $("core-lan").checked = (own.lan === undefined ? s.lan : own.lan) === true;
  $("core-lan").disabled = !read;
  $("core-card").setAttribute("aria-busy", conn.coreBusy ? "true" : "false");
  const permanent = mode === "permanent";
  $("core-modes").classList.toggle("hidden", !!addon);
  $("core-get").classList.toggle("hidden", !(addon && addon.get));
  $("core-setup-row").classList.toggle("hidden", !(permanent && s.needs_setup === true));
  $("core-boot-row").classList.toggle("hidden", !permanent);
  $("core-hint-notify").classList.toggle("hidden", !(permanent && s.notifications === false));
  $("core-hint-battery").classList.toggle("hidden", !(permanent && s.battery === false));
  $("core-lan-row").classList.toggle("hidden", mode === "off");
  // the server's owner: made before a mode runs (onCoreMode), its password set again where forgotten
  $("core-noowner-row").classList.toggle("hidden", !(mode !== "off" && s.owner === false));
  $("core-forgot-row").classList.toggle("hidden", !(!addon && s.owner === true));
  $("core-loopback").classList.toggle("hidden", mode === "off");
  $("core-lost").classList.toggle("hidden", mode === "off");
  $("core-open").classList.toggle("hidden", !(s.running === true && s.url));
  let text;
  if (!read) text = conn.coreFailed ? t("connect.coreUnread", { error: conn.coreFailed }) : "";
  else if (addon) text = t(addon.text);
  else if (s.starting === true) text = t("connect.coreStarting");
  else if (s.running === true) text = t("connect.coreRunning", { address: hostOf(s.url || s.address || "") });
  else if (s.error) text = t("connect.coreError", { error: s.error });
  else text = t("connect.coreStopped");
  plainState($("core-status"), text);
}

// coreSet sends one change of the card to the app, `field` the mode, boot or
// lan, and draws the status it answers; the control shows the value chosen
// until then, and a change of the card while one is sent is drawn back,
// as a setting saved at once does. The answer is drawn only if no event and
// no reading drew the card since the call was made (coreSeq, as readCore
// holds): the app takes the answer's status when the call runs and posts it
// later, while its own events are posted as the core moves, so an answer
// that left the app before such an event can arrive after it, and the older
// state would stand over the newer; the card then shows the newer one. A call
// that fails says so in a message, the app's words, and the card shows the
// state as it was. It resolves whether the app took it.
async function coreSet(field, value) {
  if (conn.coreBusy) {
    renderCore();
    return false;
  }
  const core = conn.bridge.core;
  const seq = conn.coreSeq;
  conn.coreBusy = true;
  conn.coreOwn = { [field]: value };
  renderCore();
  let ok = false;
  try {
    let st;
    if (field === "mode") st = await core.setMode(value);
    else if (field === "boot") st = await core.setBoot(value);
    else st = await core.setLan(value);
    ok = true;
    conn.coreBusy = false;
    conn.coreOwn = {};
    if (seq === conn.coreSeq) renderCore(st && typeof st === "object" ? st : conn.core);
    else renderCore();
  } catch (e) {
    conn.coreBusy = false;
    conn.coreOwn = {};
    renderCore();
    say(t("connect.coreFailed", { error: e.message }), { kind: "error" });
  }
  return ok;
}

// makeOwner opens the dialog that makes the phone's server's first owner
// (MassimoParts.phoneOwner, src/connectphone.tsx; D205-C), the mode chosen
// shown meanwhile, and reads the status again; it resolves whether one was
// made.
async function makeOwner(mode) {
  conn.coreAsking = true;
  if (mode) conn.coreOwn = { mode };
  renderCore();
  let made = false;
  try {
    made = await window.MassimoParts.phoneOwner($("phone-ask"), conn.bridge.core);
  } finally {
    conn.coreAsking = false;
    conn.coreOwn = {};
    renderCore();
    await readCore(false);
  }
  return made;
}

// onCoreMode takes a mode chosen: the one already held changes nothing, a
// mode that runs the server needs its owner first (makeOwner), "always" then
// asks, in the shared floating box, and calls setMode only at Yes (a
// notification stays, Android is asked for what the mode needs, the Cube
// accepts one client); another mode is sent at once. Cancel, Escape and a
// click outside leave the mode as it was.
async function onCoreMode(ev) {
  const input = ev.target;
  const mode = input.value;
  if (conn.coreBusy || conn.coreAsking || mode === coreModeOf(conn.core)) {
    renderCore();
    return;
  }
  if (mode !== "off" && !(conn.core && conn.core.owner === true) && !(await makeOwner(mode))) {
    focusCoreMode(input);
    return;
  }
  if (mode !== "permanent") {
    coreSet("mode", mode);
    return;
  }
  conn.coreAsking = true;
  conn.coreOwn = { mode };
  renderCore();
  window.MassimoParts.confirm(input, {
    text: t("connect.coreAlwaysQuestion"),
    yes: t("connect.coreAlwaysYes"),
    onYes: async () => {
      conn.coreAsking = false;
      await coreSet("mode", mode);
    },
    onNo: () => {
      conn.coreAsking = false;
      conn.coreOwn = {};
      renderCore();
      focusCoreMode(input);
    },
  });
}

// focusCoreMode puts the focus on the mode that stands after a choice that was
// not taken, unless the user has gone elsewhere (a click on another control).
function focusCoreMode(from) {
  const at = document.activeElement;
  const r = $("core-mode-" + coreModeOf(conn.core));
  if (r && (!at || at === document.body || at === from)) r.focus();
}

// makeOwnerAsked opens the owner's dialog at Create the owner; the line goes
// with the owner made, so the focus goes to the mode that stands.
async function makeOwnerAsked() {
  if (conn.coreAsking) return;
  if (await makeOwner("")) focusCoreMode(null);
}

// forgotPassword opens the dialog that sets a password of the phone's server
// again (MassimoParts.phonePassword, src/connectphone.tsx; D206-C) and says
// whose it set.
async function forgotPassword() {
  if (conn.coreAsking) return;
  conn.coreAsking = true;
  let name = null;
  try {
    name = await window.MassimoParts.phonePassword($("phone-ask"), conn.bridge.core);
  } finally {
    conn.coreAsking = false;
  }
  if (name) say(t("connect.phonePasswordDone", { name }));
  await readCore(false);
}

// coreOpenOnPhone runs a call of the card that opens something of the phone's
// and answers nothing, the status changing by events: "install", the add-on's
// download page, or "setup", Massimo Server's setup. A call that fails says so
// in a message, in the app's words.
async function coreOpenOnPhone(name) {
  try {
    await conn.bridge.core[name]();
  } catch (e) {
    say(t("connect.coreFailed", { error: e.message }), { kind: "error" });
  }
}

// openCore opens the phone's own server in the app: the saved server whose
// address is the one the core gave, else the server added at it first, as
// the Add card adds an address typed, named "This phone"; then opened as a
// tap in the list opens it. Nothing here the list's own path does not do.
async function openCore() {
  const url = conn.core && conn.core.url;
  if (!url) return;
  let s = conn.servers.find((x) => x.lan === url || x.remote === url);
  if (!s) {
    if (!(await addServer([url], { name: t("connect.coreName") }))) return;
    s = conn.servers.find((x) => x.lan === url || x.remote === url);
  }
  if (!s) return;
  await probed(s.id);
  await openServer(s.id);
}

// readCore reads the server on the phone's status and draws it, unless the
// card was drawn from a newer one meanwhile (a call's answer, an event): that
// one stands. A read that fails is said in the card where it is the first,
// and else leaves the card as it is, the next event or reading bringing it up
// to date.
async function readCore(first) {
  const seq = conn.coreSeq;
  try {
    const st = await conn.bridge.core.status();
    if (seq === conn.coreSeq) renderCore(st);
  } catch (e) {
    if (first && seq === conn.coreSeq) renderCore(null, e.message);
  }
}

// initCore shows the card of the server on the phone where the app has
// `core` (it can run the add-on app that runs the server, or has it), with its
// state as the app gives it, and keeps it to date:
// the event core, and a reading each time the page is shown again, since the
// app stops the core while it is out of sight in the mode "while the app is
// open", and an event sent to a page that is not shown may not reach it.
async function initCore() {
  const core = conn.bridge.core;
  if (!core || typeof core.status !== "function") return;
  $("core-card").classList.remove("hidden");
  for (const r of $("core-modes").querySelectorAll("input")) r.addEventListener("change", onCoreMode);
  $("core-boot").addEventListener("change", (ev) => coreSet("boot", ev.target.checked));
  $("core-lan").addEventListener("change", (ev) => coreSet("lan", ev.target.checked));
  $("core-open").addEventListener("click", (ev) => whileBusy(ev.currentTarget, openCore));
  $("core-get").addEventListener("click", (ev) => whileBusy(ev.currentTarget, () => coreOpenOnPhone("install")));
  $("core-setup").addEventListener("click", (ev) => whileBusy(ev.currentTarget, () => coreOpenOnPhone("setup")));
  // not with whileBusy: a button turned off loses the focus, which the dialog gives back to it
  $("core-owner").addEventListener("click", makeOwnerAsked);
  $("core-forgot").addEventListener("click", forgotPassword);
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "visible" && !conn.coreBusy) readCore(false);
  });
  renderCore(null, "");
  await readCore(true);
}

// unreachableFromAddress takes the fragment #unreachable=<id> from the
// page's address, with which the app loads the page where that server's
// page failed to load (contract version 7; AP MobileApp, D108-A), and gives
// the id where it is the list's, else null.
function unreachableFromAddress() {
  const m = UNREACHABLE_HASH.exec(location.hash);
  if (!m) return null;
  history.replaceState(history.state, "", location.pathname + location.search);
  return serverById(m[1]) ? m[1] : null;
}

// sayUnreachable says in a message, once the probe at the page's start or
// after a refused open has run, and a newer one that replaced it (probed),
// that the server id whose
// page failed to load, or was not reached, does not answer, with
// the probe's reason, or that another server answers there, as a tap's
// failed probe does (openServer, sayDown), the message
// tied to the server, so that a probe that finds it takes it back;
// nothing where it answers now.
async function sayUnreachable(id) {
  await probed(id);
  const s = serverById(id);
  const q = conn.probes[id] || {};
  if (!s || q.state === "lan" || q.state === "remote") return;
  sayDown(s, q);
}

// openFromAddress opens the settings of the server the page's address
// names, #settings=<id>, as the app loads it from that server's ☰ (AP
// MobileApp, D73-A), and takes the fragment from the address; an id that
// is none of the list's opens nothing.
function openFromAddress() {
  const m = SETTINGS_HASH.exec(location.hash);
  if (!m) return;
  history.replaceState(null, "", location.pathname + location.search);
  if (!serverById(m[1])) return;
  toggleSettings(m[1]);
  if (conn.panel) conn.panel.scrollIntoView({ block: "nearest" });
}

// --- start ----------------------------------------------------------------

// onBridgeEvent takes the app's events; an unknown type is ignored. The
// list pulled down (refresh, contract version 7) checks every server again
// as ↻ does, ↻ turning meanwhile.
function onBridgeEvent(ev) {
  const d = (ev && ev.detail) || {};
  if (d.type === "found") onFound(d.service);
  else if (d.type === "network") probeAll();
  else if (d.type === "refresh") whileBusy($("probe-btn"), probeAll);
  else if (d.type === "core" && d.status && typeof d.status === "object") renderCore(d.status);
  else if (d.type === "back") onBack();
  // one before the list is read waits for init's own takeLinks: a saved node would not be known
  else if (d.type === "link" && conn.listed) takeLinks();
}

async function init() {
  try {
    await setLanguage("auto");
  } catch (e) {
    // the texts stay those of the markup, in English
  }
  applyI18n(document);
  conn.bridge = theBridge();
  if (!conn.bridge) {
    $("no-bridge").classList.remove("hidden");
    return;
  }
  $("servers").classList.remove("hidden");
  initPages();
  window.addEventListener("massimo", onBridgeEvent);
  $("add-form").addEventListener("submit", (ev) => {
    ev.preventDefault();
    addAddress();
  });
  $("add-address").addEventListener("input", warnPlain);
  $("probe-btn").addEventListener("click", (ev) => whileBusy(ev.currentTarget, probeAll));
  $("search-btn").addEventListener("click", search);
  initMenu();
  initBack();
  initFingerprintSheet();
  initVersion();
  await loadServers();
  renderServers();
  openFromAddress();
  const down = unreachableFromAddress();
  probeAll().then(() => down && sayUnreachable(down));
  // at the start for the saved servers too: a LAN address that changed,
  // and the names discovery hears (onFound)
  search();
  initApp();
  initCore();
  conn.listed = true;
  takeLinks();
}

document.addEventListener("DOMContentLoaded", init);
