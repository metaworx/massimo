// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/MailLink.tsx
 *
 * What a link from a mail does (AP Mail v1.0, Block 5; docs/api-v1.md,
 * "Mailed links"), drawn into the page's element mail-link: the server is
 * asked what the link's token is for (POST /api/v1/mail-links/open, which
 * consumes nothing), and only the button does it (.../redeem). The token is
 * taken from the address before this is called (boot.js), is kept here alone,
 * never stored, and dropped once redeemed or closed. A link that confirms an address needs the user's own session: a
 * page that is not signed in says so and offers no button; so does one that
 * drops the old address, where Cancel is the default. A reset's link shows a
 * form: the new password, registered by OPAQUE, and the code of the second
 * factor where the server asks it (AP Mail v1.0, Block 10).
 */

import { signal } from "@preact/signals";
import { useRef, useState } from "preact/hooks";
import type { MailLink as Link } from "../api";
import { Modal } from "../shared/dialog";
import { useLang } from "../shared/lang";
import { me } from "../shared/me";
import { busyProps } from "../shared/question";
import { NewPassword, newPasswordProblem, useListWait } from "../shared/password";
import { mounter } from "../shared/region";

/** The link shown: its token, what the server says it does (null where it refused, with why). */
interface Opened {
  /** The number of the opening: a later one is shown in an earlier one's place. */
  id: number;
  token: string;
  link: Link | null;
  said: string;
}

const opened = signal<Opened | null>(null);

/** True while the redeem is under way, which nothing closes. */
const busy = signal(false);

const close = () => {
  opened.value = null;
};

/** resetRecord registers password by OPAQUE with the reset link of token, and answers the fields that set it. */
async function resetRecord(token: string, password: string): Promise<{ record: string; ksf: string }> {
  const opaque = await opaqueModule();
  const reg = opaque.client.startRegistration({ password });
  const answer = await apiRequest("POST", "api/v1/mail-links/register", { token, request: reg.registrationRequest }, { auth: false }) as { response: string; ksf: string };
  const done = opaque.client.finishRegistration({
    clientRegistrationState: reg.clientRegistrationState,
    registrationResponse: answer.response,
    password,
    keyStretching: keyStretching(answer.ksf),
  });
  return { record: done.registrationRecord, ksf: answer.ksf };
}

/** ResetForm asks for the new password of a reset link, and the second factor's code where it is asked. */
function ResetForm({ o, link, done }: { o: Opened; link: Link; done: () => void }) {
  const [password, setPassword] = useState("");
  const [again, setAgain] = useState("");
  const [code, setCode] = useState("");
  const [refused, setRefused] = useState(0);
  const [said, setSaid] = useState("");
  const newRef = useRef<HTMLInputElement>(null);
  const againRef = useRef<HTMLInputElement>(null);
  const codeRef = useRef<HTMLInputElement>(null);
  // a link allows few registrations: one password is registered once,
  // however often its code is refused
  const registered = useRef<{ password: string; set: { record: string; ksf: string } } | null>(null);
  const listWait = useListWait();
  const context = () => [link.user, link.name];
  const submit = async (ev: Event) => {
    ev.preventDefault();
    if (busy.peek()) return;
    const refuses = () => {
      const problem = newPasswordProblem(password, again, context());
      setSaid(!problem || problem.rule || problem.again ? "" : problem.text);
      if (!problem) {
        if (!link.code || code.trim()) return false;
        setSaid(t("mailLink.codeMissing"));
        codeRef.current?.focus();
        return true;
      }
      if (problem.rule) setRefused((r) => r + 1);
      (problem.again ? againRef : newRef).current?.focus();
      return true;
    };
    if (listWait.stops(ev, () => newRef.current?.value || "", refuses)) return;
    busy.value = true;
    setSaid("");
    try {
      if (registered.current?.password !== password) registered.current = { password, set: await resetRecord(o.token, password) };
      const set = registered.current.set;
      await apiRequest("POST", "api/v1/mail-links/redeem", { token: o.token, purpose: link.purpose, ...set, ...(link.code ? { code: code.trim() } : {}) }, { auth: false });
      done();
    } catch (e) {
      setSaid((e as Error).message);
      setCode("");
    } finally {
      busy.value = false;
    }
  };
  return (
    <form class="mail-link-reset" onSubmit={submit}>
      <p class="mail-link-text">{t("mailLink.reset", { name: link.name, user: link.user })}</p>
      <NewPassword ids={["mail-link-password", "mail-link-again"]} label={t("users.password")} value={password} set={setPassword} again={again} setAgain={setAgain}
        inputRef={newRef} againRef={againRef} context={context} refused={refused} suggest />
      {link.code && (
        <label><span>{t("code.label")}</span> <input ref={codeRef} type="text" id="mail-link-code" class="mono" name="code" autocomplete="one-time-code"
          autocapitalize="none" spellcheck={false} value={code} onInput={(ev) => setCode(ev.currentTarget.value)} /></label>
      )}
      {listWait.question}
      <p class="small bad mail-link-error" role="alert">{said}</p>
      <div class="actions">
        <button type="button" class="mail-link-cancel" disabled={busy.value} onClick={close}>{t("action.cancel")}</button>
        <button type="submit" {...busyProps("primary mail-link-go", busy.value)}>{t("mailLink.resetAct")}</button>
      </div>
    </form>
  );
}

