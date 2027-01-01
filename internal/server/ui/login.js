// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, login: who the page is signed in as (GET
// /api/v1/me), the sign-in dialog in place of the token prompt (a name
// and a password, signed in by OPAQUE so that the password stays in the
// browser, or an API key pasted, and in the app the login by
// fingerprint, and on a server without users the first owner's form,
// its card a part: ui/src/signin/), Log out, hiding what
// the role may not do, the proof of the own password and a password
// registered by OPAQUE (which My profile, ui/src/profile/, sets the own
// password with, and the first owner's form, ui/src/signin/, signs in
// with). Loaded after app.js; api() calls askLogin on a 401, and sends
// only a read again once it is in.
"use strict";

// CAPABILITIES are the server's, in its order (docs/api-v1.md,
// "Authentication"; TestPageCapabilitiesAreTheServers holds them to
// capabilities in internal/server/auth.go); each hides, as a class
// needs-<capability> in the markup, what it alone allows.
const CAPABILITIES = ["read", "preferences", "notifications", "setpoint", "lock", "configure", "rename", "structure", "pair", "discover", "backup",
  "restore", "repair", "guests", "users", "passwords", "roles", "roles.disable", "capabilities", "cubes", "cubes.reboot", "factory.reset", "settings", "update",
  "restart", "reboot", "audit", "auth", "integrations", "apartments", "units.read", "units.control", "backup.server", "backup.retry", "mail"];

// DEFAULT_ROLES are the keys of the six default roles, for a role choice
// that cannot read the roles.
const DEFAULT_ROLES = ["owner", "manager", "operator", "guest", "viewer", "integration"];

// capClass is the class a capability is hidden by: the dot of
// roles.disable becomes a dash.
function capClass(c) {
  return c.replace(".", "-");
}

// hasCap reports whether the signed-in user may do something; outside
// users mode everyone may do everything but set up mail, which the server
// refuses there.
function hasCap(c) {
  const me = state.me;
  if (!me) return true;
  if (me.mode !== "users") return c !== "mail";
  return (me.capabilities || []).includes(c);
}

// canManageUsers: the users routes, with users, guests, passwords, or
// integrations for an integration's users (AP AccessEnds, D46-A).
function canManageUsers() {
  return hasCap("users") || hasCap("guests") || hasCap("passwords") || hasCap("integrations");
}

// hasSystem reports whether the signed-in user sees System settings or
// Maintenance: one of the capabilities of their cards, Cubes, users,
// roles, the Cubes' backups, and the software's update, the server's
// restart, the computer's reboot, the Maintenance card's and the Limits
// card's settings (AP ServerLimits, D6-A) and the server's backups.
function hasSystem() {
  return ["cubes", "pair", "backup", "roles", "capabilities", "auth", "integrations", "apartments", "update", "restart", "reboot", "settings", "backup.server",
    "backup.retry", "mail", "factory.reset"].some(hasCap) || canManageUsers();
}

// hasSettingsPage reports whether the signed-in user may open System
// settings: one of its cards' capabilities, without those only
// Maintenance's cards use (backup, update, restart, reboot, settings).
function hasSettingsPage() {
  return ["cubes", "pair", "roles", "capabilities", "auth", "integrations", "apartments", "mail"].some(hasCap) || canManageUsers();
}

// isSelf reports whether a user is the signed-in one.
function isSelf(name) {
  return !!(state.me && state.me.user && state.me.user.name === name);
}

// roleLabel is a role's display name, the key's translated name, or
// the key.
function roleLabel(key, name) {
  if (name) return name;
  const k = "role." + key;
  const s = t(k);
  return s === k ? key : s;
}

// meToken is the token state.me was read with (loadMe), "" for none: the
// kind of the token the page holds is known only for that one.
let meToken = "";

// tokenAnswered is the bridge's answer to the last token setToken handed
// it, a sign-in's: from contract version 5 {revoked}, the keys and
// sessions left there that the app revoked before it answered (AP
// MobileApp, D67-A); null in a browser.
let tokenAnswered = Promise.resolve(null);

// tokenAnswer is that answer, for My profile, whose keys are read once the
// app has revoked what the sign-in revokes (ui/src/shared/app.ts).
function tokenAnswer() {
  return tokenAnswered;
}

// setToken keeps the page's token, or forgets it with null: in the
// browser's storage, or in the app's where the page runs in the app
// (appBridge, app.js). A token the app could not keep still serves this
// page, and the app asks for a sign-in at its next start. A session that
// a new token replaces is ended at the server once (AP MobileApp, D68-A):
// in a browser here, POST /api/v1/logout with it (endSession), not awaited
// and a refusal ignored, where who is in was read with it and it is a session
// (a key answers 400 there, and one not read yet is left as it is); in
// the app by the bridge's setToken, which holds it. It returns the
// bridge's answer, null in a browser and where the bridge failed, so that
// what reads the session from the app next (login.keep, which the bridge
// answers from the session it holds) waits for it to be kept there.
function setToken(token) {
  if (state.maint) {
    // a maintenance session's: kept for this tab alone, the page's own token untouched
    if (!token) leaveMaintenance(); // app.js
    else maintKeep((state.token = token));
    return Promise.resolve(null);
  }
  const old = state.token;
  state.token = token;
  const b = appBridge();
  if (!b) {
    store("massimo.token", token);
    if (token && old && old !== token && old === meToken && state.me && state.me.token && state.me.token.kind === "session") {
      endSession(old);
    }
    return Promise.resolve(null);
  }
  const answer = Promise.resolve(b.setToken(token)).catch(() => null);
  if (token) tokenAnswered = answer;
  return answer;
}

// takeKeyed takes the session the app made from the login it has just kept
// bound (login.keep(true)'s answer, within contract version 9; AP MobileApp,
// D165-A) in place of the password's session the login was kept with. The
// proof the page kept is dropped first (keyProofAgain, app.js), since it may
// say the login is not bound, and setToken then hands the session to the
// app, whose replace ends the password's at the server (D68-A): the page
// holds the new session before the old one ends, so that a read still under
// way with the old one, refused, is of an earlier sign-in (earlierSignIn,
// app.js), sent again and opening no card. No write is under way meanwhile:
// it comes inside the sign-in, before its card closes, the page signed out
// behind it and its pushes held. It returns setToken's answer.
async function takeKeyed(token) {
  await keyProofAgain();
  return setToken(token);
}

// endSession ends a session at the server that the page does not keep:
// POST /api/v1/logout with it, not awaited and a refusal ignored; nothing
// for no token, which would send the page's own. For a session setToken
// replaces, and for a sign-in's that answered once its opening of the
// sign-in's card had ended (ui/src/signin/Card.tsx; AP AccessEnds, D2),
// so that no live session is left that nobody holds. kept says that the
// app's bridge keeps it, as login.fingerprint keeps its session: where
// the page holds no token, the session having been forgotten meanwhile
// by a sign-out, the bridge is left with none too.
function endSession(token, kept) {
  if (!token) return;
  apiRequest("POST", "api/v1/logout", undefined, { token }).catch(() => {});
  if (kept && !state.token) setToken(null);
}

// sawOpen is set once the page has seen a server without a store ask for
// no key: the sign-in dialog then opens its API-key part, since the only
// way in there is MASSIMO_API_TOKEN (or -token). A server seen open with
// a store gets its owner from the first owner's form, with a password,
// so its later sign-in opens on the password (AP FirstOwner, D42).
let sawOpen = false;

// A sign-in waits for none of its reads to come back in this session:
// askLogin settles before forgetSession raises the session's number, and
// the sign-in reads who is in itself, in the new session, before its card
// closes (finishSignIn), so that a late answer here, which writes
// nothing, leaves who is in to that read.
// loadMe reads who the page is signed in as and applies it; a server
// that refuses opens the sign-in dialog through api(). The page starts
// signed out (index.html), so that no button of the header shows before
// the sign-in; once the server has answered, signed in, open, or not at
// all (a server out of reach shows the page and its message), the page
// shows, unless the sign-in dialog is still open (askLogin). A server
// without users that asks for its owner gets the sign-in card with the
// first owner's form (askLogin "owner"), opened here, after every read
// of who is in, and not waited for: the starts wait for it
// (loadMeAndPreferences), so that nothing of the page is read or shown
// behind it (AP FirstOwner, D27); with asks false the read asks for
// nobody, for the read that follows keeping the server open turned off,
// after which the next load asks (D31, D44).
// A read refused with a 401 opens the sign-in, whose card closes only once
// it has read who is in (finishSignIn): loadMe takes that read in place of
// sending its own again (meAfterSignIn). A read that failed on the way, or
// at the server, tells nothing new: who was in with the token held stays,
// so that nothing drawn for them goes, as the recovery codes My profile
// shows once would (AP SecondFactor, Block 7). An answer or a refusal of
// another token than the page holds by then is not taken (takeMe): who is
// in is read again, each further read needing the token to have changed
// while the one before was out (AP PageLeftovers, Block 11).
async function loadMe(asks = true) {
  const n = MassimoParts.session();
  for (;;) {
    let me = null;
    let overtaken = false;
    try {
      me = await api("GET", "api/v1/me", undefined, undefined, meAfterSignIn);
    } catch (e) {
      overtaken = e.sentWith !== undefined && e.sentWith !== (state.token || "");
      const passing = !e.status || e.status >= 500 || e.status === 429;
      me = passing && meToken === (state.token || "") ? state.me : null;
    }
    if (!MassimoParts.stillSession(n)) return state.me; // who was in before a sign-out: the next sign-in reads who is in, and asks for the owner there
    if (!overtaken && takeMe(me)) break;
  }
  if (asks && MassimoParts.signIn.asksOwner()) askLogin("owner"); // ui/src/signin/store.ts: open, with a store, kept open by nobody, not skipped in this load
  if (!$("login-dialog").open) document.body.classList.remove("signed-out");
  endLoading(); // in the turn the next state is set: the card is open, or the page shows
  return state.me;
}

// loadingNow reports whether the page is still in its loading state
// (index.html, style.css): the mark alone, until who is in is known.
function loadingNow() {
  return document.body.classList.contains("loading");
}

// endLoading ends the loading state, where the page has the next state to
// show: the sign-in's card (askLogin) or the page (loadMe). Idempotent,
// and a late answer after the error showed ends it as well, the error
// going with the state.
function endLoading() {
  document.body.classList.remove("loading");
}

// retryLoading is the error's Retry, which boot.js shows when the server has
// not answered in 15 s: the read of who is in again, under the mark, not
// twice at once; one that hangs again shows the error again after 15 s.
let loadingRetry = false;
async function retryLoading() {
  if (loadingRetry || !loadingNow()) return;
  loadingRetry = true;
  bootError(false); // boot.js
  try {
    await loadMe();
  } finally {
    loadingRetry = false;
  }
}

document.addEventListener("DOMContentLoaded", () => $("boot-retry").addEventListener("click", retryLoading));

// takeMe applies who is in, /me's answer or null for not known, as loadMe
// read it or a sign-in before its card closed (finishSignIn): the token it
// was read with, the server seen open, and what the user may do. An answer
// read with another token than the page holds (readWith, app.js) is nobody's
// here and is not taken; it says whether it took it. An answer that is no
// object has no note and is taken, so that loadMe does not read it for ever.
// What loadMe kept of who was in is of the token held (meToken).
function takeMe(me) {
  if (me && typeof me === "object" && me !== state.me && readWith.get(me) !== (state.token || "")) return false;
  meToken = state.token || "";
  if (me && me !== state.me) refusedView = null; // app.js: read anew, not the one kept through a failed read
  state.me = me;
  if (state.me && state.me.mode === "none") sawOpen = true;
  applyCaps();
  takeOwner(); // before anything of theirs is sent or read
  followScope(); // app.js: the timer for the instant the scope may change, and the user's stays
  if (me && pageStarted && invited) takeInvitation(); // an invitation that waited for who is in
  if (me) providerBack = null; // a way back from a provider is for a sign-in, and someone is in (boot.js)
  if (me) updateDue(); // header.js: for who may install updates, once who is in is known (AP Apartments v1.5, Block 10, part 10a)
  sendWaiting(); // a save may have waited for who is in (userRead)
  return true;
}

