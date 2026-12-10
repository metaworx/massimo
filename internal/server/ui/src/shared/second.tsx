// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/second.tsx
 *
 * The second step of a password sign-in as a part (AP SecondFactor v1.4,
 * Block 6; docs/api-v1.md, "The second step"): the password matched, of a
 * user with a second factor, and the server answered a pending step in
 * place of a session or a proof. CodeForm asks for the code of the
 * authenticator app, or a recovery code, and sends it (POST
 * api/v1/login/second). A wait (codeWait) is one such step as signIn of
 * login.js waits for it: passed with the server's answer, ended where the
 * step is of no more use (too many wrong codes, too late), or left by the
 * user. It settles once: a session that comes after the user left is ended
 * at the server, so that no live session is left that nobody holds. A step
 * with no pending id is none of the server's: its code is not sent but
 * answered as typed, for a request that takes it itself (currentPassword
 * of login.js).
 */

import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { SecondStep } from "../api";
import { useLang } from "./lang";
import { busyProps } from "./question";

/** What the second step answers, as the password alone would have: a session, or a proof of the password. */
export interface Passed {
  token: string;
  proof?: string;
  /** The code as typed, of a step with no pending id. */
  code?: string;
}

/** A pending step being waited for; id tells one wait's form from the next's. */
export interface CodeWait {
  readonly id: number;
  readonly step: SecondStep;
  /** The server took the code: a is its answer. */
  passed(a: Passed): void;
  /** The step is of no more use; text says why, in the page's language. */
  ended(text: string): void;
  /** The user left the step: Back, Cancel, the card or the dialog closed. */
  left(): void;
}

/** How long the clocks of the browser and the server may differ before the step says so, in ms (D24-A). */
const SKEW_MS = 30000;

let waits = 0;

/**
 * codeWait makes the wait for a pending step, with its answer: the
 * server's once passed, null once left, and the error of ended (its said
 * true, its message the page's text). The first of the three settles it;
 * a session passed after that is ended at the server.
 */
export function codeWait(step: SecondStep): { wait: CodeWait; answer: Promise<Passed | null> } {
  let over = false;
  let done!: (a: Passed | null) => void;
  let fail!: (e: Error) => void;
  const answer = new Promise<Passed | null>((resolve, reject) => {
    done = resolve;
    fail = reject;
  });
  const once = (fn: () => void) => {
    if (over) return;
    over = true;
    fn();
  };
  const wait: CodeWait = {
    id: ++waits,
    step,
    passed(a) {
      if (over && a.token) endSession(a.token);
      once(() => done(a));
    },
    ended: (text) => once(() => fail(Object.assign(new Error(text), { said: true }))),
    left: () => once(() => done(null)),
  };
  return { wait, answer };
}

/**
 * CodeForm asks for the code of a wait: six digits from the app, or with
 * Use a recovery code one of those, while any is left. A wrong one is said
 * with the tries left, the field emptied; the third, and a step too old,
 * end the wait. A factor closed to codes turns to the recovery code. Where
 * the browser's clock and the server's differ by more than 30 s it says so.
 * id is the field's; submit and cancel label the two buttons, onCancel is
 * the second's.
 */
export function CodeForm({ wait, id, submit, cancel, onCancel }: { wait: CodeWait; id: string; submit: string; cancel: string; onCancel: () => void }) {
  useLang();
  const [recovery, setRecovery] = useState(false);
  const [value, setValue] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const input = useRef<HTMLInputElement>(null);
  // the field in focus as the step comes, and again as it turns to the other kind of code
  // biome-ignore lint/correctness/useExhaustiveDependencies: the effect is for each turn between the two fields
  useLayoutEffect(() => {
    input.current?.focus();
  }, [recovery]);
  const turn = (on: boolean) => {
    setRecovery(on);
    setValue("");
    setError("");
  };
  const send = async (ev: Event) => {
    ev.preventDefault();
    const given = value.trim();
    if (busy || !given) return;
    if (!wait.step.pending) {
      wait.passed({ token: "", code: given });
      return;
    }
    setBusy(true);
    setError("");
    try {
      const body = { pending: wait.step.pending, [recovery ? "recovery" : "code"]: given };
      wait.passed(await apiRequest<Passed>("POST", "api/v1/login/second", body, { auth: false }));
    } catch (e) {
      const err = e as Error & { code?: string; params?: { tries?: number } | null };
      if (err.code === "second_wrong") {
        const tries = err.params?.tries || 0;
        if (!tries) wait.ended(t("second.spent"));
        setError(t("second.wrong", { tries }));
        setValue("");
        input.current?.focus();
      } else if (err.code === "second_not_started") wait.ended(t("second.expired"));
      else if (err.code === "second_factor_lost" || err.code === "login_password_off") wait.ended(err.message);
      else {
        if (err.code === "second_codes_closed") turn(true);
        setError(err.message);
      }
    } finally {
      setBusy(false);
    }
  };
  const left = wait.step.recovery_left;
  return (
    <form class="second-form" onSubmit={send}>
      <p class="muted second-text">{recovery ? t("second.recoveryText", { left }) : t("second.text")}</p>
      {!recovery && Math.abs(serverSkew) > SKEW_MS && <p class="notice small second-skew" role="note">{t("second.skew")}</p>}
      {recovery ? (
        <label key="recovery"><span>{t("second.recovery")}</span> <input ref={input} type="text" id={id} class="mono" name="recovery" autocomplete="off"
          autocapitalize="none" spellcheck={false} value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
      ) : (
        <label key="code"><span>{t("second.code")}</span> <input ref={input} type="text" id={id} class="mono" name="code" autocomplete="one-time-code"
          inputMode="numeric" maxLength={7} value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
      )}
      <p class="small bad second-error" role="alert">{error}</p>
      {(recovery || left > 0) && (
        <p class="second-other">
          <button type="button" class="second-switch" onClick={() => turn(!recovery)}>{t(recovery ? "second.useCode" : "second.useRecovery")}</button>
        </p>
      )}
      <div class="actions">
        <button type="button" class="second-cancel" onClick={onCancel}>{cancel}</button>
        <button type="submit" {...busyProps("primary", busy, !value.trim())}>{submit}</button>
      </div>
    </form>
  );
}
