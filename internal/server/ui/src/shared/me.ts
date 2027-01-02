// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/me.ts
 *
 * Who the page is signed in as, as a signal: app.js' state.me is it
 * underneath (shared/data.ts), written by login.js applyCaps at every
 * read of who is in, and null from a sign-out until the next read; the
 * token the page is signed in with beside it. What who is in may do, the
 * rules of login.js line for line (can, canManageUsersOf, systemOf,
 * settingsPageOf, isMe), and whether who is in passes a route of the
 * owner's alone (ownerOf): a part's drawing that asks one follows who is
 * in, a handler asks at that moment. A user's sessions say by
 * it which is "this device" and which key it was made from (System
 * settings → Users and My profile alike), and My profile and the
 * notifications' card are drawn for whoever it names; whether it has My
 * profile (profileOf); and who is in in
 * the page's words (whoOf): the personal page's row, ☰'s Sign out and
 * Personal settings' tooltip, and the sign-out's question say it alike;
 * and whether the first owner can be created from here (firstOwnerOf);
 * and whether one's own new password needs the current one (needsCurrent);
 * and whether a second factor the user needs is still to be set up
 * (factorMissing, factorMissingOf), or the session has given none and so
 * lacks something (limitedOf), which the warnings of factorWarningOf say.
 */

import { computed, signal } from "@preact/signals";
import type { Me, Token, User } from "../api";
import { stillSession } from "./session";

/** Who the page is signed in as (GET /api/v1/me), null before it is read and after a sign-out. */
export const me = signal<Me | null>(null);

/** The token the page is signed in with, null for none. */
export const own = computed<Token | null>(() => me.value?.token || null);

/** What the page says of who is in (whoOf): the row's line, Sign out's label (null for none), whether it only forgets a key and its icon, the name for ☰'s tooltip, and whether My profile is there. */
export interface Who {
  line: string;
  signOut: string | null;
  keyOnly: boolean;
  icon: string;
  name: string;
  profile: boolean;
}

/**
 * whoOf words who is in, in the page's language, for the personal page's
 * row, ☰ and the dialog that asks before a sign-out (renderMe of login.js
 * before): a session ends; an API key or the token is only forgotten
 * (Forget key, with a key's icon); an open server or one without
 * authentication has nothing to end and no profile. null is before it is
 * known and after a sign-out.
 */
export function whoOf(me: Me | null): Who {
  let line = "";
  let signOut: string | null = null;
  if (me && me.mode === "users" && me.user) {
    line = t("me.signedIn", { name: me.user.display_name || me.user.name, role: roleLabel(me.role?.key || "", me.role?.name) });
    if (me.token && me.token.kind === "api") {
      line = t("me.withKey", { name: me.user.name, label: me.token.label || "" });
      signOut = t("me.forgetKey");
    } else {
      signOut = t("me.signOut");
    }
  } else if (me && me.mode === "open") {
    line = t("me.open");
  } else if (me && me.mode === "token") {
    line = t("me.token");
    signOut = t("me.forgetKey");
  } else if (me) {
    line = t("me.none");
  }
  const keyOnly = !!me && ((!!me.token && me.token.kind === "api") || me.mode === "token");
  const u = me && me.user;
  const name = u ? (u.display_name && u.display_name !== u.name ? u.display_name + " (" + u.name + ")" : u.name) : "";
  return { line, signOut, keyOnly, icon: keyOnly ? "icon-key" : "icon-signout", name, profile: profileOf(me) };
}

/**
 * profileOf says whether who is in has My profile: a user signed in; an
 * open server and the server's token have none. The rule's one home: the
 * parts ask it, me.peek() where they must not follow it.
 */
export function profileOf(m: Me | null): boolean {
  return !!(m && m.mode === "users" && m.user);
}

/**
 * can reports whether who is in may do something (hasCap of login.js,
 * line for line): outside users mode, and with nobody known, everyone
 * may do everything but set up mail outside users mode, which the server
 * refuses there. A part's drawing that asks it follows who is in; a
 * handler asks it at that moment.
 */
