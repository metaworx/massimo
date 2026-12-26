// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/found.ts
 *
 * Discovery on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "discovery"): the search
 * for servers on the LAN (search), the name discovery heard for a saved one (namedByAddress, takeHeardName), a server found
 * (onFound), and the state line's text (plainState). The list of those found, the search's state and the button are a part
 * since Block 29 (foundlist.tsx, drawn by addcard.tsx), which follow the fields of conn this module writes.
 */

import { hostOf, plainHTTP, serviceURL } from "./addresses";
import { ownNode } from "./core";
import { maybeMoveLan } from "./move";
import { keepServer } from "./probe";
import { conn, SEARCH_MS, serverById } from "./state";
import type { FoundServer, FoundService, Server } from "./types";

// search asks the app to look for servers on the LAN; they arrive as
// found events while it runs.
export async function search() {
  if (conn.searching) return;
  conn.searching = true;
  conn.searchError = "";
  try {
    await conn.bridge!.discover(SEARCH_MS);
  } catch (e: any) {
    conn.searchError = e.message;
  }
  conn.searching = false;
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
  let saved: Server;
  try {
    saved = await conn.bridge!.save(Object.assign({}, s, { name }));
  } catch (e) {
    return s; // named again at the next search
  }
  keepServer(saved); // outside the try: a failed drawing is no failed save
  return serverById(s.id) || s;
}

// onFound takes a server discovery found: a saved one by its node takes
// the name heard where it is named by its address (takeHeardName), then
// is noted for its LAN address (maybeMoveLan); any other is offered, but
// for the phone's own while it runs or starts (ownNode; AP MobileApp v2.3).
export function onFound(svc: FoundService) {
  const url = svc && serviceURL(svc);
  if (!url) return;
  const node = String(svc.node || "");
  const name = String(svc.name || "");
  const saved = node ? conn.servers.find((s) => s.node === node) : null;
  if (node) {
    conn.seen = { ...conn.seen, [node]: url };
    conn.heard = { ...conn.heard, [node]: name };
  }
  const own = !!node && node === ownNode();
  if (saved || own) {
    // an entry left at this address, or for this node, is a server saved now
    // (AP AppPages v2.2, Block 32, D43-A); the phone's own takes those of its
    // node alone, so that an announcement that claims it at another server's
    // address hides nothing
    const left = (x: FoundServer) => x.node === node || (!own && x.url === url);
    if (conn.found.some(left)) conn.found = conn.found.filter((x) => !left(x));
    if (saved) takeHeardName(saved, name).then(maybeMoveLan);
    return;
  }
  conn.found = offer(conn.found, { name: name || hostOf(url), url, node });
}

// offer is the list of servers found once f is heard. One entry an address
// and one a server (AP AppPages v2.2, Block 32, D43-A): what is heard
// replaces the entry with its node or its address where the list has one,
// and an entry left at that address by an older announcement goes. An
// announcement without TLS never replaces one with TLS of the same node (AP
// AppPages v2.2, Block 31, D57-A).
export function offer(list: FoundServer[], f: FoundServer): FoundServer[] {
  if (f.node && plainHTTP(f.url) && list.some((x) => x.node === f.node && !plainHTTP(x.url))) return list;
  const same = (x: FoundServer) => (!!f.node && x.node === f.node) || x.url === f.url;
  const at = list.findIndex(same);
  const found = list.filter((x) => !same(x));
  found.splice(at < 0 ? found.length : at, 0, f);
  return found;
}

// plainState says a neutral state in its element (the search's, the server
// on the phone's): a result line of a state, with neither colour nor ×, nor
// end, in the colours of the element's own classes (showResult), taken back
// where there is no text; said only where the text changed, so that a
// screen reader is not told the same state at every render.
export function plainState(el: HTMLElement, text: string) {
  if (el.textContent !== text) showResult(el, text, true, true, null, true);
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): test_connect_logic.py.
Object.assign(window, { namedByAddress, offer });
