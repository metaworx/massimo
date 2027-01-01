// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, core: API access with the token (the sign-in is
// login.js), the helpers the
// other files share that read the page's state (fmtTemp, fmtSetpoint,
// fmtAge, helpParts; fmtNum is in i18n.js, the components in
// components.js),
// settings, the Cube clock, loading of cubes and rooms,
// polling and the event stream with its tickets. The header is in
// header.js, the home notice and the search for Cubes in home.js; the
// rooms' actions are in rooms.js and tiles.js; the regions are parts
// (ui/src/), which this file calls through window.MassimoParts.
"use strict";

const state = {
  cubes: [], // the configured Cubes, which the server serves
  found: [], // Cubes that answered discovery but are not configured
  serial: null, // the Cube chosen; where an apartment is (apt), the Cube chosen last
  apt: null, // the apartment chosen in place of a Cube: {uid, name} (AP Apartments v1.4, Block 7c)
  // by the key of a view, a Cube's serial or "apt:<uid>" for an apartment's (viewOf): what the page read of it (cubeData below); an
  // apartment's is held only while it is chosen
  data: {},
  token: null,
  me: null, // GET /api/v1/me: the mode, the user, the role, the capabilities, setup (login.js)
  events: null, // the Cube's stream (connectCubeEvents)
  eventsOpen: false,
  aptEvents: null, // the apartment's stream, beside the Cube's where an apartment is chosen (connectAptEvents)
  aptEventsOpen: false,
  eventsCube: null, // the one Cube the open stream follows, null where it follows every Cube
  cubesLoaded: "all", // the server's page.cubes_loaded in effect, "all" or "one" (takeCubesLoaded)
  settings: { poll: 10, expert: false, clock: "browser", lang: "auto", theme: "system", scheme: "massimo", blink: "system", iconWindow: "sash", iconRadio: "wifi", iconFactor: "keys", toastStay: false, readingSpeed: "medium", toastShown: 40, order: [] },
  device: {}, // the settings kept for this device alone (deviceOverrides), as last stored
  tz: {}, // per serial: {winter, summer} time zone rules from the cube detail
  details: {}, // device detail by rf address, fetched on demand
  ui: {}, // per room key (roomKey: its Cube and number, in an apartment its uid): {open, pending, timer, vacation, confirm}
  pollTimer: null,
  version: null, // the server version the page was loaded with
  newVersion: false,
  serverDown: false, // the last poll got no answer (renderServerSign)
  cannotSign: "", // the notice where that was the app's refusal to sign the request, not a server that is gone
  maint: false, // the page's token is a session the maintenance key opened, kept for this tab alone
  maintShown: false, // the maintenance card stands in place of the page (showMaintenance)
  maintHold: false, // a maintenance key is being asked for or is on the screen: the card waits (holdMaintenance)
  maintWaiting: false, // a 503 maintenance came meanwhile
  homeAddress: "", // where the box is at home, for the pile while the server cannot be reached (header.js loadHomeAddress)
  repliedAt: 0, // when the server last answered a request (Date.now()), for the pile's Refresh now
  updateAt: 0, // when the page last asked whether an update is out (updateDue)
  lastPoll: null, // time of the last successful poll (browser time)
};

const $ = (id) => document.getElementById(id);

// --- storage ----------------------------------------------------------

function readStored(key) {
  try {
    return localStorage.getItem(key);
  } catch (e) {
    return null;
  }
}

function store(key, value) {
  try {
    if (value === null) localStorage.removeItem(key);
    else localStorage.setItem(key, value);
  } catch (e) {
    // private window or storage blocked: the value lives for this page only
  }
}

// appBridge is the bridge of the Massimo app on the page it opened
// (docs/app.md, "The calls of a server's page"): the app keeps the
// page's token in place of the browser's storage, and with version 2
// offers the login by fingerprint (login.js appLogin) and the way back
// to its servers; null in a browser.
function appBridge() {
  const b = window.massimo;
  return b && typeof b.token === "function" && typeof b.setToken === "function" ? b : null;
}

// readToken is the token the page starts with: the app's, else the one
// the browser kept. In the app the browser keeps none.
async function readToken() {
  // a session the maintenance key opened goes first, the kept token staying where it is
  const maint = maintKept();
  if (maint) {
    state.maint = true;
    return maint;
  }
  const b = appBridge();
  if (!b) return readStored("massimo.token");
  store("massimo.token", null);
  try {
    return (await b.token()) || null;
  } catch (e) {
    return null;
  }
}

// --- the maintenance mode ---------------------------------------------

// While the server is in maintenance mode it answers 503 maintenance
// (docs/api-v1.md, "Maintenance mode"). The page then shows one card
// (ui/src/signin/Maintenance.tsx) and asks /healthz until the mode has
// ended, when it loads itself again. A session the maintenance key opened
// is kept in this tab's storage alone, MAINT_KEY, and takes the place of the
// page's token until the mode ends: the kept token, in the browser's or the
// app's storage, is never written over (setToken, login.js).
const MAINT_KEY = "massimo.maintenance";
const MAINT_POLL_MS = 5000;
const MAINT_STAYED_MS = 1000; // a page still here then after its reload() was not left

// maintKept is the maintenance session of this tab, "" for none.
function maintKept() {
  try {
    return sessionStorage.getItem(MAINT_KEY) || "";
  } catch (e) {
    return "";
  }
}

// maintKeep keeps the maintenance session for this tab, or forgets it with
// null; false where the browser does not let the page keep it.
function maintKeep(token) {
  try {
    if (token) sessionStorage.setItem(MAINT_KEY, token);
    else sessionStorage.removeItem(MAINT_KEY);
    return true;
  } catch (e) {
    return false;
  }
}

// enterMaintenance takes the session the maintenance key opened and loads
// the page with it; false where it cannot be kept over the load.
function enterMaintenance(token) {
  if (!maintKeep(token)) return false;
  location.reload();
  return true;
}

// leaveMaintenance drops the maintenance session and loads the page anew,
// with the token it kept meanwhile, or signed out.
function leaveMaintenance() {
  maintKeep(null);
  state.token = null;
  location.reload();
}

// maintenanceShut follows a 503 maintenance, or a /healthz that says so, of
// a request that carried bearer: a maintenance session that is refused is
// over; else the card takes the page's place.
function maintenanceShut(bearer) {
  if (state.maint) {
    if (bearer && bearer === state.token) leaveMaintenance();
    return;
  }
  if (state.maintHold) {
    state.maintWaiting = true;
    stopReading();
    return;
  }
  showMaintenance();
}

// holdMaintenance keeps the maintenance card back while the page switches
// the mode on and shows the key it was answered, which is shown once
// (ui/src/maintenance/): from before the request, since the server ends the
// stream and refuses the reads at once. What it reads stops at the first
// refusal; releaseMaintenance, for a switch that failed, shows the card
// then. A load of the page forgets the hold and the key with it.
function holdMaintenance() {
  state.maintHold = true;
}

function releaseMaintenance() {
  state.maintHold = false;
  if (state.maintWaiting) showMaintenance();
}

// stopReading stops the poll and the stream, and drops what waits to be
// sent: the server takes none of it in the mode.
function stopReading() {
  if (state.pollTimer) clearInterval(state.pollTimer);
  state.pollTimer = null;
  closeEvents();
  dropPendingSetpoints(); // rooms.js
}

// showMaintenance puts the maintenance card in place of the page and of the
// sign-in card: the poll and the stream stop, and the token stays.
function showMaintenance() {
  if (state.maintShown) return;
  state.maintShown = true;
  stopReading();
  const dlg = $("login-dialog");
  dlg.onclose = null; // a sign-in card open before is gone, its asks with it
  MassimoParts.signIn.maintenance("card");
  document.body.classList.add("signed-out");
  endLoading(); // login.js
  if (!dlg.open) dlg.show();
  setTimeout(watchMaintenance, MAINT_POLL_MS);
}

// watchMaintenance asks /healthz while the card stands, and loads the page
// anew once the mode has ended.
async function watchMaintenance() {
  let h = null;
  try {
    h = await apiRequest("GET", "healthz", undefined, { auth: false });
  } catch (e) {
    // out of reach: asked again
  }
  if (h && !h.maintenance) {
    const takeBack = keepForReload(); // login.js
    location.reload();
    // a reload the person refuses (unsaved changes) leaves the page: the
    // browser's question holds the timer until it is answered
    if (takeBack) setTimeout(takeBack, MAINT_STAYED_MS);
    return;
  }
  setTimeout(watchMaintenance, MAINT_POLL_MS);
}

// --- the phone's signature of a bound login ---------------------------

// A login the app keeps bound to its phone (AP MobileApp v1.7, Block 22;
// docs/app.md, contract version 8) answers a request only with the phone's
// signature in X-Massimo-Key-Proof: t=<the server's time as the phone
// estimates it>, d=<the correction the phone applied>, w=<window>,
// s=<signature>. The bridge's proof() gives the window, its signature and
// the server's clock less the phone's in ms; one signature serves its whole
// 30-second window, so the page asks once per window and makes each
// request's header itself, with a fresh t and d. A browser sends none.
const KEY_PROOF_HEADER = "X-Massimo-Key-Proof";
const KEY_PROOF_WINDOW_S = 30;
const KEY_PROOF_NONE_MS = 30000; // how long an answer "not bound" is kept
let keyProof = null; // {w, s, off} of the last proof(), or {none: until} for a login not bound
let keyProofAsk = null; // the proof() running, shared by the requests meanwhile

// keyProofWindow is the window of t, the server's time in seconds: the one
// of t less 30 s (floor division, as the server has it).
function keyProofWindow(t) {
  return Math.floor((t - KEY_PROOF_WINDOW_S) / KEY_PROOF_WINDOW_S);
}

// keyProofNow is the header of a request now from the proof kept, "" where
// there is none or its window has passed.
function keyProofNow() {
  if (!keyProof || keyProof.none) return "";
  const now = Date.now();
  const t = Math.floor((now + keyProof.off) / 1000);
  if (keyProofWindow(t) !== keyProof.w) return "";
  return "t=" + t + ", d=" + (Math.floor(now / 1000) - t) + ", w=" + keyProof.w + ", s=" + keyProof.s;
}

// keyProofHide is the header of a keepalive request, as the page hides,
// which cannot wait for the bridge: the newest proof kept, while the server
// still takes its window. The server takes the windows of its time from two
// before the current one to the current one, with t checked on its own
// (the 90-second bound of D152-C), so the kept proof serves until its window
// is two behind, as counted with a 2-second margin against the page's
// estimate of the server's time running late: a hide a few seconds into a
// new window still has its proof. Every other request asks for a new proof
// in each new window as before.
function keyProofHide() {
  if (!keyProof || keyProof.none) return "";
  const now = Date.now();
  const t = Math.floor((now + keyProof.off) / 1000);
  if (keyProof.w < Math.floor((t + 2) / KEY_PROOF_WINDOW_S) - 2 || keyProof.w > Math.floor(t / KEY_PROOF_WINDOW_S)) return "";
  return "t=" + t + ", d=" + (Math.floor(now / 1000) - t) + ", w=" + keyProof.w + ", s=" + keyProof.s;
}

// keyProofBound says whether this page may be a bound login's: in the app
// with a bridge that signs, and not told "not bound" (whether or not that
// answer has lapsed, which only decides when the bridge is asked again). A
// request of such a page that cannot be signed is not sent (keepalive ones).
function keyProofBound() {
  const b = appBridge();
  return !!b && typeof b.proof === "function" && !(keyProof && keyProof.none);
}

// keyProofAsked asks the bridge for the proof, one ask shared by the requests
// meanwhile; resync is the page's clock_off: the app learns the server's clock
// again itself (never from the page), and a proof kept is dropped first.
// keyProofFailure is the error of a request the app could not sign (a locked phone): its own plain notice, naming
// the server, never a dead server's; keyProofFailed marks it for the server's sign.
async function keyProofFailure(b, cause) {
  let name = "";
  try {
    const st = b.login && typeof b.login.status === "function" ? await b.login.status() : null;
    name = (st && st.server && st.server.name) || "";
  } catch (e) {
    // no name: the address says it
  }
  const err = new Error(t("api.cannotSign", { server: name || location.host }));
  err.keyProofFailed = true;
  err.cause = cause;
  return err;
}

async function keyProofAsked(b, resync) {
  if (resync) {
    if (keyProofAsk) await keyProofAsk.catch(() => {});
    keyProof = null;
  }
  if (!keyProofAsk) {
    keyProofAsk = (async () => {
      try {
        const p = await b.proof(resync ? true : undefined);
        keyProof = p && typeof p.w === "number" && typeof p.s === "string" && typeof p.off === "number" ? p : { none: Date.now() + KEY_PROOF_NONE_MS };
      } finally {
        keyProofAsk = null;
      }
    })();
  }
  try {
    await keyProofAsk;
  } catch (e) {
    throw await keyProofFailure(b, e);
  }
}

// keyProofAgain drops the proof kept, once a proof() under way has answered,
// so that the next request asks the bridge anew: for a session the page
// takes from a login the app has bound since it last asked (takeKeyed,
// login.js; AP MobileApp, D165-A), which the page may have been told is not
// bound.
async function keyProofAgain() {
  if (keyProofAsk) await keyProofAsk.catch(() => {});
  keyProof = null;
}

// keyProofHeader is the header for a request of the page's own session, ""
// in a browser and for a login not bound. A bound session's request is never
// sent unsigned: where the bridge fails (a locked phone, a key gone) the
// error is thrown and the request fails here, as a broken connection does,
// so that no 401 signs the page out and no refusal is written on the key's
// row. resync is the page's clock_off, with which the proof is asked anew.
async function keyProofHeader(resync) {
  const b = appBridge();
  if (!b || typeof b.proof !== "function") return "";
  if (resync) keyProof = null;
  for (let n = 0; n < 2; n++) {
    if (keyProof && keyProof.none && keyProof.none > Date.now()) return "";
    const kept = keyProofNow();
    if (kept) return kept;
    await keyProofAsked(b, resync && n === 0); // twice, where a window's end passed while it was signed
  }
  if (keyProof && keyProof.none && keyProof.none > Date.now()) return "";
  const last = keyProofNow();
  if (last) return last;
  throw new TypeError("the app could not sign the request");
}

// clockOffSent says whether an answer is a 401 clock_off of a request that
// carried the phone's signature: the proof is then made again after the app
// learnt the server's clock, and the request sent once more.
function clockOffSent(resp, data, sent) {
  return !!sent && resp.status === 401 && !!data && data.code === "clock_off";
}

// --- the scopes of the settings ----------------------------------------

// SETTING_KEYS are the page's settings. Each is the user's value, kept in
// the browser under massimo.<key> as before, which a signed-in user with
// the capability preferences also keeps on the server, so that it follows
// the user to every browser (login.js, loadPreferences); a setting can be
// kept for this device only instead, in massimo.device, which then wins.
const SETTING_KEYS = ["poll", "expert", "clock", "lang", "theme", "scheme", "blink", "iconWindow", "iconRadio", "iconFactor", "toastStay", "readingSpeed", "toastShown", "order"];

// SETTING_LABELS name each setting's row, for its "only on this device"
// switch.
const SETTING_LABELS = {
  poll: "settings.poll",
  expert: "settings.expertShort",
  clock: "settings.clock",
  lang: "settings.language",
  theme: "appearance.mode",
  scheme: "appearance.scheme",
  blink: "appearance.blink",
  iconWindow: "appearance.iconWindow",
  iconRadio: "appearance.iconRadio",
  iconFactor: "appearance.iconFactor",
  toastStay: "settings.toastStay",
  readingSpeed: "settings.readingSpeed",
  toastShown: "settings.toastShown",
  order: "settings.order",
};

// SETTING_STORE writes a value as massimo.<key> has always held it; the
// default is kept as no entry, but for the poll and the expert switch.
const SETTING_STORE = {
  poll: (v) => String(v),
  expert: (v) => (v ? "1" : "0"),
  clock: (v) => v,
  lang: (v) => (v === "auto" ? null : v),
  theme: (v) => (v === "system" ? null : v),
  scheme: (v) => (v === "massimo" ? null : v),
  blink: (v) => (v === "system" ? null : v),
  iconWindow: (v) => (v === "sash" ? null : v),
  iconRadio: (v) => (v === "wifi" ? null : v),
  iconFactor: (v) => (v === "keys" ? null : v),
  toastStay: (v) => (v ? "1" : null),
  readingSpeed: (v) => (v === "medium" ? null : v),
  toastShown: (v) => (v === 40 ? null : String(v)),
  order: (v) => (v.length ? JSON.stringify(v) : null),
};

// ORDER_MAX is how many serials the order of the cards holds at most, far
// more than a server has Cubes, so that the preference stays small.
const ORDER_MAX = 500;

// sameSetting says whether two values of a setting are the same: the
// order of the cards is a list, the others are single values.
function sameSetting(a, b) {
  return a === b || (Array.isArray(a) && Array.isArray(b) && a.length === b.length && a.every((x, i) => x === b[i]));
}

// parsedOrder is the order as the browser keeps it, as text.
function parsedOrder(text) {
  try {
    return JSON.parse(text || "[]");
  } catch (e) {
    return undefined;
  }
}

// validSetting is a value of a setting when it is one, else undefined.
function validSetting(key, v) {
  switch (key) {
    case "poll": {
      const n = parseInt(v, 10);
      return n >= 2 && n <= 3600 ? n : undefined;
    }
    case "expert":
      return typeof v === "boolean" ? v : undefined;
    case "clock":
      return v === "cube" || v === "browser" ? v : undefined;
    case "lang":
      return v === "auto" || languages().includes(v) ? v : undefined;
    case "theme":
      return v === "system" || v === "light" || v === "dark" ? v : undefined;
    case "scheme":
      return typeof v === "string" && v !== "" ? v : undefined;
    case "blink":
      return BLINK_MODES.includes(v) ? v : undefined; // theme.js
    case "iconWindow":
      return Object.keys(ICON_CHOICES.window).includes(v) ? v : undefined; // components.js
    case "iconRadio":
      return Object.keys(ICON_CHOICES.radio).includes(v) ? v : undefined;
    case "iconFactor":
      return Object.keys(ICON_CHOICES.factor).includes(v) ? v : undefined;
    case "toastStay":
      return typeof v === "boolean" ? v : undefined;
    case "readingSpeed":
      return v === "fast" || v === "medium" || v === "slow" ? v : undefined;
    case "toastShown": {
      const n = parseInt(v, 10);
      return n === 25 || n === 40 || n === 60 ? n : undefined;
    }
    // the cards' order: Cube serials, each once, those of Cubes not listed now too (ui/src/shared/order.ts)
    case "order":
      return Array.isArray(v) && v.length <= ORDER_MAX && v.every((s) => typeof s === "string" && s !== "") ? [...new Set(v)] : undefined;
  }
  return undefined;
}

