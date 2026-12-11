// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/steps.tsx
 *
 * A setting chosen from a list of steps and saved at once, in its row
 * (AP ServerLimits v1.1, D14-A): the server's default first, "Default
 * (5 min)", sent as null, then the steps and a stored value that is none
 * of them, each named by one rule (duration.ts); the steps the server
 * would refuse listed but off; the line under it saying what it does,
 * which the list names as its description; read-only where a flag fixes
 * it for the run; how its last change went, and a question before a
 * choice where one asks first (useSetRow).
 */

import type { Ref } from "preact";
import type { Setting } from "../api";
import { ResultLine } from "./badge";
import { daysLabel, durationLabel } from "./duration";
import { Select, type SelectOption } from "./field";
import { useLook } from "./look";
import { type Kind, Question, type RowLine, useSetRow } from "./question";

/** STEP_DEFAULT is the value of a list's first choice, the server's default, which is sent as null. */
const STEP_DEFAULT = "default";

/** stepOf is a list's choice as it is saved: a step, null for the default, NaN for no choice (""), which is no step, so not 0 (Off, Forever). */
export function stepOf(choice: string): number | null {
  if (choice === STEP_DEFAULT) return null;
  return choice === "" ? NaN : Number(choice);
}

/**
 * The question a list of steps asks before a choice (useSetRow's ask):
 * held is whether it asks and the choice it names, a store's live state;
 * when says whether a step, or null for the default, asks first; text is
 * the question naming its value, yes Yes's label, kind what the question
 * is (Question's).
 */
export interface StepAsk {
  held: { asking: boolean; choice: string };
  when(n: number | null): boolean;
  text(value: string): string;
  yes: string;
  kind?: Kind;
}

/**
 * StepSelect is a setting's row with its list of steps, saved at once
 * (useSetRow): id is the list's, its hint's with -text and its line's
 * with -msg; title the label; cls the row's classes; setting the
 * setting as the API gives it, null before it is read (no choice then),
 * read its values in the list's unit, NaN for none; steps the steps in
 * that unit; kind how they read, a duration in seconds or a count of
 * days (durationLabel, daysLabel), zero the row's word for 0 (Off,
 * Forever); allowed says whether the server would take a step, read at
 * each drawing, so that a list the arrow keys move while closed skips
 * the steps it would refuse, the default too where its value is one of
 * them; hint is the line under it, which the list names as its
 * description; save sends a step, or null for the default; line,
 * failed and ask are useSetRow's. Where the setting's fixed_by names
 * what decides it for the run, the list is read-only; until the setting
 * is read it is disabled (useSetRow's unread, AP SteadyTests v1.10,
 * Block 50, D47-A).
 */
export function StepSelect({ id, title, cls, setting, read, steps, kind, zero, allowed, hint, save, line, failed, ask }: {
  id: string;
  title: string;
  cls?: string;
  setting: Setting | null;
  read: (text: string | undefined) => number;
  steps: number[];
  kind: "duration" | "days";
  zero?: string;
  allowed?: (n: number) => boolean;
  hint: string;
  save: (n: number | null) => Promise<unknown>;
  line: RowLine;
  failed: (error: string) => string;
  ask?: StepAsk;
}) {
  useLook();
  const label = (n: number) => (kind === "days" ? daysLabel(n, zero) : durationLabel(n, zero));
  const value = setting ? read(setting.value) : NaN;
  const def = setting ? read(setting.default) : NaN;
  const stored = !setting ? null : isNaN(value) ? "" : setting.set ? String(value) : STEP_DEFAULT;
  const valueOf = (c: string) => (c === STEP_DEFAULT ? def : Number(c));
  const listed = (c: string) => (c === STEP_DEFAULT ? t("steps.default", { value: label(def) }) : label(Number(c)));
  const row = useSetRow(stored, (c: string) => save(stepOf(c)), {
    blank: "",
    line,
    named: listed,
    failed,
    ask: ask && { held: ask.held, when: (c) => ask.when(stepOf(c)), text: (c) => ask.text(label(valueOf(c))), yes: ask.yes, kind: ask.kind },
  });
  const off = (n: number) => !!allowed && !allowed(n);
  // a count of days' 0, for ever, after every number of days
  const key = (n: number) => (kind === "days" && n === 0 ? Infinity : n);
  const list = !setting || !setting.set || isNaN(value) || steps.includes(value) ? steps : [...steps, value].sort((a, b) => (key(a) < key(b) ? -1 : key(a) > key(b) ? 1 : 0));
  const options: SelectOption[] = !setting ? [] : [
    [STEP_DEFAULT, listed(STEP_DEFAULT), off(def)],
    ...list.map((n): SelectOption => [String(n), label(n), off(n)]),
  ];
  return (
    <div ref={row.row as Ref<HTMLDivElement>} class={cls}>
      <Select label={title} id={id} labelCls="action-title" value={row.value} options={options} disabled={row.unread || !!setting?.fixed_by}
        inputRef={row.ref} hint={hint} hintId={id + "-text"} onChange={row.change} />
      {row.question && <Question {...row.question} />}
      <ResultLine id={id + "-msg"} cls="small cubes-msg" role="status" res={row.line} kept />
    </div>
  );
}
