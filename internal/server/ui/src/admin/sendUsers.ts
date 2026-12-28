// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/admin/sendUsers.ts
 *
 * What System settings → Users reads and sends, line for line as users.js
 * and providers.js did: the users (GET /api/v1/users) with the enabled
 * sign-in providers and, where they may be read, the roles; a user's
 * change and removal (PUT and DELETE …/users/{name}), the reset of its
 * second factor, a one-time code made for it, a new user (POST)
 * and the password sign-in (the setting auth.password_login) and the
 * password fields' eye (auth.password_reveal); a user's
 * sessions, keys and identities send theirs through this list's runner
 * (run, shared/account.ts). A change reads the users again and says how
 * it went under the list; a user gone from a load that went through
 * forgets its form and its open panel; an answer after a sign-out is
 * dropped (shared/session.ts), and so is one of a read older than the
 * newest asked for. What the signed-in user may do with a user, and the
 * roles it may give it, is the server's word per user (may), else the
 * capabilities'.
 */

import type { User } from "../api";
import { type Run, userPath } from "../shared/account";
import { actionRunner, taken } from "../shared/action";
import { type Confirmed, dialogs } from "../shared/affected";
import { forgetForms } from "../shared/forms";
import { session, stillSession } from "../shared/session";
import { wordNameError } from "../shared/username";
import { enabled, keptOff, keyIdleDays, passwordLogin, passwordReveal, reads, resetSettle, roles, said, userFormKey, userUI, users } from "./store";
import { reveal } from "../shared/password";
import { can, canManageUsersOf, isMe, me } from "../shared/me";
import { takeRoles } from "./sendRoles";

/** usersAdmin says what the signed-in user may do with users where the server's may says nothing, and so whether it adds one: everything, guests only, or nothing but its own user, which with passwords or integrations alone adds none. */
export function usersAdmin(): "all" | "guests" | "self" {
  return can("users") ? "all" : can("guests") ? "guests" : "self";
}

/** mayManage says whether a user is the signed-in user's to change beyond its own name and password: the server's may, else the capabilities. */
export function mayManage(u: User): boolean {
  if (u.may) return u.may.manage;
  const a = usersAdmin();
  return a === "all" || (a === "guests" && u.role === "guest");
}

/** mayPassword says whether a user's password is the signed-in user's to set. */
export function mayPassword(u: User): boolean {
  return u.may ? u.may.password : mayManage(u) || isMe(u.name);
}

/**
 * roleOptions are the roles a user may be given, for its choice: for a
 * listed user u the server's word (may.roles, in the roles' order: for an
 * integration's user those within its integration's maximum and
 * integration, AP AccessEnds, D3); else with users every role (those
 * read, else the default keys), with guests only guest, owner only for
 * an owner (the server's rank rule), and for a new user (no u) no
 * integration, which the server gives no new user. current, the stored
 * role, and chosen, a role chosen and not saved, are kept in the list,
 * so that a list read again with fewer roles leaves the choice shown.
 */
export function roleOptions(current?: string, u?: User, chosen?: string): [string, string][] {
  const read = roles.list;
  let keys: string[];
  if (u?.may) keys = [...(u.may.roles || [])];
  else {
    if (usersAdmin() === "guests") keys = ["guest"];
    else if (read) keys = read.map((r) => r.key);
    else keys = [...DEFAULT_ROLES];
    if (me.value?.role?.key !== "owner") keys = keys.filter((k) => k !== "owner");
    if (!u) keys = keys.filter((k) => k !== "integration");
  }
  for (const k of [current, chosen]) if (k && !keys.includes(k)) keys.push(k);
  return keys.map((k) => [k, roleLabel(k, (read || []).find((x) => x.key === k)?.name)]);
}

/** loadRolesForUsers has the roles read for the role choice where the page holds none, taking the read under way (takeRoles); none where they may not be read. */
async function loadRolesForUsers(): Promise<void> {
  if (roles.list) return;
  try {
    await takeRoles();
  } catch {
    // the choice offers the default roles; the roles card says why it has none
  }
}

