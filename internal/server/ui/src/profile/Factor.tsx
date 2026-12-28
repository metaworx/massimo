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
 * the question has a field for one (D90-D). Where the server wants the
 * one-time code before a setup, Turn on asks for it first (Block 18). A
 * user with an account at a provider has a switch that has the provider's
 * sign-in ask the factor too, off at first and greyed while there is no
 * factor, each way taking a code. The address #profile?factor starts Turn on by itself, once the
 * factor is read to be off (AP SecondFactor v1.8, Block 12). The summary
 * says where the factor stands in a badge beside its title, as Change
 * password's says when the password was set: "active" where the user has
 * one, "required" where the user needs one and has none, nothing else (AP
 * UiCleanup, Block 12). The secret and the codes are this part's own state
 * alone, and go with it.
 */

import type { ComponentChildren } from "preact";
import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { SecondFactor, SecondFactorSecret, User } from "../api";
import type { Outcome } from "../shared/action";
import { Badge, Notice, ResultLine, useError } from "../shared/badge";
import { loadIdentities } from "../shared/account";
import { Enrol, RecoveryCodes } from "../shared/factor";
import { Switch } from "../shared/field";
import { Foldable } from "../shared/fold";
import { useLang } from "../shared/lang";
import { type Asked, busyProps, Question, useAsk, useBusy } from "../shared/question";
import { factorMissing, me } from "../shared/me";
import { session, stillSession } from "../shared/session";
import { askAtProvider, confirmFactor, factorChanged, readFactor, renewCodes, startFactor, turnOffFactor } from "./send";
import { profile } from "./store";
import { fmtShortTime } from "../shared/time";

/** What the fold shows: where it stands, or one of its steps. */
type Step =
  | { at: "view" }
  | { at: "oneTime" }
  | { at: "enrol"; secret: SecondFactorSecret }
  | { at: "codes"; codes: string[]; endFailed: boolean };

type Refusal = Error & { code?: string };

/**
 * FactorQuestion asks before a change of the factor, under its button
 * (Question): what it does, and a field for a code of the factor where none
 * was just entered, the change wants one in any case (always), or the
 * server says so. The field may stay empty: the password's question, where
 * it comes, takes a code too. Enter in the field sends. warns marks a
 * change that weakens the account, which the question then shows as a
 * warning. A refusal is said under the text, and the question
 * stays; cls names it.
 */
function FactorQuestion({ ask, cls, text, yes, send, always, warns }: { ask: Asked; cls: string; text: string; yes: string; send: (code: string) => Promise<void>; always?: boolean; warns?: boolean }) {
  const [error, setError] = useError();
  const [asks, setAsks] = useState(() => always || !(Date.parse(me.peek()?.code_until || "") > Date.now()));
  const [code, setCode] = useState("");
  const field = useRef<HTMLInputElement>(null);
  const go = async () => {
    setError("");
    try {
      await send(code.trim());
    } catch (e) {
      const err = e as Refusal;
      if (err.code === "2fa_code_needed") setAsks(true);
      if (err.code === "2fa_code_wrong") setCode("");
      setError(err.code === "2fa_code_wrong" ? t("factor.wrongCode") : err.message, () => field.current); // the field is drawn by the answer that asks for a code
    }
  };
  return (
    <Question ask={ask} kind={warns ? "warning" : undefined} cls={"factor-ask " + cls} text={text} yes={yes} onYes={go}>
      <form class="second-form factor-form" onSubmit={(ev) => {
        ev.preventDefault();
        ask.sending.run(go);
      }}>
        {asks && (
          <label><span>{t("factor.offCode")}</span> <input ref={field} type="text" id="me-factor-again" class="mono" name="code" autocomplete="one-time-code"
            maxLength={16} value={code} onInput={(ev) => setCode(ev.currentTarget.value)} /></label>
        )}
        <ResultLine cls="small second-error" role="alert" res={error} kept />
      </form>
    </Question>
  );
}

/** OneTime asks for the one-time code a setup takes, and starts it with it. */
function OneTime({ send, onCancel }: { send: (code: string) => Promise<void>; onCancel: () => void }) {
  const [value, setValue] = useState("");
  const [error, setError] = useError();
  const sending = useBusy();
  const input = useRef<HTMLInputElement>(null);
  useLayoutEffect(() => {
    input.current?.focus();
  }, []);
  return (
    <form class="second-form factor-form factor-one-time" onSubmit={(ev) => {
      ev.preventDefault();
      const given = value.trim();
      if (!given) return;
      sending.run(async () => {
        setError("");
        try {
          await send(given);
        } catch (e) {
          if ((e as Refusal).code === "2fa_setup_code_wrong") setValue("");
          setError((e as Error).message, input.current);
          input.current?.focus();
        }
      });
    }}>
      <p>{t("factor.oneTimeText")}</p>
      <label><span>{t("code.label")}</span> <input ref={input} type="text" id="me-factor-one-time" class="mono" name="setup_code" autocomplete="off"
        autocapitalize="none" spellcheck={false} value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
      <ResultLine cls="small second-error" role="alert" res={error} kept />
      <p class="muted small">{t("code.ask")}</p>
      <div class="actions">
        <span class="actions-right">
          <button type="button" class="factor-cancel" disabled={sending.busy} onClick={onCancel}>{t("action.cancel")}</button>
          <button type="submit" {...busyProps("primary", sending.busy, !value.trim())}>{t("factor.continue")}</button>
        </span>
      </div>
    </form>
  );
}

