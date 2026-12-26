// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/mail/Mail.tsx
 *
 * System settings → E-mail: the form of the smarthost and the sender, its
 * switch first, and the test mail under it. Save sends the changed fields
 * alone, the password only where one is typed: the server forgets the
 * stored one when the server it was entered for changes, which the line
 * under the field says. The test mail goes by what is stored, so the card
 * says to save first while the form has changes.
 */

import { useState } from "preact/hooks";
import { ResultLine } from "../shared/badge";
import { Field, FormFooter, NumberField, Select, type SelectOption, Switch, TextField, numberNorm, useDraft } from "../shared/field";
import { useForm, focusForm } from "../shared/forms";
import { busyProps, useBusy } from "../shared/question";
import { isShown, showView } from "../shared/pages";
import { showCard } from "../shared/card";
import { useLook } from "../shared/look";
import { dismissRestore, said, saveMail, settings, tested, testMail } from "./store";
import type { MailSettings } from "../api";

const trim = (v: string) => v.trim();

/** openMail shows the card with its form, from any page (the unsaved dialog). */
function openMail(): void {
  if (!isShown("system")) showView("system");
  showCard("sys-mail");
  focusForm("mail");
}

const MODES = ["starttls", "tls", "plain"];

/** MailForm is the settings' form, and the test mail under it. */
function MailForm({ m }: { m: MailSettings }) {
  useLook();
  const form = useForm({ key: "mail", name: { key: "mail.formName" }, open: openMail });
  const on = useDraft(m.on, undefined, form.place("on"));
  const notices = useDraft(m.security_notices, undefined, form.place("security_notices"));
  const host = useDraft(m.host, trim, form.place("host"));
  const port = useDraft(String(m.port), numberNorm, form.place("port"));
  const mode = useDraft(m.mode, undefined, form.place("mode"));
  const user = useDraft(m.user, trim, form.place("user"));
  const ca = useDraft(m.ca, trim, form.place("ca"));
  const fromName = useDraft(m.from_name, trim, form.place("from_name"));
  const from = useDraft(m.from, trim, form.place("from"));
  const replyTo = useDraft(m.reply_to, trim, form.place("reply_to"));
  const reset = useDraft(m.reset, undefined, form.place("reset"));
  // the roles left out as one string, which a draft compares
  const excluded = useDraft(m.reset_excluded.join(","), undefined, form.place("reset_excluded"));
  const out = excluded.value ? excluded.value.split(",") : [];
  const perHour = useDraft(String(m.per_hour), numberNorm, form.place("per_hour"));
  const perDay = useDraft(String(m.per_day), numberNorm, form.place("per_day"));
  // written only: the part's own state, not the forms' store
  const [password, setPassword] = useState("");
  const drafts = [on, notices, reset, excluded, host, port, mode, user, ca, fromName, from, replyTo, perHour, perDay];
  const changed = drafts.some((d) => d.changed) || password !== "";
  form.track(changed, [...drafts, { take: () => setPassword("") }]);
  const server = host.changed || port.changed || mode.changed || user.changed || ca.changed;
  const body = (): Record<string, unknown> => {
    const b: Record<string, unknown> = {};
    if (on.changed) b.on = on.value;
    if (notices.changed) b.security_notices = notices.value;
    if (reset.changed) b.reset = reset.value;
    if (excluded.changed) b.reset_excluded = out;
    if (host.changed) b.host = host.value.trim();
    if (port.changed) b.port = Number(port.value);
    if (mode.changed) b.mode = mode.value;
    if (user.changed) b.user = user.value.trim();
    if (ca.changed) b.ca = ca.value.trim();
    if (fromName.changed) b.from_name = fromName.value.trim();
    if (from.changed) b.from = from.value.trim();
    if (replyTo.changed) b.reply_to = replyTo.value.trim();
    if (perHour.changed) b.per_hour = Number(perHour.value);
    if (perDay.changed) b.per_day = Number(perDay.value);
    if (password) b.password = password;
    return b;
  };
  const submit = (ev: Event) => {
    ev.preventDefault();
    form.save(async () => {
      if (!(await saveMail(body()))) return false;
      setPassword("");
      return true;
    });
  };
  const hint = server && m.password !== "none" && !password ? t("mail.passwordForgotten")
    : t(m.password === "lost" ? "mail.passwordLost" : m.password === "set" ? "mail.passwordSet" : "mail.passwordNone");
  const modes: SelectOption[] = MODES.map((v) => [v, t("mail.mode." + v)]);
  return (
    <>
      {!m.public_url && <p class="small bad mail-no-url">{t("mail.noPublicUrl")}</p>}
      {m.off_by_restore && <MailRestored waiting={m.waiting} />}
      <form {...form.props} class="mail-form" onSubmit={submit}>
        <Switch id="mail-on" name="on" label={t("mail.on")} draft={on} />
        <Switch id="mail-security-notices" name="security_notices" label={t("mail.securityNotices")} draft={notices} />
        {!m.security_notices && <p class="small bad wide mail-notices-off">{t("mail.noticesOffWarning")}</p>}
        <Switch id="mail-reset" name="reset" label={t("mail.reset")} draft={reset} />
        {reset.value && (
          <fieldset class="wide mail-reset-roles">
            <legend>{t("mail.resetExcluded")}</legend>
            <p class="small bad mail-reset-warning">{t("mail.resetWarning")}</p>
            {m.reset_roles.map((role) => (
              <label key={role.key} class="check">
                <input type="checkbox" name="reset_excluded" value={role.key} checked={role.always || out.includes(role.key)} disabled={role.always}
                  onChange={(ev) => {
                    const next = ev.currentTarget.checked ? [...out, role.key].sort() : out.filter((k) => k !== role.key);
                    excluded.set(next.join(","));
                  }} /> {roleLabel(role.key, role.name)}{role.always ? " (" + t("mail.resetAlways") + ")" : ""}
              </label>
            ))}
          </fieldset>
        )}
        <TextField label={t("mail.host")} id="mail-host" name="host" inputMode="url" autocapitalize="none" maxLength={255} placeholder="mail.example.org" draft={host} />
        <NumberField label={t("mail.port")} id="mail-port" name="port" min={1} max={65535} step={1} inputMode="numeric" draft={port} />
        <Select label={t("mail.mode")} id="mail-mode" name="mode" wide options={modes} draft={mode} />
        <TextField label={t("mail.user")} id="mail-user" name="user" autocapitalize="none" maxLength={255} draft={user} />
        <TextField label={t("mail.password")} id="mail-password" name="password" type="password" autocomplete="new-password" maxLength={255} value={password}
          set={(v) => {
            setPassword(v);
            form.place("password").changed();
          }} hint={hint} />
        <Field label={t("mail.ca")} id="mail-ca" wide hint={t("mail.caHint")} hintId="mail-ca-hint" draft={ca}>
          <textarea id="mail-ca" name="ca" class="field-control mono mail-ca" rows={3} autocomplete="off" autocapitalize="none" spellcheck={false}
            aria-describedby="mail-ca-hint" placeholder="-----BEGIN CERTIFICATE-----" value={ca.value} onInput={(ev) => ca.set(ev.currentTarget.value)} />
        </Field>
        <TextField label={t("mail.fromName")} id="mail-from-name" name="from_name" maxLength={100} placeholder="Massimo" draft={fromName} />
        {/* the sender's id and name stand on lines of their own, so that the regions' guard reads no import there */}
        <TextField label={t("mail.from")} type="email" autocapitalize="none" placeholder="massimo@example.org" draft={from}
          id="mail-from"
          name="from" />
        <TextField label={t("mail.replyTo")} id="mail-reply-to" name="reply_to" type="email" autocapitalize="none" draft={replyTo} />
        <NumberField label={t("mail.perHour")} id="mail-per-hour" name="per_hour" min={1} max={100000} step={1} inputMode="numeric" draft={perHour} />
        <NumberField label={t("mail.perDay")} id="mail-per-day" name="per_day" min={1} max={100000} step={1} inputMode="numeric" draft={perDay} />
        <FormFooter submit={t("action.save")} look={form.look} reset={form.reset} off={!changed} />
      </form>
      <ResultLine res={said.value} cls="small" id="mail-msg" role="status" />
      <MailTestForm unsaved={changed} />
    </>
  );
}

