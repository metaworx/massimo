// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/start.ts
 *
 * The start of the apps' connect page (AP AppPages v2.1, Block 23; moved whole from the end of connect.js, which the bundle now
 * replaces): the app's events (onBridgeEvent) and the page's start (init), which the entry (src/connect.tsx) runs once the
 * document is read, as connect.js did.
 */

import { initApp, initMenu, initVersion } from "./app";
import { initBack, onBack } from "./back";
import { mountCards } from "./cards";
import { initCore, showCore } from "./core";
import { onFound, search } from "./found";
import { openFromAddress, sayUnreachable, unreachableFromAddress } from "./fragment";
import { takeLinks } from "./link";
import { followList, followMenu } from "./list";
import { initPages } from "./pages";
import { loadServers, probeAll } from "./probe";
import { $, conn, theBridge } from "./state";
import { mountList } from "./serverlist";
import { mountSheets } from "./sheets";

// onBridgeEvent takes the app's events; an unknown type is ignored. The
// list pulled down (refresh, contract version 7) checks every server again
// as ↻ does, ↻ turning meanwhile.
function onBridgeEvent(ev: CustomEvent | undefined) {
  const d = (ev && ev.detail) || {};
  if (d.type === "found") onFound(d.service);
  else if (d.type === "network") probeAll();
  else if (d.type === "refresh") whileBusy($("probe-btn"), probeAll);
  else if (d.type === "core" && d.status && typeof d.status === "object") showCore(d.status);
  else if (d.type === "back") onBack();
  // one before the list is read waits for init's own takeLinks: a saved node would not be known
  else if (d.type === "link" && conn.listed) takeLinks();
}

export async function init() {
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
  window.addEventListener("massimo", onBridgeEvent as EventListener);
  $("probe-btn").addEventListener("click", (ev) => whileBusy(ev.currentTarget as HTMLElement, probeAll));
  initMenu();
  followMenu();
  initBack();
  if (!mountSheets()) throw new Error("connect.html has no #sheets: the sheets are not drawn");
  if (!mountList()) throw new Error("connect.html has no #server-list: the list is not drawn");
  if (!mountCards()) throw new Error("connect.html has no #add, #app-card or #core-card: the cards are not drawn");
  initVersion();
  await loadServers();
  followList();
  openFromAddress();
  const down = unreachableFromAddress();
  probeAll().then<unknown>(() => down && sayUnreachable(down));
  // at the start for the saved servers too: a LAN address that changed,
  // and the names discovery hears (onFound)
  search();
  initApp();
  initCore();
  conn.listed = true;
  takeLinks();
}
