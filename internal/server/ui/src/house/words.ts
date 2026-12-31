// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/words.ts
 *
 * A run's fields and values in the page's words: a setting's name, its
 * value, a week programme's day, the state of a room.
 */

import type { RunState } from "../api";
import { fmtSetpoint } from "../shared/setpoint";

/** The text key of each setting's name; a week programme's day is named by the day. */
const FIELD_KEYS: Record<string, string> = {
  comfort_temp: "cfg.comfort",
  eco_temp: "cfg.eco",
  window_open_temp: "cfg.windowTemp",
  window_open_minutes: "cfg.windowMinutes",
  max_setpoint: "cfg.maxTemp",
  min_setpoint: "cfg.minTemp",
  temp_offset: "cfg.tempOffset",
  boost_minutes: "cfg.boostMinutes",
  boost_valve_pct: "cfg.boostValve",
  decalc_day: "house.decalcDay",
  decalc_hour: "house.decalcHour",
  max_valve_pct: "cfg.maxValve",
  valve_offset_pct: "cfg.valveOffset",
  display_actual: "cfg.displayActual",
  locked: "house.keyLock",
};

/** The prefix of a week programme's day among the fields. */
const DAY = "program.";

/** fieldName is a field's name. */
export function fieldName(field: string): string {
  return field.startsWith(DAY) ? t("day." + field.slice(DAY.length)) : t(FIELD_KEYS[field] || field);
}

/** The days in the order a week is read. */
const WEEK = ["monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"];

/** A line of a list of changes: a setting, or the days that change alike (days, as day keys or "from–to" runs). */
export interface Line {
  field: string;
  old?: unknown;
  new: unknown;
  days?: string[];
}

/** runs joins three or more days in a row into "from–to". */
function runs(days: string[]): string[] {
  const out: string[] = [];
  let i = 0;
  while (i < days.length) {
    let j = i;
    while (j + 1 < days.length && WEEK.indexOf(days[j + 1]) === WEEK.indexOf(days[j]) + 1) j++;
    if (j - i >= 2) out.push(days[i] + "–" + days[j]);
    else out.push(...days.slice(i, j + 1));
    i = j + 1;
  }
  return out;
}

/** dayName is a day's short name, or a run's two. */
export function dayName(days: string): string {
  return days.split("–").map((d) => t("dayShort." + d)).join("–");
}

/** lines are the changes as listed: the days with the same old and the same new programme in one line, in the week's order, after the settings. */
export function lines(changes: { field: string; old?: unknown; new: unknown }[]): Line[] {
  const out: Line[] = changes.filter((c) => !c.field.startsWith(DAY));
  const days = new Map<string, Line & { days: string[] }>();
  const of = (c: { field: string }) => WEEK.indexOf(c.field.slice(DAY.length));
  for (const c of changes.filter((c) => c.field.startsWith(DAY)).sort((a, b) => of(a) - of(b))) {
    const key = JSON.stringify([c.old, c.new]);
    let line = days.get(key);
    if (!line) days.set(key, line = { ...c, days: [] });
    line.days.push(c.field.slice(DAY.length));
  }
  return [...out, ...[...days.values()].map((l) => ({ ...l, days: runs(l.days) }))];
}

/** fieldNames are the fields' names, the days of a week programme together ("Mon–Sun"). */
export function fieldNames(fields: string[]): string {
  return lines(fields.map((field) => ({ field, new: null }))).map((l) => (l.days ? l.days.map(dayName).join(", ") : fieldName(l.field))).join(", ");
}

/** signed is an offset with its sign. */
const signed = (v: number) => (v > 0 ? "+" : "") + fmtTemp(v);

/** valueText is a field's value in words, for the page Room settings and the review alike; "unknown" for one the Cube does not say. */
export function valueText(field: string, v: unknown): string {
  if (v === null || v === undefined) return t("roomsettings.unknown");
  if (field.startsWith(DAY)) return (v as { temp: number; until: string }[]).map((p) => t("house.tempUntilTime", { temp: fmtSetpoint(p.temp), time: p.until })).join(" · ");
  if (field === "display_actual") return t(v ? "roomsettings.displayMeasured" : "roomsettings.displaySet");
  if (field === "locked") return t(v ? "roomsettings.lockOn" : "roomsettings.lockOff");
  if (field === "decalc_day") return t("day." + String(v));
  if (field === "decalc_hour") return v + ":00";
  if (field === "temp_offset") return signed(v as number);
  if (field.endsWith("_minutes")) return v + " " + t("unit.minutes");
  if (field.endsWith("_pct")) return v + " %";
  return fmtSetpoint(v as number);
}

/** The badge kind of a room's state; its word is the state, the mark and colour add to it. */
export const STATE_KIND: Record<RunState, string> = {
  waiting: "mode", sending: "mode", sent: "mode", confirmed: "ok", unconfirmed: "warn", partial: "warn", failed: "bad", skipped: "warn", unsent: "warn", unknown: "warn",
};
