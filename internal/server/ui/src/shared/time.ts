// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/time.ts
 *
 * A DateTime's value ("YYYY-MM-DDTHH:MM", the browser's time) and the
 * API's time as each other: for a field that shows a stored end and sends
 * it (a user's end), whose draft compares the minute the field holds.
 * Moved from users.js with System settings → Users (AP UiParts, Block
 * 10); apiUntil, the API's form of a holiday's end, is model/room.ts'. An API time as date and time, fmtWhen, moved from backup.js
 * with Backup and restore; the notifications' card reads it too. An API
 * time as a date alone, fmtDate. And how long a message stays: the time
 * reading it takes (autoMs, AP UiCleanup, D68-J), for a result line and a
 * message at the page's foot alike, at the speed the user chose.
 */

import { CHARS_PER_SECOND, READING_LEAST_MS, READING_MOST_MS } from "./toastconst";

/** How fast a user reads, My settings' "Reading speed". */
export type ReadingSpeed = keyof typeof CHARS_PER_SECOND;

/** The user's reading speed, medium until the web page says where to read it (speedHost): the apps' connect page has no settings. */
let speed: () => ReadingSpeed = () => "medium";

/** speedHost registers where the user's reading speed is read (the web page's index.ts). */
export function speedHost(read: () => ReadingSpeed): void {
  speed = read;
}

/**
 * autoMs is how long reading text takes, in ms: its characters divided by
 * the reading speed, in proportion, at least 2 s and at most 15 s. The
 * speed is read now: a change of it touches what is timed afterwards.
 */
export function autoMs(text: string): number {
  const ms = ([...text].length * 1000) / CHARS_PER_SECOND[speed()];
  return Math.min(READING_MOST_MS, Math.max(READING_LEAST_MS, ms));
}

/** msOf is how many milliseconds a text stays for timeout: -1 its reading time (autoMs), 0 no end, else timeout. */
export function msOf(timeout: number, text: string): number {
  return timeout === -1 ? autoMs(text) : timeout;
}

/** localOf is an API time as a DateTime's value, "" for none (localDateTimeValue of app.js). */
export function localOf(iso: string | null | undefined): string {
  const ms = Date.parse(iso || "");
  return isNaN(ms) ? "" : localDateTimeValue(new Date(ms));
}

/** isoOf is a DateTime's value as an API time, null where it is empty or no time. */
export function isoOf(local: string): string | null {
  if (!local) return null;
  const d = new Date(local);
  return isNaN(d.getTime()) ? null : d.toISOString();
}

/** fmtWhen is an API time as date and time, in the page's language, the hour of 24. */
export function fmtWhen(iso: string): string {
  return new Intl.DateTimeFormat(i18n.lang, { year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", hour12: false })
    .format(new Date(iso));
}

/**
 * fmtLocal is a stay's local date-time (YYYY-MM-DDTHH:MM, in the zone of its
 * apartment) as date and time, in the page's language, the hour of 24: the
 * digits as they are, shifted by no zone of the browser's or the server's.
 */
export function fmtLocal(local: string): string {
  const d = new Date(local.length === 16 ? local + ":00Z" : local + "Z");
  if (isNaN(d.getTime())) return local;
  return new Intl.DateTimeFormat(i18n.lang, { year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", hourCycle: "h23", timeZone: "UTC" }).format(d);
}

/** fmtDate is an API time as a date with its year, no time, in the page's language. */
export function fmtDate(iso: string): string {
  return new Intl.DateTimeFormat(i18n.lang, { year: "numeric", month: "2-digit", day: "2-digit" }).format(new Date(iso));
}

/** fmtShortTime is an instant (ms) as day, month and time, in the page's language, the hour of 24; the plain scripts reach it as MassimoParts.fmtShortTime. */
export function fmtShortTime(ms: number): string {
  return new Intl.DateTimeFormat(i18n.lang, { day: "2-digit", month: "2-digit", hour: "2-digit", minute: "2-digit", hour12: false }).format(new Date(ms));
}

/**
 * fmtServerClock is an API time as the server's clock reads it: at the
 * offset the time carries (Z for none), which the server writes in its
 * own zone, in the page's language, the hour of 24; "" for no time.
 */
export function fmtServerClock(iso: string): string {
  const ms = Date.parse(iso || "");
  if (isNaN(ms)) return "";
  const m = /([+-])(\d\d):(\d\d)$/.exec(iso);
  const offset = m ? (m[1] === "-" ? -1 : 1) * (Number(m[2]) * 60 + Number(m[3])) : 0;
  return new Intl.DateTimeFormat(i18n.lang, { year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", hour12: false, timeZone: "UTC" })
    .format(new Date(ms + offset * 60000));
}
