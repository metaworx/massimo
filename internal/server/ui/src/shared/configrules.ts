// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/configrules.ts
 *
 * The range and step of each number setting of a thermostat, as the server
 * checks them (configRequest.validate, internal/server/config_api.go), for
 * the room's configuration (rooms/) and the page Room settings (house/). The
 * minimum may not be above the maximum: the server's one rule between
 * settings (config_min_above_max).
 */

/** A setting's range and step. */
export interface Rule {
  min: number;
  max: number;
  step: number;
}

/** ruleOf is the rule of a number setting by its API name, undefined for another. */
export function ruleOf(field: string): Rule | undefined {
  switch (field) {
    case "comfort_temp":
    case "eco_temp":
    case "window_open_temp":
    case "max_setpoint":
    case "min_setpoint":
      return { min: MIN_TEMP, max: MAX_TEMP, step: STEP };
    case "temp_offset":
      return { min: -3.5, max: 3.5, step: 0.5 };
    case "window_open_minutes":
      return { min: 0, max: 60, step: 5 };
    // the server takes 0 to 30, and 60
    case "boost_minutes":
      return { min: 0, max: 60, step: 5 };
    case "boost_valve_pct":
      return { min: 0, max: 100, step: 5 };
    case "decalc_hour":
      return { min: 0, max: 23, step: 1 };
    case "max_valve_pct":
    case "valve_offset_pct":
      return { min: 0, max: 100, step: 1 };
  }
}

/** rule is ruleOf for a field known to have one, for a field's min, max and step. */
export const rule = (field: string) => ruleOf(field) as Rule;

/** fits says whether v is a value the server takes for the setting. */
export function fits(field: string, v: number): boolean {
  const r = ruleOf(field);
  if (!r || !Number.isFinite(v)) return false;
  if (field === "boost_minutes" && v > 30) return v === 60;
  return v >= r.min && v <= r.max && Number.isInteger((v - r.min) / r.step);
}
