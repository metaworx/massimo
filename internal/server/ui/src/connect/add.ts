// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/add.ts
 *
 * Adding a server on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's sections "adding a
 * server" and "the link that adds a server"): the server at the addresses probed, with the rules of AP ServerTrust (addServer,
 * takes), a new server with a box CA confirmed by the password (signin.tsx, D55-A), the rule of plain HTTP for a new server (savedURL, AP AppPages v2.2, Block 31, D57-A), the server already in the
 * list (fillsKnown), the phone's own server, which is "This phone" alone (openOwn of core.ts), the server kept (saveNew) and
 * the address typed (addAddress, warnPlain).
 */

import { addressURLs, hasCA, hostOf, isPrivateHost, originOf, plainHTTP, plainOutside } from "./addresses";
import { openOwn, ownServer } from "./core";
import { addLink } from "./link";
import { savedAt, shownName } from "./list";
import { askSheet } from "./move";
import { askSignIn } from "./signin";
import { showPage } from "./pages";
import { addEls } from "./addform";
import { loadServers, probeServer } from "./probe";
import { inSheets } from "./queue";
import { askTrust } from "./trust";
import { conn, say, serverById } from "./state";
import type { ProbeResult, Server, TrustSheet } from "./types";

// addServer probes the addresses of a server to add and adds it at the
// first that answers; where its certificate is not one the phone trusts, a
// new server is confirmed by the password where it shows a box CA, and else
// by the user's own link or fingerprint of it (askSignIn); what happened goes
// to the toast. A server already in the list by its node is left as it is
// (saveNew). Where none answers, follow, the https:// address typed, is asked
// whether it redirects to a link (addLink). It resolves whether the server is
// in the list now.
//
// An address that redirects (D25-C) gives its target's address to the
// server only where it moved for good on the same host, over TLS from an
// address that passed, and the target passed its check. Else the address
// typed is saved, and unless it moved so, the user is asked first, naming
// both addresses: above the sign-in or the comparison, or, where the phone
// trusts the target's certificate, about the redirect itself, whose
// certificate the server then trusts for that target (movedFp).
//
// A new server is added over plain HTTP only where typed says that the user
// typed http:// in front of its address, and after a question (AP AppPages
// v2.2, Block 31, D57-A). Without it a plain answer adds nothing and is said
// so, a redirect to another host as that. One that redirects to https:// on
// the same host goes on at that target, its address saved, typed http:// or
// not (savedURL). A server already in the list is left as it is, as above.
//
// own is the server on the phone, which openCore adds at the loopback address
// the app gave (AP MobileApp v2.0, Block 7): plain HTTP at 127.0.0.1 never
// leaves the phone, so it is added there with no question. Without own, what
// answers that turns out to be that server is not added (openOwn), and a start
// of it under way is waited for before anything is asked (ownServer).
export async function addServer(urls: string[], { name, node, follow, typed, own }: { name?: string; node?: string; follow?: string; typed?: boolean; own?: boolean }): Promise<boolean> {
  // the phone's own server answers at none of its addresses until it runs
  if (!own) await ownServer();
  let results: ProbeResult[];
  try {
    results = (await conn.bridge!.probe(urls, "")) || [];
  } catch (e: any) {
    say(t("connect.noAnswer", { address: hostOf(urls[0]) }) + " " + e.message, { kind: "error" });
    return false;
  }
  if (!own) {
    const opened = await openOwn([{ node }, ...results]);
    if (opened !== null) return opened;
  }
  // the step down from https:// to http:// is none for a node known with a CA (AP ServerTrust, D3-A)
  const caOverPlain = (x: ProbeResult | undefined): Server | null => (x && x.ok && x.node && plainHTTP(x.moved_to || x.url) && conn.servers.find((s) => s.node === x.node && hasCA(s))) || null;
  const known = (id: string | undefined) => !!id && conn.servers.some((s) => s.node === id);
  // the phone's own server, at its loopback address
  const atHome = (url: string) => !!own && new URL(url).hostname === "127.0.0.1";
  // whether what answers may give a server: not a new one over plain HTTP that the user did not ask for
  const mayAdd = (x: ProbeResult) => !!typed || !plainHTTP(savedURL(x)) || atHome(savedURL(x)) || known(x.node || node);
  // why a plain answer adds nothing: it redirects to another host, or it is all the server gives
  const plainOnly = (x: ProbeResult) => {
    const away = !!x.moved_to && new URL(x.moved_to).hostname !== new URL(x.url!).hostname;
    say(away && plainHTTP(x.url) ? t("connect.fpMoved", { from: originOf(x.url!), address: originOf(x.moved_to!) }) : t("connect.plainFound", { address: hostOf(x.url) }), { kind: "error" });
    return false;
  };
  const answers = results.filter((x) => x && !caOverPlain(x) && (x.ok || (x.trusted === false && x.fingerprint)));
  const r = answers.find(mayAdd);
  if (!r) {
    const withCA = results.map(caOverPlain).find(Boolean);
    if (withCA) {
      say(t("connect.knownPlain", { name: shownName(withCA) }), { kind: "error" });
      return false;
    }
    const link = follow && conn.bridge!.followLink ? await conn.bridge!.followLink(follow).catch(() => null) : null;
    if (link) return addLink(link);
    if (answers.length) return plainOnly(answers[0]!);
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
    const url = r.moved_to || r.url!;
    // a server the list has, by the node discovery heard or by what it shows, goes the way it goes today, nothing sent
    const listed = conn.servers.find((s) => (node && s.node === node) || (r.ca && r.ca === s.ca_fingerprint) || (s.fp && r.fingerprint === s.fp));
    if (listed) return saveNew({ name, url, node: listed.node, asked: r.url });
    // a new server: the password confirms it where it shows a box CA (D55-A), else the user's own text (D56-A)
    const got = await askSignIn({ url, from: r.moved_to ? r.url : "", node: node || "", ca: "", name: name || "", addresses: [], link: false, shows: { fp: r.fingerprint!, ca: r.ca || "" } });
    if (got !== "matched") return got === true;
    fp = r.fingerprint!;
    // the address typed is asked again with the certificate compared, and has to lead where the sheet said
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
  const asked = answer.url || r.url!;
  const url = savedURL({ ...answer, url: asked });
  // the target itself is saved, so that nothing is trusted beside the server's own address
  if (url === answer.moved_to) movedFp = "";
  const id = answer.node || node || "";
  if (plainHTTP(url) && !known(id) && !atHome(url)) {
    if (!typed) return plainOnly({ ...answer, url });
    if (!(await askPlain(url))) return false;
  }
  return saveNew({ name, url, node: id, fp, movedFp, asked });
}

// savedURL is the address a probe's answer gives a new server: its redirect's
// target where the redirect gives it (takes), and where a plain address leads
// to https:// on the same host; else the address asked (AP AppPages v2.2,
// Block 31, D57-A).
export function savedURL(x: ProbeResult): string {
  const stepsUp = !!x.moved_to && plainHTTP(x.url) && !plainHTTP(x.moved_to) && new URL(x.moved_to).hostname === new URL(x.url!).hostname;
  return takes(x) || stepsUp ? x.moved_to! : x.url!;
}

// askPlain asks whether the server at url, typed with http://, is added
// without encryption, and resolves true at the button that does: the
// question sheet, the focus on Cancel, at its turn in the sheets' queue.
async function askPlain(url: string): Promise<boolean> {
  const what = { text: t("connect.plainAdd", { address: hostOf(url) }), yes: t("connect.plainAddYes"), no: t("action.cancel"), warn: true };
  return (await inSheets("move-dialog", () => askSheet(what))) === "yes";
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
export async function saveNew({ name, url, node, fp, linkCa, movedFp, keep, urls, asked }: { name?: string; url: string; node?: string; fp?: string; linkCa?: string; movedFp?: string; keep?: boolean; urls?: { lan: string; remote: string }; asked?: string }): Promise<boolean> {
  const where = isPrivateHost(new URL(url).hostname) ? "lan" : "remote";
  const known = node ? conn.servers.find((s) => s.node === node) : null;
  const heard = node ? conn.heard[node] : "";
  let saved;
  try {
    if (known) {
      if (keep || !(await fillsKnown(known, where, url))) {
        say(t("connect.knownNotChanged", { name: known.name, address: savedAt(known) }), { kind: "error" });
        return false;
      }
      saved = await conn.bridge!.save(Object.assign({}, known, { [where]: url }));
    } else {
      const at = urls || { lan: where === "lan" ? url : "", remote: where === "remote" ? url : "" };
      saved = await conn.bridge!.save({ name: name || heard || hostOf(url), node, ...at, fp: "", ask: "start", push: false, start: conn.servers.length === 0, ...(linkCa ? { link_ca: linkCa } : {}) });
      if (fp) await conn.bridge!.trust(saved.id, fp, true);
      if (movedFp) await conn.bridge!.trust(saved.id, movedFp);
    }
  } catch (e: any) {
    say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
    return false;
  }
  await loadServers();
  // the entry of the server added: by its node, by the address saved, or by the one asked, which a redirect leads from
  conn.found = conn.found.filter((f) => !(node && f.node === node) && f.url !== url && f.url !== asked);
  showPage(null);
  say(known ? t("connect.known", { name: saved.name }) : t("connect.added", { name: saved.name }));
  const open = document.querySelector<HTMLElement>(`.server-row[data-id="${CSS.escape(saved.id)}"] .server-open`);
  if (open) open.focus();
  probeServer(serverById(saved.id));
  return true;
}

// addAddress adds the server at the address typed; one that is not an
// address is said under the field, where it is typed.
export async function addAddress() {
  const { input, msg, submit: button } = addEls();
  const text = input.value.trim();
  // a pasted link, read by its form alone, which sends nothing
  const link = conn.bridge!.readLink ? await conn.bridge!.readLink(text).catch(() => null) : null;
  // an invitation's link holds a one-time code: the field keeps it in no case
  const invited = !!link?.user;
  let add;
  if (link) add = () => addLink(link);
  else {
    const urls = addressURLs(text);
    if (!urls.length) {
      showResult(msg, t("connect.badAddress"), false, true);
      input.focus();
      return;
    }
    add = () => addServer(urls, { follow: /^https:\/\//i.test(text) ? text : "", typed: /^http:\/\//i.test(text) });
  }
  showResult(msg, "", false);
  if ((await whileBusy(button, add)) || invited) {
    input.value = "";
    warnPlain();
  }
}

// warnPlain warns under the address of a plain-HTTP URL typed outside
// the home network.
export function warnPlain() {
  const { input, warn } = addEls();
  const urls = addressURLs(input.value);
  warn.classList.toggle("hidden", !(urls.length === 1 && plainOutside(urls[0])));
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): test_connect_logic.py.
Object.assign(window, { takes, savedURL });
