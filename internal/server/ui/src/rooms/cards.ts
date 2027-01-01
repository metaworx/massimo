// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/cards.ts
 *
 * Which Cubes' cards are open (AP HomePage v1.1, Block 6). A single card
 * starts open, several start closed; what the user leaves open or closed
 * the browser keeps, by the Cube's serial. Where the server says one Cube
 * is loaded at a time (page.cubes_loaded, Block 6c), one card is open at
 * most, that of the Cube seen last: the browser keeps only whether it is
 * open, and what it keeps for the cards otherwise stays as it was.
 */

import { signal } from "@preact/signals";
import { cubelessOf } from "../shared/me";
import { isShown } from "../shared/pages";

/** KEY is where the browser keeps the cards the user opened or closed. */
const KEY = "massimo.cards";

/** kept is what the browser holds, nothing where that cannot be read. */
function kept(): Record<string, boolean> {
  try {
    const v: unknown = JSON.parse(readStored(KEY) || "{}");
    return v && typeof v === "object" && !Array.isArray(v) ? (v as Record<string, boolean>) : {};
  } catch {
    return {};
  }
}

/** The cards the user opened or closed, by their Cubes' serials. */
const chosen = signal<Record<string, boolean>>(kept());

/**
 * How each card started, decided once as it is first asked for, so that a
 * Cube added later does not close the card a person is working in.
 */
const started = new Map<string, boolean>();

/** ONE is where the browser keeps whether the one card is open, under "one". */
const ONE = "massimo.card.one";

/** Whether the one card is open under "one", undefined while the user has not said. */
const one = signal<boolean | undefined>(({ open: true, closed: false } as Record<string, boolean>)[readStored(ONE) || ""]);

/** How the one card started, decided once as for the cards (started). */
let startedOne: boolean | undefined;

function setOne(open: boolean): void {
  one.value = open;
  store(ONE, open ? "open" : "closed");
}

/**
 * cardOpen says whether the card of a view is shown and open: an apartment's,
 * "apt:<uid>", exactly while that apartment is the view shown, in place of the
 * Cubes' cards, of which none is then; else the Cube's (keptOpen).
 */
export function cardOpen(view: string): boolean {
  if (state.apt) return view === "apt:" + state.apt.uid;
  return !!view && !view.startsWith("apt:") && keptOpen(view);
}

/**
 * keptOpen says whether the Cube's card is open where it is on the page, which
 * an apartment shown meanwhile leaves as it is; false for a user limited to
 * apartments, for whom nothing of it is read or kept.
 */
export function keptOpen(serial: string): boolean {
  if (cubelessOf()) return false;
  if (state.cubesLoaded === "one") {
    if (serial !== state.serial) return false;
    if (one.value !== undefined) return one.value;
    if (startedOne === undefined && state.cubes.length) startedOne = state.cubes.length === 1;
    return startedOne === true;
  }
  const user = chosen.value[serial];
  if (typeof user === "boolean") return user;
  let first = started.get(serial);
  if (first === undefined) {
    if (!state.cubes.some((c) => c.serial === serial)) return false;
    first = state.cubes.length === 1;
    started.set(serial, first);
  }
  return first;
}

/** setCardOpen opens or closes the Cube's card, and keeps that. */
export function setCardOpen(serial: string, open: boolean): void {
  if (cubelessOf()) return;
  if (state.cubesLoaded === "one") {
    if (open) {
      const was = keptOpen(serial);
      setOne(true);
      if (!was) followCube(serial);
    } else if (serial === state.serial) setOne(false);
    return;
  }
  if (chosen.peek()[serial] === open) {
    if (open) markSeen(serial); // led to again: the card worked in
    return;
  }
  chosen.value = { ...chosen.peek(), [serial]: open };
  store(KEY, JSON.stringify(chosen.peek()));
  if (open) seeCube(serial); // the Cube a person looks at
}

/** forgetCard forgets how the Cube's card started, as the Cube is no longer the user's; what the browser keeps stays. */
export function forgetCard(serial: string): void {
  started.delete(serial);
  startedOne = undefined;
}

/**
 * loads takes a changed page.cubes_loaded (app.js takeCubesLoaded): under
 * "one" the open card stays open, that of the Cube seen last before
 * another, whose Cube is then the one seen, and every other closes. Away
 * from the page Cubes the Cube seen last stays, since what is shown is its
 * own. Under "all"
 * again the cards are as the browser keeps them, the one that was open
 * among them. late says that this is the first answer, come after the page
 * loaded: with no card open, what the browser keeps for the one card stands.
 */
export function loads(value: "all" | "one", late?: boolean): void {
  const open = state.cubes.filter((c) => keptOpen(c.serial)).map((c) => c.serial);
  state.cubesLoaded = value;
  if (cubelessOf() || !state.cubes.length) return;
  // an apartment shown stays: choosing another Cube would leave it
  const stays = state.serial && (open.includes(state.serial) || !isShown("tiles") || state.apt);
  const kept = stays ? state.serial : open[0];
  if (value === "one") {
    const isOpen = !!kept && open.includes(kept);
    if (isOpen || !late) setOne(isOpen);
    if (kept && kept !== state.serial) seeCube(kept);
  } else if (kept && open.includes(kept)) setCardOpen(kept, true);
}
