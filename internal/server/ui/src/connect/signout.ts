// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/signout.ts
 *
 * Signing out and forgetting on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the
 * password asked again (AP MobileApp, D162-A)"): a server's session ended (signOut) and every server's (signOutAll), a kept
 * login forgotten (turnOff, forgetLogin) and every one (forgetAll), each asked in the shared box from a button, and the ☰'s
 * button the box floats from (menuButton).
 */

import { hostOf } from "./addresses";
import { failed, failureGone } from "./failures";
import { renderServers } from "./list";
import { loadServers, probeServer } from "./probe";
import type { ServerHeadHandle } from "./serverhead";
import { conn, say, serverById } from "./state";
import type { ForgetAllAnswer, ForgetAnswer, SignOutAnswer } from "./types";

// signOut signs the app out of a server, at the address the probe chose
// (signOut, docs/app.md, the session ended there and forgotten in the
// app); the open settings lose the session's line, show it left where the
// server did not end it (the list read again: its unended, contract
// version 5) and keep what is typed in them, and the toast says whether
// the server ended it, and where it did not whether its revoke code ends
// it the next time the app reaches the server (`pending`, version 6); a
// server that did not end it is probed again (AP MobileApp, D108-A). From
// the row's ⋯ (no button, no line) the ⋯ shows the work and a failure goes
// to the toast.
export async function signOut(id: string, btn: HTMLElement | null, msg: HTMLElement | null): Promise<void> {
  // one at a time for a server, whichever button or call asks again, and
  // not while Sign out of all runs (AP AppPages v2.2, Block 32, D44-A): the
  // busy state is the button's, and a redraw makes another
  if (conn.signingOut.has(id) || conn.signingOutAll) return;
  const run = signOutRun(id, btn, msg);
  conn.signingOut.set(id, run);
  // the ⋯'s Sign out is drawn off while any sign-out of the server runs, and
  // from the ⋯ the open settings' own is busy; drawn in a task of its own, for
  // a ⋯'s item taken out of the page in its own click is not seen by the menu
  // that closes on it (shared/menu.tsx)
  setTimeout(() => {
    if (conn.signingOut.has(id)) renderServers();
  }, 0);
  if (!btn && conn.open === id) signOutBusy(true);
  try {
    await run;
  } finally {
    conn.signingOut.delete(id);
    renderServers();
    // the button on the page now, drawn busy meanwhile, is free again, but
    // while Sign out of all runs
    if (conn.open === id) signOutBusy(conn.signingOutAll);
  }
}

// signOutBusy turns the open settings' Sign out busy or free.
function signOutBusy(on: boolean) {
  if (conn.panel) setBusy(conn.panel.querySelector<HTMLButtonElement>(".server-sign-out"), on);
}

async function signOutRun(id: string, btn: HTMLElement | null, msg: HTMLElement | null): Promise<void> {
  const s = serverById(id);
  const p = conn.probes[id] || {};
  const url = p.state === "lan" || p.state === "remote" ? p.send : "";
  let res: SignOutAnswer | undefined;
  try {
    res = await (btn ? whileBusy(btn, () => conn.bridge!.signOut(id, url!)) : conn.bridge!.signOut(id, url!));
  } catch (e: any) {
    failed(msg, s, "signOut", "connect.signOutFailed", "connect.signOutFailedOf", e.message);
    return;
  }
  const name = s ? s.name : "";
  if (s) conn.servers = conn.servers.map((x) => (x.id === s.id ? { ...x, session: null } : x));
  await loadServers();
  renderServers();
  failureGone(["signOut", "keep"], id);
  if (res && res.ended) say(t("connect.signedOut", { name }));
  else if (res && res.pending === true) say(t("connect.signedOutPending", { name }), { kind: "info" });
  else say(t("connect.signedOutLocal", { name }), { kind: "info" });
  // the server did not answer: probed again, so that what needs it turns off at once (D108-A)
  if (!(res && res.ended)) probeServer(serverById(id));
}

// signOutAll signs the app out of every server (signOutAll), from the ☰,
// once the user confirmed it in the shared box, a warning under the ☰
// (AP AppPages v1.1, D17-A).
export function signOutAll() {
  window.MassimoParts.confirm(menuButton()!, {
    kind: "warning",
    text: t("connect.signOutAllQuestion"),
    yes: t("connect.signOutAll"),
    onYes: signedOutAll,
  });
}

// signedOutAll is signOutAll's action: the sessions dropped, the list drawn again.
// Once at a time, and after the sign-outs that run (AP AppPages v2.2,
// Block 32, D44-A); none starts while it runs.
async function signedOutAll() {
  if (conn.signingOutAll) return;
  conn.signingOutAll = true;
  renderServers(); // the ⋯'s Sign out is drawn off
  signOutBusy(true);
  try {
    await Promise.allSettled([...conn.signingOut.values()]);
    try {
      await conn.bridge!.signOutAll();
    } catch (e: any) {
      say(t("connect.signOutFailed", { error: e.message }), { kind: "error" });
      return;
    }
    conn.servers = conn.servers.map((x) => ({ ...x, session: null }));
    await loadServers();
    renderServers();
    failureGone(["signOut", "keep"]);
    say(t("connect.signedOutAll"));
  } finally {
    conn.signingOutAll = false;
    renderServers();
    signOutBusy(false);
  }
}

