// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/loginsection.tsx
 *
 * The Login section of a server's settings on the apps' connect page as a part (AP AppPages v2.1, Block 26; fillLogin and
 * showsKeys of login.ts drew it by hand): the session the app holds at the server with Sign out, the login by fingerprint
 * kept there with Forget login (or Store login where the app holds a session and keeps none), the clock note, each key and
 * each session of the phone's left valid there, and a line where there is none of these. It is drawn from conn's signals
 * (servers, probes, can), so that it follows them without a call from renderServers; what else it reads is plain: conn.bridge
 * (can("keep")) and the language (t()), fixed after init or changed with a reload, and is mounted by the panel into the
 * section's .server-facts (mountLogin), by element, as the panel is built per server. As fillLogin drew the section anew
 * where its key changed (session, login, key, Store login, down, keys and sessions left, bind, clock), so does the part (Content,
 * keyed so); otherwise it follows the data in place, the focus and the elements staying.
 * Its buttons call the logic as they did: signOut and turnOff (signout.ts), storeLogin and showInProfile (login.ts).
 * The logic turns a button while it runs on the element (whileBusy of components.js), which the part leaves as it is;
 * the part sets only whether it is off (setOff, which a busy button keeps turning) and its title.
 */

import { render } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { plainHTTP } from "./addresses";
import { shownDown } from "./list";
import { keysLeft, MAX_KEY_ID, sessionsLeft, showInProfile, storeLogin } from "./login";
import { signOut, turnOff } from "./signout";
import { can, conn, serverById } from "./state";
import type { LeftKey, LeftSession, Server } from "./types";

/** What the panel gives the part: the server, the section's message line, and Login's tab's dot. */
export interface LoginOptions {
  /** The id of the server the panel is of. */
  id: string;
  /** The section's message line (.server-msg), where a failure of an action is said, null where there is none. */
  msg: () => HTMLElement | null;
  /** Login's tab carries a dot while a key or a session is left (the Connection handle's left). */
  left: (on: boolean) => void;
}

/**
 * storesLogin reports whether a server's settings offer Store login (AP MobileApp, Block 19): the app holds a session
 * there and keeps no login, and its bridge has keep (contract version 7); where the phone has no strong biometric enrolled
 * (about's can) it is shown, off, its title saying so.
 */
function storesLogin(s: Server): boolean {
  return can("keep") && !!s.session && !s.login;
}

/**
 * Act is a button of the section: its text, class and, where it has them, its accessible name and title; off turns it off
 * (setOff, which a button busy with its request keeps until it has answered). Its click gives the element to run, which the
 * logic turns while it works.
 */
function Act({ cls, label, aria, title, off, run }: {
  cls: string;
  label: string;
  aria?: string;
  title?: string;
  off?: boolean;
  run: (el: HTMLElement) => void;
}) {
  const el = useRef<HTMLButtonElement>(null);
  useLayoutEffect(() => {
    if (off !== undefined) setOff(el.current, off);
  }, [off]);
  return <button type="button" ref={el} class={cls} aria-label={aria} title={title} onClick={() => run(el.current!)}>{label}</button>;
}

/**
 * LoginSection is the section's content. Where the server answers, Show in My profile is on; else off with its title
 * saying why, as the page it opens is the server's (AP MobileApp, F33); Store login so, which is also off where the phone
 * has no strong biometric enrolled (conn.can) and at an address of plain HTTP, the home network's included, where the app
 * makes and sends no key (D36-A, D27-A), its title saying what it does where it is on.
 */
function LoginSection({ o }: { o: LoginOptions }) {
  const s = serverById(o.id);
  const p = (s && conn.probes[s.id]) || {};
  // a refused key left has no line (AP MobileApp, D142-A): the app cannot tell whether it lives
  const left = keysLeft(s).filter((k) => k.refused !== true);
  const unended = sessionsLeft(s);
  const dot = !!left.length || !!unended.length;
  // the dot is the tab's, which the Connection handle draws
  useLayoutEffect(() => o.left(dot), [dot, o]);
  if (!s) return null;
  const down = shownDown(p);
  const answers = p.state === "lan" || p.state === "remote";
  const why = answers ? "" : t("connect.keyLeftShowOff");
  // bound: where the kept login is bound to the phone, kept before binding at a server that can bind it, or at one that cannot
  // (AP MobileApp v1.7, Block 22); known of the latter two only while the server answers
  const clock = Number.isInteger(s.clock_off) && s.clock_off !== 0 ? s.clock_off! : 0;
  const bind = !s.login ? "" : s.login_bound === true ? "bound" : answers ? (p.bind === true ? "unbound" : "old") : "";
  // the kept key's id whenever the app knows it (login_key, contract version 5; AP MobileApp, D66-A)
  const id = Number.isInteger(s.login_key) && s.login_key! > 0 && s.login_key! <= MAX_KEY_ID ? s.login_key! : 0;
  const stores = storesLogin(s);
  // p.send where the probe gave one: another server's answer taken on has none
  const plain = answers && plainHTTP(p.send || p.url);
  let storeTitle = t("connect.storeLoginTitle");
  if (!conn.can) storeTitle = t("connect.storeLoginNoBiometric");
  else if (!answers) storeTitle = why;
  else if (plain) storeTitle = t("login.fingerprintPlain");
  const none = !s.session && !s.login && !clock && !stores && !left.length && !unended.length;
  // as the hand-drawn section was drawn anew as its key changed (fillLogin's box.dataset.key; D41 decides whether it stays):
  // the elements, a button's busy turn, the focus and a question box inserted into a line go with it, kept while it stands
  const key = JSON.stringify([s.session || "", s.login || "", s.login_key || 0, stores, down, left, unended, bind, clock]);
  const v = { down, answers, why, clock, bind, id, stores, plain, storeTitle, none, left, unended };
  return <Content key={key} o={o} s={s} v={v} />;
}