/** The number of the newest read of the users asked for (loadUsers). */
let newestUsers = 0;

/**
 * loadUsers reads the users, the enabled providers for their identities
 * and the roles for the role choice; a user the list no longer gives
 * forgets its form (removed, here or by another client). Reads may
 * overlap, two changes in Integrations each asking for one: the answers
 * of a read older than the newest asked for, a failure too, are dropped,
 * whatever order they come in. A load that fails throws before it, leaves the list as
 * it was and marks it failed (users.failed).
 */
export async function loadUsers(): Promise<void> {
  if (!canManageUsersOf()) return;
  const n = session();
  const read = ++newestUsers;
  const newest = () => stillSession(n) && read === newestUsers;
  let list: User[];
  try {
    list = (await api<User[]>("GET", "api/v1/users")) || [];
  } catch (e) {
    if (!newest()) return; // an older read's failure says nothing of the list
    users.failed = true;
    throw e;
  }
  if (!newest()) return; // signed out meanwhile, or a later read asked for: nothing of it is shown
  const now = new Set(list.map((u) => u.name));
  for (const u of users.list) {
    if (now.has(u.name)) continue;
    forgetForms(userFormKey(u.name));
    userUI.forget(u.name); // made again under the same name, it does not open by itself
  }
  users.list = list;
  users.loaded = true;
  users.failed = false;
  const providers = await loadLoginProviders();
  if (!newest()) return;
  enabled.value = providers;
  await loadRolesForUsers();
}

/** The users' runner: its message under the list; a change read again, and the open panels' sessions, keys and identities with it. */
const runner = actionRunner({
  set: (res) => {
    said.users = res;
  },
  reload: async () => {
    await loadUsers();
    reads.value++;
  },
  bound: true,
});

/** usersMsg shows text under the list, ok green, else red; no text hides it. */
export const usersMsg = runner.say;

/** run sends a change of the user name, says ok, or that it failed and why; a user's sessions, keys and identities send theirs through it (shared/account.ts). */
export const run: Run = (name, fn, ok) => runner.run(fn, ok, (error) => t("users.failed", { name, error }));

/**
 * saveUser sends a user's change (PUT): body the fields that differ; a
 * new password registered by OPAQUE in the browser first, one's own after
 * proving the current one, neither sent to the server. A role that makes
 * the user need a second factor is confirmed first (confirmed).
 */
export function saveUser(u: User, body: Record<string, unknown>, password: string, current: string | null, confirmed: Confirmed): Promise<boolean> {
  const send = async () => {
    if (password) {
      if (current !== null) Object.assign(body, await currentPassword(u, current));
      Object.assign(body, await registerPassword(u.name, password));
    }
    return taken(confirmed((q) => api<User>("PUT", userPath(u.name) + q, body)), storeUser);
  };
  return run(u.name, send, t("users.saved", { name: u.name })).then((ok) => {
    if (ok && password && isMe(u.name)) loadMe();
    return ok;
  });
}

/**
 * storeUser puts a user as a write answered it into the list, keeping what
 * the list alone gives, its integration marks and links, and leaving out
 * what the list does not: the caller's own one-time code, which confirmed
 * has shown, and what ending the other sessions and keys left. The code's
 * end (setup_code_expires_at) is the user's and the list's too.
 */
function storeUser(answer: User): void {
  const { setup_code, ended, end_failed, ...now } = answer as User & { setup_code?: string; ended?: number[]; end_failed?: boolean };
  users.list = users.list.map((u) => (u.name === now.name ? { ...now, integration: u.integration, links: u.links } : u));
}

/** removeUser deletes a user (DELETE). */
export function removeUser(u: User): Promise<boolean> {
  return run(u.name, () => api("DELETE", userPath(u.name)), t("users.removed", { name: u.name }));
}

/** A one-time code as an answer holds it, the one time the server gives it. */
interface Given {
  setup_code?: string;
  setup_code_expires_at?: string;
}

