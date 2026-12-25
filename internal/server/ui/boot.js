// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, the start: what must happen before the page's first
// paint, loaded in <head>. It is a file of its own, not an inline script,
// since the page's Content-Security-Policy refuses one. Three things, each
// small, the rest staying with the scripts at the end of the body:
//
// - The stored Light or Dark choice goes on <html> now, as theme.js
//   applies it (applyTheme) once it has run, so that the loading state
//   (index.html #boot, style.css) shows in the mode the user chose and
//   not in the browser's first: a user who chose Dark on a light system
//   would otherwise see a light flash. A scheme of the user's own, or the
//   system's mode, is left to theme.js.
// - The loading state shows an error, with Retry, when the server has not
//   answered after BOOT_SECONDS, whatever the page's scripts are doing
//   (login.js endLoading ends the state, bootError shows or hides the
//   error). A read that fails ends the state as it always did.
// - A session handed over in the address (handedOver) is read and removed
//   from the address bar before anything else reads the address.
// - So is an invitation (invited), at the start and where a link is opened on
//   a page that runs already.
"use strict";

try {
  const mode = localStorage.getItem("massimo.theme"); // the key app.js storedSettings reads
  if (mode === "light" || mode === "dark") {
    document.documentElement.dataset.theme = mode;
    document.documentElement.style.colorScheme = mode;
  }
} catch (e) {
  // storage blocked: the system's mode
}

// handedOver is the link of "Open at home address" the page was opened by
// (header.js homeLink): {token, user}, the session's handover token and the
// user's name, for login.js takeHandover to ask about; null for none. Read
// and removed from the address bar here, before the router or anything else
// of the page starts.
let handedOver = null;
if (location.hash.startsWith("#handover=")) {
  const m = /^#handover=([0-9a-f]+)&user=([^&]+)$/.exec(location.hash);
  history.replaceState(null, "", location.pathname + location.search);
  try {
    if (m) handedOver = { token: m[1], user: decodeURIComponent(m[2]) };
  } catch (e) {
    // a name that does not decode: no link of this page's
  }
}

// invited is the invitation the page's address named (AP Apartments v1.6, Block
// 15; docs/api-v1.md, "The link"): {user, code} of #invite=<code>&user=<name>,
// code "" where the link holds none, and null for #user=<name>, of a guest who
// signs in by password already; null for none. It is kept here, in memory
// alone, until the sign-in's card takes it or the user declines it (login.js):
// never in storage, in a log, or in a request before the user presses the
// button.
let invited = null;

// an address that holds an invitation, whatever its values say
const INVITATION = /^#(invite(=|&|$)|user=)/;

// readInvite takes an invitation out of the address, which it rewrites at once
// with the address of the page shown (shown(), "" at the page's start), so that
// the code is neither in the address bar nor in the history; other keys are
// ignored, and a value of no such form too, without a word, which would echo
// it. It reports whether it took one.
function readInvite(shown) {
  if (!INVITATION.test(location.hash)) return false;
  const q = new URLSearchParams(location.hash.slice(1));
  history.replaceState(null, "", location.pathname + location.search + shown());
  const user = (q.get("user") || "").trim().toLowerCase(); // as the server keeps a login name (store.NormalName)
  const code = q.get("invite");
  // the signs of a login name, an e-mail address among them (AP Apartments, Block 14): no words of a message
  if (!/^[a-z0-9][a-z0-9._@+'-]{0,253}$/.test(user)) return false;
  invited = { user, code: code === null ? null : /^[A-Za-z0-9-]{1,64}$/.test(code) ? code : "" };
  return true;
}

readInvite(() => "");
// Registered before the page's own popstate listener (app.js init), which an
// invitation's address does not reach: the page shown stays as it is, its
// scroll and focus too.
window.addEventListener("popstate", (ev) => {
  if (!INVITATION.test(location.hash)) return;
  ev.stopImmediatePropagation();
  // login.js and the parts have loaded by the time an address changes
  if (readInvite(() => (typeof MassimoParts === "object" ? MassimoParts.pages.shownAddress() : ""))) invitationArrived();
});

const BOOT_SECONDS = 15;

// bootError shows the loading state's error, or hides it with on false,
// and does nothing once the state has ended: the page then shows who is in.
function bootError(on) {
  const boot = document.getElementById("boot");
  if (!boot || !document.body.classList.contains("loading")) return;
  boot.classList.toggle("boot-error", on);
}

setTimeout(() => bootError(true), BOOT_SECONDS * 1000);
