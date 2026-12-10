// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/passwordask.tsx
 *
 * The password asked again (AP KeyLife v1.3, Block 9; docs/api-v1.md,
 * "The password asked again"): a change that gives access is refused 403
 * password_needed, with the user and how it can answer (way), where no
 * password was entered on the page's session in the last 5 minutes, and
 * at every such change for a pasted key. api() and apiRaw() of app.js
 * call askPassword with the refusal's params; its proof sends the change
 * once more with the header X-Massimo-Password-Proof. The dialog, drawn
 * into the page's element password-ask, says by way (D37-A): password,
 * the user's password, its wrong entry said in the dialog; provider, a
 * sign-in through the user's providers, which comes back as a new
 * session, the change then to be made again; first, the server's first
 * password, set for the user and then its proof; none, who can give the
 * user a password. Cancel throws the refusal, said in the page's language.
 * One dialog at a time: a second ask waits for the first.
 */

import { signal } from "@preact/signals";
import { useEffect, useRef, useState } from "preact/hooks";
import { loadIdentities, userPath } from "./account";
import { Modal } from "./dialog";
import { FormFooter } from "./field";
import { useLang } from "./lang";
import { NewPassword, newPasswordProblem, PasswordField, useListWait } from "./password";
import { mounter } from "./region";

/** The params of a refusal password_needed: the user asked, and its way. */
export interface AskParams {
  user?: unknown;
  way?: unknown;
}

/** What the dialog answers: the proof that sends the change once more; null for none. */
export interface AskAnswer {
  proof: string;
}

/** The ask shown: the user, its way, and its answer. */
interface Asking {
  user: string;
  way: string;
  done: (a: AskAnswer | null) => void;
}

const asking = signal<Asking | null>(null);

/** The asks in turn: each waits for the one before it. */
let queue: Promise<unknown> = Promise.resolve();

/**
 * askPassword shows the dialog for a refusal's params and answers its
 * proof, or null for Cancel, a provider's sign-in, which leaves the
 * page, and a way with no answer here; at once null where the page has
 * no place for it.
 */
export function askPassword(params: AskParams | null): Promise<AskAnswer | null> {
  const user = typeof params?.user === "string" ? params.user : "";
  const way = typeof params?.way === "string" ? params.way : "password";
  const turn = queue.then(
    () =>
      new Promise<AskAnswer | null>((resolve) => {
        if (!user || !mount()) {
          resolve(null);
          return;
        }
        asking.value = {
          user,
          way,
          done: (a) => {
            asking.value = null;
            resolve(a);
          },
        };
      }),
  );
  queue = turn.catch(() => null);
  return turn;
}

/** closeAsk answers the ask shown as Cancel does: at a sign-out, whose user it asked (index.ts signedOut). */
export function closeAsk(): void {
  asking.peek()?.done(null);
}

/**
 * failedText is a failure's line in the dialog: a wrong password as the
 * sign-in says it, with the password sign-in off one that may be of the
 * old kind, which is changed in My profile first (signIn's passwordOff);
 * else the error.
 */
function failedText(e: unknown): string {
  const err = e as { status?: number; message?: string; passwordOff?: boolean };
  if (err.status === 401 && err.passwordOff) return t("passwordAsk.wrongOrOld");
  if (err.status === 401) return t("login.wrong");
  return t("passwordAsk.failed", { error: err.message || "" });
}

/** WithPassword asks for the user's password and answers its proof (signIn with the purpose proof). */
function WithPassword({ a }: { a: Asking }) {
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    input.current?.focus();
  }, []);
  const submit = async (ev: Event) => {
    ev.preventDefault();
    if (busy || !password) return;
    setBusy(true);
    try {
      const r = await signIn(a.user, password, "proof");
      if (!r.proof) throw new Error(t("api.badToken"));
      a.done({ proof: r.proof });
    } catch (e) {
      setError(failedText(e));
      setPassword("");
      input.current?.focus();
    } finally {
      setBusy(false);
    }
  };
  return (
    <form class="password-ask-form" onSubmit={submit}>
      <p class="password-ask-text">{t("passwordAsk.text", { user: a.user })}</p>
      <input type="text" name="username" autocomplete="username" value={a.user} readOnly hidden />
      <PasswordField label={t("passwordAsk.password")} id="password-ask-input" name="password" autocomplete="current-password" required
        value={password} set={setPassword} inputRef={input} />
      <p class="small bad password-ask-error" role="alert">{error}</p>
      <FormFooter submit={t("passwordAsk.send")} busy={busy} off={!password} cancel={() => a.done(null)} />
    </form>
  );
}

/**
 * FirstPassword sets the server's first password, the user's own, which
 * no ask guards yet (D23-A, D36-A), and answers its proof.
 */
