// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/move.ts
 *
 * A server's LAN address on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the
 * servers"): where discovery found a saved server at another address, whether the address may become its LAN address
 * (moveableLan, which AP ServerTrust's rules for a plain announcement and a CA are part of), the move itself and the move
 * sheet that asks for it, which the question of a public address shares (askSheet, remote.ts).
 */

import { hasCA, hostOf, isPrivateHost, plainHTTP } from "./addresses";
import { keepServer, probeServer } from "./probe";
import { inSheets, sheets } from "./queue";
import { type MoveAnswer, type MoveView, showMove } from "./sheets";
import { conn, serverById } from "./state";
import type { ProbeResult, Server } from "./types";

// moveableLan reports whether url may become s's LAN address without
// weakening the server: a private host's; http where its saved lan is
// http itself (the owner's choice of 2026-12-11: plain at home beside a
// TLS proxy outside; a pin covers only https), else only where it has no
// pin and no https address; https with its pinned certificate where it
// has one and no CA, the app's own check where it has one; and it
// answered with the server's node, with no redirect on the way.
export async function moveableLan(s: Server, url: string) {
  let u: URL;
  try {
    u = new URL(url);
  } catch (e) {
    return false;
  }
  const https = u.protocol === "https:";
  if (!isPrivateHost(u.hostname)) return false;
  const lanPlain = String(s.lan || "").startsWith("http://");
  // a plain announcement moves no address of a server with a CA (AP ServerTrust, D3-A)
  if (!https && hasCA(s)) return false;
  if (!https && !lanPlain && (s.fp || [s.lan, s.remote].some((a) => String(a || "").startsWith("https://")))) return false;
  const pin = https ? s.fp || "" : "";
  let r: ProbeResult | undefined;
  try {
    [r] = (await conn.bridge!.probe([url], pin, s.id)) || [];
  } catch (e) {
    return false;
  }
  return !!r && r.ok === true && !r.moved_to && r.node === s.node && (!pin || !!s.ca_fingerprint || r.fingerprint === pin);
}

// maybeMoveLan takes the address discovery found a saved server at as
// its LAN address, where the one it had did not answer: a LAN address
// that changed is found again, where moveableLan allows it. The move goes
// to the server as it is saved once that probe answered, and only while
// its LAN address, pin and node are as they were and it still does not
// answer there. A pinned server moves at once to an https address, its
// certificate or CA proving it; any other move waits for the user's tap
// (askMove, H7-move: A), a pinned server's to http too, which its pin
// does not cover. One kept at the phone's own loopback is asked there first:
// what its row last showed may be from before the server on the phone started,
// and it stays while it answers (AP MobileApp v2.4, D211-A).
export async function maybeMoveLan(s: Server | null) {
  const url = s && s.node && conn.seen[s.node];
  const p = (s && conn.probes[s.id]) || {};
  if (!url || url === s.lan || (p.state !== "offline" && p.state !== "remote")) return;
  if (s.lan && new URL(s.lan).hostname === "127.0.0.1" && (await moveableLan(s, s.lan))) return;
  const proven = !!(s.ca_fingerprint || s.fp) && url.startsWith("https://");
  if (!proven && (conn.moveAsking || conn.moveNo.has(s.id + " " + url))) return;
  if (!(await moveableLan(s, url))) return;
  const now = serverById(s.id);
  const q = (now && conn.probes[now.id]) || {};
  if (!now || now.lan !== s.lan || now.fp !== s.fp || now.node !== s.node || conn.seen[now.node] !== url) return;
  if (q.state !== "offline" && q.state !== "remote") return;
  if (hasCA(now) && plainHTTP(url)) return; // the CA came while the address was asked
  if (proven) saveMove(now, url);
  else askMove(now, url);
}

// saveMove saves url as s's LAN address and probes it there.
function saveMove(s: Server, url: string) {
  conn.bridge!
    .save(Object.assign({}, s, { lan: url }))
    .then((saved) => probeServer(keepServer(saved)))
    .catch(() => {});
}

// askMove asks whether a server takes the LAN address discovery found it
// at, which no pinned certificate proves its own, only the node it
// answered with (the move sheet). One sheet at a time, and none
// while another sheet is asked or shows, or waits (the sheets' queue): such
// a move is dropped, and never queues (AP AppPages v2.2, Block 33), asked at
// the server's next probe (probeServer), as a network event, ↻ or a search
// brings it. Not now, Escape and Back change nothing, and the same
// address is not asked again for the server until the page loads again;
// Use it saves it, where the server, its LAN address, pin and node are
// still as they were.
async function askMove(s: Server, url: string) {
  const key = s.id + " " + url;
  if (conn.moveAsking || conn.moveNo.has(key) || sheets.active || sheets.waiting.length || document.querySelector("dialog[open]")) return;
  conn.moveAsking = true;
  let yes: boolean;
  try {
    yes = await inSheets("move-dialog", () => moveSheet(s, url));
  } finally {
    conn.moveAsking = false;
  }
  if (!yes) {
    conn.moveNo.add(key);
    return;
  }
  const now = serverById(s.id);
  if (!now || now.lan !== s.lan || now.fp !== s.fp || now.node !== s.node || (hasCA(now) && plainHTTP(url))) return;
  saveMove(now, url);
}

// moveSheet shows the move sheet for s and the address found, and
// resolves true at Use it. While it shows, Back closes it as Not now
// does (syncBack, closeTop).
async function moveSheet(s: Server, url: string): Promise<boolean> {
  const text = s.lan ? t("connect.moveText", { found: hostOf(url), saved: hostOf(s.lan) }) : t("connect.moveTextNone", { found: hostOf(url) });
  return (await askSheet({ title: t("connect.moveTitle", { name: s.name }), text, yes: t("connect.moveYes"), no: t("connect.moveNo") })) === "yes";
}

// askSheet shows the move sheet, a title, a text and two buttons, and
// resolves "yes" or "no" for the button pressed, "" for Escape or Back, which
// close it as the No button does without an answer; the buttons' words are the
// move sheet's again once it closed.
export function askSheet(what: MoveView): Promise<MoveAnswer> {
  return showMove(what);
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): test_connect_logic.py.
Object.assign(window, { moveableLan });
