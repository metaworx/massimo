// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/boxarrows.ts
 *
 * The arrow keys of a box that a menu's item opens (More's Eco and Comfort,
 * "Setpoint changes").
 */

/**
 * boxArrows, the onKeyDown of what holds the box, moves between its buttons
 * with ArrowDown and ArrowUp, round at the ends, and keeps the keys from the
 * menu's own arrows; with the focus on no button the box's text scrolls by
 * them.
 */
export function boxArrows(ev: KeyboardEvent): void {
  if (ev.key !== "ArrowDown" && ev.key !== "ArrowUp") return;
  ev.stopPropagation();
  const items = [...(ev.currentTarget as HTMLElement).querySelectorAll<HTMLButtonElement>("button:not(:disabled)")];
  const i = items.indexOf(document.activeElement as HTMLButtonElement);
  if (i < 0) return;
  ev.preventDefault();
  items[(i + (ev.key === "ArrowDown" ? 1 : -1) + items.length) % items.length].focus();
}
