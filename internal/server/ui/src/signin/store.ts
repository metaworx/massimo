// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/store.ts
 *
 * What the sign-in's card is drawn from (AP UiParts, Block 14): the
 * opening askLogin of login.js asks for (open: the way chosen, or the
 * first owner's form, a provider's refusal, the sign-in it answers), the
 * way chosen, the form's line, the providers' buttons and their line,
 * the self-signed certificate's line, the login by fingerprint not kept
 * with the choice it waits for, and the focus asked for; on a server
 * without users whether the card asks for the first owner (asksOwner),
 * Skip for now, which holds for the page's load (AP FirstOwner, D10),
 * and the card turned to the sign-in where the server has users after
 * all; the step of the first owner's place, the form, the confirmation
 * that keeps the server open (AP FirstOwner, Block 3) or the start from a
 * backup, whose turn to the sign-in says so (AP ServerBackup, Block 11),
 * its line,
 * whether a request of the card is under way, which keeps every control
 * that ends the card off, and whether the card is open, for Escape, which
 * leaves a card the user opened (AP LooseEnds, D3), the second step a
 * password sign-in waits in (askCodeHere; AP SecondFactor v1.4, Block 6),
 * the successes whose secrets are to go, and the opening a way's submit takes, which its
 * answer is checked against after each await, and which the first way
 * to set its token takes (opening, AP LooseEnds, D44). No name,
 * password or key typed is kept here:
 * the card's fields are not controlled (UiParts D210), read at the
 * submit, emptied at each opening, and their secrets, the passwords and
 * the key, emptied too once the card has closed on a sign-in or a new
 * owner and the page's first reads after it have settled (AP LooseEnds,
 * D13, D41-A).
 */

import type { LoginProvider } from "../api";
import { live } from "../shared/live";
import type { Outcome } from "../shared/action";
import { firstOwnerOf, me } from "../shared/me";
import { keptOpen, takeAsker } from "../shared/owner";
import { type CodeWait, codeWait, failedBack, type Passed, passing, type ProviderBack, readAgain, type Step } from "../shared/second";
import { webHost } from "../shared/host";
import type { SecondPasswordStep, SecondStepAccount } from "../api";
import { session, stillSession } from "../shared/session";

/** A way to sign in, by the button's data-way: the name and the password, or an API key; and code, the name and a one-time code, which the password's form leads to. */
export type Way = "password" | "key" | "code";

/** Where the focus is asked to go: the chosen way's first field, the password, the API key's field after its refusal, Try again, the first owner's name, the confirmation that keeps the server open, the button that opens it, the start from a backup and its button. */
export type FocusOn = "way" | "password" | "key" | "retry" | "owner" | "keep" | "keepButton" | "backup" | "backupButton";

/** The first owner's place: the form, the confirmation that keeps the server open, or the start from a backup (FromBackup.tsx). */
export type OwnerStep = "form" | "keep" | "backup";

/** BANNER is the browser's key for the open server's warning hidden, per origin and so per server, while there is no owner (AP FirstOwner, D2, D38). */
const BANNER = "massimo.openBanner";

/** The card's state; opened counts the openings, succeeded the successes whose secret fields are to be emptied now (settled), shown says the card is open, owner says the first owner's form is shown instead of the ways, focus the focus asked for, forgot the sign-outs that emptied the start from a backup (forgetCard). */
export const card = live({
  opened: 0,
  succeeded: 0,
  shown: false,
  owner: false,
  way: "password" as Way,
  said: null as Outcome | null,
  keySaid: null as Outcome | null,
  ownerSaid: null as Outcome | null,
  ownerStep: "form" as OwnerStep,
  keepSaid: null as Outcome | null,
  working: false,
  creating: false,
  byUser: false,
  bannerHidden: readStored(BANNER) === "hidden",
  providers: [] as LoginProvider[],
  removed: "",
  providersSaid: null as Outcome | null,
  selfSigned: false,
  /** The server mails password resets (GET /api/v1/password-reset), so "Forgot password?" asks for the mail. */
  resetOffered: false,
  keepFailed: null as Outcome | null,
  code: null as CodeWait | null,
  waysOff: false,
  focus: { n: 0, on: "way" as FocusOn },
  forgot: 0,
  retry: null as WayBack | null,
  prefill: null as { user: string; code: string | null } | null,
});

/** The control that asked for the first owner's card (shared/owner.ts askOwner), given the focus back when the card is left; null for none. */
let asker: HTMLElement | null = null;

