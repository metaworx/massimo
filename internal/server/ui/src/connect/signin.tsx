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
 * offers no other way, and a link whose server's answer was judged, opened or not, offers none again for a day, kept on the
 * phone, unless a sign-in with the right password adds its server, by the link or by its address (barred, D59-D).
 *
 * Where no check can be made (no box CA, no users, a password that opened nothing and the user's own choice, or a stretching
 * above the ceiling), a new server typed or found is compared instead (D56-A): the sheet asks for its link or its
 * fingerprint, and only that text answers it. What the server showed stays in the page's memory: it is drawn, written to the
 * document and logged nowhere, before a mismatch or after it.
 */

import { type Signal, signal } from "@preact/signals";
import type { RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Outcome } from "../shared/action";
import { ResultLine } from "../shared/badge";
import { Switch } from "../shared/field";
import type { AskHost } from "../shared/host";
import { tParts } from "../shared/lang";
import { type CodeWait, codeWait, type Passed, type Step, StepForm } from "../shared/second";
import { SignInForm } from "../shared/signinform";
import { TlsCommand } from "../shared/tlscommand";
import { hostOf, movedLine } from "./addresses";
import { savedAt, shownName } from "./list";
import { openServer } from "./open";
import { showPage } from "./pages";
import { stepFailed } from "./password";
import { loadServers, probeServer } from "./probe";
import { inSheets, sheets } from "./queue";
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
  /** The login name a link gave, filled into the form, none where it gave none. */
  user?: string;
  /** For a server typed or found, what it showed: the fingerprint of its certificate and of the box CA's key, "" for none. */
  shows?: { fp: string; ca: string };
}

/**
 * What askSignIn resolves: whether a server was added; "matched", the text given is the one the server shows; or, for a
 * link, that the user goes another way, with why where the app says.
 */
export type SignInResult = boolean | "matched" | { another: string };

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
  /** True where the last try ended in the app's failed check ("Do not go on"): the focus goes to Cancel. */
  distrust: Signal<boolean>;
  keep: Signal<boolean>;
  step: Signal<CodeWait | null>;
  /** Null while the form asks; else the comparison, with why it is asked, "" for none. */
  compare: Signal<string | null>;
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

// stretchable says whether the stretching a server asks, ksf, is one the phone does.
function stretchable(ksf: string): "unreadable" | "too_much" | "" {
  const asked = KSF.exec(ksf);
  if (!asked) return "unreadable";
  return CEILING.some((most, i) => Number(asked[i + 1]) > most) ? "too_much" : "";
}

/**
 * signInUnasked signs user in with password at url with no sheet and saves the server as name, by the calls of the
 * sheet: for the phone's own server as its owner is made, whose CA the app takes from the add-on (AP MobileApp v2.7).
 * It resolves the server saved with its session, and null for any refusal or failure.
 */
export async function signInUnasked(url: string, user: string, password: string, node: string, name: string): Promise<Server | null> {
  const bridge = conn.bridge!;
  if (!bridge.signInStart || !bridge.signInFinish) return null;
  let handle = "";
  try {
    const opaque = await opaqueModule();
    const start = opaque.client.startLogin({ password });
    const got = await bridge.signInStart(url, user, start.startLoginRequest, node, "");
    handle = got.handle;
    if (stretchable(got.ksf)) return null;
    const end = opaque.client.finishLogin({ clientLoginState: start.clientLoginState, loginResponse: got.ke2, password, keyStretching: keyStretching(got.ksf) });
    if (!end) return null;
    handle = ""; // signInFinish takes it
    const done = await bridge.signInFinish(got.handle, end.finishLoginRequest, name, []);
    return done.failed || done.step ? null : done.server;
  } catch (e) {
    return null;
  } finally {
    if (handle) await bridge.signInDrop?.(handle).catch(() => undefined);
  }
}

