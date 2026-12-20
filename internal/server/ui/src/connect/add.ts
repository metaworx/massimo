// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/add.ts
 *
 * Adding a server on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's sections "adding a
 * server" and "the link that adds a server"): the server at the addresses probed, with the rules of AP ServerTrust (addServer,
 * takes), the server already in the list (fillsKnown), the server kept (saveNew) and the address typed (addAddress,
 * warnPlain).
 */

import { addressURLs, hasCA, hostOf, isPrivateHost, plainHTTP, plainOutside } from "./addresses";
import { addLink } from "./link";
import { shownName, renderServers } from "./list";
import { showPage } from "./pages";
import { renderFound } from "./found";
import { loadServers, probeServer } from "./probe";
import { askTrust } from "./trust";
import { $, conn, say, serverById } from "./state";
import type { ProbeResult, Server, TrustSheet } from "./types";

// addServer probes the addresses of a server to add and adds it at the
// first that answers, after the fingerprint sheet where its certificate
// is not one the phone trusts; what happened goes to the toast. A server
// already in the list by its node is left as it is (saveNew), with keep,
// a link's, not even an empty address of it filled. Where none answers,
// follow, the https:// address typed, is asked whether it redirects to a
// link (addLink). It resolves whether the server is in the list now.
//
// An address that redirects (D25-C) gives its target's address to the
// server only where it moved for good on the same host, over TLS from an
// address that passed, and the target passed its check. Else the address
// typed is saved, and unless it moved so, the user is asked first, naming
// both addresses: on the sheet of the target's certificate, or, where the
// phone trusts that one, about the redirect itself, whose certificate the
// server then trusts for that target (movedFp).
export async function addServer(urls: string[], { name, node, keep, follow }: { name?: string; node?: string; keep?: boolean; follow?: string }): Promise<boolean> {
  let results: ProbeResult[];
  try {
    results = (await conn.bridge!.probe(urls, "")) || [];
  } catch (e: any) {
    say(t("connect.noAnswer", { address: hostOf(urls[0]) }) + " " + e.message, { kind: "error" });
    return false;
  }
  // the step down from https:// to http:// is none for a node known with a CA (AP ServerTrust, D3-A)
  const caOverPlain = (x: ProbeResult | undefined): Server | null => (x && x.ok && x.node && plainHTTP(x.moved_to || x.url) && conn.servers.find((s) => s.node === x.node && hasCA(s))) || null;
  const r = results.find((x) => x && !caOverPlain(x) && (x.ok || (x.trusted === false && x.fingerprint)));
  if (!r) {
    const known = results.map(caOverPlain).find(Boolean);
    if (known) {
      say(t("connect.knownPlain", { name: shownName(known) }), { kind: "error" });
      return false;
    }
    const link = follow && conn.bridge!.followLink ? await conn.bridge!.followLink(follow).catch(() => null) : null;
    if (link) return addLink(link);
    const failed = results.find((x) => x && x.error);
    say(t("connect.noAnswer", { address: hostOf(urls[0]) }) + (failed ? " " + failed.error : ""), { kind: "error" });
    return false;
  }
  let answer = r;
  let fp = "";
  let movedFp = "";
  const sheet = (x: ProbeResult, trusted: boolean): TrustSheet => ({ url: x.moved_to || x.url, old: "", fresh: x.ca || x.fingerprint, ca: !!x.ca, from: x.moved_to ? x.url : "", trusted });
  const no = (key: string) => {
    say(t(key), { kind: "error" });
    return false;
  };
  if (!r.ok) {
    if (!(await askTrust(sheet(r, false)))) return no("connect.notTrusted");
    fp = r.fingerprint!;
    // the address typed is asked again with what was trusted, and has to lead where the sheet said
    try {
      [answer] = (await conn.bridge!.probe([r.url!], fp)) || [];
    } catch (e: any) {
      answer = { ok: false, error: e.message };
    }
    if (!answer || !answer.ok || (r.moved_to && answer.moved_to !== r.moved_to)) {
      say(t("connect.noAnswer", { address: hostOf(r.url) }) + (answer && answer.error ? " " + answer.error : ""), { kind: "error" });
      return false;
    }
  }
  // a target the first sheet did not name
  if (answer.moved_to && !takes(answer) && !(fp && r.moved_to)) {
    if (!(await askTrust(sheet(answer, true)))) return no("connect.movedNotAdded");
    // a server with a CA passes its check at every target; one without trusts the target's certificate beside its own
    if (!(fp && r.ca) && answer.fingerprint !== fp) movedFp = answer.fingerprint!;
  }
  const url = takes(answer) ? answer.moved_to! : answer.url || r.url!;
  return saveNew({ name, url, node: answer.node || node || "", fp, movedFp, keep });
}

