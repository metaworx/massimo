// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/settings.ts
 *
 * A server's settings on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "a server's
 * settings"): the panel under a server's row, opened and closed (toggleSettings, Back's closeSettingsAsked), its tabs
 * (showSection), what Connection's fields hold and keep (keptValues, connectionDiffers, saveSettings), the panel made
 * (settingsPanel, which hands the drawing to the part of settingspanel.tsx, Block 27) and what Connection's fields take of what
 * is kept as the server stands (fillFacts), and the take-on of another server that answers at its addresses (takeOn).
 */

import { hostOf, parseURL } from "./addresses";
import { askCan } from "./app";
import { panelShown, syncBack } from "./back";
import { isOwnServer } from "./core";
import { failed, lineSeen } from "./failures";
import { ASKS, renderServers, rowMenus, shownName } from "./list";
import { nextSection } from "./settingspanel";
import { keepServer, loadServers, probeServer } from "./probe";
import { conn, say, serverById } from "./state";
import type { Kept } from "./connection";
import type { Server } from "./types";

// toggleSettings opens a server's settings under its row, closing any
// other, or closes them. The open settings take the focus themselves,
// not their name's field, so that a phone's keyboard stays closed until
// a field is touched.
export function toggleSettings(id: string | null, tab?: string) {
  if (id && conn.open === id && tab && conn.panel) showSection(conn.panel, tab); // a way in at a tab: the panel stays
  else if (!id || conn.open === id) settingsClosed();
  else {
    if (conn.form) conn.form.destroy(); // another server's settings were open
    conn.open = id;
    conn.panel = settingsPanel(serverById(id)!, tab);
    panelShown("settings", true);
    askCan();
  }
  renderServers();
  if (conn.panel) conn.panel.focus();
}

// settingsClosed notes that the open settings are gone, closed, or their
// server saved or removed: none open, and what the app is told is open
// brought up to date (panelShown), so that Back does not reach them.
export function settingsClosed() {
  conn.open = null;
  conn.panel = null;
  if (conn.form) conn.form.destroy();
  conn.form = null;
  panelShown("settings", false);
}

// closeSettings closes the open settings without asking, the focus on
// their server's ⋯.
function closeSettings() {
  const id = conn.open;
  if (!id) return;
  toggleSettings(id);
  const row = document.querySelector(`.server-row[data-id="${CSS.escape(id)}"]`);
  const dots = row && rowMenus.get(row)?.button();
  if (dots) dots.focus();
}

// keptValues are what the app keeps of a server s as Connection's fields
// show it: the name, the two addresses, Open at start, when the
// fingerprint is asked, notifications.
export function keptValues(s: Server): Kept {
  return { name: s.name || "", lan: s.lan || "", remote: s.remote || "", start: !!s.start, ask: ASKS.includes(s.ask!) ? s.ask! : "start", push: !!s.push };
}

// connectionDiffers reports whether the open settings' fields differ from
// what the app keeps of their server, field by field (AP MobileApp,
// D93-A). The fields are drafts of what is kept (useDraft): one the user
// has not changed follows what the app keeps, as a name discovery heard or
// a LAN address found again, saved while the settings are open
// (takeHeardName, maybeMoveLan), is no change of the user's; one the user
// changed keeps the change. Save and Cancel are off while none differs
// (D94-A), and Connection's tab is marked.
export function connectionDiffers(): boolean {
  return !!conn.form && conn.form.differs();
}

// showSection shows one section of a server's settings, key connection,
// login, info or server (AP MobileApp, D111-A, D163-A, D215-A), and hides the others,
// its tab filled and selected (the tabs and the sections are the part's,
// show); the draft, the focus and the lines drawn in place outlive a
// switch, every section staying built.
export function showSection(_panel: HTMLElement, key: string) {
  if (conn.form) conn.form.show(key);
}

// closeSettingsAsked closes the open settings as Back does and as their ✕
// does, asking once where Connection's fields differ from what is kept
// (D93-A, D94-A): Connection shown first where another section is, the
// question a warning in the shared box under the panel's ✕ (A3), Stay its
// Cancel and the focus on it (D14-A), Discard closes them, Stay keeps
// them. A question asked already is not asked again (the handle), and
// Back closes it as its Stay (closeTop).
export function closeSettingsAsked() {
  const s = serverById(conn.open!);
  if (!s || !conn.panel || !connectionDiffers()) {
    closeSettings();
    return;
  }
  showSection(conn.panel, "connection");
  const close = conn.panel.querySelector<HTMLElement>(".server-close")!;
  close.focus(); // asked by Back from a field: the box takes the focus from its anchor alone
  window.MassimoParts.confirm(close, {
    kind: "warning",
    text: t("connect.discardQuestion", { name: shownName(s) }),
    yes: t("connect.discard"),
    no: t("leave.stay"),
    focusNo: true,
    onYes: () => closeSettings(),
    onNo: () => syncBack(),
  });
}