/** showCode shows the code an answer holds for the user name until it is kept. */
async function showCode(name: string, got: Given | null | undefined): Promise<void> {
  if (got?.setup_code) await dialogs.keepCode?.(got.setup_code, got.setup_code_expires_at, t("users.codeFor", { name }));
}

/**
 * codeGiven puts into the entry of the user name what a one-time code made
 * for it changed, as the list gives it (changed, and the code's end from
 * the answer got, never the code), so that a read that fails afterwards
 * leaves nothing offering to do it again over the code just handed over.
 */
function codeGiven(name: string, got: Given | null | undefined, changed: Partial<User>): void {
  users.list = users.list.map((u) => (u.name === name ? { ...u, ...changed, setup_code_expires_at: got?.setup_code_expires_at } : u));
}

/**
 * resetSecondFactor takes another user's second factor away (DELETE), which
 * signs that user out, with its API keys where removeKeys says so, and
 * shows the one-time code the reset gives; the password is asked first.
 */
export function resetSecondFactor(u: User, removeKeys: boolean): Promise<boolean> {
  let left = false;
  const n = session();
  return run(u.name, async () => {
    const got = await api<Given & { revoke_failed?: boolean }>("DELETE", userPath(u.name, "/second-factor" + (removeKeys ? "?revoke_keys=1" : "")));
    left = !!got?.revoke_failed;
    await showCode(u.name, got);
    // the factor is gone, and the sign-in asks the password and the code
    if (stillSession(n)) codeGiven(u.name, got, { second_factor: false, setup_code_at_sign_in: true });
  }, () => t(left ? "users.secondResetKeysLeft" : "users.secondReset", { name: u.name }));
}

/**
 * makeCode makes a one-time code for another user (POST
 * …/second-factor/code) and shows it; with replacesPassword the code takes
 * the password's place, which goes, and the user's sessions end.
 */
export function makeCode(u: User, replacesPassword: boolean): Promise<boolean> {
  const n = session();
  return run(u.name, async () => {
    const got = await api<Given>("POST", userPath(u.name, "/second-factor/code"), { replaces_password: replacesPassword });
    await showCode(u.name, got);
    if (stillSession(n)) codeGiven(u.name, got, replacesPassword ? { has_password: false, password_changed_at: undefined } : {});
  }, t("users.codeMade", { name: u.name }));
}

/**
 * createUser adds a user (POST), its password registered in the browser
 * first, or with oneTime a one-time code in its place, which is then shown;
 * a refusal of its name is worded as the page's check words it and handed
 * to said, the line under the name.
 */
export function createUser(body: Record<string, unknown> & { name: string }, password: string, oneTime: boolean, said: (text: string) => void): Promise<boolean> {
  const create = async () => {
    if (oneTime) body.one_time_code = true;
    else if (password) Object.assign(body, await registerPassword(body.name, password));
    let got: Given;
    try {
      got = await api<Given>("POST", "api/v1/users", body);
    } catch (e) {
      const worded = wordNameError(e as Error, body.name);
      if (worded) {
        said(worded);
        (e as Error).message = worded;
      }
      throw e;
    }
    await showCode(body.name, got);
  };
  return run(body.name, create, t("users.created", { name: body.name }));
}

/** loadPasswordLogin reads whether the server takes the password sign-in, whether the password fields offer their eye and the days an API key may stay unused, for a holder of settings, who alone sees them. A read that fails throws: the switches stay as they were, and the caller says why. */
export async function loadPasswordLogin(): Promise<void> {
  if (!can("settings")) return;
  const n = session();
  const all = (await api<Record<string, { value?: string }>>("GET", "api/v1/settings")) || {};
  if (!stillSession(n)) return;
  const v = all["auth.password_login"];
  passwordLogin.value = !v || v.value !== "false";
  const eye = all["auth.password_reveal"];
  passwordReveal.value = !eye || eye.value !== "false";
  const settle = all["auth.reset_settle_by_other"];
  resetSettle.value = !settle || settle.value !== "false";
  const idle = all["auth.key_idle_days"];
  keyIdleDays.value = idle ? Number(idle.value) || 0 : 0;
}

