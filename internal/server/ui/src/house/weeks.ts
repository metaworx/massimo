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
 * the server's (GET …/config/overview): the page guesses none.
 */

import type { ConfigOverview, OverviewDevice, SwitchPoint, WeekProgram } from "../api";
import { type Choice, choiceOf, choose, discard, isSending, unsent } from "../shared/runselection";

export type DayKey = keyof WeekProgram;

/** The days, Monday first, as the page's editor has them. */
export const days = () => MassimoWeekProgram.DAYS as DayKey[];

/** A week, every day of it known or left out. */
export type Week = Partial<Record<DayKey, SwitchPoint[]>>;

/** What a week is marked with, in words, never by colour alone. */
export type Mark = "outOfDate" | "notReported" | "onItsWay" | "unconfirmed";

/** A thermostat: the week the server says it has, and the one it will have; chosen says a choice is not sent yet, sending that a run has one. */
export interface Thermo {
  rf: string;
  name: string;
  wall: boolean;
  week: Week;
  next: Week;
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

const MARKS: Mark[] = ["outOfDate", "notReported", "onItsWay", "unconfirmed"];

function marksOf(d: OverviewDevice): Mark[] {
  const day = (f: string) => f.startsWith("program.");
  const set: Record<Mark, boolean> = {
    outOfDate: d.out_of_date,
    notReported: d.silent && !d.out_of_date,
    onItsWay: d.pending.some(day),
    unconfirmed: d.unconfirmed.some(day),
  };
  return MARKS.filter((m) => set[m]);
}

function thermoOf(serial: string, d: OverviewDevice, name: string): Thermo {
  const next: Week = {};
  let chosen = false;
  let sending = false;
  for (const day of days()) {
    const c = choiceOf(serial, d.rf_address, field(day));
    next[day] = c ? (c.value as SwitchPoint[]) : d.program[day];
    if (c) isSending(c) ? sending = true : chosen = true;
  }
  return { rf: d.rf_address, name, wall: d.type === "wall_thermostat", week: d.program, next, chosen, sending, marks: marksOf(d) };
}

/** differsOn are the days on which a thermostat differs from its room, now or once sent. */
export function differsOn(row: Row, d: Thermo): DayKey[] {
  return days().filter((day) => !!row.week && (!same(d.week[day], row.week[day]) || !same(d.next[day], row.next?.[day])));
}

/** rowsOf are the Cube's rows: the rooms with a thermostat, a virtual wall thermostat left out as no run writes it. */
export function rowsOf(serial: string, overview: ConfigOverview): Row[] {
  return overview.rooms.flatMap((r) => {
    const own = roomOfCube(serial, r.id);
    const devices = r.devices.filter((d) => d.rf_address !== own?.vwt?.rf_address).map((d) => {
      const known = own?.devices.find((x) => x.rf_address === d.rf_address);
      return thermoOf(serial, d, known ? deviceName(known) : d.name || d.rf_address);
    });
    if (!devices.length) return [];
    const week: Week | null = r.value?.program || null;
    // what the room has once sent: a day its thermostats all get alike, else what it has now
    const next: Week | null = week && { ...week };
    if (next) {
      for (const day of days()) {
        const first = devices[0].next[day];
        if (devices.every((d) => same(d.next[day], first))) next[day] = first;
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

/** setDays chooses the days of week for each thermostat named; choosing what a thermostat has takes its choice away. */
export function setDays(row: Row, devices: Thermo[], week: Week, which: DayKey[]): void {
  for (const d of devices) {
    for (const day of which) {
      const points = week[day];
      if (!points) continue;
      const present = d.week[day];
      choose({ serial: row.serial, room: row.id, rf: d.rf, field: field(day), value: copyPoints(points) }, present ? copyPoints(present) : present);
    }
  }
}

/** takeBack takes away every choice of the room's days that no run is sending. */
export function takeBack(row: Row): void {
  const mine = (c: Choice) => c.serial === row.serial && c.room === row.id && c.field.startsWith("program.");
  for (const c of unsent().filter(mine)) discard(c);
}
