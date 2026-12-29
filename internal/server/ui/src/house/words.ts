// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/words.ts
 *
 * A run's fields and values in the page's words: a setting's name, its
 * value, a week programme's day, the state of a room.
 */

import type { RunState } from "../api";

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

/** valueText is a field's value, "?" for one the Cube does not say. */
export function valueText(field: string, v: unknown): string {
  if (v === null || v === undefined) return "?";
  if (field.startsWith(DAY)) return (v as { temp: number; until: string }[]).map((p) => fmtTemp(p.temp) + " → " + p.until).join(", ");
  if (typeof v === "boolean") return t(v ? "house.on" : "house.off");
  if (field === "decalc_day") return t("day." + String(v));
  if (field === "decalc_hour") return v + ":00";
  if (field.endsWith("_minutes")) return v + " " + t("unit.minutes");
  if (field.endsWith("_pct")) return v + " %";
  return fmtTemp(v as number);
}

/** The badge kind of a room's state; its word is the state, the mark and colour add to it. */
export const STATE_KIND: Record<RunState, string> = {
  waiting: "mode", sending: "mode", sent: "mode", confirmed: "ok", unconfirmed: "warn", partial: "warn", failed: "bad", skipped: "warn", unsent: "warn", unknown: "warn",
};
