// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/selection.ts
 *
 * What is chosen on the pages of the house-wide settings and not sent yet
 * (AP HouseSettings, Block 5): per Cube, device and setting a value, kept
 * in this tab's sessionStorage. Choosing the value the device has takes the
 * choice away. What a run is sending cannot be changed until it ends; what
 * it did not send stays chosen, the rest is taken away. A sign-out forgets
 * all of it.
 */

import { effect, signal } from "@preact/signals";
import type { ConfigRun, RunState } from "../api";
import type { RunChange, RunRequest } from "./cost";
import { isLive, runOf } from "./store";

/** One choice: a setting of a device, a week programme's day as "program.<day>"; run is the run that sends it. */
export interface Choice {
  serial: string;
  room: number;
  rf: string;
  field: string;
  value: unknown;
  run?: string;
}

const KEY = "massimo.house.selection";

/** A browser that keeps nothing for the tab keeps the choices in the page alone. */
function stored(): Choice[] {
  try {
    const v = JSON.parse(sessionStorage.getItem(KEY) || "[]");
    return Array.isArray(v) ? v : [];
  } catch {
    return [];
  }
}

export const choices = signal<Choice[]>(stored());

function keep(next: Choice[]): void {
  choices.value = next;
  try {
    if (next.length) sessionStorage.setItem(KEY, JSON.stringify(next));
    else sessionStorage.removeItem(KEY);
  } catch {
    // the page's own copy serves
  }
}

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
}

/** unsent are the choices no run is sending. */
export function unsent(): Choice[] {
  return choices.value.filter((c) => !isSending(c));
}

/** requestOf is the plan's request of the Cube's choices not being sent, null where it has none. */
export function requestOf(serial: string): RunRequest | null {
  const changes = new Map<string, RunChange>();
  for (const c of unsent()) {
    if (c.serial !== serial) continue;
    let change = changes.get(c.room + " " + c.rf);
    if (!change) changes.set(c.room + " " + c.rf, change = { room_id: c.room, rf_address: c.rf, set: {} });
    if (c.field.startsWith("program.")) {
      change.set.program = { ...(change.set.program as object | undefined), [c.field.slice("program.".length)]: c.value };
    } else {
      change.set[c.field] = c.value;
    }
  }
  return changes.size ? { changes: [...changes.values()] } : null;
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