// OWNER_KEY is where the browser keeps whose settings and colour schemes it
// holds, as whoIs names the user: one whose settings follow them
// (canSync), named at every write of theirs (markOwner). It outlasts what
// the page forgets of who was in: a reload, a read of who is in that
// failed. A browser with none keeps what it has for whoever is in. taken
// is whose they were as this page last took who is in, "" for nobody.
const OWNER_KEY = "massimo.settings.owner";
const NOBODY = "nobody"; // no whoIs gives it: the name while one user's values replace another's
let taken = "";

// takeOwner follows a user or the server's token taken as in (takeMe), one
// other than the page last took: what the browser keeps of another's
// settings and colour schemes goes (forgetUserSettings, app.js), and what
// the page keeps of them, so that the one in neither sees them nor hands
// them to their account (loadPreferences). The same one read again changes
// nothing, whoever another tab has signed in meanwhile. Nobody known, an
// open server and the maintenance key's session leave all.
function takeOwner() {
  const who = whoIs(state.me);
  if (state.maint || !who || (state.me.mode !== "users" && state.me.mode !== "token") || who === taken) return;
  const owner = readStored(OWNER_KEY);
  const others = !!owner && owner !== who;
  if (others || taken) {
    if (prefsSync.who !== who) forgetChanges(); // the other's marks, read and versions
    prefsSync.held = { ui: null, schemes: null };
    loadCustomSchemes(); // theme.js: the page's are the browser's, not the other's
    applyStoredSettings(); // app.js: and so are its settings, where another tab signed this one in first
  }
  taken = who;
  if (others) {
    store(OWNER_KEY, null);
    forgetUserSettings();
  }
  markOwner();
}

// markOwner names the user whose settings follow them as the browser's,
// before the page writes theirs there. Where it names another, whom another
// tab has signed in, the page's own take the place of all of theirs, so
// that nothing of one stays under the other's name. Another tab hears the
// writes one by one, so the name is nobody's until all are written: none of
// them is taken meanwhile (app.js ownStorage), and a page that ends there
// leaves what the next one in forgets as another's (takeOwner).
function markOwner() {
  if (!canSync()) return;
  const who = whoIs(state.me);
  const owner = readStored(OWNER_KEY);
  if (owner && owner !== who) {
    store(OWNER_KEY, NOBODY);
    const mine = { ...prefsSync.held.ui, ...Object.fromEntries(marked("ui")) };
    if (orderHidden()) delete mine.order; // app.js: the browser's goes, none takes its place
    for (const k of SETTING_KEYS) store("massimo." + k, k in mine ? SETTING_STORE[k](mine[k]) : null);
    store("massimo.schemes", themeState.custom.length ? JSON.stringify(themeState.custom) : null);
  }
  store(OWNER_KEY, who);
}

// signInMe is who is in as the card's last sign-in read it before the
// card closed; null where that read failed. meAfterSignIn answers it to a
// read of who is in that waited for the sign-in (loadMe, the page's start
// and Log out's), in place of a second read, while the page holds the token
// it was read with; else it reads who is in again (api, app.js).
let signInMe = null;

function meAfterSignIn() {
  if (signInMe && readWith.get(signInMe) === (state.token || "")) return Promise.resolve(signInMe);
  return api("GET", "api/v1/me");
}

// applyCaps hides what the signed-in user may not do: the body gets a
// class no-<capability> per capability the user lacks, and the markup
// marks what each one hides with needs-<capability>. Who is in is the
// parts' signal underneath state.me (ui/src/shared/data.ts): the open
// server's warning is drawn from it, and the sign-in card says by it
// whether to ask for the first owner (ui/src/signin/).
function applyCaps() {
  const body = document.body;
  for (const c of CAPABILITIES) body.classList.toggle("no-" + capClass(c), !hasCap(c));
  body.classList.toggle("no-users-admin", !canManageUsers());
  body.classList.toggle("no-sync", !canSync());
  body.classList.toggle("cubeless", cubeless()); // what needs a Cube's route is hidden (needs-cube-route, style.css)
  body.classList.toggle("no-stays", !(state.me && state.me.has_stays)); // My stays is for a user that holds stays
  body.classList.toggle("no-system", !hasSettingsPage());
  body.classList.toggle("no-maint", !hasSystem());
  const pages = MassimoParts.pages;
  if (!pages.mayShow(pages.shown())) pages.showView("tiles", "replace"); // a page the user signed in now may not open
}

// --- the sign-in through a provider (docs/api-v1.md, "Sign-in through OpenID Connect")

// pageBase is the page's own address, without its file, query or
// fragment: the provider sends the browser back to it, and the redirect
// URI is under it.
function pageBase() {
  return new URL(".", location.origin + location.pathname).href;
}

// oidcError is why a sign-in through a provider came back refused, for
// the sign-in card to say; null for none.
let oidcError = null;

// movedSaid is the words of a refusal session_moved, for the sign-in's card
// to say once: the session that was dropped was taken over at the home
// address by an exchange of its handover token (app.js dropRefused; AP
// ServerTrust, Block 17, D63-A). askLogin takes it, and so says it at one opening only.
let movedSaid = "";

// noteMoved keeps text for the card that opens next. A card that is open
// already stays as it is and the words are dropped; they are dropped too
// where a provider's refusal takes the card's line at that opening
// (askLogin).
function noteMoved(text) {
  movedSaid = loginPromise ? "" : text;
}

// oidcLinked is a link of the user's own account come back, for My
// profile (loadProfile, ui/src/profile/send.ts), which sets it back to
// null once taken: {confirm} its code, to show it before it is stored,
// or {error}; null for none.
let oidcLinked = null;

// oidcStep is the step a provider's sign-in came back with in place of a
// session, for the sign-in card to ask (ui/src/signin/); null for none.
let oidcStep = null;

// oidcReturn reads the fragment a provider's sign-in comes back with,
// before the page reads its own (MassimoParts.pages.showAddress): #oidc=<code>,
// traded for the session, or #oidc-error=<reason>; a user who has the
// provider's sign-in ask the second factor gets a pending step in place of
// a session (AP SecondFactor, Block 18): the page then holds no token, so
// that the card shows and asks it (oidcStep); a link's,
// #oidc-link-confirm=<code> or #oidc-link-error=<reason>, opens My
// profile, which shows the link to confirm or says why there is none.
// The fragment goes from the address either way.
async function oidcReturn() {
  const m = /^#oidc(-error|-link-confirm|-link-error)?=([A-Za-z0-9_-]*)$/.exec(location.hash);
  if (!m) return;
  if (m[1] === "-link-confirm" || m[1] === "-link-error") {
    oidcLinked = m[1] === "-link-confirm" ? { confirm: m[2] } : { error: ["taken", "group"].includes(m[2]) ? m[2] : "failed" };
    history.replaceState(null, "", location.pathname + location.search + "#profile");
    return;
  }
  history.replaceState(null, "", location.pathname + location.search);
  if (m[1]) {
    oidcError = m[2];
    return;
  }
  try {
    const session = await apiRequest("POST", "api/v1/login/oidc/finish", { code: m[2], label: appLabel() }, { auth: false });
    if (!session.second) {
      setToken(session.token);
      return;
    }
    oidcStep = session;
    endSession(state.token); // the sign-in replaces the session held, which the card would otherwise not show over
    setToken(null);
  } catch (e) {
    oidcError = "failed";
  }
}

// --- a link from a mail ---------------------------------------------------

// showMailLink shows what the link of token does (ui/src/signin/MailLink.tsx);
// nothing for null. It is not awaited: the sign-in's card may be open behind
// it.
function showMailLink(token) {
  if (token !== null) MassimoParts.signIn.mailLink(token);
}

// --- a session handed over to the home address --------------------------

// takeHandover asks about the session the page was opened with (handedOver,
// boot.js; AP ServerTrust, Block 14, D46-B, D52-A): "Continue as <name>?",
// also where this browser has a session of its own, and only on Continue is
// the token exchanged. The box is asked first whether it would take the token
// (the check, which uses it not up; Block 20): a link it refuses is not asked
// about, the dialog says why instead. A check with no refusal of the box's,
// none at all among them, leaves the question and the exchange as they are. The name only says what is asked: where the server
// answers another user's session, that session is ended and the handover no
// longer works. A session the page held is ended as a new token replaces it.
// A dialog left without the exchange's answer discards the token, so that it
// is not good for its four hours; not one the box does not know, or does not
// take from here, where there is nothing to discard. Nothing in the app,
// which takes its own way home.
async function takeHandover() {
  const link = handedOver;
  handedOver = null;
  if (!link || appBridge()) return;
  let refused = null;
  try {
    await apiRequest("POST", "api/v1/login/handover/check", { token: link.token }, { auth: false });
  } catch (e) {
    if (e.status >= 400 && e.status < 500) refused = e;
  }
  endLoading(); // the question, or the refusal, is the page's next state
  let answered = false;
  await MassimoParts.askHandover(link.user, async () => {
    const made = await apiRequest("POST", "api/v1/login/handover", { token: link.token }, { auth: false });
    answered = true;
    if (!made.user || made.user.name !== link.user) {
      endSession(made.token);
      throw Object.assign(new Error(t("err.handover_gone")), { status: 401 });
    }
    const old = state.token;
    setToken(made.token);
    endSession(old);
  }, refused ? refused.message : "");
  const nothing = refused && (refused.code === "handover_gone" || refused.code === "handover_not_home");
  if (!answered && !nothing) apiRequest("POST", "api/v1/login/handover/discard", { token: link.token }, { auth: false }).catch(() => {});
}

// renderLoginProviders hands the sign-in's card the enabled providers,
// a button each (ui/src/signin/Card.tsx); none in the app, whose WebView
// the providers refuse.
async function renderLoginProviders() {
  const list = await loadLoginProviders(); // providers.js
  MassimoParts.signIn.providers(appBridge() ? [] : list, providersUI.removed);
}

// startProvider starts a sign-in through a provider and answers the
// provider's page to go to, which the sign-in's card opens only while the
// opening its button was pressed in is still the card's (AP AccessEnds,
// Block 1); its refusal is thrown, for the card to say under the
// providers' buttons.
async function startProvider(key) {
  const started = await apiRequest("POST", "api/v1/login/oidc/" + encodeURIComponent(key), { redirect: pageBase() }, { auth: false });
  return started.url;
}

// takeProviderBack hands the way back from a provider (boot.js providerBack)
// to the sign-in's card, once; null for none.
function takeProviderBack() {
  const back = providerBack;
  providerBack = null;
  // a confirm code is sent as the card takes it: such a way back is not carried on
  if (back) carried.back = back.confirm ? null : back;
  return back;
}

// --- an invitation in the address ---------------------------------------

// pageStarted is true once the page's start is over (app.js init), from when a
// link opened on the page is acted on at once.
let pageStarted = false;

// takeInvited hands the invitation held to the sign-in's card, which then holds
// it in its fields alone; null for none.
function takeInvited() {
  const inv = invited;
  invited = null;
  // a link is a newer word than a way back from a provider (boot.js)
  if (inv) carried = { invited: inv };
  return inv;
}

// carried is what the sign-in's card took of an invitation and of a way back
// from a provider and has signed nobody in with yet, in memory alone.
let carried = {};

// forgetStep forgets the pending step, in the tab's storage (boot.js) and as
// a way back the card took: the step is signed in, left or gone.
function forgetStep() {
  takeStep(); // boot.js
  if (carried.back) carried.back = null;
}