// takes says whether a probe's redirect gives its target to the server:
// it moved for good on the same host (D25-C).
export function takes(x: ProbeResult): boolean {
  return !!x.moved_to && x.moved_for_good === true && new URL(x.moved_to).hostname === new URL(x.url!).hostname;
}

// fillsKnown reports whether Add may give a server already in the list
// the address url: only into its empty slot where, an https address that
// answers with the server's node and passes the check of its CA, or shows
// the very certificate pinned for it where it has none.
// Anything else (another certificate, http, an address in place of one it
// has, a server with no pin) is changed in its settings by hand.
async function fillsKnown(known: Server, where: "lan" | "remote", url: string): Promise<boolean> {
  if (!known.fp || known[where] || !url.startsWith("https://")) return false;
  let r;
  try {
    [r] = (await conn.bridge!.probe([url], known.fp, known.id)) || [];
  } catch (e: any) {
    return false;
  }
  return !!r && r.ok === true && !r.moved_to && r.node === known.node && (!!known.ca_fingerprint || r.fingerprint === known.fp);
}

// saveNew keeps a server that answered: a new one named as discovery
// heard its node where it did, else by its address, until discovery
// hears it (takeHeardName), opened at start where it is the first; one
// in the list by its node changes nothing of it (fillsKnown aside, and
// never with keep), and says where its address and certificate are
// changed. urls, a link's, are both addresses of a new one. The Add card
// closes, and the server's row takes the focus.
export async function saveNew({ name, url, node, fp, movedFp, keep, urls }: { name?: string; url: string; node?: string; fp?: string; movedFp?: string; keep?: boolean; urls?: { lan: string; remote: string } }): Promise<boolean> {
  const where = isPrivateHost(new URL(url).hostname) ? "lan" : "remote";
  const known = node ? conn.servers.find((s) => s.node === node) : null;
  const heard = node ? conn.heard[node] : "";
  let saved;
  try {
    if (known) {
      if (keep || !(await fillsKnown(known, where, url))) {
        say(t("connect.knownNotChanged", { name: known.name }), { kind: "error" });
        return false;
      }
      saved = await conn.bridge!.save(Object.assign({}, known, { [where]: url }));
    } else {
      const at = urls || { lan: where === "lan" ? url : "", remote: where === "remote" ? url : "" };
      saved = await conn.bridge!.save({ name: name || heard || hostOf(url), node, ...at, fp: "", ask: "start", push: false, start: conn.servers.length === 0 });
      if (fp) await conn.bridge!.trust(saved.id, fp, true);
      if (movedFp) await conn.bridge!.trust(saved.id, movedFp);
    }
  } catch (e: any) {
    say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
    return false;
  }
  await loadServers();
  conn.found = conn.found.filter((f) => !(node && f.node === node) && f.url !== url);
  renderFound();
  showPage(null);
  renderServers();
  say(known ? t("connect.known", { name: saved.name }) : t("connect.added", { name: saved.name }));
  const open = document.querySelector<HTMLElement>(`.server-row[data-id="${CSS.escape(saved.id)}"] .server-open`);
  if (open) open.focus();
  probeServer(serverById(saved.id));
  return true;
}

// addAddress adds the server at the address typed; one that is not an
// address is said under the field, where it is typed.
export async function addAddress() {
  const input = $<HTMLInputElement>("add-address");
  const msg = $("add-msg");
  const text = input.value.trim();
  const button = $("add-form").querySelector<HTMLButtonElement>("button[type=submit]");
  // a pasted link, read by its form alone, which sends nothing
  const link = conn.bridge!.readLink ? await conn.bridge!.readLink(text).catch(() => null) : null;
  let add;
  if (link) add = () => addLink(link);
  else {
    const urls = addressURLs(text);
    if (!urls.length) {
      showResult(msg, t("connect.badAddress"), false, true);
      input.focus();
      return;
    }
    add = () => addServer(urls, { follow: /^https:\/\//i.test(text) ? text : "" });
  }
  showResult(msg, "", false);
  if (await whileBusy(button, add)) {
    input.value = "";
    warnPlain();
  }
}

// warnPlain warns under the address of a plain-HTTP URL typed outside
// the home network.
export function warnPlain() {
  const urls = addressURLs($<HTMLInputElement>("add-address").value);
  $("add-warn").classList.toggle("hidden", !(urls.length === 1 && plainOutside(urls[0])));
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// TEMPORARY: each goes once the last section that reads it has moved, with connect.js.
Object.assign(window, { addServer, addAddress, warnPlain });
// PERMANENT: the tests call it by its name (D37-A; test_connect_logic.py).
Object.assign(window, { takes });
