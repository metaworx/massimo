// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/held.ts
 *
 * Whether a Cube's settings are held, for the pieces of shared/ that would
 * change them: the region that knows gives the hook (setSettingsLock); a
 * page without one holds nothing.
 */

import type { VNode } from "preact";

/** A Cube's hold: whether it is held, what a press at a held control says, and the box that says it. */
export interface SettingsLock {
  locked: boolean;
  press: (control: HTMLElement) => void;
  hint: VNode | null;
}

let hook: (serial: string) => SettingsLock = () => ({ locked: false, press: () => {}, hint: null });

/** setSettingsLock gives the hook; called once, before anything draws. */
export function setSettingsLock(use: (serial: string) => SettingsLock): void {
  hook = use;
}

/** useSettingsLock is the hold of the Cube's settings. */
export function useSettingsLock(serial: string): SettingsLock {
  return hook(serial);
}
