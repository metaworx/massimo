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

// --- start ----------------------------------------------------------------

// onBridgeEvent takes the app's events; an unknown type is ignored. The
// list pulled down (refresh, contract version 7) checks every server again
// as ↻ does, ↻ turning meanwhile.
function onBridgeEvent(ev) {
  const d = (ev && ev.detail) || {};
  if (d.type === "found") onFound(d.service);
  else if (d.type === "network") probeAll();
  else if (d.type === "refresh") whileBusy($("probe-btn"), probeAll);
  else if (d.type === "core") renderCore(d.status);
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
