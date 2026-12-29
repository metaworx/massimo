// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/budget.tsx
 *
 * A Cube's radio budget: a bar with the used share, the share to be added
 * and the ceiling's mark, and the same in words. The bar is decoration,
 * drawn by attributes; the words carry it all.
 */

/** BudgetLine is a Cube's budget: used and added, in percent, ceiling the run's limit, waits where a run waits at it. */
export function BudgetLine({ name, used, added = 0, ceiling, waits }: { name: string; used: number | undefined; added?: number; ceiling: number; waits?: boolean }) {
  const now = Math.min(100, used ?? 0);
  const more = Math.max(0, Math.min(100 - now, added));
  const over = waits ? t("house.budget.waits") : added > 0 && (used ?? 0) + added > ceiling ? t("house.budget.over", { n: ceiling }) : "";
  return (
    <div class="budget-line">
      <span class="budget-name">{name}</span>
      <svg class="budget-bar" viewBox="0 0 100 10" preserveAspectRatio="none" aria-hidden="true" focusable="false">
        <rect class="budget-used" x="0" y="0" width={now} height="10" />
        <rect class="budget-add" x={now} y="0" width={more} height="10" />
        <rect class="budget-mark" x={ceiling - 0.6} y="0" width="1.2" height="10" />
      </svg>
      <span class="budget-words">
        {used === undefined ? t("house.budget.unknown") : t("house.budget.used", { n: used })}
        {added > 0 && <> · {t("house.budget.added", { n: added })}</>}
        {over && <> · <strong>{over}</strong></>}
      </span>
    </div>
  );
}
