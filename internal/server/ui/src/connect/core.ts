// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/core.ts
 *
 * The server on the phone on the apps' connect page (AP MobileApp v2.0, Block 7; on this structure of AP AppPages v2.1, Block 23):
 * what the card is drawn from (card), the status the app last gave, the value a call is saving, and the card's calls (the mode, the
 * two switches, the add-on's download and setup, the server's first owner, a forgotten password, and the way to its page). The
 * card is a part, corecard.tsx; the two dialogs are parts of coredialogs.tsx.
 */

import { signal } from "@preact/signals";
import { addServer } from "./add";
import { probed } from "./login";
import { openServer } from "./open";
import { $, conn, say } from "./state";
import type { CoreCalls, CoreStatus } from "./types";

// CORE_MODES are the modes the core runs in, the app's `mode` (docs/app.md,
// "The server on the phone's status"): off, the app a client only; foreground,
// while the app is open; permanent, always, in the background.
export const CORE_MODES = ["off", "foreground", "permanent"];

/** coreModeOf is the mode a status names, off for a status without one. */
export function coreModeOf(s: CoreStatus | null | undefined): string {
  return s && s.mode && CORE_MODES.includes(s.mode) ? s.mode : "off";
}

/** What the card is drawn from; the card follows each (AP AppPages v2.2, Block 35). */
export const card = {
  /** The status the app last gave (core.status(), a call's answer, the event core), null before it did or where it did not. */
  status: signal<CoreStatus | null>(null),
  /** Why the app did not give it, where its status could not be read. */
  failed: signal(""),
  /** The one value of the card a call is saving, shown meanwhile. */
  own: signal<{ mode?: string; boot?: boolean; lan?: boolean }>({}),
  /** A change of the card is being sent (coreSet). */
  sending: signal(false),
  /** Counts the redraws asked for, so that a control the user changed where nothing else did is set back. */
  draws: signal(0),
};

// counts the statuses the card was drawn from, so that a reading that was overtaken is dropped (readCore)
let seq = 0;
// "always" is being asked about, or a dialog is open (onCoreMode, forgotPassword)
let asking = false;

/** coreCalls is the server on the phone's calls where the app has it, else null. */
export function coreCalls(): CoreCalls | null {
  const core = conn.bridge && conn.bridge.core;
  return core && typeof core.status === "function" ? core : null;
}

/**
 * showCore takes a status the app gave (a call's answer, a `core` event) and the card draws it. st null is a status the app did
 * not give (why: the words), which leaves the card's controls off, since the app's state is not known.
 */
export function showCore(st: CoreStatus | null | undefined, why = "") {
  const got = st && typeof st === "object" ? st : null;
  card.status.value = got;
  card.failed.value = got ? "" : why;
  seq++;
}

// redraw draws the card again from what it holds, so that a control the user changed shows what stands.
function redraw() {
  card.draws.value = card.draws.peek() + 1;
}

// coreSet sends one change of the card to the app, `field` the mode, boot or
// lan, and draws the status it answers; the control shows the value chosen
// until then, and a change of the card while one is sent is drawn back,
// as a setting saved at once does. The answer is drawn only if no event and
// no reading drew the card since the call was made (seq, as readCore
// holds): the app takes the answer's status when the call runs and posts it
// later, while its own events are posted as the core moves, so an answer
// that left the app before such an event can arrive after it, and the older
// state would stand over the newer; the card then shows the newer one. A call
// that fails says so in a message, the app's words, and the card shows the
// state as it was. It resolves whether the app took it.
export async function coreSet(field: "mode" | "boot" | "lan", value: string | boolean): Promise<boolean> {
  const core = coreCalls();
  if (!core || card.sending.peek()) {
    redraw();
    return false;
  }
  const at = seq;
  card.sending.value = true;
  card.own.value = { [field]: value };
  let ok = false;
  try {
    let st: CoreStatus;
    if (field === "mode") st = await core.setMode(value as string);
    else if (field === "boot") st = await core.setBoot(value as boolean);
    else st = await core.setLan(value as boolean);
    ok = true;
    card.sending.value = false;
    card.own.value = {};
    if (at === seq) showCore(st && typeof st === "object" ? st : card.status.peek());
  } catch (e: any) {
    card.sending.value = false;
    card.own.value = {};
    say(t("connect.coreFailed", { error: e.message }), { kind: "error" });
  }
  return ok;
}

// makeOwner opens the dialog that makes the phone's server's first owner
// (MassimoParts.phoneOwner, coredialogs.tsx; D205-C), the mode chosen
// shown meanwhile, and reads the status again; it resolves whether one was
// made.
async function makeOwner(mode: string): Promise<boolean> {
  const core = coreCalls();
  if (!core) return false;
  asking = true;
  if (mode) card.own.value = { mode };
  redraw();
  let made = false;
  try {
    made = await window.MassimoParts.phoneOwner($("phone-ask"), core);
  } finally {
    asking = false;
    card.own.value = {};
    redraw();
    await readCore(false);
  }
  return made;
}

