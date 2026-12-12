// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, the start: what must happen before the page's first
// paint, loaded in <head>. It is a file of its own, not an inline script,
// since the page's Content-Security-Policy refuses one. Two things, each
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

const BOOT_SECONDS = 15;

// bootError shows the loading state's error, or hides it with on false,
// and does nothing once the state has ended: the page then shows who is in.
function bootError(on) {
  const boot = document.getElementById("boot");
  if (!boot || !document.body.classList.contains("loading")) return;
  boot.classList.toggle("boot-error", on);
}

setTimeout(() => bootError(true), BOOT_SECONDS * 1000);
