// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/login.ts
 *
 * A server's Login section on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "a server's
 * settings"): the keys and sessions of the phone's left valid at a server (keysLeft, sessionsLeft, hasPending), Show in My
 * profile (showInProfile) and Store login (storeLogin). The section's drawing is a part (AP AppPages v2.1, Block 26;
 * loginsection.tsx), whose buttons call these and signOut and turnOff (signout.ts).
 */

import { failed, failureGone } from "./failures";
import { renderServers, shownName } from "./list";
import { openServer, sayDown } from "./open";
import { askPassword, asksPassword, storeAsked } from "./password";
import { loadServers, probeServer } from "./probe";
import { conn, say, serverById } from "./state";
import type { LeftKey, LeftSession, Server } from "./types";

// MAX_KEY_ID is the largest id a key left may have: 15 digits, as My
// profile's address takes it (ui/src/profile/index.tsx).
export const MAX_KEY_ID = 999999999999999;

// keysLeft are the keys of the phone's that Forget login or Forget all could
// not revoke at a server, each {user, id} (`unrevoked`, contract version
// 4), with `refused: true` where the server refused the key's own revoke
// (AP MobileApp, D139-A); none from an app before it.
export function keysLeft(s: Server | null | undefined): LeftKey[] {
  const good = (k: LeftKey) => k && Number.isInteger(k.id) && k.id > 0 && k.id <= MAX_KEY_ID && typeof k.user === "string";
  return s && Array.isArray(s.unrevoked) ? s.unrevoked.filter(good) : [];
}

// sessionsLeft are the sessions the app forgot at a server without the
// server ending them, each {user, id} (`unended`, contract version 5),
// which the next session there for that user revokes; none from an app
// before it.
export function sessionsLeft(s: Server | null | undefined): LeftSession[] {
  const good = (x: LeftSession) => x && Number.isInteger(x.id) && x.id > 0 && x.id <= MAX_KEY_ID && typeof x.user === "string";
  return s && Array.isArray(s.unended) ? s.unended.filter(good) : [];
}

// hasPending reports whether a key or a session left at a server waits for
// its revoke code (`pending`, contract version 6; AP MobileApp, D112-A),
// which the app posts at the next contact.
export function hasPending(s: Server): boolean {
  return keysLeft(s).some((k) => k.pending === true) || sessionsLeft(s).some((x) => x.pending === true);
}

// probed waits until the latest probe of the server id has answered: a
// newer probe replaces one still running (probeSeq), whose answer then
// counts for nothing; 10 s at most, a probe taking 4 s at an address.
export async function probed(id: string) {
  for (let i = 0; i < 200 && (conn.probes[id] || {}).state === "probing"; i++) await new Promise((resolve) => setTimeout(resolve, 50));
}

// showInProfile opens a server's page at My profile with the key keyId
// marked (`#profile?key=<id>`, contract version 4), once a probe has found
// the server now, the latest where a newer one replaced its own (probed)
// (AP MobileApp, D108-A, F48): the list's last probe may be older than
// the server's fall. Where it does not answer, the toast says
// so with the probe's reason, the button off with its title (the Login part, loginsection.tsx);
// a certificate that changed asks first, as a tap does (openServer).
export async function showInProfile(id: string, keyId: number, btn: HTMLElement) {
  await whileBusy(btn, async () => {
    await probeServer(serverById(id));
    await probed(id);
  });
  const s = serverById(id);
  const q = conn.probes[id] || {};
  if (!s) return;
  if (q.state === "lan" || q.state === "remote" || q.state === "cert") return openServer(id, null, "#profile?key=" + keyId);
  sayDown(s, q);
}

// storeLogin keeps the login by fingerprint for the session the app holds
// at a server (keep, contract version 7; AP MobileApp, Block 19), at the
// address the probe found: the app makes a key of the session's user with
// it and asks for the fingerprint once, as a server's page's sign-in that
// keeps the login does; a prompt not passed revokes the key again. Where
// the server asks for the password first, no password having been entered
// on the session in the last 5 minutes (403 password_needed, AP KeyLife
// v1.3, D30-A), the page asks for it in its dialog (askPassword) and keeps
// again with its proof, once (AP MobileApp, D162-A); Cancel, and a way the
// dialog cannot answer at once, keep nothing, the refusal said in plain
// words, as a server's page's askedAgain ends (app.js). The list read again
// shows the login kept; the toast says how it went, and a failure is said
// in the settings while they are open as they were, else in a toast naming
// the server (AP AppPages v2.2, Block 32, D48-A).
export async function storeLogin(id: string, btn: HTMLElement, msg: HTMLElement | null) {
  const s = serverById(id);
  const p = conn.probes[id] || {};
  if (!s || !(p.state === "lan" || p.state === "remote")) return;
  const url = p.send;
  let kept: boolean | undefined;
  try {
    kept = await whileBusy(btn, async () => {
      try {
        return await conn.bridge!.keep!(id, url!);
      } catch (e: any) {
        if (!asksPassword(e)) throw e;
        const answer = await askPassword(id, url!, e.params);
        if (!answer || !answer.proof) throw storeAsked(e, s);
        try {
          return await conn.bridge!.keep!(id, url!, answer.proof);
        } catch (again: any) {
          // asked again, or the proof did not stand: the refusal in plain words, once
          throw asksPassword(again) || (again && again.code === "password_proof_wrong") ? storeAsked(again, s) : again;
        }
      }
    });
  } catch (e: any) {
    // a text already worded (e.said) is the line's as it stands, and the
    // toast's after the server's name; any other error has login.keepError
    if (e.said) failed(msg, s, "keep", null, "connect.keepSaidOf", e.said);
    else failed(msg, s, "keep", "login.keepError", "connect.keepFailedOf", e.message);
    return;
  }
  if (kept === undefined) return; // a second tap while the first runs
  await loadServers();
  renderServers();
  if (kept === true) {
    failureGone(["keep"], id);
    say(t("connect.storeLoginDone", { name: shownName(s) }));
  } else say(t("login.keepFailed"), { kind: "error" });
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): test_connect_logic.py.
Object.assign(window, { keysLeft, sessionsLeft, hasPending });
