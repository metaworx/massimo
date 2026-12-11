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
 *   with "Set up 2FA" or "Only this time", after which the next code is
 *   shown;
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
 */

import { signal } from "@preact/signals";
import { useEffect, useRef, useState } from "preact/hooks";
import type { SecondFactorSecret } from "../api";
import { userPath } from "../shared/account";
import { Modal } from "../shared/dialog";
import { Enrol, RecoveryCodes } from "../shared/factor";
import { FormFooter } from "../shared/field";
import { useLang } from "../shared/lang";
import { me } from "../shared/me";
import { busyProps } from "../shared/question";
import { mounter } from "../shared/region";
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

/** show puts the dialog up for what, in place of one that is up, and answers once it ends; false at once where nobody is in. */
function show(what: Mode): Promise<Answer> {
  const m = me.peek();
  if (!m?.user || !mount()) return Promise.resolve(false);
  asking.peek()?.done(false);
  return new Promise<Answer>((resolve) => {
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

/** closeUnlock closes the dialog as Cancel does: at a sign-out. */
export function closeUnlock(): void {
  asking.peek()?.done(false);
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
  | { at: "code"; code: string; until?: string };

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
  const [error, setError] = useState("");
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
      const err = e as Error & { code?: string };
      setError(err.code === "2fa_code_wrong" ? t("factor.wrongCode") : err.message);
      if (err.code === "2fa_code_wrong" || err.code === "2fa_setup_code_wrong") {
        setValue("");
        input.current?.focus();
      }
    } finally {
      setBusy(false);
    }
  };
  // the session unlocked with what was typed: a factor's code, or a one-time code, whose next one the answer holds
  const unlock = () => run(async () => {
    keeping.value = true;
    const got = await apiRequest<{ setup_code?: string; setup_code_expires_at?: string }>("POST", "api/v1/me/second-factor", { code: value.trim() });
    await unlocked();
    if (!got.setup_code) a.done(true);
    else setAt({ at: "code", code: got.setup_code, until: got.setup_code_expires_at });
  });
  const setUp = () => run(async () => {
    const secret = await api<SecondFactorSecret>("POST", userPath(name) + "/second-factor", free ? undefined : { code: value.trim() });
    setAt({ at: "enrol", secret });
  });
  const confirm = async (code: string, endOthers: boolean) => {
    keeping.value = true;
    try {
      const on = await api<{ recovery_codes: string[]; end_failed?: boolean }>("PUT", userPath(name) + "/second-factor", { code, end_others: endOthers });
      await unlocked();
      setAt({ at: "codes", codes: on.recovery_codes, endFailed: !!on.end_failed });
    } catch (e) {
      keeping.value = false;
      throw e;
    }
  };
  if (a.mode === "keep") return <NewCode code={a.code} until={a.until} text={a.text} done={() => a.done(true)} />;
  if (at.at === "enrol") return <Enrol id="unlock-factor" secret={at.secret} send={confirm} onCancel={() => a.done(false)} />;
  if (at.at === "codes") return <RecoveryCodes codes={at.codes} endFailed={at.endFailed} done={() => a.done(true)} />;
  if (at.at === "code") return <NewCode code={at.code} until={at.until} done={() => a.done(true)} />;
  if (free) {
    return (
      <div class="unlock-form">
        <p class="unlock-text">{t(choose ? "unlock.chooseText" : "unlock.setupText")}</p>
        <p class="small bad unlock-error" role="alert">{error}</p>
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
      if (given) unlock();
    }}>
      <p class="unlock-text">{t(factor ? "unlock.codeText" : "unlock.oneTimeText")}</p>
      <label><span>{t(factor ? "factor.offCode" : "code.label")}</span> <input ref={input} type="text" id="unlock-code" class="mono"
        name={factor ? "code" : "setup_code"} autocomplete={factor ? "one-time-code" : "off"} autocapitalize="none" spellcheck={false}
        value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
      <p class="small bad unlock-error" role="alert">{error}</p>
      {!factor && <p class="muted small">{t("code.ask")}</p>}
      {factor ? <FormFooter submit={t("unlock.submit")} busy={busy} off={!given} cancel={() => a.done(false)} /> : (
        <div class="actions unlock-choice">
          <button type="button" class="unlock-cancel" onClick={() => a.done(false)}>{t("action.cancel")}</button>
          <button type="submit" {...busyProps("unlock-once", busy, !given)}>{t("unlock.once")}</button>
          <button type="button" {...busyProps("primary unlock-setup", busy, !given)} onClick={setUp}>{t("unlock.setUp")}</button>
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
