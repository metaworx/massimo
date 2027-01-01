// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, the header: the plain names of the region, which
// call its parts (ui/src/header/, MassimoParts.header, AP UiParts Block
// 6), and what stays plain: the chosen Cube's radio budget, the server's
// clock and the time of its last answer, a Cube's link's sign and word for
// the plain regions, the version in ☰ (and in the sign-in card) and the
// certificate's text, and the server's state, which follows
// its version and its updates. The parts draw the pile (the chosen Cube's
// age, the server's sign, every Cube's problems, Refresh now), the Cube
// choice and the certificate's line, built once and updated in place,
// so that what is open in the header stays open and follows the data
// (docs/use/web-basics.md, "Header").
"use strict";

// --- header -----------------------------------------------------------

// budgetFacts is a Cube's radio budget as the page shows it, in the
// header and in its panel (ui/src/cubes/): the duty cycle, the free memory
// slots, the radiograms pending and the commands queued, "–" while unknown.
function budgetFacts(cube) {
  const b = cube.budget || {};
  return {
    duty: b.duty_cycle_pct === undefined ? "–" : b.duty_cycle_pct + " %",
    slots: b.free_memory_slots === undefined ? "–" : String(b.free_memory_slots),
    pending: String(cube.pending_radiograms || 0),
    queued: cube.queued === undefined ? "–" : String(cube.queued),
  };
}

// renderHeader shows the chosen Cube in the header: its connection in
// the Cube choice, and in expert mode its name with its radio budget,
// queued only while commands wait. Its clock is in its facts (ui/src/cubes/Facts.tsx).
function renderHeader(cube) {
  MassimoParts.header.render(); // the chosen Cube's connection, its plug
  const f = budgetFacts(cube);
  $("stats-cube").textContent = cube.name || cube.serial;
  $("duty").textContent = f.duty;
  $("slots").textContent = f.slots;
  $("queued").textContent = f.queued;
  $("stat-queued").classList.toggle("hidden", !(cube.queued > 0));
  $("pending-n").textContent = f.pending;
  MassimoParts.header.render(); // how long ago the Cube was read, from now (ui/src/header/Times.tsx)
}

// serverSkew is the server's clock less the browser's, in ms, from the
// Date header of the server's answers (noteServerClock), 0 before one
// came.
let serverSkew = 0;

// noteServerClock takes the server's clock from an answer's Date header:
// whole seconds, cut, so the middle of its second; kept unless it moved
// by more than a second and a half, so that an age does not jump back
// and forth with the cut.
function noteServerClock(resp) {
  const ms = Date.parse(resp.headers.get("Date") || "");
  if (isNaN(ms)) return;
  const skew = ms + 500 - Date.now();
  if (Math.abs(skew - serverSkew) > 1500) serverSkew = skew;
}

// LINK_SIGN is the state of a Cube's network sign by its link (linkState):
// connected fine, a connection held or a Cube rebooting a warning, an old
// connection, another client or none a failure.
const LINK_SIGN = { connected: "ok", held: "warn", rebooting: "warn", stale: "bad", busy: "bad", offline: "bad" };

// linkSign is the state of a Cube's network sign, for the parts and the
// plain regions alike.
function linkSign(c) {
  return LINK_SIGN[linkState(c)] || "bad";
}

// linkWord names a Cube's link in a few words, as its badge does.
function linkWord(c) {
  const link = linkState(c);
  return link === "connected" || link === "offline" ? t(c.connected ? "cubes.connected" : "cubes.disconnected") : t("link.badge." + link);
}


// --- version ----------------------------------------------------------

// somethingOpen reports whether a reload would interrupt the user: a
// panel, a dialog, a device list, a stepper value not yet sent, an
// invitation's card with its code, or a
// settings form with changes not saved, for which the browser would ask.
function somethingOpen() {
  if (MassimoParts.leaving.changes()) return true; // ui/src/leaving/
  if (["me", "system", "maint", "cube", "programmes", "roomsettings"].some((v) => MassimoParts.pages.isShown(v))) return true;
  if (MassimoParts.rooms.houseOpen()) return true;
  if ($("login-dialog").open) return true;
  if (MassimoParts.users.codeShown()) return true; // ui/src/admin/: an invitation's card
  for (const ui of Object.values(state.ui)) {
    if (ui.pending !== null || ui.vacation || ui.confirm || ui.config) return true;
  }
  // a device list counts where it can be seen: one left open in a closed card does not
  for (const view of shownViews().filter((s) => MassimoParts.rooms.cardOpen(s))) { // app.js
    if (roomsOfCube(view).some((room) => (state.ui[roomKey(room)] || {}).open)) return true;
  }
  return false;
}

