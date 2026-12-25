// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/email.tsx
 *
 * A user's e-mail address (AP Mail v1.0, Block 6), for My profile and for
 * a user's panel in System settings → Users: a fold of the shared kind
 * whose summary says how the address stands (confirmed, not confirmed),
 * the address in effect and the one that waits with Send again, and a
 * settings form with the address, Save and Remove address. One's own
 * takes the current password beside it, which the server asks for on every
 * change of it; another's takes none here, the page's dialog asking for
 * the caller's own. What the requests are is the caller's (save, resend):
 * this part reads no global of the web page but t. The fold's content is
 * drawn while it is open alone, so that a closed one puts no second form
 * into a user's panel; what is typed in the address stays at the form's
 * place meanwhile.
 */

import { useRef, useState } from "preact/hooks";
import type { User } from "../api";
import { Badge } from "./badge";
import { FormFooter, TextField, useDraft } from "./field";
import { Foldable } from "./fold";
import { useForm } from "./forms";
import { useLang } from "./lang";
import { PasswordField } from "./password";
import { BusyButton } from "./question";

/**
 * emailSaid is what a change of an address taken says: removed, or by the
 * answer's email_mail, whether the mail with the link went out or why not;
 * an answer without it is of an address that is the confirmed one already.
 */
export function emailSaid(address: string, got: User | null): string {
  if (!address) return t("email.removed");
  switch (got?.email_mail) {
    case "sent":
      return t("email.sent", { address });
    case "off":
      return t("email.savedOff");
    case "no_public_address":
      return t("email.savedNoUrl");
    case "limited":
      return t("email.savedLimited");
  }
  return t("email.unchanged");
}

/**
 * Email is the fold. id is its element's and the prefix of its fields';
 * formKey and formName are its form's (shared/forms.ts), show brings it
 * into sight; own says the address is the caller's, which adds the
 * current password; save sends an address ("" removes it) with the
 * password typed and resolves to whether it was taken, resend mails the
 * link again; say says a refusal of the form itself.
 */
export function Email({ u, id, own, open, onToggle, formKey, formName, show, save, resend, say }: {
  u: User;
  id: string;
  own: boolean;
  open: boolean;
  onToggle: (open: boolean) => void;
  formKey: string;
  formName: { key: string; args?: Record<string, string> };
  show: () => void;
  save: (address: string, current: string) => Promise<boolean>;
  resend: () => Promise<unknown>;
  say: (text: string, ok?: boolean) => void;
}) {
  useLang();
  const form = useForm({ key: formKey, name: formName, open: show });
  const pending = u.email_pending || "";
  const verified = u.email || "";
  const address = useDraft(pending || verified, (v) => v.trim().toLowerCase(), form.place("email"));
  const [current, setCurrent] = useState("");
  const currentRef = useRef<HTMLInputElement>(null);
  // the address alone: a current password a password manager fills in is no change
  form.track(address.changed, [address, { take: () => setCurrent("") }]);
  // one's own is changed with the password alone, which a user with keys only has not
  const closed = own && !u.has_password;
  /** needs says that the current password is missing, the focus in it. */
  const needs = () => {
    if (!own || current) return false;
    say(t("email.currentNeeded"), false);
    currentRef.current?.focus();
    return true;
  };
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (form.look === "saving" || !address.changed || needs()) return;
    form.save(() => save(address.value.trim(), current));
  };
  const remove = async () => {
    if (needs()) return;
    if (await save("", current)) form.reset();
  };
  const summary = (
    <>
      {t("email.title")}
      {pending ? <Badge kind="warn" text={t("email.pending")} /> : verified ? <Badge kind="ok" text={t("email.verified")} /> : null}
    </>
  );
  return (
    <Foldable id={id} cls="email-fold" open={open} onToggle={onToggle} summary={summary} summaryProps={{ id: id + "-title" }}>
      {open && verified && <p class="small email-in-effect">{t("email.inEffect", { address: verified })}</p>}
      {open && pending && (
        <div class="email-pending">
          <p class="small">{t("email.pendingLine", { address: pending })}</p>
          <BusyButton cls="email-resend" label={t("email.resend")} run={resend} />
        </div>
      )}
      {!open ? null : closed ? <p class="muted small email-needs-password">{t("email.needsPassword")}</p> : (
        <form {...form.props} id={id + "-form"} class="email-form" onSubmit={submit}>
          <TextField label={t("email.address")} id={id + "-address"} name="email" type="email" autocomplete="email" inputMode="email" autocapitalize="off"
            maxLength={254} placeholder="user@example.org" draft={address} />
          {own && (
            <PasswordField label={t("users.currentPassword")} id={id + "-current"} name="current_password" autocomplete="current-password"
              reset={open} value={current} set={setCurrent} inputRef={currentRef} />
          )}
          <p class="muted small">{t(own ? "email.ownHint" : "email.otherHint")}</p>
          <FormFooter submit={t("action.save")} look={form.look} reset={form.reset} off={!address.changed}
            extra={(pending || verified) ? <BusyButton cls="email-remove" label={t("email.remove")} run={remove} /> : undefined} />
        </form>
      )}
    </Foldable>
  );
}
