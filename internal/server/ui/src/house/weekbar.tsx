// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/weekbar.tsx
 *
 * A day of a week programme as a short bar: its segments as long as their
 * times, each with its temperature where it has the room, on one colour
 * scale for every bar. Drawn by attributes (no style), and hidden from a
 * screen reader, which reads the words beside it (dayText).
 */

import type { SwitchPoint } from "../api";
import { valueText } from "./words";

/** minutesOf are the minutes of "HH:MM" since midnight. */
function minutesOf(until: string | undefined): number {
  const [h, m] = (until || "24:00").split(":").map(Number);
  return h * 60 + m;
}

/** How warm a temperature is on the one scale, 0 to 1. */
const warm = (temp: number) => Math.max(0, Math.min(1, (temp - 10) / 14));

/** The shortest segment that says its temperature, in minutes. */
const LABELLED = 300;

/** label is a temperature as short as a bar takes it, OFF for 4.5 °C. */
const label = (temp: number) => (temp === 4.5 ? t("temp.off") : fmtNum(temp, temp % 1 ? 1 : 0) + "°");

/** dayText is a day's programme in words. */
export function dayText(points: SwitchPoint[] | undefined): string {
  return points ? valueText("program.monday", points) : "?";
}

/** DayBar is the bar of a day. */
export function DayBar({ points, cls }: { points: SwitchPoint[] | undefined; cls?: string }) {
  let start = 0;
  return (
    <svg class={cls ? "week-bar " + cls : "week-bar"} aria-hidden="true" focusable="false">
      {(points || []).map((p) => {
        const from = start;
        start = minutesOf(p.until);
        const x = (from / 1440) * 100;
        const width = ((start - from) / 1440) * 100;
        return (
          <g key={p.until}>
            <rect class="week-seg" x={x + "%"} width={width + "%"} y="0" height="100%" fill-opacity={(0.1 + 0.5 * warm(p.temp ?? 0)).toFixed(2)} />
            {start - from >= LABELLED && <text class="week-temp" x={x + width / 2 + "%"} y="50%">{label(p.temp ?? 0)}</text>}
          </g>
        );
      })}
    </svg>
  );
}
