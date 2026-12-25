// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/remote.ts
 *
 * The question of a public address on the apps' connect page (AP ServerTrust v1.4, Block 13, D57-B; carried into a module of
 * its own by AP AppPages v2.2, Block 34): whether a server added from the LAN also takes the address its link lists, asked
 * once in the move sheet (askSheet of move.ts).
 */

import { askSheet } from "./move";
import { keepServer, probeServer } from "./probe";
import { inSheets, sheets } from "./queue";
import { can, conn, say, serverById } from "./state";

// askRemote asks the user once whether a server added from the LAN, which has no
// public address, also takes the one its link lists, when away from home (AP
// ServerTrust v1.4, Block 13, D57-B). The app reads the link over the session it
// holds (remoteOffer) and offers the one public https address it lists, none
// where the server has one, the link lists none or several, or the user said No
// to it; the question names the host as the app dials it, and in its own
// letters beside it where it has others. The address is used after Yes alone:
// the app saves it as the server's remote address and learns its home
// addresses (remoteAnswer), which it does for the address it offered alone; No
// keeps that it was declined, so that it is not asked again; Escape and Back
// answer nothing, and it is asked again when the page loads again. One link is
// read for a server each page load. As the move sheet, the question never
// queues: where a sheet is asked, open or waiting, or another dialog is open, or
// another server's question shows, nothing is asked, and the server's turn
// comes at a later check (remoteTried forgets it).
export async function askRemote(id: string, url: string) {
  if (!can("remoteOffer") || !can("remoteAnswer") || conn.remoteTried.has(id) || sheetsBusy()) return;
  const s = serverById(id);
  if (!s || s.remote || !String(url).startsWith("https://")) return;
  conn.remoteTried.add(id);
  let offer;
  try {
    offer = await conn.bridge!.remoteOffer!(id, url);
  } catch (e) {
    conn.remoteTried.delete(id); // the next check reads the link again
    return;
  }
  if (!offer || !offer.address || !offer.host) return;
  const address = offer.address;
  const now = serverById(id);
  if (!now || now.remote) return;
  if (now.node !== s.node) {
    conn.remoteTried.delete(id); // another node took the place: the new one is asked at a later check
    return;
  }
  if (sheetsBusy()) {
    conn.remoteTried.delete(id); // asked at a later check, once the question or the sheet shown is answered
    return;
  }
  let text = t("connect.remoteText", { host: offer.host });
  if (offer.unicode) text += " " + t("connect.remoteIdn", { host: offer.host, unicode: offer.unicode });
  conn.remoteAsking = true;
  let answer;
  try {
    answer = await inSheets("move-dialog", () => {
      // at the sheet's turn the server must still be as it was offered for
      const cur = serverById(id);
      if (cur && !cur.remote && cur.node !== s.node) conn.remoteTried.delete(id); // asked at a later check, as the node it is now
      if (!cur || cur.remote || cur.node !== s.node) return Promise.resolve("" as const);
      return askSheet({ title: t("connect.remoteTitle", { name: cur.name }), text, yes: t("connect.remoteYes"), no: t("connect.remoteNo") });
    });
  } finally {
    conn.remoteAsking = false;
  }
  if (answer !== "yes" && answer !== "no") return;
  try {
    const saved = await conn.bridge!.remoteAnswer!(id, address, answer === "yes", url);
    if (saved) await probeServer(keepServer(saved));
  } catch (e: any) {
    say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
  }
}

// sheetsBusy reports whether a question of a public address may not be put now: another server's is asked, from the moment its
// link was read until it is answered (the links of two servers may be read at once, and the first to be read asks), a sheet is
// asked or waits (the sheets' queue), or a dialog is open, as askMove asks it.
function sheetsBusy(): boolean {
  return conn.remoteAsking || sheets.active || sheets.waiting.length > 0 || !!document.querySelector("dialog[open]");
}
