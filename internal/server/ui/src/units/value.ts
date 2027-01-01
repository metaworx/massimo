// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/units/value.ts
 *
 * A unit field's value as the card shows it (AP HeatSource v1.3, Block 6):
 * an enum by its option's label, a number with the decimals it has, at most
 * six, and its unit, a bool as On or Off, a date in the page's language with
 * the day kept west of UTC too.
 */

import type { UnitField, UnitOption } from "../api";

/** What is shown where there is no value. */
export const NO_VALUE = "–";

/** decimals counts a number's decimals, at most six, so that 7.300000000000001 reads 7.3. */
function decimals(v: number): number {
  const s = String(Number(v.toFixed(6)));
  const dot = s.indexOf(".");
  return dot < 0 || s.includes("e") ? 0 : s.length - dot - 1;
}

/** fmtUnitDate is a date (YYYY-MM-DD) as the day it names, in the page's language. */
export function fmtUnitDate(v: string): string {
  const d = new Date(v + "T00:00:00Z");
  if (isNaN(d.getTime())) return v;
  return new Intl.DateTimeFormat(i18n.lang, { year: "numeric", month: "2-digit", day: "2-digit", timeZone: "UTC" }).format(d);
}

/** optionLabel is the label of an enum's value, the value itself where it is none of the options. */
export function optionLabel(options: UnitOption[] | undefined, v: string): string {
  return options?.find((o) => o.value === v)?.label ?? v;
}

/** shownValue is a value as read-only text. */
export function shownValue(f: UnitField, v: unknown): string {
  if (v === undefined || v === null) return NO_VALUE;
  switch (f.type) {
    case "enum":
      return optionLabel(f.options, String(v));
    case "number":
      return typeof v === "number" ? fmtNum(v, decimals(v)) + (f.unit ? " " + f.unit : "") : String(v);
    case "bool":
      return t(v ? "heatunit.on" : "heatunit.off");
    case "date":
      return fmtUnitDate(String(v));
    default:
      return String(v);
  }
}
