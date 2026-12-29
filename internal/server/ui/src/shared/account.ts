// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/account.ts
 *
 * What a user's sessions, API keys and identities at the sign-in
 * providers read and send, line for line as users.js, profile.js and
 * providers.js did (…/tokens and …/identities, under accountPath), for the two
 * places that draw them: a user's panel in System settings → Users and
 * My profile. A change runs through the caller's runner (Run), which
 * reloads what it shows and says how it went in its own message line; a
 * read is the caller's to drop where its answer comes too late.
 */

import type { Identity, NewKey, Token, TokenHeirs } from "../api";
import { type OkText, taken } from "./action";
import { me } from "./me";

/**
 * Run sends fn's request for the user of the login name name through the
 * caller's runner: it reloads what the caller shows, says ok or that it
 * failed and why, and resolves to whether the request was taken; ok may
 * be made once the request is done (OkText).
 */
export type Run = (name: string, fn: () => Promise<unknown>, ok: OkText) => Promise<boolean>;

/** userPath is a user's path in the API under /users/{name}, rest after it: the path of a call on another user, and of the removal of one, which has no twin. */
export function userPath(name: string, rest = ""): string {
  return "api/v1/users/" + encodeURIComponent(name) + rest;
}

/**
 * accountPath is the path of a call on a user's account, rest after it:
 * for the signed-in user's own name, /api/v1/me/profile (AP Apartments
 * v1.5, Block 10, part 10c), which a user bounded by a stay may reach where
 * /users/{name} is closed to it; for another's name, userPath's, as System
 * settings → Users calls it. The names are compared as the server's selfOf
 * compares them, in lower case. Where the page has no user (an open server
 * or the server's token) nothing is its own, and the name goes under /users.
 * own says the call is made with the token of the user it names, a sign-in's
 * session that the page does not hold yet (login.js upgradePassword). login.js
 * calls this one through MassimoParts.accountPath.
 */
export function accountPath(name: string, rest = "", own = false): string {
  const who = me.peek()?.user?.name;
  if (own || (who && who.toLowerCase() === name.toLowerCase())) return "api/v1/me/profile" + rest;
  return userPath(name, rest);
}

/** loadTokens reads a user's sessions and keys. */
export async function loadTokens(name: string): Promise<Token[]> {
  return (await api<Token[]>("GET", accountPath(name, "/tokens"))) || [];
}

/**
 * revokeToken revokes one of a user's sessions or keys (DELETE), a key's
 * heirs with it, the keys it made and theirs, which its message names
 * by id (AP KeyLife, D5-A).
 */
export function revokeToken(run: Run, name: string, tk: Token): Promise<boolean> {
  let heirs: TokenHeirs = [];
  return run(name, async () => {
    const res = await api<{ heirs?: TokenHeirs }>("DELETE", accountPath(name, "/tokens/" + tk.id));
    heirs = (res && res.heirs) || [];
  }, () => (heirs.length ? t("users.revokedWithHeirs", { id: tk.id, ids: heirs.join(", ") }) : t("users.revoked", { id: tk.id })));
}

/**
 * revokeOwn revokes the token the page is signed in with, as Sign out
 * ends it: a session by Sign out itself (logout, login.js); a key is
 * revoked first, then the page forgets it as Sign out does, and a
 * refusal leaves it signed in, saying nothing, as users.js did.
 */
export function revokeOwn(name: string, tk: Token): Promise<unknown> {
  if (tk.kind === "session") return logout();
  return api("DELETE", accountPath(name, "/tokens/" + tk.id)).then(() => logout(), () => {});
}

/**
 * createKey makes an API key for a user (POST): the key, which the server
 * shows once, goes to shown alone, before the caller reads again; it is
 * kept nowhere else. keep keeps it from the idle limit (idle_exempt, AP
 * KeyLife, D7-A), sent only where it is true; end, an API time, is its
 * end date (expires_at, Block 4), sent only where there is one; from, the
 * addresses and ranges it is held to (allowed_from, AP KeyLife v1.3,
 * D44-A), sent only where there are some; manage, the switch to manage
 * other users without the password (manages_users, D45-A), sent only
 * where it is true and there is a list.
 */
