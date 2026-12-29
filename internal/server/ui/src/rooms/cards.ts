// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/cards.ts
 *
 * Which Cubes' cards are open (AP HomePage v1.1, Block 6). A single card
 * starts open, several start closed; what the user leaves open or closed
 * the browser keeps, by the Cube's serial.
 */

import { signal } from "@preact/signals";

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

/** cardOpen says whether the Cube's card is open. */
export function cardOpen(serial: string): boolean {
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
  if (chosen.peek()[serial] === open) return;
  chosen.value = { ...chosen.peek(), [serial]: open };
  store(KEY, JSON.stringify(chosen.peek()));
}
