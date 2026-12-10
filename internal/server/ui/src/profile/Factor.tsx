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
 * once, until the user says they are kept. On, it says since when and how
 * many recovery codes are left, and gives new codes or turns the factor
 * off, each for a code. Both take the password first (D90-A), whose
 * dialog takes a code too, so the code typed here is then used up: the
 * form says to enter the next one. The secret and the codes are this
 * part's own state alone, and go with it.
 */

import type { ComponentChildren } from "preact";
import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { SecondFactor, SecondFactorSecret, User } from "../api";
import type { Outcome } from "../shared/action";
import { Notice, ResultLine } from "../shared/badge";
import { Copy } from "../shared/copy";
import { Switch } from "../shared/field";
import { Fold } from "../shared/fold";
import { useLang } from "../shared/lang";
import { busyProps, useBusy } from "../shared/question";
import { session, stillSession } from "../shared/session";
import { confirmFactor, factorChanged, type Proof, readFactor, renewCodes, startFactor, turnOffFactor } from "./send";
import { profile } from "./store";

/** What the fold shows: where it stands, or one of its steps. */
type Step =
  | { at: "view" }
  | { at: "enrol"; secret: SecondFactorSecret }
  | { at: "codes"; codes: string[]; endFailed: boolean }
  | { at: "off" }
  | { at: "renew" };

type Refusal = Error & { code?: string };

/**
 * CodeEntry is the field for a code and the button that sends it, Cancel
 * beside it, which is off while the request runs, so that recovery codes
 * on their way are not dropped. recovery offers a recovery code in the
 * code's place; only, that nothing else is taken. A code the server
 * refuses as wrong, or as used already, empties the field and says so;
 * send handles what else ends the step.
 */
