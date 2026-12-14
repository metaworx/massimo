// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/clock.ts
 *
 * The page's clock as signals (AP AppPages, Block 2): the minute, which
 * an age shows how old its value is by, and an open window's next time,
 * each raised by a timer of the page's. Moved out of data.ts, which
 * writes the web page's state and is that page's alone, so that a part
 * of the apps' connect page (badge.tsx) can take the clock without it.
 * It touches no global of the web page.
 */

import { signal } from "@preact/signals";

/**
 * windowNow says that an open window's state changed by the clock alone
 * (windowState of model/device.ts reads it): rooms/store.ts raises it at
 * the next warning or alert time of a window that is open (clockTick).
 */
export const windowNow = signal(0);

/**
 * minuteNow is the page's minute, raised once a minute from parts.js'
 * load on: an age (Age of shared/badge.tsx) shows how old its value is
 * by it, and the log drops the lines its time range no longer holds
 * (log/); MassimoParts.minute raises it at once, for the UI tests.
 */
export const minuteNow = signal(0);

/** minuteTick raises the page's minute. */
export function minuteTick(): void {
  minuteNow.value++;
}

/**
 * The page's clock signals, which a timer of the page's raises by the
 * clock alone, at a moment no user's action chooses: the minute, a minute
 * after the last, and an open window's next warning or alert time.
 */
const CLOCK = { minute: minuteNow, window: windowNow };

/** A clock signal, by its name. */
export type ClockKind = keyof typeof CLOCK;

/** The clock signals a UI test holds, each with whether its timer's raise came due meanwhile. */
const clockHeld = new Map<ClockKind, boolean>();

/**
 * clockTick is a clock signal's raise by its timer: made at once, or,
 * while a UI test holds the signal (holdClock), noted, to be made at the
 * hold's end.
 */
export function clockTick(kind: ClockKind): void {
  if (clockHeld.has(kind)) clockHeld.set(kind, true);
  else CLOCK[kind].value++;
}

/**
 * holdClock holds the clock signals of kinds for a UI test that counts
 * what the page draws by itself (MassimoParts.clock, tools/ui-test
 * held_timers): their timers run, and a raise is noted, not made, until
 * releaseClock. False, holding nothing, where a hold is on already or a
 * kind is unknown.
 */
export function holdClock(kinds: ClockKind[]): boolean {
  if (clockHeld.size || !kinds.length || kinds.some((k) => !(k in CLOCK))) return false;
  for (const k of kinds) clockHeld.set(k, false);
  return true;
}

/**
 * releaseClock ends the hold: each raise that came due meanwhile is made
 * once, as its timer would have by then. False where nothing was held.
 */
export function releaseClock(): boolean {
  if (!clockHeld.size) return false;
  const due = [...clockHeld].filter(([, d]) => d).map(([k]) => k);
  clockHeld.clear();
  for (const k of due) CLOCK[k].value++;
  return true;
}

setInterval(() => clockTick("minute"), 60000);
