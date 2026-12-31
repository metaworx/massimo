// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/weeks.ts
 *
 * The week programmes as the page shows them (AP HouseSettings, Block 6): a
 * row per room of a Cube, with the week the server says the room has, the
 * week it will have once what is chosen is sent, and the thermostats that
 * differ from it, each with its own two weeks; the letters that name equal
 * weeks; and what a choice of days puts into the selection. All values are
 * the server's (GET …/config): the page guesses none.
 */

import type { ConfigOverview, OverviewDevice, SwitchPoint, WeekProgram } from "../api";
import { type Choice, choiceOf, choose, discard, isSending, unsent } from "../shared/runselection";

export type DayKey = keyof WeekProgram;

/** The days, Monday first, as the page's editor has them. */
export const days = () => MassimoWeekProgram.DAYS as DayKey[];

/** A week, every day of it known or left out. */
export type Week = Partial<Record<DayKey, SwitchPoint[]>>;

/** What a week is marked with, in words, never by colour alone. */
export type Mark = "outOfDate" | "notReported" | "onItsWay" | "unconfirmed" | "notReread";

/**
 * A thermostat: the week the server says it has, and the one it will have;
 * forRoom the days of it chosen for the room, not for this device alone;
 * chosen says a choice is not sent yet, sending that a run has one.
 */
export interface Thermo {
  rf: string;
  name: string;
  wall: boolean;
  week: Week;
  next: Week;
  forRoom: Week;
  chosen: boolean;
  sending: boolean;
  marks: Mark[];
}

/** A room's row. */
export interface Row {
  serial: string;
  id: number;
  name: string;
  /** The key that tells the row from every other: two Cubes have the same room numbers. */
  key: string;
  /** null where the server gives the room no week. */
  week: Week | null;
  next: Week | null;
  devices: Thermo[];
  /** The thermostats that differ from their room, now or once sent. */
  differing: Thermo[];
  /** A choice of the room's days is not sent yet, or a run has one. */
  chosen: boolean;
  sending: boolean;
  marks: Mark[];
}

/** field is a day's name among the selection's settings. */
export const field = (day: DayKey) => "program." + day;

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/** copyPoints are a day's switch points as the selection keeps and compares them. */
const copyPoints = (points: SwitchPoint[]) => points.map((p) => ({ temp: p.temp, until: p.until }));

const MARKS: Mark[] = ["outOfDate", "notReported", "onItsWay", "unconfirmed", "notReread"];

function marksOf(d: OverviewDevice, awaited: boolean): Mark[] {
  const day = (f: string) => f.startsWith("program.");
  const set: Record<Mark, boolean> = {
    outOfDate: d.out_of_date,
    notReported: d.silent && !d.out_of_date,
    onItsWay: d.pending.some(day),
    unconfirmed: d.unconfirmed.some(day),
    notReread: awaited,
  };
  return MARKS.filter((m) => set[m]);
}

function thermoOf(serial: string, room: number, d: OverviewDevice, name: string, awaited: boolean): Thermo {
  const next: Week = {};
  const forRoom: Week = {};
  let chosen = false;
  let sending = false;
  for (const day of days()) {
    const found = choiceOf(serial, d.rf_address, field(day));
    // a choice made while the device was in another room is not this room's
    const c = found?.room === room ? found : undefined;
    next[day] = c ? (c.value as SwitchPoint[]) : d.program[day];
    if (c) isSending(c) ? sending = true : chosen = true;
    if (c && !c.own) forRoom[day] = next[day];
  }
  return { rf: d.rf_address, name, wall: d.type === "wall_thermostat", week: d.program, next, forRoom, chosen, sending, marks: marksOf(d, awaited) };
}

/** differsOn are the days on which a thermostat differs from its room, now or once sent. */
export function differsOn(row: Row, d: Thermo): DayKey[] {
  return days().filter((day) => !!row.week && (!same(d.week[day], row.week[day]) || !same(d.next[day], row.next?.[day])));
}

/** rowsOf are the Cube's rows, the rooms with a thermostat; awaited are the rooms of a run over, not read since. */
export function rowsOf(serial: string, overview: ConfigOverview, awaited: number[]): Row[] {
  return overview.rooms.flatMap((r) => {
    const own = roomOfCube(serial, r.id);
    const devices = r.devices.map((d) => {
      const known = own?.devices.find((x) => x.rf_address === d.rf_address);
      return thermoOf(serial, r.id, d, known ? deviceName(known) : d.name || d.rf_address, awaited.includes(r.id));
    });
    if (!devices.length) return [];
    const week: Week | null = r.value?.program || null;
    // what the room has once sent: a day chosen for the room, also with a
    // thermostat taken out of that choice; else a day its thermostats all get
    // alike, else what it has now
    const next: Week | null = week && { ...week };
    if (next) {
      for (const day of days()) {
        const chosen = devices.find((d) => d.forRoom[day])?.forRoom[day];
        const first = devices[0].next[day];
        if (chosen) next[day] = chosen;
        else if (devices.every((d) => same(d.next[day], first))) next[day] = first;
      }
    }
    const row: Row = {
      serial,
      id: r.id,
      name: own?.name || r.name,
      key: serial + "-" + r.id,
      week,
      next,
      devices,
      differing: [],
      chosen: devices.some((d) => d.chosen),
      sending: devices.some((d) => d.sending),
      marks: MARKS.filter((m) => devices.some((d) => d.marks.includes(m))),
    };
    row.differing = devices.filter((d) => differsOn(row, d).length > 0);
    return [row];
  });
}