// The nodes and CA keys of the links whose server's answer was judged and added no server, each with the time it was barred
// at, for a day from then (D59-D): kept in localStorage, on the phone, over the app's closing; where the storage refuses, the
// map holds them until the page is loaded anew. Node ids, CA fingerprints and those times alone.
const BARRED = "massimo.barred";
const DAY_MS = 24 * 60 * 60 * 1000;
const barred = new Map<string, number>(barredBefore());
tidyBarred();

// barredBefore is what the storage kept; a value of another shape reads as none.
function barredBefore(): [string, number][] {
  try {
    const kept: unknown = JSON.parse(localStorage.getItem(BARRED) || "{}");
    if (!kept || typeof kept !== "object" || Array.isArray(kept)) return [];
    return Object.entries(kept).filter((e): e is [string, number] => typeof e[1] === "number");
  } catch (e) {
    return [];
  }
}

// keepBarred writes the entries that still count.
function keepBarred() {
  const now = Date.now();
  for (const [id, at] of barred) {
    if (now - at >= DAY_MS) barred.delete(id);
  }
  try {
    localStorage.setItem(BARRED, JSON.stringify(Object.fromEntries(barred)));
  } catch (e) {
    // the map holds them for this page
  }
}

// tidyBarred takes a time later than now, the phone's clock set back since, as now, so that such a bar lasts a day from
// here, no more and no less; and drops the entries a day old or older. It writes only where it changed something.
function tidyBarred() {
  const now = Date.now();
  let changed = false;
  for (const [id, at] of barred) {
    if (at > now) barred.set(id, now);
    else if (now - at < DAY_MS) continue;
    else barred.delete(id);
    changed = true;
  }
  if (changed) keepBarred();
}

// bar bars the ids, a link's node and CA key, from now, or lifts their bar.
function bar(ids: (string | undefined)[], on: boolean) {
  for (const id of ids) {
    if (!id) continue;
    if (on) barred.set(id, Date.now());
    else barred.delete(id);
  }
  keepBarred();
}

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
    noOther: signal(false),
    distrust: signal(false),
    keep: signal(false),
    step: signal(null),
    compare: signal(view.shows && !view.shows.ca ? "" : null),
    userRef: { current: null },
    passRef: { current: null },
    closed: false,
    finishing: Promise.resolve(),
    result: false,
    added: null,
  };
  // the bar is read at the sheet's turn: a sheet that waited may have been asked before the one that set it
  await inSheets("signin-dialog", () => {
    s.noOther.value = s.link && isBarred(s);
    return showSignIn(s);
  });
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

// isBarred says whether a link's server was judged and not added within the last day: its node or CA key is barred. The
// time is judged here, at each ask, so that a page left open past the day is right too.
export function isBarred({ node, ca }: { node: string; ca: string }): boolean {
  tidyBarred();
  const now = Date.now();
  return [node, ca].some((id) => now - (barred.get(id) ?? -Infinity) < DAY_MS);
}

// close closes the sheet of s where it still is open: by the time an answer comes, the dialog may hold the next ask.
function close(s: SignInState) {
  if (!s.closed) closeSignIn();
}

// another takes another way, why saying why: a link's sheet closes, for the link to be saved as it says, and else the sheet
// asks for the text to compare. Where no other way is offered, the why is all that is said.
function another(s: SignInState, why: string) {
  if (s.noOther.peek()) {
    s.said.value = { text: why, ok: false };
  } else if (s.link) {
    s.result = { another: why };
    close(s);
  } else {
    empty(s);
    s.said.value = null;
    s.compare.value = why;
  }
}

// hex is a certificate's fingerprint as its bytes, however written: "SHA256:" or not, its separators or none, any case; ""
// for what is none.
function hex(text: string): string {
  const h = text.replace(/^\s*sha256[:\s-]*/i, "").replace(/[:\s-]/g, "");
  return /^[0-9a-f]{64}$/i.test(h) ? h.toUpperCase() : "";
}

// keyText is a CA key's fingerprint without the spaces and the "SHA256:" a user may leave out; its base64 keeps its case.
const keyText = (text: string) => text.replace(/\s/g, "").replace(/^sha256:/i, "");

