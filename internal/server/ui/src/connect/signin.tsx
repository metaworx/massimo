// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/signin.tsx
 *
 * The sign-in by which the password confirms a new server, on the apps' connect page (AP AppPages v2.2, Block 31, D55-A;
 * docs/app.md, "The password confirms the server"): the sheet's content (SignInBody), and askSignIn, which asks it, runs the
 * calls and does what follows a sign-in. The server is not proven until the app's signInFinish has checked it, so nothing it
 * says is shown before: every refusal is told in the page's own words by its code (FAILURES), with the address.
 *
 * The order: the OPAQUE client's first message, signInStart, the ceiling on the stretching the server asks before any of it
 * is done, the answer opened by the password, signInFinish. A start that is not finished is dropped, and the drop awaited,
 * before the next start. While signInFinish runs the sheet is held, since its answer decides. The password stays in the
 * field, which is emptied after each try and at every close. Once the password has opened the server's answer, the sheet
 * offers no other way.
 */

import { type Signal, signal } from "@preact/signals";
import type { RefObject } from "preact";
import type { Outcome } from "../shared/action";
import { Switch } from "../shared/field";
import type { AskHost } from "../shared/host";
import { type CodeWait, codeWait, type Passed, type Step, StepForm } from "../shared/second";
import { SignInForm } from "../shared/signinform";
import { hostOf } from "./addresses";
import { savedAt, shownName } from "./list";
import { openServer } from "./open";
import { showPage } from "./pages";
import { stepFailed } from "./password";
import { loadServers, probeServer } from "./probe";
import { inSheets } from "./queue";
import { closeSignIn, showSignIn } from "./sheets";
import { can, conn, say, serverById } from "./state";
import type { Server, SignInCode, SignInDone } from "./types";

/** What a sign-in at a new server is asked with. */
export interface SignInView {
  /** The https:// address signed in at, and the one that redirected there, "" for none. */
  url: string;
  from?: string;
  /** The server id and the CA key's fingerprint a link or an announcement named, "" for none. */
  node: string;
  ca: string;
  name: string;
  /** A link's addresses, saved beside url. */
  addresses: string[];
  link: boolean;
}

/** What askSignIn resolves: whether a server was added, or that the user goes another way, with why where the app says. */
export type SignInResult = boolean | { another: string };

/** One ask of the sheet. */
export interface SignInState extends SignInView {
  n: number;
  said: Signal<Outcome | null>;
  busy: Signal<boolean>;
  /** True while signInFinish runs: no close. */
  held: Signal<boolean>;
  /** True once the password opened the server's answer: no other way from then on. */
  opened: Signal<boolean>;
  /** True where "I sign in another way" is not offered. */
  noOther: Signal<boolean>;
  keep: Signal<boolean>;
  step: Signal<CodeWait | null>;
  userRef: RefObject<HTMLInputElement | null>;
  passRef: RefObject<HTMLInputElement | null>;
  closed: boolean;
  finishing: Promise<void>;
  result: SignInResult;
  /** The server added, what the toast says of it and whether its page is opened. */
  added: { server: Server; note: string; open: boolean; session: boolean } | null;
}

// FAILURES is what each code of the calls says: the text's key, with the address, or null for the app's own message (the
// certificate's dates); save_failed's message is the phone's reason, which its text takes. Every other code's message is the
// code itself and reaches no text; other goes on without this check, which only a sheet whose answer was never opened may.
const FAILURES: Record<SignInCode, { key: string | null; other?: boolean }> = {
  no_box_ca: { key: "", other: true },
  no_users: { key: "connect.signin.noUsers", other: true },
  ca_other: { key: "connect.signin.unreached" },
  cert_dates: { key: null },
  busy: { key: "connect.signin.busy" },
  unreached: { key: "connect.signin.unreached" },
  expired: { key: "connect.signin.unreached" },
  check_failed: { key: "connect.signin.checkFailed" },
  other_server: { key: "connect.signin.otherServer" },
  listed: { key: "connect.signin.unreached" },
  save_failed: { key: "connect.saveFailed" },
};

// The most stretching a server not yet proven may ask of the phone.
const KSF = /^m=(\d+),t=(\d+),p=(\d+)$/;
const CEILING = [65536, 4, 4];

// The nodes and CA keys of the links whose server's answer the password did not open, in this run.
const barred = new Set<string>();

// The tries one after the other, each with its drop, so that no start finds the last one's handle still held.
let tries: Promise<unknown> = Promise.resolve();
let asks = 0;