// turnOff asks, in the shared box under its button, a warning, whether to
// forget a server's login by fingerprint (AP AppPages v1.1, D17-A, D22-A),
// and forgets it (forgetLogin) on Yes. The box lives beside the button: a
// redraw of the Login section that removes the button takes it away too.
// From the row's ⋯ (menu, AP AppPages v1.2, Block 12) the box floats from
// the ⋯, which turns while the login is forgotten, a failure going to the
// toast.
export function turnOff(id: string, btn: HTMLElement | null, msg: HTMLElement | null, menu?: ServerHeadHandle | null) {
  const s = serverById(id);
  window.MassimoParts.confirm(menu ? menu.button()! : btn!, {
    kind: "warning",
    text: t("connect.loginOffQuestion", { name: s ? s.name : "" }),
    yes: t("connect.loginOffYes"),
    onYes: () => (menu ? menu.run(() => forgetLogin(id, null, null)) : forgetLogin(id, btn, msg)),
  });
}

// forgetLogin forgets a server's login by fingerprint (forget, which
// revokes the key at the address the probe chose, with the session the
// app holds there or with the key itself after the fingerprint, and
// signs the app out there); the open settings lose its line and the
// session's, drawn again from the list read again (the Login section, a part drawn at fillFacts' moments: loginsection.tsx), and keep
// what is typed in them, and the toast says whether
// the server revoked the key, or whether this Forget login left it, to revoke
// at the next sign-in there (`left`, contract version 4), or by its revoke
// code the next time the app reaches the server (`pending`, version 6), or
// whether the server refused the key, revoked or given a new secret elsewhere,
// which its words say no more of (`refused`, AP MobileApp D137-A, D142-A); a
// server that did not revoke it is probed again (AP MobileApp, D108-A).
async function forgetLogin(id: string, btn: HTMLElement | null, msg: HTMLElement | null) {
  const s = serverById(id);
  const p = conn.probes[id] || {};
  const url = p.state === "lan" || p.state === "remote" ? p.send : "";
  let res: ForgetAnswer | undefined;
  try {
    res = await (btn ? whileBusy(btn, () => conn.bridge!.forget(id, url!)) : conn.bridge!.forget(id, url!));
  } catch (e: any) {
    failed(msg, s, "forget", "connect.loginOffFailed", "connect.loginOffFailedOf", e.message);
    return;
  }
  await loadServers();
  renderServers();
  failureGone(["forget"], id);
  const name = s ? s.name : "";
  if (res && res.revoked) say(t("connect.loginOffDone", { name }));
  else if (res && res.refused === true) say(t("connect.loginOffRefused", { name })); // D137-A, D142-A: what happened, no more
  else if (res && res.pending === true) say(t("connect.loginOffPending", { name }), { kind: "info" });
  else if (res && res.left === true) say(t("connect.loginOffLeft", { name }), { kind: "warning" });
  else say(t("connect.loginOffLocal", { name }), { kind: "warning" });
  // the server did not revoke the key: probed again (D108-A)
  if (!(res && res.revoked)) probeServer(serverById(id));
}

// menuButton is the summary of the list's ☰, in the header, where the
// focus goes back to once what it opened is done.
export function menuButton(): HTMLElement | null {
  return conn.menu ? conn.menu.button() : null;
}

// forgetAll forgets every kept login, from the ☰, once the user
// confirmed it in the shared box, a warning under the ☰ (AP AppPages v1.1,
// D17-A): each key revoked at its server as Forget login
// revokes it and the app signed out there, the fingerprint asked once per
// server where the app holds no session there, then forgotten on the phone
// (forgetAll, contract version 4); the toast names the servers that keep a
// key: left, which the app revokes at its next sign-in there as the same
// user, or forgotten on the phone alone; a key the server refused says nothing
// here (D142-A). An app before version 4 answers
// without them, and forgot on the phone alone.
export function forgetAll() {
  window.MassimoParts.confirm(menuButton()!, { kind: "warning", text: t("connect.forgetAllQuestion"), yes: t("connect.forgetAll"), onYes: async () => {
    const names = new Map(conn.servers.map((s): [string, string] => [s.id, s.name || hostOf(s.lan || s.remote)]));
    const named = (ids: string[]) => ids.map((id) => names.get(id) || id).join(", ");
    let res: ForgetAllAnswer;
    try {
      res = await conn.bridge!.forgetAll();
    } catch (e: any) {
      // some may be off already: the list as it stands
      await loadServers();
      renderServers();
      say(t("connect.loginOffFailed", { error: e.message }), { kind: "error" });
      return;
    }
    await loadServers();
    renderServers();
    failureGone(["forget"]);
    if (!res || !Array.isArray(res.revoked) || !Array.isArray(res.left) || !Array.isArray(res.local)) {
      say(t("connect.forgotAllPhone"));
      return;
    }
    // a refused key adds no sentence (AP MobileApp, D142-A), but "its key revoked" is not said where one was refused
    if (!res.left.length && !res.local.length) {
      say(t(Array.isArray(res.refused) && res.refused.length ? "connect.forgotAllPhone" : "connect.forgotAll"));
      return;
    }
    let text = t("connect.forgotAllPhone");
    if (res.left.length) text += " " + tn("connect.forgotKeysLeft", res.left.length, { names: named(res.left) });
    if (res.local.length) text += " " + tn("connect.forgotKeysLocal", res.local.length, { names: named(res.local) });
    say(text, { kind: "warning" });
  } });
}

// The names the tests call by name stay on window (AP AppPages v2.2, Block 34; D37-A): test_connect.py.
Object.assign(window, { signOut, signedOutAll });
