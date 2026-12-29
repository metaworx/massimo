// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/profile/send.ts
 *
 * What My profile reads and sends, line for line as profile.js,
 * linked.js and login.js did: the signed-in user (GET …/me/profile)
 * with the enabled sign-in providers, the display name and the own
 * password (PUT …/me/profile, the password registered by OPAQUE in the
 * browser after the current one is proved), a link of the own account
 * at a provider started, shown and stored or dropped (…/identities/link);
 * the own second factor read, turned on and off and its recovery codes
 * renewed (…/second-factor, Factor.tsx);
 * the sessions, keys and identities through shared/account.ts with this
 * card's runner. A change reads the users again where the signed-in user
 * may read them (System settings → Users), then My profile, and says how
 * it went under the card, a failure also in the page's toast, in red,
 * since the card's foot may be out of view on a long card (AP MobileApp,
 * D104-A, F45), the line keeping it after the toast goes; an answer after
 * a sign-out is dropped (shared/session.ts).
 */

import { effect, signal, type Signal } from "@preact/signals";
import type { EmailMail, PendingLink, RecoveryCodes, SecondFactor, SecondFactorOn, SecondFactorSecret, User, UserEnded } from "../api";
import { type Run, accountPath } from "../shared/account";
import { emailResent, emailSaid } from "../shared/email";
import { actionRunner, type Outcome, taken } from "../shared/action";
import { closedOf, closeResult } from "../shared/result";
import { canManageUsersOf, me, profileOf } from "../shared/me";
import { session, stillSession } from "../shared/session";
import { profile, said } from "./store";

/** The card at the page's foot that says the line's failure, with the failure it says; null where there is none. */
let footed: { line: Signal<Outcome>; toast: { cancel(): void } } | null = null;

/**
 * atFoot shows the failure res, the line under My profile's card, as an
 * error at the page's foot too (D104-A), one card for the line, the two
 * closing as one (AP UiCleanup): the card's × closes the line, the line's ×
 * takes the card away. A later failure is said by the same card, watched
 * once.
 */
function atFoot(res: Outcome): void {
  const toast = showToast(res.text, { kind: "error", key: "profile" });
  if (footed) {
    footed.line.value = res;
    return;
  }
  const card = { line: signal(res), toast };
  footed = card;
  const stop = effect(() => {
    if (closedOf(card.line.value).value) toast.cancel();
  });
  toast.done.then((why) => {
    stop();
    if (footed === card) footed = null;
    if (why === "closed") closeResult(card.line.peek());
  });
}

/** takeBack takes the card away, the line saying something else by now: a change taken, or nothing. */
function takeBack(): void {
  const card = footed;
  footed = null;
  card?.toast.cancel();
}

/** My profile's runner: its message under the card, a failure also at the page's foot (D104-A); a change read again, System settings' users and My profile with its sessions, keys and identities. */
const runner = actionRunner({
  set: (res) => {
    said.profile = res;
    if (res && !res.ok) atFoot(res);
    else takeBack();
  },
  reload: async () => {
    if (canManageUsersOf()) await window.MassimoParts.users.load(); // System settings → Users, another region
    await readProfile(); // its failure the runner's to say, beside the change taken
  },
  bound: true,
});

/** profileMsg shows text under the card, ok green, else red and at the page's foot too; no text hides it. */
export const profileMsg = runner.say;

/** run sends a change of the user name, says ok, or that it failed and why: what this card and its sessions, keys and identities send. */
export const run: Run = (name, fn, ok) => runner.run(fn, ok, (error) => t("users.failed", { name, error }));

/** endFailed says that the last change of the own password was taken but the server could not end the others. */
let endFailed = false;

/**
 * The own password's runner: a refusal in the line under its form, a
 * change taken as a success at the page's foot, no line left (AP UiCleanup,
 * D67-A), and nothing read again.
 */
const passwordRunner = actionRunner({
  set: (res) => {
    said.password = res && !res.ok ? res : null;
    // a change whose ending of the others failed is the one change that leaves
    // something to do, so its message stays until it is closed (D70-A)
    if (res?.ok) showToast(res.text, { kind: endFailed ? "error" : "success" });
  },
  bound: true,
});

/** passwordMsg says text of the password's form: a refusal in red under it, ok at the page's foot; no text hides the line. */
export const passwordMsg = passwordRunner.say;

