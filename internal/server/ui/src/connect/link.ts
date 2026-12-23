// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/link.ts
 *
 * The link that adds a server on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the
 * link that adds a server (contract version 12)"): the question what a link names (askLink), the server of a link added after
 * it, by AP ServerTrust's rules (addLink), and the links an intent carried, asked about one after the other (takeLinks).
 */

import { hostOf, isPrivateHost } from "./addresses";
import { addServer, saveNew, takes } from "./add";
import { savedAt, shownName } from "./list";
import { showPage } from "./pages";
import { inSheets } from "./queue";
import { showLink } from "./sheets";
import { conn, say } from "./state";
import type { LinkData } from "./types";

// askLink shows the server a link names, its name and addresses as the
// link gives them, and resolves true when the user adds it; Back closes it
// as Cancel does (syncBack, closeTop). A link that comes while another sheet
// is asked or open waits its turn (inSheets). With skip, a function that
// finds the link's server saved at its turn, the sheet is not shown, and the
// answer is null; turn is called at the turn, before the sheet is drawn.
export function askLink(link: LinkData, { skip, turn }: { skip?: () => unknown; turn?: () => void } = {}): Promise<boolean | null> {
  return inSheets<boolean | null>("link-dialog", () => {
    if (turn) turn();
    return skip && skip() ? Promise.resolve(null) : linkSheet(link);
  });
}

// linkSheet draws and shows askLink's sheet, at its turn in the queue.
function linkSheet(link: LinkData): Promise<boolean> {
  // a link without addresses fails here, before anything is shown, and the ask with it
  return showLink({ name: link.name || hostOf(link.addresses[0]), addresses: link.addresses.slice() });
}

// addLink adds the server of a link, after asking (AP ServerTrust, "The
// link and its code"). A link of a node the list has changes nothing of the
// saved server and sends nothing. Nothing of the link's addresses is asked
// before the user adds. No fingerprint is compared where an address answers
// with the link's node and a CA of the link's fingerprint, or with the
// link's node over a certificate the phone trusts; else the server is added
// as at an address typed, its trust question asked. Where the link has a
// `ca` and the address answered over a certificate the phone trusts, the key
// of the address's signed answer must be the link's (checkLinkCa): a server
// whose key is another's is not added, and one whose key is the link's takes
// the link's other addresses and has the key pinned as confirmed. It resolves
// whether the server was added. turn, where given, is called as the link's turn comes:
// at its sheet's turn in the queue, or at once where no sheet is asked
// (takeLinks shows the first page then, AP AppPages v2.2, Block 33). A link
// that waited behind another asks again whether its node is in the list now.
export async function addLink(link: LinkData, turn?: () => void): Promise<boolean> {
  if (link.error) {
    if (turn) turn();
    say(t(link.error === "newer" ? "connect.link.newer" : "connect.link.none"), { kind: "error" });
    return false;
  }
  const known = () => conn.servers.find((s) => s.node === link.node);
  const knownSaid = () => say(t("connect.knownNotChanged", { name: shownName(known()!), address: savedAt(known()!) }), { kind: "error" });
  if (known()) {
    if (turn) turn();
    knownSaid();
    return false;
  }
  const asked = await askLink(link, { skip: known, turn });
  if (asked === null) {
    knownSaid();
    return false;
  }
  if (!asked) return false;
  // the sheet that was open before this one may have added the same server, its save still on its way as this one opened
  if (known()) {
    knownSaid();
    return false;
  }
  let results;
  try {
    results = (await conn.bridge!.probe(link.addresses, "")) || [];
  } catch (e: any) {
    say(t("connect.noAnswer", { address: hostOf(link.addresses[0]) }) + " " + e.message, { kind: "error" });
    return false;
  }
  // the addresses that are the link's server without a question, and the fingerprint its CA signed
  const ours: string[] = [];
  let fp = "";
  for (const r of results) {
    if (!r) continue;
    let answer = r;
    let pinned = "";
    if (!r.ok) {
      if (!(r.trusted === false && r.fingerprint && link.ca && r.ca === link.ca)) continue;
      [answer] = (await conn.bridge!.probe([r.url!], r.fingerprint).catch(() => [])) || [];
      pinned = r.fingerprint;
    }
    if (!answer || !answer.ok || answer.node !== link.node || (answer.moved_to && !takes(answer))) continue;
    ours.push(takes(answer) ? answer.moved_to! : answer.url || r.url!);
    if (!fp) fp = pinned;
  }
  if (!ours.length) return addServer(link.addresses, { name: "", node: "", keep: true });
  // an address the phone trusts answered: the link's `ca` is compared with the key it proves (the app pins the key on a match)
  let linkCa = "";
  if (!fp && link.ca && conn.bridge!.linkKey) {
    const checked = await checkLinkCa(link, ours);
    if (checked === false) return false;
    if (checked) linkCa = link.ca;
  }
  const where = (url: string) => (isPrivateHost(new URL(url).hostname) ? "lan" : "remote");
  const urls = { lan: "", remote: "" };
  // the addresses that answered first; then, where a CA is pinned, which alone can answer at them, the link's others
  for (const u of fp || linkCa ? [...ours, ...link.addresses] : ours) urls[where(u)] = urls[where(u)] || u;
  return saveNew({ name: link.name, url: ours[0]!, node: link.node, fp, linkCa, keep: true, urls });
}

// checkLinkCa compares the link's `ca` with the key that the signed answer of
// the first of urls the app asks proves (linkKey): true for a match, which
// the app keeps for the save, false for no match or an address that did not
// prove itself, said as such, nothing added, and null where no address is
// asked (plain, or written as a number), so that the link's `ca` stays unused
// as it was.
async function checkLinkCa(link: LinkData, urls: string[]): Promise<boolean | null> {
  for (const url of urls) {
    let r;
    try {
      r = await conn.bridge!.linkKey!(url, link.node!, link.ca!);
    } catch (e) {
      say(t("connect.link.unproven", { address: hostOf(url) }), { kind: "error" });
      return false;
    }
    if (!r) continue;
    if (!r.match) {
      say(t("connect.link.caOther", { address: hostOf(url) }), { kind: "error" });
      return false;
    }
    return true;
  }
  return null;
}

// takeLinks asks about the link an intent carried, and about those that
// arrive meanwhile, one after the other. One whose event comes while the
// app's answer that none waits is still on its way is asked for again.
export async function takeLinks() {
  if (!conn.bridge!.takeLink) return;
  conn.linkWaits = true;
  if (conn.linking) return; // the loop under way sees linkWaits
  conn.linking = true;
  try {
    while (conn.linkWaits) {
      conn.linkWaits = false;
      const link = await conn.bridge!.takeLink();
      if (!link) continue;
      await addLink(link, () => showPage(null));
      conn.linkWaits = true; // the app keeps one link: another may have come
    }
  } catch (e: any) {
    say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
  } finally {
    conn.linking = false;
  }
}