// settingsPanel is a server's settings (AP MobileApp, D111-A), a panel
// with a head, the server's name and a labelled ✕, which closes it as
// Back does; a row of tabs, built with the roles of a tab list; and three
// sections (and, for the server on the phone, Server, which holds its card,
// D215-A), all built as it opens and hidden but the one shown, Connection
// first or the tab given: Connection, the form, with the name, the two
// addresses, Open at start, notifications where the app has push, when
// the fingerprint is asked, the message line, Cancel and Save, off while
// it holds what is kept; Login, its session with Sign out, the login by
// fingerprint kept with its user, its key's id and Forget login, or Store
// login, and the keys and sessions left valid there, each acting at once;
// Info (AP MobileApp v1.7, D163-A), the server's version and
// id under Server, the certificate in place under Certificate and, signed
// in, the link that adds the server to another phone. While another server
// answers at its addresses (D164-C), Connection holds the take-on above its
// form. The panel is one part (MassimoParts.settingsPanel, settingspanel.tsx;
// AP AppPages v2.1, Block 27) whose parts follow the data (Block 35): the
// tabs and Connection (connection.tsx, AP AppPages v1.1, Block 8), Login
// (loginsection.tsx, Block 26) and Info (infosection.tsx) are its own. This
// makes its element, which the part is drawn into, and which takes the focus
// (toggleSettings).
function settingsPanel(s: Server, tab?: string) {
  const n = nextSection();
  const first = ["connection", "login", "info", ...(isOwnServer(s) ? ["server"] : [])].includes(tab!) ? tab! : "connection";
  const panel = elem("div", "panel server-panel");
  panel.tabIndex = -1;
  panel.setAttribute("aria-label", t("connect.settingsOf", { name: s.name }));
  conn.panel = panel; // pick reads it, and fillFacts asks which panel is open
  conn.form = window.MassimoParts.settingsPanel(panel, {
    id: s.id,
    kept: keptValues(s),
    asks: ASKS,
    push: !!conn.bridge!.push,
    n,
    tab: first,
    pick: (key) => showSection(conn.panel!, key),
    save: () => saveSettings(s.id),
    take: (typed, taken) => takeOn(s.id, typed, taken),
    close: () => closeSettingsAsked(),
  });
  fillFacts(panel, s);
  return panel;
}

async function saveSettings(id: string) {
  const s = serverById(id)!;
  const form = conn.form!;
  const f = form.values();
  const lan = f.lan ? parseURL(f.lan) : "";
  const remote = f.remote ? parseURL(f.remote) : "";
  if (lan === null || remote === null) return form.say(t("connect.badURL"), false);
  if (!lan && !remote) return form.say(t("connect.noAddress"), false);
  const name = f.name || hostOf(lan || remote);
  const want = Object.assign({}, s, {
    name,
    lan,
    remote,
    start: f.start,
    ask: ASKS.includes(f.ask) ? f.ask : "start",
    push: f.push,
  });
  let saved: Server;
  try {
    saved = await conn.bridge!.save(want);
  } catch (e: any) {
    // the settings this save was made for may have closed meanwhile, others
    // opened, or another tab shown: the toast names the server (AP AppPages
    // v2.2, Block 32, D46-A, D48-A)
    if (conn.form !== form || !lineSeen(conn.panel!.querySelector(".server-connection"))) return failed(null, s, "save", null, "connect.saveFailedOf", e.message);
    return form.say(t("connect.saveFailed", { error: e.message }), false);
  }
  // Only the settings this save was made for close: those of another server
  // opened while it ran stay (AP AppPages v2.2, Block 32, D42-A).
  // They close before the list is written, so that they are not drawn with
  // the saved values meanwhile (AP AppPages v2.2, Block 35).
  if (conn.open === id) settingsClosed();
  keepServer(saved);
  // Open at start on here is off at every other server
  if (want.start && !s.start) await loadServers();
  say(t("connect.saved", { name }));
  probeServer(serverById(id));
}

// fillFacts hands what a server's open settings keep of it as it stands to
// Connection's form: what its untouched fields take of what is kept now
// (kept of the part, whose drafts follow it). What the panel says of the
// server, the name in the head, the take-on of another server answering at
// its addresses, Info and the Login section, the parts follow from the
// signals (AP AppPages v2.2, Block 35).
export function fillFacts(panel: HTMLElement, s: Server) {
  if (panel !== conn.panel) return;
  conn.form!.kept(keptValues(s));
}

// takeOn takes on the server that answers at the server id's addresses
// with the node typed (takeNode, contract version 9; AP MobileApp v1.7,
// D164-C): the app asks the addresses again, saves the new node and ends
// on the phone what was bound to the old one, the login kept with its key,
// the session held, and the keys and sessions left there; the certificate
// stays, one that changed too trusted by its own step. taken tells the
// form that it did; the list is read again, the toast says so, and the
// server is probed again. A refusal, the server saved answering again or
// the one typed no longer, is said under the field by the form (this
// fails with it), and the server probed again.
async function takeOn(id: string, node: string, taken: () => void) {
  try {
    await conn.bridge!.takeNode!(id, node);
  } catch (e) {
    probeServer(serverById(id));
    throw e;
  }
  taken();
  await loadServers();
  const s = serverById(id);
  if (s) say(t("connect.takeOn.done", { name: shownName(s) }));
  probeServer(s);
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): test_connect.py, test_connect_logic.py.
Object.assign(window, { toggleSettings, showSection, keptValues, connectionDiffers });
