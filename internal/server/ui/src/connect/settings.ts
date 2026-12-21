// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/settings.ts
 *
 * A server's settings on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "a server's
 * settings"): the panel under a server's row, opened and closed (toggleSettings, Back's closeSettingsAsked), its tabs
 * (showSection), what Connection's fields hold and keep (keptValues, connectionDiffers, saveSettings), the panel built
 * (settingsPanel) and filled as the server stands (fillFacts), and the take-on of another server that answers at its addresses
 * (fillTakeOn, takeOn).
 */

import { hostOf, parseURL } from "./addresses";
import { askCan } from "./app";
import { panelShown, syncBack } from "./back";
import { ASKS, renderServers, rowMenus, shownName } from "./list";
import { fillAppLink, fillCert, fillServer, seenProbe } from "./info";
import { mountLogin, unmountLogin } from "./loginsection";
import { keepServer, loadServers, probeServer } from "./probe";
import { can, conn, say, serverById } from "./state";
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
    dropPanelLine(conn.panel);
    conn.open = id;
    conn.panel = settingsPanel(serverById(id)!, tab);
    panelShown("settings", true);
    askCan();
  }
  renderServers();
  if (conn.panel) conn.panel.focus();
}

// dropPanelLine lets go of the line of the settings panel that goes (the
// login section's), so that its element, detached with the panel, holds no
// part and runs no time (dropResult, components.js), and takes the Login
// part off the panel, which follows conn's signals no more.
function dropPanelLine(panel: HTMLElement | null) {
  const line = panel && panel.querySelector<HTMLElement>(".server-login .server-msg");
  if (line) dropResult(line);
  const facts = panel && panel.querySelector<HTMLElement>(".server-login .server-facts");
  if (facts) unmountLogin(facts);
}

