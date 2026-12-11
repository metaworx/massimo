// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/profile/Factor.tsx
 *
 * My profile's second factor (AP SecondFactor v1.4, Block 7;
 * docs/api-v1.md, "The second factor"): a fold that says whether it is
 * on, and turns it on and off. Turn on asks the server for a secret (the
 * password asked first, D78-B), shows it as a QR code, as text to type
 * and as a link, and takes the app's first code, with the choice to end
 * the user's other sessions and keys; the ten recovery codes then come,
 * once, until the user says they are kept (both shared/factor.tsx). On, it says since when and how
 * many recovery codes are left, and gives new codes or turns the factor
 * off, each once confirmed. The server asks for the password as for any
 * change that gives access, unless one was entered a moment before, and
 * for a code of the factor: where none was entered in the last 5 minutes,
 * the question has a field for one (D90-D). The address #profile?factor starts Turn on by itself, once the
 * factor is read to be off (AP SecondFactor v1.8, Block 12). The secret
 * and the codes are this part's own state alone, and go with it.
 */

import type { ComponentChildren } from "preact";
import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { SecondFactor, SecondFactorSecret, User } from "../api";
import type { Outcome } from "../shared/action";
import { Notice, ResultLine } from "../shared/badge";
import { RecoveryCodes, Secret } from "../shared/factor";
import { Switch } from "../shared/field";
import { Fold } from "../shared/fold";
import { useLang } from "../shared/lang";
import { type Asked, busyProps, Question, useAsk, useBusy } from "../shared/question";
import { me } from "../shared/me";
import { session, stillSession } from "../shared/session";
import { confirmFactor, factorChanged, readFactor, renewCodes, startFactor, turnOffFactor } from "./send";
import { profile } from "./store";

/** What the fold shows: where it stands, or one of its steps. */
type Step =
  | { at: "view" }
  | { at: "enrol"; secret: SecondFactorSecret }
  | { at: "codes"; codes: string[]; endFailed: boolean };

type Refusal = Error & { code?: string };

/**
 * CodeEntry is the field for the app's first code and the button that
 * sends it, Cancel beside it, which is off while the request runs, so
 * that recovery codes on their way are not dropped. A code the server
 * refuses as wrong empties the field and says so; send handles what else
 * ends the step.
 */
function CodeEntry({ submit, send, onCancel, children }: {
  submit: string;
  send: (code: string) => Promise<void>;
  onCancel: () => void;
  children?: ComponentChildren;
}) {
  const [value, setValue] = useState("");
  const [error, setError] = useState("");
  const sending = useBusy();
  const input = useRef<HTMLInputElement>(null);
  const onSubmit = (ev: Event) => {
    ev.preventDefault();
    const given = value.trim();
    if (!given) return;
    sending.run(async () => {
      setError("");
      try {
        await send(given);
      } catch (e) {
        const err = e as Refusal;
        if (err.code === "2fa_code_wrong") setValue("");
        setError(err.code === "2fa_code_wrong" ? t("factor.wrongCode") : err.message);
        input.current?.focus();
      }
    });
  };
  return (
    <form class="second-form factor-form" onSubmit={onSubmit}>
      <label><span>{t("second.code")}</span> <input ref={input} type="text" id="me-factor-code" class="mono" name="code" autocomplete="one-time-code"
        inputMode="numeric" maxLength={7} value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
      <p class="small bad second-error" role="alert">{error}</p>
      {children}
      <div class="actions">
        <span class="actions-right">
          <button type="button" class="factor-cancel" disabled={sending.busy} onClick={onCancel}>{t("action.cancel")}</button>
          <button type="submit" {...busyProps("primary", sending.busy, !value.trim())}>{submit}</button>
        </span>
      </div>
    </form>
  );
}

/**
 * FactorQuestion asks before a change of the factor, under its button
 * (Question): what it does, and a field for a code of the factor where none
 * was just entered, or the server says it wants one. The field may stay
 * empty: the password's question, where it comes, takes a code too. Enter
 * in the field sends. A refusal is said under the text, and the question
 * stays; cls names it.
 */
