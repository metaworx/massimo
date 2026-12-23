// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/state.ts
 *
 * The apps' connect page's state and the helpers every section uses (AP
 * AppPages v2.1, Block 23; moved whole from the head of connect.js): the
 * lookup of an element by id, the page's constants, its model conn, what the
 * page last told the app about Back, the app's bridge, a server by its id,
 * whether the bridge has a call, and the messages of an action. The other
 * modules import them; conn and serverById are also on window, which the
 * tests read (the end of this file).
 */

import { adopt } from "../shared/adopt";
import type { ToastKind } from "../shared/toastkinds";
import type { MessageText } from "../shared/toaststore";
import type { Bridge, Conn, Server } from "./types";

export const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id)! as T;

// SEARCH_MS is how long a search for servers on the LAN runs.
export const SEARCH_MS = 5000;

// DEFAULT_PORT is serve's port, tried for an address that names none
// (README.md, "Server").
export const DEFAULT_PORT = 8099;

// APPEARANCES are the app's appearances (docs/app.md, `settings`), as
// the system's the default.
export const APPEARANCES = ["system", "light", "dark"];

// APP_HASH is the page's address's fragment while App settings are open,
// so that the page the app loads again once it took a new appearance
// opens them again; the app loads the page with it from a server's ☰,
// App settings (contract version 5).
export const APP_HASH = "#app-settings";

// SETTINGS_HASH is the fragment the app loads the page with from a
// server's ☰, This server's settings (contract version 5): that server's
// settings open at the page's start (openFromAddress).
export const SETTINGS_HASH = /^#settings=([A-Za-z0-9_.~-]{1,64})$/;

// UNREACHABLE_HASH is the fragment the app loads the page with where a
// server's page failed to load (contract version 7; AP MobileApp, D108-A):
// that server is probed at the page's start and said not to answer
// (unreachableFromAddress).
export const UNREACHABLE_HASH = /^#unreachable=([A-Za-z0-9_.~-]{1,64})$/;

export const conn: Conn = {
  bridge: null, // window.massimo
  servers: [], // as the app keeps them: {id, name, node, lan, remote, fp, login, login_key, login_bound, clock_off, ask, push, start, session, trusted_at, unrevoked, unended}
  probes: {}, // by server id: {state, url, fingerprint, cert, bind, reveal, appMin, features, error}, the state probing, lan, remote, cert or offline
  probeSeq: {}, // by server id: the latest probe, whose answer alone counts
  seen: {}, // by node: the URL discovery found it at
  moveAsking: false, // the move sheet shows (askMove)
  moveNo: new Set(), // "<id> <url>": a move answered Not now, not asked again until the page loads again
  remoteTried: new Set(), // the ids of the servers whose link was read for a public address this page load (askRemote)
  remoteAsking: false, // the question of a public address shows or waits (askRemote)
  heard: {}, // by node: the name discovery heard for it, "" for none
  found: [], // the servers discovery found that are not in the list: {name, url, node}
  searching: false,
  searchError: "",
  page: null, // the page chosen, "servers", "add" or "app"; null for the first page (firstPage), which a server saved or removed moves
  links: null, // the row of page links (MassimoParts.pageLinks), once drawn
  app: { appearance: "system" }, // the app's settings, as settings() said
  open: null, // the id of the server whose settings are open
  opening: false, // a server being opened, its prompt perhaps shown (openServer)
  panel: null, // their form
  form: null, // its tabs and Connection's form, which MassimoParts.settingsPanel draws (ui/src/connect/settingspanel.tsx)
  panels: [], // the panels open, "settings" for a server's (closeTop)
  can: true, // the phone has a strong biometric enrolled, as about() said (Store login)
  version: "", // the app's version, as about() said (the ☰'s first row), "" for none
  menu: null, // the list's ☰ (MassimoParts.menu), once drawn
  toast: {}, // the messages that say a server does not answer, by its id (say), which its probe takes back
  linking: false, // a link an intent carried is being asked about (takeLinks)
  linkWaits: false, // one may wait with the app since it was last asked (takeLinks)
  listed: false, // the list of servers is read: a link may be checked against it
  drawn: 0, // counts the moments an open settings panel is drawn at (fillFacts): the panel's parts follow it (connect/drawn.ts)
  signingOut: new Map(), // by server id: the running sign-out (signOut; AP AppPages v2.2, Block 32)
  signingOutAll: false, // Sign out of all runs, and waits for those running (signedOutAll)
  lineFailures: new Map(), // by a settings line (its element): the failure failed wrote there, {id, action, takeBack}, for failureGone to take back (AP AppPages v2.2, Block 32, D49-A, D51-A)
};

// conn's data fields are signals underneath (AP AppPages v2.1, Block 24; shared/adopt.ts, as the server page's state
// in shared/data.ts): a plain write is an assignment, as before, and a field is written whole, never in place
// (TestStateWrittenWhole). The handles stay plain: bridge, links, panel, form, menu, toast (the messages' handles),
// moveNo (a set only moveNo's own functions read), the two flags of the links' taking (linking, linkWaits), and what no
// part follows: remoteTried and remoteAsking (the question of a public address), signingOut and signingOutAll (the
// sign-outs that run) and lineFailures (the failures written on the settings' lines).
adopt(conn, ["servers", "probes", "probeSeq", "seen", "heard", "found", "moveAsking", "searching", "searchError", "page", "app", "open", "opening", "panels", "can", "version", "listed", "drawn"]);

// back is what the page last told the app (backOpen, contract version 10;
// AP AppPages v1.1, Block 3): whether anything is open that Back closes
// (anyOpen). While it is true the app's back callback is on and sends the
// event back (onBack), which closes the top layer; while it is false Back
// leaves the app; null before the first telling, which each load makes, so
// that a state the app kept from the page before is told over. The page
// keeps no history entry of its own.
export const back: { told: boolean | null } = { told: null };

// theBridge is the app's bridge on this page, null in a browser.
export function theBridge(): Bridge | null {
  const b = window.massimo;
  return b && typeof b.servers === "function" && typeof b.probe === "function" ? b : null;
}

export function serverById(id: string): Server | null {
  return conn.servers.find((s) => s.id === id) || null;
}

// can reports whether the app's bridge has a call of contract version 3
// or later (docs/app.md): the page tests for what it uses.
export function can(name: keyof Bridge): boolean {
  return !!conn.bridge && typeof conn.bridge[name] === "function";
}

// say shows what an action on the list or the add form came to as a
// message at the page's foot (showToast of components.js), of kind,
// "success" where not given: "error" for what failed, "warning" where a key
// or a session stays valid or listed and the user may act, "info" where the
// app ends it later by itself. server is the id of the server the message
// says does not answer: a newer one of the same server takes its place, and
// its probe takes it back once the server answers (probeServer).
export function say(text: MessageText, { kind = "success", server = null }: { kind?: ToastKind; server?: string | null } = {}) {
  const toast = showToast(text, { kind, key: server ? "unreachable|" + server : undefined });
  if (server) conn.toast[server] = toast;
}

// takeBack takes away the message that says the server id does not answer.
export function takeBack(id: string) {
  if (conn.toast[id]) conn.toast[id].cancel();
  delete conn.toast[id];
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): conn.* for the Android tests,
// back.told for ListTest's wait for the page's word of whether anything is open (a bare name there), and serverById
// for test_connect.py and test_connect_logic.py.
Object.assign(window, { conn, serverById, back });