/** askSignIn asks the sheet at its turn and, once it closed, does what follows a sign-in. */
export async function askSignIn(view: SignInView): Promise<SignInResult> {
  const s: SignInState = {
    ...view,
    n: ++asks,
    said: signal(null),
    busy: signal(false),
    held: signal(false),
    opened: signal(false),
    noOther: signal(view.link && (barred.has(view.node) || barred.has(view.ca))),
    keep: signal(false),
    step: signal(null),
    userRef: { current: null },
    passRef: { current: null },
    closed: false,
    finishing: Promise.resolve(),
    result: false,
    added: null,
  };
  await inSheets("signin-dialog", () => showSignIn(s));
  s.closed = true;
  empty(s);
  s.step.peek()?.left();
  await s.finishing;
  if (s.added) await follow(s, s.added);
  return s.result;
}

function empty(s: SignInState) {
  if (s.passRef.current) s.passRef.current.value = "";
}

function tell(s: SignInState, key: string, error = "") {
  s.said.value = { text: t(key, { address: hostOf(s.url), error }), ok: false };
}

// another closes the sheet for another way, why saying why it is taken; not offered, the why is all that is said.
function another(s: SignInState, why: string) {
  if (s.noOther.peek()) {
    s.said.value = { text: why, ok: false };
    return;
  }
  s.result = { another: why };
  closeSignIn();
}

async function submit(s: SignInState, user: string, password: string) {
  if (s.busy.peek()) return;
  if (!user || !password) {
    s.said.value = { text: t("login.missing"), ok: false };
    (user ? s.passRef : s.userRef).current?.focus();
    return;
  }
  s.busy.value = true;
  s.said.value = { text: t("connect.signin.checking"), ok: true, state: true };
  const run = tries.then(() => (s.closed ? undefined : attempt(s, user, password)));
  tries = run.catch(() => undefined);
  try {
    await run;
  } finally {
    empty(s);
    s.busy.value = false;
  }
  if (!s.closed && !s.step.peek()) s.passRef.current?.focus();
}

// attempt is one try: a start, and its finish or its drop.
async function attempt(s: SignInState, user: string, password: string) {
  const bridge = conn.bridge!;
  let handle = "";
  try {
    const opaque = await opaqueModule();
    const start = opaque.client.startLogin({ password });
    const got = await bridge.signInStart!(s.url, user, start.startLoginRequest, s.node, s.ca);
    handle = got.handle;
    if (s.closed) return;
    const asked = KSF.exec(got.ksf);
    if (!asked) return tell(s, "connect.signin.unreached");
    if (CEILING.some((most, i) => Number(asked[i + 1]) > most)) return another(s, t("connect.signin.ksf"));
    const end = opaque.client.finishLogin({ clientLoginState: start.clientLoginState, loginResponse: got.ke2, password, keyStretching: keyStretching(got.ksf) });
    if (s.closed) return;
    if (!end) {
      if (s.link) {
        barred.add(s.node);
        barred.add(s.ca);
        s.noOther.value = true;
      }
      return tell(s, "connect.signin.notOpened");
    }
    s.opened.value = true;
    s.noOther.value = true;
    handle = ""; // signInFinish takes it
    s.held.value = true;
    s.finishing = finish(s, got.handle, end.finishLoginRequest);
    await s.finishing;
  } catch (e) {
    await failed(s, e);
  } finally {
    if (handle) await bridge.signInDrop!(handle).catch(() => undefined);
  }
}

// failed tells the refusal of a start by its code alone; an unknown code reads as a server that did not answer.
async function failed(s: SignInState, e: unknown) {
  const err = e as Error & { code?: SignInCode };
  const code: SignInCode = err.code && err.code in FAILURES ? err.code : "unreached";
  const is = FAILURES[code];
  if (code === "listed") {
    await loadServers();
    const known = s.node ? conn.servers.find((x) => x.node === s.node) : undefined;
    if (known) {
      say(t("connect.knownNotChanged", { name: shownName(known), address: savedAt(known) }), { kind: "error" });
      closeSignIn();
      return;
    }
  }
  if (code === "no_box_ca" && s.link) {
    say(t("connect.link.unshown"), { kind: "error" });
    closeSignIn();
  } else if (code === "ca_other" && s.link) {
    say(t("connect.link.caOther", { address: hostOf(s.url) }), { kind: "error" });
    closeSignIn();
  } else if (is.other && !s.opened.peek()) another(s, is.key ? t(is.key) : "");
  else if (is.key === null) s.said.value = { text: err.message, ok: false };
  else tell(s, is.key || "connect.signin.unreached", code === "save_failed" ? err.message : "");
}

