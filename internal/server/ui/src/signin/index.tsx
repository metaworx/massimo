// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/index.tsx
 *
 * The sign-in as parts (AP UiParts, Block 14): the card into the
 * skeleton's #login-dialog, with the first owner's form in it on a server
 * without users (AP FirstOwner), the notice of a reset of the person's
 * second factor into #factor-reset-slot (AP SecondFactor), the notice of
 * the failed sign-ins on the
 * person's own name into #failed-sign-ins-slot (AP FailedSignIns), that
 * of a second factor still to set up into #factor-missing-slot (AP
 * SecondFactor), the
 * notice of the changes a sign-in did not save into #kept-changes-slot
 * (AP SteadyTests v2.5, Block 18), and the open server's warning into
 * #open-banner-slot, and the maintenance mode's card and banner
 * (Maintenance.tsx), each drawn once as
 * parts.js loads, before any sign-in is asked for, and from then on by
 * their signals: who is in (shared/me.ts, state.me underneath, which
 * login.js applyCaps writes at every read of it), and what askLogin and
 * the plain code hand over through MassimoParts.signIn.
 */

import { effect, untracked } from "@preact/signals";
import type { LoginProvider } from "../api";
import { minuteNow } from "../shared/clock";
import { me } from "../shared/me";
import { register, mounter } from "../shared/region";
import { dialogs } from "../shared/affected";
import { readApp } from "../shared/app";
import { Banner } from "./Banner";
import { Card } from "./Card";
import { FactorMissing } from "./FactorMissing";
import { FactorReset } from "./FactorReset";
import { MaintenanceBanner, MaintenanceCard, maint as maintShown, type Maint } from "./Maintenance";
import { forgetFailed, readHidden } from "./failed";
import { FailedSignIns } from "./FailedSignIns";
import { forgetKept, forgetKeptOrder, type KeptChange, tellKept } from "./kept";
import { KeptChanges } from "./KeptChanges";
import { mailLinkShown, openMailLink } from "./MailLink";
import { askChoose, keepCode } from "./Unlock";
import { asksOwner, card, closed, forgetCard, invite, open, providerBack, providerLost, providerReturned, providerStep, settled, toSignIn, type Way, type WayBack } from "./store";
import type { Step } from "../shared/second";

/** Dialog is what the sign-in's dialog holds: the maintenance card while the server's mode shuts the page, else the sign-in card. */
function Dialog() {
  return maintShown.value === "card" ? <MaintenanceCard /> : <Card />;
}

mounter("login-dialog", () => <Dialog />)();
mounter("maintenance-banner-slot", () => <MaintenanceBanner />)();
mounter("factor-reset-slot", () => <FactorReset />)();
mounter("failed-sign-ins-slot", () => <FailedSignIns />)();
mounter("factor-missing-slot", () => <FactorMissing />)();
mounter("kept-changes-slot", () => <KeptChanges />)();
mounter("open-banner-slot", () => <Banner />)();
Object.assign(dialogs, { choose: askChoose, keepCode });

// Where who is in lists failed sign-ins or resets of the second factor, up to
// which line the person hid the first and which of the second they dismissed
// is read at once, before any is drawn, and again at each minute of the page
// while it could not be read (failed.ts, which reads it once).
effect(() => {
  void minuteNow.value;
  if (me.value?.failed_sign_ins?.length || me.value?.factor_resets?.length) untracked(() => { readHidden(); });
});

/**
 * signedOut forgets what the card holds of the last opening, a choice it
 * waits for and its lines, what the notice of the failed sign-ins kept
 * of the user who was, and the notice of the changes not saved
 * (MassimoParts.signedOut, index.ts).
 */
export function signedOut(): void {
  forgetCard();
  forgetFailed();
  forgetKept();
}

/** The functions the plain code calls, MassimoParts.signIn. */
const signIn = register("signIn", {
  /** open takes askLogin's opening: the way chosen, or "owner" for the first owner's form, a provider's refusal to say ("" for none) and the sign-in it answers. */
  open(on: Way | "owner", said: string, ask: SignInAsk): void {
    open(on, said, ask);
    card.resetOffered = false;
    if (on !== "owner") {
      apiRequest("GET", "api/v1/password-reset", undefined, { auth: false }).then(
        (answer) => {
          card.resetOffered = !!(answer as { offered?: boolean } | undefined)?.offered;
        },
        () => {}, // the one-time code's way stays
      );
    }
  },
  /** maintenance shows the maintenance card, or the banner of a session the maintenance key opened (app.js). */
  maintenance(what: Maint): void {
    maintShown.value = what;
  },
  /** providerStep takes the step a provider's sign-in came back with, which the card just opened asks (login.js askLogin). */
  providerStep(step: Step): void {
    providerStep(step);
  },
  /** providerBack goes on after the way back from a provider at the password step, in the card just opened (login.js askLogin). */
  providerBack(back: WayBack): void {
    providerBack(back);
  },
  /** providerLost takes a way back that reached a page already running (boot.js). */
  providerLost(): void {
    providerLost();
  },
  /** providerReturned reads the step again, the page restored from the back-forward cache (login.js initLogin). */
  providerReturned(pending: string): void {
    providerReturned(pending);
  },
  /** invite takes an invitation opened while the card shows (login.js invitationArrived). */
  invite(): void {
    invite();
  },
  /** asksOwner says whether the card asks for the first owner, after a read of who is in (login.js loadMe). */
  asksOwner(): boolean {
    return asksOwner();
  },
  /** mailLink takes the token of a link mailed (the page's fragment #mail=, login.js showMailLink) and shows what it does. */
  mailLink(token: string): Promise<void> {
    return openMailLink(token);
  },
  /** mailLinkShown says whether the dialog of such a link is open: its token is held in memory only (header.js somethingOpen). */
  mailLinkShown(): boolean {
    return mailLinkShown();
  },
  /** toSignIn turns the first owner's form into the sign-in where a refusal says the server has users now (login.js askLogin); it reports whether it turned. */
  toSignIn(): boolean {
    return toSignIn();
  },
  /** closed takes the card's closing (askLogin's done), ok where it closed on a sign-in or a new owner. */
  closed(ok: boolean): void {
    closed(ok);
  },
  /** settled takes the end of the page's first reads after a sign-in or a new owner (login.js afterLogin, loadMeAndPreferences): the card's secret fields emptied where a success is due. */
  settled(): void {
    settled();
  },
  /** providers takes the enabled providers for their buttons (login.js renderLoginProviders); none in the app. */
  providers(list: LoginProvider[], removed: string): void {
    card.providers = list;
    card.removed = removed;
  },
  /** readApp asks the app for its status of the login by fingerprint (login.js askLogin, not awaited). */
  readApp(): Promise<void> {
    return readApp();
  },
  /** keptNotice tells, on the notice of the changes not saved, of those of who's that the sign-in did not send (login.js loadPreferences). */
  keptNotice(who: string, list: KeptChange[]): void {
    tellKept(who, list);
  },
  /** forgetKeptOrder takes the cards' order out of who's notice (login.js forgetOrder). */
  forgetKeptOrder,
  /** selfSigned takes whether the card asks to compare the certificate's fingerprint first (header.js renderTLS). */
  selfSigned(on: boolean): void {
    card.selfSigned = on;
  },
});

/** MassimoParts.signIn, as index.ts declares it. */
export type SignInPart = typeof signIn;
