// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/dismissed.ts
 *
 * The results of runs put away in this browser (AP HouseSettings, Block 5),
 * from the foot or, in a narrow window, from the result's dialog.
 */

import { signal } from "@preact/signals";

const KEY = "house.dismissed";

/** The ids of the results put away, the latest few. */
export const dismissed = signal<string[]>(String(readStored(KEY) || "").split(" ").filter(Boolean));

/** dismiss puts a run's result away. */
export function dismiss(id: string): void {
  dismissed.value = [...dismissed.peek(), id].slice(-20);
  store(KEY, dismissed.peek().join(" "));
}
