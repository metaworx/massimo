// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/Unlock.tsx
 *
 * The dialog that unlocks a running session, or sets a second factor up
 * (AP SecondFactor v1.14, Block 18; docs/api-v1.md, "Unlocking a session"),
 * drawn into the page's element unlock-ask. The warning at the top of the
 * page and the header's open it, and api() of app.js where a change is
 * refused for want of the second factor, which it then sends again
 * (askUnlock). What it asks follows who is in:
 *
 * - a user with a factor: the app's code or a recovery code, in one field;
 * - a user without one whose session lacks something: the one-time code,
 *   with "Set up 2FA", which Enter does too, or "Only this time", after
 *   which the next code is shown. Where the user signs in with codes alone
 *   and entered nothing in the last five minutes, "Set up 2FA" gives that
 *   code as the password too, shows the next one and then sets up, so that
 *   it is typed once;
 * - a user who needs no code to set one up (a session that lacks nothing,
 *   or one of a provider's user never given a code; D110-C): "Set up now",
 *   or "Later", which closes the dialog and makes no code.
 *
 * The same dialog asks whoever makes a change that needs a factor of them
 * too whether to set it up now or later with a one-time code (askChoose,
 * Block 20), and shows a one-time code made for oneself or another until
 * it is kept (keepCode).
 *
 * Once the session has given its code, who is in is read again and the
 * event stream opened anew, which from then on carries what the session
 * may see.
 *
 * A code given once is never taken off the screen but by the user: an ask
 * that comes while one is shown waits for it, and a sign-out leaves it
 * until it is kept.
 */

import { signal } from "@preact/signals";
import { useEffect, useRef, useState } from "preact/hooks";
import type { SecondFactorSecret } from "../api";
import { accountPath, loadIdentities } from "../shared/account";
import { ResultLine, useError } from "../shared/badge";
import { Modal } from "../shared/dialog";
import { Enrol, RecoveryCodes } from "../shared/factor";
import { FormFooter } from "../shared/field";
import { useLang } from "../shared/lang";
import { me } from "../shared/me";
import { busyProps } from "../shared/question";
import { mounter } from "../shared/region";
import { session, stillSession } from "../shared/session";
import { NewCode } from "../shared/setupcode";

/** How the dialog ended: the session unlocked or the factor set up (true), a one-time code chosen for later, or closed (false). */
type Answer = boolean | "code";

/** What the dialog is for: the session's unlocking, the choice a change asks for, or a code to be kept. */
type Mode = { mode: "unlock" } | { mode: "choose" } | { mode: "keep"; code: string; until?: string; text?: string };

/** The ask shown, and its answer. */
type Asking = Mode & {
  id: number;
  /** The user had a factor as the dialog opened; its title stays by that. */
  factor: boolean;
  done: (answer: Answer) => void;
};

const asking = signal<Asking | null>(null);

/** True while the dialog shows codes given once, which closing it would lose, or waits for them. */
const keeping = signal(false);

let asks = 0;

/** The answer of the ask shown last, which one that has to wait waits for. */
let last: Promise<Answer> = Promise.resolve(false);

/**
 * show puts the dialog up for what, in place of one that is up, and answers
 * once it ends; false at once where nobody is in. While the one that is up
 * shows or waits for codes given once, it comes after it instead, and not
 * at all where the user has signed out meanwhile.
 */
function show(what: Mode): Promise<Answer> {
  const m = me.peek();
  if (!m?.user || !mount()) return Promise.resolve(false);
  if (keeping.peek()) {
    const n = session();
    return last.then(() => (stillSession(n) ? show(what) : false));
  }
  asking.peek()?.done(false);
  last = new Promise<Answer>((resolve) => {
    const mine: Asking = {
      ...what,
      id: ++asks,
      factor: !!m.user?.second_factor,
      done: (answer) => {
        if (asking.peek() !== mine) return;
        keeping.value = false;
        asking.value = null;
        resolve(answer);
      },
    };
    keeping.value = what.mode === "keep";
    asking.value = mine;
  });
  return last;
}

let open: Promise<boolean> | null = null;

/**
 * askUnlock shows the dialog and answers true once the session has given
 * its code or the factor is set up, false where it was closed. A second ask
 * while it is open waits for the same answer. False at once where nobody is
 * in with a session.
 */
export function askUnlock(): Promise<boolean> {
  if (me.peek()?.token?.kind !== "session") return Promise.resolve(false);
  open ||= show({ mode: "unlock" }).then((answer) => {
    open = null;
    return answer === true;
  });
  return open;
}

/**
 * askChoose asks how whoever makes a change that needs a second factor of
 * them too comes by one: "setUp" once they have set it up here, "code" for
 * later with a one-time code, null where they called it off.
 */
export async function askChoose(): Promise<"setUp" | "code" | null> {
  const answer = await show({ mode: "choose" });
  return answer === "code" ? "code" : answer ? "setUp" : null;
}

/** keepCode shows a one-time code until it is kept; text says whose it is, where it is not one's own. */
export async function keepCode(code: string, until?: string, text?: string): Promise<void> {
  await show({ mode: "keep", code, until, text });
}

/** closeUnlock closes the dialog as Cancel does, at a sign-out; but not while it shows or waits for codes given once, which may be the only way back in. */
export function closeUnlock(): void {
  if (!keeping.peek()) asking.peek()?.done(false);
}

/** unlocked reads again what the session may do now, and opens its event stream anew. */
async function unlocked(): Promise<void> {
  await loadMe();
  closeEvents();
  connectEvents();
}

/** What the dialog shows: its first question, the factor being set up, the recovery codes, or the next one-time code. */
type At =
  | { at: "ask" }
  | { at: "enrol"; secret: SecondFactorSecret }
  | { at: "codes"; codes: string[]; endFailed: boolean }
  | { at: "code"; code: string; until?: string; proof?: string };

/** The next one-time code, as unlocking answers it, with a proof of the password where one was asked. */
type Unlocked = { setup_code?: string; setup_code_expires_at?: string; proof?: string };

/** The dialog's content for one ask. */
function Content({ a }: { a: Asking }) {
  useLang();
  const m = me.peek();
  const name = m?.user?.name || "";
  const factor = !!m?.user?.second_factor;
  const choose = a.mode === "choose";
  // no code is asked of a setup where the session lacks nothing, or the server says so
  const free = choose || (!factor && (!m?.withheld?.length || !!m?.setup_without_code));
  const [at, setAt] = useState<At>({ at: "ask" });
  const [value, setValue] = useState("");
  const [error, setError] = useError();
  const [busy, setBusy] = useState(false);
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    input.current?.focus();
  }, []);
  const run = async (fn: () => Promise<void>) => {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      await fn();
    } catch (e) {
      keeping.value = false;
      // signed out meanwhile: there is nothing left to ask
      if (!me.peek()) a.done(false);
      const err = e as Error & { code?: string };
      setError(err.code === "2fa_code_wrong" ? t("factor.wrongCode") : err.message, input.current);
      if (err.code === "2fa_code_wrong" || err.code === "2fa_setup_code_wrong") {
        setValue("");
        input.current?.focus();
      }
    } finally {
      setBusy(false);
    }
  };
  // the next code first on the screen, and only then who is in read again: a read that fails must not lose it
  const showCode = (got: Unlocked & { setup_code: string }) => {
    setAt({ at: "code", code: got.setup_code, until: got.setup_code_expires_at, proof: got.proof });
    unlocked().catch(() => {});
  };
  // the session unlocked with what was typed: a factor's code, or a one-time code, whose next one the answer holds
  const unlock = () => run(async () => {
    keeping.value = true;
    const got = await apiRequest<Unlocked>("POST", "api/v1/me/second-factor", { code: value.trim() });
    if (got.setup_code) {
      showCode({ ...got, setup_code: got.setup_code });
      return;
    }
    await unlocked();
    a.done(true);
  });
  // a user who signs in with codes alone and has to give the password again: their code is that too
  const codeIsPassword = async () =>
    !m?.user?.has_password && !(m?.password_until && Date.parse(m.password_until) > Date.now()) && !(await loadIdentities(name)).length;
  const start = async (body?: { code: string }, proof?: string) => {
    const secret = await api<SecondFactorSecret>("POST", accountPath(name, "/second-factor"), body, proof ? { "X-Massimo-Password-Proof": proof } : undefined);
    setAt({ at: "enrol", secret });
  };
  const setUp = () => run(async () => {
    if (free) return start();
    if (!(await codeIsPassword())) return start({ code: value.trim() });
    keeping.value = true;
    const got = await apiRequest<Unlocked & { setup_code: string }>("POST", "api/v1/me/second-factor", { code: value.trim(), proof: true });
    showCode(got);
  });
  // the code kept: on to the setup where it was asked for, else done
  const kept = (proof?: string) => {
    if (!proof) {
      a.done(true);
      return;
    }
    keeping.value = false;
    setAt({ at: "ask" });
    if (!me.peek()) a.done(false);
    else run(() => start(undefined, proof));
  };
  const confirm = async (code: string, endOthers: boolean) => {
    keeping.value = true;
    try {
      const on = await api<{ recovery_codes: string[]; end_failed?: boolean }>("PUT", accountPath(name, "/second-factor"), { code, end_others: endOthers });
      setAt({ at: "codes", codes: on.recovery_codes, endFailed: !!on.end_failed });
      unlocked().catch(() => {});
    } catch (e) {
      keeping.value = false;
      if (!me.peek()) a.done(false);
      throw e;
    }
  };
  if (a.mode === "keep") return <NewCode code={a.code} until={a.until} text={a.text} done={() => a.done(true)} />;
  if (at.at === "enrol") return <Enrol id="unlock-factor" secret={at.secret} send={confirm} onCancel={() => a.done(false)} />;
  if (at.at === "codes") return <RecoveryCodes codes={at.codes} endFailed={at.endFailed} done={() => a.done(true)} />;
  if (at.at === "code") return <NewCode code={at.code} until={at.until} done={() => kept(at.proof)} />;
  if (free) {
    return (
      <div class="unlock-form">
        <p class="unlock-text">{t(choose ? "unlock.chooseText" : "unlock.setupText")}</p>
        <ResultLine cls="small unlock-error" role="alert" res={error} kept />
        <div class="actions unlock-choice">
          {choose && <button type="button" class="unlock-cancel" onClick={() => a.done(false)}>{t("action.cancel")}</button>}
          <button type="button" class="unlock-later" onClick={() => a.done(choose ? "code" : false)}>{t(choose ? "second.later" : "unlock.later")}</button>
          <button type="button" {...busyProps("primary unlock-setup", busy)} onClick={setUp}>{t("unlock.setUpNow")}</button>
        </div>
      </div>
    );
  }
  const given = !!value.trim();
  return (
    <form class="unlock-form" onSubmit={(ev) => {
      ev.preventDefault();
      if (!given) return;
      if (factor) unlock();
      else setUp();
    }}>
      <p class="unlock-text">{t(factor ? "unlock.codeText" : "unlock.oneTimeText")}</p>
      <label><span>{t(factor ? "factor.offCode" : "code.label")}</span> <input ref={input} type="text" id="unlock-code" class="mono"
        name={factor ? "code" : "setup_code"} autocomplete={factor ? "one-time-code" : "off"} autocapitalize="none" spellcheck={false}
        value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
      <ResultLine cls="small unlock-error" role="alert" res={error} kept />
      {!factor && <p class="muted small">{t("code.ask")}</p>}
      {factor ? <FormFooter submit={t("unlock.submit")} busy={busy} off={!given} cancel={() => a.done(false)} /> : (
        <div class="actions unlock-choice">
          <button type="button" class="unlock-cancel" onClick={() => a.done(false)}>{t("action.cancel")}</button>
          <button type="button" {...busyProps("unlock-once", busy, !given)} onClick={unlock}>{t("unlock.once")}</button>
          <button type="submit" {...busyProps("primary unlock-setup", busy, !given)}>{t("unlock.setUp")}</button>
        </div>
      )}
    </form>
  );
}

/** Unlock is the dialog, shown while an ask waits; its close is a Cancel. */
function Unlock() {
  useLang();
  const a = asking.value;
  return (
    <Modal shown={!!a} title={t(a?.mode === "keep" ? "code.label" : a?.factor ? "second.title" : "second.setupTitle")} cls="unlock-ask" held={keeping.value} onClose={() => a?.done(false)}>
      {a && <Content key={a.id} a={a} />}
    </Modal>
  );
}

/** The dialog's place, the element of the page with the id unlock-ask, drawn at the first ask. */
const mount = mounter("unlock-ask", () => <Unlock />);
