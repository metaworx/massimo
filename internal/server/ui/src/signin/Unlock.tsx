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

/** The ask shown, and its answer: whether the session was unlocked or the factor set up. */
interface Asking {
  id: number;
  /** The user had a factor as the dialog opened; its title stays by that. */
  factor: boolean;
  done: (ok: boolean) => void;
}

const asking = signal<Asking | null>(null);

/** True while the dialog shows codes given once, which closing it would lose, or waits for them. */
const keeping = signal(false);

let asks = 0;
let open: Promise<boolean> | null = null;

/**
 * askUnlock shows the dialog and answers true once the session has given
 * its code or the factor is set up, false where it was closed. A second ask
 * while it is open waits for the same answer. False at once where nobody is
 * in with a session.
 */
export function askUnlock(): Promise<boolean> {
  const m = me.peek();
  if (!m?.user || m.token?.kind !== "session" || !mount()) return Promise.resolve(false);
  open ||= new Promise<boolean>((resolve) => {
    const mine: Asking = {
      id: ++asks,
      factor: !!m.user?.second_factor,
      done: (ok) => {
        if (asking.peek() !== mine) return;
        keeping.value = false;
        asking.value = null;
        open = null;
        resolve(ok);
      },
    };
    asking.value = mine;
  });
  return open;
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
  // no code is asked of a setup where the session lacks nothing, or the server says so
  const free = !factor && (!m?.withheld?.length || !!m?.setup_without_code);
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
  if (at.at === "enrol") return <Enrol id="unlock-factor" secret={at.secret} send={confirm} onCancel={() => a.done(false)} />;
  if (at.at === "codes") return <RecoveryCodes codes={at.codes} endFailed={at.endFailed} done={() => a.done(true)} />;
  if (at.at === "code") return <NewCode code={at.code} until={at.until} done={() => a.done(true)} />;
  if (free) {
    return (
      <div class="unlock-form">
        <p class="unlock-text">{t("unlock.setupText")}</p>
        <p class="small bad unlock-error" role="alert">{error}</p>
        <div class="actions">
          <button type="button" class="unlock-later" onClick={() => a.done(false)}>{t("unlock.later")}</button>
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
    <Modal shown={!!a} title={t(a?.factor ? "second.title" : "second.setupTitle")} cls="unlock-ask" held={keeping.value} onClose={() => a?.done(false)}>
      {a && <Content key={a.id} a={a} />}
    </Modal>
  );
}

/** The dialog's place, the element of the page with the id unlock-ask, drawn at the first ask. */
const mount = mounter("unlock-ask", () => <Unlock />);