/**
 * loadProfile reads the signed-in user for My profile (readProfile); a
 * read that fails says so under the card and leaves it as it was.
 */
export async function loadProfile(): Promise<void> {
  const n = session();
  try {
    await readProfile();
  } catch (e) {
    const name = me.peek()?.user?.name || "";
    if (stillSession(n)) profileMsg(t("users.failed", { name, error: (e as Error).message }), false);
  }
}

/**
 * readProfile reads the signed-in user, with the enabled providers where
 * none are known yet (a read of them under way taken), and counts the
 * read, at which its sessions, keys and identities are read again; then a
 * link come back from a provider (oidcReturn, login.js) is shown to
 * confirm, or why there is none. A read of the user that fails throws and
 * leaves the card as it was; nothing is read where no user name is left to
 * read, as after a sign-out.
 */
async function readProfile(): Promise<void> {
  if (!profileOf(me.peek())) return;
  const name = me.peek()?.user?.name || "";
  if (!name) return; // nobody in any more
  const n = session();
  const u = await api<User>("GET", accountPath(name));
  if (!stillSession(n)) return;
  if (!providersUI.login.length) await takeLoginProviders();
  if (!stillSession(n)) return;
  profile.providers = providersUI.login;
  profile.user = u;
  profile.reads++;
  if (oidcLinked) {
    // back from a link: shown to confirm, or why there is none
    const back = oidcLinked;
    oidcLinked = null;
    if (back.confirm) await readConfirm(name, back.confirm, n);
    else profileMsg(t("profile.linkError." + back.error), false);
  }
}

/** pendingPath is the path of a link come back, before it is stored. */
function pendingPath(name: string, code: string): string {
  return accountPath(name, "/identities/link/pending/" + encodeURIComponent(code));
}

/** readConfirm reads a link come back (GET …/link/pending/{code}) and shows it; one gone or expired says so. */
async function readConfirm(name: string, code: string, n: number): Promise<void> {
  let p: PendingLink;
  try {
    p = await api<PendingLink>("GET", pendingPath(name, code));
  } catch (e) {
    if (stillSession(n)) profileMsg(t("profile.linkError.expired", { error: (e as Error).message }), false);
    return;
  }
  if (stillSession(n)) profile.confirm = { code, p };
}

/** saveName sends the own display name (PUT); taken, who is in is read again, since the 👤 menu names the user by it. */
export function saveName(name: string, display: string): Promise<boolean> {
  const store = (u: User) => {
    if (profile.user?.name === u.name) profile.user = u;
  };
  return run(name, () => taken(api<User>("PUT", accountPath(name), { display_name: display }), store), t("users.saved", { name })).then((ok) => {
    if (ok) loadMe();
    return ok;
  });
}

/**
 * saveEmail sets the own e-mail address (PUT), "" removing it, in a
 * request of its own with the current password proved as for a change of
 * the password (AP Mail v1.0, Block 6, D19-A): the server takes no
 * session's mark for it. The address waits until its link is redeemed;
 * what is said tells whether the mail went out (shared/email.tsx).
 */
export function saveEmail(u: User, address: string, current: string, drop = false): Promise<boolean> {
  let got: User | null = null;
  return run(u.name, async () => {
    const body: Record<string, unknown> = await currentPassword(u, current);
    body[drop ? "drop_pending" : "email"] = address;
    got = await api<User>("PUT", accountPath(u.name), body);
  }, () => emailSaid(drop ? u.email || "" : address, got));
}

/** resendEmail mails the link of the own address that waits again (POST …/email/verify). */
export function resendEmail(u: User): Promise<boolean> {
  let got: EmailMail | null = null;
  return run(u.name, async () => {
    got = await api<EmailMail>("POST", accountPath(u.name, "/email/verify"));
  }, () => emailResent(u.email_pending || "", got));
}

/**
 * changePassword sets the own password (PUT): the current one proved
 * first, where the user has one, by a sign-in by OPAQUE that sends it
 * nowhere, and the new one registered by OPAQUE in the browser; neither
 * goes to the server. With endOthers the other sessions and API keys of the
 * user end with it (D70-A), the session that sends it stays; the sessions
 * and keys are then read again, and where the server could not end them the
 * message says the password is changed and they are to be revoked. Taken,
 * who is in is read again.
 */
