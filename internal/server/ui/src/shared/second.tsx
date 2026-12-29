// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/second.tsx
 *
 * The steps between a sign-in and its session, as a part (AP SecondFactor
 * v1.14, Blocks 6, 8 and 18; docs/api-v1.md, "The second step"): the
 * server answered a pending step in place of a session or a proof, and each
 * answer to it (POST api/v1/login/second) gives the next one, or the end.
 * StepForm is the form of the step waited for:
 *
 * - totp, code: the code of the authenticator app or a recovery code, one
 *   field for both (CodeForm);
 * - setup_code: after a reset of the factor, the one-time code
 *   (SetupCodeForm);
 * - password: after a sign-in with a one-time code, a new password, or
 *   "Use one-time codes instead" (PasswordForm), or an account at a provider
 *   in its place (ProviderRows; AP Apartments v1.6, Block 18): the page leaves
 *   for the provider and, coming back, asks to link the account
 *   (ProviderConfirm) or says what went wrong (ProviderFailed);
 * - enrol: a factor to set up, now or later with a code (SetupForm), with
 *   the reset that led there.
 *
 * A wait (codeWait) is one such sign-in as signIn of login.js waits for it:
 * passed with the server's last answer, ended where the step is of no more
 * use (too many wrong codes, too late), or left by the user. It settles
 * once: a session that comes after the user left is ended at the server, so
 * that no live session is left that nobody holds. An end that has recovery
 * codes or a new one-time code to show holds the session meanwhile and
 * shows them, and passes once the user says they are kept, so that the page
 * loads after that. A step with no pending id is none of the server's: its
 * code is not sent but answered as typed, for a request that takes it
 * itself (currentPassword of login.js). What the forms ask of the page they
 * are drawn in (the request of a step, the clock, a session to end) goes
 * through the wait's host (host.ts), so that they reach no global of it.
 */