// storedSettings are the user's values as the browser keeps them, the
// defaults where it keeps none.
function storedSettings() {
  const s = { poll: 10, expert: false, clock: "browser", lang: "auto", theme: "system", scheme: "massimo", blink: "system", iconWindow: "sash", iconRadio: "wifi", iconFactor: "keys", toastStay: false, readingSpeed: "medium", toastShown: 40, order: [] };
  const poll = validSetting("poll", readStored("massimo.poll"));
  if (poll !== undefined) s.poll = poll;
  s.expert = readStored("massimo.expert") === "1";
  s.toastStay = readStored("massimo.toastStay") === "1";
  for (const k of ["clock", "lang", "theme", "scheme", "blink", "iconWindow", "iconRadio", "iconFactor", "readingSpeed", "toastShown"]) {
    const v = validSetting(k, readStored("massimo." + k));
    if (v !== undefined) s[k] = v;
  }
  if (!orderHidden()) {
    const order = validSetting("order", parsedOrder(readStored("massimo.order")));
    if (order !== undefined) s.order = order;
  }
  return s;
}

// orderHidden says whether the page holds no order of the cards, a list of Cube serials: before who is in is known, and for a user
// limited to apartments, for whom it is neither read from the browser nor shown nor sent (AP Apartments v1.6; AP HomePage v1.1).
function orderHidden() {
  return !state.me || cubeless();
}

// shownDevice is this device's overrides as the page holds them (state.device).
function shownDevice(d) {
  const out = { ...d };
  if (orderHidden()) delete out.order;
  return out;
}

// followOrder reads the cards' order anew at each read of who is in: a user limited meanwhile holds it no more, at once, in the page and
// in what waits to be sent; one limited no longer has the settings read again (cubeModeFollows).
function followOrder() {
  state.settings.order = readSetting("order");
  state.device = shownDevice(deviceOverrides());
  if (state.me && cubeless()) forgetOrder(); // login.js; not while who is in is unknown, whose changes wait
}

// deviceOverrides are the settings kept for this device only.
function deviceOverrides() {
  try {
    const d = JSON.parse(readStored("massimo.device") || "{}");
    return d && typeof d === "object" && !Array.isArray(d) ? d : {};
  } catch (e) {
    return {};
  }
}

function storeDeviceOverrides(d) {
  if (!state.maint) store("massimo.device", Object.keys(d).length ? JSON.stringify(d) : null); // as storeUserSetting
  state.device = shownDevice(d);
}

// deviceOnly reports whether a setting is kept for this device alone, as
// state.device has it, which My settings' switches draw from.
function deviceOnly(key) {
  return Object.prototype.hasOwnProperty.call(state.device, key);
}

// readSetting is the value in effect of a setting: this device's, else
// the user's.
function readSetting(key) {
  if (key === "order" && orderHidden()) return [];
  const d = deviceOverrides();
  if (Object.prototype.hasOwnProperty.call(d, key)) {
    const v = validSetting(key, d[key]);
    if (v !== undefined) return v;
  }
  return storedSettings()[key];
}

function loadSettings() {
  const s = state.settings;
  state.device = shownDevice(deviceOverrides());
  for (const k of SETTING_KEYS) s[k] = readSetting(k);
  s.theme = validMode(s.theme); // theme.js
  s.scheme = validScheme(s.scheme);
}

// storeUserSetting keeps the user's value of a setting in the browser; a
// tab the maintenance key opened keeps none, what is there being another's.
function storeUserSetting(key, v) {
  if (key === "order" && cubeless()) return; // a limited user's page leaves the browser's order as it is
  if (!state.maint) store("massimo." + key, SETTING_STORE[key](v));
}

// forgetUserSettings takes the user's values out of the browser, the
// settings and the schemes (theme.js), as Log out does for a user whose
// settings followed it; what is kept for this device only stays, and the
// defaults apply where it keeps nothing.
function forgetUserSettings() {
  for (const k of SETTING_KEYS) store("massimo." + k, null);
  forgetCustomSchemes();
  return applyStoredSettings();
}

// setSetting changes a setting: on this device only where it is kept for
// this device, else the user's value, which goes to the server as well
// (login.js schedulePreferences), and goes back where its push meets a
// 401 (login.js noteHeld, takeBack).
function setSetting(key, v) {
  state.settings[key] = v;
  const d = deviceOverrides();
  if (Object.prototype.hasOwnProperty.call(d, key)) {
    d[key] = v;
    storeDeviceOverrides(d);
    return;
  }
  markOwner(); // login.js: whose the browser's values are, before they are read as this user's
  noteHeld("ui"); // login.js: the settings before the change, where the page knows none that hold
  noteMade("ui", key); // login.js: when it was changed
  chose("ui", key);
  storeUserSetting(key, v);
  schedulePreferences("ui", key, validSetting(key, v)); // login.js: marked, to be sent
}

// setDeviceOnly keeps a setting for this device only, with the value in
// effect, or stops: the user's value applies again.
function setDeviceOnly(key, on) {
  const d = deviceOverrides();
  if (on) d[key] = state.settings[key];
  else delete d[key];
  storeDeviceOverrides(d);
  if (on) return;
  applyStoredSettings();
}

// pageSettings is what the page holds of the settings and schemes, as text.
function pageSettings() {
  return JSON.stringify([state.settings, state.device, themeState.custom]); // theme.js
}

// applyStoredSettings applies the settings again after the user's values
// or the overrides changed; a change of language redraws the page. Given
// what the page held before (pageSettings), nothing is applied or drawn
// where it holds the same again.
function applyStoredSettings(had) {
  const { lang, poll } = state.settings;
  loadSettings();
  if (had && had === pageSettings()) return Promise.resolve();
  applySettings(state.settings.poll !== poll);
  if (state.settings.lang !== lang) return changeLanguage(state.settings.lang).then(applyLanguage);
  return Promise.resolve();
}

// chose tells the other tabs that this one has chosen a value of a
// preference, ui or schemes, under a name, so that theirs of it, marked and
// not sent, goes (followOtherTabs). It says whose the choice is, as the
// event may be heard while the browser names another user as its settings'.
// It is said before the value is stored, and nothing of it stays in the
// browser; a tab the maintenance key opened says none, as it stores none.
function chose(key, name) {
  if (state.maint) return;
  store("massimo.chose", JSON.stringify([whoIs(state.me), key, name, Math.random()])); // each an event of its own
  store("massimo.chose", null);
}

// ownStorage says whether what the browser stores is for this tab to take.
// It is not in a tab the maintenance key opened, nor while the sign-in card
// is open, nor where the stored token is not this tab's, stored by a
// sign-out or a sign-in elsewhere (this tab learns of its own session's end
// by a 401, dropToken), nor where the browser names another user as its
// settings' (login.js markOwner): the token is the last sign-in's, and
// another user's tab writes under its own.
function ownStorage() {
  if (state.maint || loginPromise || (readStored("massimo.token") || "") !== (state.token || "")) return false; // login.js
  const owner = readStored(OWNER_KEY); // login.js
  return !owner || owner === whoIs(state.me);
}

// keepOwnChanges puts what this tab has changed and not sent (login.js
// marked) back into the browser where it holds something else. Every choice
// is said before it is stored (chose), so a change still marked is one that
// nobody chose after: what differs, another tab's answer stored, or
// something took out. It is said as a choice too, so that no two tabs put
// theirs back in turn.
function keepOwnChanges() {
  const { changed } = prefsSync; // login.js
  for (const [name, v] of changed.ui) {
    if (name === "order" && cubeless()) continue; // a limited user's page does not put the cards' order back
    if (sameSetting(storedSettings()[name], v)) continue;
    chose("ui", name);
    storeUserSetting(name, v);
  }
  for (const [name, v] of changed.schemes) {
    if (sameScheme(schemeColours(storedSchemes(), name), v)) continue; // theme.js
    chose("schemes", name);
    const list = withScheme(storedSchemes(), name, v);
    store("massimo.schemes", list.length ? JSON.stringify(list) : null);
  }
}

// followOtherTabs takes over what another tab of the browser stored of the
// settings, the colour schemes and what is kept for this device only, once
// for keys written together. It listens from before the page reads them,
// and what it returns is called once the page has started: it takes then
// what another tab stored meanwhile, during the sign-in card too, and
// nothing where none did. A take that leaves the page holding what it held
// draws nothing. It sends nothing, and writes only to put back a
// change of this tab that is not sent (keepOwnChanges). While the sign-in
// card is open it waits for a sign-in, and it takes nothing of another
// session (ownStorage). What this tab sends goes first: a push under way,
// the one at leaving, and one that waits for its second; not one that waits
// for the settings' read, which failed, as no timer sends it.
// A scheme editor's untouched draft starts again from the scheme as taken.
function followOtherTabs() {
  let timer = null;
  let started = false;
  let missed = false; // another tab stored something before the start was over
  const again = (ms) => {
    if (!started) return void (missed = true);
    clearTimeout(timer);
    timer = setTimeout(take, ms);
  };
  const take = () => {
    if (loginPromise) return void loginPromise.then((ok) => ok && again(50)); // login.js
    if (!ownStorage()) return;
    const { read, keys, sending, leaving } = prefsSync; // login.js
    if (read && keys.size) return void again(200);
    if (["ui", "schemes"].some((k) => sending[k].length || leaving[k])) return void again(200);
    keepOwnChanges(); // a push that failed meanwhile has marked its changes again
    const had = pageSettings(); // before the list of schemes is read anew
    const draft = themeState.draft; // theme.js
    const untouched = draft && sameScheme(draft, schemeById(themeState.base));
    loadCustomSchemes();
    const base = untouched && schemeById(themeState.base);
    if (base) themeState.draft = { ...draft, light: { ...base.light }, dark: { ...base.dark } };
    applyStoredSettings(had);
  };
  window.addEventListener("storage", (e) => {
    if (e.key === "massimo.chose" && e.newValue) {
      const [who, key, name] = JSON.parse(e.newValue); // chose
      // under way too: a push that fails then does not mark it again
      if (who === whoIs(state.me) && ownStorage()) for (const marks of [...prefsSync.sending[key], prefsSync.changed[key]]) marks.delete(name);
    }
    // the owner's name too: what was written under nobody's is there to take
    if ([...SETTING_KEYS, "schemes", "device", "settings.owner"].some((k) => e.key === "massimo." + k)) again(50);
  });
  return () => {
    started = true;
    if (missed) take();
  };
}

// --- API --------------------------------------------------------------

// API_WAIT_MS is how long a request waits for the server's answer (AP
// MobileApp, F32, D82-A): a link that stalls answers nothing, and what
// waits for it, a button turning, would wait for good. A route that waits
// longer by design has its own limit (waitOf).
const API_WAIT_MS = 20000;

// waitOf is how long a request of method to path waits for its answer:
// API_WAIT_MS, but for the routes that wait longer by design, each a
// little longer than the server's own limit (internal/server): a repair's
// run ten minutes (repair_api.go); every other write to a Cube, its rooms
// or its devices, and a Cube added, the Cube's answer through its queue,
// up to five minutes for a device's settings, its removal and the
// configurations and week programs (config_api.go), which the same writes
// through an apartment's rooms and devices wait as long for; the search for Cubes
// waits for a run going on and its own, each up to 30 s while another
// program holds the discovery port; the look for an update, asked or
// before an update is started, 30 s under the server's lock of the look,
// which a request may first wait for while another holds it, so twice
// that (update_api.go); the look for integrations on the LAN 30 s; the end
// of a sign-in through a provider up to 10 s for each of its calls there
// (oidc.go); a job of the server's backups, which has no limit of its own
// and waits for the one that runs, a backup made, copied, checked or
// retried, a copy deleted or a target added and read, a quarter of an
// hour, and a target's test, a minute there (serverbackups.go); a test
// mail, a minute to its smarthost (mail_api.go); a new
// box's start from a backup, a target's list read, a backup fetched,
// planned or restored, as long (newbox.go). The stream's ticket asks no
// Cube, a Cube's or an apartment's.
function waitOf(method, path) {
  const route = path.split("?")[0];
  if (/^api\/v1\/cubes\/[^/]+\/events\/ticket$/.test(route)) return API_WAIT_MS;
  if (route === "api/v1/cubes/discover") return 90000;
  if (method === "POST" && /^api\/v1\/server-backup-targets\/[^/]+\/test$/.test(route)) return 75000;
  if (method !== "GET" && /^api\/v1\/server-backups(\/|$)/.test(route) && !/\/pin$/.test(route)) return 900000;
  if (method === "POST" && /^api\/v1\/setup\/backup(\/|$)/.test(route)) return 900000;
  if (method === "POST" && route === "api/v1/server-backup-targets") return 900000;
  if (method !== "GET" && /^api\/v1\/cubes\/[^/]+\/(.+\/)?repair\//.test(route)) return 630000;
  if (method !== "GET" && (route === "api/v1/cubes" || /^api\/v1\/cubes\/[^/]+\/./.test(route))) return 330000;
  // the same writes through an apartment (…/rooms/{uid}/…, …/devices/{uid}/…) run the Cube routes' handlers
  if (method !== "GET" && /^api\/v1\/apartments\/[^/]+\/(rooms|devices)\/[^/]+\/./.test(route)) return 330000;
  if (method === "POST" && route === "api/v1/mail/test") return 75000;
  if (route === "api/v1/update") return 75000;
  if (method === "GET" && route === "api/v1/integrations/found") return 45000;
  if (route === "api/v1/login/oidc/finish") return 45000;
  return API_WAIT_MS;
}

// noAnswer is the error of a request the server did not answer within its
// limit (waitOf): a read failed, a write's text saying that it may have
// been done all the same, since it may have reached the server; its status
// 0, as no answer has one.
function noAnswer(method) {
  const err = new Error(t(method === "GET" ? "api.noAnswer" : "api.noAnswerWrite"));
  err.status = 0;
  err.noAnswer = true;
  return err;
}

// IDEMPOTENCY_HEADER carries a key of one write, so that the server runs it
// once where the request is sent again on the way, as a PUT in flight on a
// connection the app closes when the way to the server changes (AP
// ServerTrust, Block 13); RUNNING_TRIES is how often a write whose first
// sending still runs asks for its answer again, after 1, 2, 4 ... seconds.
const IDEMPOTENCY_HEADER = "Idempotency-Key";
const RUNNING_TRIES = 6;

// idempotencyKey is a new key for one write: 128 random bits, not
// crypto.randomUUID, which a page served over plain HTTP has not.
function idempotencyKey() {
  return Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) => b.toString(16).padStart(2, "0")).join("");
}

// firstStillRuns reports a write the server refused because its first
// sending, under the same key, is still running, and waits before it is
// asked for again (tries so far); false once it has asked often enough.
async function firstStillRuns(status, data, tries) {
  if (status !== 409 || !data || data.code !== "idempotency_running" || tries >= RUNNING_TRIES) return false;
  await new Promise((done) => setTimeout(done, 1000 * 2 ** tries));
  return true;
}

// readWith is, of each answer of apiRequest, the token its request went with,
// "" for none: what tells whose an answer of /me is (takeMe, login.js).
const readWith = new WeakMap();

// apiRequest sends one request and returns the answer's JSON, null for
// an empty one; an answer that is not ok is thrown as an Error whose
// message is the refusal in the page's language, else the server's
// error, else the status (refusalError). The token
// goes along unless auth is false, and a token given in its place;
// keepalive lets the request outlive the page, and has no time limit;
// every other request is aborted where its answer has not come within
// its limit (waitOf), and fails as no answer (noAnswer). api() adds the
// sign-in on a 401; the sign-in itself and the last preferences sent as
// the page is left use it as it is (login.js). A request sent again, here
// or by api after a dialog, keeps the token it was first sent with (first):
// where the page holds another by then, or none, it is not sent and fails
// as not sent, its status 401, so that a change begun under one sign-in
// is never made under another (AP PageLeftovers, Block 11). Where the first
// sending was found still running (running), the server has the change: it
// fails as no answer (noAnswer), which says it may have been done.
async function apiRequest(method, path, body, { auth = true, keepalive = false, token = "", headers: extra = {}, retried = false, running = 0, answered = null, first } = {}) {
  // the language the page shows, so that the server resolves a name's label in it where the user's own setting is auto
  const headers = { "Accept-Language": i18n.lang, ...extra };
  if (method !== "GET" && !headers[IDEMPOTENCY_HEADER]) headers[IDEMPOTENCY_HEADER] = idempotencyKey();
  const bearer = token || (auth && state.token);
  if (first !== undefined && (bearer || "") !== first) throw running ? noAnswer(method) : Object.assign(lateNotSent(), { sentWith: first });
  if (bearer) headers.Authorization = "Bearer " + bearer;
  // the phone's signature, for the page's own session alone, with the retry's corrected clock
  if (bearer && bearer === state.token && !state.maint) {
    // a keepalive request, as the page hides, cannot wait for the bridge: it goes with a proof the server still takes, else
    // not at all, never unsigned where the login may be bound
    const proof = keepalive ? keyProofHide() : await keyProofHeader(retried);
    if (keepalive && !proof && keyProofBound()) return null;
    if (proof) headers[KEY_PROOF_HEADER] = proof;
  }
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const stop = keepalive ? null : new AbortController();
  const timer = stop ? setTimeout(() => stop.abort(), waitOf(method, path)) : null;
  let resp, text;
  try {
    resp = await fetch(path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body), keepalive, signal: stop ? stop.signal : undefined });
    text = await resp.text(); // the answer's body within the same limit
  } catch (e) {
    if (stop && stop.signal.aborted) throw noAnswer(method);
    throw e;
  } finally {
    if (timer) clearTimeout(timer);
  }
  noteServerClock(resp);
  if (answered) answered(resp); // for a caller that reads a header
  state.repliedAt = Date.now();
  let data = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch (e) {
      data = { error: text };
    }
  }
  // a clock found off: the proof made again from the answer's Date, the request sent once more (D161-C)
  if (!retried && clockOffSent(resp, data, !!headers[KEY_PROOF_HEADER])) return apiRequest(method, path, body, { auth, keepalive, token, headers: extra, retried: true, running, answered, first: bearer || "" });
  if (method !== "GET" && await firstStillRuns(resp.status, data, running)) {
    return apiRequest(method, path, body, { auth, keepalive, token, headers: { ...extra, [IDEMPOTENCY_HEADER]: headers[IDEMPOTENCY_HEADER] }, retried, running: running + 1, answered, first: bearer || "" });
  }
  if (!resp.ok) {
    const err = refusalError(resp, data, path);
    err.sentWith = bearer || ""; // the token it carried, for dropToken
    if (resp.status === 503 && err.code === "maintenance") maintenanceShut(err.sentWith);
    throw err;
  }
  // a password set (by OPAQUE's record, or plain) empties the handover tokens: the kept one is dead (header.js)
  if (method !== "GET" && body && (body.record || body.password)) dropHandover();
  if (data && typeof data === "object") readWith.set(data, bearer || "");
  return data;
}