export function can(c: string, m: Me | null = me.value): boolean {
  if (!m) return true;
  if (m.mode !== "users") return c !== "mail";
  return (m.capabilities || []).includes(c);
}

/** The apartments of a scoped user's scope (GET /api/v1/me, scope.apartments), each with its uid, key, name, zone and rooms. */
export type ScopeApartment = NonNullable<Me["scope"]>["apartments"][number];

/**
 * scopeOf is the apartments of who is in where a stay or a maker bounds them
 * (AP Apartments v1.4, Block 9): the list me.scope gives, empty where no stay
 * holds now, and null where the user is not scoped, which is the owner's and
 * any unscoped user's. A scoped user is told its own apartments here, never by
 * GET /api/v1/apartments, which only a holder of apartments may read.
 */
export function scopeOf(m: Me | null = me.value): ScopeApartment[] | null {
  return m && m.mode === "users" && m.scope ? m.scope.apartments : null;
}

/**
 * cubelessOf says whether the page reads no Cube route for who is in (AP
 * Apartments v1.5, Block 10, part 10a): where a stay or a maker bounds the user
 * (me.scope is not null), the page asks for nothing under /api/v1/cubes, nor
 * for /api/v1/system, opens no Cube's event stream and shows no System info;
 * the apartment's view, its stream and /api/v1/log are what it has. The rule's
 * one home on the parts' side: app.js' cubeless() is its plain twin, and each
 * read of a Cube route asks one of them first.
 */
export function cubelessOf(m: Me | null = me.value): boolean {
  return scopeOf(m) !== null;
}

/**
 * stillCube is what a read of a Cube route asks before it keeps its answer:
 * the session is the one it was asked in (n, taken before the await), and
 * who is in still reads the Cubes, which a read of who is in may have ended
 * meanwhile without a new session.
 */
export function stillCube(n: number): boolean {
  return stillSession(n) && !cubelessOf();
}

/** canManageUsersOf reports whether who is in may use the users' routes: with users, guests, passwords or integrations, the last for an integration's users (canManageUsers of login.js; AP AccessEnds, D46-A). */
export function canManageUsersOf(m: Me | null = me.value): boolean {
  return can("users", m) || can("guests", m) || can("passwords", m) || can("integrations", m);
}

/**
 * systemOf reports whether who is in sees System settings or Maintenance:
 * a capability of one of their cards, Maintenance's among them: settings
 * for the Maintenance card's and the Limits card's settings (AP
 * ServerLimits, D6-A), and the server's backups (backup.server,
 * backup.retry) and the Cubes' (backup) (hasSystem of login.js).
 */
export function systemOf(m: Me | null = me.value): boolean {
  return ["cubes", "pair", "backup", "roles", "capabilities", "auth", "integrations", "apartments", "update", "restart", "reboot", "settings", "backup.server", "backup.retry", "mail", "factory.reset"]
    .some((c) => can(c, m)) || canManageUsersOf(m);
}

/**
 * ownerOf reports whether who is in passes a route of the owner's alone
 * (capOwner of internal/server/auth.go): outside users mode, and with
 * nobody known, everyone does; in users mode a user of the role owner,
 * not through an integration's key. The server backups' keys are the
 * owner's (AP ServerBackup, D4-A).
 */
export function ownerOf(m: Me | null = me.value): boolean {
  if (!m || m.mode !== "users") return true;
  return m.role?.key === "owner" && !m.integration;
}

/** settingsPageOf reports whether who is in may open System settings: a capability of one of its cards, not of Maintenance's alone (backup, update, restart, reboot; hasSettingsPage of login.js). */
export function settingsPageOf(m: Me | null = me.value): boolean {
  return ["cubes", "pair", "roles", "capabilities", "auth", "integrations", "apartments", "mail"].some((c) => can(c, m)) || canManageUsersOf(m);
}

