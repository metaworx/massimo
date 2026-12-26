// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/index.tsx
 *
 * The rooms as parts (AP UiParts, Block 7): the House tile's modes and its
 * panel in #house-slot, a tile per room of the chosen Cube in #rooms, with
 * its device list, and the devices without a room in #unlisted-devices,
 * each built once per room or device and updated in place. The plain code
 * calls MassimoParts.rooms (rooms.js renderRooms, showTileResult, roomUI
 * and closePanels, app.js loadRooms, header.js somethingOpen, login.js);
 * the tile's actions stay plain and set the tile's live state, which the
 * tile follows. A room's forms are forgotten once a load no longer gives
 * the room, or the virtual thermostat whose settings they hold, and the
 * settings asked to be opened from elsewhere are opened once their
 * Cube's rooms have loaded. A tile's configuration is a part of the tile
 * (Config.tsx); its repairs are the shared RepairBox, and the form that
 * puts a device into a room the shared PutForm.
 */

import { roomFormKey } from "../model/cube";
import { fader, type Outcome } from "../shared/action";
import { forgetForms } from "../shared/forms";
import { mounter, register } from "../shared/region";
import { closeHouse, dropHouse, House } from "./House";
import { Tile } from "./Tile";
import { Unlisted } from "./Unlisted";
import { useLook } from "../shared/look";
import { cfgFormKey, house, newUI, roomOf, takeOpening, vwtFormKey } from "./store";

/** Rooms is a tile per room, kept by its Cube and its id for as long as the room is there. */
function Rooms() {
  useLook();
  return <>{state.rooms.map((r) => <Tile key={(state.roomsOf || "") + ":" + r.id} room={r} />)}</>;
}

const mounts = [mounter("house-slot", () => <House />), mounter("rooms", () => <Rooms />), mounter("unlisted-devices", () => <Unlisted />)];

/** Per room of its Cube (roomKey), how its tile's result line is set, a success fading as an action runner's does (fader). */
const results = new Map<string, (res: Outcome | null) => void>();

/** resultOf sets the result line of the room's tile, by its Cube and its id (roomKey). */
function resultOf(key: string): (res: Outcome | null) => void {
  let set = results.get(key);
  if (!set) {
    set = fader((res) => {
      const ui = state.ui[key];
      if (ui) ui.result = res;
    }, RESULT_FADE_MS);
    results.set(key, set);
  }
  return set;
}

/** What a load of a Cube's rooms gave of a room: whether it had its virtual wall thermostat, and its devices by their radio addresses. */
interface Loaded {
  vwt: boolean;
  devices: Set<string>;
}

/** Per Cube, the rooms its last load gave, by id. */
const loaded = new Map<string, Map<number, Loaded>>();

/**
 * forgetGone forgets the forms of the rooms the last load of the Cube's
 * rooms no longer gives, the settings of a virtual thermostat it no
 * longer gives, and the form of a device in a room's configuration that
 * the room no longer has: deleted, hidden, moved or removed, by this page
 * or another client. It
 * runs at loaded alone, which loadRooms calls after a load that went
 * through, with the rooms of the Cube state.roomsOf names; a load that
 * fails throws before it. It forgets only where that Cube is connected
 * with its greeting (connected of the Cubes' list): a Cube the server has
 * not greeted since it started answers no rooms at all, and a draft is not
 * forgotten at a disconnect. A Cube no longer served takes its rooms'
 * forms with it (the Cubes' forgetGone); a sign-out takes every form.
 */
function forgetGone(): void {
  const serial = state.roomsOf;
  if (!serial || !state.cubes.find((c) => c.serial === serial)?.connected) return;
  const now = new Map(state.rooms.map((r): [number, Loaded] => [r.id, { vwt: !!r.vwt, devices: new Set(r.devices.map((d) => d.rf_address)) }]));
  for (const [id, was] of loaded.get(serial) || []) {
    const is = now.get(id);
    if (!is) {
      forgetForms(roomFormKey(serial, id));
      continue;
    }
    if (was.vwt && !is.vwt) forgetForms(vwtFormKey(serial, id));
    for (const rf of was.devices) if (!is.devices.has(rf)) forgetForms(cfgFormKey(serial, id, "device:" + rf));
  }
  loaded.set(serial, now);
}

/** The functions the plain code calls, MassimoParts.rooms. */
const rooms = register("rooms", {
  /** render takes a drawing of the rooms (renderRooms): every tile follows the rooms itself, in place, its configuration with it. */
  render(): void {
    for (const m of mounts) m();
  },
  /**
   * loaded takes a load of the rooms that went through, before they are
   * drawn (app.js loadRooms): the forms of what it no longer gives are
   * forgotten, and a virtual thermostat's settings asked to be opened
   * before its Cube's rooms were there are opened.
   */
  loaded(): void {
    forgetGone();
    takeOpening();
  },
  /**
   * result shows how an action went on the room's tile (showTileResult), a
   * success fading after a while; false where the room has no tile, or its
   * Cube cube is not the one chosen and drawn, which the page's message
   * line then says.
   */
  result(cube: string, id: number, text: string, ok?: boolean): boolean {
    if (cube !== state.serial || cube !== state.roomsOf) return false;
    const room = roomOf(id);
    if (!room || !document.querySelector('.room[data-id="' + id + '"]')) return false;
    roomUI(room); // what the tile keeps, made where nothing asked for it yet
    resultOf(roomKey(room))(text ? { text, ok: !!ok } : null);
    return true;
  },
  /** ui makes what a room's tile keeps, live (roomUI). */
  ui: newUI,
  /** houseOpen says whether the House tile's panel is open (header.js somethingOpen, rooms.js closePanels). */
  houseOpen(): boolean {
    return house.open;
  },
  /** closeHouse closes the House tile's panel (rooms.js closePanels for Escape, login.js forgetSession). */
  closeHouse,
  /** dropHouse closes it and forgets what was filled in, as another Cube's rooms are drawn (app.js readRooms). */
  dropHouse,
});

/** MassimoParts.rooms, as index.ts declares it. */
export type RoomsPart = typeof rooms;
