// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/action.ts
 *
 * Running an action and saying how it went: a request, then a reload of
 * what it changed, then its outcome, green, or red with the error, in the
 * region's message line (showResult of components.js) or in a part's
 * state, which a ResultLine (badge.tsx) draws; a success may fade after a
 * while. A region makes one runner and keeps its own requests beside it;
 * the button that asked turns meanwhile with useBusy (question.tsx).
 */

import { session, stillSession } from "./session";

/** An action's outcome: its text, and whether it went well. */
export interface Outcome {
  text: string;
  ok: boolean;
  /** Where the text's lines went each their own way: each with its outcome (shared/lines.tsx); text is all of them. */
  lines?: Outcome[];
}

/** A region's runner of actions (actionRunner). */
export interface ActionRunner {
  /** say shows text, ok green, else red; no text hides it. */
  say(text: string, ok?: boolean): void;
  /**
   * run sends fn's request, reloads, and says ok, or what fail makes of
   * the request's error message; it resolves to whether the request was
   * taken. A reload that fails leaves it taken: ok is then said, with why
   * the reload failed. ok is the text, or what makes it once fn is done,
   * from what fn learnt of the answer (a revoke's heirs).
   */
  run(fn: () => Promise<unknown>, ok: OkText, fail: (error: string) => string): Promise<boolean>;
}

/** OkText is what a run says when it went well: a text, or what makes it once its request is done. */
export type OkText = string | (() => string);

/**
 * fader sets an outcome through set, and where ms is given takes a
 * success back after ms, unless another outcome came meanwhile: the
 * fade of a result line, the same for every part.
 */
export function fader(set: (res: Outcome | null) => void, ms?: number): (res: Outcome | null) => void {
  let last: Outcome | null = null;
  return (res) => {
    last = res;
    set(res);
    if (!res || !res.ok || !ms) return;
    setTimeout(() => {
      if (last === res) {
        last = null;
        set(null);
      }
    }, ms);
  };
}

/**
 * taken waits for a write's answer and hands it to write, which puts it
 * into the stored entry before the read that follows: a read that fails
 * then leaves no control showing, or a form sending again, what was. A
 * write answered after a sign-out is handed to nobody.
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
 * two), and to set, a part's state that a ResultLine draws; fade is how
 * long a success stays, in ms, where it goes again; reload is what
 * follows a request taken, its failure said beside the success; bound
 * drops the reload and the outcome of a request that answers after a
 * sign-out (shared/session.ts), and the run then resolves false.
 */
export function actionRunner({ where, set, fade, reload, bound }: {
  where?: () => HTMLElement | null;
  set?: (res: Outcome | null) => void;
  fade?: number;
  reload?: () => Promise<unknown>;
  bound?: boolean;
}): ActionRunner {
  const show = fader((res) => {
    const el = where ? where() : null;
    if (el) showResult(el, res ? res.text : "", res ? res.ok : undefined);
    if (set) set(res);
  }, fade);
  const say = (text: string, ok?: boolean) => show(text ? { text, ok: !!ok } : null);
  return {
    say,
    async run(fn, ok, fail) {
      const n = session();
      // bound: an answer that comes after a sign-out reloads and says nothing
      const still = () => !bound || stillSession(n);
      try {
        await fn();
      } catch (e) {
        if (still()) say(fail((e as Error).message), false);
        return false;
      }
      // taken: a read that fails now does not make it a failure, it says why the list still shows what was
      let text = typeof ok === "function" ? ok() : ok;
      try {
        if (reload && still()) await reload();
      } catch (e) {
        text += " " + t("msg.cannotLoad", { error: (e as Error).message });
      }
      if (still()) say(text, true);
      return still();
    },
  };
}