/** The sign-in the card answers, as askLogin handed it over; null while none is open. */
let asking: SignInAsk | null = null;

/** skipped is Skip for now taken in this load of the page: the card asks for the first owner no more until the next (AP FirstOwner, D10). */
let skipped = false;

/** restored is a start from a backup under way or done (AP ServerBackup, Block 11): the turn to the sign-in that follows says that the backup's users sign in now. */
let restored = false;

/** The choice the login by fingerprint not kept waits for: true Try again, false Sign in without it, null dropped. */
let choose: ((again: boolean | null) => void) | null = null;

/**
 * leaves says whether Escape leaves the card now, as "Back to the page"
 * does (AP LooseEnds, D3): the first owner's place shown in a card the
 * user opened from the running page (the banner, ☰, Users), at either of
 * its steps, while no request of the card runs. Not the start's card, nor
 * a sign-in the server asks for.
 */
export function leaves(): boolean {
  return card.shown && card.owner && card.byUser && !card.working;
}

/** askFocus asks for the focus on one of the card's places, given in the drawing that follows. */
export function askFocus(on: FocusOn): void {
  card.focus = { n: card.focus.n + 1, on };
}

/** dropChoice drops a choice still waited for: its sign-in goes no further. */
function dropChoice(): void {
  const c = choose;
  choose = null;
  card.keepFailed = null;
  card.waysOff = false;
  if (c) c(null);
}

/** dropCode leaves a second step still waited for: its sign-in goes no further, and a session it still gets is ended. */
function dropCode(): void {
  const c = card.code;
  card.code = null;
  c?.left();
}

/**
 * askCodeHere shows the second step in the card, in the password form's
 * place, and answers what its code gave, null where Back was pressed or
 * the card was closed or opened anew (shared/second.tsx codeWait).
 */
export function askCodeHere(step: Step, back: ProviderBack | null = null): Promise<Passed | null> {
  dropCode();
  const { wait, answer } = codeWait(step);
  wait.back.value = back;
  card.code = wait;
  return answer.finally(() => {
    wait.host.forgetStep?.(); // signed in, left, or gone: no way back is waited for
    if (card.code === wait) card.code = null;
  });
}

/**
 * providerStep asks the step a provider's sign-in came back with, in the
 * card of the opening that is the card's now, and signs in with what it
 * gives; back is what the way back from a provider left for it.
 */
export function providerStep(step: Step, back: ProviderBack | null = null): void {
  const { a, still, take } = opening();
  askCodeHere(step, back).then(
    async (got) => {
      if (!got) return;
      if (!still() || !a) {
        endSession(got.token);
        return;
      }
      take();
      await setToken(got.token);
      await finishSignIn(a);
    },
    (e: Error) => {
      if (still()) card.said = { text: e.message, ok: false };
    },
  );
}

/** A way back from a provider at the password step, as boot.js read it: pending the step's id this tab kept, confirm or error what the address said; no pending, a way back this tab has no step for. */
export interface WayBack {
  pending?: string;
  confirm?: string;
  error?: string;
}

/** invitations counts those the card shown took (invite), so that a step being read meanwhile is shown over none. */
let invitations = 0;

/** lost says on the one-time code's way that this window has no step to go on with. */
function lost(): void {
  card.way = "code";
  card.said = { text: t("login.providerLost"), ok: false };
  askFocus("way");
}

/** providerLost takes a way back that reached a page already running, which keeps no step of it: said where the card shows its ways. */
export function providerLost(): void {
  if (card.shown && !card.owner && !card.code) lost();
}

/**
 * providerBack goes on after the way to a provider, in the card just opened:
 * with the step's id kept, the account held is asked for, or the step read
 * again; without, nothing is sent. The card's ways are off meanwhile.
 */