// finish has the app check the server, save it and sign in; the sheet is held until it answered.
async function finish(s: SignInState, handle: string, ke3: string) {
  let done: SignInDone;
  try {
    done = await conn.bridge!.signInFinish!(handle, ke3, s.name || conn.heard[s.node] || hostOf(s.url), s.addresses);
  } catch (e) {
    s.held.value = false;
    await failed(s, e);
    return;
  }
  s.held.value = false;
  s.result = true;
  const server = done.server;
  const named = { name: server.name };
  s.added = { server, note: t("connect.added", named), open: true, session: !done.step && !done.failed };
  if (done.failed) s.added.note = t("connect.signin.failed");
  else if (done.step && done.step.second !== "totp") s.added.note = t("connect.signin.factor");
  else if (done.step && !s.closed) return second(s, done.step);
  closeSignIn();
}

// second asks the code of the step in the same sheet; left, the server stays added and its page is not opened.
function second(s: SignInState, first: Step) {
  const added = s.added!;
  added.open = false;
  const skew = (first as { skew?: number }).skew || 0;
  const host = {
    skew: () => skew,
    inApp: () => true,
    signedOut: () => true,
    async send(body: Record<string, unknown>): Promise<Passed | Step> {
      let next: SignInDone;
      try {
        next = await conn.bridge!.signInSecond!(added.server.id, s.url, body.pending as string, body.code as string);
      } catch (e) {
        throw stepFailed(e);
      }
      if (next.failed) wait.ended(t("connect.signin.failed"));
      else if (next.step?.second === "totp") return next.step;
      else if (next.step) wait.ended(t("connect.signin.factor"));
      return { token: "" };
    },
  } as unknown as AskHost;
  const { wait, answer } = codeWait(first, host);
  const end = (note?: string) => {
    added.open = true;
    if (note) added.note = note;
    else added.session = true;
    closeSignIn();
  };
  answer.then((passed) => {
    if (passed) end();
  }, (e: Error) => end(e.message));
  s.step.value = wait;
}

// follow shows the server added, keeps the login where the switch is on, and opens its page.
async function follow(s: SignInState, { server, note, open, session }: NonNullable<SignInState["added"]>) {
  await loadServers();
  // removed from the list while the app checked: nothing to show or open
  if (!serverById(server.id)) return;
  conn.found = conn.found.filter((f) => !(server.node && f.node === server.node) && f.url !== s.url);
  showPage(null);
  say(note);
  document.querySelector<HTMLElement>(`.server-row[data-id="${CSS.escape(server.id)}"] .server-open`)?.focus();
  await probeServer(serverById(server.id));
  if (session && s.keep.peek()) {
    try {
      await conn.bridge!.keep!(server.id, s.url);
      await loadServers();
    } catch (e) {
      say((stepFailed(e) as Error).message, { kind: "error" });
    }
  }
  if (open) await openServer(server.id);
}

/** SignInBody is the sheet's content: the form, then the second step where the server asks one. */
export function SignInBody({ s }: { s: SignInState }) {
  const wait = s.step.value;
  if (wait) {
    return <StepForm wait={wait} id="signin-code" submit={t("login.submit")} cancel={t("action.cancel")} onCancel={closeSignIn} />;
  }
  const busy = s.busy.value;
  const address = hostOf(s.url);
  return (
    <SignInForm hidden={false} busy={busy} off={false} said={s.said.value} reset={s.n} userRef={s.userRef} passRef={s.passRef}
      onSubmit={(user, password) => void submit(s, user, password)}
      lead={
        <>
          {s.from && <p id="signin-moved">{t("connect.fpMoved", { from: s.from, address: s.url })}</p>}
          <p id="signin-text">{t("connect.signin.above", { address })}</p>
        </>
      }
      cancel={<button type="button" id="signin-cancel" disabled={s.held.value} onClick={closeSignIn}>{t("action.cancel")}</button>}
      after={s.noOther.value || s.opened.value ? null : (
        <p class="signin-other">
          <button type="button" id="signin-other" disabled={busy} onClick={() => another(s, "")}>{t("connect.signin.other")}</button>
        </p>
      )}>
      {conn.can && can("keep") && <Switch id="signin-keep" name="keep" label={t("connect.signin.keep")} checked={s.keep.value} onChange={(on) => { s.keep.value = on; }} />}
    </SignInForm>
  );
}
