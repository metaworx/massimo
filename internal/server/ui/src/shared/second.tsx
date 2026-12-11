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
 *
 * A user without a factor whose role requires one gets a step that sets
 * one up instead (AP SecondFactor v1.5, Block 8): SetupForm shows the new
 * secret (shared/factor.tsx), takes the app's first code, with the choice
 * to end the user's other sessions and keys, and then shows the recovery
 * codes; the wait is passed once the user says they are kept, so that the
 * page loads after that. The session the server gave meanwhile is held by
 * the wait, and ended where the user leaves instead. StepForm is the form
 * of either kind of step.
 */

import { type Signal, signal } from "@preact/signals";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { SecondSetupStep, SecondStep } from "../api";
import { RecoveryCodes, Secret } from "./factor";
import { Switch } from "./field";
import { useLang } from "./lang";
import { busyProps } from "./question";

/** What the second step answers, as the password alone would have: a session, or a proof of the password. */
export interface Passed {
  token: string;
  proof?: string;
  /** The code as typed, of a step with no pending id. */
  code?: string;
  /** The recovery codes of a factor just set up, and whether the other sessions and keys could not be ended. */
  recovery_codes?: string[];
  end_failed?: boolean;
}

/** A pending step: the code of a factor asked for, or a factor to set up. */
export type Step = SecondStep | SecondSetupStep;