// keepForReload puts an invitation or a way back from a provider that the
// page holds in memory alone back where the next load reads it, right before
// the page loads anew at the end of the maintenance mode: the link's fragment
// into the address, in the history entry it came in, which the load reads and
// strips at once (boot.js readInvite); of a way back the step's id where this
// tab keeps it across a load (keepStep), with the address's word, unless its
// confirm code has been sent already. Nothing held: the address is left.
// Answers what takes both back, for a page that lives on (app.js), null for
// nothing done; what is held in memory stays.
function keepForReload() {
  const inv = invited || carried.invited;
  const back = providerBack || carried.back;
  let fragment = "";
  if (inv) {
    fragment = new URLSearchParams(inv.code === null ? { user: inv.user } : { invite: inv.code, user: inv.user }).toString();
  } else if (back && back.pending && keepStep(back.pending)) {
    if (back.confirm) fragment = "invite-back=" + back.confirm;
    else if (back.error) fragment = "invite-back-error=" + back.error;
  }
  const was = location.href;
  if (fragment) history.replaceState(history.state, "", location.pathname + location.search + "#" + fragment);
  const stored = !inv && back && back.pending;
  // a new page that comes late reads the id after it was taken back below: kept once more as this one goes, while it is still held
  if (stored) {
    window.addEventListener("pagehide", () => {
      const held = providerBack || carried.back;
      if (held && held.pending === back.pending) keepStep(back.pending);
    }, { once: true });
  }
  if (!fragment && !stored) return null;
  return () => {
    if (fragment) history.replaceState(history.state, "", was);
    if (stored) takeStep();
  };
}

// invitationArrived acts on a link opened on a page that runs already (boot.js
// readInvite): an open card takes it, a page whose start is not over leaves it
// to the start (takeInvitation).
function invitationArrived() {
  if (loginPromise) MassimoParts.signIn.invite(); // ui/src/signin/store.ts
  else if (pageStarted) takeInvitation();
}

// accepting is true while the sign-out for an accepted invitation runs: its
// dialog for unsaved settings may hold it, and a read of who is in meanwhile
// asks nothing.
let accepting = false;

// takeInvitation acts on an invitation the card has not taken, once who is in
// is known: a user signed in is asked whether to sign out and accept it, and No
// forgets it; a server without users, or one that asks nobody to sign in, has
// no account it could be for, so it is forgotten. Where who is in is not known,
// it waits for the read that says it (takeMe), or for the card the next refusal
// opens (askLogin). Called at the end of the page's start, by a link opened
// later, and by a read of who is in after the start.
function takeInvitation() {
  pageStarted = true;
  if (!invited || loginPromise || accepting) return;
  const me = state.me;
  if (!me) return;
  // no users, or the invited user signed in already: nothing to sign out for
  if (me.mode !== "users" || !me.user || me.user.name === invited.user) {
    invited = null;
    MassimoParts.closeInvitation(); // an earlier link's question
    return;
  }
  // after what runs now: a change of page closes a question
  setTimeout(() => {
    if (!invited || loginPromise || accepting) return;
    MassimoParts.askInvitation(me.user.display_name || me.user.name, () => logout(true), () => {
      invited = null;
    });
  });
}

// --- the sign-in dialog -----------------------------------------------

let loginPromise = null;

// startWaits counts the starts that wait for who is in, the page's own
// and Log out's (loadMeAndPreferences): each goes on by itself after a
// sign-in, with the settings, the data and the stream, so the dialog
// starts nothing beside it (afterLogin), which would start the page twice.
let startWaits = 0;

// loadMeAndPreferences reads who is in, through the sign-in dialog where
// the server asks for one, and through the first owner's card where the
// server asks for its owner (loadMe), then the user's settings from the
// server; once both have settled, a card closed on a sign-in or a new
// owner meanwhile empties its secret fields (MassimoParts.signIn.settled,
// AP LooseEnds, D13, D41-A).
async function loadMeAndPreferences() {
  startWaits++;
  try {
    await loadMe();
    if (loginPromise) await loginPromise; // the first owner's card: created, skipped or turned to a sign-in
  } finally {
    startWaits--;
  }
  try {
    await loadPreferences();
  } finally {
    MassimoParts.signIn.settled(); // the first reads after a sign-in of the card settled: its secrets go (ui/src/signin/)
  }
  MassimoParts.notify.renew(); // ui/src/notify/: subscribed again where the server's push key is new
}

// whoIs names who the page is signed in as, from /me: a user by name,
// else the mode (the server's token, an open server); "" before the
// server has said.
function whoIs(me) {
  if (!me) return "";
  return me.user ? "user:" + me.user.name : "mode:" + me.mode;
}

// holdPushes takes the settings pushes that wait for their second
// (schedulePreferences, MassimoParts.notify's save) as the sign-in of
// askLogin opens, so that none goes out under whoever signs in;
// resumePushes schedules them again, where the card is dismissed or
// nobody was signed in before it (the same user's sign-in judges them
// first: settleSignIn). It takes what waits for its second and, of each
// preference of which a read of the settings under way notes a change or
// judges a held one, that one too: the read, answering while the card is
// open, neither judges nor sends what the card holds, and the browser
// keeps its values of those names over the answer. A preference the card
// does not hold stays the read's. Where the page knows nobody (the read of
// who is in failed, its card dismissed), it takes no waiting push, which it
// could neither judge nor give back (canSync): one that waits behind the
// settings' refused save goes at once, and the page says it was not saved
// (AP PageLeftovers, Block 9).
function holdPushes() {
  const prefs = new Set(state.me ? takeScheduled() : []);
  for (const read of prefsReads) {
    for (const key of ["ui", "schemes"]) if (read[key].size || (read.mark && read.mark[key])) prefs.add(key);
  }
  tellReads(prefs);
  return { prefs: [...prefs], notify: MassimoParts.notify.takeSave() };
}

// tellReads tells every read of the settings under way what the sign-in
// card holds of the preferences given: the names changed against what
// holds, which the read lays over its answer and neither judges nor sends.
function tellReads(prefs) {
  const card = {
    ui: prefs.has("ui") ? Object.keys(settingChanges()) : [],
    schemes: prefs.has("schemes") ? Object.keys(heldSchemeChanges()) : [],
  };
  for (const read of prefsReads) {
    read.card = card;
    read.ui.clear();
    read.schemes.clear();
  }
}

// sendAgain takes up a preference whose save, sent as the page was hidden
// (flushPreferences), failed: the open sign-in card of its user holds it, as
// holdPushes would have, so that it neither goes while the card is open nor
// under whoever signs in; else it is scheduled.
function sendAgain(key) {
  const ask = loginPromise && loginPromise.ask;
  if (!ask || ask.was !== whoIs(state.me)) {
    schedulePreferences(key);
    return;
  }
  const prefs = new Set(ask.held.prefs).add(key);
  ask.held.prefs = [...prefs];
  tellReads(prefs);
}

function resumePushes(held) {
  for (const key of held.prefs) schedulePreferences(key);
  if (held.notify) MassimoParts.notify.save(); // ui/src/notify/
  if (heldNow && state.token) loadPreferences(); // what a read handed on to a sign-in that did not come
}

// settleSignIn follows a sign-in of askLogin after a 401, before the
// reads that waited for it are sent again. Where it is of was, who was
// signed in, the session merely expired: the drafts stay, and the changes
// the pushes held are judged by the settings' read that follows
// (heldNow, loadPreferences; AP SteadyTests v2.5, Block 18), which sends
// each that may go. Where it is another's, or /me cannot be read, the page
// forgets the one who was, as a sign-out does (forgetSession), and drops
// the pushes held: the next user neither sees nor saves nor receives
// anything of the last. A sign-in that nobody was signed in before has
// nothing to forget. known is who is in as the sign-in read it already
// (the API key's way reads it with the key first, AP LooseEnds, D43), so
// that it is not read twice; undefined reads it. It answers who is in as
// known or read here, for finishSignIn to take before the card closes:
// null where the read failed, undefined where nothing was read. The same
// user is taken here already, so that their saves go even where the card
// was closed meanwhile (userRead).
async function settleSignIn(was, held, known) {
  const token = state.token; // the sign-in's, which who is in is read with
  if (!was) {
    resumePushes(held);
    return known;
  }
  let me = known === undefined ? null : known;
  if (known === undefined) {
    try {
      me = await apiRequest("GET", "api/v1/me");
    } catch (e) {
      // not known: forgotten, to be safe
    }
  }
  if (whoIs(me) === was) {
    const mark = markOf(was, held);
    heldNow = joinMarks(heldNow, mark); // judged by the settings' read after the sign-in (loadPreferences)
    // a card closed meanwhile has had its pushes go (resumePushes): they keep their marks
    if (loginPromise && loginPromise.ask.held === held) unmarkHeld(held);
    if (state.token === token) takeMe(me); // not where another way has set a token meanwhile
    return me;
  }
  await forgetSession(canSync(), !!whoIs(me));
  return me;
}

// forgetSession forgets on the page all that was of whoever was signed
// in, for a sign-out (logout) and for another user's sign-in after a 401
// (settleSignIn) alike: who is in, for the plain code and the parts in
// one turn, with the parts' forms, drafts and answers still on their way
// (MassimoParts.signedOut), the settings that followed the user, where
// they did (forgetUserSettings, app.js), every line the plain scripts
// wrote, an error, a success and a state (forgetLines, components.js; and
// the writes not sent, forgetNotSent, app.js), the House's panel, the
// stream, the Cubes' data and the toast; the page shows the tiles. All of it before
// the signed-out language's table is awaited, which comes last (UiParts
// D211), so that nothing of the user who left is drawn, sent or read
// meanwhile, nor shown (applyLanguage, after it, needs no page of the
// user's). Who is in is read again after it. A change still waiting to be
// sent is dropped with the settings it is of: sent later it would take what
// the browser holds then, and empty the user's on the server. It is said
// not saved, except where another user is known to be signed in (another).
async function forgetSession(synced, another = false) {
  state.me = null;
  const unsent = takeScheduled(); // before anything is forgotten: nothing sends them from here on
  followScope(); // app.js: no timer for the user who left
  const rule = MassimoParts.notify.takeSave(); // a notification rule's too, which signedOut would drop without a word
  if (rule && !unsent.length) prefsSync.who = MassimoParts.notify.rulesWhose(); // whose line it is (dropOthers)
  MassimoParts.signedOut(); // the session's number first, then every region's forgetting; who is in is null already (state.me is the parts' signal)
  const language = synced ? forgetUserSettings() : null; // applied at once, its language's table awaited below
  if (synced) store(OWNER_KEY, null); // what is chosen from here on is nobody's: the next to sign in keeps it
  taken = "";
  prefsSync.held = { ui: null, schemes: null }; // the settings and schemes that held were the user's who left
  if (!state.maint) store(HELD_KEY, null); // and what a page left with the card open kept of them
  store("massimo.aptName", null); // the apartment's name goes with the user; its choice (the uid) stays, as the Cube's does
  store("massimo.scopedApt", null); // a user bounded by a stay keeps nothing for the next (app.js SCOPED_APT)
  store("massimo.scopedAptName", null);
  heldNow = null; // and what a sign-in on this page held of them
  forgetChanges();
  forgetLines(); // what the lines said is of the user who left, a success's time too, which runs only while its line is seen
  forgetNotSent();
  state.homeAddress = ""; // header.js loadHomeAddress: read anew at the next sign-in
  dropHandover(); // header.js: the handover token of the session that ended
  MassimoParts.rooms.dropHouses(); // every view's, the one left among them
  MassimoParts.rooms.forgetRow();
  clearToasts(); // components.js: nothing a message says of the user who left stays, one that would stay until closed neither
  closeEvents();
  clearCubeData(); // app.js: nothing of this session behind the sign-in; the poll stops
  MassimoParts.pages.showView("tiles", "replace");
  await language;
  if ((!unsent.length && !rule) || another || state.me) return;
  const said = showMessage(t("prefs.saveFailed", { error: t("api.notSent") }), false);
  for (const key of unsent.length ? unsent : ["ui"]) prefsSync.failed[key] = said; // taken back for another user (dropOthers)
}

// --- the login by fingerprint in the app (docs/app.md, "The login by fingerprint")

// appLogin is the bridge's login by fingerprint where the page runs in
// an app that has it (contract version 2), else null.
function appLogin() {
  const b = appBridge();
  return b && b.login && typeof b.login.status === "function" ? b.login : null;
}

// appConnect is the bridge's way back to the app's servers, else null.
function appConnect() {
  const b = appBridge();
  return b && typeof b.connect === "function" ? () => b.connect() : null;
}

// appServerSettings is the bridge's way to this server's settings on the
// app's own page, and appAppSettings to the app's settings there (☰'s two
// entries, contract version 5; AP MobileApp, D73-A), else null: the page
// passes no id and reads nothing of them.
function appServerSettings() {
  const b = appBridge();
  return b && typeof b.openServerSettings === "function" ? () => b.openServerSettings() : null;
}