/** isMe reports whether a user is the one signed in (isSelf of login.js). */
/**
 * Whether a first password, one another sets, or a role raised to owner now
 * counts for the sensitive mail settings only a day later: on a server with
 * users that has had its way in (AP Mail v1.0, Block 11).
 */
export function mailWaitsOf(m: Me | null = me.value): boolean {
  return !!m && m.mode === "users" && !m.first_password;
}

export function isMe(name: string, m: Me | null = me.value): boolean {
  return !!(m && m.user && m.user.name === name);
}

/**
 * needsCurrent says whether a user's own new password goes only with the
 * current one (putUser of internal/server/users_api.go): the user has
 * one, and it is of auth_version 2, which the page proves by signing in
 * with it, or who is in does not hold users. A holder of users whose
 * password is still of version 1 may leave it empty: the server then asks
 * for the password in its own dialog.
 */
export function needsCurrent(u: User, m: Me | null = me.value): boolean {
  return u.has_password && (u.auth_version === 2 || !can("users", m));
}

/**
 * factorMissing says whether a user has to set a second factor up: a
 * regular user who needs one, by a capability of their role, and has none
 * (AP SecondFactor v1.14, Block 18).
 */
export function factorMissing(u: User): boolean {
  return !u.integration && !!u.second_factor_required && !u.second_factor;
}

/** limitedOf says whether the session of who is in has capabilities off for want of a second factor. */
export function limitedOf(m: Me | null = me.value): boolean {
  return profileOf(m) && !!m?.withheld?.length;
}

/**
 * factorWarningOf is what the warning of the second factor says of who is
 * in: "unlock" for a session that lacks something and whose user has a
 * factor to give; "code" for one that lacks something, whose user has none
 * and takes a one-time code to unlock it or to set one up, as after a
 * sign-in with a code in place of the password (D113-C); "setUp" for a user
 * who needs a factor and has none, and no code to give; null for neither.
 */
export function factorWarningOf(m: Me | null = me.value): "unlock" | "code" | "setUp" | null {
  if (limitedOf(m)) {
    if (m?.user?.second_factor) return "unlock";
    if (!m?.setup_without_code) return "code";
    return "setUp";
  }
  return factorMissingOf(m) ? "setUp" : null;
}

/** The warning's words by what it says: its line, its button and its item in the header's pill. */
export const FACTOR_WARNINGS = {
  unlock: { line: "factor.limited", button: "factor.enterCode", item: "factor.enterCode" },
  code: { line: "factor.limitedCode", button: "factor.codeOrSetUp", item: "factor.codeOrSetUp" },
  setUp: { line: "factor.missing", button: "factor.setUpNow", item: "factor.setUp" },
} as const;

/** warningAction opens what the warning is about: the unlock dialog, or for a page signed in with a key, which has no session to unlock, the setup in My profile. */
export function warningAction(): void {
  if (me.peek()?.token?.kind === "session") window.MassimoParts.askUnlock();
  else location.hash = FACTOR_SETUP;
}

/** factorMissingOf is who is in where they have to set a second factor up (factorMissing), else null: what the header's pill and the notice at the top of the page warn of. */
export function factorMissingOf(m: Me | null = me.value): User | null {
  const u = profileOf(m) ? m?.user || null : null;
  return u && factorMissing(u) ? u : null;
}

/** The address that shows My profile and starts setting a second factor up (profile/index.tsx). */
export const FACTOR_SETUP = "#profile?factor";

/**
 * firstOwnerOf says whether the first owner can be created from here: an
 * open server, a store without users (a server without a store has no
 * owner to create, AP FirstOwner D6), where who is in says the caller may
 * (setup, a caller on the local network). The sign-in card asks for the
 * owner by it, where the server is not kept open (auth.keep_open).
 */
export function firstOwnerOf(m: Me | null): boolean {
  return !!(m && m.mode === "open" && m.setup);
}