/** A pending step being waited for; id tells one wait's form from the next's. */
export interface CodeWait {
  readonly id: number;
  readonly step: Step;
  /** True while a step that sets a factor up sends the first code: the server then stores the factor and gives its recovery codes once, so the step is not to be left. */
  readonly sending: Signal<boolean>;
  /** The server took the code: a is its answer. */
  passed(a: Passed): void;
  /** Keeps a session the server gave while the step still shows something: ended where the user leaves before passed. False, and the session ended, where the step is over already. */
  hold(a: Passed): boolean;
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
 * a session passed after that, and one held when it is left or ended, is
 * ended at the server.
 */
export function codeWait(step: Step): { wait: CodeWait; answer: Promise<Passed | null> } {
  let over = false;
  let held: Passed | null = null;
  let taken: Passed | null = null;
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
  // the session held goes with a step that gives it to nobody
  const drop = () => {
    if (held?.token) endSession(held.token);
    held = null;
  };
  const wait: CodeWait = {
    id: ++waits,
    step,
    sending: signal(false),
    passed(a) {
      if (over && a !== taken && a !== held && a.token) endSession(a.token);
      once(() => {
        taken = a;
        held = null;
        done(a);
      });
    },
    hold(a) {
      if (over) {
        if (a.token) endSession(a.token);
        return false;
      }
      held = a;
      return true;
    },
    ended: (text) =>
      once(() => {
        drop();
        fail(Object.assign(new Error(text), { said: true }));
      }),
    left: () =>
      once(() => {
        drop();
        done(null);
      }),
  };
  return { wait, answer };
}

/** A refusal of POST api/v1/login/second. */
type Refusal = Error & { code?: string; params?: { tries?: number } | null };

/** send posts what a pending step is answered with. */
function send(body: Record<string, unknown>): Promise<Passed> {
  return apiRequest<Passed>("POST", "api/v1/login/second", body, { auth: false });
}

/** Skew says that the browser's clock and the server's differ by more than 30 s, where they do. */
function Skew() {
  if (Math.abs(serverSkew) <= SKEW_MS) return null;
  return <p class="notice small second-skew" role="note">{t("second.skew")}</p>;
}

/**
 * StepForm is the form of a wait's step: the code asked for (CodeForm), or
 * the factor set up (SetupForm). id is the code field's; submit and cancel
 * label the code form's buttons, onCancel is Back's.
 */
export function StepForm(props: { wait: CodeWait; id: string; submit: string; cancel: string; onCancel: () => void }) {
  const step = props.wait.step;
  if (step.second === "enrol") return <SetupForm key={props.wait.id} {...props} step={step} />;
  return <CodeForm key={props.wait.id} {...props} step={step} />;
}

/**
 * SetupForm sets a factor up inside a sign-in: why, the new secret, the
 * app's first code and the choice to end the other sessions and keys, off
 * at first; then the recovery codes, until the user says they are kept,
 * which passes the wait. While the first code is on its way Back is off
 * and the wait says so (sending), for the dialog to stay open: a step left
 * then would have its factor stored and its recovery codes shown to
 * nobody. A wrong code is said and the field emptied; a
 * step too old ends the wait.
 */
function SetupForm({ wait, step, id, cancel, onCancel }: { wait: CodeWait; step: SecondSetupStep; id: string; cancel: string; onCancel: () => void }) {
  useLang();
  const [value, setValue] = useState("");
  const [endOthers, setEndOthers] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [on, setOn] = useState<Passed | null>(null);
  const top = useRef<HTMLParagraphElement>(null);
  const input = useRef<HTMLInputElement>(null);
  // the focus on why, not on the field below the QR code, which a phone would scroll to
  useLayoutEffect(() => {
    top.current?.focus();
  }, []);
  const submit = async (ev: Event) => {
    ev.preventDefault();
    const given = value.trim();
    if (busy || !given) return;
    setBusy(true);
    wait.sending.value = true;
    setError("");
    try {
      const a = await send({ pending: step.pending, code: given, end_others: endOthers });
      if (wait.hold(a)) setOn(a);
    } catch (e) {
      const err = e as Refusal;
      if (err.code === "second_code_wrong") {
        setError(t("factor.wrongCode"));
        setValue("");
        input.current?.focus();
      } else if (err.code === "second_not_started") wait.ended(t("second.expired"));
      // the factor is on and the step spent: back to the password, with what to do
      else if (err.code === "login_password_off" || err.code === "second_on_no_session") wait.ended(err.message);
      else setError(err.message);
    } finally {
      wait.sending.value = false;
      setBusy(false);
    }
  };
  if (on) return <RecoveryCodes codes={on.recovery_codes || []} endFailed={!!on.end_failed} done={() => wait.passed(on)} />;
  return (
    <div class="second-setup">
      <p ref={top} tabIndex={-1} class="second-why">{t("second.setupText")}</p>
      <Skew />
      <Secret secret={step} id={id + "-secret"} />
      <form class="second-form" onSubmit={submit}>
        <p>{t("factor.firstCode")}</p>
        <label><span>{t("second.code")}</span> <input ref={input} type="text" id={id} class="mono" name="code" autocomplete="one-time-code"
          inputMode="numeric" maxLength={7} value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
        <p class="small bad second-error" role="alert">{error}</p>
        <Switch id={id + "-end-others"} name="end_others" label={t("factor.endOthers")} checked={endOthers} onChange={setEndOthers} />
        <p class="muted small">{t("factor.endOthersHint")}</p>
        <div class="actions">
          <button type="button" class="second-cancel" disabled={busy} onClick={onCancel}>{cancel}</button>
          <button type="submit" {...busyProps("primary", busy, !value.trim())}>{t("factor.turnOn")}</button>
        </div>
      </form>
    </div>
  );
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
function CodeForm({ wait, step, id, submit, cancel, onCancel }: { wait: CodeWait; step: SecondStep; id: string; submit: string; cancel: string; onCancel: () => void }) {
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
  const onSubmit = async (ev: Event) => {
    ev.preventDefault();
    const given = value.trim();
    if (busy || !given) return;
    if (!step.pending) {
      wait.passed({ token: "", code: given });
      return;
    }
    setBusy(true);
    setError("");
    try {
      wait.passed(await send({ pending: step.pending, [recovery ? "recovery" : "code"]: given }));
    } catch (e) {
      const err = e as Refusal;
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
  const left = step.recovery_left;
  return (
    <form class="second-form" onSubmit={onSubmit}>
      <p class="muted second-text">{recovery ? t("second.recoveryText", { left }) : t("second.text")}</p>
      {!recovery && <Skew />}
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