function appAppSettings() {
  const b = appBridge();
  return b && typeof b.openAppSettings === "function" ? () => b.openAppSettings() : null;
}

// askLogin opens the sign-in dialog and resolves true once a session or
// a key is in, false when the dialog was dismissed. While it is open the
// page is signed out: the body's class signed-out hides all of it but the
// dialog, which holds the logo and the version, centred in the window
// (style.css). The dialog is the skeleton's; its card is a part
// (ui/src/signin/), handed the way to open on and the sign-in it
// answers: it empties its fields, chooses the way and gives the focus as
// it draws the opening, and each of its ways goes on to finishSignIn.
// With on "owner" it opens the card with the first owner's form, on a
// server without users (loadMe), where nothing was refused: nobody was
// signed in, no write was refused, so nothing is held, dropped or said
// not sent, and no provider is read (AP FirstOwner). A refusal while the
// first owner's form is shown means the server has users now: the card
// turns to the sign-in, the same opening (D15): it keeps the owner's ask,
// nobody before it and nothing held, and notSentNow is not reset at the
// owner's opening nor at the turn. That is right at a start and after a
// sign-out, where nothing of the page ran behind the card. An opening on
// a running page (the banner, ☰ and Users, by the user's word; a read of
// who is in) leaves the page standing still behind the card: the page's
// poll stopped and its stream closed (connectEvents opens none
// meanwhile, a restart's end included), both started again where the
// card is left with nobody signed in (AP FirstOwner, D35). What a region
// follows by itself goes on (the log's own poll of All Cubes, an update
// or a restart being followed): a read of theirs refused while the owner
// is being made waits for the sign-in the creation ends in and is sent
// again, so it does no harm. Its turn to the sign-in
// answers what the open page had under way as a refused request's sign-in
// does: who was in (the open server), the pushes held, the setpoints
// still waiting dropped, only the writes it answers said not sent. Each
// opening's ask is closed once: its end (done, finishSignIn) does nothing
// for an ask that was closed already, a late way's answer after the card
// was dismissed or opened anew.
function askLogin(on) {
  if (state.maintShown) return Promise.resolve(false); // the maintenance card stands in the sign-in's place
  if (loginPromise) {
    if (on !== "owner" && MassimoParts.signIn.toSignIn()) {
      const ask = loginPromise.ask;
      if (ask.still) {
        notSentNow = false; // app.js: only the writes this sign-in answers
        ask.was = whoIs(state.me);
        ask.held = holdPushes();
        dropPendingSetpoints(); // rooms.js
      }
      renderLoginProviders();
    }
    return loginPromise;
  }
  const owner = on === "owner";
  const still = owner && !startWaits; // on a running page: the page stands still behind the card
  if (still) {
    if (state.pollTimer) clearInterval(state.pollTimer);
    state.pollTimer = null;
    closeEvents(); // app.js
  }
  if (!owner) notSentNow = false; // app.js: only the writes this sign-in answers
  const was = owner ? "" : whoIs(state.me); // a 401 while signed in: the drafts stay for this user alone (settleSignIn)
  const held = owner ? { prefs: [], notify: false } : holdPushes();
  if (!owner) dropPendingSetpoints(); // rooms.js
  let made = null;
  loginPromise = new Promise((resolve) => {
    const dlg = $("login-dialog");
    // the API key's form where a server without a store was seen, whose
    // only way in is MASSIMO_API_TOKEN (AP FirstOwner, D42)
    const way = owner ? "owner" : sawOpen ? "key" : "password";
    // an invitation is for a server with users: the card's one-time code takes it (open), another card drops it
    if (owner || sawOpen) invited = null;
    // a provider's refusal under the providers' buttons
    let said = "";
    if (!owner && oidcError) {
      const key = "login.oidcError." + oidcError;
      said = t(key) === key ? t("login.oidcError.failed") : t(key);
      oidcError = null;
    }
    if (!owner && !said) said = movedSaid;
    movedSaid = ""; // said once: at this opening alone
    const done = (ok) => {
      if (ask.closed) return; // closed already: a late answer closes nothing of a later opening
      ask.closed = true;
      carried = {};
      dlg.onclose = null;
      if (dlg.open) dlg.close();
      MassimoParts.signIn.closed(ok); // ui/src/signin/: on a success the card's secrets go once the reads after it settle
      document.body.classList.remove("signed-out");
      loginPromise = null;
      resolve(ok);
    };
    // dismissed: the pushes held go as they would have (the dialog's close, and Skip for now); a running page stood
    // still behind the card goes on
    const dismiss = () => {
      if (ask.closed) return;
      resumePushes(ask.held);
      done(false);
      if (still) {
        startPolling(); // app.js
        connectEvents();
      }
    };
    const ask = { was, held, done, owner, still, dismiss, closed: false };
    made = ask;
    MassimoParts.signIn.open(way, said, ask); // the fields emptied, the way chosen, the lines cleared, the switch off
    MassimoParts.closeInvitation(); // its question was of the session that has ended: the card just opened took the invitation
    if (!owner) renderLoginProviders();
    if (!owner && oidcStep) {
      MassimoParts.signIn.providerStep(oidcStep);
      oidcStep = null;
    }
    const back = owner ? null : takeProviderBack();
    if (back) MassimoParts.signIn.providerBack(back);
    MassimoParts.signIn.readApp(); // the app's login by fingerprint, as login.status() answers, not awaited (ui/src/shared/app.ts)
    // the close event comes a frame after the close: heard with the dialog open, it is the card's before, closed
    // and opened anew meanwhile, and dismisses nothing (lateClose, ui/src/shared/dialog.tsx)
    dlg.onclose = () => {
      if (!dlg.open) dismiss();
    };
    document.body.classList.add("signed-out");
    MassimoParts.house.signInAsked(); // a modal dialog would hold the card inert (ui/src/house/)
    endLoading(); // the card is the next state, shown in this turn
    // Not modal: the page behind is empty, and a modal dialog makes the
    // rest of the document inert, where a password manager draws its
    // choices, which then take no click. The card gives the focus to the
    // first field of the form shown in the drawing that follows.
    dlg.show();
  });
  loginPromise.ask = made; // the opening a later refusal turns
  return loginPromise;
}

// finishSignIn follows a sign-in of the card, by the password, a key or
// the fingerprint, once its token is set (ask, the sign-in askLogin
// opened): the sign-in settled (the same user goes on, another starts
// anew), who is in read and taken, the dialog closed, askLogin answered,
// and the page started where no start waits for who is in. Who is in is
// known before the card closes, on a running page and at a start alike
// (AP SteadyTests, D71-A): the page shows no moment in which the card has
// closed and nobody is known, when a "Mark seen" would go to the browser
// instead of the user's record, My profile and Notifications would stay
// unread, and a page a capability gates would read as allowed. It is read
// once: as the sign-in read it already (me, the key's way; settleSignIn,
// for a sign-in after another's), else here, without asking for a sign-in
// on a refusal, which would wait for this very card; a start that waited
// for the sign-in takes it (meAfterSignIn). A read that failed closes the
// card as before, and who is in is read once it has closed (afterLogin),
// through api, whose 401 opens the sign-in anew. The first owner's
// opening reads who is in by loadMe, so that the page shows the owner at
// once and not the open server for a moment, and Create the owner turns
// until then (AP FirstOwner); on a running page the page it was opened on
// is shown again, read anew under the owner (D37). An ask closed
// meanwhile (dismissed, or ended by another way) is left as it is:
// nothing is closed, taken or started twice. It reports whether it ended
// the ask.
async function finishSignIn(ask, me) {
  if (ask.closed) return false;
  let who = await settleSignIn(ask.was, ask.held, me);
  if (ask.closed) return false;
  if (ask.owner) {
    await loadMe();
    who = state.me;
  } else if (who === undefined) {
    try {
      who = await apiRequest("GET", "api/v1/me");
    } catch (e) {
      who = null; // read again once the card has closed (afterLogin, the start's loadMe)
    }
  }
  if (ask.closed) return false;
  if (who && !ask.owner) takeMe(who);
  signInMe = who;
  takeStep(); // boot.js: signed in, no way back is waited for
  ask.done(true);
  if (!startWaits) {
    afterLogin(!who && !ask.owner);
    if (ask.still) MassimoParts.pages.showView(MassimoParts.pages.shown(), "replace"); // the page it was opened on, read anew
  }
  return true;
}

// --- the sign-in by OPAQUE (docs/api-v1.md, "The sign-in by OPAQUE") ----
//
// The client's loading (opaqueModule), its key stretching (keyStretching)
// and NO_KE3 are components.js', which the connect page's password ask
// shares (AP MobileApp, D162-A).

// signIn signs in, without a token and without the dialog's retry, and
// returns the session, or with the purpose "proof" a proof of the
// password; the answer's error is thrown. The password stays in the
// browser: the client runs OPAQUE and the server sees none of it. Where
// it does not open the server's answer and the server still takes the
// password sign-in, that follows, for a user still of version 1, with
// the purpose too (AP KeyLife v1.3, D31-A): the proof the password's
// asks take (MassimoParts.askPassword). For a user with a second factor
// the server answers a pending step in place of either, and second, given
// the step, asks for its code and answers what the server then gave, null
// where the user left (secondStep; AP SecondFactor v1.4, Block 6); without
// second the page's dialog asks (MassimoParts.askCode). A user whose role
// requires a factor and who has none gets the step that sets one up (second
// "enrol", Block 8), which second takes the same way.
async function signIn(user, password, purpose, second) {
  const opaque = await opaqueModule();
  const start = opaque.client.startLogin({ password });
  const started = await apiRequest("POST", "api/v1/login/start", { user, ke1: start.startLoginRequest, purpose }, { auth: false });
  const done = opaque.client.finishLogin({
    clientLoginState: start.clientLoginState,
    loginResponse: started.ke2,
    password,
    keyStretching: keyStretching(started.ksf),
  });
  if (done) return secondStep(await apiRequest("POST", "api/v1/login/finish", { login: started.login, ke3: done.finishLoginRequest, label: appLabel() }, { auth: false }), second);
  if (!started.v1) {
    // With the password sign-in off, a password of version 1 is no longer
    // checked: the refusal says so (passwordOff), for the password's ask
    // to name the way out (AP KeyLife v1.3, Block 9).
    try {
      return await apiRequest("POST", "api/v1/login/finish", { login: started.login, ke3: NO_KE3 }, { auth: false });
    } catch (e) {
      if (e && typeof e === "object") e.passwordOff = true;
      throw e;
    }
  }
  // The password sign-in takes the start over, so that the attempt counts
  // once; a user still of version 1 is upgraded at once, but for a proof.
  if (purpose) return secondStep(await apiRequest("POST", "api/v1/login", { user, password, login: started.login, purpose, label: appLabel() }, { auth: false }), second);
  const session = await secondStep(await apiRequest("POST", "api/v1/login", { user, password, login: started.login, label: appLabel() }, { auth: false }), second);
  if (session.upgrade) await upgradePassword(session, password);
  return session;
}

// appLabel is the label the app's short agent gives a session its
// password or code made, the same as the label of its logins by fingerprint
// (MainActivity.agent: "Massimo/<version> (Android <release>; <model>)"):
// the part of the User-Agent before the WebView's own, which the server
// would cut mid-word at 64 bytes. Undefined in a browser, whose sessions
// take the server's cut of the User-Agent (AP MobileApp v1.7, D190-B).
function appLabel() {
  if (!appBridge()) return undefined;
  const ua = navigator.userAgent;
  if (!ua.startsWith("Massimo/")) return undefined;
  const at = ua.indexOf(" Mozilla/");
  return at > 0 ? ua.slice(0, at) : undefined;
}

// signInWithCode signs in with a one-time code in place of a password
// (docs/api-v1.md, "Signing in with a one-time code"): the server answers
// the first of the steps, which second asks as signIn's.
async function signInWithCode(user, code, second) {
  return secondStep(await apiRequest("POST", "api/v1/login/code", { user, code, label: appLabel() }, { auth: false }), second);
}

