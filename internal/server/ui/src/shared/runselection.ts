// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/runselection.ts
 *
 * What is chosen on the pages of the house-wide settings and not sent yet
 * (AP HouseSettings, Block 5): per Cube, device and setting a value, kept
 * in this tab's sessionStorage. Choosing the value the device has takes the
 * choice away. What a run is sending cannot be changed until it ends; what
 * it did not send stays chosen, the rest is taken away. A sign-out forgets
 * all of it.
 */

import { effect, signal } from "@preact/signals";
import { can, me, cubelessOf } from "./me";
import type { ConfigRun, RunState } from "../api";
import type { RunChange, RunRequest } from "./runcost";
import { isLive, runOf } from "./runs";

/** One choice: a setting of a device, a week programme's day as "program.<day>"; run is the run that sends it. */
export interface Choice {
  serial: string;
  room: number;
  rf: string;
  field: string;
  value: unknown;
  /** Chosen for this one device (Take the room's), not for its room: the review says nothing of what it loses. */
  own?: boolean;
  run?: string;
}

const KEY = "massimo.house.selection";

/** What the tab keeps: whose choices they are, and the choices. */
interface Kept {
  user: string;
  choices: Choice[];
}

/** A browser that keeps nothing for the tab keeps the choices in the page alone. */
function stored(): Kept | null {
  try {
    const v = JSON.parse(sessionStorage.getItem(KEY) || "null");
    return v && typeof v.user === "string" && Array.isArray(v.choices) ? v : null;
  } catch {
    return null;
  }
}

export const choices = signal<Choice[]>([]);

/** Whose the choices in the page are; null before anyone is known. */
let owner: string | null = null;

function keep(next: Choice[]): void {
  choices.value = next;
  try {
    if (next.length && owner !== null) sessionStorage.setItem(KEY, JSON.stringify({ user: owner, choices: next } satisfies Kept));
    else sessionStorage.removeItem(KEY);
  } catch {
    // the page's own copy serves
  }
}

// the tab's choices are its user's: taken up once who is in is known, dropped for another;
// by login name, the page knowing no id (GET /api/v1/me gives a user none)
effect(() => {
  const who = me.value;
  if (!who) return;
  const user = who.user?.name || "";
  // who is limited to apartments keeps none of them, not for when the limit is lifted either (AP Apartments D73-A)
  if (cubelessOf(who)) {
    owner = user;
    keep([]);
    return;
  }
  if (owner === user) return;
  owner = user;
  const kept = stored();
  keep(kept?.user === user ? kept.choices : []);
});

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

const at = (serial: string, rf: string, field: string) => (c: Choice) => c.serial === serial && c.rf === rf && c.field === field;

/** choiceOf is the choice for a device's setting, undefined where there is none. */
export function choiceOf(serial: string, rf: string, field: string): Choice | undefined {
  return choices.value.find(at(serial, rf, field));
}

/** isSending says whether a run that goes sends the choice. */
export function isSending(c: Choice): boolean {
  const run = runOf(c.serial);
  return !!c.run && run?.id === c.run && isLive(run);
}

/**
 * choose takes value for a device's setting, present being what the device
 * has: the same takes the choice away. False where the setting is being
 * sent, which changes nothing.
 */
export function choose(choice: Omit<Choice, "run">, present: unknown): boolean {
  const is = at(choice.serial, choice.rf, choice.field);
  const old = choices.peek().find(is);
  if (old && isSending(old)) return false;
  const rest = choices.peek().filter((c) => !is(c));
  keep(same(choice.value, present) ? rest : [...rest, choice]);
  return true;
}

/** reset takes away every choice that is not being sent. */
export function reset(): void {
  keep(choices.peek().filter(isSending));
}

/** forgetSelection takes away every choice, at a sign-out. */
export function forgetSelection(): void {
  keep([]);
  owner = null;
}

/** left says whether the choice's device is in its room no more; not for a Cube whose rooms the page does not hold. */
function left(c: Choice): boolean {
  if (!roomsOfCube(c.serial).length) return false;
  return !roomOfCube(c.serial, c.room)?.devices.some((d) => d.rf_address === c.rf);
}

/** gone are the Cube's choices whose device has left its room, which no plan takes. */
export function gone(serial: string): Choice[] {
  return unsent().filter((c) => c.serial === serial && left(c));
}

/** discard takes one choice away. */
export function discard(choice: Choice): void {
  const is = at(choice.serial, choice.rf, choice.field);
  keep(choices.peek().filter((c) => !is(c)));
}

/** unsent are the choices no run is sending. */
export function unsent(): Choice[] {
  return choices.value.filter((c) => !isSending(c));
}

/** The settings only a radiator thermostat holds. */
export const RADIATOR_ONLY = new Set(["window_open_minutes", "decalc_day", "decalc_hour", "max_valve_pct", "valve_offset_pct"]);

