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
import { roomKey } from "./route";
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

/** forgetHouses forgets every view's House panel. */
export function forgetHouses(): void {
  houses.clear();
}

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
 * A room's form asked to be opened (openRoom), by its view (a Cube's
 * serial, or "apt:<uid>" for an apartment's) and its room's key (roomKey),
 * with what opens it, until that view's rooms have loaded (takeOpening).
 */
let opening: { view: string; key: string; then: (room: PageRoom) => void } | null = null;

/** dropOpening drops the request still waiting for the view, which is gone for who is in. */
export function dropOpening(view: string): void {
  if (opening?.view === view) opening = null;
}

/** viewNow names what the page shows the rooms of: "apt:<uid>" where an apartment is chosen, else the Cube's serial. */
function viewNow(): string {
  return state.apt ? "apt:" + state.apt.uid : state.serial || "";
}

/**
 * openRoom shows a form of a room from any page: its Cube's card or its
 * apartment shown, the Cube seen from now on and its card opened, Home shown,
 * then, once that view's rooms are there, then(room) opens it. What leaving a
 * view drops of an earlier request is dropped before this one is noted.
 */
export function openRoom(view: string, key: string, then: (room: PageRoom) => void): void {
  const apartment = view.startsWith("apt:");
  if (apartment) {
    if (viewNow() !== view) selectApartment(view.slice(4), ""); // its name from the choice's list (app.js), never the apartment shown now's
  } else showCubes();
  opening = { view, key, then };
  if (!apartment) {
    seeCube(view);
    setCardOpen(view, true);
  }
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
  openRoom(serial, serial + ":" + id, (room) => {
    if (!roomUI(room).open) toggleDevices(room, null);
    focusForm(vwtFormKey(serial, id));
  });
}

/**
 * takeOpening carries out the opening asked for where the rooms loaded are
 * its Cube's (openRoom), at once or after the load (loaded); a request
 * for a Cube another was seen after is dropped, and so is one for a room gone.
 */
export function takeOpening(): void {
  const o = opening;
  if (!o) return;
  if (viewNow() !== o.view) {
    opening = null; // a view no longer shown (a Cube's another was seen after, or once an apartment is)
    return;
  }
  if (!cubeLoaded(o.view) || state.data[o.view]?.old) return; // its rooms not read yet
  opening = null;
  const room = roomOf(o.view, o.key);
  if (room) o.then(room);
}

/** roomOf is the room of the view (a Cube's serial, or "apt:<uid>") with the key (roomKey) as the page has it now, undefined once it is gone. */
export function roomOf(view: string, key: string): PageRoom | undefined {
  return roomsOfCube(view).find((r) => roomKey(r) === key);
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
  const views = state.cubes.map((c) => c.serial).concat(state.apt ? "apt:" + state.apt.uid : []);
  for (const r of views.flatMap(roomsOfCube)) {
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