/** What LoginSection works out for Content: the lines to draw, and the state that turns the buttons on and off in place. */
interface Lines {
  down: boolean;
  answers: boolean;
  why: string;
  clock: number;
  bind: string;
  id: number;
  stores: boolean;
  plain: boolean;
  storeTitle: string;
  none: boolean;
  left: LeftKey[];
  unended: LeftSession[];
}

/** Content is the section's lines, remounted by its key (LoginSection), updated in place otherwise. */
function Content({ o, s, v }: { o: LoginOptions; s: Server; v: Lines }) {
  const { down, answers, why, clock, bind, id, stores, plain, storeTitle, none, left, unended } = v;
  return (
    <>
      {!!s.session && (
        <p class="server-fact server-session">
          {down ? t("connect.sessionDown", { name: s.session }) : t("connect.sessionLine", { name: s.session })}{" "}
          <Act cls="server-sign-out" label={t("connect.signOut")} run={(el) => void signOut(s.id, el, o.msg())} />
        </p>
      )}
      {!!s.login && (
        <p class="server-login-kept">
          {id ? t("connect.loginKeptKey", { name: s.login, id }) : t("connect.loginKept", { name: s.login })}{" "}
          <Act cls="server-login-off" label={t("connect.loginOff")} run={(el) => turnOff(s.id, el, o.msg())} />
        </p>
      )}
      {bind === "bound" && <p class="server-fact server-login-bound">{t("connect.loginBound")}</p>}
      {bind === "unbound" && <p class="muted server-fact server-login-unbound">{t("connect.loginUnbound")}</p>}
      {bind === "old" && <p class="muted server-fact server-login-bind-old">{t("connect.bindOld")}</p>}
      {/* the phone's time for the server found off by the server (a 401 clock_off the app could not correct): said with its sign */}
      {clock !== 0 && (
        <p class="server-fact server-clock-off">
          {t("connect.clockOff", { offset: Math.abs(clock), how: t(clock > 0 ? "connect.clockAhead" : "connect.clockBehind") })}
        </p>
      )}
      {stores && (
        <p class="server-fact server-store">
          <Act cls="server-store-login" label={t("connect.storeLogin")} title={storeTitle} off={!conn.can || !answers || plain}
            run={(el) => void storeLogin(s.id, el, o.msg())} />
        </p>
      )}
      {left.map((k) => (
        <p class="server-fact server-key-left" key={`key:${k.user}:${k.id}`}>
          {k.pending === true ? t("connect.keyPending", { id: k.id, name: k.user }) : t("connect.keyLeft", { id: k.id, name: k.user })}{" "}
          <Act cls="server-key-show" label={t("connect.keyLeftShow")} aria={t("connect.keyLeftShowLabel", { id: k.id })} title={why || undefined} off={!answers}
            run={(el) => void showInProfile(s.id, k.id, el)} />
        </p>
      ))}
      {unended.map((x) => (
        <p class="server-fact server-session-left" key={`session:${x.user}:${x.id}`}>
          {x.pending === true ? t("connect.sessionPending", { id: x.id, name: x.user }) : t("connect.sessionLeft", { id: x.id, name: x.user })}
        </p>
      ))}
      {none && <p class="muted server-fact server-login-none">{t("connect.loginNone")}</p>}
    </>
  );
}

/** mountLogin draws the section into a panel's .server-facts, drawn from then on by conn's signals. */
export function mountLogin(facts: HTMLElement, o: LoginOptions) {
  render(<LoginSection o={o} />, facts);
}

/** unmountLogin takes the section off the panel's .server-facts, which runs no more when the panel goes. */
export function unmountLogin(facts: HTMLElement) {
  render(null, facts);
}