// passwordAtStep sets the password a pending step asks for, kept in the
// browser as registerPassword keeps it, and answers what follows: the next
// step, or the session.
async function passwordAtStep(pending, password) {
  const opaque = await opaqueModule();
  const reg = opaque.client.startRegistration({ password });
  const send = (body) => apiRequest("POST", "api/v1/login/second", { pending, ...body }, { auth: false });
  const answer = await send({ request: reg.registrationRequest });
  const done = opaque.client.finishRegistration({
    clientRegistrationState: reg.clientRegistrationState,
    registrationResponse: answer.response,
    password,
    keyStretching: keyStretching(answer.ksf),
  });
  return send({ record: done.registrationRecord, ksf: answer.ksf });
}

// secondStep is a sign-in's answer, or where it is a pending step what its
// steps gave: second asks them. A step the user left throws an error that
// says so, its cancelled true.
async function secondStep(answer, second) {
  if (!answer || !answer.second) return answer;
  const passed = await (second || MassimoParts.askCode)(answer);
  if (passed) return passed;
  throw codeCancelled();
}

// codeCancelled is the error of a code asked for and not given, its
// cancelled true.
function codeCancelled() {
  const e = new Error(t("second.cancelled"));
  e.cancelled = true;
  return e;
}

// upgradePassword moves a user of version 1 to version 2 right after its
// password sign-in: the password registered by OPAQUE in the browser and
// set with the one-time proof the sign-in answered, so that it crosses
// no more. A failure leaves the user of version 1, and the next sign-in
// tries again.
async function upgradePassword(session, password) {
  const name = session.user.name;
  try {
    const body = await registerPassword(name, password, session.token);
    body.proof = session.upgrade;
    await apiRequest("PUT", MassimoParts.accountPath(name, "", true), body, { token: session.token });
    session.user.auth_version = 2;
  } catch (e) {
    // still of version 1
  }
}

// registerPassword makes a password of version 2 for a name, the password
// kept in the browser: the server answers the client's registration
// request, and the client's record comes back as the fields that set it,
// {record, ksf}, for POST /api/v1/users or PUT /api/v1/users/{name}. A
// token given is the one asked with, else the page's.
async function registerPassword(name, password, token) {
  const opaque = await opaqueModule();
  const reg = opaque.client.startRegistration({ password });
  const path = MassimoParts.accountPath(name, "/register", !!token);
  const request = { request: reg.registrationRequest };
  const answer = token ? await apiRequest("POST", path, request, { token }) : await api("POST", path, request);
  const done = opaque.client.finishRegistration({
    clientRegistrationState: reg.clientRegistrationState,
    registrationResponse: answer.response,
    password,
    keyStretching: keyStretching(answer.ksf),
  });
  return { record: done.registrationRecord, ksf: answer.ksf };
}

// currentPassword proves the current password for one's own change: for a
// user of version 2 a proof from a sign-in by OPAQUE, which keeps it in
// the browser, for one still of version 1 the password itself; a user with
// a second factor, of either version, gets the proof, after its code. With
// the password sign-in off, a password of version 1 gets no proof: it goes
// with the change itself, the app's code beside it (AP SecondFactor,
// D66-A), asked in the dialog with no pending step.
async function currentPassword(user, password) {
  if (user.auth_version !== 2 && !user.second_factor) return { current_password: password };
  try {
    return { proof: (await signIn(user.name, password, "proof")).proof };
  } catch (e) {
    if (!e.passwordOff || user.auth_version === 2) throw e;
  }
  const typed = await MassimoParts.askCode({ second: "totp", pending: "", expires_at: "", recovery_left: 0 });
  if (!typed) throw codeCancelled();
  return { current_password: password, code: typed.code };
}

// afterLogin reads who is in, unless read is false (the sign-in read it
// before its card closed, finishSignIn; read is true only where that read
// failed), and starts the poll, the stream and the
// data again, for a sign-in that no start waited for: a session that
// ended while the page ran, a key pasted, the first owner. A write that
// was not sent while the sign-in was open (notSent, app.js) and said so
// on the page's message line, which the reload of the data clears, is
// said there again, where the reload left the line empty. Once who is in
// and the settings are read, answered or failed, the card empties its
// secret fields (MassimoParts.signIn.settled, AP LooseEnds, D13, D41-A).
function afterLogin(read = true) {
  const said = notSentSaid();
  (read ? loadMe() : Promise.resolve())
    .then(loadPreferences)
    .finally(() => MassimoParts.signIn.settled()) // the first reads after the sign-in settled: the card's secrets go (ui/src/signin/)
    .then(() => {
      settleApartment(); // app.js: the apartment chosen last, for a holder of apartments and read, as the page's start settles it
      MassimoParts.notify.renew(); // ui/src/notify/
      startPolling(); // app.js: stopped where another user's sign-in forgot the session
      loadHomeAddress().then(keepHandover); // header.js
      closeEvents(); // app.js: a stream left open is the session's before; the load opens this one's
      refresh().then((fresh) => {
        if (!fresh) return; // answered after the session ended: the next sign-in starts the data again
        if (said && $("message").classList.contains("hidden")) showMessage(said, false);
        return followStream();
      });
    });
}

// notSentSaid is the page's message line's text where it says that a
// write was not sent during this sign-in (notSentNow, app.js), else "".
function notSentSaid() {
  const msg = $("message");
  const text = msg.classList.contains("hidden") ? "" : msg.textContent;
  const said = notSentNow && saysNotSent(text) ? text : "";
  notSentNow = false;
  return said;
}

// logout ends the session (an API key is only forgotten), clears what
// the page loaded of the Cubes and asks who is there again; where a
// settings form has changes not saved, which it drops, it asks first.
// The settings that followed the user go with it: a change still waiting
// is sent under the user's token first (none while userRead says no, and
// none more once another token is held), then the browser forgets the
// user's values and schemes and keeps what is kept for this device only, so
// that the next to sign in neither sees them nor hands them to its own
// account, as loadPreferences would hand over what a server lacks
// (forgetSession). Neither request asks for a sign-in. In the app
// (appConnect) the app's list shows once the session is ended and
// forgotten, in place of this server's sign-in card (AP MobileApp, Block
// 20), the bridge told first that the page holds no token; where the app
// does not take the page there, the card shows, as in a browser. With
// toAccept, for an invitation the user accepts, the card shows here in the
// app too, to take it; where the user stays, the invitation is forgotten.
async function logout(toAccept = false) {
  if (!toAccept) invited = null; // a sign-out of the user's own leaves no invitation for the card it opens
  providerBack = null;
  carried = {};
  takeStep(); // boot.js
  accepting = toAccept;
  try {
    await signOut(toAccept);
  } finally {
    accepting = false;
  }
}

// signOut is logout's way out.
async function signOut(toAccept) {
  // a settings form with changes not saved: the page's dialog lists them and asks first (ui/src/leaving/)
  if (!(await MassimoParts.leaving.signOut())) {
    if (toAccept) invited = null;
    return;
  }
  const me = state.me;
  const synced = canSync();
  const token = state.token;
  // what is not read, or not of a read token, stays and is said not saved (forgetSession)
  if (userRead() && prefsSync.read) {
    const waiting = new Set(takeScheduled());
    for (const key of ["ui", "schemes"]) {
      if (!waiting.has(key) && prefsSync.leaving[key]) continue; // on its way since the page was hidden
      const patch = preferencePatch(key); // what waits, and what is under way and may not have arrived
      if (!patch) continue;
      if (state.token !== token) {
        prefsSync.keys.add(key); // a sign-in during the save before: not sent under it, and said so (forgetSession)
        continue;
      }
      await apiRequest("PATCH", "api/v1/me/preferences/" + key, patch).catch(() => {});
    }
  }
  await MassimoParts.notify.sendNow(); // ui/src/notify/: a notification rule changed in the last second, the same way (D205)
  if (me && me.mode === "users" && me.token && me.token.kind === "session") {
    try {
      await apiRequest("POST", "api/v1/logout");
    } catch (e) {
      // the session may be gone already
    }
  }
  const told = setToken(null);
  await forgetSession(synced);
  const back = toAccept ? null : appConnect();
  if (back) {
    await told; // the app holds no session of the page's before its list shows
    if (await back().then(() => true, () => false)) return;
  }
  await loadMeAndPreferences();
  settleApartment(); // app.js
  startPolling();
  refresh().then((fresh) => fresh && followStream());
}

// --- the user's settings on the server ---------------------------------

// hasPreferences says whether the server keeps preferences for who is in:
// a user with the capability.
function hasPreferences() {
  const me = state.me;
  return !!(me && me.mode === "users" && me.user && hasCap("preferences"));
}

// canSync reports whether the settings follow the signed-in user: as
// hasPreferences says, but in a tab the maintenance key opened, whose
// settings are not those of the browser's user.
function canSync() {
  return !state.maint && hasPreferences();
}

// prefsSync holds the preferences waiting for their second to be sent
// (timer, keys) and held, by preference (ui, schemes), the user's
// settings and schemes that hold: as the server took them last or gave
// them (pushPreferences, loadPreferences), else as the browser kept them
// before the first change since (noteHeld); null where the page knows
// none. A change whose push met a 401 goes back to them (takeBack). failed
// is, by preference, what takes back the message line's failure of its last
// push (showMessage's return), which a later push of it that works does
// (UiCleanup.D127-A).
// who is whose the waiting ones are, as whoIs names the user who scheduled
// them (dropOthers).
//
// A push sends what was changed in this tab and nothing else, so that it
// does not put back what another browser or tab stored meanwhile: changed
// is, by preference, the marks of what waits, each setting or scheme by
// name with the value this tab gave it (null for a scheme removed), and
// sending those of the pushes under way. handOver are the preferences the
// server has none of, which are sent whole. read says that a read of the
// settings has answered: nothing is sent before, since a part sent to a
// server with no document would stay one. leaving counts the pushes at
// leaving under way (flushPreference). version is the highest of each
// preference taken, so that an older answer is not.
const prefsSync = {
  timer: null, keys: new Set(), who: "", held: { ui: null, schemes: null }, failed: { ui: null, schemes: null },
  changed: { ui: new Map(), schemes: new Map() }, sending: { ui: [], schemes: [] }, handOver: new Set(),
  leaving: { ui: 0, schemes: 0 }, read: false, version: { ui: 0, schemes: 0 },
};

// PREFS_DELAY is how long a change waits for the next before it goes to
// the server, so that a poll interval typed digit by digit is one write.
const PREFS_DELAY = 1000;

// keptPreference is a preference as the browser keeps it: ui the user's
// values (storedSettings of app.js), schemes the user's schemes
// (storedSchemes of theme.js), which are the ones before a change while
// it is made.
function keptPreference(key) {
  return key === "ui" ? storedSettings() : schemesDocument(storedSchemes());
}

// noteHeld keeps a preference, ui or schemes, as the browser has it
// before a change as the one that holds, where the page knows none
// (prefsSync): that of a server that has not taken one yet, which a
// sign-in would hand the browser's (loadPreferences). setSetting of
// app.js and storeCustomSchemes of theme.js call it.
function noteHeld(key) {
  if (!prefsSync.held[key] && canSync()) prefsSync.held[key] = keptPreference(key);
}

// takeBack takes back a change of a preference, ui or schemes, whose push
// met a 401, which the page said was not sent (AP SteadyTests v1.1,
// D14-A; v1.2, Block 19): what the push sent otherwise than what holds
// (prefsSync.held) goes back to it, where the browser still keeps what
// was sent, and the page shows it: each setting, and each colour scheme,
// one added going (takeBackSchemes of theme.js). So that "not sent" stays
// true, the page does not send the change later by itself: not with a
// later push, nor with the browser's settings and schemes that a sign-in
// hands a server without the user's; the user makes it again. A setting
// or a scheme changed again since keeps its change, which a push of its
// own sends.
function takeBack(key, sent) {
  const held = prefsSync.held[key];
  if (!held) return Promise.resolve();
  const back = key === "ui" ? takeBackSettings(sent, held) : takeBackSchemes(sent, held); // theme.js
  return back ? applyStoredSettings() : Promise.resolve();
}