/**
 * setKeyIdleDays writes the days an API key may stay unused before it
 * ends (auth.key_idle_days, 0 for off; AP KeyLife, Block 3), saved as its
 * field is left, and says so; refused, the line says why and the field
 * keeps what was typed. It resolves to whether it was taken.
 */
export async function setKeyIdleDays(days: number): Promise<boolean> {
  const n = session();
  try {
    await api("PUT", "api/v1/settings", { "auth.key_idle_days": days });
    if (!stillSession(n)) return false;
    keyIdleDays.value = days;
    usersMsg(days ? tn("users.keyIdleSaved", days) : t("users.keyIdleOff"), true);
    return true;
  } catch (e) {
    if (stillSession(n)) usersMsg(t("users.failed", { name: "", error: (e as Error).message }), false);
    return false;
  }
}

/**
 * keepOpenOff turns keeping the server open off (auth.keep_open false),
 * saved at once, then reads who is in, so that the whole page knows the
 * server is kept open no more, by a read that asks for nobody: the page
 * asks for the owner again at its next load and nothing at once (AP
 * FirstOwner, D5, D31, D44); refused, the switch stays on and the line
 * says why. Turning it on is the sign-in card's confirmation alone (D32).
 */
export async function keepOpenOff(): Promise<void> {
  const n = session();
  try {
    await api("PUT", "api/v1/settings", { "auth.keep_open": false });
    if (!stillSession(n)) return;
    keptOff.showing = true;
    await loadMe(false);
  } catch (e) {
    if (stillSession(n)) usersMsg(t("users.keepOpenFailed", { error: (e as Error).message }), false);
  }
}

/**
 * setPasswordReveal turns the password fields' eye on or off (AP
 * MobileApp, D84-A), saved at once, and this page's fields follow at once,
 * the others at their next look at /healthz; refused, the switch stays as
 * stored.
 */
export async function setPasswordReveal(on: boolean): Promise<void> {
  const n = session();
  try {
    await api("PUT", "api/v1/settings", { "auth.password_reveal": on });
    if (!stillSession(n)) return;
    passwordReveal.value = on;
    reveal.value = on;
    usersMsg(t(on ? "users.passwordRevealOn" : "users.passwordRevealOff"), true);
  } catch (e) {
    if (stillSession(n)) usersMsg(t("users.failed", { name: "", error: (e as Error).message }), false);
  }
}

/**
 * setResetSettle turns on or off that only an owner settles the finding of a
 * reset of a second factor that a user made, never the user it names
 * (auth.reset_settle_by_other; AP SecondFactor v1.20, Block 32, D125-A),
 * saved at once; only an owner may, and a refusal says why, the switch
 * staying as stored.
 */
export async function setResetSettle(on: boolean): Promise<void> {
  const n = session();
  try {
    await api("PUT", "api/v1/settings", { "auth.reset_settle_by_other": on });
    if (!stillSession(n)) return;
    resetSettle.value = on;
    usersMsg(t(on ? "users.resetSettleOn" : "users.resetSettleOff"), true);
  } catch (e) {
    if (stillSession(n)) usersMsg(t("users.failed", { name: "", error: (e as Error).message }), false);
  }
}

/** setPasswordLogin turns the password sign-in on or off, saved at once; refused, the switch stays as stored. */
export async function setPasswordLogin(on: boolean): Promise<void> {
  const n = session();
  try {
    await api("PUT", "api/v1/settings", { "auth.password_login": on });
    if (!stillSession(n)) return;
    passwordLogin.value = on;
    usersMsg(t(on ? "users.passwordLoginOn" : "users.passwordLoginOff"), true);
  } catch (e) {
    if (stillSession(n)) usersMsg(t("users.failed", { name: "", error: (e as Error).message }), false);
  }
}