/** differing says whether a row is one of those "Only differences" leaves: a thermostat of its own, or a choice not sent. */
export function differing(row: Row): boolean {
  return row.differing.length > 0 || unsent().some((c) => c.serial === row.serial && c.room === row.id);
}

/** keyOfWeek names a week, the same for equal ones. */
export const keyOfWeek = (week: Week) => JSON.stringify(days().map((d) => week[d] || []));

/** The letters of the weeks: what the rooms have first, in the rows' order, then the thermostats', then what is chosen. */
export function lettersOf(rows: Row[]): Map<string, { letter: string; week: Week }> {
  const out = new Map<string, { letter: string; week: Week }>();
  const add = (week: Week | null) => {
    if (!week) return;
    const key = keyOfWeek(week);
    if (out.has(key)) return;
    const n = out.size;
    const letter = (n < 26 ? "" : String.fromCharCode(64 + Math.floor(n / 26))) + String.fromCharCode(65 + (n % 26));
    out.set(key, { letter, week });
  };
  for (const r of rows) add(r.week);
  for (const r of rows) for (const d of r.differing) add(d.week);
  for (const r of rows) {
    add(r.next);
    for (const d of r.differing) add(d.next);
  }
  return out;
}

/** setDays chooses the days of week for each thermostat named; choosing what a thermostat has takes its choice away. own says it was chosen for that device alone. */
export function setDays(row: Row, devices: Thermo[], week: Week, which: DayKey[], own = false): void {
  for (const d of devices) {
    for (const day of which) {
      const points = week[day];
      if (!points) continue;
      const present = d.week[day];
      choose({ serial: row.serial, room: row.id, rf: d.rf, field: field(day), value: copyPoints(points), own }, present ? copyPoints(present) : present);
    }
  }
}

/** takeBack takes away every choice of the room's days that no run is sending, with rf that device's alone. */
export function takeBack(row: Row, rf?: string): void {
  const mine = (c: Choice) => c.serial === row.serial && c.room === row.id && c.field.startsWith("program.") && (!rf || c.rf === rf);
  for (const c of unsent().filter(mine)) discard(c);
}

/** choosable says whether a thermostat could be chosen the room's week: no choice of its own, and not the room's once sent. */
export function choosable(row: Row, d: Thermo): boolean {
  return !d.chosen && !d.sending && days().some((day) => !same(d.next[day], row.next?.[day]));
}

/**
 * losers counts the thermostats of rows that lose a week of their own, one
 * other than their room's, by the days which of week; without a week, one
 * not made yet, every one that has its own on those days.
 */
export function losers(rows: Row[], week: Week | null, which: DayKey[]): number {
  return rows.flatMap((r) => r.devices.filter((d) => which.some((day) => {
    const has = d.week[day];
    if (!r.week?.[day] || !has || same(has, r.week[day])) return false;
    return !week || (!!week[day] && !same(copyPoints(has), copyPoints(week[day] as SwitchPoint[])));
  }))).length;
}

/** naming says whether fields, as the server names them, hold the field: a long day's second radiogram is "<field>.2". */
const naming = (fields: string[], field: string) => fields.some((f) => f === field || f.startsWith(field + "."));

/**
 * settle takes away the choices whose device the read shows to have the
 * value already; none on a value that is old, unread or on its way.
 */
export function settle(serial: string, overview: ConfigOverview): void {
  for (const c of unsent().filter((x) => x.serial === serial)) {
    const d = overview.rooms.find((r) => r.id === c.room)?.devices.find((x) => x.rf_address === c.rf);
    if (!d || d.silent || d.out_of_date || naming(d.pending, c.field) || naming(d.unconfirmed, c.field)) continue;
    const day = c.field.startsWith("program.") ? c.field.slice("program.".length) as DayKey : null;
    const points = day && d.program[day];
    const present = day ? points && copyPoints(points) : (d.config as unknown as Record<string, unknown>)[c.field];
    if (present !== undefined && same(c.value, present)) discard(c);
  }
}
