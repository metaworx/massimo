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
import { syncBack } from "./back";
import { addServer, saveNew, takes } from "./add";
import { shownName } from "./list";
import { showPage } from "./pages";
import { $, conn, say } from "./state";
import type { LinkData } from "./types";

// askLink shows the server a link names, its name and addresses as the
// link gives them, and resolves true when the user adds it; Back closes it
// as Cancel does (syncBack, closeTop).
export function askLink(link: LinkData): Promise<boolean> {
  const dlg = $<HTMLDialogElement>("link-dialog");
  $("link-name").textContent = link.name || hostOf(link.addresses[0]);
  clear($("link-addresses"));
  for (const a of link.addresses) $("link-addresses").appendChild(textEl("li", a));
  return new Promise((resolve) => {
    let add = false;
    $("link-add").onclick = () => {
      add = true;
      dlg.close();
    };
    $("link-cancel").onclick = () => dlg.close();
    dlg.onclose = () => {
      $("link-add").onclick = null;
      $("link-cancel").onclick = null;
      dlg.onclose = null;
      resolve(add);
      syncBack();
    };
    dlg.showModal();
    $("link-cancel").focus();
    syncBack();
  });
}

// addLink adds the server of a link, after asking (AP ServerTrust, "The
// link and its code"). A link of a node the list has changes nothing of the
// saved server and sends nothing. Nothing of the link's addresses is asked
// before the user adds. No fingerprint is compared where an address answers
// with the link's node and a CA of the link's fingerprint, or with the
// link's node over a certificate the phone trusts; else the server is added
// as at an address typed, its trust question asked. It resolves whether the
// server was added.
export async function addLink(link: LinkData): Promise<boolean> {
  if (link.error) {
    say(t(link.error === "newer" ? "connect.link.newer" : "connect.link.none"), { kind: "error" });
    return false;
  }
  const known = () => conn.servers.find((s) => s.node === link.node);
  if (known()) {
    say(t("connect.knownNotChanged", { name: shownName(known()!) }), { kind: "error" });
    return false;
  }
  if (!(await askLink(link))) return false;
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
  const where = (url: string) => (isPrivateHost(new URL(url).hostname) ? "lan" : "remote");
  const urls = { lan: "", remote: "" };
  // the addresses that answered first; then, where a CA is pinned, which alone can answer at them, the link's others
  for (const u of fp ? [...ours, ...link.addresses] : ours) urls[where(u)] = urls[where(u)] || u;
  return saveNew({ name: link.name, url: ours[0]!, node: link.node, fp, keep: true, urls });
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
      showPage(null);
      await addLink(link);
      conn.linkWaits = true; // the app keeps one link: another may have come
    }
  } catch (e: any) {
    say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
  } finally {
    conn.linking = false;
  }
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// TEMPORARY: each goes once the last section that reads it has moved, with connect.js.
Object.assign(window, { takeLinks });
