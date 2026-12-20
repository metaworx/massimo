// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/login.ts
 *
 * A server's Login section on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "a server's
 * settings"): the keys and sessions of the phone's left valid at a server (keysLeft, sessionsLeft, hasPending), the section
 * drawn from them (fillLogin, showsKeys), Show in My profile (showInProfile) and Store login (storeLogin).
 */

import { plainHTTP } from "./addresses";
import { renderServers, shownDown, shownName } from "./list";
import { openServer, sayDown } from "./open";
import { askPassword, asksPassword, storeAsked } from "./password";
import { loadServers, probeServer } from "./probe";
import { can, conn, say, serverById } from "./state";
import { signOut, turnOff } from "./signout";
import type { LeftKey, LeftSession, Probe, Server } from "./types";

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

// storesLogin reports whether a server's settings offer Store login (AP
// MobileApp, Block 19): the app holds a session there and keeps no login,
// and its bridge has keep (contract version 7); where the phone has no
// strong biometric enrolled (about's can) it is shown, off, its title
// saying so (showsKeys).
function storesLogin(s: Server): boolean {
  return can("keep") && !!s.session && !s.login;
}

// fillLogin writes the Login section of a server's open settings (AP
// MobileApp, D111-A): the session the app holds there, with Sign out,
// which says while the server does not answer that Sign out ends it there
// the next time the app reaches the server (F42, D105-A), the login by
// fingerprint kept there, with its user, its key's id and Forget login, or,
// where the app holds a session and keeps no login, Store login,
// each key of the phone's left valid there, with Show in My profile,
// which opens the server's page at My profile with that key marked, off
// while the server does not answer, its title saying why (AP MobileApp,
// F33), and each session of the phone's left valid there, a key or a
// session whose revoke code waits saying that it ends the next time the app
// reaches the server (`pending`, contract version 6), and a line where
// there is none of these; each acts at once, and none touches
// Connection's draft. While a key or a session is left there, Login's tab
// carries a dot, named for a screen reader. Drawn again only
// where it changed, whether the server is shown down among it (shownDown,
// which a probe still running leaves as it was), which over plain HTTP
// nothing else in it tells, so that a probe that answers keeps the focus,
// the buttons Show in My profile and Store login turned on and off in
// place.
export function fillLogin(panel: HTMLElement, s: Server) {
  const box = panel.querySelector<HTMLElement>(".server-login .server-facts");
  if (!box) return;
  const p = conn.probes[s.id] || {};
  // a refused key left has no line (AP MobileApp, D142-A): the app cannot tell whether it lives
  const left = keysLeft(s).filter((k) => k.refused !== true);
  const unended = sessionsLeft(s);
  const down = shownDown(p);
  const msg = () => panel.querySelector<HTMLElement>(".server-login .server-msg");
  if (conn.form && panel === conn.panel) conn.form.left(!!left.length || !!unended.length);
  // bound: where the kept login is bound to the phone, kept before binding at a server that can bind it, or at one that cannot
  // (AP MobileApp v1.7, Block 22); known of the latter two only while the server answers
  const answers = p.state === "lan" || p.state === "remote";
  const clock = Number.isInteger(s.clock_off) && s.clock_off !== 0 ? s.clock_off : 0;
  const bind = !s.login ? "" : s.login_bound === true ? "bound" : answers ? (p.bind === true ? "unbound" : "old") : "";
  const key = JSON.stringify([s.session || "", s.login || "", s.login_key || 0, storesLogin(s), down, left, unended, bind, clock]);
  if (box.dataset.key === key) {
    showsKeys(box, p);
    return;
  }
  box.dataset.key = key;
  clear(box);
  if (s.session) {
    const out = button(t("connect.signOut"), "server-sign-out", () => signOut(s.id, out, msg()));
    const line = down ? t("connect.sessionDown", { name: s.session }) : t("connect.sessionLine", { name: s.session });
    box.appendChild(elem("p", "server-fact server-session", line, " ", out));
  }
  if (s.login) {
    const off = button(t("connect.loginOff"), "server-login-off", () => turnOff(s.id, off, msg()));
    // the kept key's id whenever the app knows it (login_key, contract version 5; AP MobileApp, D66-A)
    const id = Number.isInteger(s.login_key) && s.login_key! > 0 && s.login_key! <= MAX_KEY_ID ? s.login_key! : 0;
    const text = id ? t("connect.loginKeptKey", { name: s.login, id }) : t("connect.loginKept", { name: s.login });
    box.appendChild(elem("p", "server-login-kept", text, " ", off));
    if (bind === "bound") box.appendChild(textEl("p", t("connect.loginBound"), "server-fact server-login-bound"));
    else if (bind === "unbound") box.appendChild(textEl("p", t("connect.loginUnbound"), "muted server-fact server-login-unbound"));
    else if (bind === "old") box.appendChild(textEl("p", t("connect.bindOld"), "muted server-fact server-login-bind-old"));
  }
  // the phone's time for the server found off by the server (a 401 clock_off the app could not correct): said with its sign
  if (clock) {
    const how = t(clock > 0 ? "connect.clockAhead" : "connect.clockBehind");
    box.appendChild(textEl("p", t("connect.clockOff", { offset: Math.abs(clock), how }), "server-fact server-clock-off"));
  }
  if (storesLogin(s)) {
    const store = button(t("connect.storeLogin"), "server-store-login", () => storeLogin(s.id, store, msg()));
    box.appendChild(elem("p", "server-fact server-store", store));
  }
  for (const k of left) {
    const show = button(t("connect.keyLeftShow"), { cls: "server-key-show", aria: t("connect.keyLeftShowLabel", { id: k.id }) },
      () => showInProfile(s.id, k.id, show));
    const text = k.pending === true ? t("connect.keyPending", { id: k.id, name: k.user }) : t("connect.keyLeft", { id: k.id, name: k.user });
    box.appendChild(elem("p", "server-fact server-key-left", text, " ", show));
  }
  for (const x of unended) {
    const text = x.pending === true ? t("connect.sessionPending", { id: x.id, name: x.user }) : t("connect.sessionLeft", { id: x.id, name: x.user });
    box.appendChild(elem("p", "server-fact server-session-left", text));
  }
  if (!box.firstChild) box.appendChild(textEl("p", t("connect.loginNone"), "muted server-fact server-login-none"));
  showsKeys(box, p);
}