// settingsClosed notes that the open settings are gone, closed, or their
// server saved or removed: none open, and what the app is told is open
// brought up to date (panelShown), so that Back does not reach them.
export function settingsClosed() {
  dropPanelLine(conn.panel);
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
// login or info (AP MobileApp, D111-A, D163-A), and hides the others,
// its tab filled and selected (the tabs and Connection are the part's,
// show); the draft, the focus and the lines drawn in place outlive a
// switch, every section staying built.
export function showSection(panel: HTMLElement, key: string) {
  if (conn.form) conn.form.show(key);
  for (const sec of panel.querySelectorAll<HTMLElement>(".server-section")) {
    if (sec.dataset.section !== "connection") sec.classList.toggle("hidden", sec.dataset.section !== key);
  }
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

// sectionSeq numbers the settings' sections and their take-on, for their ids.
let sectionSeq = 0;

// settingsPanel is a server's settings (AP MobileApp, D111-A), a panel
// with a head, the server's name and a labelled ✕, which closes it as
// Back does; a row of tabs, built with the roles of a tab list; and three
// sections, all built as it opens and hidden but the one shown, Connection
// first or the tab given: Connection, the form, with the name, the two
// addresses, Open at start, notifications where the app has push, when
// the fingerprint is asked, the message line, Cancel and Save, off while
// it holds what is kept; Login, its session with Sign out, the login by
// fingerprint kept with its user, its key's id and Forget login, or Store
// login, and the keys and sessions left valid there, each acting at once
// (the Login part, loginsection.tsx, mounted into its section's
// .server-facts, which follows conn's signals); Info (AP MobileApp v1.7, D163-A), the server's version and
// id under Server (fillServer), the certificate in place under
// Certificate (fillCert) and, signed in, the link that adds the server to
// another phone (fillAppLink). The tabs and Connection are drawn by the shared
// parts (MassimoParts.connection, AP AppPages v1.1, Block 8); Login is a
// part too (AP AppPages v2.1, Block 26); Info is plain. While another server answers at its addresses (D164-C),
// Connection holds the take-on above its form (fillTakeOn). The panel
// itself takes the focus (toggleSettings).
function settingsPanel(s: Server, tab?: string) {
  const lineOf = () => {
    const m = textEl("p", "", "small cubes-msg server-msg hidden");
    m.setAttribute("role", "status");
    return m;
  };
  const n = ++sectionSeq;
  const first = ["connection", "login", "info"].includes(tab!) ? tab! : "connection";
  const host = document.createElement("div");
  host.style.display = "contents"; // takes no place in the panel: its tabs and Connection are the panel's own children
  conn.form = window.MassimoParts.connection(host, {
    kept: keptValues(s),
    asks: ASKS,
    push: !!conn.bridge!.push,
    n,
    tab: first,
    pick: (key) => showSection(conn.panel!, key),
    save: () => saveSettings(s.id),
  });
  // Login and Info are no forms: Enter in a field saves Connection alone
  const facts = elem("div", "server-facts");
  const login = elem("div", "server-section server-login", facts, lineOf());
  // Info: the server, then its certificate, each under a heading of its own (D163-A)
  const info = elem("div", "server-section server-info",
    textEl("h4", t("connect.info.server"), "connect-sub server-info-head"), elem("div", "server-node-facts"),
    textEl("h4", t("connect.info.certificate"), "connect-sub server-info-head"), elem("div", "server-certificate"),
    elem("div", "server-app-link"));
  const panel = elem("div", "panel server-panel");
  panel.tabIndex = -1;
  panel.setAttribute("aria-label", t("connect.settingsOf", { name: s.name }));
  const close = button("×", { cls: "icon-btn card-close server-close", aria: t("action.close"), icon: true }, () => closeSettingsAsked());
  const head = elem("div", "server-panel-head", textEl("h3", shownName(s), "server-panel-title"), close);
  for (const [key, sec] of [["login", login], ["info", info]] as [string, HTMLElement][]) {
    sec.id = `server-section-${n}-${key}`;
    sec.dataset.section = key;
    sec.setAttribute("role", "tabpanel");
    sec.setAttribute("aria-labelledby", `server-tab-${n}-${key}`);
  }
  panel.append(head, host, login, info);
  conn.panel = panel; // pick reads it, and fillFacts asks which panel is open
  const form = conn.form!;
  mountLogin(facts, { id: s.id, msg: () => login.querySelector<HTMLElement>(".server-msg"), left: (on) => form.left(on) });
  showSection(panel, first);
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
  try {
    keepServer(await conn.bridge!.save(want));
    // Open at start on here is off at every other server
    if (want.start && !s.start) await loadServers();
  } catch (e: any) {
    return form.say(t("connect.saveFailed", { error: e.message }), false);
  }
  settingsClosed();
  say(t("connect.saved", { name }));
  probeServer(serverById(id));
}

// fillFacts writes what a server's open settings say of it as it stands:
// the take-on of another server answering
// at its addresses (fillTakeOn), the Info
// section's server (fillServer) and certificate (fillCert), the name in
// the head, and what Connection's untouched fields take of what is kept now
// (kept of the part, whose drafts follow it). The Login section is not drawn
// here: its part follows conn's signals.
export function fillFacts(panel: HTMLElement, s: Server) {
  fillTakeOn(panel, s);
  fillServer(panel, s);
  fillCert(panel, s);
  fillAppLink(panel, s);
  const title = panel.querySelector(".server-panel-title");
  if (title && title.textContent !== shownName(s)) title.textContent = shownName(s);
  if (panel !== conn.panel) return;
  conn.form!.kept(keptValues(s));
}

// fillTakeOn puts the take-on of another server at the server id's
// addresses (AP MobileApp v1.7, D164-C) above Connection's form in a
// server's open settings while the last probe found another server at its
// addresses and the app can take it on (takeNode, contract version 9), the
// id of the one answering to copy, and takes it away once none does; a
// probe still running keeps what the last one found (seenProbe). The form
// is the shared TypedConfirm of ui/src/shared/typedconfirm.tsx, drawn by
// connect-parts.js (MassimoParts.takeOn, connect.tsx; AP AppPages v1.1,
// Block 7), as the sign-in card's confirmation that keeps a server open
// is: the warning first, what taking it on means, the id of the server
// answering as a text that copies itself with one tap, a field to enter it
// into, and Take on, off until the field holds that id, spaces at its ends
// aside, the line under the field saying where it differs; a failure is
// said under it. A form of its own above Connection's, so that Enter in
// Connection's fields never takes a server on, and Enter in its field with
// another id sends nothing; the field is no part of Connection's draft.
// What is typed stays while the form stays.
function fillTakeOn(panel: HTMLElement, s: Server) {
  const connection = panel.querySelector<HTMLElement>(".server-connection");
  if (!connection) return;
  const p = seenProbe(s);
  const node = p.state === "other" && can("takeNode") ? p.node : "";
  let host = panel.querySelector<HTMLElement>(".server-take-on-host");
  if (!node) {
    if (host) {
      window.MassimoParts.takeOn(host, null);
      host.remove();
    }
    return;
  }
  if (!host) {
    host = elem("div", "server-take-on-host");
    host.dataset.n = String(++sectionSeq);
    connection.before(host);
  }
  window.MassimoParts.takeOn(host, { n: Number(host.dataset.n), node, onTake: (typed, taken) => takeOn(s.id, typed, taken) });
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
  renderServers();
  const s = serverById(id);
  if (s) say(t("connect.takeOn.done", { name: shownName(s) }));
  probeServer(s);
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): test_connect.py, test_connect_logic.py.
Object.assign(window, { toggleSettings, showSection, keptValues, connectionDiffers });
