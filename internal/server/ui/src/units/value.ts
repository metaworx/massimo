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
import { byteLength } from "../shared/name";

/** The most bytes a text holds (internal/units). */
export const TEXT_BYTES = 256;

/** What a value to be sent is held to, a field's and an action's parameter alike. */
export type Spec = Pick<UnitField, "type" | "min" | "max" | "step" | "options">;

/**
 * refusal is why the text of a control is no value to send, as CheckSet of
 * internal/units/set.go judges it (a step counted from min, else from 0, to
 * within a millionth of a step): the words of the field's limit, "" for a
 * value that may be sent, null for one that is only missing, which says
 * nothing. half says that the browser holds a number or a date half typed.
 */
export function refusal(s: Spec, text: string, half: boolean): string | null {
  if (half) return t("heatunit.half");
  if (s.type === "text") return byteLength(text) > TEXT_BYTES ? t("heatunit.long", { n: TEXT_BYTES }) : "";
  if (text === "") return null;
  // an option a new description dropped is none of the choices any more
  if (s.type === "enum" && !s.options?.some((o) => o.value === text)) return t("err.unit_value_invalid.option");
  if (s.type !== "number") return "";
  const n = Number(text);
  if (!Number.isFinite(n)) return t("heatunit.half");
  if (s.min !== undefined && n < s.min) return t("heatunit.min", { min: fmtNum(s.min, decimals(s.min)) });
  if (s.max !== undefined && n > s.max) return t("heatunit.max", { max: fmtNum(s.max, decimals(s.max)) });
  if (s.step !== undefined) {
    const q = (n - (s.min ?? 0)) / s.step;
    if (!(Math.abs(q - Math.round(q)) <= 1e-6)) return t("heatunit.step", { step: fmtNum(s.step, decimals(s.step)) });
  }
  return "";
}

/** toValue is the text of a control as the type's JSON value. */
export function toValue(type: UnitField["type"], text: string): unknown {
  return type === "number" ? Number(text) : text;
}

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