// refusalError is the Error of an answer that is not ok, data its JSON
// (null for none), to path: its message the page's text of the refusal
// (refusalText), else the status line; the status, the data, the code
// ("" for none) and the params (null for none) kept on it.
function refusalError(resp, data, path) {
  const err = new Error(refusalText(data, cubeOfPath(path), resp.status + " " + resp.statusText));
  err.status = resp.status;
  err.data = data;
  err.code = (data && typeof data.code === "string" && data.code) || "";
  err.params = (data && data.params) || null;
  return err;
}

// cubeOfPath is the serial of the Cube an API path is for, "" for a path
// of no Cube's.
function cubeOfPath(path) {
  const m = /^api\/v1\/cubes\/([^/?]+)/.exec(path || "");
  if (!m) return "";
  try {
    return decodeURIComponent(m[1]);
  } catch (e) {
    return m[1];
  }
}

// REFUSAL_DURATIONS are, by a refusal's code, its params that are
// durations as the API writes them ("2m"), which its text names as the
// page's lists name them ("2 min", MassimoParts.apiDuration of
// shared/duration.ts; AP ServerLimits v1.1, Block 4).
const REFUSAL_DURATIONS = { setting_alert_under_warning: ["alert", "warning"], setting_error_not_above_warning: ["error", "warning"] };

// REFUSAL_TIMES are, by a refusal's code, its params that are instants as
// the API writes them (RFC 3339), which its text names as the page's date
// and time (MassimoParts.fmtWhen of shared/time.ts).
const REFUSAL_TIMES = { mail_password_too_new: ["until"] };

// refusalText is the page's text of a refusal of the server (AP
// ErrorCodes): an error answer's {error, code, params}, or one kept with
// a result that was no thrown error. Where English has a text for its
// code (err.<code>), that text in the page's language, its params
// filled (refusalParams) for serial, the Cube it concerns, a duration
// among them named as the lists name it (REFUSAL_DURATIONS), an instant
// as a date and time (REFUSAL_TIMES); else the
// server's English error; else fallback. A text, never markup.
function refusalText(obj, serial, fallback) {
  const o = obj && typeof obj === "object" ? obj : {};
  if (typeof o.code === "string" && o.code) {
    // a settings lock told to a user limited to apartments names no run
    // and a role beyond the caller's whose missing capabilities are not named, none
    const unnamed = (o.code === "config_locked" && !(o.params && o.params.run)) ||
      (o.code === "role_beyond_yours" && !(o.params && o.params.capability));
    const key = "err." + o.code + (unnamed ? ".unnamed" : "");
    if (t(key) !== key) {
      const params = refusalParams(o.params, serial, o.code);
      const durations = Object.prototype.hasOwnProperty.call(REFUSAL_DURATIONS, o.code) ? REFUSAL_DURATIONS[o.code] : [];
      for (const k of durations) {
        if (typeof params[k] === "string") params[k] = MassimoParts.apiDuration(params[k]);
      }
      const times = Object.prototype.hasOwnProperty.call(REFUSAL_TIMES, o.code) ? REFUSAL_TIMES[o.code] : [];
      for (const k of times) {
        if (typeof params[k] === "string") params[k] = MassimoParts.fmtWhen(params[k]);
      }
      return t(key, params);
    }
  }
  return (typeof o.error === "string" && o.error) || fallback || "";
}

// refusalParams are a refusal's params as its text shows them: room, a
// room's id, by the room's name, and so a parameter whose name ends in
// _room, device, a radio address or a serial, by the device's
// (deviceName), and each of devices so, where the rooms of serial, the
// request's own Cube, are loaded; a refusal that stopped this one (an
// object with its error, code and params, as reason) by its own text
// (refusalText); a token, a string a code's text names, by its text,
// err.<code>.<token>, where the page has one (AP Apartments v1.2, S1,
// T10: err.device_life_not_started.stayed), and each of a list so; every
// other value, and these of another Cube, as given, a list joined by
// commas.
function refusalParams(params, serial, code) {
  const out = {};
  // the Cube of the refused request, where the page holds its rooms: every card names its devices and rooms
  const at = serial ? Object.keys(state.data).find((s) => s.toLowerCase() === String(serial).toLowerCase()) : undefined;
  const own = !!at && cubeLoaded(at);
  const devices = own ? roomsOfCube(at).flatMap((r) => (r.vwt ? r.devices.concat([r.vwt]) : r.devices)).concat(unlistedOfCube(at)) : [];
  const device = (v) => {
    const k = String(v).toLowerCase();
    const d = devices.find((x) => x.rf_address === k || (!!x.serial && x.serial.toLowerCase() === k));
    return d ? deviceName(d) : String(v);
  };
  const token = (v) => {
    if (typeof v !== "string" || !code) return String(v);
    const key = "err." + code + "." + v;
    const text = t(key);
    return text !== key ? text : v;
  };
  for (const [k, v] of Object.entries(params && typeof params === "object" ? params : {})) {
    if ((k === "room" || k.endsWith("_room")) && own) {
      const r = roomOfCube(at, Number(v));
      out[k] = r ? r.name : String(v);
    } else if (k === "device" && own) {
      out[k] = device(v);
    } else if (code === "role_beyond_yours") {
      // the capabilities by their labels, joined by ";" since a label may hold commas; the role's key as it is
      out[k] = Array.isArray(v) ? v.map((c) => t("cap." + c)).join("; ") : String(v);
    } else if (Array.isArray(v)) {
      out[k] = v.map((x) => (k === "devices" && own ? device(x) : token(x))).join(", ");
    } else if (v && typeof v === "object") {
      out[k] = refusalText(v, serial, "");
    } else if (typeof v === "string") {
      out[k] = token(v);
    } else {
      out[k] = v;
    }
  }
  return out;
}

// dropToken forgets the page's token at a 401 that a request carrying it
// met: the session has ended, so what the page sends until the sign-in
// carries none, which the server does not count against the address,
// where a dead token sent by each poll and stream ticket would lock the
// address out within the minute. A 401 of a token the page no longer
// holds, one a sign-in since replaced, forgets nothing. The app forgets
// it too (setToken, login.js). In a browser the stored token goes only
// where it is still the one refused: another tab's sign-in may have stored
// its own since, ending the one this page held (AP MobileApp, D68-A). It
// says whether the page held the token and dropped it.
function dropToken(sentWith) {
  if (!sentWith || sentWith !== state.token) return false;
  if (state.maint) {
    leaveMaintenance(); // the mode ended its session: the kept token takes over again
    return true;
  }
  if (!appBridge() && readStored("massimo.token") !== sentWith) {
    state.token = null;
    return true;
  }
  setToken(null);
  return true;
}

// dropRefused is dropToken for a 401 whose answer code says why: a session
// that an exchange of its handover token took over at the home address is
// session_moved, which the sign-in's card says once (noteMoved, login.js,
// AP ServerTrust, Block 17, D63-A). A 401 of a token the page no longer
// holds says nothing, as it drops nothing. text is the page's own words of
// the refusal.
function dropRefused(sentWith, code, text) {
  const dropped = dropToken(sentWith);
  if (dropped && code === "session_moved") noteMoved(text);
}

// sentAgain reports whether a request that met a 401 is sent again once
// a sign-in is in: a read, and the page's own requests that change
// nothing. A write, every other request, is never sent again: it went out
// under a session that has ended, and sent later it would go under
// whoever signs in, however much later (AP SignInResend).
function sentAgain(method, path) {
  if (method === "GET") return true;
  // the event stream's ticket: the page asks for it by itself to open the
  // stream, which the sign-in starts again, and it changes nothing
  return method === "POST" && /\/events\/ticket$/.test(path);
}

// notSentTexts are the texts that said a write was not sent, in each
// language they were said in, so that the page knows them again on its
// lines (saysNotSent); notSentNow is set once a write was not sent since
// the sign-in last opened (askLogin, login.js).
const notSentTexts = new Set();
let notSentNow = false;

// notSentText is the text of a write not sent since the user was signed
// out, noted in notSentTexts and notSentNow.
function notSentText() {
  const text = t("api.notSent");
  notSentTexts.add(text);
  notSentNow = true;
  return text;
}

// saysNotSent reports whether a line's text says a write was not sent.
function saysNotSent(text) {
  return [...notSentTexts].some((s) => text.includes(s));
}

// forgetNotSent takes back every line of the plain regions that says a
// write was not sent (failedLines, components.js), for a user who is
// gone (forgetSession, login.js); the parts' lines go with the Cube data
// and the House's panel.
function forgetNotSent() {
  for (const el of failedLines) if (saysNotSent(el.textContent)) showResult(el, "");
  notSentNow = false;
}

// notSent opens the sign-in and returns the error a write that met a 401
// fails with at once: not sent, to be done again after the sign-in; its
// status stays 401.
function notSent() {
  askLogin(); // login.js: the write does not wait for it
  const err = new Error(notSentText());
  err.status = 401;
  return err;
}

// earlierSignIn reports whether a 401 is of a sign-in before the page's
// current one: its request carried another token than the one the page
// holds now, or none, while it holds one, as a read sent while the card
// was open whose answer comes once the card has closed (AP MobileApp,
// F36, D68-A). Such a 401 opens no card and drops nothing: a read is sent
// again with the token held, a write fails as not sent (lateNotSent). The
// session's number cannot tell it: a sign-in nobody was signed in before
// raises none (settleSignIn, login.js).
function earlierSignIn(sentWith) {
  return !!state.token && sentWith !== state.token;
}

// lateNotSent is the error a write fails with whose 401 was of an earlier
// sign-in (earlierSignIn): not sent, to be done again, as notSent says it,
// without opening the sign-in, which is in; its status stays 401.
function lateNotSent() {
  const err = new Error(notSentText());
  err.status = 401;
  return err;
}

// PROOF_HEADER carries a proof of the password with a request the server
// asked it of (AP KeyLife v1.3, Block 9, D28-A; asks.go's ProofHeader).
const PROOF_HEADER = "X-Massimo-Password-Proof";

// askedAgain answers a refusal password_needed, err: the page's dialog
// asks for the password (MassimoParts.askPassword, shared/passwordask.tsx),
// and its proof sends the request once more through again, which adds it
// as PROOF_HEADER; Cancel, and a way the dialog cannot answer at once (a
// provider's sign-in, after which the change is made again), throw the
// refusal, said in the page's language (AP KeyLife v1.3, D30-A, D37-A).
async function askedAgain(err, again) {
  const ask = window.MassimoParts && MassimoParts.askPassword;
  const answer = ask ? await ask(err.params || {}) : null;
  if (!answer || !answer.proof) throw err;
  return again(answer.proof);
}

// UNLOCK_CODES are the refusals of a session that has given no second
// factor, which the unlock dialog answers.
const UNLOCK_CODES = ["capability_needs_2fa", "2fa_full_session", "2fa_needed_for_key"];

// unlockAsked reports whether a refusal is for want of the second factor,
// of a change made by a session: a read is never held up for it, since the
// page asks only for what the session may read.
function unlockAsked(e, method, path) {
  return e.status === 403 && UNLOCK_CODES.includes(e.code) && method !== "GET" && !path.endsWith("/events/ticket") &&
    !!(state.me && state.me.token && state.me.token.kind === "session");
}

// unlockedAgain answers such a refusal, err: the page's dialog takes the
// code or sets the factor up (MassimoParts.askUnlock, signin/Unlock.tsx),
// and again sends the request once more; a dialog closed throws the
// refusal.
async function unlockedAgain(err, again) {
  const ask = window.MassimoParts && MassimoParts.askUnlock;
  if (!ask || !(await ask())) throw err;
  return again();
}

// passwordAsked reports whether a refusal is the password's ask, which a request
// that carried no proof yet answers through the dialog (askedAgain).
function passwordAsked(e, proof) {
  return e.status === 403 && e.code === "password_needed" && !proof;
}

// api is apiRequest with the token, asking for a sign-in on a 401: a read
// is sent again once one is in, a write fails at once (sentAgain); a 401
// of an earlier sign-in asks for none (earlierSignIn); headers are added
// to the request's own. A 403 password_needed asks for the password in
// the page's dialog and sends the request once more with its proof
// (askedAgain). again, where given, answers in place of the read sent
// again after the sign-in: the read of who is in, which the sign-in read
// before its card closed (loadMe, login.js). A change refused for want of
// the second factor opens the unlock dialog and goes once more (unlocked
// true), but not twice. Both go with the refused request's token (first,
// apiRequest).
async function api(method, path, body, headers, again, unlocked = false, first) {
  try {
    return await apiRequest(method, path, body, { headers, first });
  } catch (e) {
    if (!unlocked && unlockAsked(e, method, path)) return unlockedAgain(e, () => api(method, path, body, headers, again, true, e.sentWith));
    if (passwordAsked(e, headers && headers[PROOF_HEADER])) {
      return askedAgain(e, (proof) => api(method, path, body, { ...headers, [PROOF_HEADER]: proof }, again, unlocked, e.sentWith)); // its 401 takes again too
    }
    // a clock the server found off, which the request's one retry did not mend: the session is not at fault, and stays
    if (e.status !== 401 || e.code === "clock_off") throw e;
    if (earlierSignIn(e.sentWith)) {
      if (!sentAgain(method, path)) throw lateNotSent();
      return api(method, path, body, headers, again);
    }
    dropRefused(e.sentWith, e.code, e.message);
    if (!sentAgain(method, path)) throw notSent();
    if (await askLogin()) return again ? again() : api(method, path, body, headers); // login.js
    throw new Error(t("api.badToken"));
  }
}

// apiRaw is api for what is not JSON, a backup file: body goes as it is,
// with contentType, and the answer is the Response; an error is thrown
// as api throws it, a write that met a 401 not sent again, and a 403
// password_needed asked as api asks it, proof its once more's. A write
// sent again keeps its first token (again.first), as apiRequest's does, and
// after a first sending found still running (again.tries) fails as no answer.
async function apiRaw(method, path, body, contentType, proof, retried = false, unlocked = false, again = { key: "", tries: 0 }) {
  const headers = { "Accept-Language": i18n.lang };
  if (method !== "GET") headers[IDEMPOTENCY_HEADER] = again.key || idempotencyKey();
  const sentWith = state.token;
  if (method !== "GET" && again.first !== undefined && (sentWith || "") !== again.first) throw again.tries ? noAnswer(method) : sentWith ? lateNotSent() : notSent();
  const first = sentWith || "";
  if (sentWith) {
    headers.Authorization = "Bearer " + sentWith;
    const keyed = state.maint ? "" : await keyProofHeader(retried);
    if (keyed) headers[KEY_PROOF_HEADER] = keyed;
  }
  if (body !== undefined) headers["Content-Type"] = contentType || "application/octet-stream";
  if (proof) headers[PROOF_HEADER] = proof;
  const resp = await fetch(path, { method, headers, body });
  if (method !== "GET" && resp.status === 409) {
    let said = null;
    try {
      said = JSON.parse(await resp.clone().text());
    } catch (e) {
      // not JSON: no code
    }
    if (await firstStillRuns(resp.status, said, again.tries)) {
      return apiRaw(method, path, body, contentType, proof, retried, unlocked, { key: headers[IDEMPOTENCY_HEADER], tries: again.tries + 1, first });
    }
  }
  // a clock found off: the proof made again from the answer's Date, sent once more; a second one is the error, and the
  // session is not at fault
  let clockOff = false;
  if (headers[KEY_PROOF_HEADER] && resp.status === 401) {
    let said = null;
    try {
      said = JSON.parse(await resp.clone().text());
    } catch (e) {
      // not JSON: no clock_off
    }
    clockOff = clockOffSent(resp, said, true);
    if (clockOff && !retried) return apiRaw(method, path, body, contentType, proof, true, false, { key: again.key, tries: again.tries, first });
  }
  if (resp.status === 401 && !clockOff) {
    if (earlierSignIn(sentWith || "")) {
      if (!sentAgain(method, path)) throw lateNotSent();
      return apiRaw(method, path, body, contentType, proof);
    }
    let refused = null;
    try {
      refused = JSON.parse(await resp.clone().text());
    } catch (e) {
      // not JSON: no code
    }
    const code = (refused && typeof refused.code === "string" && refused.code) || "";
    dropRefused(sentWith, code, code ? refusalError(resp, refused, path).message : "");
    if (!sentAgain(method, path)) throw notSent();
    if (await askLogin()) return apiRaw(method, path, body, contentType, proof); // login.js
    throw new Error(t("api.badToken"));
  }
  if (!resp.ok) {
    let data = null;
    try {
      data = JSON.parse(await resp.text());
    } catch (e) {
      // not JSON: the status says it
    }
    const err = refusalError(resp, data, path);
    if (resp.status === 503 && err.code === "maintenance") maintenanceShut(sentWith || "");
    if (!unlocked && unlockAsked(err, method, path)) return unlockedAgain(err, () => apiRaw(method, path, body, contentType, proof, false, true, { key: "", tries: 0, first }));
    if (passwordAsked(err, proof)) return askedAgain(err, (p) => apiRaw(method, path, body, contentType, p, false, unlocked, { key: "", tries: 0, first }));
    throw err;
  }
  return resp;
}

// roomPath is the API path of the room id of the Cube cube. A write names
// the Cube of the room or the device it is of, never the one seen last
// (base).
function roomPath(cube, id) {
  return "api/v1/cubes/" + encodeURIComponent(cube) + "/rooms/" + id;
}

// devicePath is the API path of a device of the Cube cube, by its S/N, by
// its radio address only for a device without one (the API takes either).
function devicePath(cube, d) {
  return "api/v1/cubes/" + encodeURIComponent(cube) + "/devices/" + encodeURIComponent(d.serial || d.rf_address);
}

// The reader of the devices' configurations, by their paths, made at the
// first read (parts.js loads after this file), and how often the writes
// have had them forgotten (forgetDetails).
let detailReads = null;
let detailForgets = 0;

function detailReader() {
  detailReads = detailReads || MassimoParts.sharedReader((path) => api("GET", path));
  return detailReads;
}

// deviceDetail fetches and caches a device's configuration, by its path,
// which names its Cube: two Cubes can give one radio address. Asked again
// while its read is on the way, it takes that read. What a read begun
// before a write answers (forgetDetails) is not kept, and whoever waits
// for it gets what is read after the write.
async function deviceDetail(cube, dev) {
  const path = devicePath(cube, dev);
  const n = MassimoParts.session();
  while (!state.details[path]) {
    const forgets = detailForgets;
    const d = await detailReader().take(path);
    if (!MassimoParts.stillSession(n)) return d; // the user before's: kept nowhere, its awaiter asks its own session
    if (cubeless()) return d; // limited while it was read: nothing of a Cube is kept
    if (forgets !== detailForgets) continue; // a write since: what is kept, or read, after it
    state.details[path] = d;
    return d;
  }
  return state.details[path];
}

