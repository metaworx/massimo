// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/found.ts
 *
 * Discovery on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "discovery"): the search
 * for servers on the LAN (search), the name discovery heard for a saved one (namedByAddress, takeHeardName), a server found
 * (onFound, foundRow) and the list of those found with the search's state (plainState, renderFound).
 */

import { addServer } from "./add";
import { hostOf, serviceURL } from "./addresses";
import { renderServers, showWhere } from "./list";
import { maybeMoveLan } from "./move";
import { keepServer } from "./probe";
import { $, conn, SEARCH_MS, serverById } from "./state";
import type { FoundServer, FoundService, Server } from "./types";

// search asks the app to look for servers on the LAN; they arrive as
// found events while it runs.
export async function search() {
  if (conn.searching) return;
  conn.searching = true;
  conn.searchError = "";
  renderFound();
  try {
    await conn.bridge!.discover(SEARCH_MS);
  } catch (e: any) {
    conn.searchError = e.message;
  }
  conn.searching = false;
  renderFound();
}

// namedByAddress reports whether a server is still named by one of its
// addresses, as the page names a server added by its address (saveNew)
// or saved without a name (saveSettings): not by a name the user gave.
export function namedByAddress(s: Server): boolean {
  return [s.lan, s.remote].some((u) => u && s.name === hostOf(u));
}

// takeHeardName names a saved server by the name discovery heard for its
// node while it is still named by its address; a name the user gave it
// stays. It resolves the server as it stands.
async function takeHeardName(s: Server, name: string): Promise<Server> {
  if (!name || name === s.name || !namedByAddress(s)) return s;
  try {
    keepServer(await conn.bridge!.save(Object.assign({}, s, { name })));
  } catch (e) {
    return s; // named again at the next search
  }
  renderServers();
  return serverById(s.id) || s;
}

// onFound takes a server discovery found: a saved one by its node takes
// the name heard where it is named by its address (takeHeardName), then
// is noted for its LAN address (maybeMoveLan); any other is offered.
export function onFound(svc: FoundService) {
  const url = svc && serviceURL(svc);
  if (!url) return;
  const node = String(svc.node || "");
  const name = String(svc.name || "");
  const saved = node ? conn.servers.find((s) => s.node === node) : null;
  if (node) {
    conn.seen[node] = url;
    conn.heard[node] = name;
  }
  if (saved) {
    takeHeardName(saved, name).then(maybeMoveLan);
    return;
  }
  const f = { name: name || hostOf(url), url, node };
  const i = conn.found.findIndex((x) => (node && x.node === node) || x.url === url);
  if (i >= 0) conn.found[i] = f;
  else conn.found.push(f);
  renderFound();
}

function foundRow(f: FoundServer): HTMLElement {
  const li = fromTemplate("tpl-found");
  li.dataset.url = f.url;
  const add = li.querySelector<HTMLElement>(".found-add")!;
  add.addEventListener("click", () => whileBusy(add, () => addServer([f.url], { name: f.name, node: f.node })));
  return li;
}

// plainState says a neutral state in its element (the search's, the server
// on the phone's): a result line of a state, with neither colour nor ×, nor
// end, in the colours of the element's own classes (showResult), taken back
// where there is no text; said only where the text changed, so that a
// screen reader is not told the same state at every render.
export function plainState(el: HTMLElement, text: string) {
  if (el.textContent !== text) showResult(el, text, true, true, null, true);
}

// renderFound brings the found servers up to date row by row, and says
// how the search goes.
export function renderFound() {
  const list = $("found-list");
  const rows = new Map<string | undefined, HTMLElement>([...list.children].map((li: any) => [li.dataset.url, li]));
  for (const f of conn.found) {
    let li = rows.get(f.url);
    rows.delete(f.url);
    if (!li) {
      li = foundRow(f);
      list.appendChild(li);
    }
    li.querySelector(".found-name")!.textContent = f.name;
    showWhere(li.querySelector<HTMLElement>(".found-where")!, hostOf(f.url), f.name);
  }
  for (const li of rows.values()) li.remove();
  let state = "";
  if (conn.searching) state = t("connect.searching");
  else if (conn.searchError) state = t("connect.searchFailed", { error: conn.searchError });
  else if (!conn.found.length) state = t("connect.foundNone");
  plainState($("found-state"), state);
  setBusy($("search-btn"), conn.searching);
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// TEMPORARY: each goes once the last section that reads it has moved, with connect.js.
Object.assign(window, { search, onFound, plainState });
// PERMANENT: the tests call it by its name (D37-A; test_connect_logic.py).
Object.assign(window, { namedByAddress });
