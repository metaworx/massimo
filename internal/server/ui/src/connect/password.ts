// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/password.ts
 *
 * The password asked again on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the
 * password asked again (AP MobileApp, D162-A)"): the refusal that asks for it (asksPassword, storeAsked), the shared dialog
 * and the page's end of it (askPassword, askHost), the proof of the password made here by the OPAQUE client, with AP
 * ServerTrust's order of the bridge's calls (makeProof), and a refusal in the page's words (stepFailed, refusalSaid).
 */

import type { AskHost, AskWay, Proved } from "../shared/host";
import type { AskAnswer, AskParams } from "../shared/passwordask";
import type { Passed, Step } from "../shared/second";
import { can, conn } from "./state";
import type { ProofStart, Server } from "./types";

// asksPassword reports whether a refusal the bridge passed on is the
// server's ask for the password (403 password_needed, its code and params
// on the Error, contract version 7), which the page answers where its
// bridge carries a proof's messages (proofStart, proofFinish), and the
// second step's (proofSecond) for a user with a second factor.
export function asksPassword(e: any): boolean {
  return !!e && e.code === "password_needed" && can("proofStart") && can("proofFinish");
}

// storeAsked is the Error Store login ends with where the password was not
// given, or the server asked again: the refusal in plain words, the user's
// name in them (e.said), never the server's own text.
export function storeAsked(e: any, s: Server): Error & { said?: string } {
  const p = (e && e.params) || {};
  const user = typeof p.user === "string" && p.user ? p.user : s.session || "";
  const err: Error & { said?: string } = new Error(t("connect.storeLoginAsked", { user }));
  err.said = err.message;
  return err;
}

// askPassword asks for the password of a refusal password_needed's user,
// params' user, in the shared dialog of a server's page (MassimoParts.askPassword,
// src/shared/passwordask.tsx; AP AppPages v1.1, Block 5), its words, its
// classes and its forms the same, by the refusal's way, and resolves to the
// proof of the password for the server id at url (askHost), or null: Cancel,
// Close, Escape and Back, and at once for a way the host does not answer. The
// dialog is one of the shared parts' boxes, which Back reads (boxes,
// closeTop): it closes as Cancel does, but not while it is held, where a
// request is under way or a code is shown that is shown once (D13-A).
export function askPassword(id: string, url: string, params: AskParams | null): Promise<AskAnswer | null> {
  const parts = window.MassimoParts;
  if (!parts || typeof parts.askPassword !== "function") return Promise.resolve(null);
  // the eye, at each opening: where the probe's current answer of the address the password goes to says so, else none (AP AppPages v1.4, Block 18)
  const p = conn.probes[id] || {};
  if (typeof parts.reveal === "function") parts.reveal((p.state === "lan" || p.state === "remote") && p.send === url && p.reveal === true);
  return parts.askPassword(params, askHost(id, url));
}

// ASK_WAYS are the ways of the dialog the app answers: the password, a
// provider's sign-in (which the app's WebView cannot make: the dialog says
// to sign out and in again), none (who can give the user a password), and the
// one-time code. Not the server's first password (first): the page cannot
// answer it at once.
const ASK_WAYS: AskWay[] = ["password", "provider", "none", "code"];

// askHost is the page's end of the dialog for the server id at url (host.ts,
// AskHost): what the dialog asks of its page goes through the bridge, which
// carries the proof's messages (proofStart, proofFinish) and the second
// step's (proofSecond), so that the password stays in the page, and the
// one-time code's way (secondFactor, oneTimeCode), which the app makes with
// the session it holds, never given to the page. The pending step carries the
// server's clock less the phone's that the app noted from the answers' Date
// (skew), which the host's skew() gives the step's note of a clock that differs. A refusal reaches the dialog
// with its code and params and its words the page's (stepFailed).
function askHost(id: string, url: string): AskHost {
  // the server's clock less the phone's the app noted, which the pending
  // step carries (skew, AP AppPages, Block 13 (D25-A))
  let skewMs = 0;
  const noted = (r: any) => {
    if (r && typeof r === "object" && typeof r.skew === "number") skewMs = r.skew;
    return r;
  };
  const bridged = (call: () => Promise<any>) => call().catch((e) => {
    throw stepFailed(e);
  });
  return {
    ways: ASK_WAYS,
    prove: (user, password, second) => makeProof(id, url, user, password, (step) => second(noted(step))),
    // a step's answer: the proof as it ends (a session none holds, so no token), or the next step
    send: (body) => bridged(async () => {
      const r = await conn.bridge!.proofSecond(id, url, body.pending, body.code as string);
      return typeof r === "string" ? { token: "", proof: r } : noted(r);
    }),
    oneTimeCode: (code, factorCode) => bridged(() => conn.bridge!.oneTimeCode(id, url, code, factorCode)),
    factor: () => (can("secondFactor") ? conn.bridge!.secondFactor(id, url) : false),
    skew: () => skewMs, // the server's clock less the phone's, as a server's page's (serverSkew), from the step's skew
    signedOut: () => false,
    inApp: () => true,
  };
}

