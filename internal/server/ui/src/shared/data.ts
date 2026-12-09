// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/data.ts
 *
 * The page's data as signals (AP UiParts, Block 15, D123-A): app.js'
 * state and theme.js' themeState stay the plain objects the plain
 * scripts read and write, and their fields become signals underneath as
 * parts.js loads, before init runs. A plain write is an assignment, as
 * before, and a part that reads a field in its drawing is drawn again
 * when it is written: one place writes each collection, and nothing tells
 * a part besides. A collection is written whole, never in place
 * (TestStateWrittenWhole); the settings are a live object, a signal per
 * setting, written by key. This file is imported first by index.ts.
 */

import { signal } from "@preact/signals";
import { live } from "./live";
import { me } from "./me";

/** adopt makes the fields of obj named signals underneath, each starting from its plain value. */
function adopt<T extends object>(obj: T, keys: (keyof T)[]): void {
  for (const k of keys) {
    const s = signal(obj[k]);
    Object.defineProperty(obj, k, { enumerable: true, configurable: true, get: () => s.value, set: (v) => { s.value = v; } });
  }
}

// The settings in effect, a signal per setting: app.js writes them by key
// (loadSettings, setSetting); the field holds that one live object, and
// the overrides kept for this device alone beside it (storeDeviceOverrides).
state.settings = live({ ...state.settings });
adopt(state, ["device"]);
// Who is in: state.me is shared/me.ts' signal me underneath, so that
// applyCaps' write and a sign-out's clearing are the parts' at once.
me.value = state.me;
Object.defineProperty(state, "me", { enumerable: true, configurable: true, get: () => me.value, set: (v) => { me.value = v; } });
// The Cubes the server serves and those found on the network, the Cube
// chosen, each Cube's daylight-saving rules, and the server's state: the
// loads of app.js and the stream write them (loadCubes, selectCube,
// addFound, loadTimeZone, serverReached, checkVersion).
adopt(state, ["cubes", "found", "serial", "tz", "serverDown", "cannotSign", "newVersion"]);
// The chosen Cube's rooms, each a live item, a signal per field: a state
// event writes a room's devices (updateDevice), so that its tile alone is
// drawn again, and a load writes the list whole (loadRooms), each room
// made live as it comes; the devices in no room, written whole; and whose
// rooms they are.
const madeLive = new WeakSet<object>();
const liveRoom = (r: PageRoom): PageRoom => {
  if (madeLive.has(r)) return r;
  const l = live<PageRoom>({ ...r, vwt: r.vwt ?? null, stale: r.stale }); // every field a state event writes
  madeLive.add(l);
  return l;
};
const rooms = signal<PageRoom[]>(state.rooms.map(liveRoom));
Object.defineProperty(state, "rooms", { enumerable: true, configurable: true, get: () => rooms.value, set: (v: PageRoom[]) => { rooms.value = v.map(liveRoom); } });
adopt(state, ["unlisted", "roomsOf"]);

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

// The user's colour schemes, the editor's draft and the scheme it started
// from (theme.js themeState), each written whole.
adopt(themeState, ["custom", "draft", "base"]);
