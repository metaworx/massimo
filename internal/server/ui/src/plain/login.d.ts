// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/plain/login.d.ts
 *
 * The globals of the plain script ui/login.js that the parts call (who
 * is in and what it may is shared/me.ts'): whether the settings follow
 * the one signed in, a link come back for it, the roles' names, who is read
 * again, the sign-out, a password registered by OPAQUE and the current
 * one proved, and the page's address; for the sign-in's parts the app's
 * bridge, the token kept, a late sign-in's session ended, the sign-in by
 * OPAQUE and the page's start after it; for ☰ the app's ways to its
 * servers and to its settings.
 */

import type { User } from "../api";
import type { Passed, Step } from "../shared/second";

declare global {
  /** The invitation the address held (boot.js), handed over once: the user's name and the code, "" for a code to be typed, null for a user who signs in by password; null for none. */
  function takeInvited(): { user: string; code: string | null } | null;
  /** Whether this browser can keep a step's id across the way to a provider and back (boot.js, sessionStorage). */
  function keepsStep(): boolean;
  /** Keeps the step's id for the way back, or answers false; and takes (reads and removes) what is kept, null for none. */
  function keepStep(id: string): boolean;
  function takeStep(): string | null;
  /** Forgets the pending step: signed in, left or gone (login.js). */
  function forgetStep(): void;
  /** A link of the own account come back from a provider (oidcReturn), for My profile to show or say why there is none; null for none, set back to null once taken. */
  let oidcLinked: { confirm?: string; error?: string } | null;
  /** What the line says of a failed save of a preference: the error, or that the page needs a reload where the server answered 405. */
  function saveFailure(e: Error & { status?: number }): string;
  /** Whether the settings follow the one signed in: a user with the capability preferences. */
  function canSync(): boolean;
  /** Whether the server keeps preferences for who is in, in a maintenance session too. */
  function hasPreferences(): boolean;
  /** A role's display name: the name given, else the key's translated name, else the key. */
  function roleLabel(key: string, name?: string): string;
  /** The keys of the six default roles, for a role choice that cannot read the roles. */
  const DEFAULT_ROLES: string[];
  /** The server a page in the app was opened for (login.status's server, contract version 5): its name in the app's list, the address it was opened at, its node (the instance id of /healthz) and its pinned certificate fingerprint, "" for none. */
  interface AppServer {
    name?: string;
    url?: string;
    node?: string;
    fp?: string;
    /** Contract version 11: the fingerprint of the CA key the app pinned, "" or absent for none. */
    ca_fingerprint?: string;
  }
  /** The app's status of the login by fingerprint (docs/app.md): whether the phone can keep one, the user kept, whether the address is plain HTTP outside the private ranges; from contract version 5 the id of the key kept, 0 for none or not known, and the server the page was opened for. */
  interface AppLoginStatus {
    can?: boolean;
    user?: string;
    plain?: boolean;
    ask?: string;
    key_id?: number;
    /** Contract version 8: the kept login is bound to the phone; and a login kept before binding at a server that can bind, which the card replaces by a sign-in with the password (`user` is then empty). */
    bound?: boolean;
    rebind?: boolean;
    server?: AppServer;
  }
  /** In the app, the bridge's login by fingerprint (contract version 2 and later); null in a browser. */
  function appLogin(): {
    status(): Promise<AppLoginStatus | null>;
    /** Keeps the login after a sign-in; with trade true (within contract version 9, AP MobileApp D165-A) a login kept bound answers the session made from its key, which the page takes in place of the password's (takeKeyed), and true where it kept the password's. */
    keep(trade?: boolean): Promise<boolean | string>;
    fingerprint(): Promise<string | null>;
    /** Contract version 8: turns the login kept before binding off, ending its key, the session staying. */
    off?(): Promise<boolean>;
  } | null;
  /** In the app, the way back to its servers (Select server); null in a browser. */
  function appConnect(): (() => Promise<unknown>) | null;
  /** In the app, the way to this server's settings on the app's own page (☰'s This server's settings, contract version 5); null in a browser and in an app before it. */
  function appServerSettings(): (() => Promise<unknown>) | null;
  /** In the app, the way to the app's settings on its own page (☰'s App settings, contract version 5); null in a browser and in an app before it. */
  function appAppSettings(): (() => Promise<unknown>) | null;
  /** A sign-in askLogin opened, which the sign-in's card hands back to finishSignIn: who was in, the pushes held, its end; whether it opened on the first owner's form, and its dismissal (Skip for now). */
  interface SignInAsk {
    readonly was: string;
    readonly owner: boolean;
    /** Whether it has ended already: its card closed or opened anew. */
    readonly closed: boolean;
    dismiss(): void;
  }
  /** Opens the sign-in's card, or with "owner" the first owner's form in it, and answers whether one is in; while it is open, a refusal turns the first owner's form to the sign-in and the same promise is handed out. */
  function askLogin(on?: "owner"): Promise<boolean>;
  /** Goes on after a sign-in of the card: settleSignIn, who is in read and taken before the card closes, the card closed and askLogin answered, the page started where no start waits for it; nothing for an ask closed already, and it reports whether it ended the ask. */
  function finishSignIn(ask: SignInAsk, me?: unknown): Promise<boolean>;
  /** Starts a sign-in through a provider and answers the provider's page to go to, which the card opens; its refusal is thrown. */
  function startProvider(key: string): Promise<string>;
  /** Keeps the page's token, or forgets it with null: in the browser's storage, or in the app's; a session it replaces is ended at the server once. Its promise is the bridge's answer, null in a browser and where the bridge failed. */
  function setToken(token: string | null): Promise<unknown>;
  /** Takes the session the app made from the login it has just kept bound in place of the password's (AP MobileApp, D165-A): the proof kept dropped, then setToken, whose bridge call ends the password's session once the page holds the new one. */
  function takeKeyed(token: string): Promise<unknown>;
  /** Ends a session at the server that the page does not keep, a sign-in's that answered once its opening had ended: POST /api/v1/logout with it, not awaited, a refusal ignored, nothing for no token; kept, the app's bridge keeps it (the login by fingerprint's), which is left with none where the page holds no token. */
  function endSession(token: string, kept?: boolean): void;
  /** The bridge's answer to the last token setToken handed it, a sign-in's ({revoked}, contract version 5); null in a browser, before any, and where the bridge failed. */
  function tokenAnswer(): Promise<unknown>;
  /** Signs in by OPAQUE, without a token and without the dialog: the session, its token among it, or with the purpose "proof" a proof of the password for the password's asks (AP KeyLife, D31-A); the answer's error is thrown. For a user with a second factor, or one who is to set one up, second asks for the code of the pending step and answers what it gave, null for none, at which an error with cancelled true is thrown; without it the page's dialog asks. */
  function signIn(user: string, password: string, purpose?: "proof", second?: (step: Step) => Promise<Passed | null>): Promise<{ token: string; proof?: string }>;
  /** Signs in with a one-time code in place of a password: the session, once second has asked the steps the server answers. */
  function signInWithCode(user: string, code: string, second: (step: Step) => Promise<Passed | null>): Promise<{ token: string }>;
  /** Sets the password a pending step asks for, made in the browser, and answers the next step or the session. */
  function passwordAtStep<T>(pending: string, password: string): Promise<T>;
  /** Signs out as Sign out does: the page's dialog first where settings are unsaved, then a session ends and the page forgets who was in. With toAccept, for an invitation accepted: the card shows to take it, in the app too; without, an invitation held is forgotten. */
  function logout(toAccept?: boolean): Promise<void>;
  /** Whether the page knows whose the token it holds is, without which no preference is saved (AP PageLeftovers, Block 10). */
  function userRead(): boolean;
  /** Names who is signed in, from /me: a user by name, else the mode; "" for nobody known. */
  function whoIs(me: unknown): string;
  /** Reads who the page is signed in as again and applies it. */
  function loadMe(asks?: boolean): Promise<void>;
  /** A password of version 2 made in the browser for a name: the fields that set it, for POST /api/v1/users or PUT …/users/{name}, or …/me/profile for the signed-in user's own (AP Apartments v1.5, Block 10, part 10c). */
  function registerPassword(name: string, password: string): Promise<{ record: string; ksf: string }>;
  /** The proof of one's own current password, or for a user still of version 1 the password itself, for PUT …/users/{name} or …/me/profile. */
  function currentPassword(user: User, password: string): Promise<{ proof?: string; current_password?: string; code?: string }>;
  /** The page's own address, with a slash at its end: the base of the redirect URI and of a link's return. */
  function pageBase(): string;
}

export {};
