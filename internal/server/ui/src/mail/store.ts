// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/mail/store.ts
 *
 * What System settings → E-mail reads and sends: the settings (GET and PUT
 * /api/v1/mail), the test mail (POST /api/v1/mail/test) and their
 * messages. The password is never here: the server does not answer it, and
 * what is typed is the card's own state.
 */

import { signal } from "@preact/signals";
import type { MailSettings, MailTest } from "../api";
import { actionRunner, type Outcome } from "../shared/action";
import { session, stillSession } from "../shared/session";

/** The settings as the last load or change gave them, null before. */
export const settings = signal<MailSettings | null>(null);

/** The message under the form, and the test mail's under its button. */
export const said = signal<Outcome | null>(null);
export const tested = signal<Outcome | null>(null);

/** forgetMail forgets what the card kept of the user who was signed in. */
export function forgetMail(): void {
  settings.value = null;
  said.value = null;
  tested.value = null;
}

/** loadMail reads the settings; an answer after a sign-out is dropped. */
export async function loadMail(): Promise<void> {
  const n = session();
  const got = await api<MailSettings>("GET", "api/v1/mail");
  if (stillSession(n)) settings.value = got;
}

const runner = actionRunner({
  set: (res) => {
    said.value = res;
  },
  bound: true,
});

/** mailMsg shows text under the form, ok green, else red; no text hides it. */
export const mailMsg = runner.say;

/** saveMail sends the fields changed (PUT), and takes the answer as the settings. */
export function saveMail(body: Record<string, unknown>): Promise<boolean> {
  return runner.run(async () => {
    const n = session();
    const got = await api<MailSettings>("PUT", "api/v1/mail", body);
    if (stillSession(n)) {
      settings.value = got;
      tested.value = null; // said of the settings before
    }
  }, t("mail.saved"), (error) => t("mail.failed", { error }));
}

/** dismissRestore dismisses the warning that a restore switched mail off. */
export function dismissRestore(): Promise<boolean> {
  return runner.run(async () => {
    const n = session();
    const got = await api<MailSettings>("POST", "api/v1/mail/dismiss");
    if (stillSession(n)) settings.value = got;
  }, t("mail.saved"), (error) => t("mail.failed", { error }));
}

/** testSaid is what a test mail's answer says: sent, or the step it stopped at and the smarthost's reply. */
function testSaid(r: MailTest): Outcome {
  if (r.ok) return { text: t("mail.testSent"), ok: true };
  const step = r.stage || "";
  const text = r.code ? t("mail.testRefused", { step, code: String(r.code), line: r.line || "" }) : t("mail.testNoReply", { step });
  return { text, ok: false };
}

/** testMail sends one mail to the address typed, by the stored settings. */
export async function testMail(to: string): Promise<void> {
  const n = session();
  tested.value = null;
  let res: Outcome;
  try {
    res = testSaid(await api<MailTest>("POST", "api/v1/mail/test", { to }));
  } catch (e) {
    res = { text: t("mail.failed", { error: (e as Error).message }), ok: false };
  }
  if (stillSession(n)) tested.value = res;
}
