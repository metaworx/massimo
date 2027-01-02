// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/coredialogs.tsx
 *
 * The dialogs of the server on the phone (AP MobileApp v2.0, Block 7;
 * D205-C, D206-C), which the card of the connect page opens: the server's
 * first owner, made in the app (MassimoParts.phoneOwner), a forgotten
 * password set (MassimoParts.phonePassword), and the server's data deleted
 * (MassimoParts.phoneDelete; AP MobileApp v2.7, D218-A). The page gives the
 * app's calls (window.massimo.core), which write the server's store: no
 * request reaches the server, and a password is kept in the form alone, until
 * its call has ended. All are PageModals, so that a password manager can fill
 * the forms.
 */

import { type RefObject, render, type VNode } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import { ResultLine, useError } from "../shared/badge";
import { useCreatePassword } from "../shared/createpassword";
import { PageModal } from "../shared/dialog";
import { FormFooter, Select, Switch } from "../shared/field";
import { useLang } from "../shared/lang";
import { NewPassword, type PasswordAnswer, passwordSaid, reveal } from "../shared/password";
import { useBusy } from "../shared/question";
import { register } from "../shared/region";
import { NewCode } from "../shared/setupcode";
import { UserNameField, useNameCheck } from "../shared/username";
import type { CoreCalls, CoreStatus, OwnerMade } from "./types";

/** The app's calls on the users of the server on the phone. */
type PhoneCalls = Pick<CoreCalls, "users" | "createOwner" | "setPassword">;

/** The refusals that are the password rule's, said in its words. */
const RULES: readonly string[] = ["too_short", "too_long", "common", "context"];

/** refusedWords is what a refused write says: the rule's words, else the failure with what the app answered. */
function refusedWords(refused: string): string {
  return RULES.includes(refused) ? passwordSaid(refused as PasswordAnswer, true) : t("connect.coreFailed", { error: refused });
}

function failedWords(e: unknown): string {
  return t("connect.coreFailed", { error: (e as Error).message });
}

/** OwnerDialog makes the server's first owner: done is told what was made, null for none. With keep it has the switch that stores the login by fingerprint, on as it opens. */
function OwnerDialog({ calls, keep, done }: { calls: PhoneCalls; keep: boolean; done: (made: OwnerMade | null) => void }) {
  useLang();
  const [name, setName] = useState("");
  const nc = useNameCheck(() => [], true);
  const pw = useCreatePassword({ code: false, keys: false, first: "password" });
  const [error, setError] = useError();
  const [store, setStore] = useState(true);
  const send = useBusy();
  const nameRef = useRef<HTMLInputElement>(null);
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (send.busy) return;
    setError("");
    if (!name || !nc.check(name)) {
      nc.say(t("users.nameBad"));
      nameRef.current?.focus();
      return;
    }
    if (pw.refuses([name], setError)) return;
    send.run(async () => {
      try {
        const a = await calls.createOwner(name, pw.password);
        if (!a.refused) done(keep && store ? { login: { user: name.trim(), password: pw.password } } : {});
        else if (a.refused === "owner_exists") setError(t("connect.phoneOwnerExists"));
        // a refusal of the app's about the name is said under the form, not at the field: the field's own line is cleared at its
        // next blur, which would move the button under the pointer at the click that follows
        else if (a.refused === "bad_name" || a.refused === "name_taken") {
          setError(a.refused === "bad_name" ? t("users.nameBad") : t("users.nameTaken", { name: name.trim().toLowerCase() }));
          nameRef.current?.focus();
        } else {
          setError(refusedWords(a.refused));
          pw.passRef.current?.focus();
        }
      } catch (e) {
        setError(failedWords(e));
      }
    });
  };
  return (
    <PageModal shown title={t("connect.phoneOwnerTitle")} cls="phone-dialog" held={send.busy} focusRef={nameRef as RefObject<HTMLElement>} onClose={() => done(null)}>
      <p>{t("connect.phoneOwnerText")}</p>
      <form noValidate onSubmit={submit}>
        <UserNameField label={t("login.user")} id="phone-owner-name" msgId="phone-owner-name-msg" name="username" autocomplete="username"
          value={name} set={setName} nc={nc} inputRef={nameRef} />
        <NewPassword ids={["phone-owner-password", "phone-owner-password-again"]} names={["password", "again"]} label={t("login.password")}
          value={pw.password} set={pw.setPassword} again={pw.again} setAgain={pw.setAgain} inputRef={pw.passRef} againRef={pw.againRef}
          context={() => [name]} refused={pw.refused} suggest />
        {keep && <Switch id="phone-owner-keep" name="keep" label={t("connect.phoneOwnerKeep")} checked={store} onChange={setStore} />}
        <ResultLine cls="small phone-error" role="alert" res={error} kept />
        <FormFooter submit={t("connect.phoneOwnerMake")} busy={send.busy} cancel={() => done(null)} />
      </form>
    </PageModal>
  );
}

