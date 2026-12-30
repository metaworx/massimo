// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/notify/index.tsx
 *
 * 👤 → Notifications as a part (AP UiParts, Block 13), drawn once into
 * its card's body, #notify-sec, as parts.js loads, and updated in place;
 * read each time the personal page is shown, the line emptied first, as
 * notify.js did. The plain code calls MassimoParts.notify: app.js
 * render at a change of language, login.js holdPushes and resumePushes
 * takeSave and save around a sign-in, markOf ruleChanges as a sign-in
 * holds a save or the page is left with one held, loadPreferences
 * canKeep, rulesOf and keepRules at the same user's next sign-in, and
 * logout sendNow before the session ends, and login.js renew once who
 * is in is read. The toast of a notification and the
 * service worker's language stay plain in notify.js.
 */

import { mounter, register } from "../shared/region";
import { NotifyCard } from "./Notify";
import { canKeep, dropAnothers, dropSave, keepRules, loadNotify, renew, ruleChanges, rulesWhose, saveRules, sendNow, takeSave, unmark } from "./send";
import { forgetNotify, notify, rulesOf, say } from "./store";
import { onView } from "../shared/pages";

const mount = mounter("notify-sec", () => <NotifyCard />);
mount();

/** The functions the plain code calls, MassimoParts.notify. */
const parts = register("notify", {
  /** render draws the card again (app.js, at a change of language). */
  render(): void {
    notify.ver++;
  },
  /** save sends the rules a second from now (login.js resumePushes). */
  save(): void {
    saveRules();
  },
  /** takeSave ends a save that waits and says whether one did (login.js holdPushes). */
  takeSave,
  /** rulesWhose says whose the rules are (login.js forgetSession). */
  rulesWhose,
  /** dropAnothers drops another user's rules once who is in is taken (login.js sendWaiting). */
  dropAnothers,
  /** sendNow sends a save that waits at once, under the user's token (login.js logout, D205). */
  sendNow,
  /** unmark takes the waiting marks, the sign-in holding the save (login.js unmarkHeld). */
  unmark,
  /** ruleChanges are the rules changed against those that hold, each with the rule it replaced and its time (login.js markOf). */
  ruleChanges,
  /** canKeep says whether the user has notifications, whose held changes a sign-in may send (login.js loadPreferences). */
  canKeep,
  /** rulesOf reads a notify preference over the defaults, as the server does (login.js loadPreferences). */
  rulesOf,
  /** keepRules takes the server's rules with the held changes judged to go over them, and sends them (login.js loadPreferences). */
  keepRules,
  /** renew subscribes this browser again where the server's push key is new (login.js, once who is in is read). */
  renew,
});

/** MassimoParts.notify, as index.ts declares it. */
export type NotifyPart = typeof parts;

/** signedOut forgets what the card kept of the user who was signed in (MassimoParts.signedOut, index.ts); a save can no longer wait then (send.ts dropSave). */
export function signedOut(): void {
  dropSave();
  forgetNotify();
}

// the personal page shown again starts with an empty line, then reads the rules
onView("me", () => {
  say("", "");
  loadNotify();
});