export async function providerBack(back: WayBack): Promise<void> {
  card.retry = null;
  if (!back.pending) {
    lost();
    return;
  }
  card.way = "code";
  card.said = null;
  const pending = back.pending;
  const { still: same } = opening();
  const since = invitations;
  const still = () => same() && since === invitations;
  const host = webHost();
  const ask = <T>(body: Record<string, unknown>) => host.send({ pending, ...body }) as Promise<unknown> as Promise<T>;
  card.working = true;
  let step: SecondPasswordStep;
  let left: ProviderBack | null = null;
  try {
    try {
      if (back.confirm) {
        const held = await ask<SecondStepAccount>({ confirm: back.confirm });
        step = held.step;
        left = { account: held.account, confirm: back.confirm };
      } else {
        step = await ask<SecondPasswordStep>({ resume: true });
        if (back.error) left = failedBack(back.error);
      }
    } catch (e) {
      // an account no more held, or a provider gone meanwhile: the step is still the password's
      const code = (e as { code?: string }).code;
      if (!back.confirm || (code !== "identity_link_unknown" && code !== "provider_unknown")) throw e;
      step = await ask<SecondPasswordStep>({ resume: true });
      left = failedBack(code === "provider_unknown" ? "off" : "expired");
    }
  } catch (e) {
    const err = e as Error & { code?: string };
    if (!still()) return;
    card.said = { text: err.code === "2fa_not_started" ? t("login.providerGone") : t("login.failed", { error: err.message }), ok: false };
    // the step is the server's still, and its id in memory: another try reads it
    if (passing(err)) card.retry = back;
    return;
  } finally {
    card.working = false;
  }
  if (still()) providerStep(step, left);
}

/** providerReturned reads the step again where the page, restored from the back-forward cache, was at the provider for it (the id it kept). */
export function providerReturned(pending: string): void {
  const wait = card.code;
  if (wait && wait.step.peek().pending === pending) readAgain(wait, "");
}

/** wayOf is the way an invitation is for: the one-time code's where its link carries a code or says one comes, else the password's. */
function wayOf(inv: { code: string | null }): Way {
  return inv.code === null ? "password" : "code";
}

/**
 * open takes an opening of askLogin: the way chosen, or "owner" for the
 * first owner's form, a line to say under the providers' buttons (said, ""
 * for none: a provider's refusal, or that the session was taken over at the
 * home address, session_moved) and the sign-in it answers; the card's
 * lines cleared, a choice still waited for dropped, and the fields emptied
 * and the focus given with the drawing that follows.
 */
export function open(on: Way | "owner", said: string, ask: SignInAsk): void {
  dropChoice();
  dropCode();
  asking = ask;
  restored = false;
  card.owner = on === "owner";
  if (on !== "owner") bannerAgain(); // a sign-in asked for: the server has users, and the warning's hiding is forgotten (D45)
  asker = on === "owner" ? takeAsker() : null;
  card.byUser = !!asker;
  // an invitation the address held is the one-time code's: its way chosen, its fields filled by the card's drawing
  card.prefill = on === "owner" ? null : takeInvited();
  card.way = on === "owner" ? "password" : card.prefill ? wayOf(card.prefill) : on;
  card.ownerStep = "form";
  card.said = null;
  card.keySaid = null;
  card.ownerSaid = null;
  card.keepSaid = null;
  card.providersSaid = said ? { text: said, ok: false } : null;
  card.retry = null;
  card.shown = true;
  emptyDue = false; // the opening empties the fields: a success's emptying still due would meet what is typed now
  card.opened++;
  askFocus(on === "owner" ? "owner" : "way");
}

/**
 * invite takes an invitation whose link was opened while the card shows (login.js
 * invitationArrived): its way chosen and the fields filled, the form's line
 * cleared. A card asking for the first owner has a server without
 * users, and one in a step of a sign-in is not left, which may hold codes shown
 * once: the invitation is forgotten there. A step kept for another try after a
 * way back from a provider, or one being read, is dropped: it may be another
 * user's.
 */
export function invite(): void {
  const inv = takeInvited();
  if (!inv || !card.shown || card.owner || card.code) return;
  card.way = wayOf(inv);
  card.said = null;
  card.retry = null;
  invitations++;
  card.prefill = inv;
  askFocus("way");
}

/**
 * asksOwner says whether the card asks for the first owner after a read
 * of who is in (loadMe of login.js): an open server, which has a store
 * (AP FirstOwner, D6), where who is in says the owner can be created from
 * here, not kept open on purpose (auth.keep_open), and not skipped in
 * this load (D10).
 */
export function asksOwner(): boolean {
  const m = me.peek();
  return !skipped && firstOwnerOf(m) && !keptOpen(m);
}

/**
 * toSignIn turns the first owner's form into the sign-in, in the same
 * opening, where a request was refused for lack of a session or the
 * owner exists already: the server has users now. The password's way
 * chosen and its first field given the focus, the reason said; the
 * fields stay as the opening left them; the card's request that met the
 * refusal is over as far as the card goes, so its ways out are on again.
 * Not while the card's own creation of the owner has no session yet: a
 * refusal of another request then comes from the owner just made, and
 * the creation ends in its sign-in or turns the card itself. After a
 * start from a backup (restoring) its line says that the backup's users
 * sign in now. It reports whether it turned.
 */
