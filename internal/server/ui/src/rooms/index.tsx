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
import { forgetForms } from "../shared/forms";
import { mounter, register } from "../shared/region";
import { openForm } from "./configuration";
import { closeHouse, dropHouse, House } from "./House";
import { Tile } from "./Tile";
import { Unlisted } from "./Unlisted";
import { useLook } from "../shared/look";
import { roomDom, roomKey, route } from "./route";
import { cfgFormKey, dropOpening, house, newUI, roomOf, takeOpening, vwtFormKey } from "./store";

/** Rooms is a tile per room, kept by its Cube and its key (roomKey: its id, in an apartment's view its uid, since the Cubes' numbers repeat) for as long as the room is there. */
function Rooms() {
  useLook();
  return <>{state.rooms.map((r) => <Tile key={(state.roomsOf || "") + ":" + roomKey(r)} room={r} />)}</>;
}

const mounts = [mounter("house-slot", () => <House />), mounter("rooms", () => <Rooms />), mounter("unlisted-devices", () => <Unlisted />)];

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
  // an apartment's rooms forget nothing: its Cubes come and go with their rooms, and a draft is not forgotten at a disconnect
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
   * result shows how an action went on the room's tile (showTileResult),
   * state marking what is under way and not a result yet ("waiting"), whose
   * line has no × and no time; false where the room has no tile, or its
   * Cube cube is not the one chosen and drawn, which the page's message
   * line then says.
   */
  result(at: TileAt, text: string, ok?: boolean, waiting?: boolean): boolean {
    if (at.view !== viewOf() || at.view !== state.roomsOf) return false;
    const room = roomOf(at.key);
    if (!room || !document.querySelector('.room[data-id="' + roomDom(room) + '"]')) return false;
    roomUI(room).result = text ? { text, ok: !!ok, state: waiting } : null;
    return true;
  },
  /** ui makes what a room's tile keeps, live (roomUI). */
  ui: newUI,
  /** route is where a room's and a device's requests go, a Cube's paths or the apartment's (route.ts), and the key a room is kept by. */
  route,
  /**
   * openMove opens the move form of the device rf in room of the Cube
   * serial: the room's configuration on its Devices tab, the focus in the
   * device's form, which stays open while the data it follows changes (the
   * log's alert for a replaced device that is back, log/Line.tsx).
   */
  openMove(serial: string, room: number, rf: string): void {
    openForm(serial, serial + ":" + room, "devices", cfgFormKey(serial, room, "device:" + rf));
  },
  /** houseOpen says whether the House tile's panel is open (header.js somethingOpen, rooms.js closePanels). */
  houseOpen(): boolean {
    return house.open;
  },
  /** closeHouse closes the House tile's panel (rooms.js closePanels for Escape, login.js forgetSession). */
  closeHouse,
  /** dropHouse closes it and forgets what was filled in, as another Cube's rooms are drawn (app.js readRooms). */
  dropHouse,
  /** forgetForms forgets the forms of a view's rooms, drawn or not. */
  forgetForms(view: string): void {
    forgetForms(roomFormKey(view));
    loaded.delete(view);
  },
  /** forget forgets what is filled in for a view's rooms, which are not the caller's any more (app.js forgetView). */
  forget(view: string): void {
    rooms.forgetForms(view);
    dropOpening();
    dropHouse();
    house.ticks = {};
  },
});

/** MassimoParts.rooms, as index.ts declares it. */
export type RoomsPart = typeof rooms;
