// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, the home notice, which says on Rooms why it shows
// nothing or only what the server last had, drawn by its part
// (ui/src/header/HomeNotice.tsx); the Cubes found on the LAN, which a
// cube_found event adds and the way to them in System settings.
"use strict";

// otherNetworkEls says that a Cube's address lies outside this machine's
// networks (other_network), as the children of a notice: that the
// server reaches it only through a router, the address a Cube without a
// DHCP lease uses, and the cube network line that gives it a fixed address,
// which copies (components.js copyEl). The parts put it in an element they
// leave to it: a Cube's panel's and the home notice's.
function otherNetworkEls(c, address) {
  const line = "massimo cube network -sn " + c.serial + " -broadcast -static <ip> -gateway <gateway> -netmask <netmask>";
  return [t("cubes.otherNetwork", { address }) + " " + t("cubes.otherNetworkFix") + " ",
    copyEl(line, { label: t("cubes.netconfigLine"), icon: true, cls: "mono netconfig-line" })];
}

// renderHomeTitle names the home page: "Apartments" where an apartment is shown and for a user limited to apartments, else "Cubes" (AP
// Apartments v1.6; AP HomePage v1.1). Until who is in is known the heading is empty and hidden: a user limited to apartments reads "Cubes"
// at no moment. The script's text, which a change of language draws again (applyLanguage, app.js).
function renderHomeTitle() {
  const el = $("rooms-title");
  const text = state.me ? t(state.apt || cubeless() ? "apartments.title" : "home.title") : "";
  if (el.textContent !== text) el.textContent = text;
  el.classList.toggle("hidden", !text);
}

// renderHomeNotice shows the home notice on Home where no Cube is
// configured, and draws it again (ui/src/header/HomeNotice.tsx); a Cube
// not connected says so in its card. It is not said where an apartment is
// shown, or to a user limited to apartments.
function renderHomeNotice() {
  $("home-notice").classList.toggle("hidden", !!state.apt || cubeless() || state.cubes.length > 0);
  renderHomeTitle();
  MassimoParts.header.render();
}

// --- Cube discovery ---------------------------------------------------

// addFound takes a Cube from a cube_found event into the list, which it
// writes whole (the parts follow it, ui/src/shared/data.ts).
function addFound(c) {
  if (!c || !c.serial || state.cubes.some((x) => x.serial === c.serial)) return;
  const i = state.found.findIndex((x) => x.serial === c.serial);
  state.found = i >= 0 ? state.found.map((x, j) => (j === i ? c : x)) : [...state.found, c];
  MassimoParts.header.render();
}

// showFound opens System settings with the Cubes card in view and the
// fold of what was found open (ui/src/cubes/Found.tsx).
function showFound() {
  MassimoParts.cubes.openFound();
  MassimoParts.pages.showView("system");
  MassimoParts.cubes.render();
  showCard($("sys-cubes"), true); // components.js
}
