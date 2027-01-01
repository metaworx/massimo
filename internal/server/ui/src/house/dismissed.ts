// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/dismissed.ts
 *
 * The results of runs put away in this browser (AP HouseSettings, Block 5),
 * from the foot or, in a narrow window, from the result's dialog. The
 * result of a run whose every room is confirmed leaves the foot by itself,
 * LEAVE_MS after this browser first saw it so.
 */

import { signal } from "@preact/signals";
import type { ConfigRun } from "../api";

const KEY = "house.dismissed";

/** The ids of the results put away, the latest few. */
export const dismissed = signal<string[]>(String(readStored(KEY) || "").split(" ").filter(Boolean));

/** How long the result of a run confirmed in every room stays. */
const LEAVE_MS = 10 * 60000;

const SEEN = "house.confirmed";

/** Per run id, when this browser first saw every room of it confirmed (ms), the latest few. */
const seen = new Map<string, number>(String(readStored(SEEN) || "").split(" ").flatMap((e) => {
  const [id, at] = e.split("=");
  return id && Number(at) ? [[id, Number(at)] as const] : [];
}));

/** leavesAt is when a run's result leaves by itself (ms), noting it when first asked; 0 where it stays until it is put away. */
export function leavesAt(run: ConfigRun): number {
  const rooms = run.rooms || [];
  const id = run.id || "";
  if (!id || run.state !== "done" || !rooms.length || rooms.some((r) => r.state !== "confirmed")) return 0;
  const now = Date.now();
  // a clock set back must not keep the result for longer
  const at = Math.min(seen.get(id) ?? now, now);
  if (seen.get(id) !== at) {
    seen.set(id, at);
    store(SEEN, [...seen].slice(-20).map((e) => e.join("=")).join(" "));
  }
  return at + LEAVE_MS;
}

/** dismiss puts a run's result away. */
export function dismiss(id: string): void {
  dismissed.value = [...dismissed.peek(), id].slice(-20);
  store(KEY, dismissed.peek().join(" "));
}
