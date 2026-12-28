// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/list.ts
 *
 * The servers' list on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the
 * servers"): the badges of a row, the order of the names, what a row does and what its ⋯ holds (rowMenuState, which AP
 * ServerTrust's rule of the key over plain HTTP is part of), what a row's head holds from the probe, the ☰'s state and the list
 * brought up to date, which the part of serverlist.tsx (Block 28) draws, the rows having been drawn by hand before.
 */

import { effect, untracked } from "@preact/signals";
import type { RowBadge } from "../shared/listrow";
import { hasCA, hostOf, plainHTTP } from "./addresses";
import { openServer } from "./open";
import { pageNow, renderPages } from "./pages";
import { versionNote } from "./probe";
import { askRemove } from "./remove";
import { fillFacts, toggleSettings } from "./settings";
import { menuButton, signOut, turnOff } from "./signout";
import type { ServerHeadActions, ServerHeadHandle, ServerHeadState } from "./serverhead";
import { drawList, type ListActs } from "./serverlist";
import { $, can, conn } from "./state";
import type { Probe, ProbeStateName, Server } from "./types";

// rowBadge is a badge as the row's head takes it, data (MassimoParts.serverHead).
export function rowBadge(text: string, kind: string): RowBadge {
  return { kind, text };
}

// stateBadge says what a server's probe found, as a badge's data.
export function stateBadge(state: ProbeStateName | undefined): RowBadge {
  switch (state) {
    case "lan":
      return rowBadge(t("connect.state.lan"), "ok");
    case "remote":
      return rowBadge(t("connect.state.remote"), "ok");
    case "cert":
      return rowBadge(t("connect.state.cert"), "warn");
    case "other":
      return rowBadge(t("connect.state.other"), "warn");
    case "offline":
      return rowBadge(t("connect.state.offline"), "bad");
    default:
      return rowBadge(t("connect.state.probing"), "mode");
  }
}

// ASKS are the choices of when the fingerprint is asked (docs/app.md,
// "The login by fingerprint"), "start" the app's default.
export const ASKS = ["return", "start", "logout"];

// shownName is the name a server is shown by: its name, else the host of
// its address.
export function shownName(s: Server): string {
  return s.name || hostOf(s.lan || s.remote);
}

// savedAt names the addresses a saved server is kept at, the public one
// first, as "known, not changed" says them (AP ServerTrust, Block 16, D67-A).
export function savedAt(s: Server): string {
  return [s.remote, s.lan].filter(Boolean).join(", ");
}

// byName are the servers in the order the list shows them (AP MobileApp,
// D95-A): by the name shown, in the collation of the page's language, case
// and accents ignored and numbers by their value, "server 9" before
// "server 10"; the order the app keeps them in stays as it is.
export function byName(servers: Server[]): Server[] {
  const c = new Intl.Collator(i18n.lang, { sensitivity: "base", numeric: true });
  return [...servers].sort((a, b) => c.compare(shownName(a), shownName(b)));
}

// rowMenus are the heads of the rows (MassimoParts.serverHead), by row.
export const rowMenus = new WeakMap<Element, ServerHeadHandle>();

// rowActions are what a server's row does, wired by its id: a tap opens the server, the app asking for the fingerprint first
// where a login is kept, as its rule says (open, contract version 5); a long press (the context menu, the part's) opens the
// row's ⋯ (AP AppPages v1.2, Block 12; the row's head is the shared list row's, Block 14), whose items open the server as the
// tap does or at its sign-in card ({signIn: true}), sign out, forget the login, open the settings at a tab or remove the
// server. menu gives the row's head, which the actions that show work run through.
function rowActions(id: string, menu: () => ServerHeadHandle): ServerHeadActions {
  return {
    tap: () => openServer(id),
    open: () => menu().run(() => openServer(id)),
    signIn: () => menu().run(() => openServer(id, { signIn: true })),
    page: (hash) => menu().run(() => openServer(id, undefined, hash)),
    signOut: () => menu().run(() => signOut(id, null, null)),
    forget: () => turnOff(id, null, null, menu()),
    tab: (tab) => toggleSettings(id, tab),
    remove: () => askRemove(id, menu()),
    leaveTo: () => {
      const link = document.querySelector(`#page-links .page-link[data-view="${pageNow()}"]`) as HTMLElement | null;
      return conn.servers.length ? [menuButton(), link] : [link, menuButton()]; // the Add card's link where the list is empty now
    },
  };
}

