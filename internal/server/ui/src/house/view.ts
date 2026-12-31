// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/view.ts
 *
 * What the pages Week programmes and Settings show, which their user chose
 * (AP HouseSettings, Blocks 6 and 7): each page's Cube and Only differences,
 * the day or the week of a narrow window and the dialog open over Week
 * programmes; the open card, the value filtered by and the folded rooms of
 * Settings; the Cube in a page's address (#programmes?cube=<serial>). Where
 * a page follows one Cube (cubes_loaded "one"), which that is and its choice
 * are read and made here alone. A sign-out puts all of it back, so that the
 * next user starts from nothing of it.
 */

import { effect, type Signal, signal } from "@preact/signals";
import { useEffect } from "preact/hooks";
import { ownAddress, setAddress } from "../shared/pages";
import { oneCube } from "../shared/runs";
import type { Filter } from "./filterbar";
import { SETTINGS_VIEW, VIEW } from "./overview";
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

/** The Settings page's own head. */
export const settingsFilter = signal<Filter>({ cube: "", differing: false });

/** The card open on Settings, "" for none; per card the value filtered by; the rooms opened or folded by hand. */
export const openCard = signal("");
export const valueFilters = signal<Record<string, string>>({});
export const folds = signal<Record<string, boolean>>({});

/** The Cube an address named, for a page that follows one Cube at a time to choose. */
const asked = signal("");

/** The Cube a page's filter was last set to, by hand or by an address, "" for none. */
let picked = "";

/** setByHand takes a page's filter as its user set it. */
export function setByHand(f: Signal<Filter>, next: Filter): void {
  if (next.cube !== f.peek().cube) picked = next.cube;
  f.value = next;
}

// a change to "one" while a filter names a Cube: that Cube is the one shown, not the one seen last
let followed = oneCube.peek();
effect(() => {
  const changed = oneCube.value && !followed;
  followed = oneCube.value;
  // after the change is taken: choosing a Cube draws the cards, which go by the new value
  if (changed) {
    queueMicrotask(() => {
      if (state.cubes.some((c) => c.serial === picked)) chooseCube(picked);
    });
  }
});

/** shownCube is the Cube a page that follows one at a time shows: the one seen last, "" for none. */
export function shownCube(): string {
  return state.serial || "";
}

/** chooseCube makes serial the Cube such a page shows, read and followed from now on (app.js's of the same name). */
export function chooseCube(serial: string): void {
  if (serial !== shownCube()) window.chooseCube(serial);
}

/** addressOf is a page's address: of the Cube a page that follows one shows, else of the filter's. */
export function addressOf(view: string, f: Signal<Filter>): string {
  const cube = oneCube.peek() ? shownCube() : f.peek().cube;
  return "#" + view + (cube ? "?cube=" + encodeURIComponent(cube) : "");
}

function ownCube(view: string, f: Signal<Filter>): void {
  ownAddress(view, {
    read(hash) {
      const i = hash.indexOf("?");
      const cube = new URLSearchParams(i < 0 ? "" : hash.slice(i + 1)).get("cube") || "";
      f.value = { ...f.peek(), cube };
      asked.value = cube;
      picked = cube;
    },
    write: () => addressOf(view, f),
    shown() {},
    opened() {},
  });
}

ownCube(VIEW, filter);
ownCube(SETTINGS_VIEW, settingsFilter);

/**
 * useCubeAddress keeps a shown page's Cube and its address: a page that
 * follows one Cube chooses the one its address named; else the address says
 * what is shown.
 */
export function useCubeAddress(view: string, f: Signal<Filter>): void {
  const serial = shownCube();
  const cube = f.value.cube;
  // biome-ignore lint/correctness/useExhaustiveDependencies: asked again once the mode, the address' Cube or the Cubes change
  useEffect(() => {
    const named = asked.peek();
    if (!oneCube.value || !named || !state.cubes.some((c) => c.serial === named)) return;
    asked.value = "";
    chooseCube(named);
  }, [oneCube.value, asked.value, state.cubes]);
  // biome-ignore lint/correctness/useExhaustiveDependencies: what addressOf reads
  useEffect(() => {
    if (!oneCube.value || !asked.peek()) setAddress(addressOf(view, f), "replace");
  }, [serial, cube, oneCube.value, asked.value]);
}

/** forgetView puts back what the user chose, at a sign-out. */
export function forgetView(): void {
  filter.value = { cube: "", differing: false };
  settingsFilter.value = { cube: "", differing: false };
  openCard.value = "";
  valueFilters.value = {};
  folds.value = {};
  shownDay.value = null;
  whole.value = false;
  sheet.value = null;
  asked.value = "";
  picked = "";
}