// stepFailed is a refusal the bridge passed on, kept with its code, its
// params and, for a wrong password, its status as the dialog reads a
// server's page's (src/shared/passwordask.tsx failedText): its words the
// page's (refusalSaid), a wrong password the sign-in's.
export function stepFailed(e: any): any {
  if (!e || typeof e !== "object" || e.said) return e;
  e.message = refusalSaid(e);
  if (e.code === "login_wrong") e.status = 401;
  return e;
}

// makeProof makes a proof of user's password for the server id at url, as
// a server's page's sign-in with the purpose proof does (login.js signIn):
// the OPAQUE client runs here, so the password stays in the page, and the
// bridge carries its two messages (proofStart, proofFinish; D162-A). A
// user with a second factor gets a pending step in place of the proof, which
// second asks the code for and answers what the server then gave, null where
// the user left (a cancelled error, as login.js secondStep throws it). A
// password the client cannot open the server's answer with ends the
// server's sign-in at once (NO_KE3), so that the address is free again,
// and is said wrong, or, where the server still takes the password sign-in
// (v1), of the old kind, which the app does not send: a server's page signs
// in with it and makes it of the new kind.
async function makeProof(id: string, url: string, user: string, password: string, second: (step: Step) => Promise<Passed | null>): Promise<Proved> {
  const opaque = await opaqueModule();
  const start = opaque.client.startLogin({ password });
  let started: ProofStart;
  try {
    started = await conn.bridge!.proofStart(id, url, user, start.startLoginRequest);
  } catch (e) {
    throw stepFailed(e);
  }
  const done = opaque.client.finishLogin({
    clientLoginState: start.clientLoginState,
    loginResponse: started.ke2,
    password,
    keyStretching: keyStretching(started.ksf),
  });
  if (done) {
    let end: string | Step;
    try {
      end = await conn.bridge!.proofFinish(id, url, started.login, done.finishLoginRequest);
    } catch (e) {
      throw stepFailed(e);
    }
    if (typeof end === "string") return { proof: end };
    const passed = await second(end);
    if (!passed) {
      const err: Error & { cancelled?: boolean } = new Error(t("second.cancelled"));
      err.cancelled = true;
      throw err;
    }
    return { proof: passed.proof };
  }
  try {
    await conn.bridge!.proofFinish(id, url, started.login, NO_KE3);
  } catch (e) {
    // refused as a wrong password, as it is meant to be
  }
  const err: Error & { said?: string } = new Error(t(started.v1 ? "connect.passwordAskOld" : "passwordAsk.wrongOrOld"));
  err.said = err.message;
  throw err;
}

// refusalSaid is a refusal the bridge passed on in the page's words: its
// code's text where the texts have one (err.<code>, as app.js' refusalText
// says a refusal on a server's page), else the bridge's words.
export function refusalSaid(e: any): string {
  const code = e && typeof e.code === "string" ? e.code : "";
  const key = "err." + code;
  if (code && t(key) !== key) return t(key, e.params || {});
  return (e && e.message) || "";
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// PERMANENT until connect.js is gone: the tests call them by name (D37-A; test_connect.py, test_connect_logic.py).
Object.assign(window, { askPassword, storeAsked, stepFailed, refusalSaid });
