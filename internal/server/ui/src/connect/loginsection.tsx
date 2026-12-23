// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/loginsection.tsx
 *
 * The Login section of a server's settings on the apps' connect page as a part (AP AppPages v2.1, Block 26; fillLogin and
 * showsKeys of login.ts drew it by hand): the session the app holds at the server with Sign out, the login by fingerprint
 * kept there with Forget login (or Store login where the app holds a session and keeps none), the clock note, each key and
 * each session of the phone's left valid there, and a line where there is none of these. It is drawn by the settings panel
 * (settingspanel.tsx, AP AppPages v2.1, Block 27) into the section's .server-facts, as the panel is built per server, at the
 * moments fillLogin was, fillFacts' (conn.drawn; drawn.ts), the data it reads untracked; D41 decides whether it follows the data.
 * As fillLogin drew the section anew where its key changed (session, login, key, Store login, down, keys and sessions left,
 * bind, clock), so does the part (Content, keyed so); otherwise the lines stay as drawn, the focus and the elements with them,
 * and only Show in My profile and Store login turn on and off in place, with their titles (showsKeys), as they did.
 * Its buttons call the logic as they did: signOut and turnOff (signout.ts), storeLogin and showInProfile (login.ts).
 * The logic turns a button while it runs on the element (whileBusy of components.js), which the part leaves as it is;
 * the part sets only whether it is off (setOff, which a busy button keeps turning) and its title.
 */

import { type Signal, signal } from "@preact/signals";
import type { VNode } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { plainHTTP } from "./addresses";
import { useDrawn } from "./drawn";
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
 * Act is a button of the section: its text, class and, where it has them, its accessible name; shown, where it has one, gives
 * whether it is off (setOff, which a button busy with its request keeps until it has answered) and its title, read from the
 * section's live signal (Live), so that a button follows it in place. Its click gives the element to run, which the logic
 * turns while it works.
 */
function Act({ cls, label, aria, busy, shown, run }: {
  cls: string;
  label: string;
  aria?: string;
  /** Whether the button starts busy, its action running as it is drawn. */
  busy?: () => boolean;
  shown?: () => { off: boolean; title: string | undefined };
  run: (el: HTMLElement) => void;
}) {
  const el = useRef<HTMLButtonElement>(null);
  const now = shown && shown();
  const off = now && now.off;
  // drawn anew while a sign-out runs, it is busy as the button tapped is (AP AppPages v2.2, Block 32, D44-A): read as the
  // button is made, the button kept from then on
  // biome-ignore lint/correctness/useExhaustiveDependencies: asked once, as the button is made
  useLayoutEffect(() => {
    if (busy && busy()) setBusy(el.current, true);
  }, []);
  useLayoutEffect(() => {
    if (off !== undefined) setOff(el.current, off);
  }, [off]);
  return <button type="button" ref={el} class={cls} aria-label={aria} title={now && now.title} onClick={() => run(el.current!)}>{label}</button>;
}

/** Live is what showsKeys of the hand-drawn section turned in place at each drawing: Show in My profile and Store login, on or off, and their titles. */
interface Live {
  answers: boolean;
  why: string;
  storeTitle: string;
  storeOff: boolean;
}

/**
 * LoginSection is the section's content. Where the server answers, Show in My profile is on; else off with its title
 * saying why, as the page it opens is the server's (AP MobileApp, F33); Store login so, which is also off where the phone
 * has no strong biometric enrolled (conn.can) and at an address of plain HTTP, the home network's included, where the app
 * makes and sends no key (D36-A, D27-A), its title saying what it does where it is on.
 */
export function LoginSection({ o }: { o: LoginOptions }) {
  // drawn at the moments the hand-drawn section was, fillFacts' (conn.drawn), and at no write of the data it reads (drawn.ts)
  const w = useDrawn(() => work(o), o);
  // as the hand-drawn section was kept where its server left the list (fillLogin was not called for it)
  const kept = useRef<{ key: string; view: VNode; dot: boolean } | null>(null);
  const live = useRef<Signal<Live> | null>(null);
  if (w.v) {
    // the lines are made once for their key, as fillLogin's box was; the buttons Show in My profile and Store login follow
    // the data in place (showsKeys), the rest of the lines stay as they were drawn, a language changed since included
    if (!live.current) live.current = signal(w.v.live);
    else if (JSON.stringify(live.current.peek()) !== JSON.stringify(w.v.live)) live.current.value = w.v.live;
    if (!kept.current || kept.current.key !== w.key) kept.current = { key: w.key, view: <Content key={w.key} o={o} s={w.s!} v={w.v} live={live.current} />, dot: w.dot };
    else kept.current.dot = w.dot;
  }
  // the dot is the tab's, which the Connection handle draws
  const dot = kept.current ? kept.current.dot : false;
  useLayoutEffect(() => o.left(dot), [dot, o]);
  return kept.current ? kept.current.view : null;
}

/** What LoginSection draws from the data as it stands now: the dot and the lines, absent where the server is. */
function work(o: LoginOptions): { dot: boolean; key: string; s: Server | null; v: Lines | null } {
  const s = serverById(o.id);
  const p = (s && conn.probes[s.id]) || {};
  // a refused key left has no line (AP MobileApp, D142-A): the app cannot tell whether it lives
  const left = keysLeft(s).filter((k) => k.refused !== true);
  const unended = sessionsLeft(s);
  const dot = !!left.length || !!unended.length;
  if (!s) return { dot, key: "", s: null, v: null };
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
  const live = { answers, why, storeTitle, storeOff: !conn.can || !answers || plain };
  return { dot, key, s, v: { down, clock, bind, id, stores, none, left, unended, live } };
}

/** What LoginSection works out for Content: the lines to draw, and the state that turns the buttons on and off in place. */
interface Lines {
  down: boolean;
  clock: number;
  bind: string;
  id: number;
  stores: boolean;
  none: boolean;
  left: LeftKey[];
  unended: LeftSession[];
  live: Live;
}

/** Content is the section's lines, a view kept for its key (LoginSection): only the buttons of Act follow what the data holds now (live), in place. */
function Content({ o, s, v, live }: { o: LoginOptions; s: Server; v: Lines; live: Signal<Live> }) {
  const { down, clock, bind, id, stores, none, left, unended } = v;
  return (
    <>
      {!!s.session && (
        <p class="server-fact server-session">
          {down ? t("connect.sessionDown", { name: s.session }) : t("connect.sessionLine", { name: s.session })}{" "}
          <Act cls="server-sign-out" label={t("connect.signOut")} busy={() => conn.signingOut.has(s.id) || conn.signingOutAll} run={(el) => void signOut(s.id, el, o.msg())} />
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
          <Act cls="server-store-login" label={t("connect.storeLogin")} shown={() => ({ off: live.value.storeOff, title: live.value.storeTitle })}
            run={(el) => void storeLogin(s.id, el, o.msg())} />
        </p>
      )}
      {left.map((k) => (
        <p class="server-fact server-key-left" key={`key:${k.user}:${k.id}`}>
          {k.pending === true ? t("connect.keyPending", { id: k.id, name: k.user }) : t("connect.keyLeft", { id: k.id, name: k.user })}{" "}
          <Act cls="server-key-show" label={t("connect.keyLeftShow")} aria={t("connect.keyLeftShowLabel", { id: k.id })} shown={() => ({ off: !live.value.answers, title: live.value.why || undefined })}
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