/**
 * useProviderNames is the names of the providers the user name has an
 * account at, "" for none, while they are read, and for no name: read with
 * every read of My profile.
 */
export function useProviderNames(name: string | undefined): string {
  const [read, setRead] = useState({ of: "", names: "" });
  const reads = profile.reads;
  // biome-ignore lint/correctness/useExhaustiveDependencies: read again with every read of My profile
  useEffect(() => {
    if (!name) return;
    let overtaken = false;
    const n = session();
    loadIdentities(name).then(
      (list) => {
        if (overtaken || !stillSession(n)) return;
        setRead({ of: name, names: [...new Set(list.map((i) => profile.providers.find((p) => p.key === i.provider)?.name || i.provider))].join(", ") });
      },
      () => {},
    );
    return () => {
      overtaken = true;
    };
  }, [name, reads]);
  return read.of === name ? read.names : "";
}

/** AtProvider is the switch that has the sign-in through the user's providers ask the factor too; nothing for a user without an account at one. */
function AtProvider({ u, enabled }: { u: User; enabled: boolean }) {
  const ask = useAsk<HTMLButtonElement>();
  const providers = useProviderNames(u.name);
  if (!providers) return null;
  const on = !!u.provider_2fa;
  const send = async (code: string) => {
    const n = session();
    await askAtProvider(u.name, !on, code);
    if (!stillSession(n)) return;
    ask.done(true);
    factorChanged();
  };
  return (
    <div class="factor-provider">
      <Switch id="me-factor-provider" label={t("factor.provider", { name: providers })} checked={on} disabled={!enabled || ask.sending.busy} onChange={() => {
        ask.ref.current = document.getElementById("me-factor-provider") as HTMLButtonElement | null; // the question floats from the switch
        ask.ask();
      }} />
      {ask.asking && <FactorQuestion ask={ask} cls="factor-provider-ask" text={t(on ? "factor.providerOffText" : "factor.providerOnText")}
        yes={t(on ? "factor.providerOffYes" : "factor.providerOnYes")} send={send} always={!on} warns={on} />}
    </div>
  );
}

/**
 * Factor is the fold. What it says is read as it is opened, and again
 * with every read of My profile; a read that a later one has overtaken is
 * dropped. An answer after a sign-out changes nothing. The badge in its
 * summary follows the user read as it is (u), which every change of the
 * factor reads again (factorChanged), so that it is right without the fold
 * open and without a reload.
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
      if (!stillSession(n)) return;
      if ((e as Refusal).code === "2fa_setup_code_needed") setStep({ at: "oneTime" });
      else setSaid({ text: (e as Error).message, ok: false });
    }
  });
  const withCode = async (code: string) => {
    const n = session();
    const secret = await startFactor(u.name, code);
    if (stillSession(n)) setStep({ at: "enrol", secret });
  };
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
  if (step.at === "enrol") body = <Enrol id="me-factor" secret={step.secret} send={confirm} onCancel={view} />;
  else if (step.at === "oneTime") body = <OneTime send={withCode} onCancel={view} />;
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
              {offAsk.asking && <FactorQuestion ask={offAsk} cls="factor-off" text={t("factor.offText")} yes={t("factor.turnOff")} send={turnOff} warns />}
              <button type="button" id="me-factor-renew" ref={renewAsk.ref} disabled={offAsk.sending.busy || renewAsk.sending.busy} onClick={() => {
                setSaid(null);
                renewAsk.ask();
              }}>{t("factor.newCodes")}</button>
              {renewAsk.asking && <FactorQuestion ask={renewAsk} cls="factor-renew" text={t("factor.renewText")} yes={t("factor.newCodes")} send={renew} warns />}
            </span>
          </div>
        )}
      </>
    );
  }
  const summary = (
    <>
      {t("factor.title")}
      {u.second_factor ? <Badge kind="ok" text={t("factor.badgeActive")} /> : factorMissing(u) && <Badge kind="warn" text={t("factor.badgeRequired")} />}
    </>
  );
  return (
    <Foldable id="me-factor" open={open} onToggle={(o) => { profile.factorOpen = o; }} summary={summary} summaryProps={{ id: "me-factor-title" }}>
      {body}
      {step.at === "view" && factor && <AtProvider u={u} enabled={!!factor.enabled} />}
      <ResultLine id="me-factor-msg" cls="small cubes-msg" role="status" res={said} />
    </Foldable>
  );
}
