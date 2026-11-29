// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/duration.ts
 *
 * How long a setting lasts, as a list of steps names it (AP ServerLimits
 * v1.1, D13-A): one rule for the Maintenance page's lists, in the page's
 * short units (fmtUnit of app.js, the browser's own short forms). A
 * duration reads in seconds under a minute, in minutes under an hour, in
 * hours up to and including 48 hours, in days up to 366 days and in
 * years beyond; a value not whole in its unit, which only the API sets,
 * takes the units below it ("1 hr, 30 min", "2 days, 2 hr"). A count of
 * days reads in days up to 366, then in years ("2 yrs"). 0 is the row's
 * own word (Off, Forever). A duration as the API writes it ("1h30m"),
 * read, and named by the same rule: a refusal's durations too, which
 * app.js' refusalText names through MassimoParts.apiDuration.
 */

/** The units a label is made of, the largest first, each in seconds. */
const UNITS: [unit: string, sec: number][] = [["year", 365 * 86400], ["day", 86400], ["hour", 3600], ["minute", 60], ["second", 1]];

/** HOURS_UP_TO is the longest duration read in hours, in seconds: 48 hours. */
const HOURS_UP_TO = 48 * 3600;

/** DAYS_UP_TO is the most days read in days, a duration's and a count of days': 366. */
const DAYS_UP_TO = 366;

/**
 * spelt is n in the units from UNITS[from] down, each that is not 0,
 * joined by commas: the largest unit, then what is left of it in the
 * next ones.
 */
function spelt(n: number, from: number): string {
  const parts: string[] = [];
  let rest = n;
  for (const [unit, size] of UNITS.slice(from)) {
    const k = Math.floor(rest / size);
    if (k) parts.push(fmtUnit(k, unit)); // app.js
    rest -= k * size;
  }
  return parts.join(", ");
}

/**
 * durationLabel is a duration in seconds as a list names it: "10 sec",
 * "30 min", "24 hr", "48 hr", "2 days, 2 hr", "7 days"; zero for 0, the
 * row's word (Off), "0 sec" without one; "–" for no number.
 */
export function durationLabel(sec: number, zero?: string): string {
  if (isNaN(sec)) return "–";
  if (sec === 0) return zero ?? fmtUnit(0, "second");
  const from = sec < 60 ? 4 : sec < 3600 ? 3 : sec <= HOURS_UP_TO ? 2 : sec <= DAYS_UP_TO * 86400 ? 1 : 0;
  return spelt(sec, from);
}

/**
 * daysLabel is a count of days as a list names it: "14 days", "365
 * days", "2 yrs", "1 yr, 35 days"; zero for 0, the row's word (Forever),
 * "0 days" without one; "–" for no number.
 */
export function daysLabel(days: number, zero?: string): string {
  if (isNaN(days)) return "–";
  if (days === 0) return zero ?? fmtUnit(0, "day");
  if (days <= DAYS_UP_TO) return fmtUnit(days, "day");
  return spelt(days * 86400, 0);
}

/**
 * parseGoDuration is a duration as the API writes it (10s, 1m30s, 6h, 0)
 * in seconds; NaN for anything else.
 */
export function parseGoDuration(text: string | undefined): number {
  const s = String(text || "").trim();
  if (s === "0") return 0;
  if (!s) return NaN;
  const units: Record<string, number> = { h: 3600, m: 60, s: 1 };
  const part = /^(\d+(?:\.\d+)?)(h|m|s)/;
  let sec = 0;
  let rest = s;
  while (rest) {
    const m = part.exec(rest);
    if (!m) return NaN;
    sec += Number(m[1]) * units[m[2]];
    rest = rest.slice(m[0].length);
  }
  return Math.round(sec);
}

/**
 * apiDurationLabel is a duration as the API writes it ("2m", "1h30m")
 * named as a list names it ("2 min", "1 hr, 30 min"); a text that is no
 * such duration as it is (MassimoParts.apiDuration: a refusal's
 * durations, app.js refusalText).
 */
export function apiDurationLabel(text: string): string {
  const sec = parseGoDuration(text);
  return isNaN(sec) ? text : durationLabel(sec);
}