function FactorQuestion({ ask, cls, text, yes, send }: { ask: Asked; cls: string; text: string; yes: string; send: (code: string) => Promise<void> }) {
  const [error, setError] = useState("");
  const [asks, setAsks] = useState(() => !(Date.parse(me.peek()?.code_until || "") > Date.now()));
  const [code, setCode] = useState("");
  const go = async () => {
    setError("");
    try {
      await send(code.trim());
    } catch (e) {
      const err = e as Refusal;
      if (err.code === "2fa_code_needed") setAsks(true);
      if (err.code === "2fa_code_wrong") setCode("");
      setError(err.code === "2fa_code_wrong" ? t("factor.wrongCode") : err.message);
    }
  };
  return (
    <Question ask={ask} cls={"factor-ask " + cls} text={text} yes={yes} onYes={go}>
      <form class="second-form factor-form" onSubmit={(ev) => {
        ev.preventDefault();
        ask.sending.run(go);
      }}>
        {asks && (
          <label><span>{t("factor.offCode")}</span> <input type="text" id="me-factor-again" class="mono" name="code" autocomplete="one-time-code"
            maxLength={16} value={code} onInput={(ev) => setCode(ev.currentTarget.value)} /></label>
        )}
        <p class="small bad second-error" role="alert">{error}</p>
      </form>
    </Question>
  );
}

/** Enrol shows a new secret (shared/factor.tsx) and takes the app's first code. */
function Enrol({ secret, send, onCancel }: { secret: SecondFactorSecret; send: (code: string, endOthers: boolean) => Promise<void>; onCancel: () => void }) {
  const [endOthers, setEndOthers] = useState(false);
  const top = useRef<HTMLParagraphElement>(null);
  // the focus on the text above the QR code, not on the field below it, which a phone would scroll to
  useLayoutEffect(() => {
    top.current?.focus();
  }, []);
  return (
    <div class="factor-enrol">
      <Secret secret={secret} id="me-factor-secret" top={top} />
      <p>{t("factor.firstCode")}</p>
      <CodeEntry submit={t("factor.turnOn")} onCancel={onCancel} send={(code) => send(code, endOthers)}>
        <Switch id="me-factor-end-others" name="end_others" label={t("factor.endOthers")} checked={endOthers} onChange={setEndOthers} />
        <p class="muted small">{t("factor.endOthersHint")}</p>
      </CodeEntry>
    </div>
  );
}

/**
 * Factor is the fold. What it says is read as it is opened, and again
 * with every read of My profile; a read that a later one has overtaken is
 * dropped. An answer after a sign-out changes nothing.
 */
