// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/factor.tsx
 *
 * What setting a second factor up shows (AP SecondFactor v1.5, Blocks 7
 * and 8; docs/api-v1.md, "The second factor"): a new secret, and the
 * recovery codes that follow its first code. My profile turns a factor on
 * with them (profile/Factor.tsx), and so does the sign-in of a user whose
 * role requires one (shared/second.tsx). Neither keeps the secret or the
 * codes anywhere but in the part that shows them.
 */

import type { Ref } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { Notice } from "./badge";
import { Copy } from "./copy";
import { useLang } from "./lang";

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
