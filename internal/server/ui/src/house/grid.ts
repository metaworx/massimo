// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/grid.ts
 *
 * The keyboard of the week programmes' grid: its controls are one stop of
 * the Tab key, the arrows move among them, up and down within their column,
 * Home and End to a row's ends and with Ctrl to the grid's. A row is an
 * element with data-row, a control one with data-nav (or a ⋯'s button),
 * its column data-col; the keys of an open menu are its own.
 */

import type { RefObject } from "preact";
import { useLayoutEffect } from "preact/hooks";

const CONTROLS = "[data-nav], details.dots > summary";

const rowOf = (el: Element) => el.closest<HTMLElement>("[data-row]");

/** keyOf tells a control from every other, for one drawn anew to take its place. */
function keyOf(el: HTMLElement): string {
  return (rowOf(el)?.dataset.row || "") + "|" + (el.dataset.nav || "menu") + "|" + (el.dataset.col || "0");
}

const controls = (root: Element) => [...root.querySelectorAll<HTMLElement>(CONTROLS)];

/** The control that holds each grid's Tab stop, by its key. */
const current = new WeakMap<Element, string>();

/** stop gives one control of the grid the Tab stop, the one held where it is still there. */
function stop(root: Element): void {
  const all = controls(root);
  const held = all.find((el) => keyOf(el) === current.get(root)) || all[0];
  for (const el of all) el.tabIndex = el === held ? 0 : -1;
}

function move(root: Element, from: HTMLElement, key: string, ctrl: boolean): HTMLElement | undefined {
  const all = controls(root);
  const at = all.indexOf(from);
  const row = rowOf(from);
  const inRow = all.filter((el) => rowOf(el) === row);
  const i = inRow.indexOf(from);
  if (key === "ArrowLeft") return inRow[i - 1];
  if (key === "ArrowRight") return inRow[i + 1];
  if (key === "Home") return ctrl ? all[0] : inRow[0];
  if (key === "End") return ctrl ? all[all.length - 1] : inRow[inRow.length - 1];
  if (at < 0) return undefined;
  const rows = [...new Set(all.map(rowOf))];
  const next = rows[rows.indexOf(row) + (key === "ArrowUp" ? -1 : 1)];
  if (!next) return undefined;
  const there = all.filter((el) => rowOf(el) === next);
  const col = Number(from.dataset.col || 0);
  // the same column, else the last before it
  return there.find((el) => Number(el.dataset.col || 0) === col) || there.filter((el) => Number(el.dataset.col || 0) < col).pop() || there[0];
}

const KEYS = new Set(["ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "Home", "End"]);

/** useGrid gives the grid in ref its keyboard; shown says when it is there. */
export function useGrid(ref: RefObject<HTMLElement | null>, shown: boolean): void {
  // biome-ignore lint/correctness/useExhaustiveDependencies: ref is read as the grid comes, which shown says
  useLayoutEffect(() => {
    const root = ref.current;
    if (!root) return;
    const focused = (ev: Event) => {
      const el = (ev.target as Element).closest<HTMLElement>(CONTROLS);
      if (!el) return;
      current.set(root, keyOf(el));
      stop(root);
    };
    // on its way down, before a menu's button takes the arrows for itself
    const pressed = (ev: Event) => {
      const k = ev as KeyboardEvent;
      const el = k.target as HTMLElement;
      if (!KEYS.has(k.key) || k.altKey || k.metaKey || !el.matches(CONTROLS)) return;
      if (el.closest("details.dots")?.hasAttribute("open")) return;
      k.preventDefault();
      k.stopPropagation();
      move(root, el, k.key, k.ctrlKey)?.focus();
    };
    // a row drawn anew by its own data gets its controls without the stop
    const drawn = new MutationObserver(() => stop(root));
    drawn.observe(root, { childList: true, subtree: true });
    root.addEventListener("focusin", focused);
    root.addEventListener("keydown", pressed, true);
    stop(root);
    return () => {
      drawn.disconnect();
      root.removeEventListener("focusin", focused);
      root.removeEventListener("keydown", pressed, true);
    };
  }, [shown]);
}

/** refocus puts the focus back after an action took away the control it was on: in the row named, else on the grid's Tab stop, else on fallback. */
export function refocus(row: string, fallback?: () => HTMLElement | null | undefined): void {
  window.setTimeout(() => {
    if (document.activeElement && document.activeElement !== document.body) return;
    const root = document.querySelector("#programmes .week-grid");
    const there = root && controls(root).find((el) => rowOf(el)?.dataset.row === row);
    (there || root?.querySelector<HTMLElement>('[tabindex="0"]') || fallback?.() || document.querySelector<HTMLElement>("#programmes h2"))?.focus();
  });
}