export function toSignIn(): boolean {
  if (!card.owner) return false;
  if (card.creating) {
    missed = true; // turned where the creation ends without a session (creationEnded)
    return false;
  }
  bannerAgain(); // a refusal says the server has users: the warning's hiding is forgotten (D45)
  card.owner = false;
  card.working = false;
  card.way = "password";
  card.ownerStep = "form";
  card.ownerSaid = null;
  card.keepSaid = null;
  card.said = restored ? { text: t("newBox.signIn"), ok: true, state: true } : { text: t("setup.exists"), ok: false };
  restored = false;
  askFocus("way");
  return true;
}

/** backupAsk shows the start from a backup in the form's place (AP ServerBackup, Block 11). */
export function backupAsk(): void {
  card.ownerStep = "backup";
  askFocus("backup");
}

/** backupBack shows the first owner's form again, the focus on the button that asked. */
export function backupBack(): void {
  card.ownerStep = "form";
  askFocus("backupButton");
}

/** restoring marks a start from a backup sent (on), or refused before the server changed (off), for the line of the turn to the sign-in that follows (toSignIn). */
export function restoring(on: boolean): void {
  restored = on;
}

/** keepAsk shows the confirmation that keeps the server open in the form's place, its line cleared (AP FirstOwner, D4). */
export function keepAsk(): void {
  card.ownerStep = "keep";
  card.keepSaid = null;
  askFocus("keep");
}

/** keepBack shows the first owner's form again, what was typed in both kept, the focus on the button that asked. */
export function keepBack(): void {
  card.ownerStep = "form";
  card.keepSaid = null;
  askFocus("keepButton");
}

/**
 * sameAddress says whether an address entered is this page's own (AP
 * FirstOwner, D13, D28): parsed as a URL, trimmed, its origin the page's
 * (scheme, host and port as the browser has them, so letters' case, a
 * default port typed and another spelling of the same host do not
 * matter), its path "/" or the page's own base with or without the slash
 * at its end, and no user, password, query or fragment. An address
 * without a scheme is none.
 */
export function sameAddress(input: string): boolean {
  const v = input.trim();
  if (!v) return false;
  let u: URL;
  try {
    u = new URL(v);
  } catch {
    return false;
  }
  if (u.origin !== location.origin || u.username || u.password || u.search || u.hash || v.includes("?") || v.includes("#")) return false;
  const base = new URL(pageBase()).pathname;
  return u.pathname === "/" || u.pathname === base || u.pathname + "/" === base;
}

/** missed is a refusal not turned while the card's creation ran, turned where the creation ends without a session. */
let missed = false;

/**
 * creationEnded takes the end of the card's creation of the owner: with
 * its session in, a refusal meanwhile is answered by that session's
 * requests sent again; without, a refusal meanwhile said the server has
 * users, and the card turns to the sign-in now.
 */
export function creationEnded(session: boolean): void {
  card.creating = false;
  const turn = missed && !session;
  missed = false;
  if (turn) askLogin();
}

/**
 * skip takes Skip for now: the card closes, as a dismissal, and asks no
 * more in this load (AP FirstOwner, D10). On the user's own opening it is
 * "Back to the page", and Escape too (leaves, AP LooseEnds, D3).
 */
export function skip(): void {
  if (!card.byUser) skipped = true; // "Back to the page" on the user's own opening marks nothing (D36)
  const back = asker;
  asker = null;
  if (asking) asking.dismiss();
  // the page shown again in this turn, dismiss having taken the class signed-out away: the control that asked, which
  // was in the page all along, takes the focus in the handler of the user's action, a click or Escape (a drawing that
  // shows an element gives it in a layout effect)
  if (back && back.isConnected) back.focus();
}

/** hideBanner hides the open server's warning, kept in the browser's storage while the server has no owner (AP FirstOwner, D2); a storage that refuses keeps it hidden for this page. */
export function hideBanner(): void {
  card.bannerHidden = true;
  store(BANNER, "hidden");
}

/** bannerAgain forgets the warning's hiding once the server has users, so that a server open again shows it (AP FirstOwner, D2). */
export function bannerAgain(): void {
  if (!card.bannerHidden && readStored(BANNER) === null) return;
  card.bannerHidden = false;
  store(BANNER, null);
}

