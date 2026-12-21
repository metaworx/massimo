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
import { useRef } from "preact/hooks";
import { conn } from "./state";

/**
 * useDrawn gives what make works out of the data, worked out untracked at the first drawing and again at each write of
 * conn.drawn (and where dep is another), the same value otherwise: the part follows conn.drawn, no signal of the data.
 */
export function useDrawn<T>(make: () => T, dep?: unknown): T {
  const at = conn.drawn;
  const held = useRef<{ at: number; dep: unknown; value: T } | null>(null);
  if (!held.current || held.current.at !== at || held.current.dep !== dep) held.current = { at, dep, value: untracked(make) };
  return held.current.value;
}