// forgetDetails follows a write that changes a device's configuration: it
// forgets every configuration kept, or that at path (devicePath) alone, and
// in either case leaves no read under way to be taken or kept.
function forgetDetails(path) {
  if (path) delete state.details[path];
  else state.details = {};
  detailForgets++;
  detailReader().forget();
}

// --- helpers ----------------------------------------------------------

// showMessage says how something went on the page's message line: a
// result (a success goes by itself, an error stays, each with a ×), or a
// state, as a read that failed is (state, which refresh takes back once a
// read works). It returns what takes the text back where the line still says
// it (showResult), as a caller's failed save is taken back by a later one that
// works.
function showMessage(text, ok, state) {
  return showResult($("message"), text, ok, state);
}

// fmtTemp is a temperature with one decimal and a unit ("°C" unless
// given), "–" when unknown.
function fmtTemp(v, unit) {
  if (v === undefined || v === null) return "–";
  return fmtNum(v, 1) + (unit === undefined ? " °C" : unit);
}

// TEMP_OFF is the setpoint a device shows as OFF, its valve shut
// (cube.TempOff).
const TEMP_OFF = 4.5;

// fmtSetpoint is a setpoint as a device's display shows it, for the
// plain scripts (the tiles' result lines of rooms.js and tiles.js, the
// week programme's segments through its kit): OFF for 4.5 °C, without a
// unit, else as fmtTemp gives it; no ON for 30.5 °C. The number fields
// keep 4.5. The parts' is fmtSetpoint of ui/src/shared/setpoint.tsx.
function fmtSetpoint(v, unit) {
  return v === TEMP_OFF ? t("temp.off") : fmtTemp(v, unit);
}

// --- ages of values ---------------------------------------------------

// observedSince is when the server first heard from a Cube, in ms (NaN
// when unknown, and without a Cube).
function observedSince(serial) {
  const c = state.cubes.find((x) => x.serial === serial);
  return c && c.observed_since ? Date.parse(c.observed_since) : NaN;
}

// SINCE_MS: a value received this soon after observedSince came with the
// Cube's first device list, so it was already there and may be older.
const SINCE_MS = 5000;

// fmtUnit is n minutes, hours or days in the language's short form
// ("5 min", "3 Std.").
function fmtUnit(n, unit) {
  try {
    return new Intl.NumberFormat(i18n.lang, { style: "unit", unit, unitDisplay: "short" }).format(n);
  } catch (e) {
    return n + " " + unit.charAt(0);
  }
}

// fmtAge is how long ago an instant (ms) was, briefly: "now", "12 min",
// "5 h", from two days on in days. A value that was already there when
// the server connected (since) gets "≥": it may be older.
function fmtAge(ms, since) {
  const sec = Math.max(0, (Date.now() - ms) / 1000);
  if (sec < 60 && !since) return t("age.now");
  let text;
  if (sec < 3600) text = fmtUnit(Math.floor(sec / 60), "minute");
  else if (sec < 48 * 3600) text = fmtUnit(Math.floor(sec / 3600), "hour");
  else text = fmtUnit(Math.floor(sec / 86400), "day");
  return since ? "≥ " + text : text;
}

// fmtTimeOfDay is an instant as the browser's time of day, "20:51:03",
// with its date before it when it is not today's (a log line's time, the
// header's Refresh now).
function fmtTimeOfDay(d) {
  const pad = (n) => String(n).padStart(2, "0");
  const time = pad(d.getHours()) + ":" + pad(d.getMinutes()) + ":" + pad(d.getSeconds());
  if (d.toDateString() === new Date().toDateString()) return time;
  return new Intl.DateTimeFormat(undefined, { day: "2-digit", month: "2-digit" }).format(d) + " " + time;
}

function isThermostat(d) {
  return d.type === "radiator_thermostat" || d.type === "radiator_thermostat_plus" || d.type === "wall_thermostat";
}

// deviceName is how the page names a device: by its name, else its S/N,
// the radio address only for a device without either.
function deviceName(d) {
  return d.name || d.serial || d.rf_address;
}

// localDateTimeValue formats a Date for a datetime-local input.
function localDateTimeValue(d) {
  const pad = (n) => String(n).padStart(2, "0");
  return d.getFullYear() + "-" + pad(d.getMonth() + 1) + "-" + pad(d.getDate()) + "T" + pad(d.getHours()) + ":" + pad(d.getMinutes());
}

// tomorrowMorning is the default "until" of a temporary setting: tomorrow
// at 06:00, the next day by the calendar rather than 24 hours on, since
// the day of a change of the clocks has 23 or 25 hours.
function tomorrowMorning() {
  const d = new Date();
  d.setDate(d.getDate() + 1);
  d.setHours(6, 0, 0, 0);
  return localDateTimeValue(d);
}

// --- help -------------------------------------------------------------

const helpOpen = new Set(); // keys of the explanations shown
let helpSeq = 0;

// helpParts returns a labelled button that toggles the explanation of a
// setting (help.<key> in the translation table), the explanation,
// hidden until asked for, and show, which puts both in a state. An open
// explanation stays open when its tile is drawn again, and a press on
// the button of one card's head shows or hides it in every head of the
// same key.
function helpParts(key, label) {
  const text = textEl("p", t("help." + key), "help-text");
  text.id = "help-" + key + "-" + ++helpSeq;
  const btn = iconButton("icon-help", t("help.button", { label }), null, { cls: "help-btn", title: t("help.title"), iconCls: "hi" });
  btn.setAttribute("aria-controls", text.id);
  const show = (on) => {
    text.classList.toggle("hidden", !on);
    btn.classList.toggle("active", on);
    btn.setAttribute("aria-expanded", on ? "true" : "false");
  };
  show(helpOpen.has(key));
  btn.addEventListener("click", () => {
    const on = !helpOpen.has(key);
    if (on) helpOpen.add(key);
    else helpOpen.delete(key);
    show(on);
    for (const slot of document.querySelectorAll("[data-help]")) {
      if (slot.dataset.help === key) slot.showHelp(on);
    }
  });
  return { btn, text, show };
}

// initHelpSlots puts a help button into every element of the page with
// a data-help key (data-help-label: the key of the setting's label), and
// its explanation at the end of the slot's parent; again after a change
// of language.
function initHelpSlots() {
  for (const slot of document.querySelectorAll("[data-help]")) {
    const h = helpParts(slot.dataset.help, t(slot.dataset.helpLabel || ""));
    if (slot.helpText) slot.helpText.remove();
    slot.helpText = h.text;
    slot.showHelp = h.show;
    clear(slot);
    slot.appendChild(h.btn);
    slot.parentElement.appendChild(h.text);
  }
}

// --- cube clock -------------------------------------------------------

// lastWeekday returns the day of month of the last given weekday
// (0 = Sunday) in month (1..12) of year.
function lastWeekday(year, month, weekday) {
  const last = new Date(Date.UTC(year, month, 0)); // last day of month
  const diff = (last.getUTCDay() - weekday + 7) % 7;
  return last.getUTCDate() - diff;
}

// cubeOffset returns the UTC offset in seconds the Cube's zone has at
// the given local wall-clock time, from its two daylight-saving rules:
// summer from the last <weekday> of tz_summer.month at its hour to the
// last <weekday> of tz_winter.month at its hour.
function cubeOffset(tz, y, m, d, hh, mm) {
  const w = tz.winter, s = tz.summer;
  if (!w || !s || !s.month || !w.month || s.offset_seconds === w.offset_seconds) {
    return w ? w.offset_seconds : null;
  }
  const minute = (month, day, hour) => ((month * 31 + day) * 24 + hour) * 60;
  const now = minute(m, d, hh) + mm;
  const start = minute(s.month, lastWeekday(y, s.month, s.weekday), s.hour);
  const end = minute(w.month, lastWeekday(y, w.month, w.weekday), w.hour);
  const summer = start < end ? now >= start && now < end : now >= start || now < end;
  return summer ? s.offset_seconds : w.offset_seconds;
}

// cubeInstant converts the Cube's "YYYY-MM-DD HH:MM" wall-clock time
// into a Date, or null when the rules are unknown.
function cubeInstant(text, tz) {
  const m = /^(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2})$/.exec(text || "");
  if (!m || !tz) return null;
  const [y, mo, d, hh, mm] = m.slice(1).map(Number);
  const off = cubeOffset(tz, y, mo, d, hh, mm);
  if (off === null || off === undefined) return null;
  return new Date(Date.UTC(y, mo - 1, d, hh, mm) - off * 1000);
}

