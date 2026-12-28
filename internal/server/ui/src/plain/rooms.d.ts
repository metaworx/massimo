// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/plain/rooms.d.ts
 *
 * The globals of the plain script ui/rooms.js that the parts call: what a
 * room's tile keeps, a room's facts, the texts of a device's values, and
 * the actions behind a tile, which stay plain and change the tile's live
 * state (roomUI) that the rooms' parts are drawn from, a write to the
 * room's setpoint waiting for its thermostats (awaitMembers) among them.
 */

import type { Device, State } from "../api";
import type { Item } from "../shared/problems";

declare global {
  /**
   * What a room's tile keeps (rooms.js roomUI), a live object whose
   * properties the plain actions set and the tile follows: its device list
   * open, a stepper value waiting to be sent and its timer, the holiday
   * form and the deletion's question shown, the configuration open
   * (rooms/Config.tsx, which keeps the rest itself), the write running,
   * the result line, and a setpoint written to the room
   * that its thermostats do not all show yet, with the timer that ends
   * its wait (awaitMembers).
   */
  interface RoomUI {
    open: boolean;
    pending: number | null;
    timer: number | null;
    vacation: boolean;
    confirm: boolean;
    config: boolean;
    sending: string | null;
    result: { text: string; ok: boolean; state?: boolean } | null;
    awaiting: { mode: string; was: string[]; setpoint?: number; until?: string } | null;
    awaitTimer: number | null;
    at: TileAt | null;
    room: PageRoom | null;
  }
  /** Where a write of a room's tile says how it went: its view and its room, with both names as at the tap. */
  interface TileAt {
    /** A Cube's serial, or "apt:<uid>". */
    view: string;
    /** The Cube's serial, "" for a room of an apartment's view. */
    cube: string;
    /** The room's key (roomKey), "" for a device in no room. */
    key: string;
    id: number;
    name: string;
    cubeName: string;
  }
  /** What a room's state is kept by: its Cube and its number, in an apartment's view its uid. */
  function roomKey(room: PageRoom): string;
  /** The room's place for a write's outcome (showTileResult), taken at the tap. */
  function tileAt(room: PageRoom): TileAt;
  /** The Cube's name, its serial number where it has none. */
  function cubeName(serial: string): string;
  /** Whether the view (a Cube's serial, or "apt:<uid>") is the one chosen and drawn. */
  function cubeShown(view: string): boolean;
  /** Adds an outcome for a Cube not shown to the page's message line, a line that names the Cube. */
  function sayElsewhere(line: string, ok?: boolean): void;
  /** What an outcome names a view by: the Cube's name, or the apartment's. */
  function viewName(view: string): string;
  /** Closes what is open on the tiles of every view but the one whose rooms are about to be drawn. */
  function closeOtherTiles(view: string, rooms: PageRoom[]): void;
  /** A temperature step of the tile's chevrons and of a temperature's stepper, 0.5 °C. */
  const STEP: number;
  /** The lowest temperature a thermostat takes, 4.5 °C. */
  const MIN_TEMP: number;
  /** The highest temperature a thermostat takes, 30.5 °C. */
  const MAX_TEMP: number;
  /** The setpoint the House panel sends for MANU where no temperature is given. */
  const DEFAULT_TEMP: number;
  /** What the room's tile keeps, made the first time it is asked for. */
  function roomUI(room: PageRoom): RoomUI;
  /** The thermostat whose state stands for the room: the one whose setpoint its virtual wall thermostat shows (vwt.sources.setpoint), else the one its entry names (thermostat), else its wall thermostat, else its first radiator thermostat. */
  function roomThermostat(room: PageRoom): Device | null;
  /** The room's eco and comfort temperatures: its entry's, else its room thermostat's; undefined where neither has them. */
  function roomPresets(room: PageRoom): { eco?: number; comfort?: number };
  /** The state of the room's thermostat, null without one. */
  function roomState(room: PageRoom): State | null;
  /** The modes of the room's thermostats, boost counted as manual, each once. */
  function roomModes(room: PageRoom): string[];
  /** When the server received the current value of a field of the device's state. */
  function received(d: Device, field: string): string | undefined;
  /** A temperature within the thermostats' range, on a half degree. */
  function clampTemp(v: number): number;
  /** A holiday's end, "YYYY-MM-DD HH:MM", as day, month and time in the page's language. */
  function fmtUntil(text?: string): string;
  /** A mode in a word. */
  function modeName(mode: string): string;
  /** A device's type in words. */
  function typeName(type: string): string;
  /** The result line of a write that went through: ok, discarded, the radio's budget. */
  function resultText(label: string, res: unknown): string;
  /** The result line of a write that failed, with the devices without a state where the server names them. */
  function errorText(label: string, e: Error): string;
  /** Says how an action went on the room's tile, or on the page's message line where the tile is gone or the view is not the one shown; state marks what is under way, no result. */
  function showTileResult(at: TileAt, text: string, ok?: boolean, state?: boolean): void;
  /** Steps the stepper's value waiting to be sent by delta, and sends it two seconds after the last step. */
  function stepSetpoint(room: PageRoom, delta: number): void;
  /** Sends temp, chosen from SET's list or typed into its field, at once, as Save sends the stepper's value; nothing, and false, a stepped value dropped, where every thermostat of the room shows it already in the mode it would be sent in and no write is open. */
  function chooseSetpoint(room: PageRoom, temp: number): boolean;
  /** Drops the stepper's value waiting to be sent. */
  function cancelSetpoint(room: PageRoom): void;
  /** Sends the stepper's value waiting to be sent, now. */
  function flushSetpoint(room: PageRoom): Promise<void>;
  /** Marks a setpoint the Cube took for the room (res its answer, body what was sent) as waiting until the room's thermostats show it, five minutes at most, its mode the one the next write keeps; a boost the Cube took ends the wait before it and starts none. */
  function awaitMembers(room: PageRoom, body: Record<string, unknown>, res: unknown): void;
  /** Sends a mode or a setpoint of the tile as the write key. */
  function sendRoomSetpoint(room: PageRoom, body: Record<string, unknown>, label: string, key: string): Promise<unknown>;
  /** Locks or unlocks the room's thermostats; el is the tile, whose menus it closes. */
  function lockRoom(room: PageRoom, locked: boolean, el: HTMLElement | null): Promise<void>;
  /** Wakes the room's devices on demand, which then listen for about a minute; el is the tile, whose menus it closes. */
  function wakeRoom(room: PageRoom, el: HTMLElement | null): Promise<void>;
  /** Locks or unlocks one device from its row, as a write of its room's tile, else with btn turning. */
  function lockDevice(d: Device, locked: boolean, btn: HTMLElement | null): Promise<unknown>;
  /** Deletes a room that has no devices, and loads the rooms again. */
  function deleteRoom(room: PageRoom): Promise<void>;
}

export {};