import { type Signal, signal } from "@preact/signals";
import type { RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { SecondCodeStep, SecondPasswordStep, SecondSetupStep, SecondStep, SecondStepAccount, SignInInvitation } from "../api";
import { Notice, ResultLine, useError } from "./badge";
import { RecoveryCodes, Secret } from "./factor";
import { Switch } from "./field";
import { type AskHost, webHost } from "./host";
import { useLang } from "./lang";
import { NewPassword, newPasswordProblem, useListWait } from "./password";
import { busyProps } from "./question";
import { NewCode } from "./setupcode";
import { totpDigits } from "./taken";
import { fmtShortTime } from "./time";

/** What the last step answers, as the password alone would have: a session, or a proof of the password. */
export interface Passed {
  token: string;
  proof?: string;
  /** The code as typed, of a step with no pending id. */
  code?: string;
  /** The recovery codes of a factor just set up, and whether the other sessions and keys could not be ended. */
  recovery_codes?: string[];
  end_failed?: boolean;
  /** The next one-time code, where the user stays with codes or put the factor off, and when it ends. */
  setup_code?: string;
  setup_code_expires_at?: string;
}

/** A pending step. */
export type Step = SecondStep | SecondSetupStep | SecondCodeStep | SecondPasswordStep;

/**
 * What a provider's way back left at the password step: the account it holds,
 * with the code that links it, or why there is none.
 */
export type ProviderBack =
  | { account: SecondStepAccount["account"]; confirm: string }
  /** same says that the provider that failed is still among the step's, so that a single one is it. */
  | { failed: string; same: boolean }
  /** The step could not be read again, the server or the network failing: why, and what there was to say. */
  | { unread: string; then: string };

/**
 * failedBack is what the step says of a way to a provider that gave no
 * account: reason the way back's (denied, group, taken, failed), or off for a
 * provider gone, expired for an account held no more.
 */
export function failedBack(reason: string): { failed: string; same: boolean } {
  const keys: Record<string, string> = {
    denied: "login.oidcError.denied",
    group: "login.oidcError.group",
    taken: "second.providerTaken",
    off: "second.providerOff",
    expired: "second.providerExpired",
  };
  // denied is said before the server looks the provider up, so it may be gone, as after failed
  return { failed: t(keys[reason] || "second.providerFailed"), same: reason === "group" || reason === "taken" };
}

/** Whether a failed request may work at another try: the server or the network failing, or too many tries for now. */
export function passing(e: unknown): boolean {
  const status = (e as { status?: number }).status;
  return !status || status >= 500 || status === 429;
}

/** A sign-in being waited for; id tells one wait's form from the next's. */
export interface CodeWait {
  readonly id: number;
  /** The page's end of it (host.ts). */
  readonly host: AskHost;
  /** The step asked for now. */
  readonly step: Signal<Step>;
  /** The session the last step gave, while its codes are shown; null before. */
  readonly shown: Signal<Passed | null>;
  /** True while a request is under way whose answer shows codes once: the step is then not to be left. */
  readonly sending: Signal<boolean>;
  /** What a provider's way back left, for the password step; null for none. */
  readonly back: Signal<ProviderBack | null>;
  /** True once the wait has settled: nothing more is to come of it. */
  over(): boolean;
  /** The user chose to stay with one-time codes in this sign-in. */
  tookCode: boolean;
  /** Takes the server's answer to a step: the next step, or the end, whose codes are shown first. */
  answered(a: Passed | Step): void;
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
 * a session that comes after that, and one held when it is left or ended,
 * is ended at the server.
 */
export function codeWait(first: Step, host: AskHost = webHost()): { wait: CodeWait; answer: Promise<Passed | null> } {
  let over = false;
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
  const shown = signal<Passed | null>(null);
  // the session held goes with a step that gives it to nobody
  const drop = () => {
    const held = shown.peek();
    if (held?.token) host.endSession?.(held.token);
    shown.value = null;
  };
  const wait: CodeWait = {
    id: ++waits,
    host,
    step: signal(first),
    shown,
    sending: signal(false),
    back: signal(null),
    over: () => over,
    tookCode: false,
    answered(a) {
      if ("second" in a) {
        if (!over) {
          wait.back.value = null;
          wait.step.value = a;
        }
        return;
      }
      if (!a.recovery_codes && !a.setup_code) wait.passed(a);
      else if (over) {
        if (a.token) host.endSession?.(a.token);
      } else shown.value = a;
    },
    passed(a) {
      if (over && a !== taken && a.token) host.endSession?.(a.token);
      once(() => {
        taken = a;
        done(a);
      });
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

/** The refusals that leave the step at its password, which is read again, each with what failedBack says of it: an account another user has by now, a provider gone, a confirm code the step holds no more. */
const BACK_TO_PASSWORD: Record<string, string> = { identity_taken: "taken", provider_unknown: "off", identity_link_unknown: "expired" };

/**
 * readAgain reads the password step again (resume), after a refusal that put
 * it back there or a return from the provider with no more news; reason is
 * failedBack's, "" for nothing to say. A step that is gone ends the wait;
 * where the server or the network failed, the step is kept and Retry offered.
 */
export async function readAgain(wait: CodeWait, reason: string): Promise<void> {
  try {
    wait.answered(await wait.host.send({ pending: wait.step.peek().pending, resume: true }));
    if (reason) wait.back.value = failedBack(reason);
  } catch (e) {
    const err = e as Error & { code?: string };
    if (passing(err)) wait.back.value = { unread: t("login.failed", { error: err.message }), then: reason };
    else wait.ended(err.code === "2fa_not_started" ? t("login.providerGone") : err.message);
  }
}

/** The title of what a wait shows, where it has one of its own: the next one-time code, or the step's; null for the code of a factor, which the sign-in's or the dialog's title covers. */
export function stepTitle(wait: CodeWait): string | null {
  const got = wait.shown.value;
  if (got?.setup_code && !got.recovery_codes) return t("code.label");
  const step = wait.step.value;
  if (step.second === "enrol") return t("second.setupTitle");
  if (step.second === "password") return wait.back.value ? null : t("second.passwordTitle");
  if (step.second === "setup_code") return t("second.setupCodeTitle");
  return null;
}

/** A refusal of POST api/v1/login/second. */
type Refusal = Error & { code?: string; params?: { tries?: number; used?: boolean } | null };

/**
 * useStep is what a step's form sends with: busy while a request runs,
 * error the line under the field. post runs request and hands its answer to
 * the wait; a step too old, and what no other try mends, end the wait; any
 * other refusal is said, or handed to refused where it returns true. codes
 * says that the answer may show codes once, so that the step is not left
 * meanwhile. field is the form's (first) field, which the error's × gives the
 * focus back to, as the submit button may be off by then (a field emptied).
 */
function useStep(wait: CodeWait, field: RefObject<HTMLElement | null>) {
  const [error, say] = useError();
  const setError = (text: string) => say(text, field.current);
  const [busy, setBusy] = useState(false);
  const act = async (run: () => Promise<void>, codes: boolean, refused?: (e: Refusal) => boolean) => {
    if (busy) return;
    setBusy(true);
    if (codes) wait.sending.value = true;
    setError("");
    try {
      await run();
    } catch (e) {
      const err = e as Refusal;
      if (err.code === "2fa_not_started") wait.ended(t("second.expired"));
      // 2fa_on_no_session: the factor is on and the step spent
      else if (err.code === "2fa_factor_lost" || err.code === "login_password_off" || err.code === "2fa_on_no_session") wait.ended(err.message);
      else if (err.code && BACK_TO_PASSWORD[err.code]) await readAgain(wait, BACK_TO_PASSWORD[err.code]);
      else if (!refused?.(err)) setError(err.message);
    } finally {
      wait.sending.value = false;
      setBusy(false);
    }
  };
  const post = (request: () => Promise<Passed | Step>, codes: boolean, refused?: (e: Refusal) => boolean) =>
    act(async () => wait.answered(await request()), codes, refused);
  return { error, setError, busy, act, post };
}

/** Skew says that the browser's clock and the server's differ by more than 30 s, where they do. */
function Skew({ wait }: { wait: CodeWait }) {
  if (Math.abs(wait.host.skew()) <= SKEW_MS) return null;
  return <p class="notice small second-skew" role="note">{t("second.skew")}</p>;
}

/** What a step's form is given: the wait; id, the (first) field's; submit and cancel, the buttons' labels; onCancel, Back's. */
interface FormProps {
  wait: CodeWait;
  id: string;
  submit: string;
  cancel: string;
  onCancel: () => void;
}

/** StepForm is the form of the step a wait asks for, or the codes its end shows. */
export function StepForm(props: FormProps) {
  useLang();
  const got = props.wait.shown.value;
  const step = props.wait.step.value;
  if (got) return <Codes wait={props.wait} got={got} />;
  const back = props.wait.back.value;
  if (back && "unread" in back) return <Unread {...props} back={back} />;
  if (step.second === "enrol") return <SetupForm key="enrol" {...props} step={step} />;
  if (step.second === "setup_code") return <SetupCodeForm key="setup_code" {...props} step={step} />;
  if (step.second === "password") {
    if (back && "account" in back) return <ProviderConfirm key="confirm" {...props} step={step} back={back} />;
    if (back) return <ProviderFailed key="failed" {...props} step={step} back={back} />;
    return <PasswordForm key="password" {...props} step={step} />;
  }
  return <CodeForm key="code" {...props} step={step} />;
}

/** Codes shows what the end of a sign-in shows once, the recovery codes and then the new one-time code, and passes the wait once both are kept. */
function Codes({ wait, got }: { wait: CodeWait; got: Passed }) {
  if (got.recovery_codes) {
    // the recovery codes kept, the wait shows the one-time code alone, which its title then says (stepTitle)
    const next = () => {
      if (got.setup_code) wait.shown.value = { ...got, recovery_codes: undefined };
      else wait.passed(got);
    };
    return <RecoveryCodes codes={got.recovery_codes} endFailed={!!got.end_failed} done={next} />;
  }
  return <NewCode code={got.setup_code || ""} until={got.setup_code_expires_at} done={() => wait.passed(got)} />;
}

/**
 * SetupForm sets a factor up inside a sign-in: the reset that led here
 * where there was one, why, the new secret, the app's first code and the
 * choice to end the other sessions and keys, off at first; or "Later, with
 * a code" ("Skip" where a code was just taken), which signs in without it
 * and shows the one-time code for later. While a request is under way Back
 * is off and the wait says so (sending), for the dialog to stay open: a
 * step left then would have its codes shown to nobody. A wrong code is said
 * and the field emptied.
 */
function SetupForm({ wait, step, id, cancel, onCancel }: FormProps & { step: SecondSetupStep }) {
  const [value, setValue] = useState("");
  const [endOthers, setEndOthers] = useState(false);
  const input = useRef<HTMLInputElement>(null);
  const { error, setError, busy, post } = useStep(wait, input);
  const top = useRef<HTMLParagraphElement>(null);
  // the focus on why, not on the field below the QR code, which a phone would scroll to
  useLayoutEffect(() => {
    top.current?.focus();
  }, []);
  const submit = (ev: Event) => {
    ev.preventDefault();
    const given = value.trim();
    if (!given) return;
    post(() => wait.host.send({ pending: step.pending, code: given, end_others: endOthers }), true, (err) => {
      if (err.code !== "2fa_code_wrong") return false;
      setError(t("factor.wrongCode"));
      setValue("");
      input.current?.focus();
      return true;
    });
  };
  const reset = step.reset;
  return (
    <div class="second-setup">
      {reset && (
        <Notice cls="small second-reset" text={(reset.by ? t("second.resetBy", { name: reset.by, date: fmtShortTime(Date.parse(reset.time)) })
          : t("second.resetBox", { date: fmtShortTime(Date.parse(reset.time)) })) + " " + t("second.resetHint")} />
      )}
      <p ref={top} tabIndex={-1} class="second-why">{t("second.setupText")}</p>
      <Skew wait={wait} />
      <Secret secret={step} id={id + "-secret"} />
      <form class="second-form" onSubmit={submit}>
        <p>{t("factor.firstCode")}</p>
        <label><span>{t("second.code")}</span> <input ref={input} type="text" id={id} class="mono" name="code" autocomplete="one-time-code"
          inputMode="numeric" maxLength={7} value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
        <ResultLine cls="small second-error" role="alert" res={error} kept />
        <Switch id={id + "-end-others"} name="end_others" label={t("factor.endOthers")} checked={endOthers} onChange={setEndOthers} />
        <p class="muted small">{t("factor.endOthersHint")}</p>
        <p class="second-other">
          <button type="button" class="second-later" disabled={busy} onClick={() => post(() => wait.host.send({ pending: step.pending, skip: true }), true)}>
            {t(wait.tookCode ? "second.skip" : "second.later")}
          </button>
        </p>
        <div class="actions">
          <button type="button" class="second-cancel" disabled={busy} onClick={onCancel}>{cancel}</button>
          <button type="submit" {...busyProps("primary", busy, !value.trim())}>{t("factor.turnOn")}</button>
        </div>
      </form>
    </div>
  );
}

/**
 * CodeForm asks for the code of a factor: the six digits of the app, or
 * while any is left a recovery code, in one field, which the server tells
 * apart. A wrong one is said with the tries left, the field emptied; the
 * third ends the wait. Where the browser's clock and the server's differ by
 * more than 30 s it says so.
 */
function CodeForm({ wait, step, id, submit, cancel, onCancel }: FormProps & { step: SecondStep }) {
  const [value, setValue] = useState("");
  const input = useRef<HTMLInputElement>(null);
  const { error, setError, busy, post } = useStep(wait, input);
  const lines = useRef(0); // the submit whose line may still be said (D31-D)
  useLayoutEffect(() => {
    input.current?.focus();
  }, []);
  const onSubmit = (ev: Event) => {
    ev.preventDefault();
    const given = value.trim();
    if (!given) return;
    if (!step.pending) {
      wait.passed({ token: "", code: given });
      return;
    }
    const digits = totpDigits(given);
    const answered = ++lines.current;
    post(async () => {
      const a = await wait.host.send({ pending: step.pending, code: given });
      // the server took the step: a TOTP code is the one it took, never a recovery code
      if (digits) void Promise.resolve().then(() => wait.host.codeTaken?.(digits)).catch(() => undefined);
      return a;
    }, false, (err) => {
      if (err.code !== "2fa_wrong") return false;
      const tries = err.params?.tries || 0;
      if (!tries) wait.ended(t("second.spent"));
      const say = (used: boolean) => setError(t(used ? "second.used" : "second.wrong", { tries }));
      // the refusal says a code this device took (the app's connect page), or the host is asked, perhaps over the bridge: the form
      // answers at once and says the line when the answer comes, a newer submit's line never overwritten by a late answer
      if (err.params?.used === true) say(true);
      else if (!digits || !wait.host.codeWasTaken) say(false);
      else {
        let was: boolean | Promise<boolean>;
        try {
          was = wait.host.codeWasTaken(digits);
        } catch {
          was = false;
        }
        if (typeof was === "boolean") say(was);
        else {
          void was.then(
            (yes) => {
              if (lines.current === answered) say(!!yes);
            },
            () => {
              if (lines.current === answered) say(false);
            },
          );
        }
      }
      setValue("");
      input.current?.focus();
      return true;
    });
  };
  const left = step.recovery_left;
  return (
    <form class="second-form" onSubmit={onSubmit}>
      <p class="muted second-text">{left > 0 ? t("second.textOrRecovery", { left }) : t("second.text")}</p>
      <Skew wait={wait} />
      <label><span>{t(left > 0 ? "factor.offCode" : "second.code")}</span> <input ref={input} type="text" id={id} class="mono" name="code"
        autocomplete="one-time-code" autocapitalize="none" spellcheck={false} inputMode={left > 0 ? "text" : "numeric"} value={value}
        onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
      <ResultLine cls="small second-error" role="alert" res={error} kept />
      {step.ask_manager && wait.host.askManager && <AskManager wait={wait} pending={step.pending} />}
      <div class="actions">
        <button type="button" class="second-cancel" onClick={onCancel}>{cancel}</button>
        <button type="submit" {...busyProps("primary", busy, !value.trim())}>{submit}</button>
      </div>
    </form>
  );
}

/**
 * AskManager is the way for a user who lost the factor: a button that asks who
 * may reset it, and the line that says the request was taken, the same
 * whoever is told (AP Mail v1.0, Block 8). Asked once, the button takes no
 * more clicks; it keeps the focus.
 */
function AskManager({ wait, pending }: { wait: CodeWait; pending: string }) {
  const [asked, setAsked] = useState(false);
  const [busy, setBusy] = useState(false);
  const button = useRef<HTMLButtonElement>(null);
  const [error, say] = useError();
  const ask = async () => {
    if (busy || asked) return;
    setBusy(true);
    say("", button.current);
    try {
      await wait.host.askManager?.(pending);
      setAsked(true);
    } catch (e) {
      const err = e as Refusal;
      if (err.code === "2fa_not_started") wait.ended(t("second.expired"));
      else say(err.message, button.current);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div class="second-other">
      <button ref={button} type="button" class="second-ask" aria-disabled={busy || asked} onClick={ask}>{t("second.askManager")}</button>
      <p class="small second-asked" role="status">{asked ? t("second.asked") : ""}</p>
      <ResultLine cls="small second-ask-error" role="alert" res={error} kept />
    </div>
  );
}

/** SetupCodeForm asks for the one-time code after a reset of the factor. A wrong one is said and the field emptied; the third ends the step at the server. */
function SetupCodeForm({ wait, step, id, submit, cancel, onCancel }: FormProps & { step: SecondCodeStep }) {
  const [value, setValue] = useState("");
  const input = useRef<HTMLInputElement>(null);
  const { error, setError, busy, post } = useStep(wait, input);
  useLayoutEffect(() => {
    input.current?.focus();
  }, []);
  const onSubmit = (ev: Event) => {
    ev.preventDefault();
    const given = value.trim();
    if (!given) return;
    post(() => wait.host.send({ pending: step.pending, code: given }), false, (err) => {
      if (err.code !== "2fa_setup_code_wrong") return false;
      setError(err.message);
      setValue("");
      input.current?.focus();
      return true;
    });
  };
  return (
    <form class="second-form" onSubmit={onSubmit}>
      <p class="second-text">{t("second.setupCodeText")}</p>
      <label><span>{t("code.label")}</span> <input ref={input} type="text" id={id} class="mono" name="setup_code" autocomplete="off"
        autocapitalize="none" spellcheck={false} value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
      <ResultLine cls="small second-error" role="alert" res={error} kept />
      <p class="muted small second-hint">{t("code.ask")}</p>
      <div class="actions">
        <button type="button" class="second-cancel" onClick={onCancel}>{cancel}</button>
        <button type="submit" {...busyProps("primary", busy, !value.trim())}>{submit}</button>
      </div>
    </form>
  );
}

/** Invited says who invited the user that signs in with a code, and to which apartments, each as text. */
function Invited({ invitation, at }: { invitation: SignInInvitation; at: RefObject<HTMLDivElement | null> }) {
  return (
    <div ref={at} tabIndex={-1} class="second-invited">
      <p>{t(invitation.apartments.length ? "second.invitedTo" : "second.invitedBy", { name: invitation.by })}</p>
      {invitation.apartments.length > 0 && (
        <ul>
          {invitation.apartments.map((a) => <li key={a.key}>{a.name}</li>)}
        </ul>
      )}
    </div>
  );
}

/** The providers a password step offers on this page: none in the app, whose WebView the providers refuse and whose way back would end in a browser that keeps no step, nor where the host has no start. */
function offered(wait: CodeWait, step: SecondPasswordStep): SecondPasswordStep["providers"] {
  return wait.host.startAtStep && !wait.host.inApp() ? step.providers || [] : [];
}

/**
 * ProviderRows are "Sign in with <provider>" per provider of the step; retry
 * labels a single one Retry, where it is the one that failed. The start keeps
 * the step's id and leaves the page. A browser that cannot keep it says so in
 * one sentence instead, and in the app, which offers none, one sentence names
 * the providers a browser would.
 */
function ProviderRows({ wait, step, busy, act, retry, fail }: { wait: CodeWait; step: SecondPasswordStep; busy: boolean; act: (run: () => Promise<void>, codes: boolean) => void; retry?: boolean; fail: (text: string) => void }) {
  const providers = offered(wait, step);
  if (wait.host.inApp() && step.providers?.length) {
    return <p class="notice small second-in-app" role="note">{t("second.providerInApp", { names: step.providers.map((p) => p.name).join(", ") })}</p>;
  }
  if (!providers.length) return null;
  if (!wait.host.keepsStep?.()) return <p class="notice small second-no-provider" role="note">{t("second.providerStorage")}</p>;
  const start = (key: string) => act(async () => {
    const url = await wait.host.startAtStep?.(step.pending, key);
    // left, Back or the card closed, meanwhile: the page stays
    if (url && !wait.over() && !wait.host.leaveForStep?.(step.pending, url)) fail(t("second.providerStorage"));
  }, false);
  return (
    <div class="login-provider-buttons second-providers">
      {providers.map((p) => (
        <button key={p.key} type="button" class="second-provider" data-provider={p.key} disabled={busy} onClick={() => start(p.key)}>
          {retry && providers.length === 1 ? t("second.retry") : t("login.with", { name: p.name })}
        </button>
      ))}
    </div>
  );
}

/** Unread says that the step could not be read again, and reads it once more at Retry. */
function Unread({ wait, back, cancel, onCancel }: FormProps & { back: Extract<ProviderBack, { unread: string }> }) {
  const [busy, setBusy] = useState(false);
  const said = useRef<HTMLParagraphElement>(null);
  useLayoutEffect(() => {
    said.current?.focus();
  }, []);
  return (
    <div class="second-form second-unread">
      <p ref={said} tabIndex={-1} class="notice second-why-failed" role="alert">{back.unread}</p>
      <div class="actions">
        <button type="button" class="second-cancel" disabled={busy} onClick={onCancel}>{cancel}</button>
        <button type="button" {...busyProps("primary second-read-again", busy)} onClick={() => {
          setBusy(true);
          readAgain(wait, back.then).finally(() => setBusy(false));
        }}>{t("second.retry")}</button>
      </div>
    </div>
  );
}

/** ForUser names whose step this is, where the step says so (read again after the way to a provider), so that no password or account goes to another's user unnoticed. */
function ForUser({ user }: { user?: string }) {
  return user ? <p class="second-for">{t("second.forUser", { user })}</p> : null;
}

/** What a view of the way back is given. */
type BackProps<B> = FormProps & { step: SecondPasswordStep; back: B };

/**
 * ProviderConfirm shows the account that came back before anything is stored,
 * as My profile does, with what it replaces: Link stores it and ends the
 * step, Cancel returns to the password. Every value is the provider's, shown
 * as text.
 */
function ProviderConfirm({ wait, step, back }: BackProps<Extract<ProviderBack, { confirm: string }>>) {
  const a = back.account;
  const title = useRef<HTMLParagraphElement>(null);
  const invited = useRef<HTMLDivElement>(null);
  const { error, busy, post } = useStep(wait, title);
  useLayoutEffect(() => {
    (invited.current || title.current)?.focus();
  }, []);
  const rows: [string, string][] = [["profile.confirm.email", a.email], ["profile.confirm.name", a.name]];
  const replaces = a.replaces.map((i) => i.email || i.username || i.subject).join(", ");
  return (
    <div class="second-form second-confirm" role="group">
      {step.invitation && <Invited invitation={step.invitation} at={invited} />}
      <p ref={title} class="link-confirm-title" tabIndex={-1}>{t("second.linkTitle", { account: a.email || a.name || a.username || a.subject, provider: a.provider_name, user: step.user || "" })}</p>
      <dl class="link-confirm-details">
        {rows.filter(([, v]) => v).map(([k, v]) => [<dt key={k + ":t"}>{t(k)}</dt>, <dd key={k + ":d"}>{v}</dd>])}
      </dl>
      {replaces && <p class="link-confirm-replaces small">{t("profile.confirm.replaces", { accounts: replaces })}</p>}
      <ResultLine cls="small second-error" role="alert" res={error} kept />
      <div class="actions">
        <button type="button" class="second-cancel" disabled={busy} onClick={() => {
          wait.back.value = null;
        }}>{t("action.cancel")}</button>
        <button type="button" {...busyProps("primary second-link", busy)} onClick={() => post(() => wait.host.send({ pending: step.pending, confirm: back.confirm, link: true }), true)}>
          {t("profile.confirm.link")}
        </button>
      </div>
    </div>
  );
}

/**
 * ProviderFailed says why the way to the provider gave no account, and offers
 * the ways on: the providers again, a password, or a new one-time code.
 */
function ProviderFailed({ wait, step, back, cancel, onCancel }: BackProps<Extract<ProviderBack, { failed: string }>>) {
  const said = useRef<HTMLParagraphElement>(null);
  const { error, setError, busy, act, post } = useStep(wait, said);
  useLayoutEffect(() => {
    said.current?.focus();
  }, []);
  return (
    <div class="second-form second-failed">
      {step.invitation && <Invited invitation={step.invitation} at={{ current: null }} />}
      <p ref={said} tabIndex={-1} class="notice second-why-failed" role="alert">{back.failed}</p>
      <ForUser user={step.user} />
      <p class="muted small">{t("second.providerCodeStays")}</p>
      <ProviderRows wait={wait} step={step} busy={busy} act={act} fail={setError} retry={back.same} />
      <div class="login-provider-buttons">
        <button type="button" class="second-password" disabled={busy} onClick={() => {
          wait.back.value = null;
        }}>{t("second.passwordTitle")}</button>
        <button type="button" class="second-codes" disabled={busy} onClick={() => {
          wait.tookCode = true;
          post(() => wait.host.send({ pending: step.pending, new_code: true }), true);
        }}>{t("second.newCode")}</button>
      </div>
      <ResultLine cls="small second-error" role="alert" res={error} kept />
      <div class="actions">
        <button type="button" class="second-cancel" disabled={busy} onClick={onCancel}>{cancel}</button>
      </div>
    </div>
  );
}

/** PasswordForm asks for a new password, twice, after a sign-in with a one-time code, or takes "Use one-time codes instead". */
function PasswordForm({ wait, step, id, cancel, onCancel }: FormProps & { step: SecondPasswordStep }) {
  const [password, setPassword] = useState("");
  const [again, setAgain] = useState("");
  const [refused, setRefused] = useState(0);
  const newRef = useRef<HTMLInputElement>(null);
  const againRef = useRef<HTMLInputElement>(null);
  const { error, setError, busy, act, post } = useStep(wait, newRef);
  const listWait = useListWait();
  const invited = useRef<HTMLDivElement>(null);
  // where the step says who invited, the focus there first, so that a screen reader and a phone say it before the field
  useLayoutEffect(() => {
    (invited.current || newRef.current)?.focus();
  }, []);
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (busy) return;
    const refuses = () => {
      const problem = newPasswordProblem(password, again, []);
      setError(!problem || problem.rule || problem.again ? "" : problem.text);
      if (!problem) return false;
      if (problem.rule) setRefused((r) => r + 1);
      (problem.again ? againRef : newRef).current?.focus();
      return true;
    };
    if (listWait.stops(ev, () => newRef.current?.value || "", refuses)) return;
    wait.tookCode = false;
    const at = wait.host.passwordAt;
    if (!at) throw new Error("this host sets no password at a step");
    post(() => at(step.pending, password), true);
  };
  return (
    <form class="second-form" onSubmit={submit}>
      {step.invitation && <Invited invitation={step.invitation} at={invited} />}
      <ForUser user={step.user} />
      <p class="second-text">{t("second.passwordText")}</p>
      <NewPassword ids={[id, id + "-again"]} label={t("users.password")} value={password} set={setPassword} again={again} setAgain={setAgain}
        inputRef={newRef} againRef={againRef} context={() => []} refused={refused} suggest />
      {listWait.question}
      <ResultLine cls="small second-error" role="alert" res={error} kept />
      <ProviderRows wait={wait} step={step} busy={busy} act={act} fail={setError} />
      <p class="second-other">
        <button type="button" class="second-codes" disabled={busy} onClick={() => {
          wait.tookCode = true;
          post(() => wait.host.send({ pending: step.pending, new_code: true }), true);
        }}>{t("second.useCodes")}</button>
      </p>
      <div class="actions">
        <button type="button" class="second-cancel" disabled={busy} onClick={onCancel}>{cancel}</button>
        <button type="submit" {...busyProps("primary", busy)}>{t("second.setPassword")}</button>
      </div>
    </form>
  );
}
