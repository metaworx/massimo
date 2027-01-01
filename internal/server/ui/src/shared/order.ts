// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/order.ts
 *
 * The order of the Cubes' cards (AP HomePage v1.1, Block 7): the setting
 * "order" (app.js, SETTING_KEYS), a list of Cube serials, kept as every
 * setting is. The Cubes it names come in its order, then those it does
 * not, as the server lists them, so that a new Cube comes last. A serial
 * of a Cube the server does not list now stays in the list: the Cube may
 * be back.
 */

import { signal } from "@preact/signals";
import type { Cube } from "../api";
import { cubelessOf } from "./me";

/** moved is the last move in words, for a screen reader: the live regions beside the cards and the list in My settings. */
export const moved = signal("");

/** orderedCubes are the Cubes the server serves, in the order of the cards; none for a user limited to apartments. */
export function orderedCubes(): Cube[] {
  if (cubelessOf()) return [];
  const order = state.settings.order;
  const place = (c: Cube) => {
    const i = order.indexOf(c.serial);
    return i < 0 ? order.length : i;
  };
  // the sort is stable: what the list does not name stays as the server lists it
  return [...state.cubes].sort((a, b) => place(a) - place(b));
}

/** inOrder are serials in the order of the cards; one of no Cube served comes last. */
export function inOrder(serials: string[]): string[] {
  const order = orderedCubes().map((c) => c.serial);
  const place = (s: string) => (order.includes(s) ? order.indexOf(s) : order.length);
  return [...serials].sort((a, b) => place(a) - place(b));
}

/**
 * moveCube moves the Cube's card one place up (by -1) or down (1) among
 * the cards shown, and says where it is now (moved); nothing at an end.
 * The two change places in the list, so that what it holds of Cubes not
 * listed now stays where it was.
 */
export function moveCube(serial: string, by: -1 | 1): void {
  const shown = orderedCubes();
  const at = shown.findIndex((c) => c.serial === serial);
  const other = shown[at + by];
  if (at < 0 || !other) return;
  const list = [...state.settings.order];
  for (const c of shown) if (!list.includes(c.serial)) list.push(c.serial);
  const i = list.indexOf(serial);
  const j = list.indexOf(other.serial);
  list[i] = other.serial;
  list[j] = serial;
  setSetting("order", list);
  const c = shown[at];
  moved.value = t("order.moved", { name: c.name || c.serial, n: at + by + 1, total: shown.length });
}
