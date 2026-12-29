// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/host.ts
 *
 * What the password's dialog and the second step's forms (passwordask.tsx,
 * second.tsx, setupcode.tsx) ask of the page that draws them (AP AppPages
 * v1.1, Block 5): the web page's scripts answer through the host that
 * index.ts registers (setWebHost), the apps' connect page through the one
 * it passes with each ask (MassimoParts.askPassword), whose calls go
 * through the app's bridge. The parts reach no global of either page. The
 * hooks the web page alone answers are optional: the way that needs one is
 * not offered where the host has none (ways).
 */

import type { Passed, Step } from "./second";

/** A sign-in's end for a proof: the proof of the password, which the change that asked for it sends. */
export interface Proved {
  token?: string;
  proof?: string;
}

/** What the server answers a code of the one-time code's way: the proof, and the next code, shown once. */
export interface CodeGiven {
  proof?: string;
  setup_code: string;
  setup_code_expires_at?: string;
}

/** A way the dialog may answer: the refusal's way, as docs/api-v1.md says it. */
export type AskWay = "password" | "first" | "provider" | "none" | "code";

/** A sign-in provider the user has an account at, as the dialog offers it. */
export interface AskProvider {
  key: string;
  name: string;
}

/** The page's end of the dialog. */
export interface AskHost {
  /**
   * The OPAQUE sign-in with the purpose proof of the user's password; where the server answers a pending step,
   * second asks for its code and answers what the server then gave, null for a user who left. Throws the
   * sign-in's error, which carries status, passwordOff and cancelled as login.js says them.
   */
  prove(user: string, password: string, second: (step: Step) => Promise<Passed | null>): Promise<Proved>;
  /** POST api/v1/login/second without a session: the answer to a pending step, the next step or the end. */
  send(body: Record<string, unknown>): Promise<Passed | Step>;
  /** POST me/second-factor with the one-time code, the session's proof asked for, and the factor's code where the user has one. */
  oneTimeCode(code: string, factorCode?: string): Promise<CodeGiven>;
  /** Whether the session's user has a second factor: the code way asks for its code too. */
  factor(): boolean | Promise<boolean>;
  /** The server's clock less the browser's, in ms; 0 where it is not known. */
  skew(): number;
  /** Whether nobody is signed in on the page any more, which ends a code way's request that failed. */
  signedOut(): boolean;
  /** Whether the page is in the app, which has no provider's sign-in. */
  inApp(): boolean;
  /** The ways it answers; every way where not given. */
  ways?: readonly AskWay[];
  /**
   * Notes that the server took this TOTP code (six digits), which the form tells where its request was no refusal; never a
   * recovery code (AP AppPages v1.4, Block 17, D31-D). The web page keeps it in memory, the app's bridge where it has the call.
   */
  codeTaken?(code: string): void | Promise<void>;
  /** Whether this device had the server take this code a moment ago (90 s), which the form asks where the server refuses it with 2fa_wrong. */
  codeWasTaken?(code: string): boolean | Promise<boolean>;
  /** Ends a session the step made that nobody holds. */
  endSession?(token: string): void;
  /**
   * POST api/v1/login/second/ask: who may reset the factor of the pending step's user is mailed; the step stays. Where not given
   * the request is not offered, as in the app.
   */
  askManager?(pending: string): Promise<unknown>;
  /** Sets the password a pending step asks for and answers what follows. */
  passwordAt?(pending: string, password: string): Promise<Passed | Step>;
  /** Reads who is in again, once a session has a second factor given. */
  loadMe?(): void;
  /** Sets the server's first password for a user (the way first). */
  setFirstPassword?(user: string, password: string): Promise<void>;
  /** The enabled providers the user has an account at. */
  providers?(user: string): Promise<AskProvider[]>;
  /** Starts a sign-in through a provider and answers where to go. */
  startProvider?(key: string): Promise<string>;
  /**
   * Starts a sign-in at a provider from the password step and answers where to go (POST api/v1/login/second with
   * provider). Not given where the page cannot come back from a provider (the apps' connect page); the web page in
   * the app offers none either (inApp).
   */
  startAtStep?(pending: string, key: string): Promise<string>;
  /** Whether the browser can keep the step's id while the page is at the provider (boot.js). */
  keepsStep?(): boolean;
  /** Keeps the step's id and leaves for the provider; false where the browser would not keep it, and nothing left. */
  leaveForStep?(pending: string, url: string): boolean;
  /** Forgets the step's id kept, where its wait has ended. */
  forgetStep?(): void;
}

let web: AskHost | null = null;

/** setWebHost registers the web page's host (index.ts). */
export function setWebHost(h: AskHost): void {
  web = h;
}

/** webHost is the web page's host, where a part is asked without one. */
export function webHost(): AskHost {
  if (!web) throw new Error("no host for the password's dialog");
  return web;
}

/** offers says whether a host answers a way. */
export function offers(host: AskHost, way: AskWay): boolean {
  return !host.ways || host.ways.includes(way);
}