// compare answers the comparison: a link that names the server's CA key, or a fingerprint it showed, whole.
async function compare(s: SignInState, text: string) {
  const shows = s.shows!;
  const link = conn.bridge!.readLink ? await conn.bridge!.readLink(text).catch(() => null) : null;
  if (s.closed) return;
  const matches = link ? !link.error && !!shows.ca && link.ca === shows.ca
    : (!!hex(text) && hex(text) === hex(shows.fp)) || (!!shows.ca && keyText(text) === keyText(shows.ca));
  if (!matches) return tell(s, "connect.signin.noMatch");
  s.result = "matched";
  close(s);
}

/** Moved names the redirect that led here, where it led to another address. */
function Moved({ s }: { s: SignInState }) {
  const line = movedLine(s.from, s.url);
  return line ? <p id="signin-moved">{line}</p> : null;
}

/** Compare is the comparison: one field for the server's link or its fingerprint, and nothing of what the server showed. */
function Compare({ s, why }: { s: SignInState; why: string }) {
  const [text, setText] = useState("");
  useLayoutEffect(() => {
    s.userRef.current?.focus();
  }, [s]);
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (text.trim()) void compare(s, text.trim());
  };
  return (
    <form id="signin-compare" noValidate onSubmit={submit}>
      <Moved s={s} />
      {why && <p id="signin-why">{why}</p>}
      <p id="signin-ask">{tParts("connect.signin.compare", {}, { command: <TlsCommand /> })}</p>
      <input ref={s.userRef} type="text" id="signin-shown" class="mono" aria-labelledby="signin-ask" autocomplete="off" autocapitalize="none" spellcheck={false} value={text}
        onInput={(ev) => { setText(ev.currentTarget.value); s.said.value = null; }} />
      <ResultLine id="signin-mismatch" cls="small" role="alert" res={s.said.value} />
      <div class="actions">
        <button type="button" id="signin-cancel" onClick={closeSignIn}>{t("action.cancel")}</button>
        <button type="submit" class="primary" disabled={!text.trim()}>{t("connect.link.add")}</button>
      </div>
    </form>
  );
}