// renderTLS takes /healthz's tls: the line under the header
// (ui/src/header/Tls.tsx), and while the certificate is the server's own,
// signed by the box's CA or by itself, the sign-in dialog's line asking to
// compare its fingerprint before signing in. In the app (appBridge, app.js) neither asks for the comparison:
// the app pinned the fingerprint the user compared when the server was
// added, and refuses a certificate with another; the warnings of a
// certificate near its end stay (docs/app.md).
function renderTLS(tls) {
  const pinned = !!appBridge();
  MassimoParts.signIn.selfSigned(!pinned && !!(tls && (tls.self_signed || tls.ca_fingerprint))); // the card's line (ui/src/signin/)
  MassimoParts.header.tls(tls || null, pinned);
}

// certText is the certificate the server serves, as GET /api/v1/system
// has it, for System Info (ui/src/sysinfo/): its source, names and expiry.
function certText(tls) {
  if (!tls) return "–";
  const until = Date.parse(tls.not_after || "");
  const parts = [tls.source, (tls.names || []).join(", ")];
  if (!isNaN(until)) parts.push(t("header.certUntil", { date: fmtInstant(new Date(until)) }));
  return parts.filter(Boolean).join(" · ") || "–";
}

// checkVersion compares the server's version with the one the page was
// loaded with; a newer server reloads the page when nothing is open,
// otherwise the pile's list offers the reload. Its answer also says,
// before anyone signs in, whether the password fields offer their eye
// and whether a common password is refused.
async function checkVersion() {
  let h;
  try {
    h = await api("GET", "healthz");
  } catch (e) {
    serverReached(false, e && e.keyProofFailed ? e.message : "");
    return;
  }
  serverReached(true);
  if (h && h.maintenance && !state.maint) {
    maintenanceShut(""); // app.js
    return;
  }
  if (state.maint && !(h && h.maintenance)) {
    leaveMaintenance(); // app.js: the mode has ended
    return;
  }
  updateDue();
  keepHandover();
  const v = h && h.version ? h.version : "";
  renderTLS(h && h.tls);
  // how many Cubes the page loads at once, read at each look (app.js); a server that says nothing means all
  takeCubesLoaded(h && h.cubes_loaded === "one" ? "one" : "all");
  // the password fields' eye, as the server's setting auth.password_reveal says, read at each look (ui/src/shared/password.tsx)
  MassimoParts.chrome.reveal(!(h && h.password_reveal === false));
  // whether the page follows one Cube (cubes_loaded "one"), so that another's run is read on a timer (ui/src/house/)
  MassimoParts.house.loaded(h && h.cubes_loaded);
  // the lowest app contract number the page works with, read at each look: in the app a page older than it says so (ui/src/header/AppOld.tsx);
  // it only shows a message, the unsigned answer being no proof
  const min = h && h.app_contract ? h.app_contract.min : 0;
  MassimoParts.chrome.appMin(Number.isInteger(min) && min > 0 ? min : 0);
  // whether a common password is to be refused, so that the rule's check does alike (ui/src/shared/password.tsx)
  MassimoParts.chrome.commonPasswords(!!(h && h.common_passwords));
  if (state.version === null) {
    state.version = v;
    MassimoParts.chrome.version(v); // ☰'s first row, and signed out the sign-in card's foot and the first row of its ☰ (ui/src/shared/server.ts)
    renderServerSign();
    return;
  }
  if (v === state.version) return;
  state.newVersion = true;
  renderServerSign();
  if (!somethingOpen()) location.reload();
}

// renderServerSign draws the server's sign (ui/src/header/ServerSign.tsx)
// from the server's state; while the server is gone, the page's other
// signs are greyed, their state unknown, and the time stays that of the
// last update.
function renderServerSign() {
  MassimoParts.header.render();
  document.body.classList.toggle("server-down", !!state.serverDown);
}

// serverReached notes whether the last request to the server got an
// answer, and redraws the sign where that changed.
function serverReached(ok, cannotSign = "") {
  if (state.serverDown === !ok && state.cannotSign === cannotSign) return;
  const back = ok && state.serverDown;
  state.serverDown = !ok;
  state.cannotSign = cannotSign; // the app could not sign the request: its notice, not a server that is gone
  renderServerSign();
  if (back) loadHomeAddress().then(keepHandover); // a server that was gone may name another address at home
}