function fmtInstant(date, timeZone) {
  const opts = { year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", hour12: false };
  if (timeZone) opts.timeZone = timeZone;
  return new Intl.DateTimeFormat(undefined, opts).format(date);
}

// clockText returns the Cube's clock to show and its tooltip. The Cube
// tells its clock in its greeting, at a connect; the server says when it
// read it (cube_time_at), and the clock is moved on by the time since. An
// offset from that moment of 90 s or more is said after it: the Cube's
// clock has minutes only.
function clockText(cube) {
  const raw = cube.cube_time || "";
  const tz = state.tz[cube.serial];
  const read = cubeInstant(raw, tz);
  if (!read) return { text: raw || "–", title: "" };
  const at = Date.parse(cube.cube_time_at || "");
  const since = isNaN(at) ? 0 : Math.max(0, Date.now() - at);
  const inst = new Date(read.getTime() + since);
  const utc = fmtInstant(inst, "UTC") + " UTC";
  let text;
  if (state.settings.clock === "cube") {
    // the Cube's own time, moved on as its zone's offset at the reading
    const [y, mo, d, hh, mm] = raw.split(/[- :]/).map(Number);
    const off = cubeOffset(tz, y, mo, d, hh, mm);
    const local = new Date(Date.UTC(y, mo - 1, d, hh, mm) + since);
    const pad = (n) => String(n).padStart(2, "0");
    const shown = local.getUTCFullYear() + "-" + pad(local.getUTCMonth() + 1) + "-" + pad(local.getUTCDate()) + " " + pad(local.getUTCHours()) + ":" + pad(local.getUTCMinutes());
    const name = (off === tz.summer.offset_seconds ? tz.summer.name : tz.winter.name) || t("header.cubeTime");
    text = shown + " " + name;
  } else {
    text = fmtInstant(inst);
  }
  if (!isNaN(at)) {
    const skew = Math.round((read.getTime() - at) / 60000);
    if (Math.abs(read.getTime() - at) >= 90000) text += " (" + tn(skew > 0 ? "budget.clockAhead" : "budget.clockBehind", Math.abs(skew)) + ")";
  }
  return { text, title: utc };
}

function applySettings(repoll = true) {
  const s = state.settings;
  document.body.classList.toggle("expert", s.expert);
  applyAppearance();
  if (repoll) restartPolling();
}

// --- the Cubes' data --------------------------------------------------

// What the page read of each view is in state.data by its key, a Cube's
// serial or "apt:<uid>" for an apartment's (viewOf); the names here say Cube,
// which the key is for all but an apartment. A record holds its rooms, its devices without a room, whether it has been read (loaded), and
// whether what is held may be behind (stale: its last read failed, or the
// stream lost events of it). The map is written whole, and each record is
// live, its rooms live items (makeCubeData, which shared/data.ts gives).
let makeCubeData = () => ({ rooms: [], unlisted: [], loaded: false, stale: false, old: false, failed: "" });

// roomsOfCube are the Cube's rooms, none before it is read.
function roomsOfCube(serial) {
  const d = state.data[serial];
  return d ? d.rooms : [];
}

// unlistedOfCube are the Cube's devices without a room or unlisted.
function unlistedOfCube(serial) {
  const d = state.data[serial];
  return d ? d.unlisted : [];
}

// cubeLoaded says whether the Cube's rooms have been read.
function cubeLoaded(serial) {
  const d = state.data[serial];
  return !!d && d.loaded;
}

// roomOfCube is the Cube's room of the id, undefined where it has none; a
// room is found by both, since numbers repeat across Cubes.
function roomOfCube(serial, id) {
  return roomsOfCube(serial).find((r) => r.id === id);
}

// cubeData is the record of the Cube, made where there is none.
function cubeData(serial) {
  let d = state.data[serial];
  if (!d) {
    d = makeCubeData();
    state.data = { ...state.data, [serial]: d };
  }
  return d;
}

// setCubeData keeps a read of the Cube, its devices before the mark that
// says they are there.
function setCubeData(serial, rooms, unlisted) {
  const d = cubeData(serial);
  d.rooms = rooms;
  d.unlisted = unlisted;
  d.loaded = true;
  d.stale = false;
  d.old = false;
  d.failed = "";
}

// markStale has the Cube's data read again before it counts as current,
// also where a read of it is on its way, whose answer may be from before.
function markStale(serial) {
  const d = Object.prototype.hasOwnProperty.call(state.data, serial) && state.data[serial]; // no name of an object's own, as __proto__
  if (d) d.stale = true;
  const run = roomsRuns.get(serial);
  if (run) run.lost = true;
}

// duringRead keeps an event of the Cube that comes while its rooms are being
// read, to be applied again once the answer is kept: the answer may be from
// before the event, and before the first answer there is nothing to apply
// it to.
function duringRead(serial, apply) {
  const run = roomsRuns.get(serial);
  if (run && run.late) run.late.push(apply);
}

// forgetCubeData forgets what was read of the Cube.
function forgetCubeData(serial) {
  state.data = Object.fromEntries(Object.entries(state.data).filter(([s]) => s !== serial));
}

// uiView is the view a tile's entry is of, as its value waiting or its write names it (at, room): "" for one that names none.
function uiView(ui) {
  if (ui.at) return ui.at.view;
  return ui.room ? MassimoParts.rooms.route.roomView(ui.room) : "";
}

// heldViews are the views the page holds something of: rooms read, and what a tile keeps of one, which outlives them as its apartment
// is left (leaveApartment).
function heldViews() {
  return [...new Set([...Object.keys(state.data), ...Object.values(state.ui).map(uiView)])].filter(Boolean);
}

// forgetViews takes away everything the page holds of the views (Cubes'
// serials and "apt:<uid>") that are not who is in's any more: their records,
// the reads waiting or under way, whose answers are dropped, what their tiles
// keep, a stepped value still waiting among it (never sent), their House
// panels, forms and requests to open one, and the devices' details. A room
// that is also one of a view shown and kept keeps what is open on its tile.
function forgetViews(views) {
  if (!views.length) return;
  const kept = keptRooms(views);
  for (const view of views) {
    const run = roomsRuns.get(view);
    if (run) {
      run.dropped = true;
      roomsRuns.delete(view);
    }
    wanted.delete(view);
    readFailed.delete(view);
    zoneRefused.delete(view);
    const keys = new Set(roomsOfCube(view).map(roomKey));
    for (const [key, ui] of Object.entries(state.ui)) {
      if (kept.has(key) || !(keys.has(key) || key.startsWith(view + ":") || uiView(ui) === view)) continue;
      dropValue(ui);
      if (ui.awaitTimer) clearTimeout(ui.awaitTimer);
      delete state.ui[key];
    }
    MassimoParts.rooms.forget(view);
    forgetCubeData(view);
  }
  state.details = {};
}

// keptRooms are the keys (roomKey, rooms.js) of the rooms of the views shown that are not among views and not lost: a room that is also one
// of those keeps what is open on its tile.
function keptRooms(views) {
  return new Set(shownViews().filter((v) => !views.includes(v) && !lostView(v)).flatMap(roomsOfCube).map(roomKey));
}

// shownViews are the views whose cards the page shows: the apartment chosen alone, else every Cube the server serves; none for a user
// limited to apartments who is in none (AP Apartments v1.6; AP HomePage v1.1, Block 6).
function shownViews() {
  if (state.apt) return [viewOf()];
  return cubeless() ? [] : state.cubes.map((c) => c.serial);
}

// The server's setting page.cubes_loaded (GET /healthz, cubes_loaded) says
// how many Cubes a page loads at once: "all", every one it serves, or "one",
// one card open at a time and its Cube alone read and followed (AP
// HomePage v1.1, Block 6c); a server that says nothing means all.
function loadsOne() {
  return state.cubesLoaded === "one";
}

// pageCubes are the Cubes the page reads and follows: every one it serves,
// or under "one" the Cube seen last while something shows its rooms, its
// card open, its log, Cube settings or the pages Week programmes and Room settings,
// whose review and choices go by the rooms, else none. A card shown is another
// matter: every Cube has one. Another Cube's rooms are read where something
// asks for them (loadRooms).
function pageCubes() {
  if (!loadsOne()) return state.cubes.map((c) => c.serial).filter(Boolean);
  const needed = MassimoParts.rooms.cardOpen(state.serial) || ["log", "cube", "programmes", "roomsettings"].some((v) => MassimoParts.pages.isShown(v));
  return state.serial && needed ? [state.serial] : [];
}

// ageCubeData marks what is held of a Cube as old: its card shows none of
// it until a read of the Cube has come. Nothing is dropped, so that what is
// typed, ticked and open on the card stays.
function ageCubeData(serial) {
  const d = state.data[serial];
  if (!d || !d.loaded) return;
  d.old = true;
  markStale(serial);
}

// followCube reads the Cube whose card was just opened under "one", and
// moves the stream to it.
function followCube(serial) {
  if (cubeless()) return;
  if (state.serial !== serial) return seeCube(serial);
  ageCubeData(serial);
  loadRooms(serial).catch(() => {});
  renderRooms(); // rooms.js
}

// takeCubesLoaded takes a changed page.cubes_loaded while the page is open:
// the cards move over (rooms part), the stream is opened anew, and under
// "all" the Cubes not followed until now are read.
function takeCubesLoaded(value) {
  if (value === state.cubesLoaded) return;
  if (cubeless()) {
    state.cubesLoaded = value; // nothing changes for a user limited to apartments, who reads no Cube
    return;
  }
  const followed = pageCubes();
  // state.version is null until the first look is answered (checkVersion): the load did not wait for it
  MassimoParts.rooms.loads(value, state.version === null); // sets state.cubesLoaded
  if (!state.cubes.length) return; // nothing read yet: the load under way goes by the value
  if (!loadsOne()) {
    for (const serial of pageCubes().filter((s) => !followed.includes(s))) ageCubeData(serial);
    readMissing();
    if (!state.apt && !followed.includes(state.serial)) loadRooms().catch(() => {}); // readMissing leaves the chosen Cube to its own
  }
  renderRooms(); // rooms.js
  if (state.events || eventsTimer) connectCubeEvents();
}

// cubeFresh says whether the Cube's data is current: read, with no read
// failed or event lost since, and followed by the open stream. Without the
// stream only the Cube seen last is polled, so that another Cube's data ages.
// An apartment's is never current: the stream of all Cubes does not keep it,
// so it is read before it is drawn.
function cubeFresh(serial) {
  const d = state.data[serial];
  return !!d && d.loaded && !d.stale && state.eventsOpen && pageCubes().includes(serial) && (!loadsOne() || state.eventsCube === serial);
}

// The Cubes but the one seen last are read in the background, one after
// another, that Cube's read and a refresh under way first: a server of
// many Cubes is not asked for all of them at once, and what a person does
// waits behind none of them (loadRooms reads at once).
const wanted = new Set(); // the Cubes waiting to be read
let turn = null; // the loop reading them, none while nothing waits
let listFirst = false; // the Cubes' list is read before the next of them
let refreshRun = null; // the last refresh, which reads the Cube seen last

// readCubes reads each of the Cubes in turn, quietly: the message line says
// a failed read of the Cube seen last alone (refresh).
function readCubes(serials) {
  for (const serial of serials) wanted.add(serial);
  if (!turn && wanted.size) readInTurn();
}

async function readInTurn() {
  const mine = {};
  turn = mine;
  // what one reading of the stream brings is all asked for before the first of them is read
  await new Promise((r) => setTimeout(r));
  while (turn === mine && wanted.size) {
    await refreshRun;
    let run;
    while ((run = roomsRuns.get(viewOf()))) await run.promise.catch(() => {});
    if (turn !== mine) return;
    if (listFirst) {
      listFirst = false;
      const listed = await loadCubes().catch(() => false);
      if (turn !== mine) return;
      if (!listed) {
        // without the list nothing is read; what was asked for is behind, which the poll reads after the list
        for (const w of wanted) markStale(w);
        wanted.clear();
      }
      continue;
    }
    const [serial] = wanted;
    wanted.delete(serial);
    if (serial !== viewOf() && pageCubes().includes(serial)) await loadRooms(serial).catch(() => {});
  }
  if (turn === mine) turn = null;
}

// readFailed holds, per Cube whose last read failed, how often in a row and
// until when it is left alone: longer each time, up to READ_RETRY_MAX_MS.
const readFailed = new Map();
const READ_RETRY_MAX_MS = 600000;

// readMissing reads the Cubes of the page not read yet, or whose data may be
// behind, and not being read, the one seen last apart, which its own load reads
// (refresh, poll; in an apartment's view every Cube, the header's too); but those in but, and those whose read failed not long
// ago.
function readMissing(but = []) {
  readCubes(pageCubes().filter((s) => s !== viewOf() && !but.includes(s) && !roomsRuns.has(s) &&
    (!cubeLoaded(s) || state.data[s].stale) && !(Date.now() < (readFailed.get(s) || {}).until)));
}

// showCube draws a view's rooms and devices as its card shows them, after a
// read of them: a Cube's, or the apartment's (view).
function showCube(serial) {
  for (const r of roomsOfCube(serial)) settleAwaiting(r, false); // rooms.js: also of a Cube whose card is not shown now
  MassimoParts.rooms.loaded(serial); // the forms of what it no longer gives forgotten, a room asked to be opened opened
  renderRooms();
  // the log: the device chosen is gone, or else the lines drawn before the
  // rooms came (a reload on the log, a Cube switch there) get their names
  const log = MassimoParts.log;
  if (log.state.open && (serial === state.serial || serial === viewOf() || log.state.cubes === "all")) {
    if (log.selects()) log.choicesChanged();
    else log.render();
  }
}

// --- loading ----------------------------------------------------------

// A plain load takes the session's number before its request
// (MassimoParts.session(); a sign-out, or another user's sign-in after
// a 401, raises it: UiParts D212). Where its answer comes after the
// session it was asked in had ended, it writes, draws and says nothing
// and still settles: it resolves false (a device's detail: the answer,
// kept nowhere), so that every awaiter's finally runs and nothing of
// the next session waits on it. A plain chain that would go on from it
// tests the value; a part's awaiter asks its own session.

// loadCubes reads the Cubes; false where the answer came after the
// session ended (above), else true.
async function loadCubes() {
  if (cubeless()) return forgetCubes();
  if (!state.me) {
    // who is in is not known (its first read failed): no Cube route is read until it is, for it may be a user bounded by a stay (AP
    // Apartments v1.5, Block 10, part 10a); the read is tried again
    retryMe();
    return false;
  }
  const n = MassimoParts.session();
  let all;
  try {
    all = (await api("GET", "api/v1/cubes")) || [];
  } catch (e) {
    if (e && e.status === 404 && MassimoParts.stillSession(n)) rereadScope().catch(() => {}); // a user bounded since the last read of who is in is refused the route
    throw e;
  }
  if (!MassimoParts.stillSession(n)) return false; // the user before's
  // limited while the list was read, which does not change the session: nothing of it is kept, as for a limited user from the start
  if (cubeless()) return forgetCubes();
  state.cubes = all.filter(isConfigured);
  state.found = all.filter((c) => !isConfigured(c));
  // under "one", at the page's start: a house page's address names the Cube to read first, not the one seen last
  if (!state.lastPoll && loadsOne()) {
    const named = /^#(?:programmes|roomsettings)\?(.*)$/.exec(location.hash);
    const asked = named && new URLSearchParams(named[1]).get("cube");
    const cube = state.cubes.find((c) => c.serial === asked);
    if (cube) seeCube(cube.serial); // the list's serial, never the address's text
  }
  cubesBack(state.cubes); // notify.js: a "Cube offline" goes once its Cube is back, or is no longer served
  MassimoParts.cubes.polled(); // the panels follow the list, a Cube gone forgets its forms
  state.lastPoll = new Date();
  // without a Cube seen last among those served, the first stands for it, unkept: only a person's look is (seeCube)
  const gone = state.serial;
  if (!state.serial || !state.cubes.some((c) => c.serial === state.serial)) {
    // the Cube stored last, where it is served (the page's last user may have been bounded, which chose none), else the first
    const stored = readStored("massimo.serial");
    state.serial = state.cubes.some((c) => c.serial === stored) ? stored : state.cubes.length ? state.cubes[0].serial : null;
  }
  // a Cube no longer served is forgotten, its card with it; the apartment shown is no Cube
  for (const serial of Object.keys(state.data)) {
    if (!serial.startsWith("apt:") && !state.cubes.some((c) => c.serial === serial)) forgetCubeData(serial);
  }
  renderHomeNotice(); // the header with it (home.js)
  if (gone && gone !== state.serial) {
    // the Cube seen last is served no longer: what shows one Cube's moves to another
    MassimoParts.log.cubeChanged();
    MassimoParts.backups.cubeChanged();
  } else if (!gone && state.serial) {
    MassimoParts.log.cubeKnown(); // the log shown waited for a Cube
  }
  MassimoParts.log.cubesPolled(); // the Cubes choice, and under All Cubes a new Cube's rooms
  const cube = state.cubes.find((c) => c.serial === state.serial);
  if (cube) {
    // the clock of the Cube seen last first, asked at each load until it has its rules (AP SteadyTests, D118-B)
    if (state.tz[cube.serial] === undefined) await loadTimeZone(cube.serial);
    if (!MassimoParts.stillSession(n)) return false;
    if (cubeless()) return forgetCubes();
  }
  // the other cards' clocks too, one after another, none waited for
  otherZones();
  return true;
}

// retryMe reads who is in again after a first read that failed, by the scope timer's backoff (2 s, doubling to 5 minutes), and where it
// answers starts the data and the streams, which loadCubes did not (it read no Cube route without who is in). One retry runs at a time.
let meRetry = null; // { n, timer } of the retry waiting
let meRetryWait = 0;
function retryMe() {
  const n = MassimoParts.session();
  if (meRetry && meRetry.n === n) return;
  meRetryWait = Math.min(meRetryWait ? meRetryWait * 2 : SCOPE_BACKOFF_FIRST_MS, SCOPE_BACKOFF_MAX_MS);
  const retry = { n, timer: null };
  meRetry = retry;
  retry.timer = setTimeout(async () => {
    if (meRetry === retry) meRetry = null;
    if (!MassimoParts.stillSession(n) || state.me) return;
    await loadMe(false).catch(() => {});
    if (!MassimoParts.stillSession(n)) return;
    if (!state.me) return retryMe();
    meRetryWait = 0;
    await loadPreferences().catch(() => {}); // the user's settings, which the start's read of them lacked
    if (!MassimoParts.stillSession(n)) return;
    settleApartment(); // the apartment chosen, from who is in now
    refresh().then((fresh) => fresh && followStream()); // a stream that serves already stays
  }, meRetryWait);
}

// forgetCubes is loadCubes for a user the page reads no Cube route for (cubeless): no Cube is served to it, none chosen, nothing asked.
// The Cube stored last (massimo.serial) stays for the next user who may have it.
function forgetCubes() {
  const held = [...heldViews(), ...roomsRuns.keys(), ...wanted, ...state.cubes.map((c) => c.serial)];
  forgetViews([...new Set(held)].filter((v) => v && lostView(v)));
  forgetCubeStream();
  zoneRefused.clear();
  for (const view of [...readFailed.keys()]) if (lostView(view)) readFailed.delete(view);
  wanted.clear();
  turn = null;
  listFirst = false;
  if (Object.keys(state.tz).length) state.tz = {}; // the Cubes' clocks
  state.cubes = [];
  state.found = [];
  state.serial = null;
  state.lastPoll = new Date();
  renderHomeNotice(); // the header with it (home.js)
  MassimoParts.log.cubesPolled();
  return true;
}

// otherZones reads the daylight-saving rules of the other Cubes that
// have none yet, one after another.
async function otherZones() {
  if (cubeless()) return;
  const n = MassimoParts.session();
  for (const serial of pageCubes()) {
    if (!MassimoParts.stillSession(n)) return; // signed out: the next user's load asks
    if (serial !== state.serial) await readZone(serial);
  }
}

// readZone reads another card's Cube's rules where it has none. A Cube that could not give them is left alone while it is not
// connected, and asked as it connects; a connected one whose read failed, ZONE_RETRY_MS later at the earliest.
async function readZone(serial) {
  if (cubeless() || state.tz[serial] !== undefined) return;
  const n = MassimoParts.session();
  const connected = !!(state.cubes.find((c) => c.serial === serial) || {}).connected;
  const refused = zoneRefused.get(serial);
  if (refused) {
    if (!connected) {
      refused.down = true;
      return;
    }
    if (!refused.down && Date.now() < refused.until) return;
    zoneRefused.delete(serial);
  }
  await loadTimeZone(serial);
  if (MassimoParts.stillSession(n) && !cubeless() && state.tz[serial] === undefined) {
    zoneRefused.set(serial, { until: Date.now() + ZONE_RETRY_MS, down: !connected });
  }
}

// zoneRefused holds the Cubes whose rules could not be given (readZone).
const zoneRefused = new Map();
const ZONE_RETRY_MS = 60000;

// timeOf is an API time as a Date, null for none (a zero time).
function timeOf(iso) {
  const d = iso ? new Date(iso) : null;
  return d && d.getFullYear() > 2000 ? d : null;
}

// linkState is how the server stands with a Cube (GET /api/v1/cubes,
// link): connected, held, stale, busy, rebooting or offline.
function linkState(c) {
  return (c && c.link && c.link.state) || (c && c.connected ? "connected" : "offline");
}

// linkText says in a sentence why a Cube is not connected where the
// server knows more than that: its connection held open, a Cube that
// refuses the server, or one that reboots; "" otherwise.
function linkText(c) {
  const s = linkState(c);
  if (s === "held") {
    const until = Date.parse((c.link && c.link.until) || "");
    return t("link.held", { time: isNaN(until) ? "–" : MassimoParts.fmtShortTime(until) });
  }
  if (s === "stale" || s === "busy" || s === "rebooting") return t("link." + s);
  return "";
}

// The reader of the Cubes' daylight-saving rules, by their serials, made
// at the first read (parts.js loads after this file).
let zoneReads = null;

// loadTimeZone reads the Cube's daylight-saving rules once per Cube; asked
// again while the read is on the way, it takes that read.
function loadTimeZone(serial) {
  zoneReads = zoneReads || MassimoParts.sharedReader(readTimeZone);
  return zoneReads.take(serial);
}

// readTimeZone is one read of a Cube's rules into state.tz: false where
// the Cube has none. It notes nothing where the read fails, or where the
// server has no configuration of a Cube that is not connected, which says
// nothing about its rules: the next load of the Cubes asks again.
async function readTimeZone(serial) {
  if (cubeless()) return;
  const n = MassimoParts.session();
  let detail;
  try {
    detail = await api("GET", "api/v1/cubes/" + encodeURIComponent(serial));
  } catch (e) {
    return;
  }
  if (!MassimoParts.stillSession(n) || !detail || cubeless()) return; // limited while it was read: nothing of a Cube is kept
  const cfg = detail.config;
  if (!cfg && !detail.connected) return;
  state.tz = { ...state.tz, [serial]: cfg && cfg.tz_winter ? { winter: cfg.tz_winter, summer: cfg.tz_summer } : false };
}

// fetchRooms loads a Cube's rooms, their virtual wall thermostats apart
// (splitVirtual), and its devices without a room or unlisted, as
// {rooms, unlisted}; every room takes its Cube's serial, cubeSerial, by
// which its writes name it (rooms.js).
async function fetchRooms(serial) {
  const cube = "api/v1/cubes/" + encodeURIComponent(serial);
  const [rooms, devices] = await Promise.all([api("GET", cube + "/rooms?devices=all"), api("GET", cube + "/devices?devices=real")]);
  return { rooms: (rooms || []).map((r) => ({ ...splitVirtual(r), cubeSerial: serial })), unlisted: (devices || []).filter((d) => d.unlisted || d.room_id === 0) };
}

// fetchApartmentRooms loads an apartment's rooms (GET /api/v1/apartments/{id}/rooms), each with its Cube's keyed part in cube, which the
// devices take over (the route of a device is the apartment's, rooms/route.ts), their virtual wall thermostats apart (splitVirtual); it
// has no devices without a room, which the apartment's view does not list.
async function fetchApartmentRooms(uid) {
  const rooms = (await api("GET", "api/v1/apartments/" + encodeURIComponent(uid) + "/rooms?devices=all")) || [];
  return { rooms: rooms.map(splitVirtual).map((r) => stampCube(r, uid)), unlisted: [] };
}

// stampCube gives a room the uid of the apartment it was read through (apt), and its devices and virtual thermostat that and the keyed part
// of its Cube, which a device alone does not know: the route of each is the apartment's it was read through, whatever is chosen when it is
// used (rooms/route.ts).
function stampCube(room, uid) {
  room.apt = uid;
  room.cubeSerial = ""; // the page knows no serial of an apartment's Cube
  for (const d of room.devices) {
    d.cube = room.cube;
    d.apt = uid;
  }
  if (room.vwt) {
    room.vwt.cube = room.cube;
    room.vwt.apt = uid;
  }
  return room;
}

// leavesApartment says whether a refusal of an apartment's route means the apartment is gone or no longer the caller's: a 404, or a 403 for
// the capability (capability_required); any other 403 (a password asked, a lock) leaves the choice as it is.
function leavesApartment(e) {
  return e.status === 404 || (e.status === 403 && e.code === "capability_required");
}

// settleApartment decides the apartment chosen from the one stored (massimo.apt, its name beside it) and who is in: kept for a holder of
// apartments and read alone, the Cube's view otherwise (the stored choice stays for the next who may have it). A user bounded by a stay or
// its maker (me.scope, AP Apartments v1.4, Block 9) has its own apartments from who is in: the stored one only while it is among them, the
// one it has where it has one alone, none where it has several, which the home screen offers (ui/src/stays/Home.tsx), or none. The page's
// start, a sign-in and a sign-out's new sign-in settle it, as clearCubeData forgets it with the rest of the signed-out user's data.
function settleApartment() {
  const own = scopeApartments();
  if (own) {
    state.serial = null; // no Cube is read or chosen for it (cubeless); what was stored for the page's last user stays stored
    const uid = state.apt ? state.apt.uid : readStored(SCOPED_APT);
    const a = (hasCap("read") && (own.find((x) => x.uid === uid) || (own.length === 1 ? own[0] : null))) || null;
    state.apt = a ? { uid: a.uid, name: a.name || a.key } : null;
    if (a) {
      storeApartment(a.uid, state.apt.name);
    }
    MassimoParts.header.loadApartments().catch(() => {});
    return;
  }
  const uid = state.apt ? state.apt.uid : readStored("massimo.apt");
  const name = state.apt ? state.apt.name : readStored("massimo.aptName") || "";
  // who is in must be read: hasCap holds for all while it is not
  state.apt = uid && state.me && hasCap("apartments") && hasCap("read") ? { uid, name } : null;
  // the header's choice is drawn only where there is an apartment: its list is read at the start, a sign-in and a sign-out's sign-in
  // alike, which gives a chosen apartment its name too
  if (state.me && hasCap("apartments") && hasCap("read")) MassimoParts.header.loadApartments().catch(() => {});
}

// A user bounded by a stay keeps its apartment choice under a key of its own, never under the one a holder of apartments keeps (massimo.apt):
// the next user on this page, who may be another, restores its own Cube or apartment and never lands in a guest's (AP Apartments v1.5, Block 10,
// part 10a). Where a user is not bounded, nothing is written under the scoped key, and a sign-out takes both away (forgetSession, login.js).
const SCOPED_APT = "massimo.scopedApt";
const SCOPED_APT_NAME = "massimo.scopedAptName";

// storeApartment keeps the apartment chosen and its name for a reload, under the keys of who is in (above).
function storeApartment(uid, name) {
  if (cubeless()) {
    store(SCOPED_APT, uid);
    store(SCOPED_APT_NAME, name);
  } else {
    store("massimo.apt", uid);
    store("massimo.aptName", name);
  }
}

// forgetApartmentChoice takes the stored choice of an apartment away under both keys.
function forgetApartmentChoice() {
  for (const k of ["massimo.apt", "massimo.aptName", SCOPED_APT, SCOPED_APT_NAME]) store(k, null);
}

// scopeApartments is the apartments of who is in where a stay or a maker bounds them (me.scope.apartments: uid, key, name, zone, rooms),
// empty where no stay holds now; null where who is in is not bounded.
function scopeApartments() {
  return state.me && state.me.mode === "users" && state.me.scope ? state.me.scope.apartments : null;
}

// cubeless says whether the page reads no Cube route for who is in (AP Apartments v1.5, Block 10, part 10a): where a stay or its maker bounds the
// user (me.scope is not null), it asks for nothing under api/v1/cubes (the list and its poll, a Cube's time zone, its rooms, its ticket
// and its stream) or for api/v1/system, and reads the log through api/v1/log; the apartment's view and its stream are
// what it has. The rule's one home: ui/src/shared/me.ts cubelessOf is its twin for the parts, and each place that would read a Cube route
// asks one of them first.
function cubeless() {
  return scopeApartments() !== null;
}

// ownsApartment says whether who is in may be shown the apartment: one of its own where it is bounded, else with apartments and read.
function ownsApartment(uid) {
  const own = scopeApartments();
  if (own) return hasCap("read") && own.some((a) => a.uid === uid);
  return hasCap("apartments") && hasCap("read");
}

// scopeTimer fires at the instant the scope may change by the clock (me.scope_until: a stay's start or end).
let scopeTimer = null;
let scopeUntil = NaN; // the instant the timer was last set for, to tell a new one from the same again
let scopeBackoff = 0; // the wait after an instant already past, 0 for none
const SCOPE_TIMER_MAX_MS = 2147483647; // setTimeout's most
const SCOPE_BACKOFF_FIRST_MS = 2000; // the first wait where the instant is past and who is in still names it
const SCOPE_BACKOFF_MAX_MS = 300000; // the most the wait doubles to (5 minutes)

// scopeDelay is how long the timer waits for the instant until, by the server's clock (now the browser's, skew the server's less the browser's,
// serverSkew of header.js). An instant ahead is waited for as it is, at most setTimeout's most (the timer then sets itself again). An instant
// already past, which a read that failed leaves (loadMe keeps who was in) or a server whose clock is behind the page's has not yet passed,
// is waited for by backoff, which starts at 2 s and doubles up to 5 minutes, so that neither an outage nor a skew reads who is in over and over.
// It answers the wait and the backoff to keep, 0 where the instant is ahead.
function scopeDelay(until, now, skew, backoff) {
  const wait = until - (now + skew);
  if (wait > 0) return { delay: Math.min(wait, SCOPE_TIMER_MAX_MS), backoff: 0 };
  const next = Math.min(backoff ? backoff * 2 : SCOPE_BACKOFF_FIRST_MS, SCOPE_BACKOFF_MAX_MS);
  return { delay: next, backoff: next };
}

// followScope is called at each read of who is in (takeMe, login.js) and at a sign-out: it sets the timer for me.scope_until, which reads
// who is in again when it fires (rereadScope), and has the user's stays read where it holds some (ui/src/stays/). No timer runs for who
// is not bounded or has no change coming, and none after a sign-out; there is no poll of who is in beside it. A new instant resets the
// backoff (scopeDelay).
let scopeSeen = null; // who is in at the last read: its apartments' uids, false for a user not limited; null before one and after a sign-out
let cubelessSeen = null; // whether the page read no Cube route at the last read of who is in; null before one and after a sign-out
function followScope() {
  if (scopeTimer) clearTimeout(scopeTimer);
  scopeTimer = null;
  if (MassimoParts.stays) MassimoParts.stays.follow();
  const own = scopeApartments();
  const uids = own && own.map((a) => a.uid);
  // limited meanwhile, or an apartment less than before, drawn or not
  if (uids && scopeSeen !== null && (scopeSeen === false || scopeSeen.some((uid) => !uids.includes(uid)))) forgetLost(scopeSeen);
  // rooms read that are not the user's to see go whatever was read before (a read that failed in between, a sign-in again)
  for (const view of heldViews()) if (lostView(view)) forgetView(view);
  scopeSeen = state.me ? uids || false : null;
  cubeModeFollows();
  followOrder(); // the cards' order, a Cube serial's list, only while who is in reads the Cubes
  const until = state.me && state.me.scope ? Date.parse(state.me.scope_until || "") : NaN;
  if (isNaN(until)) {
    scopeUntil = NaN;
    scopeBackoff = 0;
    return;
  }
  if (until !== scopeUntil) scopeBackoff = 0;
  scopeUntil = until;
  const n = MassimoParts.session();
  const d = scopeDelay(until, Date.now(), serverSkew, scopeBackoff);
  scopeBackoff = d.backoff;
  scopeTimer = setTimeout(() => {
    scopeTimer = null;
    if (!MassimoParts.stillSession(n)) return;
    if (Date.now() + serverSkew < until) followScope(); // a delay cut to setTimeout's most
    else rereadScope().catch(() => {});
  }, d.delay);
}

// cubeModeFollows acts where a read of who is in turned the user bounded or unbounded while the page ran (a stay given or ended, a role
// changed): bounded, the Cube's stream closes and no Cube is kept; unbounded, the data and the streams are read as a start does. The
// first read after a sign-out only notes the mode, as the sign-in's own start follows.
function cubeModeFollows() {
  const less = !!state.me && cubeless();
  const was = cubelessSeen;
  cubelessSeen = state.me ? less : null;
  if (was === null || was === cubelessSeen || !state.me) return;
  if (less) {
    forgetCubes();
    MassimoParts.cubes.forgetPairing(); // its rooms and countdowns
    MassimoParts.backups.forget(); // the lists and the restore runs of the Cubes
    MassimoParts.house.forget(); // the runs, their plans, what Week programmes read and what was chosen there
    MassimoParts.cubes.polled();
    loadRooms().catch(() => {});
  } else {
    loadPreferences().catch(() => {}); // login.js: the server's order, which the limit kept from the page
    refresh().then((fresh) => fresh && followStream()); // a stream that serves already stays
  }
}

// rereadScope reads who is in again, for the timer of the scope and for the end of a stream (the server ends the streams of a user whose
// scope changed): the apartment shown is left where it is no longer the user's (apartmentGone), and one the user has now alone is
// shown where none was.
let scopeRead = null; // the read running: { n, promise }, both streams of a user end together, and read it once; one of an ended session is not shared
function rereadScope() {
  const n = MassimoParts.session();
  if (scopeRead && scopeRead.n === n) return scopeRead.promise;
  const run = (async () => {
    await loadMe(false);
    if (!MassimoParts.stillSession(n)) return;
    MassimoParts.header.loadApartments().catch(() => {});
    if (state.apt) {
      if (!ownsApartment(state.apt.uid)) await apartmentGone(false); // who is in was just read
      return;
    }
    selectOnlyApartment();
  })().finally(() => {
    if (scopeRead && scopeRead.promise === run) scopeRead = null;
  });
  scopeRead = { n, promise: run };
  return run;
}

// setApartmentName gives the apartment chosen the name the list of the apartments has now (the choice's list, the Apartments card's, after
// a rename), kept beside the choice so that a reload shows it before the list is read.
function setApartmentName(name) {
  if (!state.apt || state.apt.name === name) return;
  state.apt = { uid: state.apt.uid, name };
  store(cubeless() ? SCOPED_APT_NAME : "massimo.aptName", name);
}

// viewOf names what the page shows the rooms of: the apartment chosen, else the Cube.
function viewOf() {
  return state.apt ? "apt:" + state.apt.uid : state.serial;
}

// loadRooms reads the rooms of a view (a Cube's serial, or "apt:<uid>"), the
// chosen one's without one; false where the answer came after the session
// ended or the view is not the user's to see, else true. An apartment is read
// only while it is chosen or drawn: nothing keeps its record current
// otherwise. One read of a view runs at a time, and one more waits behind it,
// which every call for that view while it runs shares: a burst of calls, as a
// reconnect's state events and a write's re-reads bring them, reads the rooms
// at most twice, the last time after the last call, and an answer from before
// a later call cannot take that one's place. A call of another session than
// the read running starts its own at once (the earlier read's answer changes
// nothing, readRooms), and a read waiting for a session that ended is not
// made.
// by the view's key: { n, promise, next, late, lost, dropped }: n its session,
// next the read waiting behind it, late the events that came meanwhile
// (duringRead), lost set where events were lost meanwhile (markStale), dropped
// set where the view was forgotten meanwhile (forgetViews)
const roomsRuns = new Map();
function loadRooms(view = viewOf()) {
  if (view && (lostView(view) || (view.startsWith("apt:") && view !== viewOf()))) return Promise.resolve(false);
  const n = MassimoParts.session();
  let run = roomsRuns.get(view);
  if (run && run.n === n) {
    if (!run.next) run.next = run.promise.catch(() => {}).then(() => (MassimoParts.stillSession(n) ? loadRooms(view) : false));
    return run.next;
  }
  run = { n, promise: null, next: null, late: [], lost: false, dropped: false };
  roomsRuns.set(view, run);
  run.promise = readRooms(view, run).finally(() => {
    if (roomsRuns.get(view) === run) roomsRuns.delete(view);
  });
  return run.promise;
}

// readRooms is one read of a view's rooms (loadRooms), which its card
// draws. An answer for a view the user may no longer see, or an apartment
// left meanwhile, writes and draws nothing.
async function readRooms(view, run) {
  if (!view) return true;
  const n = MassimoParts.session();
  const apartment = view.startsWith("apt:");
  let read;
  try {
    read = apartment ? await fetchApartmentRooms(view.slice(4)) : await fetchRooms(view);
  } catch (e) {
    if (MassimoParts.stillSession(n)) {
      if (run.dropped || lostView(view)) return false;
      // an apartment gone, or no longer the caller's to see: the Cubes again (apartmentGone)
      if (apartment && viewOf() === view && leavesApartment(e)) {
        apartmentGone();
        return false;
      }
      cubeData(view).failed = e.message; // said on its card
      markStale(view);
      const tries = ((readFailed.get(view) || {}).tries || 0) + 1;
      readFailed.set(view, { tries, until: Date.now() + Math.min(state.settings.poll * 1000 * 2 ** tries, READ_RETRY_MAX_MS) });
    }
    throw e;
  }
  if (!MassimoParts.stillSession(n)) return false; // the user before's: the next user's load reads theirs
  if (run.dropped || lostView(view)) return false; // lost while it was read (forgetViews)
  if (apartment) {
    if (view !== viewOf()) return false; // left meanwhile: the chosen view's load reads its own
  } else if (view !== state.serial && !state.cubes.some((c) => c.serial === view)) return true; // removed meanwhile
  setCubeData(view, read.rooms, read.unlisted);
  readFailed.delete(view);
  if (run.next || run.lost) markStale(view); // another read is waited for, or events were lost since this one was asked
  const late = run.late;
  run.late = null;
  for (const apply of late) apply();
  if (view === viewOf()) readWorks(); // rooms.js: a failed read's text goes
  showCube(view);
  return true;
}

// loadAllRooms reads every Cube's rooms again, as a change of the server's
// settings asks, that of the Cube seen last as its promise, the others after it.
function loadAllRooms() {
  const chosen = state.apt || pageCubes().includes(state.serial) ? loadRooms() : Promise.resolve(true);
  readCubes(pageCubes().filter((s) => s !== viewOf()));
  return chosen;
}

// splitVirtual takes a room's virtual wall thermostat out of its devices
// into room.vwt (docs/api-v1.md, "The virtual wall thermostat"): the
// tile shows the room's temperature by it, expert mode lists it, and
// everything else goes by the real devices.
function splitVirtual(room) {
  room.vwt = room.devices.find((d) => d.virtual) || null;
  room.devices = room.devices.filter((d) => !d.virtual);
  return room;
}

// takeBackStale takes back what the message line says that a read that
// works ends: a state (a read that failed) and a write not sent, which
// waited for the sign-in this read follows. A result of its own, a success
// or an error, stays until its time or its × takes it away.
function takeBackStale() {
  const line = $("message");
  if (failedLines.has(line) && saysNotSent(line.textContent)) showResult(line, "");
  else takeBackState(line);
}

// STREAM_WAIT_MS is how long a load waits for the stream before it reads the rooms without it.
const STREAM_WAIT_MS = 1000;

// firstLook is the page's first read of /healthz, which the first load waits for, FIRST_LOOK_MS at most: without
// its answer the page loads as "all", and moves over as the answer comes (takeCubesLoaded).
let firstLook = null;
const FIRST_LOOK_MS = 2000;

// refresh reads the Cubes and the Cube seen last's rooms; false where an answer
// came after the session ended, else true, a failure said on the message
// line.
function refresh() {
  refreshRun = readShown();
  return refreshRun;
}

async function readShown() {
  const n = MassimoParts.session();
  try {
    await Promise.race([firstLook, new Promise((r) => setTimeout(r, FIRST_LOOK_MS))]); // /healthz: how many Cubes
    firstLook = null; // waited for once: a load after it waits no longer
    if (!(await loadCubes())) return false;
    // an apartment's view waits for no Cube's rooms: the apartment's are read, and its stream follows (the caller)
    if (state.apt) {
      renderRooms(); // rooms.js
      if (!(await loadRooms())) return false;
      // under "one" a Cube's page open beside it (its log, Cube settings, Room settings) has its Cube read too
      if (loadsOne() && state.serial && pageCubes().includes(state.serial) && !cubeFresh(state.serial)) loadRooms(state.serial).catch(() => {});
    }
    // under "one" with the chosen card closed no rooms are read: the cards are drawn all the same
    else if (!pageCubes().includes(state.serial)) renderRooms(); // rooms.js
    else {
      // the stream first, then the rooms: what changes after the read is told
      const opened = openStream();
      if (opened) {
        renderRooms(); // rooms.js: the cards meanwhile
        await opened;
        if (!MassimoParts.stillSession(n)) return false;
      }
      const serial = state.serial;
      try {
        if (!(await loadRooms(serial))) return false;
      } catch (e) {
        e.cube = serial; // which Cube's rooms: the message line names it, with several
        throw e;
      }
    }
    readMissing(); // the other cards', one after another, with the stream or without it
    MassimoParts.log.loadAlerts(); // the log button's sign
    if (langError) showLanguageError();
    else {
      readWorks(); // rooms.js
      if (!keepElsewhere()) takeBackStale();
    }
  } catch (e) {
    if (!MassimoParts.stillSession(n)) return false;
    const text = t("msg.cannotLoad", { error: e.message });
    sayCannotLoad(e.cube && state.cubes.length > 1 ? t("result.elsewhereCube", { cube: cubeName(e.cube), text }) : text); // rooms.js
  }
  return true;
}

// isConfigured tells the Cubes the server serves from those it only
// found on the LAN; a server without discovery sends no flag.
function isConfigured(c) {
  return c.configured !== false;
}

// seeCube notes the Cube a person looks at: the Cube seen last, which the
// browser keeps as massimo.serial and nothing else writes. Cube settings
// shows it, the log and the setpoint history start with it, and under "one"
// it is the Cube read and followed. No write, message or title goes by it:
// each names its own Cube.
function seeCube(serial) {
  if (!serial || cubeless()) return; // a limited user looks at no Cube, and keeps none
  const changed = serial !== state.serial;
  if (changed && loadsOne()) ageCubeData(serial);
  state.serial = serial;
  store("massimo.serial", serial);
  if (!changed) return;
  readWorks(); // rooms.js: a failed read said of the Cube left
  MassimoParts.cubes.cubeChanged(); // Cube settings' message was of the Cube left
  MassimoParts.log.cubeChanged();
  MassimoParts.backups.cubeChanged();
  renderRooms(); // rooms.js: under "one" the card open is this Cube's
  // its rooms are read all the same under "all", since the server says what is out of date only as it answers
  // (D5-A); under "one" it is followed from now on
  refresh().then((fresh) => fresh && followStream());
}

// markSeen notes the card worked in (its ⋯ opened, an entry that leads into
// it) as the Cube seen last where it is open and followed already, under
// "all": as seeCube, but nothing is read for it. A read of it still waiting in
// turn is made now, which the turn would pass over for the Cube seen.
function markSeen(serial) {
  if (!serial || cubeless() || loadsOne() || serial === state.serial) return;
  const waiting = wanted.delete(serial);
  state.serial = serial;
  store("massimo.serial", serial);
  readWorks(); // rooms.js
  MassimoParts.log.cubeChanged();
  MassimoParts.backups.cubeChanged();
  renderRooms(); // rooms.js
  if (waiting) loadRooms(serial).catch(() => {});
}

// chooseCube takes a choice of the Cube to show, on Cube settings, in the
// log or, under "one", on Week programmes and Room settings: what the message line says is of the Cube left, but for the outcomes
// said with their Cube's name (keepElsewhere), and goes with it.
function chooseCube(serial) {
  if (serial !== state.serial && !keepElsewhere()) showMessage("");
  seeCube(serial);
}

// showCubes leaves the apartment shown and shows the Cubes' cards again: the header's choice, and what brings a Cube's card or a room of a
// Cube into view on Home. The Cube seen last stays.
function showCubes() {
  if (!state.apt || cubeless()) return;
  readWorks(); // rooms.js: a failed read said of the apartment left
  if (!keepElsewhere()) showMessage("");
  // an apartment left takes what was open on its tiles and its panel with it; what its stream brings meanwhile is not the new view's
  leaveApartment();
  closeAptEvents();
  state.apt = null;
  forgetApartmentChoice();
  renderHomeNotice(); // the header with it (home.js)
  state.details = {};
  MassimoParts.log.apartmentChosen(); // the view of setpoint changes ends with the apartment it was of
  renderRooms(); // rooms.js
  refresh().then((fresh) => fresh && followStream());
}

// refusedView is the view of the apartment the server refused (apartmentGone) while who is in has not been read since, which may still
// name it; a read of who is in that answers clears it (takeMe, login.js).
let refusedView = null;
let refusedTimer = null;

// lostView says whether the view, a Cube's serial or "apt:<uid>", is not who is in's to see: for a user limited to apartments alone, every
// view but its apartments', and the one just refused. Whoever still reads the Cubes is told of every view.
function lostView(view) {
  return cubeless() && (view === refusedView || !scopeApartments().some((a) => "apt:" + a.uid === view));
}

// selectOnlyApartment shows the one apartment a bounded user has, never the one just refused; it says whether it did.
function selectOnlyApartment() {
  const own = scopeApartments();
  if (!own || own.length !== 1 || !hasCap("read") || lostView("apt:" + own[0].uid)) return false;
  selectApartment(own[0].uid, own[0].name || own[0].key);
  return true;
}

// awaitWho reads who is in again after a refusal that no read has followed, waiting as for an instant passed (scopeDelay), until a read
// answers, and goes on from there.
function awaitWho(n, backoff) {
  const d = scopeDelay(0, Date.now(), 0, backoff);
  clearTimeout(refusedTimer);
  refusedTimer = setTimeout(async () => {
    if (!MassimoParts.stillSession(n)) return;
    await loadMe(false).catch(() => {});
    if (!MassimoParts.stillSession(n) || !state.me) return; // signed out meanwhile: the next sign-in reads who is in
    if (refusedView) return awaitWho(n, d.backoff);
    MassimoParts.header.loadApartments().catch(() => {});
    if (!state.apt) selectOnlyApartment();
  }, d.delay);
}

// forgetLost forgets, for a user limited to apartments that has lost some (a stay ended, an apartment taken away, the user limited
// meanwhile: before is scopeSeen), what the page holds of the views it may not see any more, drawn or not (forgetViews), and beside
// them what the messages say and the log's lines. An outcome still on its way is not said (showTileResult, rooms.js). A room that is
// also one of a view shown and not lost keeps what is open on its tile.
function forgetLost(before) {
  const held = [...heldViews(), ...roomsRuns.keys(), ...wanted, ...state.cubes.map((c) => c.serial), viewOf()];
  const views = [...new Set([...(before || []).map((uid) => "apt:" + uid), ...held])].filter((v) => v && lostView(v));
  const kept = keptRooms(views);
  for (const [key, ui] of Object.entries(state.ui)) {
    if (!ui.at || !lostView(ui.at.view)) continue;
    dropValue(ui); // rooms.js
    if (ui.awaitTimer) clearTimeout(ui.awaitTimer);
    if (kept.has(key)) Object.assign(ui, { awaiting: null, awaitTimer: null, result: null, at: null, room: null });
    else delete state.ui[key];
  }
  forgetViews(views);
  clearToasts(); // components.js
  forgetElsewhere(); // rooms.js
  showMessage("");
  MassimoParts.log.apartmentGone();
}

// forgetView forgets the view, gone for who is in (forgetViews), and draws the page without it.
function forgetView(view) {
  if (!view) return;
  forgetViews([view]);
  renderRooms(); // rooms.js
  renderHomeNotice(); // the header with it (home.js)
}

// leaveApartment takes what is open on the tiles and the panel of the apartment shown and forgets what was read of it: an apartment's rooms
// are held only while it is chosen. A stepped value with its timer, a write running and a wait for the thermostats stay (closeTiles,
// rooms.js), each still going to the apartment it was made in (tileAt), and its outcome is said elsewhere.
function leaveApartment() {
  if (!state.apt) return;
  const view = viewOf();
  closeTiles(view); // rooms.js
  // a tile with nothing under way keeps nothing: an entry holds the room and its names
  for (const key of roomsOfCube(view).map(roomKey)) {
    const ui = state.ui[key];
    if (ui && !ui.timer && ui.pending === null && !ui.sending && !ui.awaiting) delete state.ui[key];
  }
  MassimoParts.rooms.leavePanels([view]);
  const run = roomsRuns.get(view);
  if (run) {
    run.dropped = true;
    roomsRuns.delete(view);
  }
  wanted.delete(view);
  readFailed.delete(view);
  forgetCubeData(view);
}

// selectApartment chooses an apartment in place of a Cube, by its uid and its name as the picker's list gave it; the Cube chosen last stays
// state.serial, and a reload restores the apartment (init). Its rooms load and its stream opens as a Cube's do.
function selectApartment(uid, name) {
  // the name as the choice's list gives it; where it lacks it (an apartment chosen from a form's disk) the list is read, and never the
  // name of the apartment shown now is taken for it
  name = name || MassimoParts.header.apartmentName(uid);
  if (!name) MassimoParts.header.loadApartments().catch(() => {});
  // another apartment's rooms go; the Cubes' cards keep what is open on them, but for their panels
  if (!state.apt) MassimoParts.rooms.leavePanels(state.cubes.map((c) => c.serial));
  else if (state.apt.uid !== uid) leaveApartment();
  closeAptEvents(); // the old view's events are not the new one's; the Cubes' stream goes on
  state.apt = { uid, name };
  storeApartment(uid, name);
  renderHomeNotice(); // the Cube's notice is not the apartment's
  MassimoParts.log.apartmentChosen(); // the view of setpoint changes ends: its room or device is the one before's
  state.details = {};
  renderRooms(); // rooms.js: the apartment's card alone
  refresh().then((fresh) => fresh && followStream()); // its rooms read, then its stream
}

// apartmentGone leaves an apartment the server no longer shows the caller, deleted or no longer theirs (404, or 403 once apartments is
// taken away): who is in and the picker's list are read again, and the one apartment a bounded user has now is shown, else the Cube chosen
// last, the first where that is gone too; with read false who is in was read just now.
async function apartmentGone(read = true) {
  const gone = state.apt ? "apt:" + state.apt.uid : null;
  closeAptEvents();
  state.apt = null;
  if (read) refusedView = gone; // the server said so; who is in may name it until read again
  MassimoParts.log.apartmentChosen(); // the view of setpoint changes ends with the apartment it was of
  forgetApartmentChoice();
  forgetView(gone); // at once: nothing of it stays while the next view is read, or where there is none
  const n = MassimoParts.session();
  if (read) await loadMe(false).catch(() => {});
  await MassimoParts.header.loadApartments().catch(() => {});
  if (!MassimoParts.stillSession(n)) return;
  if (refusedView && cubeless()) awaitWho(n, 0); // who is in could not be read
  if (state.apt || selectOnlyApartment()) return;
  await loadCubes().catch(() => {});
  renderRooms(); // rooms.js: the Cubes' cards, where there are any
  refresh().then((fresh) => fresh && followStream());
}

// --- polling ----------------------------------------------------------

// poll refreshes the header, the log button's sign, and runs the version
// check; the rooms are refreshed as well while the event stream is not
// connected, while the shown view's may be behind (its read failed), or
// always when the user asked (the pile's Refresh now): the shown view's
// first, then every other card's in turn. In an apartment's view its rooms
// are read at each poll, since its stream carries no Cube-level event, a
// Cube's connection and its metadata (docs/api-v1.md, "The apartment's
// stream"). Another Cube not read, or behind, is read while the stream is
// open (readMissing).
function poll(rooms) {
  checkVersion();
  MassimoParts.log.loadAlerts(); // the log button's sign
  return loadCubes().then((fresh) => {
    if (!fresh) return;
    if (state.eventsOpen) readMissing();
    // the stream may be of another than the page follows: the Cube seen last went, or the setting changed while the
    // stream was being opened
    if (state.eventsOpen && state.eventsCube !== streamOf()) connectCubeEvents();
    const all = rooms || !state.eventsOpen;
    const view = viewOf();
    const behind = !!state.apt || !cubeLoaded(view) || (state.data[view] || {}).stale;
    if (all || behind) {
      const run = state.apt || pageCubes().includes(state.serial) ? loadRooms() : Promise.resolve(true);
      // unasked, a Cube whose read failed not long ago is left alone, the stream open or not
      if (all) readCubes(pageCubes().filter((s) => s !== view && (rooms || !(Date.now() < (readFailed.get(s) || {}).until))));
      return run;
    }
    readWorks(); // rooms.js: the Cube seen last's rooms, which the stream keeps
  }).catch(() => {});
}

// clearCubeData forgets what the page loaded of the Cubes and draws it
// empty, for the next to sign in, who may be someone else (Sign out,
// login.js): the Cubes and the found ones, the rooms and the devices,
// the tiles' states with a setpoint not yet sent and a setpoint's wait for
// the thermostats (rooms.js awaitMembers), the last poll and the Cube's
// clock; the poll stops until the sign-in starts it again.
function clearCubeData() {
  if (state.pollTimer) clearInterval(state.pollTimer);
  state.pollTimer = null;
  for (const ui of Object.values(state.ui)) {
    if (ui.timer) clearTimeout(ui.timer);
    if (ui.awaitTimer) clearTimeout(ui.awaitTimer);
  }
  Object.assign(state, { cubes: [], found: [], data: {}, apt: null, details: {}, ui: {}, lastPoll: null });
  wanted.clear();
  readFailed.clear();
  zoneRefused.clear();
  turn = null;
  forgetElsewhere(); // rooms.js: they name the user before's Cubes and rooms
  // the apartment is forgotten with the rest, its choice stored as the Cube's is: the next sign-in settles it (settleApartment) by who is in
  renderRooms(); // rooms.js
  renderHomeNotice(); // the header with it (home.js)
}

// startPolling runs poll every poll interval. The page's start starts it
// once the card it waits for has closed (init), and so do a sign-in no
// start waits for, a sign-out's start and a card left that the running
// page stood still behind (login.js).
function startPolling() {
  if (state.maintShown || state.maintWaiting) return; // the mode shut the page out: nothing is read behind it
  if (state.pollTimer) clearInterval(state.pollTimer);
  state.pollTimer = setInterval(() => poll(false), state.settings.poll * 1000);
}

// restartPolling starts the poll again at the poll setting's pace where it
// runs, for a change of the settings; a poll that does not run stays
// stopped: nothing of the page is read behind the sign-in card or the
// first owner's (AP LooseEnds, Block 3).
function restartPolling() {
  if (state.pollTimer) startPolling();
}

// homeShown polls where Rooms is shown from another page, left the page it
// was shown in place of (by its button, back and forward, the address, a
// room's form opened from another page, rooms/store.ts openRoom, or a page
// the role may no longer open, applyCaps of login.js): the whole poll, the
// rooms with it (poll(true)), then the poll started anew, so that its next
// run comes a full interval later; the tiles are fresh after time spent
// elsewhere, where the stream's events kept only what they tell (AP
// ServerLimits, D17-A). Rooms shown again while it is shown reads nothing,
// nor does the page's start, which reads the rooms itself (init), nor a
// page whose poll does not run (signed out, held still behind a card) or
// that asks for a sign-in, whose end reads them (afterLogin, login.js).
function homeShown(left) {
  if (!left || !state.pollTimer || loginPromise) return;
  poll(true); // its failures caught, as every poll's
  restartPolling();
}

// --- events -----------------------------------------------------------

// The kinds of event the server writes itself, which name no Cube; a
// heating unit's lines among them, a unit belonging to an integration.
const SERVER_KINDS = new Set(["change", "cube_found", "cube_gone", "server_started", "server_stopping", "settings_read", "restart",
  "mail", "password_reset",
  "reboot", "reboot_cancelled", "update", "update_result", "update_postponed", "log_pruned", "log_rotated", "backups_pruned",
  "audit_pruned", "open_setup", "key_file", "key_file_ok", "server_backup", "settled", "maintenance", "login",
  "login_pending", "login_failed", "second_factor_reset", "locked_out", "invalidated", "time_zone", "time_zone_ok", "proxy_apartments",
  "unit_acknowledged", "unit_refused", "unit_unanswered", "unit_late", "unit_cancelled", "unit_mode", "unit_label", "unit_label_remove",
  "unit_describe", "unit_delete", "unit_change", "unit_settled"]);

// The page follows the server by two streams. The Cubes' is open for
// whoever reads Cubes, in a Cube's view and in an apartment's alike: the
// stream of every Cube (GET /api/v1/events), whichever Cube is seen, or
// under "one" (loadsOne) the Cube seen last's alone (GET
// /api/v1/cubes/{sn}/events), opened anew as another is seen, which
// carries the server's events and the notifications too. The data of every
// Cube follows its events, each naming its Cube (cube_serial), and the log
// and the parts that follow the server take those of the Cube seen last and of the server itself. The apartment's (docs/api-v1.md, "The
// apartment's stream"), open beside it where an apartment is chosen, serves
// that apartment's rooms alone: each event with its Cube's keyed part in
// cube, its id the cursor of every Cube of it. Who is limited to apartments
// has the apartment's alone (cubeless). Each has its own cursor and its own
// retry. A stream opens with a single-use ticket, since a browser cannot send
// the token header on it; without a token on the server the ticket is not
// needed but answered all the same, and a missing or wrong token shows up
// there, on an authenticated call. A connection uses its ticket up, so after
// an error the page closes the stream itself and opens a new one with a
// fresh ticket, waiting longer after each failure: the browser's own retry
// would reuse the ticket, and a used ticket counts as a failed token check.
// The poll covers the chosen view's rooms meanwhile.
const EVENTS_RETRY_MS = 2000;
const EVENTS_RETRY_MAX_MS = 60000;
let eventsGen = 0; // counts the connections of the stream of all Cubes; an outdated one does nothing
let eventsRetry = EVENTS_RETRY_MS;
let eventsTimer = null;
// eventsLast is the last event id read, a cursor over every Cube: the next
// stream sends it as last_event_id and resumes after it, without the state
// burst, or answers resync for each Cube it cannot resume. eventsLastOf
// names whose it is, "*" or a Cube's serial: another stream starts without
// it, so that no stream replays what another carried since.
let eventsLast = null;
const aptStream = { gen: 0, uid: "", retry: EVENTS_RETRY_MS, timer: null, last: null, lost: false }; // the apartment's; uid: whose is open or being opened; lost: an error since it was last open
// last is the last event id read of the apartment's and which view it is of ("apt:<uid>"): the next stream of it sends it as
// last_event_id and resumes after it, without the state burst, or answers resync when it cannot.
let eventsLastOf = "";

// closeEvents closes both streams; connectEvents opens them again.
function closeEvents() {
  closeCubeEvents();
  closeAptEvents();
}

function closeCubeEvents() {
  eventsGen++;
  if (eventsTimer) clearTimeout(eventsTimer);
  eventsTimer = null;
  if (state.events) state.events.close();
  state.events = null;
  state.eventsOpen = false;
  state.eventsCube = null;
  eventsFor = "";
}

// forgetCubeStream closes the Cubes' stream and forgets what is held of it: the cursor, whose it is, and the loads waiting for its
// opening, which go on; for a user that reads no Cube (forgetCubes).
function forgetCubeStream() {
  closeCubeEvents();
  eventsLast = null;
  eventsLastOf = "";
  streamSilent = false;
  streamSettled();
}

// eventsFor is what the stream open, or being opened, is of: a Cube's serial, "*" every Cube, "" none.
let eventsFor = "";
const streamWaits = new Set(); // the loads waiting for the stream to open
let streamSilent = false; // a load waited in vain, and no stream has opened since

// streamOf is the one Cube the stream is to follow, null for every Cube.
function streamOf() {
  return loadsOne() ? state.serial : null;
}

// followStream opens the streams of what the page follows, where none is open or on its way, and tries one waiting to retry at once: the
// Cubes', and the apartment's where one is chosen. A stream that serves already stays as it is.
function followStream() {
  if (!cubeless() && (eventsFor !== (streamOf() || "*") || eventsTimer)) connectCubeEvents();
  if (state.apt && (aptStream.uid !== state.apt.uid || aptStream.timer)) connectAptEvents();
}

// openStream follows the stream and gives a wait for its opening, STREAM_WAIT_MS at most and no longer than until
// it fails; null where there is nothing to wait for, and after a wait in vain, as behind a proxy that holds the
// stream back, until a stream has opened.
function openStream() {
  const serves = () => eventsFor === (streamOf() || "*");
  if (!serves()) connectCubeEvents();
  if (!serves() || eventsTimer || state.eventsOpen || streamSilent) return null;
  return new Promise((resolve) => {
    const done = () => {
      streamWaits.delete(done);
      resolve();
    };
    streamWaits.add(done);
    setTimeout(() => {
      if (streamWaits.has(done)) streamSilent = true;
      done();
    }, STREAM_WAIT_MS);
  });
}

// streamSettled lets the loads waiting for the stream go on: it is open, or failed.
function streamSettled() {
  for (const done of [...streamWaits]) done();
}

function closeAptEvents() {
  aptStream.gen++;
  aptStream.uid = "";
  if (aptStream.timer) clearTimeout(aptStream.timer);
  aptStream.timer = null;
  if (state.aptEvents) state.aptEvents.close();
  state.aptEvents = null;
  state.aptEventsOpen = false;
}

function retryEvents(gen) {
  eventsTimer = setTimeout(() => {
    eventsTimer = null;
    if (gen === eventsGen) connectCubeEvents();
  }, eventsRetry);
  eventsRetry = Math.min(eventsRetry * 2, EVENTS_RETRY_MAX_MS);
}

function retryAptEvents(gen) {
  aptStream.timer = setTimeout(() => {
    aptStream.timer = null;
    if (gen === aptStream.gen) connectAptEvents();
  }, aptStream.retry);
  aptStream.retry = Math.min(aptStream.retry * 2, EVENTS_RETRY_MAX_MS);
}

// connectEvents opens the streams the shown view calls for: the Cubes', and the apartment's where one is chosen.
async function connectEvents() {
  // a page standing still behind the first owner's card opens no stream: the card opens it again where it is left
  // (askLogin, login.js; AP FirstOwner, D35), whatever asks meanwhile (a restart's end, serverBack)
  if (state.maintShown || state.maintWaiting || (loginPromise && loginPromise.ask && loginPromise.ask.still)) return;
  closeEvents();
  await Promise.all([connectCubeEvents(), state.apt ? connectAptEvents() : undefined]);
}

async function connectCubeEvents() {
  if (state.maintShown || (loginPromise && loginPromise.ask && loginPromise.ask.still)) return; // as connectEvents
  closeCubeEvents();
  if (cubeless() || !state.serial) return; // who reads no Cube has the apartment's stream alone; no Cube, no stream
  const gen = eventsGen;
  const one = streamOf(); // the one Cube followed, null for every Cube
  eventsFor = one || "*";
  const path = one ? "api/v1/cubes/" + encodeURIComponent(one) + "/events" : "api/v1/events";
  let ticket;
  try {
    ticket = (await api("POST", path + "/ticket")).ticket;
  } catch (e) {
    if (e && (e.status === 403 || e.status === 404)) rereadScope().catch(() => {}); // a user bounded since the last read of who is in
    if (gen === eventsGen) {
      retryEvents(gen);
      streamSettled();
    }
    return;
  }
  if (gen !== eventsGen) return; // another connect or close came first
  // a ticket opens the stream it was asked for alone: with another Cube chosen, or the setting changed, meanwhile it
  // is dropped
  if (one !== streamOf()) return connectCubeEvents();
  if (eventsLastOf !== (one || "*")) eventsLast = null;
  eventsLastOf = one || "*";
  const resume = eventsLast || "";
  const es = new EventSource(path + "?devices=all&lang=" + encodeURIComponent(i18n.lang) + "&ticket=" + encodeURIComponent(ticket) +
    (resume ? "&last_event_id=" + encodeURIComponent(resume) : ""));
  state.events = es;
  state.eventsCube = one;
  // parse reads an event's data; one Cube's stream does not name its Cube in each
  const parse = (ev) => {
    const data = JSON.parse(ev.data);
    if (one && !data.cube_serial && !SERVER_KINDS.has(data.kind)) data.cube_serial = one;
    return data;
  };
  // on adds a listener that drops an event of a stream closed, or one that comes to a user limited to apartments meanwhile, and else
  // first notes the event's id for the next stream.
  const on = (kind, fn) => es.addEventListener(kind, (ev) => {
    if (gen !== eventsGen || cubeless()) return;
    if (ev.lastEventId) eventsLast = ev.lastEventId;
    fn(ev);
  });
  es.onopen = () => {
    const awaited = streamWaits.size > 0;
    streamSettled();
    streamSilent = false;
    state.eventsOpen = true;
    eventsRetry = EVENTS_RETRY_MS;
    readFailed.clear(); // the server answers again: a Cube whose read failed waits no longer
    if (resume) {
      // a Cube the cursor lacks, as one added, is a resync's, which reads it
      const known = resume.split(",").map((item) => item.split(":")[0]);
      readMissing(pageCubes().filter((s) => !known.includes(s)));
      return;
    }
    MassimoParts.house.resynced(); // a run's events the stream lost
    // without a resume nothing says what changed since a Cube was read: each is read again, the one seen last unless a
    // load waits for this opening and reads it now; its card closed under "one", it is read where something shows it
    const others = pageCubes().filter((s) => s !== viewOf());
    for (const s of others) markStale(s);
    readCubes(others);
    // under "one" an apartment shown leaves the Cube seen last out of others: it is behind all the same
    if (state.apt && state.serial && !others.includes(state.serial)) markStale(state.serial);
    // what was written between the log's read and this opening is told by neither
    MassimoParts.log.streamOpened();
    if (!state.apt && !awaited) {
      const read = cubeLoaded(state.serial) || roomsRuns.has(state.serial);
      markStale(state.serial);
      if (read && pageCubes().includes(state.serial)) loadRooms().catch(() => {});
    }
  };
  // ofLog says whether an event is of the Cube the log shows, the one seen
  // last, or of the server. An event without a serial is the server's only by
  // its kind: a Cube whose serial the server does not know yet sends its own
  // without one. Everything else takes every Cube's events, each by its own
  // serial.
  const ofLog = (data) => (data.cube_serial ? data.cube_serial === state.serial : SERVER_KINDS.has(data.kind));
  // later reads another Cube's rooms in turn, the Cubes' list first: a Cube
  // the server has not greeted answers no rooms, which the list says, so
  // that what is typed for its rooms is kept (rooms/index.tsx forgetGone).
  const later = (cube) => {
    if (!cube) return;
    listFirst = true;
    readCubes([cube]);
  };
  // toLog adds such an event to the log, without the Cube's name, which the
  // log gives the lines it reads.
  const toLog = (data) => {
    if (!ofLog(data)) return;
    const line = { ...data };
    delete line.cube_serial;
    MassimoParts.log.event(line);
  };
  // reread reads the rooms of an event's Cube, where the page follows it; else what is held of them is behind, and
  // read where something shows them again. A page of all rooms reads its values anew as well (ui/src/house/).
  const reread = (cube) => {
    if (cube) MassimoParts.house.valuesChanged(cube);
    if (pageCubes().includes(cube)) return loadRooms(cube);
    markStale(cube);
    return Promise.resolve(false);
  };
  // The connect burst of state events is not log traffic; a resumed
  // stream has none, unless the server answers resync and sends a Cube's.
  const bursting = new Set(); // the Cubes whose burst runs, "*" for every one
  const burst = (cube) => {
    bursting.add(cube);
    setTimeout(() => {
      bursting.delete(cube);
    }, 1500);
  };
  if (!resume) burst("*");
  on("resync", (ev) => {
    const data = parse(ev);
    const cube = data.cube_serial || "";
    burst(cube);
    markStale(cube); // until its rooms are read again
    MassimoParts.house.resynced(cube);
    MassimoParts.backups.resynced(); // a restore's end the stream lost
    MassimoParts.serverEvent({ kind: "resync" }); // the parts that follow the server read again what they show
    if (!state.apt) {
      if (cube && cube !== state.serial) later(cube);
      else Promise.resolve(refresh()).catch(() => {});
      return;
    }
    // in an apartment's view its own stream reads the apartment; the Cube is read behind it, as the others
    if (cube) later(cube);
    else loadCubes().catch(() => {});
  });
  // inRoom says whether a device, by its radio address, is a thermostat of
  // one of the Cube's rooms.
  const inRoom = (cube, rf) => roomsOfCube(cube).some((r) => r.devices.some((d) => d.rf_address === rf && isThermostat(d)));
  on("state", (ev) => {
    const data = parse(ev);
    const cube = data.cube_serial;
    if (data.state && cube) updateDevice(data.state, cube);
    const initial = bursting.has("*") || bursting.has(cube || "");
    if (!initial && !(data.state && data.state.virtual)) toLog(data); // the log is the real devices
    // the Cube gained or lost the state of a thermostat of a room: the one
    // that stands for the room, the first of its order with the dead passed
    // over (room.thermostat), and the room's eco and comfort may be others;
    // the connect burst's events carry no changes
    // (before the Cube's first answer its rooms are not known)
    const first = !cubeLoaded(cube) && roomsRuns.has(cube);
    if (data.changes && data.changes.reported && (first || inRoom(cube, data.device))) reread(cube).catch(() => {});
  });
  // A handler's load that fails, as when the server is briefly gone, is
  // left to the next poll or event: its rejection is caught here, as the
  // other call sites catch theirs.
  const logged = (handler) => (ev) => {
    const data = parse(ev);
    toLog(data);
    const done = handler(data);
    if (done && typeof done.catch === "function") done.catch(() => {});
  };
  on("hello", logged(() => loadCubes()));
  on("metadata", logged((data) => reread(data.cube_serial)));
  // Pairing (ui/src/cubes/flow.ts): a device that joined is among the devices
  // without a room once the server read its C line, which the reload
  // after its config event finds as well.
  const pairing = (data) => {
    if (data.cube_serial) MassimoParts.cubes.pairingEvent(data.cube_serial);
  };
  on("pairing_started", logged(pairing));
  on("pairing_ended", logged(pairing));
  on("paired", logged((data) => {
    if (data.cube_serial) MassimoParts.cubes.pairingJoined(data.cube_serial, data.paired);
    return reread(data.cube_serial);
  }));
  on("device_forgotten", logged((data) => reread(data.cube_serial)));
  // A device's battery level changed: its row's badge follows (rooms.js),
  // and the parts that follow the server see it as before.
  on("battery", logged((data) => {
    if (data.cube_serial) updateBattery(data, data.cube_serial);
    MassimoParts.serverEvent(data);
  }));
  // A write a device has not shown by its deadline, or showed late: the
  // rooms' confirmations changed without a state event (confirm.go).
  on("unconfirmed", logged((data) => reread(data.cube_serial)));
  on("connected", logged((data) => {
    if (data.cube_serial && !pageCubes().includes(data.cube_serial)) markStale(data.cube_serial);
    if (data.cube_serial) MassimoParts.house.valuesChanged(data.cube_serial);
    if (data.cube_serial === state.serial && !state.apt) return refresh();
    if (data.cube_serial) later(data.cube_serial);
    else loadCubes().catch(() => {});
    return null;
  }));
  on("disconnected", logged(() => loadCubes()));
  // the Cube's memory slots full, or free again: its panel says so
  on("slots", logged(() => loadCubes()));
  // the Cube's clock off the server's, or right again: its panel says so
  on("cube_clock", logged(() => loadCubes()));
  // a device's clock off at its switch points, or right again, and every
  // device's clock not known once the clocks are set: its row, its tile
  // and its Cube's problems (AP ClockWakeup v1.1, Block 5)
  on("clock", logged((data) => { reread(data.cube_serial); loadCubes(); }));
  on("clock_set", logged((data) => {
    reread(data.cube_serial);
    loadCubes();
    MassimoParts.serverEvent(data);
  }));
  // a C line and the room list, or a room's members, that differ or
  // agree again: the tiles' marks
  on("mismatch", logged((data) => reread(data.cube_serial)));
  on("config", logged((data) => {
    const cube = data && data.cube_serial;
    if (cube) MassimoParts.house.valuesChanged(cube);
    // the device's entry with its new configuration (its eco and comfort
    // temperatures, which mark its setpoint), as a state event brings it
    if (cube && data.state && !data.state.virtual) updateDevice(data.state, cube);
    // a thermostat of a room with new presets: the room's eco and comfort,
    // decided over its thermostats (room.eco_temp, room.comfort_temp), which
    // mark the tile's setpoint and More's presets, may be others
    if (cube && Array.isArray(data.changed) && data.changed.includes("temps") && inRoom(cube, data.device)) reread(cube).catch(() => {});
    // a device that just joined pairing: its C line makes it a device without a room
    if (cube && data.device && !unlistedOfCube(cube).some((d) => d.rf_address === data.device) &&
        !roomsOfCube(cube).some((r) => r.devices.some((d) => d.rf_address === data.device))) reread(cube).catch(() => {});
  }));
  on("cube_found", (ev) => {
    const data = parse(ev);
    toLog(data);
    addFound(data.cube);
  });
  // A restore's steps and its end go to the log and to the backup panel
  // that sent it (ui/src/backups/).
  const restored = (data) => MassimoParts.backups.restoreEvent(data);
  on("restore_step", logged(restored));
  on("restore_done", logged(restored));
  // A notification for the signed-in user, about any Cube, which only that
  // user's streams get: a toast, not a line of the log (notify.js).
  // its Cube offline stays under the part of the Cube (the event's cube), which names none (notifyToast)
  on("notification", (ev) => {
    const data = JSON.parse(ev.data);
    notifyToast(data.notification, data.cube);
  });
  // The log's other kinds (ui/src/log/kinds.ts): the server's own lines, a
  // Cube's address and its leaving the LAN, the changes, for the log, and
  // for the parts that follow the server while their page is shown
  // (MassimoParts.serverEvent).
  const handled = new Set(["state", "hello", "metadata", "pairing_started", "pairing_ended", "paired", "device_forgotten", "battery",
    "connected", "disconnected", "slots", "cube_clock", "clock", "clock_set", "mismatch", "config", "cube_found", "restore_step", "restore_done", "unconfirmed",
    "config_run", "config_run_room"]);
  // A run of settings, of any Cube: its progress and its lock follow it
  // (ui/src/house/); the event goes to the parts too, as every Cube's.
  const runEvent = logged((data) => {
    MassimoParts.house.runEvent(data);
    MassimoParts.serverEvent(data);
  });
  on("config_run", runEvent);
  on("config_run_room", runEvent);
  for (const kind of MassimoParts.log.kinds) {
    if (!handled.has(kind)) on(kind, logged((data) => MassimoParts.serverEvent(data)));
  }
  es.onerror = () => {
    if (gen !== eventsGen) return;
    es.close();
    state.events = null;
    state.eventsOpen = false;
    rereadScope().catch(() => {}); // the server ends the streams of a user whose scope changed: who is in is read again, whoever it is
    MassimoParts.house.streamClosed();
    loadCubes().catch(() => {});
    retryEvents(gen);
    streamSettled();
  };
}

// connectAptEvents opens the apartment's stream, from the apartment's own paths: a ticket from POST …/apartments/{id}/events/ticket,
// dropped where another apartment is chosen by the time it comes. An apartment gone or no longer the caller's (leavesApartment) leaves
// the view; any other refusal retries.
async function connectAptEvents() {
  if (state.maintShown) return; // the maintenance card stands: a ticket asked behind it would be refused, and asked again
  if (loginPromise && loginPromise.ask && loginPromise.ask.still) return;
  closeAptEvents();
  const gen = aptStream.gen;
  let uid, ticket;
  do {
    if (!state.apt) return;
    uid = state.apt.uid;
    aptStream.uid = uid;
    try {
      ticket = (await api("POST", "api/v1/apartments/" + encodeURIComponent(uid) + "/events/ticket")).ticket;
    } catch (e) {
      if (gen === aptStream.gen) {
        if (state.apt && state.apt.uid === uid && leavesApartment(e)) apartmentGone();
        else retryAptEvents(gen);
      }
      return;
    }
    if (gen !== aptStream.gen) return; // another connect or close came first
  } while (!state.apt || state.apt.uid !== uid);
  const key = "apt:" + uid;
  const resume = aptStream.last && aptStream.last.serial === key ? aptStream.last.id : "";
  const es = new EventSource("api/v1/apartments/" + encodeURIComponent(uid) + "/events?devices=all&lang=" + encodeURIComponent(i18n.lang) +
    "&ticket=" + encodeURIComponent(ticket) + (resume ? "&last_event_id=" + encodeURIComponent(resume) : ""));
  state.aptEvents = es;
  const on = (kind, fn) => es.addEventListener(kind, (ev) => {
    if (gen !== aptStream.gen || !state.apt || state.apt.uid !== uid || lostView(key)) return; // of an apartment no longer shown, or lost
    if (ev.lastEventId) aptStream.last = { serial: key, id: ev.lastEventId };
    fn(ev);
  });
  es.onopen = () => {
    state.aptEventsOpen = true;
    aptStream.retry = EVENTS_RETRY_MS;
    if (aptStream.lost) MassimoParts.log.apartmentResumed(); // the view of setpoint changes reads what it missed
    aptStream.lost = false;
  };
  // An error, or the end of a stream the server closed (at a change of the apartment's rooms or Cubes), opens a new one with a fresh
  // ticket, which resumes by the last id; the rooms are read again meanwhile, as the poll reads them.
  es.onerror = () => {
    if (gen !== aptStream.gen) return;
    es.close();
    state.aptEvents = null;
    state.aptEventsOpen = false;
    aptStream.lost = true;
    if (scopeApartments()) rereadScope().catch(() => {}); // the server ends a bounded user's streams where its scope changed: who is in is read again
    loadRooms().catch(() => {});
    retryAptEvents(gen);
  };
  // one Cube of the apartment could not be resumed: its rooms are read again, with the others' (the Cubes' own parts have nothing to follow)
  on("resync", () => {
    loadRooms().catch(() => {});
    MassimoParts.log.apartmentResumed();
  });
  // A scoped user has no stream of the Cubes: its own notifications of the apartment's rooms come on this one, as toasts (AP Apartments v1.5,
  // Block 11); for any other the server sends none here, the stream of all Cubes carries them.
  on("notification", (ev) => notifyToast(JSON.parse(ev.data).notification));
  // An apartment's stream has the rooms' events alone: a battery's level, a configuration and the rest that changes what a tile shows,
  // which the rooms' read gives, as a Cube's does; nothing of the Cube's own, and no line of the log, but for its view of setpoint changes.
  on("state", (ev) => {
    const data = JSON.parse(ev.data);
    if (!(data.state && data.state.virtual)) MassimoParts.log.apartmentEvent(data);
    if (data.state) updateDevice(data.state, key, data.cube);
  });
  on("battery", (ev) => {
    const data = JSON.parse(ev.data);
    updateBattery(data, key, data.cube);
  });
  on("config", (ev) => {
    const data = JSON.parse(ev.data);
    if (data.state && !data.state.virtual) updateDevice(data.state, key, data.cube);
    if (data.changed && data.changed.includes("temps")) loadRooms().catch(() => {});
  });
  for (const kind of ["unconfirmed", "clock", "device_forgotten", "device_revived", "disagree", "drift", "wall_reset", "error_reset", "error_watch"]) {
    on(kind, () => loadRooms().catch(() => {}));
  }
}

// --- wiring -----------------------------------------------------------

// langError is the error of the last language load that failed, null
// once one succeeds.
let langError = null;

// changeLanguage loads and applies a language setting; when the language
// cannot be loaded, the page stays in English (in the static English of
// the markup when even English is missing) and the message line says why.
async function changeLanguage(setting) {
  try {
    await setLanguage(setting);
    if (langError) takeBackState($("message"));
    langError = null;
  } catch (e) {
    langError = e;
    showLanguageError();
  }
}

function showLanguageError() {
  showMessage(I18N.en ? t("msg.cannotLoad", { error: langError.message }) : langError.message, false, true);
}

// applyLanguage redraws every text after a change of language.
function applyLanguage() {
  if (I18N.en) applyI18n(document);
  MassimoParts.language(); // the parts draw their texts again (ui/src/shared/lang.ts)
  initHelpSlots();
  applyAppearance();
  MassimoParts.header.render(); // the header's row folded anew for the texts' widths
  renderServerSign();
  MassimoParts.log.selects();
  MassimoParts.log.render(); // the lines shown as the filter matches their texts in the new language
  MassimoParts.log.sign();
  if (MassimoParts.pages.isShown("me")) MassimoParts.notify.render();
  tellWorkerLanguage();
}

// init starts the page once English and the chosen language are loaded.
async function init() {
  state.token = await readToken();
  if (state.maint) MassimoParts.signIn.maintenance("session");
  await oidcReturn(); // login.js: back from a provider's sign-in, before the page reads its address
  const takeMissed = followOtherTabs(); // heard from here on, before anything is read
  loadSettings();
  await changeLanguage(state.settings.lang);
  if (I18N.en) applyI18n(document);
  MassimoParts.language(); // the page's language loaded: the parts drawn as parts.js loaded, before any table had come, draw again in it (ui/src/shared/lang.ts)
  initHelpSlots();
  initAppearance(); // theme.js: the system's changes the appearance follows
  applySettings();
  await takeHandover(); // login.js: opened with a session handed over, asked before anything is read with one
  showMailLink(mailedLink); // login.js: what the link the page was opened by does (boot.js), once its language is loaded
  mailedLink = null;
  window.addEventListener("popstate", () => showMailLink(readMailLink())); // one followed in this page, taken before the pages read the address
  firstLook = checkVersion().catch(() => {});
  await loadMeAndPreferences(); // login.js: who is signed in, or the sign-in dialog, then the user's settings
  if (state.maintShown) return; // the page loads anew once the mode has ended
  settleApartment(); // the apartment chosen last, as the Cube is, for a holder of apartments: its name stored with it, and a read that finds it gone leaves it (apartmentGone)
  // a limited user's page never reads it, nor does one that does not know yet who is in (loadCubes reads it then)
  if (state.me && !cubeless()) state.serial = state.serial || readStored("massimo.serial");
  initRooms();
  window.addEventListener("popstate", () => MassimoParts.pages.showAddress()); // back and forward, a page named in the address bar
  MassimoParts.pages.onView("tiles", homeShown); // Rooms shown from another page polls, its rooms with it
  // under "one" the rooms of the Cube seen last may not be read, its card closed: its log, Cube settings, Week programmes and Room settings read them
  for (const view of ["log", "cube", "programmes", "roomsettings"]) {
    MassimoParts.pages.onView(view, () => {
      // before the Cubes are listed the first refresh reads them, of the Cube an address may name (loadCubes)
      if (!cubeless() && loadsOne() && state.cubes.length && state.serial && !cubeFresh(state.serial)) loadRooms(state.serial).catch(() => {});
    });
  }
  MassimoParts.log.mount(); // the log's page into its section
  initNotify(); // notify.js, before the page the address names is shown
  takeMissed();
  MassimoParts.pages.showAddress(); // the page the address names, the log with its choices
  startPolling(); // only now, beside the first refresh: nothing of the page is read behind the start's card
  loadHomeAddress().then(keepHandover); // header.js: the address at home and the session's handover token, had before the server is lost
  refresh().then((fresh) => {
    if (!fresh) return; // another user signed in meanwhile: their sign-in started the data (login.js afterLogin)
    followStream();
  });
  takeInvitation(); // login.js: an invitation the sign-in's card did not take, for a user signed in already
}

document.addEventListener("DOMContentLoaded", init);