/**
 * onCoreMode takes a mode chosen with the radio input: the one already held changes nothing, a mode that runs the server needs
 * its owner first (makeOwner), "always" then asks, in the shared floating box, and calls setMode only at Yes (a notification
 * stays, Android is asked for what the mode needs, the Cube accepts one client); another mode is sent at once. Cancel, Escape
 * and a click outside leave the mode as it was.
 */
export async function onCoreMode(input: HTMLInputElement) {
  const mode = input.value;
  if (card.sending.peek() || asking || mode === coreModeOf(card.status.peek())) {
    redraw();
    return;
  }
  if (mode !== "off" && !(card.status.peek()?.owner === true) && !(await makeOwner(mode))) {
    focusCoreMode(input);
    return;
  }
  if (mode !== "permanent") {
    coreSet("mode", mode);
    return;
  }
  asking = true;
  card.own.value = { mode };
  redraw();
  window.MassimoParts.confirm(input, {
    text: t("connect.coreAlwaysQuestion"),
    yes: t("connect.coreAlwaysYes"),
    onYes: async () => {
      asking = false;
      await coreSet("mode", mode);
    },
    onNo: () => {
      asking = false;
      card.own.value = {};
      redraw();
      focusCoreMode(input);
    },
  });
}

// focusCoreMode puts the focus on the mode that stands after a choice that was
// not taken, unless the user has gone elsewhere (a click on another control).
function focusCoreMode(from: Element | null) {
  const at = document.activeElement;
  const r = document.getElementById("core-mode-" + coreModeOf(card.status.peek()));
  if (r && (!at || at === document.body || at === from)) r.focus();
}

/** makeOwnerAsked opens the owner's dialog at Create the owner; the line goes with the owner made, so the focus goes to the mode that stands. */
export async function makeOwnerAsked() {
  if (asking) return;
  if (await makeOwner("")) focusCoreMode(null);
}

/** forgotPassword opens the dialog that sets a password of the phone's server again (MassimoParts.phonePassword, coredialogs.tsx; D206-C) and says whose it set. */
export async function forgotPassword() {
  const core = coreCalls();
  if (!core || asking) return;
  asking = true;
  let name: string | null = null;
  try {
    name = await window.MassimoParts.phonePassword($("phone-ask"), core);
  } finally {
    asking = false;
  }
  if (name) say(t("connect.phonePasswordDone", { name }));
  await readCore(false);
}

/**
 * coreOpenOnPhone runs a call of the card that opens something of the phone's and answers nothing, the status changing by
 * events: "install", the add-on's download page, or "setup", Massimo Server's setup. A call that fails says so in a message,
 * in the app's words.
 */
export async function coreOpenOnPhone(name: "install" | "setup") {
  const core = coreCalls();
  if (!core) return;
  try {
    await core[name]();
  } catch (e: any) {
    say(t("connect.coreFailed", { error: e.message }), { kind: "error" });
  }
}

/**
 * openCore opens the phone's own server in the app: the saved server whose address is the one the core gave, else the server
 * added at it first, as the Add card adds an address typed, named "This phone", with no question about its plain HTTP at the
 * loopback (addServer's own); then opened as a tap in the list opens it. Nothing here the list's own path does not do.
 */
export async function openCore() {
  const url = card.status.peek()?.url;
  if (!url) return;
  let s = conn.servers.find((x) => x.lan === url || x.remote === url);
  if (!s) {
    if (!(await addServer([url], { name: t("connect.coreName"), own: true }))) return;
    s = conn.servers.find((x) => x.lan === url || x.remote === url);
  }
  if (!s) return;
  await probed(s.id);
  await openServer(s.id);
}

// readCore reads the server on the phone's status and draws it, unless the
// card was drawn from a newer one meanwhile (a call's answer, an event): that
// one stands. A read that fails is said in the card where it is the first,
// and else leaves the card as it is, the next event or reading bringing it up
// to date.
async function readCore(first: boolean) {
  const core = coreCalls();
  if (!core) return;
  const at = seq;
  try {
    const st = await core.status();
    if (at === seq) showCore(st);
  } catch (e: any) {
    if (first && at === seq) showCore(null, e.message);
  }
}

/**
 * initCore shows the card of the server on the phone where the app has `core` (it can run the add-on app that runs the server,
 * or has it), with its state as the app gives it, and keeps it to date: the event core, and a reading each time the page is
 * shown again, since the app stops the core while it is out of sight in the mode "while the app is open", and an event sent to
 * a page that is not shown may not reach it.
 */
export async function initCore() {
  if (!coreCalls()) return;
  $("core-card").classList.remove("hidden");
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "visible" && !card.sending.peek()) readCore(false);
  });
  showCore(null);
  await readCore(true);
}