// showsKeys turns each Show in My profile of the open settings on where
// the server answers, else off with its title saying why: the page it
// opens is the server's (AP MobileApp, F33); and Store login so, which is
// also off where the phone has no strong biometric enrolled (conn.can)
// and at an address of plain HTTP, the home network's included, where the
// app makes and sends no key (D36-A, D27-A), its title saying what it does
// where it is on.
function showsKeys(box: HTMLElement, p: Probe) {
  const answers = p.state === "lan" || p.state === "remote";
  const why = answers ? "" : t("connect.keyLeftShowOff");
  for (const b of box.querySelectorAll<HTMLElement>(".server-key-show")) {
    setOff(b, !answers);
    if (b.title !== why) b.title = why;
  }
  const store = box.querySelector<HTMLElement>(".server-store-login");
  if (store) {
    // p.send where the probe gave one: another server's answer taken on has none
    const plain = answers && plainHTTP(p.send || p.url);
    let title = t("connect.storeLoginTitle");
    if (!conn.can) title = t("connect.storeLoginNoBiometric");
    else if (!answers) title = why;
    else if (plain) title = t("login.fingerprintPlain");
    setOff(store, !conn.can || !answers || plain);
    if (store.title !== title) store.title = title;
  }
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
// so with the probe's reason, the button off with its title (showsKeys);
// a certificate that changed asks first, as a tap does (openServer).
async function showInProfile(id: string, keyId: number, btn: HTMLElement) {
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
// in the settings.
async function storeLogin(id: string, btn: HTMLElement, msg: HTMLElement | null) {
  const s = serverById(id);
  const p = conn.probes[id] || {};
  if (!s || !(p.state === "lan" || p.state === "remote")) return;
  const url = p.send;
  let kept: boolean | undefined;
  try {
    kept = await whileBusy(btn, async () => {
      try {
        return await conn.bridge!.keep(id, url!);
      } catch (e: any) {
        if (!asksPassword(e)) throw e;
        const answer = await askPassword(id, url!, e.params);
        if (!answer || !answer.proof) throw storeAsked(e, s);
        try {
          return await conn.bridge!.keep(id, url!, answer.proof);
        } catch (again: any) {
          // asked again, or the proof did not stand: the refusal in plain words, once
          throw asksPassword(again) || (again && again.code === "password_proof_wrong") ? storeAsked(again, s) : again;
        }
      }
    });
  } catch (e: any) {
    showResult(msg!, e.said || t("login.keepError", { error: e.message }), false);
    return;
  }
  if (kept === undefined) return; // a second tap while the first runs
  await loadServers();
  renderServers();
  if (kept === true) say(t("connect.storeLoginDone", { name: shownName(s) }));
  else say(t("login.keepFailed"), { kind: "error" });
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// PERMANENT until connect.js is gone: the tests call them by name (D37-A; test_connect_logic.py).
Object.assign(window, { keysLeft, sessionsLeft, hasPending });
// TEMPORARY: the plain rest reads them; each goes once the last section that reads it has moved.
Object.assign(window, { probed });