/** PasswordDialog sets a user's password: done is told whose it set, null for none. */
function PasswordDialog({ calls, done }: { calls: PhoneCalls; done: (set: string | null) => void }) {
  useLang();
  const [users, setUsers] = useState<string[]>([]);
  const [user, setUser] = useState("");
  const [off, setOff] = useState(false);
  const pw = useCreatePassword({ code: false, keys: false, first: "password" });
  const [error, setError] = useError();
  const send = useBusy();
  const [code, setCode] = useState<{ code: string; until?: string } | null>(null);
  const userRef = useRef<HTMLSelectElement>(null);
  // biome-ignore lint/correctness/useExhaustiveDependencies: the names are read once, as the dialog opens
  useEffect(() => {
    calls.users().then(
      (names) => {
        setUsers(names);
        setUser(names[0] || "");
      },
      (e) => setError(failedWords(e)),
    );
  }, []);
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (send.busy || !user) return;
    setError("");
    if (pw.refuses([user], setError)) return;
    send.run(async () => {
      try {
        const a = await calls.setPassword(user, pw.password, off);
        if (a.refused === "no_user") setError(t("connect.phoneNoUser"));
        else if (a.refused) {
          setError(refusedWords(a.refused));
          pw.passRef.current?.focus();
        } else if (a.code) {
          pw.clear();
          setCode({ code: a.code, until: a.code_expires_at });
        } else done(user);
      } catch (e) {
        setError(failedWords(e));
      }
    });
  };
  // while the code shows it is held: Escape and Back would lose what is said once
  return (
    <PageModal shown title={t("connect.phonePasswordTitle")} cls="phone-dialog" held={send.busy || !!code} focusRef={userRef as RefObject<HTMLElement>} onClose={() => done(null)}>
      {code ? (
        <NewCode code={code.code} until={code.until} text={t("connect.phoneCodeText", { name: user })} done={() => done(user)} />
      ) : (
        <>
          <p>{t("connect.phonePasswordText")}</p>
          <form noValidate onSubmit={submit}>
            <Select label={t("connect.phoneUser")} id="phone-password-user" wide options={users.map((u): [string, string] => [u, u])} value={user} inputRef={userRef}
              onChange={setUser} />
            <NewPassword ids={["phone-password", "phone-password-again"]} names={["password", "again"]} label={t("users.password")}
              value={pw.password} set={pw.setPassword} again={pw.again} setAgain={pw.setAgain} inputRef={pw.passRef} againRef={pw.againRef}
              context={() => [user]} refused={pw.refused} suggest />
            <Switch id="phone-password-factor" label={t("connect.phoneFactorOff")} checked={off} onChange={setOff} />
            <ResultLine cls="small phone-error" role="alert" res={error} kept />
            <FormFooter submit={t("connect.phonePasswordSet")} busy={send.busy} off={!user} cancel={() => done(null)} />
          </form>
        </>
      )}
    </PageModal>
  );
}

/**
 * DeleteDialog asks before the phone server's data is deleted (D218-A), naming what is lost, Cancel focused; done is told the
 * status after, or null where nothing was deleted. While the call runs it is held.
 */
function DeleteDialog({ calls, done }: { calls: Pick<CoreCalls, "deleteData">; done: (st: CoreStatus | null) => void }) {
  useLang();
  const [error, setError] = useError();
  const send = useBusy();
  const cancel = useRef<HTMLButtonElement>(null);
  const remove = () => {
    if (send.busy) return;
    setError("");
    send.run(async () => {
      try {
        done(await calls.deleteData());
      } catch (e) {
        setError(failedWords(e));
      }
    });
  };
  return (
    <PageModal shown title={t("connect.phoneDeleteTitle")} cls="phone-dialog" held={send.busy} focusRef={cancel as RefObject<HTMLElement>} onClose={() => done(null)}>
      <p>{t("connect.phoneDeleteText")}</p>
      <ResultLine cls="small phone-error" role="alert" res={error} kept />
      <div class="actions">
        <span class="actions-right">
          <button type="button" class="form-cancel" ref={cancel} disabled={send.busy} onClick={() => done(null)}>{t("action.cancel")}</button>
          <button type="button" id="phone-delete-yes" class={"amber" + (send.busy ? " busy" : "")} aria-busy={send.busy ? "true" : undefined} onClick={remove}>
            {t("action.delete")}
          </button>
        </span>
      </div>
    </PageModal>
  );
}

/** open draws one dialog into host and takes it away again once it has answered, which the promise resolves to. */
function open<T>(host: HTMLElement, dialog: (done: (v: T) => void) => VNode): Promise<T> {
  // the eye, which the password's dialog asks of the probe: here the password is typed on the app's own page
  if (reveal.peek() !== true) reveal.value = true;
  return new Promise((resolve) => {
    let answered = false;
    const done = (v: T) => {
      if (answered) return;
      answered = true;
      queueMicrotask(() => {
        render(null, host);
        resolve(v);
      });
    };
    render(dialog(done), host);
  });
}

register("phoneOwner", (host: HTMLElement, calls: PhoneCalls, keep: boolean) => open<OwnerMade | null>(host, (done) => <OwnerDialog calls={calls} keep={keep} done={done} />));
register("phoneDelete", (host: HTMLElement, calls: Pick<CoreCalls, "deleteData">) => open<CoreStatus | null>(host, (done) => <DeleteDialog calls={calls} done={done} />));
register("phonePassword", (host: HTMLElement, calls: PhoneCalls) => open<string | null>(host, (done) => <PasswordDialog calls={calls} done={done} />));