/** The dialog's content for one link. */
function Content({ o }: { o: Opened }) {
  useLang();
  const [said, setSaid] = useState("");
  const [done, setDone] = useState(false);
  const link = o.link;
  // the session is asked for where the link needs one, and only there
  const needsSignIn = !!link?.sign_in && !me.value?.user;
  const go = async () => {
    if (busy.peek() || !link) return;
    busy.value = true;
    setSaid("");
    try {
      await apiRequest("POST", "api/v1/mail-links/redeem", { token: o.token, purpose: link.purpose }, { auth: link.sign_in });
      // used: the token is dropped (a link opened meanwhile stays)
      if (opened.peek()?.id === o.id) opened.value = { ...o, token: "" };
      setDone(true);
      // an address confirmed: My profile, where it is shown, reads its user again (profile/index.tsx)
      if (link.purpose === "verify" || link.purpose === "release") document.dispatchEvent(new Event("emailverified"));
    } catch (e) {
      setSaid((e as Error).message);
    } finally {
      busy.value = false;
    }
  };
  // dropping an address is not undone: Cancel is the default there
  const keeps = link?.purpose === "release";
  const values = { name: link?.name ?? "", user: link?.user ?? "", address: link?.address ?? "" };
  const used = () => {
    if (opened.peek()?.id === o.id) opened.value = { ...o, token: "" };
    setDone(true);
  };
  if (link?.purpose === "reset" && !done) {
    return <div class="mail-link-form"><ResetForm o={o} link={link} done={used} /></div>;
  }
  return (
    <div class="mail-link-form">
      {link && !done && <p class="mail-link-text">{needsSignIn ? t("mailLink.signIn", values) : t("mailLink." + link.purpose, values)}</p>}
      {done && <p class="mail-link-done" role="status">{t(link?.purpose === "reset" ? "mailLink.resetDone" : "mailLink.done")}</p>}
      <p class="small bad mail-link-error" role="alert">{o.said || said}</p>
      <div class="actions">
        {!link || done || needsSignIn ? <button type="button" class="mail-link-close primary" onClick={close}>{t("action.close")}</button> : (
          <>
            <button type="button" class={"mail-link-cancel" + (keeps ? " primary" : "")} autofocus={keeps} disabled={busy.value} onClick={close}>{t("action.cancel")}</button>
            <button type="button" {...busyProps((keeps ? "" : "primary ") + "mail-link-go", busy.value)} onClick={go}>{t("mailLink." + link.purpose + "Act")}</button>
          </>
        )}
      </div>
    </div>
  );
}

/** MailLinkDialog is shown while a link is opened; its close is a Cancel. */
function MailLinkDialog() {
  useLang();
  const o = opened.value;
  return (
    <Modal shown={!!o} title={t("mailLink.title")} cls="mail-link-ask" held={busy.value} onClose={close}>
      {o && <Content key={o.id} o={o} />}
    </Modal>
  );
}

/** The dialog's place, the element of the page with the id mail-link. */
const mount = mounter("mail-link", () => <MailLinkDialog />);

/** How many links were opened: an answer for an older one is left. */
let openings = 0;

/** mailLinkShown says whether the dialog of a link is open, */
export const mailLinkShown = (): boolean => opened.peek() !== null;

/** openMailLink asks the server what the link of token does and shows it, a refusal included. */
export async function openMailLink(token: string): Promise<void> {
  if (!mount()) return;
  const id = ++openings;
  let next: Opened;
  try {
    const link = await apiRequest("POST", "api/v1/mail-links/open", { token }, { auth: false }) as Link;
    next = { id, token, link, said: "" };
  } catch (e) {
    next = { id, token: "", link: null, said: (e as Error).message };
  }
  if (id === openings) opened.value = next;
}
