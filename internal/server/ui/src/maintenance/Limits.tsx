// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/maintenance/Limits.tsx
 *
 * Maintenance → Limits as a part (AP ServerLimits), built once and
 * updated in place, for a holder of settings: how long a window may stay
 * open before its sign warns, and before it alerts (Block 1); how long a
 * radiator and a wall thermostat may report nothing new before they count
 * as stale, and how long the log keeps the Cubes' events (Block 2). Each
 * is the shared list of steps saved at once (StepSelect, AP ServerLimits
 * v1.1, D14-A), as the Cube intervals are: its first choice the server's
 * default, named with its value and sent as null, a stored value that is
 * no step listed as itself, a line under it saying what it does, and
 * under that how its last change went, "Saved:" with the value, which
 * goes after a few seconds, or a refusal in the page's language. The
 * steps the server would refuse are listed but off, by the other limit's
 * value in effect, equal allowed, so that the alert never comes before
 * the warning (D4-A). A threshold a flag fixes for the run (-stale-after)
 * is read-only, its line naming the flag; a shorter log asks first in
 * the row, since the entries it removes go at once (D7-A), and Forever or
 * a longer one is saved at once. The focus stays on the list while it
 * asks, so that the arrow keys move on through the choices, each of which
 * a closed list takes at once in Chromium off the Mac: the question
 * follows the choice, a choice that shortens nothing takes it back, Tab
 * reaches Cancel and Shorten, Escape is Cancel; Shorten waits, off, while
 * the row's save of an earlier choice runs. Its store takes the question
 * back where a read or a save leaves its choice shortening nothing.
 */

import { daysLabel, durationLabel } from "../shared/duration";
import { useLook } from "../shared/look";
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
 * server would refuse off; the log's question where a choice shortens
 * it, naming the time.
 */
function LimitRow({ lim }: { lim: LimitSetting }) {
  useLook();
  const ask = lim.asksLower ? { held: limitAsk, when: (n: number | null) => limitLowers(lim, n), text: (value: string) => t("limits.keepAsk", { value }), yes: t("limits.keepShorten") } : undefined;
  return (
    <StepSelect id={lim.id} title={t(lim.title)} cls="limit-row needs-settings" setting={settings.limits[lim.key] || null}
      read={(text) => limitValue(lim, text)} steps={lim.steps} kind={lim.days ? "days" : "duration"} zero={lim.days ? t("limits.forever") : undefined}
      allowed={(n) => !limitRefused(lim, n)} hint={limitHint(lim)} save={(n) => saveLimit(lim, n)} line={limitLine(lim)}
      failed={(error) => t("limits.failed", { error })} ask={ask} />
  );
}

/** Limits is the card's body: its rows in their order. */
export function Limits() {
  useLook();
  return <>{LIMITS.map((lim) => <LimitRow key={lim.key} lim={lim} />)}</>;
}
