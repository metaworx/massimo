// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/model/zone.ts
 *
 * A Cube's time-zone rules where they differ from a zone (the API's
 * time_zone_mismatch, of a Cube and of an apartment) in words, for the
 * Cube's panel and the apartment's form (AP Apartments v1.6, D75-A), and
 * a rule as the Cube's facts show it. The dates come from the server as
 * local times of that zone: the page does no zone arithmetic with them.
 */

import type { TimeZoneRule } from "../api";
import { durationLabel } from "../shared/duration";
import { fmtLocal } from "../shared/time";

/** What both time_zone_mismatch fields say of the difference. */
export interface ZoneDifference {
  from: string;
  from_local: string;
  until?: string;
  ahead_s: number;
}

/** Who says it: the Cube's panel of "this Cube", the apartment's form of the Cube by name. */
type Voice = "cube" | "apartment";

const KEYS = {
  cube: {
    ahead: { later: "cubes.zoneAheadLater", open: "cubes.zoneAheadOpen", now: "cubes.zoneAheadNow" },
    behind: { later: "cubes.zoneBehindLater", open: "cubes.zoneBehindOpen", now: "cubes.zoneBehindNow" },
  },
  apartment: {
    ahead: { later: "apartments.zoneAheadLater", open: "apartments.zoneAheadOpen", now: "apartments.zoneAheadNow" },
    behind: { later: "apartments.zoneBehindLater", open: "apartments.zoneBehindOpen", now: "apartments.zoneBehindNow" },
  },
};

/** minutes is a duration in seconds as the page names it, to whole minutes. */
function minutes(sec: number): string {
  return durationLabel(Math.round(Math.abs(sec) / 60) * 60);
}

/**
 * zoneDifference says how the Cube's clock will be, or is, off from the
 * zone: now where the difference began not after the page's minute, else
 * from when and, where it ends, for how long. cube is the Cube's name,
 * for the voice that names it.
 */
export function zoneDifference(voice: Voice, m: ZoneDifference, zone: string, cube = ""): string {
  const keys = KEYS[voice][m.ahead_s > 0 ? "ahead" : "behind"];
  const args = { by: minutes(m.ahead_s), zone, cube };
  if (Math.floor(Date.parse(m.from) / 60000) <= Math.floor(Date.now() / 60000)) return t(keys.now, args);
  const from = fmtLocal(m.from_local);
  if (!m.until) return t(keys.open, { ...args, from });
  return t(keys.later, { ...args, from, span: minutes((Date.parse(m.until) - Date.parse(m.from)) / 1000) });
}

/** shiftText is a Cube's clock moving by shift seconds, as a duration. */
export function shiftText(shift: number): string {
  return minutes(shift);
}

/** offsetText is an offset from UTC in seconds as "UTC+2" or "UTC+5:30". */
function offsetText(sec: number): string {
  const min = Math.round(Math.abs(sec) / 60);
  const rest = min % 60;
  return "UTC" + (sec < 0 ? "-" : "+") + Math.floor(min / 60) + (rest ? ":" + String(rest).padStart(2, "0") : "");
}

/** inLanguage is the name of a month or a weekday in the page's language, of a date of UTC. */
function inLanguage(options: Intl.DateTimeFormatOptions, ms: number): string {
  return new Intl.DateTimeFormat(i18n.lang, { ...options, timeZone: "UTC" }).format(ms);
}

/** ruleText is a rule that begins: the last such weekday of its month at its hour. */
function ruleText(key: string, r: TimeZoneRule): string {
  return t(key, {
    // 2023-01-01 is a Sunday, the weekday 0
    weekday: inLanguage({ weekday: "long" }, Date.UTC(2023, 0, 1 + (r.weekday || 0))),
    month: inLanguage({ month: "long" }, Date.UTC(2023, (r.month || 1) - 1, 1)),
    time: String(r.hour || 0).padStart(2, "0") + ":00",
    name: r.name || "",
    offset: offsetText(r.offset_seconds || 0),
  });
}

/**
 * ruleLines are a Cube's two time-zone rules as lines, summer's first, or
 * one line of winter's where it has no summer time: both offsets the same,
 * or a rule that names no month, whichever of the two (CubeConfig.Offset,
 * app.js cubeOffset).
 */
export function ruleLines(winter: TimeZoneRule, summer: TimeZoneRule): string[] {
  if (!winter.month || !summer.month || winter.offset_seconds === summer.offset_seconds) {
    return [t("cubes.ruleNone", { name: winter.name || "", offset: offsetText(winter.offset_seconds || 0) })];
  }
  return [ruleText("cubes.ruleSummer", summer), ruleText("cubes.ruleWinter", winter)];
}
