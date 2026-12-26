// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/ResetMail.tsx
 *
 * The sign-in card's "Forgot password?" where the server mails resets (AP
 * Mail v1.0, Block 10; docs/api-v1.md, "Password reset by mail"): a login
 * name or an address, sent to POST /api/v1/password-reset, whose answer the
 * card says in one line whatever was typed. The one-time code's way stays
 * beside it. The fields are no form of their own: they stand in the sign-in's
 * form, so that Enter in them sends the request and signs nobody in.
 */

import type { RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { busyProps, useBusy } from "../shared/question";

/** ResetMail asks for the mail; useCode takes the one-time code's way instead. */
export function ResetMail({ userRef, off, useCode }: { userRef: RefObject<HTMLInputElement | null>; off: boolean; useCode: () => void }) {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [said, setSaid] = useState<{ text: string; ok: boolean } | null>(null);
  const send = useBusy();
  const field = useRef<HTMLInputElement>(null);
  // the button that opened the fields is gone: the focus goes to the first
  useLayoutEffect(() => {
    if (open) field.current?.focus();
  }, [open]);
  const ask = () => {
    const given = name.trim();
    if (!given || off) return;
    send.run(async () => {
      setSaid(null);
      try {
        await apiRequest("POST", "api/v1/password-reset", { name: given }, { auth: false });
        setSaid({ text: t("login.resetSent"), ok: true });
      } catch (e) {
        setSaid({ text: (e as Error).message, ok: false });
      }
    });
  };
  if (!open) {
    return (
      <p class="second-other">
        <button type="button" id="login-forgot" disabled={off} onClick={() => {
          setName(userRef.current?.value || "");
          setOpen(true);
        }}>{t("login.forgot")}</button>
      </p>
    );
  }
  return (
    <div class="login-reset">
      <p class="muted small">{t("login.resetText")}</p>
      <label><span>{t("login.resetName")}</span> <input ref={field} type="text" id="login-reset-name" autocomplete="off" autocapitalize="none" spellcheck={false} maxLength={254}
        value={name} onInput={(ev) => setName(ev.currentTarget.value)} onKeyDown={(ev) => {
          if (ev.key !== "Enter") return;
          ev.preventDefault();
          ask();
        }} /></label>
      {said && <p id="login-reset-said" class={"small " + (said.ok ? "ok" : "bad")} role="status">{said.text}</p>}
      <p class="second-other">
        <button type="button" id="login-reset-send" {...busyProps("", send.busy, off || !name.trim())} onClick={ask}>{t("login.resetSend")}</button>
        <button type="button" id="login-reset-code" disabled={off} onClick={useCode}>{t("login.resetCode")}</button>
      </p>
    </div>
  );
}
