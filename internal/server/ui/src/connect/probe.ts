// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/probe.ts
 *
 * A server's probe on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the
 * servers"): the list read from the app, a server kept in it, what a probe result tells of a certificate, what the app needs
 * of a server, the probe's reading (probeState, which AP ServerTrust's rule of a plain answer and a CA is part of), the probe
 * of a server at its two addresses and the check of the session the app holds for it.
 */

import { hasCA, plainHTTP } from "./addresses";
import { hasPending } from "./login";
import { maybeMoveLan } from "./move";
import { askRemote } from "./remote";
import { can, conn, say, serverById, takeBack } from "./state";
import type { Probe, ProbeCert, ProbeResult, Server } from "./types";

export async function loadServers() {
  let list: Server[] = [];
  try {
    list = (await conn.bridge!.servers()) || [];
  } catch (e: any) {
    say(t("connect.loadFailed", { error: e.message }), { kind: "error" });
  }
  // written outside the try: the list is drawn in the write (followList), and a failed drawing is no failed read
  conn.servers = list;
}

// keepServer puts a server as the app saved it in the list.
export function keepServer(saved: Server): Server {
  const i = conn.servers.findIndex((s) => s.id === saved.id);
  conn.servers = i >= 0 ? conn.servers.map((x, k) => (k === i ? saved : x)) : [...conn.servers, saved];
  return saved;
}

// certOf is what a probe result tells of the certificate at its address
// (docs/app.md, "A probe result"), null for plain HTTP.
export function certOf(r: ProbeResult | null | undefined): ProbeCert | null {
  if (!r || !r.fingerprint) return null;
  return {
    fingerprint: r.fingerprint,
    self_signed: !!r.self_signed,
    subject: String(r.subject || ""),
    issuer: String(r.issuer || ""),
    names: Array.isArray(r.names) ? r.names.map(String) : [],
    not_before: String(r.not_before || ""),
    not_after: String(r.not_after || ""),
    // the box's CA, where it signed the certificate (contract version 11)
    ca: String(r.ca || ""),
    ca_names: Array.isArray(r.ca_names) ? r.ca_names.concat(r.ca_addresses || []).map(String) : [],
    ca_excluded: Array.isArray(r.ca_excluded) ? r.ca_excluded.map(String) : [],
  };
}

// APP_NEEDS are the features of a server's /healthz that this app needs of it, by name, which a server must list for the app to say
// nothing of it (AP AppPages v1.4, Block 22, D30-A). The app names a feature when it starts to need one; none today.
const APP_NEEDS: string[] = [];

// versionNote is what a server's last answer says cannot work with this app: old, where the app's contract number (massimo.version)
// is below the answer's app_contract.min, and lacks, the features of APP_NEEDS the answer's list does not hold. It only shows a
// message (the unsigned /healthz is no proof) and blocks nothing; an answer that did not come says nothing.
export function versionNote(p: Probe | undefined) {
  const answered = p && (p.state === "lan" || p.state === "remote");
  const number = conn.bridge && typeof conn.bridge.version === "number" ? conn.bridge.version : null;
  const lacks = answered ? APP_NEEDS.filter((name) => !p.features || !Object.prototype.hasOwnProperty.call(p.features, name)) : [];
  return { old: !!answered && number !== null && p.appMin! > number, lacks };
}

// probeState reads a server's probe: the first address that answered
// with the server's node, the LAN one first, with its certificate and the
// server's version (AP MobileApp v1.7, D163-A); else a certificate that is
// not the one trusted, with its fingerprint; else another server that
// answers at an address with a node of its own, its node and version
// (D164-C, F50), which the user may take on (takeOn): an answer without a
// node has none to take, and is none; else nothing.
// A server with a CA, pinned or learned, is never reached over plain
// HTTP (AP ServerTrust, D3-A): a plain address's answer counts for nothing.
// url is what a tap opens, and send, where the calls go that take what
// the app holds there, the same address; reveal is the password_reveal of
// that address's own answer (AP AppPages v1.4, Block 18), which the password
// dialog's eye follows (askPassword): never stored, only this probe's. asked
// are the addresses the page had probed: a result at another is one of the
// box's in the home network that the app learned of (AP ServerTrust, D45-A).
export function probeState(s: Server, probed: ProbeResult[], asked: string[]): Probe {
  const results = hasCA(s) ? probed.filter((r) => !(r && r.ok && plainHTTP(r.moved_to || r.url))) : probed;
  const answered = results.filter((r) => r && r.ok && (!s.node || r.node === s.node));
  // moved_to: the address a redirect led to, which answered and is opened
  const at = (r: ProbeResult) => r.moved_to || r.url;
  const r = answered[0];
  if (r) {
    // bind: the server can bind a login to the phone (healthz's feature key_proof; AP MobileApp v1.7, Block 22)
    return { state: r.url === s.lan || !asked.includes(r.url!) ? "lan" : "remote", url: at(r), send: at(r), cert: certOf(r), bind: r.key_proof === true, version: String(r.version || ""), reveal: r.password_reveal === true,
      // app_contract.min and the features of the answer (AP AppPages v1.4, Block 22): they only show a message, versionNote
      appMin: Number.isInteger(r.app_min) && r.app_min! > 0 ? r.app_min : 0, features: r.features && typeof r.features === "object" ? r.features : {},
      maintenance: r.maintenance === true };
  }
  const cert = results.find((r) => r && r.trusted === false && r.fingerprint);
  if (cert) {
    return { state: "cert", url: cert.moved_to || cert.url, fingerprint: cert.fingerprint, ca: String(cert.ca || ""), from: cert.moved_to ? cert.url : "" };
  }
  const other = results.find((r) => r && r.ok && typeof r.node === "string" && r.node);
  if (other) return { state: "other", url: other.url, node: other.node, version: String(other.version || "") };
  const failed = results.find((r) => r && r.error);
  return { state: "offline", error: failed ? failed.error : "" };
}

