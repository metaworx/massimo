// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/store.ts
 *
 * What the rooms' parts are drawn from beside the Cubes' rooms,
 * which stay the page's plain objects until the data become signals (AP
 * UiParts, Block 15): the load counter of every tile, a counter per room,
 * which a state event of one of its devices raises; what
 * a tile keeps (roomUI) is live state, made here for rooms.js, and so is
 * what a card's panel keeps; the keys a room's forms are kept by
 * (shared/forms.ts), and the opening of a room's form asked for from
 * anywhere: a virtual thermostat's settings, a tab of its configuration.
 */

import { roomFormKey } from "../model/cube";
import type { Outcome } from "../shared/action";
import { focusForm } from "../shared/forms";
import { effect } from "@preact/signals";
import { clockTick, windowNow } from "../shared/clock";
import { live, liveMap } from "../shared/live";
import { windowState } from "../model/device";
import { isShown, showView } from "../shared/pages";
import { setCardOpen } from "./cards";


/** newUI is what a room's tile keeps, live (rooms.js roomUI). */
export function newUI(): RoomUI {
  return live<RoomUI>({ open: false, pending: null, timer: null, vacation: false, confirm: false, config: false, sending: null, result: null,
    awaiting: null, awaitTimer: null, at: null, room: null });
}

/**
 * What a card's panel for its whole Cube keeps while it is open: open, the mode
 * chosen, the duration (permanently, until a date, or until the next switch
 * point), the temperature and the end, whether the user changed either
 * (tempTyped since the panel opened, untilTyped while the end typed is
 * still to come at an open), so that a choice gives its defaults to the
 * others alone, whether Send refused the end as passed (untilRefused, until
 * it is changed), the rooms unticked (a room is ticked until it is
 * unticked; by its Cube and its number, roomKey), and the result of the
 * last Send.
 */
const newHouse = () => ({
  open: false,
  mode: "auto",
  duration: "permanent" as "permanent" | "until" | "switch",
  temp: "20",
  until: "",
  tempTyped: false,
  untilTyped: false,
  untilRefused: false,
  changed: false, // something chosen in the panel since it opened, not sent yet: a click outside leaves it open
  ticks: {} as Record<string, boolean>,
  result: null as Outcome | null,
  sending: false, // a Send under way
});

/** What a Cube's House panel holds. */
export type House = ReturnType<typeof newHouse>;

const houses = liveMap(newHouse);

/** houseOf is the House panel of the Cube, made as it is first asked for. */
export function houseOf(cube: string): House {
  return houses.of(cube);
}

/**
 * vwtFormKey is the key the settings of a room's virtual wall thermostat
 * are kept by (useForm), under the room's of its Cube (roomFormKey): one
 * virtual thermostat per room, whatever its radio address.
 */
export function vwtFormKey(serial: string, id: number): string {
  return roomFormKey(serial, id) + ":vwt";
}

/**
 * cfgFormKey is the key a form of a room's configuration is kept by
 * (useForm), under the room's (roomFormKey) beside the virtual
 * thermostat's: "<room>:cfg:<form>", form a tab's (room, temps, program,
 * copy), the radiator settings' (valves) or a device's ("device:<radio
 * address>"); without a form, the beginning of them all.
 */
export function cfgFormKey(serial: string, id: number, form?: string): string {
  return roomFormKey(serial, id) + ":cfg" + (form === undefined ? "" : ":" + form);
}

/**
 * A room's form asked to be opened (openRoom), by its Cube and its room,
 * with what opens it, until that Cube's rooms have loaded (takeOpening).
 */
let opening: { serial: string; id: number; then: (room: PageRoom) => void } | null = null;

/**
 * openRoom shows a form of a room from any page: its Cube chosen where
 * another is, its card opened, Home shown, then, once that Cube's rooms are there,
 * then(room) opens it.
 */
export function openRoom(serial: string, id: number, then: (room: PageRoom) => void): void {
  opening = { serial, id, then };
  if (state.serial !== serial) selectCube(serial);
  setCardOpen(serial, true);
  if (!isShown("tiles")) showView("tiles");
  takeOpening();
}

/**
 * openSettings shows the settings of a room's virtual wall thermostat and
 * puts the focus into them, from any page (openRoom): the room's device
 * list opened as its info button opens it (toggleDevices) and the focus
 * put into the form (focusForm), which brings the row into view.
 */
export function openSettings(serial: string, id: number): void {
  openRoom(serial, id, (room) => {
    if (!roomUI(room).open) toggleDevices(room, null);
    focusForm(vwtFormKey(serial, id));
  });
}

/**
 * takeOpening carries out the opening asked for where the rooms loaded are
 * its Cube's (openRoom), at once or after the load (loaded); a request
 * for a Cube no longer chosen is dropped, and so is one for a room gone.
 */
export function takeOpening(): void {
  const o = opening;
  if (!o) return;
  if (state.serial !== o.serial) {
    opening = null;
    return;
  }
  if (!cubeLoaded(o.serial) || state.data[o.serial]?.old) return; // its rooms not read yet
  opening = null;
  const room = roomOfCube(o.serial, o.id);
  if (room) o.then(room);
}

/** The timer of the next change of an open window's state by the clock alone. */
let windowTimer: ReturnType<typeof setTimeout> | null = null;

/**
 * planWindows raises windowNow when an open window's state changes by the
 * clock alone (windowState), so that what shows it is drawn again then;
 * an effect, run again at every write of the rooms or of a room's
 * devices.
 */
function planWindows(): void {
  if (windowTimer) clearTimeout(windowTimer);
  windowTimer = null;
  const now = Date.now();
  let next = Infinity;
  for (const r of state.cubes.flatMap((c) => roomsOfCube(c.serial))) {
    for (const d of r.devices) {
      if (!d.window || windowState(d) === "") continue;
      for (const at of [Date.parse(d.window.warn_at), Date.parse(d.window.alert_at)]) {
        if (at > now && at < next) next = at;
      }
    }
  }
  if (next === Infinity) return;
  windowTimer = setTimeout(() => {
    windowTimer = null;
    clockTick("window"); // windowNow raised, where no UI test holds it
  }, Math.min(next - now + 250, 2 ** 31 - 1));
}
effect(() => {
  void windowNow.value; // the next time planned anew once one has come
  planWindows();
});
