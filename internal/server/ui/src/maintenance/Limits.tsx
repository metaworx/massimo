// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/maintenance/Limits.tsx
 *
 * Maintenance → Limits as a part (AP ServerLimits), built once and
 * updated in place, for a holder of settings: how long a window may stay
 * open before its sign warns, and before it alerts (Block 1); how long a
 * radiator and a wall thermostat may report nothing new before they count
 * as stale, and how long the log keeps the Cubes' events (Block 2); how
 * long the audit keeps its rows and the server its finished commands
 * (AP ServerLimits v1.1, Block 6, D10-A), the audit's for who may read it
 * (audit). Each
 * is the shared list of steps saved at once (StepSelect, AP ServerLimits
 * v1.1, D14-A), as the Cube intervals are: its first choice the server's
 * default, named with its value and sent as null, a stored value that is
 * no step listed as itself, a line under it saying what it does, and
 * under that how its last change went, "Saved:" with the value, which
 * goes after a few seconds, or a refusal in the page's language. The
 * steps the server would refuse are listed but off, by the other limit's
 * value in effect, equal allowed, so that the alert never comes before
 * the warning (D4-A). A threshold a flag fixes for the run (-stale-after)
 * is read-only, its line naming the flag. A shorter time for the log,
 * the audit or the finished commands asks first in its row, since the
 * entries it removes go at once (D7-A), each row's question its own,
 * and Forever or a longer one is saved at once. The focus stays on the
 * list while it asks, so that the arrow keys move on through the choices, each of which
 * a closed list takes at once in Chromium off the Mac: the question
 * follows the choice, a choice that shortens nothing takes it back, Tab
 * reaches Cancel and Shorten, Escape is Cancel; Shorten waits, off, while
 * the row's save of an earlier choice runs. Its store takes the question
 * back where a read or a save leaves its choice shortening nothing, and
 * a row the card stops drawing takes its own with it.
 */

import { useEffect } from "preact/hooks";
import { daysLabel, durationLabel } from "../shared/duration";
import { useLook } from "../shared/look";
import { can } from "../shared/me";
import { StepSelect } from "../shared/steps";
import { LIMITS, type LimitSetting, limitAsk, limitLine, limitLowers, limitRefused, limitValue, saveLimit, settings } from "./store";

/** limitLabel is a limit's value as its list names it (duration.ts): the log's 0 Forever. */
function limitLabel(lim: LimitSetting, n: number): string {
  return lim.days ? daysLabel(n, t("limits.forever")) : durationLabel(n);
}

/** limitHint is the line under a row: what it does, and where a flag fixes it for the run, the flag and its value. */
function limitHint(lim: LimitSetting): string {
  const v = settings.limits[lim.key];
  const what = t(lim.hint);
  if (!v || !v.fixed_by) return what;
  const fixed = t("maint.intervalFixed", { by: v.fixed_by, value: limitLabel(lim, limitValue(lim, v.in_effect)) });
  return what + " " + fixed.replace(/\.\.$/, "."); // a unit that ends in a full stop ("2 Min.") ends the sentence too
}

/**
 * LimitRow is one limit on the shared list of steps: each step the
 * server would refuse off; its own question where a choice shortens
 * it, naming the time, which goes with the row where the card stops
 * drawing it (who is in has lost what it needs), so that the row does
 * not come back asking.
 */
function LimitRow({ lim }: { lim: LimitSetting }) {
  useLook();
  const held = limitAsk(lim.key);
  const asks = lim.asks;
  const ask = held && asks ? { held, when: (n: number | null) => limitLowers(lim, n), text: (value: string) => t(asks, { value }), yes: t("limits.keepShorten"), kind: "warning" as const } : undefined;
  useEffect(() => () => {
    if (held) Object.assign(held, { asking: false, choice: "" });
  }, [held]);
  return (
    <StepSelect id={lim.id} title={t(lim.title)} cls="limit-row needs-settings" setting={settings.limits[lim.key] || null}
      read={(text) => limitValue(lim, text)} steps={lim.steps} kind={lim.days ? "days" : "duration"} zero={lim.days ? t("limits.forever") : undefined}
      allowed={(n) => !limitRefused(lim, n)} hint={limitHint(lim)} save={(n) => saveLimit(lim, n)} line={limitLine(lim)}
      failed={(error) => t("limits.failed", { error })} ask={ask} />
  );
}

/** Limits is the card's body: its rows in their order, each for who holds what it needs besides settings (the audit's days: audit). */
export function Limits() {
  useLook();
  return <>{LIMITS.filter((lim) => !lim.needs || can(lim.needs)).map((lim) => <LimitRow key={lim.key} lim={lim} />)}</>;
}