// probeServer probes a server at its two addresses with its pinned
// fingerprint, and keeps what it found; a later probe of the same
// server wins over one still running. A server that answers takes back
// the message that said it does not, and has the session the app holds
// for it checked there (checkSession).
export async function probeServer(s: Server | null | undefined) {
  if (!s) return;
  const seq = (conn.probeSeq[s.id] || 0) + 1;
  conn.probeSeq = { ...conn.probeSeq, [s.id]: seq };
  // what the last probe found, kept while this one runs: its state (shownDown) and all of it (seenProbe)
  const prev = conn.probes[s.id];
  const last = prev && prev.state === "probing" ? prev.last : prev;
  conn.probes = { ...conn.probes, [s.id]: { state: "probing", was: last ? last.state : undefined, last } };
  const urls = [s.lan, s.remote].filter(Boolean);
  let results: ProbeResult[] = [];
  try {
    results = urls.length ? (await conn.bridge!.probe(urls, s.fp || "", s.id)) || [] : [];
  } catch (e: any) {
    results = [{ ok: false, error: e.message }];
  }
  if (conn.probeSeq[s.id] !== seq) return;
  // the app may have pinned the server's CA or saved the address it moved to: the list read again
  if (results.some((r) => r && (r.moved_to || (r.ok && r.ca && r.ca !== s.ca_fingerprint)))) {
    await loadServers();
    if (conn.probeSeq[s.id] !== seq) return;
  }
  // the record as it is now: the probe may have pinned the CA
  const p = probeState(serverById(s.id) || s, results, urls);
  conn.probes = { ...conn.probes, [s.id]: p };
  const answers = p.state === "lan" || p.state === "remote";
  if (answers) takeBack(s.id);
  if (answers && !p.maintenance) checkSession(s.id, p.send, seq); // in maintenance mode the server refuses every session
  maybeMoveLan(serverById(s.id));
}

// checkSession asks the app who the session it holds for a server is,
// checked at the address its probe found (session, docs/app.md), the
// app posting the server's revoke codes there first (contract version 6):
// the row's badge and the settings' line follow; a session the server
// refused the app has forgotten. A call that fails leaves what the app
// said before; a newer probe's check alone counts.
async function checkSession(id: string, url: string | undefined, seq: number) {
  if (!can("session")) return;
  let user: string | null;
  try {
    user = (await conn.bridge!.session(id, url!)) || null;
  } catch (e) {
    return;
  }
  const s = serverById(id);
  if (!s || conn.probeSeq[id] !== seq) return;
  // a code the server took ends its entry: the list read again, so that
  // its line goes (a session found reads it again below, which the keys it
  // revokes need too)
  if (hasPending(s)) {
    await loadServers();
    return;
  }
  // a user found: the list read again, as the app now holds the session and what it may do (`capabilities`, AP AppPages v1.4,
  // Block 20, D32-A), which a fresh process has none of until its first check; a role changed since the last check shows too.
  // Reading the list starts no probe, so no check follows this one.
  if (user) {
    await loadServers();
    if (conn.probeSeq[id] !== seq) return;
    askRemote(id, url!);
    return;
  }
  if ((s.session || null) === user) return;
  conn.servers = conn.servers.map((x) => (x.id === s.id ? { ...x, session: user } : x));
}

export function probeAll() {
  return Promise.all(conn.servers.map(probeServer));
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): test_connect.py and test_connect_logic.py, keepServer ListTest too.
Object.assign(window, { loadServers, keepServer, APP_NEEDS, certOf, versionNote, probeState, probeServer });