function CodeEntry({ submit, send, onCancel, recovery, only, children }: {
  submit: string;
  send: (p: Proof) => Promise<void>;
  onCancel: () => void;
  recovery?: boolean;
  only?: boolean;
  children?: ComponentChildren;
}) {
  const [other, setOther] = useState(!!only);
  const [value, setValue] = useState("");
  const [error, setError] = useState("");
  const sending = useBusy();
  const input = useRef<HTMLInputElement>(null);
  const turn = () => {
    setOther(!other);
    setValue("");
    setError("");
  };
  const onSubmit = (ev: Event) => {
    ev.preventDefault();
    const given = value.trim();
    if (!given) return;
    sending.run(async () => {
      setError("");
      try {
        await send(other ? { recovery: given } : { code: given });
      } catch (e) {
        const err = e as Refusal;
        const used = err.code === "second_code_used";
        if (used || err.code === "second_code_wrong") setValue("");
        setError(used ? t("factor.codeUsed") : err.code === "second_code_wrong" ? t("factor.wrongCode") : err.message);
        input.current?.focus();
      }
    });
  };
  return (
    <form class="second-form factor-form" onSubmit={onSubmit}>
      {other ? (
        <label key="recovery"><span>{t("second.recovery")}</span> <input ref={input} type="text" id="me-factor-code" class="mono" name="recovery" autocomplete="off"
          autocapitalize="none" spellcheck={false} value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
      ) : (
        <label key="code"><span>{t("second.code")}</span> <input ref={input} type="text" id="me-factor-code" class="mono" name="code" autocomplete="one-time-code"
          inputMode="numeric" maxLength={7} value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
      )}
      <p class="small bad second-error" role="alert">{error}</p>
      {recovery && !only && (
        <p class="second-other">
          <button type="button" class="second-switch" onClick={turn}>{t(other ? "second.useCode" : "second.useRecovery")}</button>
        </p>
      )}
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

/** Enrol shows a new secret, as a QR code, as text and as a link, and takes the app's first code. */
function Enrol({ secret, send, onCancel }: { secret: SecondFactorSecret; send: (code: string, endOthers: boolean) => Promise<void>; onCancel: () => void }) {
  const [endOthers, setEndOthers] = useState(false);
  const top = useRef<HTMLParagraphElement>(null);
  // the focus on the text above the QR code, not on the field below it, which a phone would scroll to
  useLayoutEffect(() => {
    top.current?.focus();
  }, []);
  return (
    <div class="factor-enrol">
      <p ref={top} tabIndex={-1}>{t("factor.scan")}</p>
      <img class="factor-qr" src={secret.qr} alt={t("factor.qrAlt")} />
      <p class="small">{t("factor.manual")}</p>
      <p><Copy id="me-factor-secret" text={secret.secret} value={secret.secret.replace(/ /g, "")} label={t("factor.secret")} icon cls="mono factor-secret" /></p>
      <p class="small"><a class="factor-link" href={secret.uri}>{t("factor.openApp")}</a></p>
      <p>{t("factor.firstCode")}</p>
      <CodeEntry submit={t("factor.turnOn")} onCancel={onCancel} send={(p) => send(p.code || "", endOthers)}>
        <Switch id="me-factor-end-others" name="end_others" label={t("factor.endOthers")} checked={endOthers} onChange={setEndOthers} />
        <p class="muted small">{t("factor.endOthersHint")}</p>
      </CodeEntry>
    </div>
  );
}

/** Codes are the recovery codes, shown this once, with Copy, until the user says they are kept. */
function Codes({ codes, endFailed, done }: { codes: string[]; endFailed: boolean; done: () => void }) {
  const top = useRef<HTMLParagraphElement>(null);
  useLayoutEffect(() => {
    top.current?.focus();
  }, []);
  return (
    <div class="factor-codes">
      <p ref={top} tabIndex={-1}>{t("factor.keepText")}</p>
      {endFailed && <Notice cls="small factor-end-failed" role="alert" text={t("factor.endFailed")} />}
      <ul class="factor-code-list mono">{codes.map((c) => <li key={c}>{c}</li>)}</ul>
      <div class="actions">
        <span class="actions-right">
          <button type="button" class="factor-copy" onClick={async (ev) => {
            const el = ev.currentTarget;
            copied(el, await copyText(codes.join("\n")));
          }}>{t("factor.copy")}</button>
          <button type="button" class="primary factor-kept" onClick={done}>{t("factor.kept")}</button>
        </span>
      </div>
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
  const go = (s: Step) => {
    setSaid(null);
    setStep(s);
  };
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
  const confirm = async (code: string, endOthers: boolean) => {
    const n = session();
    try {
      const on = await confirmFactor(u.name, code, endOthers);
      if (!stillSession(n)) return;
      setFactor({ enabled: true, recovery_left: on.recovery_codes.length });
      setStep({ at: "codes", codes: on.recovery_codes, endFailed: !!on.end_failed });
      factorChanged();
    } catch (e) {
      if ((e as Refusal).code !== "second_enrol_not_started") throw e;
      if (!stillSession(n)) return;
      setSaid({ text: (e as Error).message, ok: false });
      view(); // the secret is gone at the server: Turn on gives a new one
    }
  };
  const turnOff = async (p: Proof) => {
    const n = session();
    await turnOffFactor(u.name, p);
    if (!stillSession(n)) return;
    setFactor({ enabled: false });
    setSaid({ text: t("factor.turnedOff"), ok: true });
    view();
    factorChanged();
  };
  const renew = async (p: Proof) => {
    const n = session();
    const got = await renewCodes(u.name, p.code || "");
    if (!stillSession(n)) return;
    setStep({ at: "codes", codes: got.recovery_codes, endFailed: false });
    factorChanged();
  };

  let body: ComponentChildren = null;
  if (step.at === "enrol") body = <Enrol secret={step.secret} send={confirm} onCancel={view} />;
  else if (step.at === "codes") body = <Codes codes={step.codes} endFailed={step.endFailed} done={view} />;
  else if (step.at === "off" || step.at === "renew") {
    const off = step.at === "off";
    body = (
      <div class={"factor-" + step.at}>
        <p>{t(off ? "factor.offText" : "factor.renewText")}</p>
        <p class="muted small factor-asked">{t("factor.askedHint")}</p>
        <CodeEntry key={step.at} submit={t(off ? "factor.turnOff" : "factor.newCodes")} send={off ? turnOff : renew} onCancel={view}
          recovery={off && !!factor?.recovery_left} only={off && !!factor?.codes_closed} />
      </div>
    );
  } else if (factor && !factor.enabled) {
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
              <button type="button" id="me-factor-off" onClick={() => go({ at: "off" })}>{t("factor.turnOff")}</button>
              {!factor.codes_closed && <button type="button" id="me-factor-renew" onClick={() => go({ at: "renew" })}>{t("factor.newCodes")}</button>}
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