export function Factor({ u }: { u: User }) {
  useLang();
  const [factor, setFactor] = useState<SecondFactor | null>(null);
  const [step, setStep] = useState<Step>({ at: "view" });
  const [said, setSaid] = useState<Outcome | null>(null);
  const starting = useBusy();
  const offAsk = useAsk<HTMLButtonElement>();
  const renewAsk = useAsk<HTMLButtonElement>();
  const open = profile.factorOpen;
  const reads = profile.reads;
  // biome-ignore lint/correctness/useExhaustiveDependencies: read again with every read of My profile
  useEffect(() => {
    if (!open) return;
    let overtaken = false;
    const n = session();
    readFactor(u.name).then(
      (f) => {
        if (!overtaken && stillSession(n)) setFactor(f);
      },
      (e: Error) => {
        if (!overtaken && stillSession(n)) setSaid({ text: t("users.failed", { name: u.name, error: e.message }), ok: false });
      },
    );
    return () => {
      overtaken = true;
    };
  }, [u.name, u.second_factor, open, reads]);

  const view = () => setStep({ at: "view" });
  const turnOn = () => starting.run(async () => {
    setSaid(null);
    const n = session();
    try {
      const secret = await startFactor(u.name);
      if (stillSession(n)) setStep({ at: "enrol", secret });
    } catch (e) {
      if (stillSession(n)) setSaid({ text: (e as Error).message, ok: false });
    }
  });
  // the setup asked for by the page's address: started once the factor is
  // read to be off; nothing to start where it is on or a step is under way
  const asked = profile.factorAsked;
  // biome-ignore lint/correctness/useExhaustiveDependencies: turnOn is of this drawing
  useEffect(() => {
    if (!asked) return;
    if (!u.second_factor && step.at === "view" && (!factor || factor.enabled)) return; // not read yet, or read before a reset
    profile.factorAsked = false;
    if (!u.second_factor && step.at === "view") turnOn();
  }, [asked, factor, step.at, u.second_factor]);
  const confirm = async (code: string, endOthers: boolean) => {
    const n = session();
    try {
      const on = await confirmFactor(u.name, code, endOthers);
      if (!stillSession(n)) return;
      setFactor({ enabled: true, recovery_left: on.recovery_codes.length });
      setStep({ at: "codes", codes: on.recovery_codes, endFailed: !!on.end_failed });
      factorChanged();
    } catch (e) {
      if ((e as Refusal).code !== "2fa_enrol_not_started") throw e;
      if (!stillSession(n)) return;
      setSaid({ text: (e as Error).message, ok: false });
      view(); // the secret is gone at the server: Turn on gives a new one
    }
  };
  const turnOff = async (code: string) => {
    const n = session();
    await turnOffFactor(u.name, code);
    if (!stillSession(n)) return;
    offAsk.done(false);
    setFactor({ enabled: false });
    setSaid({ text: t("factor.turnedOff"), ok: true });
    factorChanged();
  };
  const renew = async (code: string) => {
    const n = session();
    const got = await renewCodes(u.name, code);
    if (!stillSession(n)) return;
    renewAsk.done(false);
    setStep({ at: "codes", codes: got.recovery_codes, endFailed: false });
    factorChanged();
  };

  let body: ComponentChildren = null;
  if (step.at === "enrol") body = <Enrol secret={step.secret} send={confirm} onCancel={view} />;
  else if (step.at === "codes") body = <RecoveryCodes codes={step.codes} endFailed={step.endFailed} done={view} />;
  else if (factor && !factor.enabled) {
    body = (
      <>
        <p class="muted factor-state">{t("factor.isOff")}</p>
        <div class="actions">
          <span class="actions-right">
            <button type="button" id="me-factor-on" {...busyProps("primary", starting.busy)} onClick={turnOn}>{t("factor.turnOn")}</button>
          </span>
        </div>
      </>
    );
  } else if (factor) {
    body = (
      <>
        <p class="factor-state">
          {factor.since ? t("factor.onSince", { date: fmtShortTime(Date.parse(factor.since)) }) : t("factor.isOn")}
        </p>
        <p class="muted small factor-left">{t("factor.left", { left: factor.recovery_left || 0 })}</p>
        {factor.secret_lost && <Notice cls="small factor-lost" text={t("factor.lost")} />}
        {!factor.secret_lost && factor.codes_closed && <Notice cls="small factor-closed" text={t("factor.closed")} />}
        {!factor.secret_lost && (
          <div class="actions">
            <span class="actions-right">
              <button type="button" id="me-factor-off" ref={offAsk.ref} disabled={offAsk.sending.busy || renewAsk.sending.busy} onClick={() => {
                setSaid(null);
                offAsk.ask();
              }}>{t("factor.turnOff")}</button>
              {offAsk.asking && <FactorQuestion ask={offAsk} cls="factor-off" text={t("factor.offText")} yes={t("factor.turnOff")} send={turnOff} />}
              <button type="button" id="me-factor-renew" ref={renewAsk.ref} disabled={offAsk.sending.busy || renewAsk.sending.busy} onClick={() => {
                setSaid(null);
                renewAsk.ask();
              }}>{t("factor.newCodes")}</button>
              {renewAsk.asking && <FactorQuestion ask={renewAsk} cls="factor-renew" text={t("factor.renewText")} yes={t("factor.newCodes")} send={renew} />}
            </span>
          </div>
        )}
      </>
    );
  }
  return (
    <Fold id="me-factor" cls="" open={open} onToggle={(o) => { profile.factorOpen = o; }} summary={t("factor.title")} summaryProps={{ id: "me-factor-title" }}>
      {body}
      <ResultLine id="me-factor-msg" cls="small cubes-msg" role="status" res={said} />
    </Fold>
  );
}