export function changePassword(u: User, current: string, password: string, endOthers = false): Promise<boolean> {
  const first = !u.has_password; // a user with keys only: no current one
  endFailed = false;
  const send = async () => {
    const body: Record<string, unknown> = first ? {} : await currentPassword(u, current);
    Object.assign(body, await registerPassword(u.name, password));
    if (endOthers) body.end_others = true;
    const got = await api<UserEnded | null>("PUT", accountPath(u.name), body);
    endFailed = !!got?.end_failed;
  };
  const said = () => t(endFailed ? "me.passwordEndFailed" : first ? "me.passwordSet" : "me.passwordChanged");
  return passwordRunner.run(send, said, (error) => t("users.failed", { name: u.name, error })).then((ok) => {
    if (ok) {
      loadMe();
      // the sessions and keys that ended are gone from the list below
      if (endOthers) loadProfile();
    }
    return ok;
  });
}

/** startLink starts the link of the own account at a provider: a sign-in there, which comes back to My profile (oidcReturn, login.js). */
export async function startLink(name: string, key: string): Promise<void> {
  try {
    const started = await api<{ url: string }>("POST", accountPath(name, "/identities/link/" + encodeURIComponent(key)), { redirect: pageBase() });
    location.assign(started.url);
  } catch (e) {
    profileMsg(t("profile.linkFailed", { error: (e as Error).message }), false);
  }
}

/** confirmLink stores the link shown (POST); taken, it goes, and My profile is read again. */
export function confirmLink(name: string, c: { code: string; p: PendingLink }, address?: boolean): Promise<boolean> {
  const choice = address === undefined ? "" : "?remove_address=" + address;
  return run(name, () => api("POST", pendingPath(name, c.code) + choice), t("profile.linkDone", { name: c.p.provider_name || "" })).then((ok) => {
    if (ok && profile.confirm === c) profile.confirm = null;
    return ok;
  });
}

/** cancelLink drops the link shown (DELETE): one gone already stored nothing either way. */
export async function cancelLink(name: string, c: { code: string; p: PendingLink }): Promise<void> {
  const n = session();
  try {
    await api("DELETE", pendingPath(name, c.code));
  } catch {
    // gone already: nothing was stored either way
  }
  if (!stillSession(n)) return;
  if (profile.confirm === c) profile.confirm = null;
  profileMsg(t("profile.linkCancelled"), true);
}

/** factorPath is the path of a user's second factor. */
function factorPath(name: string, rest = ""): string {
  return accountPath(name, "/second-factor" + rest);
}

/** readFactor reads whether the own second factor is on, and what is left of it. */
export function readFactor(name: string): Promise<SecondFactor> {
  return api<SecondFactor>("GET", factorPath(name));
}

/** startFactor asks for a new secret (POST), the password asked first, with the one-time code where the server wants it; nothing is on until its first code. */
export function startFactor(name: string, code?: string): Promise<SecondFactorSecret> {
  return api<SecondFactorSecret>("POST", factorPath(name), code ? { code } : undefined);
}

/** askAtProvider has the sign-in through a provider ask the second factor too, or no more, with the code as for turnOffFactor. */
export function askAtProvider(name: string, required: boolean, code: string): Promise<unknown> {
  return api("PUT", factorPath(name, "/provider"), code ? { required, code } : { required });
}

/** confirmFactor turns the factor on with the app's first code (PUT), ending the other sessions and keys with endOthers. */
export function confirmFactor(name: string, code: string, endOthers: boolean): Promise<SecondFactorOn> {
  return api<SecondFactorOn>("PUT", factorPath(name), { code, end_others: endOthers });
}

/** turnOffFactor turns the own factor off (DELETE) with the code typed, none where one was just entered, the password asked first where the server wants it (D90-D). */
export function turnOffFactor(name: string, code: string): Promise<unknown> {
  return api("DELETE", factorPath(name), code ? { code } : undefined);
}

/** renewCodes replaces the recovery codes (POST …/recovery), with the code and the password as for turnOffFactor. */
export function renewCodes(name: string, code: string): Promise<RecoveryCodes> {
  return api<RecoveryCodes>("POST", factorPath(name, "/recovery"), code ? { code } : undefined);
}

/** factorChanged reads again what a change of the factor changes: who is in, the users where they may be read, and My profile with its sessions and keys. */
export async function factorChanged(): Promise<void> {
  loadMe();
  if (canManageUsersOf()) await window.MassimoParts.users.load();
  await loadProfile();
}
