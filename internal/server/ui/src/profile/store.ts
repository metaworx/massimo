// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/profile/store.ts
 *
 * What My profile is drawn from: the signed-in user as the last read
 * that went through gave it (GET /api/v1/me/profile, each time the
 * personal page is shown and after each change made here), the enabled
 * sign-in providers for its Link buttons, the counter at which its
 * sessions, keys and identities are read again, a link come back from a
 * provider shown before it is stored, Change password open, the second
 * factor's fold open and its setup asked for, New API key's fold open, the key
 * the page's address marks, and the outcomes its two message lines show.
 * A password typed, a key just made, a second factor's secret and its
 * recovery codes are never here: they are a part's own state alone.
 */

import type { LoginProvider, PendingLink, User } from "../api";
import type { Outcome } from "../shared/action";
import { focusForm } from "../shared/forms";
import { live } from "../shared/live";

/** A link of the own account come back from a provider, before it is stored: its code and what the provider said (GET …/identities/link/pending/{code}). */
export interface Confirm {
  code: string;
  p: PendingLink;
}

/**
 * The signed-in user as My profile last read it, null before the page
 * was shown; the enabled providers; reads, counted at every read of it,
 * at which the sessions, keys and identities are read again; the link
 * shown to confirm; Change password open; E-mail address open (AP Mail
 * v1.0, Block 6); the second factor's fold open;
 * New API key's fold open (AP Dropdowns v1.3, Block 9); its setup asked for
 * by the page's address (askFactor); the id of the API key whose
 * row is marked, null for none (markKey).
 */
export const profile = live({
  user: null as User | null,
  providers: [] as LoginProvider[],
  reads: 0,
  confirm: null as Confirm | null,
  passwordOpen: false,
  emailOpen: false,
  factorOpen: false,
  keyOpen: false,
  factorAsked: false,
  marked: null as number | null,
});

/** The outcomes of My profile's message line (#profile-msg) and of the password's (#me-password-msg). */
export const said = live({ profile: null as Outcome | null, password: null as Outcome | null });

/** The key of the display name's form (shared/forms.ts), and of the own password's; the card's pill shows those under "profile". */
export const NAME_FORM = "profile:name";
export const PASSWORD_FORM = "profile:password";
/** The key of the own e-mail address's form. */
export const EMAIL_FORM = "profile:email";
/** The key all change forms of one's own keys are under. */
export const KEY_FORMS = "profile:key";

/**
 * forgetProfile forgets what My profile kept of the user who was signed
 * in (MassimoParts.signedOut): the user read, the providers, the link
 * shown, the folds open and the messages.
 */
export function forgetProfile(): void {
  profile.user = null;
  profile.providers = [];
  profile.confirm = null;
  profile.passwordOpen = false;
  profile.emailOpen = false;
  profile.factorOpen = false;
  profile.keyOpen = false;
  profile.factorAsked = false;
  said.profile = said.password = null;
}

/** askPassword opens Change password (or Set a password) and asks for the focus in its form once it is shown, as the card's address #profile?password asks (index.tsx). */
export function askPassword(): void {
  profile.passwordOpen = true;
  focusForm(PASSWORD_FORM);
}

/** askEmail opens E-mail address, as the card's address #profile?email asks (index.tsx): where a link confirmed leads, and a restored address that waits. */
export function askEmail(): void {
  profile.emailOpen = true;
}

/** askFactor opens the second factor's fold and asks it to start turning the factor on once it has read that it is off, as the address #profile?factor asks (index.tsx; Factor.tsx). */
export function askFactor(): void {
  profile.factorOpen = true;
  profile.factorAsked = true;
}

/** Whether My profile's keys were drawn since the mark was set (markKey): its row was brought into view then, and the next page shown takes the mark away. */
let markDrawn = false;

/**
 * markKey sets the API key My profile marks, by its id, as the page's
 * address names it (#profile?key=<id>, read by the pages' store,
 * index.tsx), or none with null: its row is tinted
 * (shared/tokens.tsx) and brought into view the first time the keys are
 * drawn after it (firstDrawn), and stays tinted as they are drawn again
 * after a change there, until another page is shown, or this one anew
 * (pageShown), the address no longer naming the key. An id of no API key
 * of the user's marks nothing.
 */
export function markKey(id: number | null): void {
  profile.marked = id;
  markDrawn = false;
}

/** firstDrawn reports whether My profile's keys are drawn for the first time since the mark was set, and counts this drawing. */
export function firstDrawn(): boolean {
  const first = !markDrawn;
  markDrawn = true;
  return first;
}

/** pageShown takes the mark away once the keys were drawn with it: a page shown after that, My profile again among them, marks none (viewshown, index.tsx). */
export function pageShown(): void {
  if (markDrawn) markKey(null);
}