/** MailRestored says that a restore switched mail off and what waits, and dismisses that. */
function MailRestored({ waiting }: { waiting: number }) {
  const dismiss = useBusy();
  return (
    <div class="mail-restored">
      <p class="small bad">{t("mail.restoredOff")} {t("mail.restoredWaiting", { n: waiting })}</p>
      <button type="button" {...busyProps("mail-dismiss", dismiss.busy)} onClick={() => dismiss.run(dismissRestore)}>{t("mail.dismiss")}</button>
    </div>
  );
}

/** MailTestForm sends the test mail to the address typed. */
function MailTestForm({ unsaved }: { unsaved: boolean }) {
  useLook();
  const [to, setTo] = useState("");
  const send = useBusy();
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (to.trim()) send.run(() => testMail(to.trim()));
  };
  return (
    <form class="mail-test" onSubmit={submit}>
      <TextField label={t("mail.testTo")} id="mail-test-to" name="to" type="email" autocapitalize="none" autocomplete="off" required value={to} set={setTo}
        hint={t(unsaved ? "mail.testUnsaved" : "mail.testHint")} />
      <div class="actions">
        <span class="actions-right">
          <button type="submit" {...busyProps("mail-test-send", send.busy)}>{t("mail.testSend")}</button>
        </span>
      </div>
      <ResultLine res={tested.value} cls="small" id="mail-test-msg" role="status" />
    </form>
  );
}

/** MailCard is the card's body, drawn once the settings are read. */
export function MailCard() {
  useLook();
  const m = settings.value;
  return m ? <MailForm m={m} /> : <ResultLine res={said.value} cls="small" role="status" />;
}
