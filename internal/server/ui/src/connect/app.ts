// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/app.ts
 *
 * The apps' connect page's own settings, its menu and its version (AP AppPages v2.1, Block 23; moved whole from connect.js's
 * section "the page links: Servers, Add server and Settings"): the appearance the app gives the page (applyAppearance,
 * saveAppearance, initApp), the list's ☰ (initMenu), the app's version and whether the phone has a strong biometric
 * (initVersion, askCan) and Exit (exitApp).
 */

import { renderMenu, renderServers } from "./list";
import { forgetAll, signOutAll } from "./signout";
import { showPage } from "./pages";
import { $, APP_HASH, APPEARANCES, can, conn, say } from "./state";

// applyAppearance gives the page the app's appearance, as theme.js gives
// the web UI its mode: data-theme on <html>, and the browser's own
// controls with it; the app gives the same to every server's page set to
// "as the system", through the phone's mode it sets for itself.
export function applyAppearance(a: string) {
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
export async function saveAppearance() {
  const sel = $<HTMLSelectElement>("app-appearance");
  const want = Object.assign({}, conn.app, { appearance: sel.value });
  let saved;
  try {
    saved = await whileBusy(sel, () => conn.bridge!.saveSettings(want));
  } catch (e: any) {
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
export async function initApp() {
  if (!can("settings")) return;
  try {
    conn.app = Object.assign({ appearance: "system" }, (await conn.bridge!.settings()) || {});
  } catch (e) {
    conn.app = { appearance: "system" };
  }
  if (!APPEARANCES.includes(conn.app.appearance)) conn.app.appearance = "system";
  $<HTMLSelectElement>("app-appearance").value = conn.app.appearance;
  $<HTMLSelectElement>("app-appearance").disabled = false;
  applyAppearance(conn.app.appearance);
  if (location.hash === APP_HASH) showPage("app");
}

// initMenu draws the list's ☰ in the header, the shared menu
// (MassimoParts.menu, src/connect/listmenu.tsx), its entries calling the page's
// actions; what it holds is told at renderMenu.
export function initMenu() {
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
export async function initVersion() {
  if (!can("about")) return;
  let v = "";
  try {
    const a = (await conn.bridge!.about()) || {};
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
export async function askCan() {
  if (!can("about")) return;
  let a;
  try {
    a = (await conn.bridge!.about()) || {};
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
export async function exitApp() {
  try {
    await conn.bridge!.exit();
  } catch (e: any) {
    say(e.message, { kind: "error" });
  }
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// TEMPORARY: each goes once the last section that reads it has moved, with connect.js.
Object.assign(window, { initApp, initMenu, initVersion });