// rowMenuState says what a server's ⋯ holds (serverhead.tsx, D21-A): where a
// login is kept or a session held, Open as the session's user, else the
// login's, its icon saying how Open goes, which the app's rule answers
// (`opening`, within contract version 10: ask, login and trade ask for the
// fingerprint first, open opens at once with the kept login's key or the
// session held); an app before it gives none, and the item has no icon.
// The app's tap then makes two exceptions by the address it opens, which
// the app cannot know when it lists the servers (the probe chose it):
// over any plain HTTP, the home network's included, the key is not sent
// (D36-A, AP ServerTrust D26-A), so that a login opens the card with no
// prompt (no icon) and a trade opens the page at once with the session held. A login kept before binding at a
// server that can bind (D155-C) also opens the card with no prompt; the
// page cannot tell, and shows the fingerprint. Sign out is drawn off while a
// sign-out of the server runs, and while Sign out of all does (AP AppPages
// v2.2, Block 32, D44-A).
export function rowMenuState(s: Server): Omit<ServerHeadState, "name" | "where" | "badges"> {
  const user = s.session || s.login || "";
  const p = conn.probes[s.id] || {};
  const plain = !!p.url && plainHTTP(p.url);
  let rule = s.opening;
  if (rule === "trade" && plain) rule = "open";
  const how = !user || !rule || (rule === "login" && plain) ? "" : rule !== "open" ? "fingerprint" : s.login ? "key" : "person";
  // the server's pages (AP AppPages v1.4, Block 20, D32-A): what the app's check of the session held found it may do; none
  // for a server with no session held, and for one whose session has not been checked since the app started
  return { as: !!user, user, how, signOut: !!s.session && !conn.signingOut.has(s.id) && !conn.signingOutAll, forget: !!s.login, capabilities: s.session && Array.isArray(s.capabilities) ? s.capabilities : null, maintenance: inMaintenance(p) };
}

// showWhere writes a found row's address, or leaves it out where it is the
// row's name already, as for a server named by its address.
export function showWhere(el: HTMLElement, where: string, name: string) {
  el.textContent = where === name ? "" : where;
  el.classList.toggle("hidden", where === name);
}

// shownDown reports whether a server is shown as one that does not answer
// (AP MobileApp, F42, D105-A): its probe found it at neither address,
// another server answering there among it (D164-C); a probe still running
// keeps what the last one found, and the first, which has found nothing
// yet, shows none down.
export function shownDown(p: Probe): boolean {
  const st = p.state === "probing" ? p.was : p.state;
  return st !== undefined && st !== "lan" && st !== "remote";
}

// shownPlain reports whether a server is marked as reached over plain HTTP
// (AP AppPages v2.2, Block 31, D57-A): the address its probe found is plain,
// at home too, or none answers and every address saved is plain; never a
// server with a CA, which is not reached there. A probe still running keeps
// what the last one found, as shownDown does.
export function shownPlain(s: Server, p: Probe): boolean {
  const q = p.state === "probing" ? p.last : p;
  if (hasCA(s) || !q) return false;
  if (q.url) return plainHTTP(q.url);
  const saved = [s.lan, s.remote].filter(Boolean);
  return q.state === "offline" && saved.length > 0 && saved.every(plainHTTP);
}

// inMaintenance reports whether the server's last answer said it is in maintenance mode; a probe still running keeps what
// the last one found, as shownDown does.
export function inMaintenance(p: Probe): boolean {
  const q = p.state === "probing" ? p.last : p;
  return !!q?.maintenance;
}

