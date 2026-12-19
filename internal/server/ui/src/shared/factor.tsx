// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/factor.tsx
 *
 * What setting a second factor up shows (AP SecondFactor v1.14, Blocks 7,
 * 8 and 18; docs/api-v1.md, "The second factor"): a new secret, the field
 * for its first code (Enrol), and the recovery codes that follow it. My
 * profile turns a factor on with them (profile/Factor.tsx), as does the
 * dialog that unlocks a session (signin/Unlock.tsx); the sign-in shows the
 * secret and the codes in its own steps (shared/second.tsx). None keeps the
 * secret or the codes anywhere but in the part that shows them.
 */

import type { ComponentChildren, Ref } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { SecondFactorSecret } from "../api";
import { Notice, ResultLine, useError } from "./badge";
import { Copy } from "./copy";
import { Switch } from "./field";
import { useLang } from "./lang";
import { busyProps, useBusy } from "./question";

/**
 * Secret shows a new secret, as a QR code, as text to type and as a link
 * to the authenticator app. id is the text's; top is given the line above
 * the QR code, for who gives it the focus.
 */
export function Secret({ secret, id, top }: { secret: { secret: string; uri: string; qr: string }; id: string; top?: Ref<HTMLParagraphElement> }) {
  useLang();
  return (
    <>
      <p ref={top} tabIndex={-1}>{t("factor.scan")}</p>
      <img class="factor-qr" src={secret.qr} alt={t("factor.qrAlt")} />
      <p class="small">{t("factor.manual")}</p>
      <p><Copy id={id} text={secret.secret} value={secret.secret.replace(/ /g, "")} label={t("factor.secret")} icon cls="mono factor-secret" /></p>
      <p class="small"><a class="factor-link" href={secret.uri}>{t("factor.openApp")}</a></p>
    </>
  );
}

/**
 * RecoveryCodes are the recovery codes, shown this once, with Copy, until
 * done: the user says they are kept. endFailed says that the other
 * sessions and keys, which were to end, could not be.
 */
export function RecoveryCodes({ codes, endFailed, done }: { codes: string[]; endFailed: boolean; done: () => void }) {
  useLang();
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

/** A refusal the server answers with a code. */
type Refusal = Error & { code?: string };

/**
 * CodeEntry is the field for the app's first code and the button that
 * sends it, Cancel beside it, which is off while the request runs, so
 * that recovery codes on their way are not dropped. A code the server
 * refuses as wrong empties the field and says so; send handles what else
 * ends the step.
 */
function CodeEntry({ id, submit, send, onCancel, children }: {
  id: string;
  submit: string;
  send: (code: string) => Promise<void>;
  onCancel: () => void;
  children?: ComponentChildren;
}) {
  const [value, setValue] = useState("");
  const [error, setError] = useError();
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
        setError(err.code === "2fa_code_wrong" ? t("factor.wrongCode") : err.message, input.current);
        input.current?.focus();
      }
    });
  };
  return (
    <form class="second-form factor-form" onSubmit={onSubmit}>
      <label><span>{t("second.code")}</span> <input ref={input} type="text" id={id} class="mono" name="code" autocomplete="one-time-code"
        inputMode="numeric" maxLength={7} value={value} onInput={(ev) => setValue(ev.currentTarget.value)} /></label>
      <ResultLine cls="small second-error" role="alert" res={error} kept />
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

/** Enrol shows a new secret and takes the app's first code, with the choice to end the other sessions and keys; id begins the ids of its fields. */
export function Enrol({ id, secret, send, onCancel }: { id: string; secret: SecondFactorSecret; send: (code: string, endOthers: boolean) => Promise<void>; onCancel: () => void }) {
  const [endOthers, setEndOthers] = useState(false);
  const top = useRef<HTMLParagraphElement>(null);
  // the focus on the text above the QR code, not on the field below it, which a phone would scroll to
  useLayoutEffect(() => {
    top.current?.focus();
  }, []);
  return (
    <div class="factor-enrol">
      <Secret secret={secret} id={id + "-secret"} top={top} />
      <p>{t("factor.firstCode")}</p>
      <CodeEntry id={id + "-code"} submit={t("factor.turnOn")} onCancel={onCancel} send={(code) => send(code, endOthers)}>
        <Switch id={id + "-end-others"} name="end_others" label={t("factor.endOthers")} checked={endOthers} onChange={setEndOthers} />
        <p class="muted small">{t("factor.endOthersHint")}</p>
      </CodeEntry>
    </div>
  );
}
