// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/adopt.ts
 *
 * The page's plain state objects as signals (AP UiParts, Block 15, D123-A;
 * AP AppPages v2.1, Block 24): adopt takes any object and the names of its
 * fields, and makes each a signal underneath. The server page's state
 * (shared/data.ts) and the app's connect page's conn (connect/state.ts) both
 * use it; it knows neither.
 */

import { signal } from "@preact/signals";

/** adopt makes the fields of obj named signals underneath, each starting from its plain value. */
export function adopt<T extends object>(obj: T, keys: (keyof T)[]): void {
  for (const k of keys) {
    const s = signal(obj[k]);
    Object.defineProperty(obj, k, { enumerable: true, configurable: true, get: () => s.value, set: (v) => { s.value = v; } });
  }
}
