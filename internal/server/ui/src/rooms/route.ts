// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/route.ts
 *
 * Where a room's and a device's requests go (AP Apartments v1.4, Block 7c):
 * the one place that chooses between the chosen Cube's paths and the
 * chosen apartment's, so that the one tile (Tile.tsx) serves both. A room
 * of an apartment's view carries `cube`, the keyed part of its Cube
 * (GET /api/v1/apartments/{id}/rooms); a room of a Cube's view has none.
 * A room of an apartment's view carries `apt` too, the uid of the apartment
 * it was read through (app.js stampCube), and so does each of its devices:
 * the choice is by the room and the device, never by what the page has
 * chosen now, so that a tile still drawn from the other view cannot write
 * to the wrong place.
 * A room number is one Cube's, so what is kept per room (its tile's live
 * state, its configuration) is kept by roomKey: the room's uid in an
 * apartment's view, else its Cube's serial and its number; its forms are
 * kept under roomScope. The plain scripts reach it as
 * MassimoParts.rooms.route.
 */

import type { ApartmentViewRoom } from "../api";
import { cubelessOf } from "../shared/me";
import type { Device } from "../api";

/** inApartment says whether a room is one of an apartment's view, which carries its Cube's keyed part. */
export function inApartment(room: PageRoom): boolean {
  return !!room.cube;
}

/** roomKey is what a room's state is kept by: its uid in an apartment's view, else its Cube and its number. */
export function roomKey(room: PageRoom): string {
  return room.cube ? (room.room_uid ?? "") : room.cubeSerial + ":" + room.id;
}

/** roomDom is what names a room in the drawn page (a tile's data-id, a picker's value): its uid in an apartment's view, else its number. */
export function roomDom(room: PageRoom): string {
  return room.cube ? (room.room_uid ?? "") : String(room.id);
}

/**
 * roomScope is the first half of a room's form keys (cfgFormKey): the Cube's serial in a Cube's view; in an apartment's
 * "apt:<uid>:<keyed part>", which tells the rooms of two Cubes with the same number apart.
 */
export function roomScope(room: PageRoom): string {
  return room.cube ? "apt:" + (room.apt ?? "") + ":" + room.cube : room.cubeSerial;
}

/** roomView is what a room is of, as openRoom names it: "apt:<uid>" for a room of an apartment's view, else its Cube's serial. */
export function roomView(room: PageRoom): string {
  return room.cube ? "apt:" + (room.apt ?? "") : room.cubeSerial;
}

/**
 * roomConnected says whether the room's Cube is connected, undefined where
 * the page cannot know. An apartment's room says it itself (connected; a
 * server that answers without it says nothing), a Cube's view's room by the
 * list of Cubes.
 */
export function roomConnected(room: PageRoom): boolean | undefined {
  if (inApartment(room)) return (room as PageRoom & Partial<ApartmentViewRoom>).connected;
  return !!state.cubes.find((c) => c.serial === room.cubeSerial)?.connected;
}

/**
 * roomIdPart names a room in the ids of its forms: its uid in an apartment's view, else its Cube and its number, so that
 * no two rooms of one card have one id.
 */
export function roomIdPart(room: PageRoom): string {
  return room.cube ? (room.room_uid ?? "") : room.cubeSerial + "-" + room.id;
}

/** aptPath is the API path of the apartment a room or device was read through, rest after it. */
function aptPath(apt: string | undefined, rest: string): string {
  return "api/v1/apartments/" + encodeURIComponent(apt ?? "") + rest;
}

/** roomRoute is the API path of a room, to which its setpoint, config, program and (in a Cube's view) wakeup and labels hang. */
export function roomRoute(room: PageRoom): string {
  if (room.cube) return aptPath(room.apt, "/rooms/" + encodeURIComponent(room.room_uid ?? ""));
  return roomPath(room.cubeSerial, room.id);
}

/**
 * lockCube is the Cube whose settings' lock a tile follows: its own, and in an
 * apartment's view the Cube that holds the room of its uid; "" for who reads
 * no Cube, and while that Cube's rooms are not read (the server refuses the
 * writes all the same).
 */
export function lockCube(room: PageRoom): string {
  if (room.cubeSerial) return room.cubeSerial;
  if (cubelessOf() || !room.room_uid) return "";
  return state.cubes.find((c) => roomsOfCube(c.serial).some((r) => r.room_uid === room.room_uid))?.serial || "";
}

/** deviceCube is the keyed part of the Cube of a device of an apartment's view, undefined in a Cube's. */
export function deviceCube(d: Device): string | undefined {
  return (d as Device & { cube?: string }).cube;
}

/** deviceApt is the uid of the apartment a device of an apartment's view was read through. */
function deviceApt(d: Device): string | undefined {
  return (d as Device & { apt?: string }).apt;
}

/** deviceRoute is the API path of a device of the Cube cube, to which its setpoint and lock hang: by its uid in an apartment's view. */
export function deviceRoute(cube: string, d: Device): string {
  if (deviceCube(d)) return aptPath(deviceApt(d), "/devices/" + encodeURIComponent(d.uid ?? ""));
  return devicePath(cube, d);
}

/** The functions the plain scripts call. */
export const route = { roomRoute, deviceRoute, roomKey, roomView };