function FirstPassword({ a }: { a: Asking }) {
  const [password, setPassword] = useState("");
  const [again, setAgain] = useState("");
  const [refused, setRefused] = useState(0);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  // The password once set: a sign-in that failed after it is tried again
  // alone, since the PUT would now be asked.
  const setPw = useRef("");
  const newRef = useRef<HTMLInputElement>(null);
  const againRef = useRef<HTMLInputElement>(null);
  const listWait = useListWait();
  useEffect(() => {
    newRef.current?.focus();
  }, []);
  const submit = async (ev: Event) => {
    ev.preventDefault();
    if (busy) return;
    // what the form refuses of what is typed, said before it waits for the list of common passwords
    const refuses = () => {
      const problem = newPasswordProblem(password, again, [a.user]);
      setError(!problem || problem.rule || problem.again ? "" : problem.text);
      if (!problem) return false;
      if (problem.rule) setRefused((r) => r + 1);
      (problem.again ? againRef : newRef).current?.focus();
      return true;
    };
    if (!setPw.current && listWait.stops(ev, () => newRef.current?.value || "", refuses)) return;
    setBusy(true);
    try {
      if (!setPw.current) {
        await apiRequest("PUT", userPath(a.user), await registerPassword(a.user, password));
        setPw.current = password;
      }
      const r = await signIn(a.user, setPw.current, "proof");
      loadMe();
      if (!r.proof) throw new Error(t("api.badToken"));
      a.done({ proof: r.proof });
    } catch (e) {
      setError(failedText(e));
    } finally {
      setBusy(false);
    }
  };
  return (
    <form class="password-ask-form" onSubmit={submit}>
      <p class="password-ask-text">{t("passwordAsk.firstText", { user: a.user })}</p>
      <NewPassword ids={["password-ask-new", "password-ask-again"]} label={t("users.password")} value={password} set={setPassword}
        again={again} setAgain={setAgain} inputRef={newRef} againRef={againRef} context={() => [a.user]} refused={refused} suggest />
      {listWait.question}
      <p class="small bad password-ask-error" role="alert">{error}</p>
      <FormFooter submit={t("passwordAsk.send")} busy={busy} cancel={() => a.done(null)} />
    </form>
  );
}

/**
 * WithProvider offers a sign-in through each provider the user has an
 * account at, which leaves the page and comes back signed in anew, the
 * change then to be made again; in the app, and where none is found, it
 * says to sign out and in again.
 */
function WithProvider({ a }: { a: Asking }) {
  const [providers, setProviders] = useState<{ key: string; name: string }[] | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    if (appBridge()) {
      setProviders([]);
      return;
    }
    Promise.all([loadIdentities(a.user), loadLoginProviders()])
      .then(([ids, enabled]) => setProviders(enabled.filter((p) => ids.some((i) => i.provider === p.key))))
      .catch(() => setProviders([]));
  }, [a.user]);
  const go = async (key: string) => {
    try {
      const url = await startProvider(key);
      a.done(null);
      location.assign(url);
    } catch (e) {
      setError(failedText(e));
    }
  };
  const list = providers || [];
  return (
    <div class="password-ask-form">
      <p class="password-ask-text">{t(providers && !list.length ? "passwordAsk.providerApp" : "passwordAsk.providerText", { user: a.user })}</p>
      {list.length > 0 && (
        <p class="password-ask-providers">
          {list.map((p) => (
            <button key={p.key} type="button" class="password-ask-provider" onClick={() => go(p.key)}>{t("passwordAsk.provider", { name: p.name || p.key })}</button>
          ))}
        </p>
      )}
      <p class="small bad password-ask-error" role="alert">{error}</p>
      <FormFooter cancel={() => a.done(null)} />
    </div>
  );
}

/** WithNone says who can give the user a password: a manager of users, or the command line on the box. */
function WithNone({ a }: { a: Asking }) {
  return (
    <div class="password-ask-form">
      <p class="password-ask-text">{t("passwordAsk.noneText", { user: a.user })}</p>
      <FormFooter cancel={() => a.done(null)} cancelLabel={t("action.close")} />
    </div>
  );
}

/** PasswordAsk is the dialog, shown while an ask waits; its close is a Cancel. */
function PasswordAsk() {
  useLang();
  const a = asking.value;
  const first = a?.way === "first";
  return (
    <Modal shown={!!a} title={t(first ? "passwordAsk.firstTitle" : "passwordAsk.title")} cls="password-ask" onClose={() => a?.done(null)}>
      {a && (first ? <FirstPassword key={a.user} a={a} />
        : a.way === "provider" ? <WithProvider key={a.user} a={a} />
        : a.way === "none" ? <WithNone key={a.user} a={a} />
        : <WithPassword key={a.user} a={a} />)}
    </Modal>
  );
}

/** The dialog's place, the element of the page with the id password-ask, drawn at the first ask. */
const mount = mounter("password-ask", () => <PasswordAsk />);