async function submit(s: SignInState, user: string, password: string) {
  if (s.busy.peek()) return;
  if (!user || !password) {
    s.said.value = { text: t("login.missing"), ok: false };
    (user ? s.passRef : s.userRef).current?.focus();
    return;
  }
  s.busy.value = true;
  s.distrust.value = false;
  s.said.value = { text: t("connect.signin.checking"), ok: true, state: true };
  const run = tries.then(() => (s.closed ? undefined : attempt(s, user, password)));
  tries = run.catch(() => undefined);
  try {
    await run;
  } finally {
    empty(s);
    s.busy.value = false;
  }
  if (!s.closed && !s.step.peek() && !s.distrust.peek()) s.passRef.current?.focus();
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
    const much = stretchable(got.ksf);
    if (much === "unreadable") return tell(s, "connect.signin.unreached");
    if (much) return another(s, t("connect.signin.ksf"));
    // from here the server's answer is judged: one outcome for a link, and no other way when it comes again
    if (s.link) {
      bar([s.node, s.ca], true);
      s.noOther.value = true;
    }
    const end = opaque.client.finishLogin({ clientLoginState: start.clientLoginState, loginResponse: got.ke2, password, keyStretching: keyStretching(got.ksf) });
    if (!end) return tell(s, "connect.signin.notOpened");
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

// TOLD are the refusals said as a message where the browser closed a held sheet all the same (Escape twice).
const TOLD: SignInCode[] = ["check_failed", "other_server", "save_failed"];

// failed tells a refusal of a call by its code alone; an unknown code reads as a server that did not answer. A sheet closed
// by then is told nothing and nothing of it acts on the one open.
async function failed(s: SignInState, e: unknown) {
  const err = e as Error & { code?: SignInCode };
  const code: SignInCode = err.code && err.code in FAILURES ? err.code : "unreached";
  const is = FAILURES[code];
  if (s.closed) {
    if (TOLD.includes(code)) say(t(is.key!, { address: hostOf(s.url), error: err.message }), { kind: "error" });
    return;
  }
  if (code === "check_failed") s.distrust.value = true;
  if (code === "listed") {
    // the app names the saved server in the refusal's params; a link names its node as well
    const id = (err as { params?: { id?: string } }).params?.id;
    await loadServers();
    if (s.closed) return;
    const known = (id ? serverById(id) : undefined) || (s.node ? conn.servers.find((x) => x.node === s.node) : undefined);
    if (known) {
      say(t("connect.knownNotChanged", { name: shownName(known), address: savedAt(known) }), { kind: "error" });
      close(s);
      return;
    }
  }
  if (code === "no_box_ca" && s.link) {
    say(t("connect.link.unshown"), { kind: "error" });
    close(s);
  } else if (code === "ca_other" && s.link) {
    say(t("connect.link.caOther", { address: hostOf(s.url) }), { kind: "error" });
    close(s);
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
  // the right password added this server, by a link or by its address: its bar is lifted, and a link's own
  bar([server.node, server.ca_fingerprint, ...(s.link ? [s.node, s.ca] : [])], false);
  const named = { name: server.name };
  s.added = { server, note: t("connect.added", named), open: true, session: !done.step && !done.failed };
  if (done.failed) s.added.note = t("connect.signin.failed");
  else if (done.step && done.step.second !== "totp") s.added.note = t("connect.signin.factor");
  else if (done.step && !s.closed) return second(s, done.step);
  close(s);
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
    close(s);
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
  conn.found = conn.found.filter((f) => !(server.node && f.node === server.node) && f.url !== s.url && f.url !== s.from);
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
  // a sheet asked or waiting, or a link that came meanwhile, is answered where it is: no page opens over it
  if (open && !sheets.active && !sheets.waiting.length && !conn.linkWaits) await openServer(server.id);
}

/** Cancel is the form's Cancel: none while the sheet is held, and the focus after a check that failed. */
function Cancel({ s }: { s: SignInState }) {
  const ref = useRef<HTMLButtonElement>(null);
  const held = s.held.value;
  const distrust = s.distrust.value;
  useLayoutEffect(() => {
    if (distrust && !held) ref.current?.focus();
  }, [distrust, held]);
  return <button ref={ref} type="button" id="signin-cancel" disabled={held} onClick={closeSignIn}>{t("action.cancel")}</button>;
}

/** SignInBody is the sheet's content: the form, then the second step where the server asks one; or the comparison. */
export function SignInBody({ s }: { s: SignInState }) {
  const wait = s.step.value;
  if (wait) {
    return <StepForm wait={wait} id="signin-code" submit={t("login.submit")} cancel={t("action.cancel")} onCancel={closeSignIn} />;
  }
  const why = s.compare.value;
  if (why !== null) return <Compare s={s} why={why} />;
  const busy = s.busy.value;
  const address = hostOf(s.url);
  return (
    <SignInForm hidden={false} busy={busy} off={false} said={s.said.value} reset={s.n} name={s.user} userRef={s.userRef} passRef={s.passRef}
      onSubmit={(user, password) => void submit(s, user, password)}
      lead={
        <>
          <Moved s={s} />
          <p id="signin-text">{t("connect.signin.above", { address })}</p>
        </>
      }
      cancel={<Cancel s={s} />}
      after={s.noOther.value || s.opened.value ? null : (
        <p class="signin-other">
          <button type="button" id="signin-other" disabled={busy} onClick={() => another(s, "")}>{t("connect.signin.other")}</button>
        </p>
      )}>
      {conn.can && can("keep") && <Switch id="signin-keep" name="keep" label={t("connect.signin.keep")} checked={s.keep.value} onChange={(on) => { s.keep.value = on; }} />}
    </SignInForm>
  );
}