// loadHomeAddress reads where the box is at home (GET /api/v1/app-link's
// lan), in a browser alone, the app taking that way itself: the first
// https:// address of another origin than the page's, for the pile's "Open
// at home address" while the server cannot be reached
// (ui/src/header/ServerSign.tsx; AP ServerTrust, Block 13, D45-A). Read at
// the page's start (app.js init), at a sign-in (login.js afterLogin) and
// where the server is back after it was gone, never by the poll, and kept
// while it is gone. Nothing behind the sign-in card or the first owner's,
// as no read of the page's is made there.
async function loadHomeAddress() {
  if (appBridge() || loginPromise || !state.me || !hasCap("read")) return; // loginPromise: login.js, the card open
  let link;
  try {
    link = await apiRequest("GET", "api/v1/app-link");
  } catch (e) {
    return; // the address read before, if any, is kept
  }
  let origins;
  try {
    origins = ((link && link.lan) || []).map((a) => new URL(a));
  } catch (e) {
    return;
  }
  const home = origins.find((u) => u.protocol === "https:" && u.origin !== location.origin);
  state.homeAddress = home ? home.href : "";
}

// The handover token of the page's session, with which "Open at home
// address" takes the session along (docs/api-v1.md, "A session taken to
// the home address"; AP ServerTrust, Block 14, D46-B). It is kept in the
// browser's storage, which holds the session itself, for every tab of the
// origin alike: {session, token, ends, at, used}, the session's id, the
// token, its end by the server's clock, when it was given by the browser's
// and whether a link has carried it. A newer token replaces the one before at
// the server, so a tab stores an answer only if it ends later than the one
// kept.
const HANDOVER_KEY = "massimo.handover";
const HANDOVER_RENEW_MS = 600000; // ten minutes: a password change empties it at the server, and nearly four hours are left as the connection is lost
const HANDOVER_LIFE_MS = 4 * 3600000;

let handoverAsking = false;
let handoverRefusedFor = 0; // the session's id the server gives none to
let handoverDrops = 0; // dropHandover's count: an answer asked before one is not stored

function keptHandover() {
  try {
    const kept = JSON.parse(readStored(HANDOVER_KEY) || "null");
    return kept && typeof kept.token === "string" && typeof kept.at === "number" ? kept : null;
  } catch (e) {
    return null;
  }
}

// handoverSession is the id of the session a handover token is for: the
// page's, where it signed in as a user with a session; else 0.
function handoverSession() {
  const me = state.me;
  return me && me.user && me.token && me.token.kind === "session" ? me.token.id : 0;
}

// keepHandover asks for the session's handover token where the page knows
// an address at home to take it to, has none, or has one a link has carried
// or ten minutes old: at the page's start, at a sign-in, once the server is
// back and at each poll it answers.
async function keepHandover() {
  const session = handoverSession();
  if (handoverAsking || !state.homeAddress || appBridge() || state.maint || !session || session === handoverRefusedFor || !hasCap("read")) return;
  const kept = keptHandover();
  if (kept && kept.session === session && !kept.used && Date.now() - kept.at < HANDOVER_RENEW_MS) return;
  handoverAsking = true;
  const drops = handoverDrops;
  try {
    const got = await apiRequest("POST", "api/v1/me/handover");
    const ends = Date.parse(got.expires_at);
    const now = keptHandover(); // another tab may have stored a later one meanwhile
    const older = now && now.session === session && now.ends >= ends && Date.now() - now.at < HANDOVER_LIFE_MS;
    if (handoverSession() === session && drops === handoverDrops && !older)
      store(HANDOVER_KEY, JSON.stringify({ session, token: got.token, ends, at: Date.now(), used: false }));
  } catch (e) {
    // refused for this session (a key's, or one handed over), or a server without the call; else asked at the next poll
    if (e.code === "handover_refused" || e.status === 404) handoverRefusedFor = session;
  } finally {
    handoverAsking = false;
  }
}

// dropHandover forgets the kept token: the session ended, or the page set a
// password, which empties the tokens at the server.
function dropHandover() {
  handoverDrops++;
  store(HANDOVER_KEY, null);
}

// homeLink is the address "Open at home address" opens at its click: the
// address at home, with the session's handover token and the user's name
// after the #, which a browser sends to no server, where the page holds one.
// The token stays good for another try; the next answer of this server
// replaces it.
function homeLink() {
  const home = state.homeAddress;
  const kept = keptHandover();
  if (!kept || !handoverSession() || kept.session !== handoverSession() || Date.now() - kept.at >= HANDOVER_LIFE_MS) return home;
  store(HANDOVER_KEY, JSON.stringify({ ...kept, used: true }));
  return home + "#handover=" + kept.token + "&user=" + encodeURIComponent(state.me.user.name);
}

// updateDue loads, for one who may install updates or choose their
// channel, whether one is out, and the automatic update's question: at the
// first poll and every half hour after (ui/src/software/).
function updateDue() {
  if (!state.me) return; // who is in is not read yet (the start asks the version first): takeMe asks again (login.js)
  if (!hasCap("settings") && !hasCap("update")) return; // login.js
  if (state.updateAt && Date.now() - state.updateAt < 30 * 60000) return;
  state.updateAt = Date.now();
  MassimoParts.software.load(false).then(renderServerSign);
}
