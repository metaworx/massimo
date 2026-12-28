// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/roomlog.ts
 *
 * An apartment's setpoint changes read backwards, a room at a time (AP
 * Apartments v1.6, Block 19): the log's view of them (log/setpointsStore.ts)
 * and the list of a menu's box (rooms/SetpointList.tsx) read so; and the
 * count of the apartments left, for that box to close with its apartment.
 */

import { signal } from "@preact/signals";
import type { SetpointEvent } from "./setpoints";

/** LOG_PAGE is how many events a page asks for; a shorter page is the log's beginning. */
export const LOG_PAGE = 200;

/** ROOM_PAGE_MIN is the least a room's read backwards asks for, however many rooms share the page. */
const ROOM_PAGE_MIN = 20;

/** RoomRead is one room's log read backwards: the rows fetched and not yet shown, oldest first, the id to read before, and whether no more are. */
export interface RoomRead {
  url: string;
  room: string;
  size: number;
  held: SetpointEvent[];
  before: number | undefined;
  done: boolean;
}

/** roomSize is what each of so many rooms asks for: its share of a page, ROOM_PAGE_MIN at least. */
export function roomSize(rooms: number): number {
  return Math.max(ROOM_PAGE_MIN, Math.ceil(LOG_PAGE / Math.max(1, rooms)));
}

/** apartmentsLeft counts the apartments chosen or gone (log/store.ts logApartmentChosen), for a menu's box to close with its apartment. */
export const apartmentsLeft = signal(0);

/**
 * apartmentPages reads backwards the changes of the rooms with the uids, of
 * one device where given by its radio address, as the view of an apartment
 * does, for the list of a menu's box (rooms/SetpointList.tsx): page is the
 * next rows, ended whether no room has more. The reads go by the rooms alone,
 * whichever apartment is chosen meanwhile.
 */
export function apartmentPages(uids: string[], device: string) {
  const size = roomSize(uids.length);
  const q = "api/v1/log?setpoints=all&limit=" + size + (device ? "&device=" + encodeURIComponent(device) : "") + "&room=";
  const rooms: RoomRead[] = uids.map((uid) => ({ url: q + encodeURIComponent(uid), room: uid, size, held: [], before: undefined, done: false }));
  return { page: () => roomsPage(rooms, ""), ended: () => rooms.every((r) => r.done && !r.held.length) };
}

/**
 * roomsPage is the next page backwards of an apartment's view, oldest first,
 * empty at the end. A room is read on, from its own oldest row, once none of
 * its rows is held; and the rows given out are those down to the id to which
 * every room with more is read, so that none lies between two pages. It
 * writes what is held into rooms.
 */
export async function roomsPage(rooms: RoomRead[], extra: string): Promise<SetpointEvent[]> {
  let out: SetpointEvent[] = [];
  do {
    await Promise.all(rooms.filter((r) => !r.done && !r.held.length).map(async (r) => {
      const evs = (await api<SetpointEvent[]>("GET", r.url + extra + (r.before ? "&before=" + r.before : ""))) || [];
      r.held = evs.map((e) => ({ ...e, apt_room: r.room }));
      r.before = evs[0]?.id || r.before;
      r.done = evs.length < r.size || !evs[0]?.id;
    }));
    const floor = Math.max(0, ...rooms.filter((r) => !r.done).map((r) => r.before || 0));
    out = rooms.flatMap((r) => {
      const at = r.held.findIndex((e) => (e.id || 0) >= floor);
      if (at < 0) return [];
      const given = r.held.slice(at);
      r.held = r.held.slice(0, at);
      return given;
    });
  } while (!out.length && rooms.some((r) => !r.done || r.held.length));
  return out.sort((a, b) => (a.id || 0) - (b.id || 0));
}