// takeBackSettings takes back each setting the push sent otherwise than
// held where the browser still keeps what was sent (takeBack); it returns
// whether one went back.
function takeBackSettings(sent, held) {
  const now = storedSettings(); // app.js
  let back = false;
  for (const k of SETTING_KEYS) {
    // none held: the order of the cards, taken out as the user was limited (forgetOrder)
    if (held[k] !== undefined && !sameSetting(sent[k], held[k]) && sameSetting(now[k], sent[k])) {
      storeUserSetting(k, held[k]);
      back = true;
    }
  }
  return back;
}

// schedulePreferences sends a preference (ui or schemes) to the server
// shortly, when the settings follow the user, and marks what of it was
// changed, where name says so.
function schedulePreferences(key, name, value) {
  if (!canSync()) return;
  const who = whoIs(state.me);
  dropOthers(who);
  prefsSync.who = who;
  if (value !== undefined) prefsSync.changed[key].set(name, value);
  prefsSync.keys.add(key);
  if (prefsSync.timer) clearTimeout(prefsSync.timer);
  prefsSync.timer = setTimeout(pushPreferences, PREFS_DELAY);
}

// forgetChanges forgets every mark, as the user they are of leaves.
function forgetChanges() {
  prefsSync.changed = { ui: new Map(), schemes: new Map() };
  prefsSync.sending = { ui: [], schemes: [] };
  prefsSync.leaving = { ui: 0, schemes: 0 };
  prefsSync.handOver.clear();
  prefsSync.read = false;
  prefsSync.version = { ui: 0, schemes: 0 };
}

// marked is what of a preference was changed here and the server has not
// answered yet: under way and waiting, the later over the earlier.
function marked(key) {
  return new Map([...prefsSync.sending[key], prefsSync.changed[key]].flatMap((marks) => [...marks]));
}

// takeScheduled ends the wait of schedulePreferences and returns the
// preferences it held.
function takeScheduled() {
  if (prefsSync.timer) clearTimeout(prefsSync.timer);
  prefsSync.timer = null;
  const keys = [...prefsSync.keys];
  prefsSync.keys.clear();
  return keys;
}

// dropOthers ends the wait of the preferences that another user than who
// scheduled: a change of theirs is not sent under who's sign-in. What the
// line says of their saves (failed) is taken back with it, so that who does
// not read it, and their marks go (forgetChanges). All stay while nobody
// is known (AP PageLeftovers, Block 9).
function dropOthers(who) {
  if (!who || prefsSync.who === who) return;
  if (prefsSync.who) forgetChanges(); // the marks, what was to be handed over and the read were of the user before
  prefsSync.who = who;
  takeScheduled();
  for (const key of ["ui", "schemes"]) {
    if (prefsSync.failed[key]) prefsSync.failed[key]();
    prefsSync.failed[key] = null;
  }
}

// userRead reports whether the page knows whose the token it holds is: it
// holds none, or who is in was read with that one. No preference is saved
// otherwise (ui and schemes here, the notification rules in
// ui/src/notify/send.ts): between a sign-in and the read of who it is, the
// page still knows the user before, or nobody, and the save would go to
// whoever signed in (AP PageLeftovers, Block 10). What would have been
// sent stays waiting.
function userRead() {
  return !state.token || (!!state.me && meToken === state.token);
}

// sendWaiting schedules what waits anew once who is in is taken (takeMe),
// its second having passed while nobody had read them (userRead); another
// user's is dropped (dropOthers), and their notification rules.
function sendWaiting() {
  MassimoParts.notify.dropAnothers(); // ui/src/notify/
  dropOthers(whoIs(state.me));
  for (const key of prefsSync.keys) schedulePreferences(key);
}

// takeScheduledKey takes one preference of those that wait, to send it,
// and reports whether it did: none while userRead says no. The wait ends
// with the last one (takeScheduled): what is left stays scheduled. Another
// user's are dropped instead (dropOthers).
function takeScheduledKey(key) {
  dropOthers(whoIs(state.me));
  if (!userRead() || !prefsSync.keys.delete(key)) return false;
  if (!prefsSync.keys.size) takeScheduled();
  return true;
}

// prefsReads are the reads of the settings under way (loadPreferences),
// each {no, n, ui, schemes, card, mark, done, end}: its number and its
// session's, the names of the settings and the schemes changed while it is
// out (noteMade), those the sign-in card took meanwhile (holdPushes), the
// held changes it judges, and the promise of its end; lastRead is the newest read's number.
const prefsReads = new Set();
let lastRead = 0;

// startRead begins a read of the settings of the session n, to judge the
// changes mark: it takes over from the session's reads under way, which
// take nothing of their answers then, the names they noted and, in mark
// already, their held changes.
function startRead(n, older, mark) {
  const read = { no: ++lastRead, n, ui: new Set(), schemes: new Set(), card: { ui: [], schemes: [] }, mark };
  read.done = new Promise((resolve) => {
    read.end = resolve;
  });
  // what a push under way carries may not be in the answer: the browser's value is laid over it
  for (const key of ["ui", "schemes"]) for (const sent of prefsSync.sending[key]) for (const name of sent.keys()) read[key].add(name);
  for (const r of older) {
    for (const key of ["ui", "schemes"]) for (const name of r[key]) read[key].add(name);
    r.mark = null; // handed on
  }
  prefsReads.add(read);
  return read;
}

// without is a mark without the changes of the names given, {ui, schemes}
// as sets: those a read lays over its answer rather than judge; null for
// none left.
function without(mark, names) {
  if (!mark) return null;
  const m = { ...mark };
  for (const key of ["ui", "schemes"]) {
    const left = Object.entries(m[key] || {}).filter(([name]) => !names[key].has(name));
    if (left.length) m[key] = Object.fromEntries(left);
    else delete m[key];
  }
  return m.ui || m.schemes || m.notify ? m : null;
}

// cardedMark is what of the held changes a read judges the sign-in card
// took meanwhile (tellReads), null for none.
function cardedMark(who, read) {
  const m = { who };
  for (const key of ["ui", "schemes"]) {
    const took = Object.entries(read.mark?.[key] || {}).filter(([name]) => read.card[key].includes(name));
    if (took.length) m[key] = Object.fromEntries(took);
  }
  return m.ui || m.schemes ? m : null;
}

// preferenceBody is a preference as the browser keeps it now: ui is the
// user's values, without this device's, schemes the user's schemes.
function preferenceBody(key) {
  return key === "ui" ? storedSettings() : schemesDocument(); // app.js, theme.js
}

// forgetOrder takes the order of the cards, a list of Cube serials, out of
// everything of the settings the page holds or keeps to send, as who is in
// is limited to apartments (app.js followOrder): the settings that hold,
// what is marked, waiting and under way, what a read under way and the
// sign-in hold to judge, and what HELD_KEY keeps of this user's. A move not
// sent yet is lost.
function forgetOrder() {
  if (prefsSync.held.ui) delete prefsSync.held.ui.order;
  for (const marks of [prefsSync.changed.ui, ...prefsSync.sending.ui]) marks.delete("order");
  for (const mark of [heldNow, ...[...prefsReads].map((read) => read.mark)]) if (mark && mark.ui) delete mark.ui.order;
  const kept = heldMark();
  if (kept && kept.who === whoIs(state.me) && kept.ui && kept.ui.order) {
    delete kept.ui.order;
    store(HELD_KEY, JSON.stringify(kept));
  }
  MassimoParts.signIn.forgetKeptOrder(whoIs(state.me)); // ui/src/signin/: what the notice keeps of it
}

// preferencePatch is what a push sends of a preference, a merge patch
// (docs/api-v1.md, "Preferences"): what is marked, and all the browser
// keeps of one the server has none of; null where that is nothing. The
// order of the cards is never in it for a user limited to apartments.
function preferencePatch(key) {
  let whole = [];
  if (prefsSync.handOver.has(key)) {
    whole = key === "ui" ? Object.entries(storedSettings()) : schemesDocument().schemes.map((s) => [s.name, s]);
  }
  const entries = new Map([...whole, ...marked(key)]);
  if (key === "ui" && orderHidden()) entries.delete("order"); // app.js
  if (!entries.size) return null;
  const byName = Object.fromEntries(entries);
  return key === "ui" ? byName : { format: "massimo-schemes/1", schemes: byName };
}

// sendPreference sends what is marked of a preference, with apiRequest or
// api as send, takes the server's answer (takeStored), where the session
// is still the one that asked, and reports whether there was one to send.
// A push that fails keeps its marks for the next, but for a 401, whose
// change is taken back (takeBack), and is thrown; so is an empty answer,
// which saved nothing that is known of.
async function sendPreference(key, send) {
  const patch = preferencePatch(key);
  if (!patch) return false;
  const n = MassimoParts.session();
  const marks = marked(key);
  const sending = prefsSync.sending[key];
  prefsSync.changed[key] = new Map();
  sending.push(marks);
  let stored;
  let failed = null;
  try {
    stored = await send("PATCH", "api/v1/me/preferences/" + key, patch);
    if (!stored) failed = new Error(t("api.noAnswer"));
  } catch (e) {
    failed = e;
  }
  const i = sending.indexOf(marks); // gone where the user left meanwhile (forgetChanges)
  if (i >= 0) sending.splice(i, 1);
  if (!MassimoParts.stillSession(n) || i < 0) return false;
  if (failed) keepMarks(prefsSync.changed[key], marks, failed.status === 401);
  // one that came due while this one was under way waited for it (pushPreferences)
  if (!sending.length && !prefsSync.timer && prefsSync.keys.has(key)) schedulePreferences(key);
  if (failed) throw failed;
  await takeStored(key, stored);
  return true;
}

// keepMarks puts the marks of a failed push back among changed, those
// that wait, where no later one holds. A refused push's (401) are not
// sent again, nor the same value marked anew meanwhile: the field left as
// the sign-in opens reports its change once more.
function keepMarks(changed, marks, refused) {
  for (const [name, value] of marks) {
    if (!refused && !changed.has(name)) changed.set(name, value);
    if (refused && JSON.stringify(changed.get(name)) === JSON.stringify(value)) changed.delete(name);
  }
}

// takeStored takes what the server has of a preference after a push, so
// that the browser holds and shows what other browsers stored too, but
// for what is marked since, which stays and is sent next. A setting kept
// for this device only stays in effect. An answer older than one taken
// (its version) is left.
async function takeStored(key, { value, version }) {
  prefsSync.handOver.delete(key);
  if (!value || version < prefsSync.version[key]) return;
  prefsSync.version[key] = version;
  markOwner();
  const was = storedSettings().scheme;
  const changed = key === "ui" ? takeStoredSettings(value) : takeStoredSchemes(value); // theme.js
  if (changed) await applyStoredSettings();
  // a scheme chosen in another browser that this one does not have yet
  const scheme = storedSettings().scheme;
  if (scheme !== was && scheme.startsWith(CUSTOM_PREFIX) && !schemeById(scheme)) await loadPreferences();
}

// takeStoredSettings keeps the server's settings, value, in the browser,
// as the ones that hold too, a marked one as this tab gave it; it returns
// whether one changed there.
function takeStoredSettings(value) {
  const now = storedSettings(); // app.js
  const held = { ...now };
  const marks = marked("ui");
  let changed = false;
  if (orderHidden()) delete held.order; // app.js
  for (const k of SETTING_KEYS) {
    if (k === "order" && orderHidden()) continue; // not taken into the browser or the page
    const v = validSetting(k, value[k]);
    if (v !== undefined) held[k] = v;
    const next = marks.has(k) ? marks.get(k) : v;
    if (next === undefined || sameSetting(next, now[k])) continue;
    storeUserSetting(k, next);
    changed = true;
  }
  prefsSync.held.ui = held;
  return changed;
}

// saveFailure is what the line says of a failed save: a server from before
// this page's way of saving answers 405, which a reload ends.
function saveFailure(e) {
  return e.status === 405 ? t("server.reload") : e.message;
}