export function createKey(run: Run, name: string, label: string, shown: (key: string) => void, keep = false, end: string | null = null, from: string[] = [], manage = false): Promise<boolean> {
  const body: { label: string; idle_exempt?: boolean; expires_at?: string; allowed_from?: string[]; manages_users?: boolean } = { label };
  if (keep) body.idle_exempt = true;
  if (end) body.expires_at = end;
  if (from.length) body.allowed_from = from;
  if (manage && from.length) body.manages_users = true;
  return run(name, async () => {
    const res = await api<{ token: string }>("POST", accountPath(name, "/tokens"), body);
    shown(res.token);
  }, t("users.keyCreated", { label }));
}

/**
 * The life of an API key that setTokenLife changes (PUT …/tokens/{id}); a
 * field left out keeps the key's: idle_exempt (AP KeyLife, Block 3), and
 * expires_at, its end date, an API time, null for none (Block 4); and
 * allowed_from, the addresses and ranges it is held to, [] for anywhere
 * (AP KeyLife v1.3, D44-A); and manages_users, the switch to manage
 * other users without the password (D45-A).
 */
export interface TokenLife {
  idle_exempt?: boolean;
  expires_at?: string | null;
  allowed_from?: string[];
  manages_users?: boolean;
}

/** addressList reads a field of addresses and ranges, separated by commas, semicolons or spaces, as a list; [] for an empty one. */
export function addressList(v: string): string[] {
  return v.split(/[\s,;]+/).filter(Boolean);
}

/**
 * setTokenLife changes the life of one of a user's API keys (PUT, AP
 * KeyLife, Blocks 3 and 4): kept from the idle limit or held to it again,
 * its end date set, moved or removed. The key as the PUT answers it goes
 * to stored before the caller reads again (taken).
 */
export function setTokenLife(run: Run, name: string, tk: Token, life: TokenLife, stored: (now: Token) => void): Promise<boolean> {
  return run(name, () => taken(api<Token>("PUT", accountPath(name, "/tokens/" + tk.id), life), stored), t("users.keyChanged", { id: tk.id }));
}

/**
 * rekeyToken gives one of a user's API keys a new secret (POST
 * …/tokens/{id}/rekey, AP KeyLife, Block 5), its id and label kept: the
 * secret, which the server shows once, goes to shown alone, before the
 * caller reads again, as createKey's key does; it is kept nowhere else.
 */
export function rekeyToken(run: Run, name: string, tk: Token, shown: (key: string) => void): Promise<boolean> {
  return run(name, async () => {
    const res = await api<NewKey>("POST", accountPath(name, "/tokens/" + tk.id + "/rekey"));
    shown(res.token || "");
  }, t("users.newSecretMade", { id: tk.id }));
}

/** loadIdentities reads a user's identities at the sign-in providers. */
export async function loadIdentities(name: string): Promise<Identity[]> {
  return (await api<Identity[]>("GET", accountPath(name, "/identities"))) || [];
}

/** addIdentity assigns an identity at a provider to a user, by an e-mail or by the user id there (POST). */
export function addIdentity(run: Run, name: string, provider: string, bySubject: boolean, value: string): Promise<boolean> {
  const body = bySubject ? { provider, subject: value } : { provider, email: value };
  return run(name, () => api("POST", accountPath(name, "/identities"), body),
    t("users.identityAdded", { email: bySubject ? t("users.identityUserID", { id: value }) : value }));
}

/** changeIdentity changes an identity's e-mail or user id while no sign-in used it (PUT). */
export function changeIdentity(run: Run, name: string, i: Identity, bySubject: boolean, value: string): Promise<boolean> {
  return run(name, () => api("PUT", accountPath(name, "/identities/" + i.id), bySubject ? { subject: value } : { email: value }), t("users.identityChanged"));
}

/** removeIdentity removes one of a user's identities (DELETE); where an address stands on it, address says whether that goes too. */
export function removeIdentity(run: Run, name: string, i: Identity, address: boolean): Promise<boolean> {
  const choice = i.addresses?.length ? "?remove_address=" + address : "";
  return run(name, () => api("DELETE", accountPath(name, "/identities/" + i.id) + choice), t("users.identityRemoved"));
}
