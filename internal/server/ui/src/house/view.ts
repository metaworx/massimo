// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/view.ts
 *
 * What the page Week programmes shows, which its user chose (AP
 * HouseSettings, Block 6): the Cube and Only differences, the day or the
 * week of a narrow window, and the dialog open over it; the Cube in the
 * address (#programmes?cube=<serial>). Where the page follows one Cube at a
 * time (cubes_loaded "one"), that Cube is the one seen last. A sign-out puts all of it back, so
 * that the next user starts from nothing of it.
 */

import { signal } from "@preact/signals";
import { ownAddress } from "../shared/pages";
import { oneCube } from "../shared/runs";
import type { Filter } from "./filterbar";
import { VIEW } from "./overview";
import type { DayKey } from "./weeks";

export const filter = signal<Filter>({ cube: "", differing: false });

/** The day a narrow window shows, today's where none was chosen; whole shows the week instead. */
export const shownDay = signal<DayKey | null>(null);
export const whole = signal(false);

/** The dialog open over the page: a room's week in the editor, a copy of it, or a week for every room shown. */
export type Sheet =
  | { kind: "week"; row: string; day?: DayKey }
  | { kind: "copy"; row: string }
  | { kind: "all" };

export const sheet = signal<Sheet | null>(null);

/** Whether the window is too narrow for a column per day. */
const query = window.matchMedia("(max-width: 900px)");
export const narrow = signal(query.matches);
query.addEventListener("change", () => {
  narrow.value = query.matches;
});

/** The Cube an address named, for a page that follows one Cube at a time to choose. */
export const asked = signal("");

/** oneModeCube is the Cube the page shows where it follows one at a time: the one seen last, "" for none. */
export function oneModeCube(): string {
  return state.serial || "";
}

/** chooseOneCube makes serial that Cube, read and followed from now on (app.js). */
export function chooseOneCube(serial: string): void {
  chooseCube(serial);
}

/** addressOf is the page's address. */
export function addressOf(): string {
  const cube = oneCube.peek() ? oneModeCube() : filter.peek().cube;
  return "#" + VIEW + (cube ? "?cube=" + encodeURIComponent(cube) : "");
}

ownAddress(VIEW, {
  read(hash) {
    const i = hash.indexOf("?");
    const cube = new URLSearchParams(i < 0 ? "" : hash.slice(i + 1)).get("cube") || "";
    filter.value = { ...filter.peek(), cube };
    asked.value = cube;
  },
  write: addressOf,
  shown() {},
  opened() {},
});

/** forgetView puts back what the user chose, at a sign-out. */
export function forgetView(): void {
  filter.value = { cube: "", differing: false };
  shownDay.value = null;
  whole.value = false;
  sheet.value = null;
  asked.value = "";
}