// pushPreferences sends the preferences scheduled (sendPreference), the
// settings and then the schemes, each taken only just before its own save
// (AP PageLeftovers, Block 9): one that waits behind the other's save
// stays scheduled meanwhile, so that a read of the settings begun then
// keeps its change, the sign-in card holds it, and a page left or signed
// out sends it. One push of each goes at a time: one still under way takes
// the next when it ends. None is taken while the settings are being read:
// an answer must not be of after what the push changed; where no read has
// answered, one is made first, and what waits stays where it fails. A 401
// takes the change back (takeBack). A push that fails says so on the
// message line, and a later push of the same preference that works takes
// that line back, and no other message the line has been given since.
async function pushPreferences() {
  if (prefsSync.timer) clearTimeout(prefsSync.timer);
  prefsSync.timer = null;
  if (!prefsSync.read && prefsSync.keys.size && userRead()) {
    while (prefsReads.size) await Promise.all([...prefsReads].map((read) => read.done));
    const failed = prefsSync.read ? null : await loadPreferences();
    if (failed) {
      const said = showMessage(t("prefs.saveFailed", { error: saveFailure(failed) }), false);
      for (const key of prefsSync.keys) prefsSync.failed[key] = said;
    }
  }
  for (const key of ["ui", "schemes"]) {
    while (prefsReads.size) await Promise.all([...prefsReads].map((read) => read.done));
    if (!prefsSync.read) return;
    if (prefsSync.sending[key].length || !takeScheduledKey(key)) continue;
    const n = MassimoParts.session();
    let body = preferenceBody(key);
    try {
      if (await sendPreference(key, api)) {
        if (prefsSync.failed[key]) prefsSync.failed[key]();
        prefsSync.failed[key] = null;
      }
    } catch (e) {
      if (!MassimoParts.stillSession(n)) return;
      if (e.status === 401) await takeBack(key, body); // said not sent (app.js notSent), and not sent later
      prefsSync.failed[key] = showMessage(t("prefs.saveFailed", { error: saveFailure(e) }), false);
    }
  }
}

// flushPreferences sends what is marked at once, as the page is left or
// hidden: a change made in the last second before a tab is closed would
// otherwise stay in this browser, and the next sign-in would take the
// server's older value over it. It sends a copy (flushPreference), and
// what fails on a page that lives on, of the same user, is taken up again
// (sendAgain): the push that follows says a failure. Where the request
// could not be sent at all (the app with no proof kept, apiRequest),
// nothing is taken: what waits stays for the push (AP PageLeftovers, Block
// 9). Nothing goes either while the sign-in card is open, where the
// changes wait, before a read has answered, or while the page has not read
// who the token is (userRead).
function flushPreferences() {
  dropOthers(whoIs(state.me));
  if (loginPromise || !prefsSync.read || !userRead() || (keyProofBound() && !keyProofHide())) return; // app.js
  const n = MassimoParts.session();
  const who = prefsSync.who || whoIs(state.me);
  takeScheduled();
  for (const key of ["ui", "schemes"]) {
    flushPreference(key).catch(() => {
      if (MassimoParts.stillSession(n) && whoIs(state.me) === who) sendAgain(key);
    });
  }
}

// flushPreference is the push at leaving of one preference. keepalive lets
// the request outlive the page. The marks stay as they are until it has
// answered that it stored them: one that fails, is refused or is never
// answered changes nothing, and the next push sends them. A push under way
// gives up the names that have a newer value here, so that neither its
// answer nor its failure brings the older one back; a read under way lays
// the browser's values of what goes over its answer.
async function flushPreference(key) {
  const patch = preferencePatch(key);
  if (!patch) return;
  const n = MassimoParts.session();
  const marks = marked(key);
  for (const sent of prefsSync.sending[key]) for (const [name, value] of sent) if (marks.get(name) !== value) sent.delete(name);
  for (const read of prefsReads) for (const name of marks.keys()) read[key].add(name);
  const leaving = prefsSync.leaving; // another user's after forgetChanges
  leaving[key]++;
  let stored;
  try {
    stored = await apiRequest("PATCH", "api/v1/me/preferences/" + key, patch, { keepalive: true });
  } finally {
    leaving[key]--;
  }
  // forgetChanges replaced leaving: another user may be in without a new session, whose page this answer is not for
  if (!stored || !MassimoParts.stillSession(n) || prefsSync.leaving !== leaving) return;
  for (const [name, value] of marks) if (prefsSync.changed[key].get(name) === value) prefsSync.changed[key].delete(name);
  await takeStored(key, stored);
}

// loadPreferences takes the signed-in user's settings from the server:
// the schemes first, the server's list as it is, so that a chosen scheme
// of the user's resolves and a deleted one stays deleted, then ui,
// applied where this device does not keep its own. What the server lacks
// it learns from the browser, so that the first sign-in keeps the
// settings and the schemes the browser had; a change said not sent is no
// longer among them (takeBack). The server's ui and schemes are then the
// ones that hold (prefsSync.held). What the sign-in held of the user's
// changes (AP SteadyTests v2.3, Block 11), both where the page held it
// on (heldNow, the same user's sign-in on the same page) and where the
// page was left with it held (keptHeld), and a change whose push waits,
// is judged change by change against the server's values (judgeHeld; AP
// SteadyTests v2.5, Block 18): each setting, each colour scheme and each
// notification rule goes over the server's and is sent, or is passed
// over where the server holds it already, or is dropped, more than 12
// hours old or changed meanwhile, which the notice of the changes not
// saved then lists (MassimoParts.signIn.keptNotice); the server's stay
// for the rest. Of the rules only those changed go over the server's.
// What was kept goes from the browser once taken; where the server's
// cannot be read, what the page held is kept for the next sign-in.
// A setting or a scheme changed while the read is out is not judged: the
// browser's value is laid over the answer and sent (noteMade), and no push
// goes meanwhile (pushPreferences); one the sign-in card took meanwhile is
// laid over too, not sent by the read, and judged by the sign-in against
// what held before the read (holdPushes). A read that a newer one of the same
// session has followed takes and writes nothing: the newer one took over
// what it held (startRead). What another user scheduled and still waits is
// dropped first (dropOthers). What this tab marked stays over the server's
// (takeStoredSettings, takeStoredSchemes), a held change that may go
// marked anew for it (markJudged). It returns the error of a read that
// failed.
async function loadPreferences() {
  const kept = await keptHeld();
  const who = whoIs(state.me);
  dropOthers(who);
  const pending = who ? markOf(who, { prefs: [...prefsSync.keys], notify: false }) : null;
  const n = MassimoParts.session();
  const older = [...prefsReads].filter((r) => r.n === n);
  const own = joinMarks(joinMarks(kept, heldNow && heldNow.who === who ? heldNow : null), pending);
  let mark = joinMarks(older.reduce((m, r) => joinMarks(m, r.mark), null), own);
  // the order of the cards is neither judged nor named for a user limited to apartments, nor kept
  if (orderHidden() && mark && mark.ui && "order" in mark.ui) {
    mark = without(mark, { ui: new Set(["order"]), schemes: new Set() });
    if (!mark) store(HELD_KEY, null);
  }
  heldNow = null;
  // the marks of the pushes that wait as the read begins: the judgment covers them, pending being what of them differs
  const queued = Object.fromEntries(["ui", "schemes"].map((key) => [key, prefsSync.keys.has(key) ? [...prefsSync.changed[key].keys()] : []]));
  const sync = canSync();
  const rules = !!(mark && mark.notify) && MassimoParts.notify.canKeep(); // ui/src/notify/
  if (!sync && !rules) {
    if (kept) store(HELD_KEY, null); // nothing of it can be sent: the user keeps no settings on the server
    return;
  }
  const read = startRead(n, older, mark);
  try {
    return await takePreferences(read, { kept, who, sync, rules, queued });
  } finally {
    prefsReads.delete(read);
    read.end();
  }
}

// takePreferences is loadPreferences' read and what it takes of the answer.
async function takePreferences(read, { kept, who, sync, rules, queued }) {
  let prefs = null;
  let failed = null;
  try {
    prefs = await api("GET", "api/v1/me/preferences");
    if (!prefs) failed = new Error(t("api.noAnswer"));
  } catch (e) {
    failed = e; // prefs stays null
  }
  // the settings of the user before, or a newer read's to take
  if (!MassimoParts.stillSession(read.n) || read.no !== lastRead) return;
  // the held changes the card took from this read, which the sign-in judges: no mark of this tab's has them
  const carded = cardedMark(who, read);
  if (carded) heldNow = joinMarks(heldNow, carded);
  if (!prefs) {
    const left = without(read.mark, read); // what the card holds stays: nothing has judged it
    if (read.mark) store(HELD_KEY, left && JSON.stringify(left)); // for the same user's next sign-in
    return failed;
  }
  // what is not judged here: the names changed while the read was out, and those the sign-in card holds
  const over = { ui: new Set([...read.ui, ...read.card.ui]), schemes: new Set([...read.schemes, ...read.card.schemes]) };
  // limited while the read was out: the order is not judged either
  const mark = without(read.mark, orderHidden() ? { ui: new Set([...over.ui, "order"]), schemes: over.schemes } : over);
  read.mark = null; // judged here
  if (kept) store(HELD_KEY, null);
  markOwner(); // the browser's values are this user's before they are read
  // the browser's values of those names, before anything of the answer is taken
  const mine = storedSettings(); // app.js
  const ownSettings = Object.fromEntries([...over.ui].map((k) => [k, mine[k]]));
  const ownSchemes = Object.fromEntries([...over.schemes].map((name) => [name, schemeColours(themeState.custom, name)])); // theme.js
  // the values that held before the answer: of what the card holds they stay the replaced ones
  const heldUi = prefsSync.held.ui;
  const heldSchemes = prefsSync.held.schemes;
  const now = Date.now();
  const told = [];
  if (sync) {
    prefsSync.read = true;
    prefsSync.handOver.clear();
    const theirs = prefs.schemes ? schemesOf(prefs.schemes) : null; // theme.js
    const schemes = judgeHeld(mark && mark.schemes, (name) => ({ known: !!theirs, value: theirs && schemeColours(theirs, name) }), sameScheme, now); // theme.js
    takeSchemeChanges(changeValues(schemes.back, "from")); // where the server holds none: as they were before
    takeSchemeChanges(changeValues(schemes.send, "to"));
    markJudged("schemes", mark, schemes.send, queued.schemes.filter((name) => !over.schemes.has(name)));
    for (const [name, c] of Object.entries(schemes.send)) madeAt.schemes[name] = c.at;
    if (prefs.schemes) takeStoredSchemes(prefs.schemes); // theme.js
    else if (themeState.custom.length) prefsSync.handOver.add("schemes");
    for (const t of schemes.told) told.push({ what: "scheme", name: t.name, gone: !t.change.to, why: t.why });
    const ui = prefs.ui && typeof prefs.ui === "object" ? prefs.ui : null;
    const settings = judgeHeld(mark && mark.ui, (k) => {
      const v = ui ? validSetting(k, ui[k]) : undefined; // app.js
      return { known: v !== undefined, value: v };
    }, sameSetting, now);
    takeSettings(changeValues(settings.back, "from"));
    takeSettings(changeValues(settings.send, "to"));
    markJudged("ui", mark, settings.send, queued.ui.filter((name) => !over.ui.has(name)));
    if (ui) takeStoredSettings(ui);
    else prefsSync.handOver.add("ui");
    for (const [k, c] of Object.entries(settings.send)) madeAt.ui[k] = c.at;
    for (const t of settings.told) told.push({ what: "setting", name: t.name, value: t.change.to, why: t.why });
    takeSettings(ownSettings); // over the server's, prefsSync.held staying the server's but for what the card holds
    takeSchemeChanges(ownSchemes);
    // what the card holds replaced what held before: the sign-in judges it against that, not against this answer
    if (heldUi) for (const k of read.card.ui) prefsSync.held.ui[k] = heldUi[k];
    if (heldSchemes && prefs.schemes) {
      const card = new Set(read.card.schemes);
      const others = prefsSync.held.schemes.schemes.filter((s) => !card.has(s.name));
      prefsSync.held.schemes.schemes = [...others, ...heldSchemes.schemes.filter((s) => card.has(s.name))];
    }
    // what an open card holds is not sent by the read: the card sends it on (resumePushes, settleSignIn)
    for (const key of ["ui", "schemes"]) {
      if ((prefsSync.handOver.has(key) || marked(key).size) && !(loginPromise && read.card[key].length)) schedulePreferences(key);
    }
  }
  if (rules) {
    const theirs = MassimoParts.notify.rulesOf(prefs.notify); // what the server's rules are, the defaults where it has none
    const own = Object.fromEntries(Object.entries(mark.notify).filter(([kind]) => theirs[kind]));
    const judged = judgeHeld(own, (kind) => ({ known: true, value: theirs[kind] }), sameRule, now);
    MassimoParts.notify.keepRules(prefs.notify, changeValues(judged.send, "to"), changeValues(judged.send, "at"));
    for (const t of judged.told) told.push({ what: "rule", name: t.name, value: t.change.to, why: t.why });
  }
  if (told.length) MassimoParts.signIn.keptNotice(who, told); // ui/src/signin/
  // the answer is taken: the read is over before a language's table is fetched, which has no time limit
  prefsReads.delete(read);
  read.end();
  await applyStoredSettings();
}

