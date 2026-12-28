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
 * password, set for the user and then its proof; code, for a user who
 * signs in with one-time codes alone, the current one, and the factor's
 * code beside it where the user has one, after which the next one is shown
 * (AP SecondFactor, D119-A); none, who can give the user a password.
 * Cancel throws the refusal, said in the page's language. The bodies of
 * password, provider and none lead with one line of their own, "This
 * change requires your authorization." (passwordAsk.lead, a p apart from
 * the one key's text under it, AP Dropdowns v1.4, D50-A); the first body's
 * and the code's, whose own title and text say what they ask, have none.
 * For a user with a second factor the password is followed by the code's
 * form in the same dialog (shared/second.tsx; AP SecondFactor v1.4,
 * Block 6). The dialog asks for a code alone too (askCode), for a sign-in
 * that has no place of its own for it: the current password of one's own
 * change, and the first owner's where its role requires a factor to be set
 * up (Block 8). One dialog at a time: a second ask waits for the first.
 * The dialog is modal but not in the browser's top layer (PageModal of
 * dialog.tsx, AP Dropdowns, Block 20): a password manager's extension adds
 * its icon and its list to the page's body, which the top layer would lie
 * over and a modal dialog would block, so the page's own content is inert
 * while it shows, and the extension's nodes are not.
 *
 * What it asks of its page (the sign-in, a step's request, the second
 * factor's flag, the clock) goes through a host (host.ts): the web page's,
 * which index.ts registers, or the one an ask is given, the apps' connect
 * page's (AP AppPages v1.1, Block 5). A way the host does not offer ends
 * the ask at once, as a way with no answer here does.
 */

import { signal } from "@preact/signals";
import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import { ResultLine, useError } from "./badge";
import { PageModal } from "./dialog";
import { FormFooter } from "./field";
import { type AskHost, type AskProvider, type AskWay, offers, webHost } from "./host";
import { useLang } from "./lang";
import { NewPassword, newPasswordProblem, PasswordField, useListWait } from "./password";
import { mounter } from "./region";
import { type CodeWait, codeWait, type Passed, type Step, StepForm, stepTitle } from "./second";
import { NewCode } from "./setupcode";

/** The params of a refusal password_needed: the user asked, and its way. */
export interface AskParams {
  user?: unknown;
  way?: unknown;
}

/** What the dialog answers: the proof that sends the change once more; null for none. */
export interface AskAnswer {
  proof: string;
}

/** The ask shown: its number, the user, its way, and its answer; for the way code, the step waited for. */
interface Asking {
  id: number;
  user: string;
  way: string;
  wait?: CodeWait;
  host: AskHost;
  done: (a: AskAnswer | null) => void;
}

const asking = signal<Asking | null>(null);

/** True while the dialog shows a new one-time code, which closing it would lose. */
const keeping = signal(false);

/** The asks in turn: each waits for the one before it. */
let queue: Promise<unknown> = Promise.resolve();

let asks = 0;

/**
 * show shows the dialog for an ask in its turn and answers its proof, null
 * for none, and at once where the page has no place for it. An ask is
 * answered once: a request of one closed already, whose answer comes late,
 * closes nothing of the next.
 */
function show(what: Omit<Asking, "id" | "done">): Promise<AskAnswer | null> {
  const turn = queue.then(
    () =>
      new Promise<AskAnswer | null>((resolve) => {
        if (!mount()) {
          resolve(null);
          return;
        }
        const mine: Asking = {
          ...what,
          id: ++asks,
          done: (a) => {
            if (asking.peek() !== mine) return;
            keeping.value = false;
            asking.value = null;
            resolve(a);
          },
        };
        asking.value = mine;
      }),
  );
  queue = turn.catch(() => null);
  return turn;
}

/**
 * askPassword shows the dialog for a refusal's params and answers its
 * proof, or null for Cancel, a provider's sign-in, which leaves the
 * page, and a way with no answer here; at once null where the page has
 * no place for it.
 */
export function askPassword(params: AskParams | null, host: AskHost = webHost()): Promise<AskAnswer | null> {
  const user = typeof params?.user === "string" ? params.user : "";
  const way = typeof params?.way === "string" ? params.way : "password";
  return user && offers(host, way as AskWay) ? show({ user, way, host }) : Promise.resolve(null);
}

/**
 * askCode asks in the dialog for the code of a pending step and answers
 * what the code gave, null for Cancel (MassimoParts.askCode, which signIn
 * of login.js calls where its caller asks nowhere else).
 */
export function askCode(step: Step): Promise<Passed | null> {
  const host = webHost();
  const { wait, answer } = codeWait(step, host);
  show({ user: "", way: "code", wait, host }).then(wait.left); // Cancel, Escape, a sign-out
  // the step passed or ended while its dialog shows: the dialog goes
  const close = () => {
    const a = asking.peek();
    if (a?.wait === wait) a.done(null);
  };
  answer.then(close, close);
  return answer;
}

/**
 * closeAsk answers the ask shown as Cancel does: at a sign-out, whose user
 * it asked (index.ts signedOut); but not while it shows or waits for codes
 * given once, which may be the only way back in.
 */
export function closeAsk(): void {
  const a = asking.peek();
  if (!keeping.peek() && !a?.wait?.sending.peek() && !a?.wait?.shown.peek()) a?.done(null);
}

/**
 * failedText is a failure's line in the dialog: a wrong password as the
 * sign-in says it, with the password sign-in off one that may be of the
 * old kind, which is changed in My profile first (signIn's passwordOff);
 * why a second step ended as it says it; else the error.
 */
function failedText(e: unknown): string {
  const err = e as { status?: number; message?: string; passwordOff?: boolean; said?: boolean };
  if (err.said) return err.message || "";
  if (err.status === 401 && err.passwordOff) return t("passwordAsk.wrongOrOld");
  if (err.status === 401) return t("login.wrong");
  return t("passwordAsk.failed", { error: err.message || "" });
}

/**
 * useCodeHere is the second step shown in a form's own place: wait, the
 * step being waited for, null for none, and ask, which signIn of login.js
 * calls with it. A form that is gone (its dialog cancelled or closed)
 * leaves the step, and asks no more for one that comes after.
 */
function useCodeHere(host: AskHost): { wait: CodeWait | null; gone: () => boolean; ask: (step: Step) => Promise<Passed | null> } {
  const [wait, setWait] = useState<CodeWait | null>(null);
  const open = useRef<CodeWait | null>(null);
  const gone = useRef(false);
  useEffect(
    () => () => {
      gone.current = true;
      open.current?.left();
    },
    [],
  );
  return {
    wait,
    gone: () => gone.current,
    ask(step) {
      if (gone.current) return Promise.resolve(null);
      const w = codeWait(step, host);
      open.current = w.wait;
      setWait(w.wait);
      return w.answer.finally(() => {
        open.current = null;
        setWait(null);
      });
    },
  };
}

/** Code is the second step's form in the dialog, Cancel the dialog's. */
function Code({ wait, onCancel }: { wait: CodeWait; onCancel: () => void }) {
  return (
    <div class="password-ask-form">
      <StepForm key={wait.id} wait={wait} id="password-ask-code" submit={t("passwordAsk.send")} cancel={t("action.cancel")} onCancel={onCancel} />
    </div>
  );
}

/** WithPassword asks for the user's password, then the code of a second factor, and answers its proof (signIn with the purpose proof). */
function WithPassword({ a }: { a: Asking }) {
  const [password, setPassword] = useState("");
  const [error, setError] = useError();
  const [busy, setBusy] = useState(false);
  const input = useRef<HTMLInputElement>(null);
  const code = useCodeHere(a.host);
  // the password's field in focus as the box is drawn (a layout effect, not a frame later), at the start and again where the code's form gave way to it, what it holds
  // (a wrong password, or the one whose code's step ended) selected, so that typing replaces it and an arrow key edits it (AP AppPages v1.4, Block 16)
  useLayoutEffect(() => {
    if (code.wait) return;
    input.current?.focus();
    input.current?.select();
  }, [code.wait]);
  const submit = async (ev: Event) => {
    ev.preventDefault();
    if (busy || !password) return;
    setBusy(true);
    setError("");
    try {
      const r = await a.host.prove(a.user, password, code.ask);
      if (!r.proof) throw new Error(t("api.badToken"));
      a.done({ proof: r.proof });
    } catch (e) {
      if (code.gone()) return;
      // a wrong password stays in the field, masked at the submit (PasswordInput), and selected
      setError(failedText(e), input.current);
      input.current?.focus();
      input.current?.select();
    } finally {
      setBusy(false);
    }
  };
  if (code.wait) return <Code wait={code.wait} onCancel={() => a.done(null)} />;
  return (
    <form class="password-ask-form" onSubmit={submit}>
      <p class="password-ask-lead">{t("passwordAsk.lead")}</p>
      <p class="password-ask-text">{t("passwordAsk.text", { user: a.user })}</p>
      <input type="text" name="username" autocomplete="username" value={a.user} readOnly hidden />
      <PasswordField label={t("passwordAsk.password")} id="password-ask-input" name="password" autocomplete="current-password" required
        value={password} set={setPassword} inputRef={input} />
      <ResultLine cls="small password-ask-error" role="alert" res={error} kept />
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
  const [error, setError] = useError();
  const [busy, setBusy] = useState(false);
  // The password once set: a sign-in that failed after it is tried again
  // alone, since the PUT would now be asked.
  const setPw = useRef("");
  const newRef = useRef<HTMLInputElement>(null);
  const againRef = useRef<HTMLInputElement>(null);
  const listWait = useListWait();
  const code = useCodeHere(a.host);
  useLayoutEffect(() => {
    if (!code.wait) newRef.current?.focus();
  }, [code.wait]);
  const submit = async (ev: Event) => {
    ev.preventDefault();
    if (busy) return;
    // what the form refuses of what is typed, said before it waits for the list of common passwords
    const refuses = () => {
      const problem = newPasswordProblem(password, again, [a.user]);
      const field = (problem?.again ? againRef : newRef).current;
      setError(!problem || problem.rule || problem.again ? "" : problem.text, field);
      if (!problem) return false;
      if (problem.rule) setRefused((r) => r + 1);
      field?.focus();
      return true;
    };
    if (!setPw.current && listWait.stops(ev, () => newRef.current?.value || "", refuses)) return;
    setBusy(true);
    try {
      if (!setPw.current) {
        if (!a.host.setFirstPassword) throw new Error("this host sets no first password");
        await a.host.setFirstPassword(a.user, password);
        setPw.current = password;
      }
      const r = await a.host.prove(a.user, setPw.current, code.ask);
      a.host.loadMe?.();
      if (!r.proof) throw new Error(t("api.badToken"));
      a.done({ proof: r.proof });
    } catch (e) {
      if (!code.gone()) setError(failedText(e), newRef.current);
    } finally {
      setBusy(false);
    }
  };
  if (code.wait) return <Code wait={code.wait} onCancel={() => a.done(null)} />;
  return (
    <form class="password-ask-form" onSubmit={submit}>
      <p class="password-ask-text">{t("passwordAsk.firstText", { user: a.user })}</p>
      <NewPassword ids={["password-ask-new", "password-ask-again"]} label={t("users.password")} value={password} set={setPassword}
        again={again} setAgain={setAgain} inputRef={newRef} againRef={againRef} context={() => [a.user]} refused={refused} suggest />
      {listWait.question}
      <ResultLine cls="small password-ask-error" role="alert" res={error} kept />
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
  const [providers, setProviders] = useState<AskProvider[] | null>(null);
  const [error, setError] = useError();
  useEffect(() => {
    if (a.host.inApp() || !a.host.providers) {
      setProviders([]);
      return;
    }
    a.host.providers(a.user).then(setProviders, () => setProviders([]));
  }, [a.user, a.host]);
  const go = async (key: string) => {
    try {
      const url = await a.host.startProvider?.(key);
      if (!url) throw new Error("no provider");
      a.done(null);
      location.assign(url);
    } catch (e) {
      setError(failedText(e));
    }
  };
  const list = providers || [];
  return (
    <div class="password-ask-form">
      <p class="password-ask-lead">{t("passwordAsk.lead")}</p>
      <p class="password-ask-text">{t(providers && !list.length ? "passwordAsk.providerApp" : "passwordAsk.providerText", { user: a.user })}</p>
      {list.length > 0 && (
        <p class="password-ask-providers">
          {list.map((p) => (
            <button key={p.key} type="button" class="password-ask-provider" onClick={() => go(p.key)}>{t("passwordAsk.provider", { name: p.name || p.key })}</button>
          ))}
        </p>
      )}
      <ResultLine cls="small password-ask-error" role="alert" res={error} kept />
      <FormFooter cancel={() => a.done(null)} />
    </div>
  );
}

/**
 * WithOneTimeCode asks for the one-time code of a user who has no password,
 * with the factor's code where the user has one, and answers its proof once
 * the user has kept the next code, which the server gives for the one spent.
 */
function WithOneTimeCode({ a }: { a: Asking }) {
  // the host is asked once: a web page answers at once, the app's answer comes through its bridge
  const asked = useRef<boolean | Promise<boolean> | null>(null);
  if (asked.current === null) asked.current = a.host.factor();
  const [factor, setFactor] = useState(asked.current === true);
  const [code, setCode] = useState("");
  const [second, setSecond] = useState("");
  const [error, setError] = useError();
  const [busy, setBusy] = useState(false);
  const [got, setGot] = useState<{ proof?: string; setup_code: string; setup_code_expires_at?: string } | null>(null);
  const input = useRef<HTMLInputElement>(null);
  useLayoutEffect(() => {
    input.current?.focus();
  }, []);
  // whether the user has a factor, which the form then asks the code of too; the host may have to read it first
  useEffect(() => {
    let live = true;
    Promise.resolve(asked.current).then((f) => live && setFactor(!!f), () => {});
    return () => {
      live = false;
    };
  }, []);
  const submit = async (ev: Event) => {
    ev.preventDefault();
    if (busy || !code.trim() || (factor && !second.trim())) return;
    setBusy(true);
    keeping.value = true;
    setError("");
    try {
      setGot(await a.host.oneTimeCode(code.trim(), factor ? second.trim() : undefined));
      a.host.loadMe?.(); // the session has given a second factor now
    } catch (e) {
      keeping.value = false;
      if (a.host.signedOut()) a.done(null); // signed out meanwhile
      // the factor's flag could not be read, and the server wants its code: the field for it is shown now
      if ((e as { code?: string }).code === "2fa_code_needed") setFactor(true);
      setError((e as Error).message, input.current);
    } finally {
      setBusy(false);
    }
  };
  if (got) {
    return (
      <div class="password-ask-form">
        <NewCode code={got.setup_code} until={got.setup_code_expires_at} done={() => a.done(got.proof ? { proof: got.proof } : null)} />
      </div>
    );
  }
  return (
    <form class="password-ask-form" onSubmit={submit}>
      <p class="password-ask-text">{t("passwordAsk.codeText", { user: a.user })}</p>
      <label><span>{t("code.label")}</span> <input ref={input} type="text" id="password-ask-one-time" class="mono" name="setup_code" autocomplete="off"
        autocapitalize="none" spellcheck={false} value={code} onInput={(ev) => setCode(ev.currentTarget.value)} /></label>
      {factor && (
        <label><span>{t("factor.offCode")}</span> <input type="text" id="password-ask-factor" class="mono" name="code" autocomplete="one-time-code"
          autocapitalize="none" spellcheck={false} value={second} onInput={(ev) => setSecond(ev.currentTarget.value)} /></label>
      )}
      <ResultLine cls="small password-ask-error" role="alert" res={error} kept />
      <FormFooter submit={t("passwordAsk.send")} busy={busy} off={!code.trim() || (factor && !second.trim())} cancel={() => a.done(null)} />
    </form>
  );
}

/** WithNone says who can give the user a password: a manager of users, or the command line on the box. */
function WithNone({ a }: { a: Asking }) {
  return (
    <div class="password-ask-form">
      <p class="password-ask-lead">{t("passwordAsk.lead")}</p>
      <p class="password-ask-text">{t("passwordAsk.noneText", { user: a.user, arg: a.user.includes("'") ? '"' + a.user + '"' : a.user })}</p>
      <FormFooter cancel={() => a.done(null)} cancelLabel={t("action.close")} />
    </div>
  );
}

/**
 * PasswordAsk is the dialog, shown while an ask waits; its close is a Cancel.
 * It is a PageModal, modal without the browser's top layer, which a password
 * manager's icon and list would be hidden behind and blocked by.
 */
function PasswordAsk() {
  useLang();
  const a = asking.value;
  const first = a?.way === "first";
  return (
    <PageModal shown={!!a} title={a?.wait ? stepTitle(a.wait) || t("second.title") : t(first ? "passwordAsk.firstTitle" : "passwordAsk.title")} cls="password-ask"
      held={keeping.value || !!a?.wait?.sending.value || !!a?.wait?.shown.value} onClose={() => a?.done(null)}>
      {a && (a.wait ? <Code key={a.id} wait={a.wait} onCancel={() => a.done(null)} />
        : first ? <FirstPassword key={a.id} a={a} />
        : a.way === "provider" ? <WithProvider key={a.id} a={a} />
        : a.way === "code" ? <WithOneTimeCode key={a.id} a={a} />
        : a.way === "none" ? <WithNone key={a.id} a={a} />
        : <WithPassword key={a.id} a={a} />)}
    </PageModal>
  );
}

/** The dialog's place, the element of the page with the id password-ask, drawn at the first ask. */
const mount = mounter("password-ask", () => <PasswordAsk />);
