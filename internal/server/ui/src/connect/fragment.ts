// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/fragment.ts
 *
 * What the apps' connect page's address says at its start (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the
 * server on the phone (Block 7 of AP MobileApp)"): the server whose page failed to load (unreachableFromAddress,
 * sayUnreachable, contract version 7) and the server whose settings the app asks to open (openFromAddress).
 */

import { probed } from "./login";
import { sayDown } from "./open";
import { toggleSettings } from "./settings";
import { conn, serverById, SETTINGS_HASH, UNREACHABLE_HASH } from "./state";

// unreachableFromAddress takes the fragment #unreachable=<id> from the
// page's address, with which the app loads the page where that server's
// page failed to load (contract version 7; AP MobileApp, D108-A), and gives
// the id where it is the list's, else null.
export function unreachableFromAddress(): string | null {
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
export async function sayUnreachable(id: string) {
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
export function openFromAddress() {
  const m = SETTINGS_HASH.exec(location.hash);
  if (!m) return;
  history.replaceState(null, "", location.pathname + location.search);
  if (!serverById(m[1])) return;
  toggleSettings(m[1]);
  if (conn.panel) conn.panel.scrollIntoView({ block: "nearest" });
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// TEMPORARY: each goes once the last section that reads it has moved, with connect.js.
Object.assign(window, { unreachableFromAddress, sayUnreachable, openFromAddress });