// markJudged marks the held changes of a preference as the judgment left
// them (judgeHeld): each of mark loses its mark, so that one superseded,
// dropped or held by the server already is not sent, and those of send
// take one with the value the browser keeps now, so that they are. Each
// mark of queued, of a push that waited as the read began, goes too: a
// value set back differs from nothing and is not judged.
function markJudged(key, mark, send, queued) {
  const changed = prefsSync.changed[key];
  for (const name of [...Object.keys((mark && mark[key]) || {}), ...queued]) changed.delete(name);
  const kept = key === "ui" ? storedSettings() : null; // app.js
  const schemes = key === "ui" ? [] : schemesDocument().schemes; // theme.js
  for (const name of Object.keys(send)) changed.set(name, key === "ui" ? kept[name] : schemes.find((s) => s.name === name) || null);
}

// unmarkHeld takes every waiting mark of the preferences the sign-in card
// holds, held (holdPushes), and of the notification rules where it holds
// them: what of them differs from what held is in markOf and goes only once
// judged (loadPreferences), and a value set back, which differs from
// nothing, does not go at all.
function unmarkHeld(held) {
  for (const key of held.prefs) prefsSync.changed[key].clear();
  if (held.notify) MassimoParts.notify.unmark(); // ui/src/notify/
}

// KEPT_AGE is how long a change held by the sign-in may wait to be sent:
// one made longer ago is dropped (AP SteadyTests v2.5, Block 18, D98-C).
const KEPT_AGE = 12 * 60 * 60 * 1000;

// judgeHeld judges held changes, by name, each as {from, to, at} (the
// value it replaced, its own, when it was made), against the server's
// values, each change on its own (AP SteadyTests v2.5, Block 18): one the
// server holds already is passed over; one made more than KEPT_AGE before
// now is dropped; one whose value the server holds neither as it was
// before nor as the change made it is superseded; the others are sent.
// server(name) answers {known, value}, known false where the server holds
// none; same compares two values. It answers {send, back, told}: the
// changes to send by name, those not sent where the server holds none
// (whose value goes back to from), and each not sent as {name, change,
// why}, why "dropped" or "superseded".
function judgeHeld(changes, server, same, now) {
  const out = { send: {}, back: {}, told: [] };
  for (const [name, c] of Object.entries(changes || {})) {
    if (!c || typeof c !== "object" || !("to" in c)) continue;
    const s = server(name);
    if (s.known && same(s.value, c.to)) continue;
    const why = !(now - c.at <= KEPT_AGE) ? "dropped" : s.known && !same(s.value, c.from) ? "superseded" : "";
    if (!why) {
      out.send[name] = c;
      continue;
    }
    if (!s.known) out.back[name] = c;
    out.told.push({ name, change: c, why });
  }
  return out;
}

// changeValues are the changes' field of each, by name: from, to or at.
function changeValues(changes, field) {
  const out = {};
  for (const [name, c] of Object.entries(changes)) out[name] = c[field];
  return out;
}

// sameRule says whether two notification rules are the same: the switch,
// the delay and the threshold.
function sameRule(a, b) {
  const of = (r) => (r ? [r.on, r.after_min, r.below_c].join("/") : "");
  return of(a) === of(b);
}

// takeSettings keeps the settings given, by key, each checked
// (validSetting of app.js), as the user's values in the browser; it
// returns whether one was given.
function takeSettings(settings) {
  let any = false;
  for (const k of SETTING_KEYS) {
    const v = Object.prototype.hasOwnProperty.call(settings, k) ? validSetting(k, settings[k]) : undefined;
    if (v === undefined) continue;
    storeUserSetting(k, v);
    any = true;
  }
  return any;
}

// madeAt is when each of the user's settings and colour schemes was last
// changed on this page, by key and by name (noteMade), so that a change
// the sign-in holds is judged by its age (judgeHeld; AP SteadyTests v2.5,
// Block 18).
const madeAt = { ui: {}, schemes: {} };

// noteMade notes the time of a change: of a setting (setSetting of app.js)
// or of a colour scheme (storeCustomSchemes of theme.js), and its name for
// each read of the settings under way.
function noteMade(key, name) {
  madeAt[key][name] = Date.now();
  for (const read of prefsReads) read[key].add(name);
}

// ownValues are, by name, the values of a preference that are this tab's
// to hold: those of the held changes a read under way judges, and over
// them what this tab marked. What another tab stored in the browser is
// none of them.
function ownValues(key) {
  const mine = new Map();
  for (const read of prefsReads) for (const [name, c] of Object.entries(read.mark?.[key] || {})) mine.set(name, c.to);
  return new Map([...mine, ...marked(key)]);
}

// settingChanges are this tab's settings (ownValues) changed against those
// that hold (prefsSync.held.ui), by key, each as {from, to, at}: the value
// that held, this tab's, and when it was changed (madeAt); none where the
// page knows none that hold.
function settingChanges() {
  const held = prefsSync.held.ui;
  const changes = {};
  if (!held) return changes;
  for (const [k, to] of ownValues("ui")) if (!sameSetting(to, held[k])) changes[k] = { from: held[k], to, at: madeAt.ui[k] || Date.now() };
  return changes;
}

// heldSchemeChanges are this tab's colour schemes (ownValues) changed
// against those that hold (prefsSync.held.schemes), by name, each as
// {from, to, at}: the colours that held and the page's, null for none, and
// when it was changed (madeAt).
function heldSchemeChanges() {
  const changes = schemeChanges(prefsSync.held.schemes); // theme.js
  const mine = ownValues("schemes");
  for (const [name, c] of Object.entries(changes)) {
    if (mine.has(name)) c.at = madeAt.schemes[name] || Date.now();
    else delete changes[name];
  }
  return changes;
}

// HELD_KEY is where the browser keeps what the sign-in card holds as the
// page is left (pagehide; a hidden page too, which a phone may end
// without one) while the card is open: a reload, a closed tab, the app's
// Back or Cancel would drop it without a word (AP SteadyTests v2.3, Block
// 11). It is {who, ui, schemes, notify}: who the user, as whoIs names
// it; ui the settings changed against those that held, by key (a change
// said not sent went back, takeBack, and is not among them); schemes the
// colour schemes changed so, by name; notify the notification rules
// changed so, by kind; each change as {from, to, at}, the value it
// replaced, its own and when it was made (AP SteadyTests v2.5, Block 18),
// and each only where the card holds it. No token and nothing secret:
// the settings, the schemes and the rules alone. The same user's next
// sign-in takes it (loadPreferences), another's drops it and forgets the
// settings the browser kept of the one who left (keptHeld), as a
// sign-out drops it (forgetSession).
const HELD_KEY = "massimo.held";

// heldNow is what the sign-in held of the same user's changes on the same
// page (settleSignIn), for loadPreferences to judge as it judges what a
// page left kept; null for nothing. A sign-out drops it (forgetSession).
let heldNow = null;

// markOf is what the pushes held (holdPushes) carry of who's changes, as
// HELD_KEY keeps it, null for none.
function markOf(who, held) {
  const mark = { who };
  const settings = held.prefs.includes("ui") ? settingChanges() : {};
  const schemes = held.prefs.includes("schemes") ? heldSchemeChanges() : {};
  const rules = held.notify ? MassimoParts.notify.ruleChanges() : {}; // ui/src/notify/
  if (Object.keys(settings).length) mark.ui = settings;
  if (Object.keys(schemes).length) mark.schemes = schemes;
  if (Object.keys(rules).length) mark.notify = rules;
  return mark.ui || mark.schemes || mark.notify ? mark : null;
}

// joinMarks joins two marks of the same user, each change of b over a's
// of the same name; b alone where the users differ.
function joinMarks(a, b) {
  if (!a || !b || a.who !== b.who) return b || a;
  const m = { who: b.who };
  for (const key of ["ui", "schemes", "notify"]) if (a[key] || b[key]) m[key] = Object.assign({}, a[key], b[key]);
  return m;
}

// keepHeld keeps what the sign-in card holds of a user's, or what a
// sign-in on this page held and has not yet judged (heldNow), as the
// page is left (HELD_KEY), over what an earlier page of the same user's
// kept. Where the browser keeps nothing (storage blocked), it is lost, as
// it was before.
function keepHeld() {
  if (state.maint) return; // what is kept there is the browser's user's
  const ask = loginPromise && loginPromise.ask;
  const open = ask && !ask.closed && ask.was.startsWith("user:") ? markOf(ask.was, ask.held) : null;
  const mark = joinMarks(heldNow, open);
  if (!mark) return;
  store(HELD_KEY, JSON.stringify(joinMarks(heldMark(), mark)));
}

// heldMark is what the browser keeps under HELD_KEY, null for nothing
// or for what is not one.
function heldMark() {
  try {
    const m = JSON.parse(readStored(HELD_KEY) || "null");
    return m && typeof m === "object" && typeof m.who === "string" ? m : null;
  } catch (e) {
    return null;
  }
}

// keptHeld is what the page kept as it was left with changes held, for
// the user signed in now, else null: kept for another, it is dropped,
// and the settings and schemes the browser kept of that user forgotten,
// so that they reach neither the page nor the account of the one in now
// (forgetUserSettings of app.js, as settleSignIn's forgetSession does),
// and nothing of it is told; nobody known yet (who is in not read), it
// stays.
async function keptHeld() {
  const kept = heldMark();
  const who = whoIs(state.me);
  if (!kept || !who || state.maint) return null; // the maintenance key's session leaves it
  if (kept.who === who) return kept;
  store(HELD_KEY, null);
  await forgetUserSettings(); // app.js
  return null;
}

// forgetPasswordMark, in the app alone and with a session held: as the
// app leaves the screen, the server forgets that a password was entered
// on the session (DELETE api/v1/me/password-mark), so that the next
// change that gives access asks for it again, whoever picks the phone up
// (AP KeyLife v1.3, D38-A); keepalive lets the request outlive the page.
function forgetPasswordMark() {
  if (!appBridge() || !state.token || !(state.me && state.me.token && state.me.token.kind === "session")) return;
  apiRequest("DELETE", "api/v1/me/password-mark", undefined, { keepalive: true }).catch(() => {});
}

// leavingPage is set as the page is left within the app (pagehide, which
// comes before the hidden visibilitychange of an unload): a move to the
// app's list of servers is no leaving of the screen, and Store login
// there makes its key with the mark still standing (D24-A, D38-A).
let leavingPage = false;

// initLogin follows the page being left or hidden: what waits is sent
// (flushPreferences), and what the sign-in card holds is kept for the
// same user's next sign-in (keepHeld); pagehide comes where a page is
// left, a WebView's included, and a hidden page may be ended without it.
function initLogin() {
  window.addEventListener("pagehide", () => {
    leavingPage = true;
    flushPreferences();
    keepHeld();
  });
  window.addEventListener("pageshow", (ev) => {
    leavingPage = false;
    // Back from a provider, the page restored from the back-forward cache: the
    // step's id is taken as at a load (boot.js), and the step read again
    const id = ev.persisted ? takeStep() : null;
    if (id) MassimoParts.signIn.providerReturned(id); // ui/src/signin/store.ts
  });
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState !== "hidden") return;
    flushPreferences();
    keepHeld();
    if (!leavingPage) forgetPasswordMark();
  });
}

document.addEventListener("DOMContentLoaded", initLogin);
