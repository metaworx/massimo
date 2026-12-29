// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/stamp.tsx
 *
 * A stay's start or end as a date and a time, each its own field, in its
 * apartment's local time, which the page sends as typed ("2026-12-24T15:00")
 * with no zone arithmetic: for the apartment's stay form and the invitation
 * card (AP Apartments v1.4, D51-E).
 */

import type { Ref } from "preact";
import { Field, halfTyped } from "./field";

/** The times a stay's form starts with, so that a changeover day has two guests (D44-A). */
export const DEFAULT_START = "15:00";
export const DEFAULT_END = "11:00";

/**
 * nowIn is the local date-time of now in the time zone, as stampOf gives one,
 * to compare the two as text; "", before every date, for a zone the browser
 * does not know: the server judges those dates.
 */
export function nowIn(zone: string): string {
  let parts: Intl.DateTimeFormatPart[];
  try {
    parts = new Intl.DateTimeFormat("en-CA", { timeZone: zone, hourCycle: "h23", year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit" }).formatToParts(new Date());
  } catch {
    return "";
  }
  const of = (type: Intl.DateTimeFormatPartTypes) => parts.find((p) => p.type === type)?.value || "";
  return of("year") + "-" + of("month") + "-" + of("day") + "T" + of("hour") + ":" + of("minute");
}

/**
 * stampOf is the local date-time of a date and a time as typed, null for no
 * date; a date or a time half typed, or a date whose time is cleared, is a
 * mistake: bad is the field to change, never sent as none.
 */
export function stampOf(date: string, time: string, dateEl: HTMLInputElement | null, timeEl: HTMLInputElement | null): { local: string | null } | { bad: HTMLInputElement | null } {
  if (halfTyped(dateEl) || (date !== "" && (time === "" || halfTyped(timeEl)))) return { bad: halfTyped(dateEl) || !date ? dateEl : timeEl };
  return { local: date ? date + "T" + time : null };
}

/** When is the field row of what (Arrives, Leaves): its date, id-date, and its time, id-time. */
export function When({ what, id, date, time, setDate, setTime, dateRef, timeRef }: {
  what: string;
  id: string;
  date: string;
  time: string;
  setDate: (v: string) => void;
  setTime: (v: string) => void;
  dateRef?: Ref<HTMLInputElement>;
  timeRef?: Ref<HTMLInputElement>;
}) {
  return (
    <Field label={what} id={id + "-date"} wide>
      <span class="inline stay-when">
        <input ref={dateRef} type="date" id={id + "-date"} name={id + "-date"} value={date} aria-label={t("apartments.stayDate", { what })} onInput={(ev) => setDate(ev.currentTarget.value)} />
        <input ref={timeRef} type="time" id={id + "-time"} name={id + "-time"} value={time} aria-label={t("apartments.stayTime", { what })} onInput={(ev) => setTime(ev.currentTarget.value)} />
      </span>
    </Field>
  );
}