/** takes says whether a thermostat of the type holds the setting. */
export function takes(type: string, field: string): boolean {
  if (field === "display_actual") return type === "wall_thermostat";
  return type !== "wall_thermostat" || !RADIATOR_ONLY.has(field);
}

/** setOf is a change's set of fields, a week programme's days together. */
function setOf(fields: [string, unknown][]): Record<string, unknown> {
  const set: Record<string, unknown> = {};
  for (const [field, value] of fields) {
    if (field.startsWith("program.")) set.program = { ...(set.program as object | undefined), [field.slice("program.".length)]: value };
    else set[field] = value;
  }
  return set;
}

/**
 * changesOf are a room's changes: a value chosen alike for every
 * thermostat of the room that holds the setting is written once for the
 * room, which keeps the request short; the rest per device. A virtual wall
 * thermostat counts for nothing: the server writes it in no run.
 */
function changesOf(serial: string, room: number, list: Choice[]): RunChange[] {
  const thermostats = (roomOfCube(serial, room)?.devices || []).filter(isThermostat);
  const whole: [string, unknown][] = [];
  const own = new Map<string, [string, unknown][]>();
  const alike = new Map<string, Choice[]>();
  for (const c of list) {
    const key = JSON.stringify([c.field, c.value]);
    alike.set(key, [...(alike.get(key) || []), c]);
  }
  for (const some of alike.values()) {
    const { field, value } = some[0];
    const holders = thermostats.filter((d) => takes(d.type, field));
    // an offset is a device's alone (config_field_not_for_room)
    if (field !== "temp_offset" && holders.length > 1 && holders.every((d) => some.some((c) => c.rf === d.rf_address))) {
      whole.push([field, value]);
      continue;
    }
    for (const c of some) own.set(c.rf, [...(own.get(c.rf) || []), [field, value]]);
  }
  return [
    ...(whole.length ? [{ room_id: room, set: setOf(whole) }] : []),
    ...[...own].map(([rf, fields]) => ({ room_id: room, rf_address: rf, set: setOf(fields) })),
  ];
}

/** barred says whether the user may no longer send the choice: a key lock needs lock. */
export const barred = (c: Choice) => c.field === "locked" && !can("lock");

/** requestOf is the plan's request of the Cube's choices not being sent, those of a device that left its room and those barred left out; null where there are none. */
export function requestOf(serial: string): RunRequest | null {
  const rooms = new Map<number, Choice[]>();
  for (const c of unsent()) {
    if (c.serial === serial && !left(c) && !barred(c)) rooms.set(c.room, [...(rooms.get(c.room) || []), c]);
  }
  const changes = [...rooms].flatMap(([room, list]) => changesOf(serial, room, list));
  return changes.length ? { changes } : null;
}

/** chosenOf are the Cube's choices made for one device alone, as "<radio address> <field>". */
export function chosenOf(serial: string): Set<string> {
  return new Set(unsent().filter((c) => c.serial === serial && c.own).map((c) => c.rf + " " + c.field));
}

/** changedSince says whether a choice for a device of the run's room differs from what the run set. */
export function changedSince(serial: string, room: NonNullable<ConfigRun["rooms"]>[number]): boolean {
  return room.devices.some((d) => d.changes.some((ch) => {
    const c = choiceOf(serial, d.rf_address, ch.field);
    return !!c && !same(c.value, ch.new);
  }));
}

/** The states of a change that was not sent: its choice stays. */
const NOT_SENT = new Set<RunState>(["waiting", "unsent", "failed", "skipped"]);

/**
 * follow gives a Cube's choices what its run says: those a run that goes
 * sends are marked with it, and once it is over, those it sent are taken
 * away and the others are unmarked.
 */
function follow(list: Choice[], run: ConfigRun, serial: string): Choice[] {
  const changes = new Map((run.rooms || []).flatMap((r) => r.devices.flatMap((d) => d.changes.map((c) => [d.rf_address + " " + c.field, c] as const))));
  return list.flatMap((c) => {
    if (c.serial !== serial) return [c];
    const change = changes.get(c.rf + " " + c.field);
    if (isLive(run)) return change && same(change.new, c.value) && c.run !== run.id ? [{ ...c, run: run.id }] : [c];
    if (c.run !== run.id) return [c];
    if (change && !NOT_SENT.has(change.state)) return [];
    return [{ ...c, run: undefined }];
  });
}

effect(() => {
  const old = choices.value; // a new choice brings its Cube's run into what this follows
  let next = old;
  for (const serial of new Set(old.map((c) => c.serial))) {
    const run = runOf(serial);
    if (run?.id) next = follow(next, run, serial);
  }
  if (next.length !== old.length || next.some((c, i) => c !== old[i])) keep(next);
});
