// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/action.ts
 *
 * Running an action and saying how it went: a request, then a reload of
 * what it changed, then its outcome, green, or red with the error, in the
 * region's message line (showResult of components.js) or in a part's
 * state, which a ResultLine (badge.tsx) draws, and which closes by itself
 * or by its × (result.tsx). A region makes one runner and keeps its own
 * requests beside it; the button that asked turns meanwhile with useBusy
 * (question.tsx).
 */

import { lastUsed } from "./result";
import { session, stillSession } from "./session";

/** An action's outcome: its text, and whether it went well. */
export interface Outcome {
  text: string;
  ok: boolean;
  /** A state or a field's hint, not a result: its line has no × and no time. */
  state?: boolean;
  /**
   * The control that caused it, which its line's × gives the focus back to:
   * the control, or a function that finds it when the × is pressed, for one
   * that is drawn after the line or in place of the control that caused it.
   */
  from?: HTMLElement | null | (() => HTMLElement | null);
  /** Where the text's lines went each their own way: each with its outcome (shared/lines.tsx); text is all of them. */
  lines?: Outcome[];
}

const outcomes = new WeakMap<object, Outcome>();

/**
 * outcomeOf is the outcome of a line that is drawn from a state object (a
 * plan, a result, a stored failure), made again at each drawing in made: the
 * one Outcome for as long as the object stands, its text taken anew, so that
 * the × and the time kept with an outcome (result.tsx) stay with the line
 * drawn again and its words follow the page's language; a new object is a new
 * line, one the × has not closed. One line to an object.
 */
export function outcomeOf(of: object, made: Outcome): Outcome {
  const kept = outcomes.get(of);
  if (kept) return Object.assign(kept, made);
  outcomes.set(of, made);
  return made;
}

/** Cancelled is an action the person called off while it ran, at a question it asked: nothing was changed, and nothing is said. */
export class Cancelled extends Error {}

/** A region's runner of actions (actionRunner). */
export interface ActionRunner {
  /** say shows text, ok green, else red; no text hides it; state marks it a state, not a result. */
  say(text: string, ok?: boolean, state?: boolean): void;
  /**
   * run sends fn's request, reloads, and says ok, or what fail makes of
   * the request's error message; it resolves to whether the request was
   * taken. A reload that fails leaves it taken: ok is then said, with why
   * the reload failed. ok is the text, or what makes it once fn is done,
   * from what fn learnt of the answer (a revoke's heirs). What it says
   * knows the control used as it started, the cause of its line.
   */
  run(fn: () => Promise<unknown>, ok: OkText, fail: (error: string) => string): Promise<boolean>;
}

/** OkText is what a run says when it went well: a text, or what makes it once its request is done. */
export type OkText = string | (() => string);

/**
 * taken waits for a write's answer and hands it to write, which puts it
 * into the stored entry before the read that follows: a read that fails
 * then leaves no control showing, or a form sending again, what was. A
 * write answered after a sign-out, or one called off (Cancelled), is
 * handed to nobody.
 */
export async function taken<T>(send: Promise<T>, write: (answer: T) => void): Promise<T> {
  const n = session();
  const answer = await send;
  if (stillSession(n)) write(answer);
  return answer;
}

/**
 * actionRunner makes a region's runner. Its outcome goes to where, the
 * message line at the time of saying (a region shown in two places has
 * two), and to set, a part's state that a ResultLine draws; reload is what
 * follows a request taken, its failure said beside the success; bound
 * drops the reload and the outcome of a request that answers after a
 * sign-out (shared/session.ts), and the run then resolves false.
 */
export function actionRunner({ where, set, reload, bound }: {
  where?: () => HTMLElement | null;
  set?: (res: Outcome | null) => void;
  reload?: () => Promise<unknown>;
  bound?: boolean;
}): ActionRunner {
  const show = (res: Outcome | null) => {
    const el = where ? where() : null;
    if (el) showResult(el, res ? res.text : "", res ? res.ok : undefined, res?.state, res?.from);
    if (set) set(res);
  };
  const say = (text: string, ok?: boolean, state?: boolean) => show(text ? { text, ok: !!ok, state } : null);
  return {
    say,
    async run(fn, ok, fail) {
      const n = session();
      const from = lastUsed(); // the cause of what is said, before anything else is used
      const said = (text: string, well: boolean) => show(text ? { text, ok: well, from } : null);
      // bound: an answer that comes after a sign-out reloads and says nothing
      const still = () => !bound || stillSession(n);
      try {
        await fn();
      } catch (e) {
        if (e instanceof Cancelled) return false;
        if (still()) said(fail((e as Error).message), false);
        return false;
      }
      // taken: a read that fails now does not make it a failure, it says why the list still shows what was
      let text = typeof ok === "function" ? ok() : ok;
      try {
        if (reload && still()) await reload();
      } catch (e) {
        text += " " + t("msg.cannotLoad", { error: (e as Error).message });
      }
      if (still()) said(text, true);
      return still();
    },
  };
}