/** emptyDue is a success whose secret fields wait for the page's first reads after it (settled); an opening drops it, having emptied them already. */
let emptyDue = false;

/**
 * closed takes the card's closing, ok where it closed on a sign-in or a
 * new owner: a choice still waited for dropped, and a success marked, so
 * that the card's secret fields are emptied once the page's first reads
 * after it have settled (settled; AP LooseEnds, D13); a dismissal (Skip
 * for now, Back to the page, Escape, Keep it open, the app's Cancel)
 * marks nothing.
 */
export function closed(ok: boolean): void {
  dropChoice();
  dropCode();
  asking = null;
  asker = null;
  card.shown = false;
  if (ok) emptyDue = true;
}

/**
 * settled takes the end of the page's first reads after a sign-in or a
 * new owner, of who is in and of the user's settings, answered or failed
 * (login.js afterLogin and loadMeAndPreferences): a success marked at the
 * card's closing is counted, and the card's secret fields are emptied in
 * the drawing that follows (AP LooseEnds, D13, D41-A). Not at the close
 * itself: a password manager, and the app's autofill, take a sign-in for
 * done at the first request that completes after its form is hidden, and
 * may read the fields then. Without a success marked, or where the card
 * was opened again meanwhile, whose opening emptied them already and in
 * which the user may be typing, it does nothing. Its one limit: one mark
 * stands for every success, so a second sign-in that closes the card
 * before the first one's reads have settled has its fields emptied at the
 * first one's settle, before a read of its own; rare (two sign-ins within
 * one read of who is in), nothing typed is lost since the card is closed,
 * and accepted.
 */
export function settled(): void {
  if (!emptyDue) return;
  emptyDue = false;
  card.succeeded++;
}

/** ask is the sign-in the card answers now, taken at a submit's start; null while none is open. */
export function ask(): SignInAsk | null {
  return asking;
}

/** An opening of the card as a way's submit took it: the sign-in it answers, null for none; still, whether an answer after an await may act on it; take, the opening taken by the way that sets its token now. */
export interface Opening {
  a: SignInAsk | null;
  still: () => boolean;
  take: () => void;
}

/** taken is the opening a way has set its token in, which no other way's answer acts on any more; null for none. */
let taken: SignInAsk | null = null;

/**
 * opening takes the card's opening and the session's number at a way's
 * submit, its button's press for a provider; still says whether an answer
 * that comes after an await may still act on them: the same session, the
 * same opening still the card's, open, and not taken by a way that has
 * set its token in it, whose sign-in goes on to close it (take, called
 * in the turn still answered true). An answer after another way signed
 * in, after the card was closed or opened anew, or after a sign-out
 * writes no line, asks for no focus and sets no token (AP LooseEnds,
 * D44).
 */
export function opening(): Opening {
  const a = asking;
  const n = session();
  return {
    a,
    still: () => stillSession(n) && !!a && asking === a && !a.closed && taken !== a,
    take: () => {
      taken = a;
    },
  };
}

/** chooseWay shows a way's form and asks for the focus in its first field. */
export function chooseWay(way: Way): void {
  card.way = way;
  askFocus("way");
}

/** askKeep says that the login by fingerprint was not kept (text), hides the form and the ways, and resolves with the choice: true Try again, false Sign in without it, null dropped. */
export function askKeep(text: string): Promise<boolean | null> {
  card.keepFailed = { text, ok: false };
  card.waysOff = true;
  askFocus("retry");
  return new Promise((resolve) => {
    choose = resolve;
  });
}

/** keepChosen takes the choice of the box that says the login was not kept. */
export function keepChosen(again: boolean): void {
  const c = choose;
  choose = null;
  card.keepFailed = null;
  if (c) c(again);
}

/** keepEnded shows the form and the ways again once the login by fingerprint is kept or left. */
export function keepEnded(): void {
  card.keepFailed = null;
  card.waysOff = false;
}

/** forgetCard forgets at a sign-out what the card holds of the last opening: a choice waited for, the lines, and the start from a backup's key, target and secret (forgot, FromBackup.tsx; MassimoParts.signedOut). */
export function forgetCard(): void {
  dropChoice();
  dropCode();
  card.said = null;
  card.keySaid = null;
  card.ownerSaid = null;
  card.keepSaid = null;
  card.providersSaid = null;
  card.retry = null;
  card.forgot++;
}
