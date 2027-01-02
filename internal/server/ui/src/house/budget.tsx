// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/budget.tsx
 *
 * A Cube's radio budget: a bar with the used share, the share to be added
 * and the ceiling's mark, and the same in words. The bar is decoration,
 * drawn by attributes; the words carry it all. And the budget strip of a
 * page of the house-wide settings, which stays at the window's top: a line
 * per Cube shown and per Cube with a choice or a run.
 */

import { useLook } from "../shared/look";
import { inOrder } from "../shared/order";
import { CEILING, usedPct, useSharedPlan } from "../shared/runcost";
import { requestOf, unsent } from "../shared/runselection";
import { isLive, liveSerials, runOf } from "../shared/runs";

/** BudgetLine is a Cube's budget: used and added, in percent, ceiling the run's limit, waits where a run waits at it. */
export function BudgetLine({ name, used, added = 0, ceiling, waits }: { name?: string; used: number | undefined; added?: number; ceiling: number; waits?: boolean }) {
  useLook();
  const now = Math.min(100, used ?? 0);
  const more = Math.max(0, Math.min(100 - now, added));
  const over = waits ? t("house.budget.waits") : added > 0 && (used ?? 0) + added > ceiling ? t("house.budget.over", { n: ceiling }) : "";
  return (
    <div class="budget-line">
      {name && <span class="budget-name">{name}</span>}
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

/** CubeLine is a Cube's line of the strip: what its choices would add, as the server plans them. */
function CubeLine({ serial }: { serial: string }) {
  useLook();
  const run = runOf(serial);
  const { plan } = useSharedPlan(serial, requestOf(serial));
  const waits = isLive(run) && run?.state === "waiting" && run.why === "budget";
  // As the review does: the server's estimate is newer than the Cube's last report, except while a run goes on.
  const reported = usedPct(serial);
  const used = reported === undefined || isLive(run) ? reported : plan?.duty_cycle_pct ?? reported;
  return (
    <BudgetLine name={cubeName(serial)} used={used} added={plan?.cost_pct} ceiling={plan?.ceiling_pct ?? run?.ceiling_pct ?? CEILING} waits={waits} />
  );
}

/**
 * BudgetStrip is the strip, shown being the serial numbers of the Cubes the
 * page shows. In a narrow window only the Cubes with a choice or a run stay
 * at the top; the others' lines scroll away above them.
 */
export function BudgetStrip({ shown, narrow }: { shown: string[]; narrow?: boolean }) {
  useLook();
  const busy = [...unsent().map((c) => c.serial), ...liveSerials()];
  const serials = inOrder([...new Set([...shown, ...busy])]);
  if (!serials.length) return null;
  const quiet = narrow ? serials.filter((s) => !busy.includes(s)) : [];
  const stuck = serials.filter((s) => !quiet.includes(s));
  const title = t("house.budget.title", { n: CEILING });
  const lines = (list: string[]) => list.map((s) => <CubeLine key={s} serial={s} />);
  return (
    <>
      {!!quiet.length && (
        <section class="budget-quiet" aria-label={title}>
          <p class="muted small">{title}</p>
          {lines(quiet)}
        </section>
      )}
      {!!stuck.length && (
        <section class="budget-strip" aria-label={title}>
          {!quiet.length && <p class="muted small">{title}</p>}
          {lines(stuck)}
        </section>
      )}
    </>
  );
}
