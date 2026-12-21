// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/drawn.ts
 *
 * The moments a server's settings panel is drawn at (AP AppPages v2.1, Block 27, fix round): the hand-drawn panel was drawn
 * by fillFacts, which renderServers calls for the open panel's server and settings.ts at the panel's making, and the parts of
 * the panel (the head, Info, the take-on, the Login section) are drawn at those moments and no other, as they were, so that
 * the review of "no change a user sees" holds; fillFacts writes conn.drawn, and a part reads the data it draws untracked and
 * only at that write. D41 decides whether the parts follow the data instead.
 */

import { untracked } from "@preact/signals";
import { useLayoutEffect, useRef } from "preact/hooks";
import { conn } from "./state";

/** What a part holds of what it draws: the moment (conn.drawn) it was worked out at, and the dependency it was worked out for. */
interface Held<T> {
  at: number;
  dep: unknown;
  make: () => T;
  value: T;
}

// the parts that are on the page, so that a write works out what each draws at the write, as the hand-drawn panel drew at the call
const live = new Set<Held<unknown>>();

/**
 * drawnWrite is the moment the panel is drawn at (fillFacts' call): conn.drawn goes up, and every part that follows it works out
 * what it draws now, from the data as it stands now (a part that draws a server reads it by its id inside make, not from the object an earlier render held), though the drawing itself comes later, in a microtask; where the server
 * is gone by then, the panel keeps what this moment gave it, as the hand-drawn one did.
 */
export function drawnWrite() {
  conn.drawn++;
  for (const h of live) {
    h.value = untracked(h.make);
    h.at = conn.drawn;
  }
}

/**
 * useDrawn gives what make works out of the data, worked out untracked at the first drawing and at each drawnWrite (and again
 * where dep is another), the same value otherwise: the part follows conn.drawn, no signal of the data.
 */
export function useDrawn<T>(make: () => T, dep?: unknown): T {
  const at = conn.drawn;
  const held = useRef<Held<T> | null>(null);
  if (!held.current) held.current = { at, dep, make, value: untracked(make) };
  const h = held.current;
  h.make = make;
  if (h.at !== at || h.dep !== dep) {
    h.value = untracked(make);
    h.at = at;
    h.dep = dep;
  }
  useLayoutEffect(() => {
    live.add(h as Held<unknown>);
    return () => void live.delete(h as Held<unknown>);
  }, [h]);
  return h.value;
}