// rowState is what a server's row head holds for it (serverhead.tsx): its name, address, state and session; the session's badge
// is grey while the server is shown down (shownDown).
function rowState(s: Server): ServerHeadState {
  const p: Probe = conn.probes[s.id] || { state: "probing" };
  const name = shownName(s);
  const where = hostOf(p.url || s.lan || s.remote);
  // in maintenance mode the server answers, but takes no sign-in: said in place of the address it was found at
  const badges = [inMaintenance(p) ? rowBadge(t("connect.state.maintenance"), "warn") : stateBadge(p.state)];
  // "http" is the protocol's own word in every language; the title says what it means, also to a screen reader (serverhead.tsx)
  if (shownPlain(s, p)) badges.push({ ...rowBadge("http", "warn"), title: t("connect.info.notPrivate") });
  // what cannot work together, before the server is opened; a tap still opens it (AP AppPages v1.4, Block 22)
  const note = versionNote(p);
  if (note.old) badges.push(rowBadge(t("connect.state.updateApp"), "warn"));
  if (note.lacks.length) badges.push(rowBadge(t("connect.state.serverTooOld"), "warn"));
  if (s.session) badges.push(rowBadge(t("connect.signedIn", { name: s.session }), (shownDown(p) ? "mode" : "fill-ok") + " session-badge"));
  return { ...rowMenuState(s), name, where: where === name ? "" : where, badges };
}

// settle puts a server's settings under its row while they are open, and takes them from any other row, as the row is drawn
// (the part, serverlist.tsx, calls it after it handed the row's head what it holds).
function settle(li: HTMLElement, s: Server) {
  if (conn.open === s.id && conn.panel && conn.panel.parentNode !== li) li.appendChild(conn.panel);
  if (conn.open === s.id && conn.panel) fillFacts(conn.panel, s);
  if (conn.open !== s.id) {
    const panel = li.querySelector(".server-panel");
    if (panel) panel.remove();
  }
}

// ACTS are what the part is given, the same at each drawing so that a row's head is made with the row and kept.
const ACTS: ListActs = { actions: rowActions, settle };

// renderMenu tells the ☰ (MassimoParts.menu) what it holds: the app's
// version where the bridge gave it, Sign out of all where there is a
// server, Forget all stored credentials where a login is kept, Exit where
// the app has it; the ☰ draws no button where it holds nothing. Add server
// and App settings are the page links' (renderPages).
export function renderMenu() {
  if (!conn.menu) return;
  conn.menu.show({
    version: conn.version,
    signOutAll: conn.servers.length > 0 && can("signOutAll"),
    forgetAll: conn.servers.some((s) => s.login),
    exit: can("exit"),
  });
}

// renderServers draws the list, the rows in the order of the names shown (byName), by the part (serverlist.tsx), which keeps
// a row by its server's id, so that a probe that answers keeps the focus and what is typed in the settings; then the ☰ and the
// page shown, and what the app is told is open (syncBack). followList calls it as the servers or their probes are written; the
// logic calls it itself only for what is no signal (the open panel, the sign-outs that run).
export function renderServers() {
  drawList(byName(conn.servers).map((s) => ({ s, state: rowState(s) })), ACTS);
  $("servers-empty").classList.toggle("hidden", conn.servers.length > 0);
  renderMenu();
  renderPages();
}

// followMenu keeps the ☰ to what conn holds (the app's version, the servers), from the page's start (AP AppPages v2.2, Block 35).
export function followMenu() {
  effect(() => {
    void [conn.version, conn.servers];
    untracked(renderMenu);
  });
}

// followList draws the list now and at each write of the servers and their probes, in the write's own task, so that what
// follows a write finds its rows (the focus on a server added). Untracked: what a row's drawing reads and writes is the
// parts' own.
export function followList() {
  effect(() => {
    void [conn.servers, conn.probes];
    untracked(renderServers);
  });
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): test_connect.py, test_connect_logic.py.
Object.assign(window, { rowBadge, stateBadge, shownName, savedAt, byName, rowMenuState, shownDown, shownPlain, renderMenu, renderServers });
