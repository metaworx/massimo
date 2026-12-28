// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/plain/tiles.d.ts
 *
 * The globals of the plain script ui/tiles.js that the parts call: the
 * tile's actions that stay plain (the More menu's presets, the holiday
 * form, the device list, the menus closed), a finding of
 * the Cube's lines in words, and the name of a radiogram that failed,
 * which the log names it by too.
 */

import type { Device, FailedRadiogram, Mismatch } from "../api";

declare global {
  /** A room's configured eco and comfort temperatures (roomPresets), else its room thermostat's detail's. */
  function presetTemps(room: PageRoom): Promise<{ eco?: number; comfort?: number }>;
  /** The end of the room's holiday, "YYYY-MM-DD HH:MM", where a write of the tile takes it as on holiday; else "". */
  function holidayEnd(room: PageRoom): string;
  /** The ends of the holidays in the room that a write of Auto ends, "" where unknown; none where no thermostat is on one (tiles.js). */
  function holidayEnds(room: PageRoom): string[];
  /** Sets the room to its eco or comfort temperature, permanently (manual), until the next switch point (auto) or until the holiday's end, until (vacation), from the More menu; said gives the toast's text of that last one. */
  function sendPreset(room: PageRoom, which: "eco" | "comfort", mode: "manual" | "auto" | "vacation", until?: string, said?: () => string): Promise<unknown>;
  /** Closes the holiday form and drops a stepper value waiting to be sent, for a mode that takes over. */
  function leaveEditing(room: PageRoom): void;
  /** Opens the tile's holiday form; el is the tile, whose menus it closes. */
  function openVacation(room: PageRoom, el: HTMLElement | null): void;
  /** Closes the tile's holiday form. */
  function closeVacation(room: PageRoom): void;
  /** Opens or closes the tile's device list, the configuration closed; el is the tile, whose menus it closes. */
  function toggleDevices(room: PageRoom, el: HTMLElement | null): void;
  /** Closes the open menus of a tile. */
  function closeMenu(el: HTMLElement | null): void;
}

export {};
