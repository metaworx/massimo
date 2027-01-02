// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/connection.tsx
 *
 * A server's settings on the apps' connect page (AP AppPages v1.1,
 * Block 8): the row of tabs, Connection, Login and Info, and Connection's
 * form, drawn by the shared parts, TextField, Select, Switch, FormFooter
 * and Tabs, with a draft of each field against what the app keeps
 * (useDraft). The panel (settingspanel.tsx, AP AppPages v2.1, Block 27) draws the
 * head, these tabs and Connection (Connection), the Login section and Info as one
 * part, and gives the page's modules the handle of this form (handleOf, conn.form):
 * what the app keeps now (kept), whether the fields differ from it (differs),
 * what they hold (values), the line under them (say), the tab shown
 * (show), Login's dot (left) and taking the panel off (destroy). The page's modules reach the page's
 * elements by the classes and ids it always did: .server-tab[data-tab],
 * .server-section[data-section] with the class hidden and
 * .server-connection. Remove server is no part of the panel: the row's ⋯
 * asks it (AP AppPages v1.2, Block 12; src/connect/serverhead.tsx).
 */

import type { ComponentChildren } from "preact";
import { useRef, useState } from "preact/hooks";
import { type Signal, signal } from "@preact/signals";
import { ResultLine } from "../shared/badge";
import { FormFooter, Select, Switch, TextField, useDraft } from "../shared/field";
import { Sign } from "../shared/icon";
import { Tabs } from "../shared/tabs";

/** What the app keeps of a server, as Connection's fields show it. */
export interface Kept {
  name: string;
  lan: string;
  remote: string;
  start: boolean;
  ask: string;
  push: boolean;
}

/** What Connection's form is given (the panel's options, settingspanel.tsx, extend them). */
export interface ConnectionOptions {
  /** What the app keeps now. */
  kept: Kept;
  /** The values of "when the fingerprint is asked", in the order shown. */
  asks: string[];
  /** The app has push: the notifications' switch is drawn. */
  push: boolean;
  /** The number of this panel, which the ids of its tabs and sections carry. */
  n: number;
  /** The tab shown first: connection, login, info or server. */
  tab: string;
  /** A tab was picked: the page's modules show its section (show). */
  pick: (key: string) => void;
  /** Save was pressed with the values valid to send: it settles when the answer is in, Save turning until then. */
  save: () => Promise<void>;
}

/** The handle of one panel's form. */
export interface ConnectionHandle {
  /** The app keeps these now: a field not changed follows them, one changed keeps its change and says that they moved. */
  kept(k: Kept): void;
  /** The fields differ from what the app keeps now. */
  differs(): boolean;
  /** What the fields hold: the texts trimmed. */
  values(): Kept;
  /** The line under the fields: text, "" for none. */
  say(text: string, ok: boolean): void;
  /** Shows the tab of key. */
  show(key: string): void;
  /** Login's tab carries a dot while a key or a session is left. */
  left(on: boolean): void;
  /** Takes the panel off its host. */
  destroy(): void;
}

/** The ids of a panel's tab and of the section it controls. */
const tabId = (n: number, key: string) => `server-tab-${n}-${key}`;
const sectionId = (n: number, key: string) => `server-section-${n}-${key}`;

const trim = (v: string) => v.trim();

/** The notice of a field the app's own record moved under: the app changed it, not the server. */
const WORDS = { text: "connect.keptMeanwhile", take: "connect.takeKept" };
const onOff = (v: boolean) => t(v ? "kept.on" : "kept.off");

/** The signals the page's handle writes and Connection reads. */
export interface Core {
  o: ConnectionOptions;
  kept: Signal<Kept>;
  section: Signal<string>;
  dot: Signal<boolean>;
  said: Signal<{ text: string; ok: boolean } | null>;
  /** What the last drawing knew of the drafts, for the handle's reads between drawings. */
  now: { differs: boolean; values: Kept };
  /** Cancel: the drafts take what the app keeps. */
  reset: () => void;
}

/** Connection is the row of tabs and Connection's form, with what the panel puts above the form (the take-on, before). */
export function Connection({ c, before, server }: { c: Core; before?: ComponentChildren; server?: boolean }) {
  const o = c.o;
  const kept = c.kept.value;
  const name = useDraft(kept.name, trim);
  const lan = useDraft(kept.lan, trim);
  const remote = useDraft(kept.remote, trim);
  const start = useDraft(kept.start);
  const ask = useDraft(kept.ask);
  const push = useDraft(kept.push);
  const [busy, setBusy] = useState(false);
  const sending = useRef(false);
  const differs = name.changed || lan.changed || remote.changed || start.changed || ask.changed || (o.push && push.changed);
  c.now = {
    differs,
    values: { name: name.value.trim(), lan: lan.value.trim(), remote: remote.value.trim(), start: start.value, ask: ask.value, push: o.push ? push.value : kept.push },
  };
  c.reset = () => {
    for (const d of [name, lan, remote, start, ask, push]) d.take();
    c.said.value = null;
  };
  const id = (k: string) => `conn-${o.n}-${k}`;
  const shown = c.section.value;
  const submit = async () => {
    if (sending.current) return;
    sending.current = true;
    setBusy(true);
    try {
      await o.save();
    } finally {
      sending.current = false;
      setBusy(false);
    }
  };
  const tabs = [
    { key: "connection", label: t("connect.tab.connection"), mark: <span class="server-tab-mark">{differs && <Sign kind="disk" state="warn" cls="server-tab-unsaved" label={t("problem.unsaved")} />}</span> },
    {
      key: "login",
      label: t("connect.tab.login"),
      mark: (
        <span class={"server-tab-left" + (c.dot.value ? "" : " hidden")}>
          <span class="server-tab-dot" />
          <span class="visually-hidden">{t("connect.tab.leftMark")}</span>
        </span>
      ),
    },
    { key: "info", label: t("connect.tab.info") },
    ...(server ? [{ key: "server", label: t("connect.tab.server") }] : []),
  ].map((tb) => ({ ...tb, id: tabId(o.n, tb.key), controls: sectionId(o.n, tb.key) }));
  return (
    <>
      <Tabs cls="server-tabs-row" listCls="server-tabs" label={t("connect.sections")} tabs={tabs} current={shown} onPick={o.pick}
        tabCls="page-link server-tab" currentCls="current" labelCls="page-link-label" />
      <div id={sectionId(o.n, "connection")} class={"server-section" + (shown === "connection" ? "" : " hidden")} data-section="connection" role="tabpanel"
        aria-labelledby={tabId(o.n, "connection")}>
        {before}
        <form class="server-connection" onSubmit={(ev) => {
          ev.preventDefault();
          void submit();
        }}>
          <TextField label={t("connect.name")} id={id("name")} maxLength={64} draft={name} words={WORDS} />
          <TextField label={t("connect.lan")} id={id("lan")} hint={t("connect.lanHint")} inputMode="url" autocapitalize="none" draft={lan} words={WORDS} />
          <TextField label={t("connect.remote")} id={id("remote")} hint={t("connect.remoteHint")} inputMode="url" autocapitalize="none" draft={remote} words={WORDS} />
          <Switch name="start" label={t("connect.start")} draft={start} show={onOff} words={WORDS}>
            <p class="muted small field-hint">{t("connect.startHint")}</p>
          </Switch>
          {o.push && <Switch name="push" label={t("connect.push")} draft={push} show={onOff} words={WORDS} />}
          <Select label={t("connect.ask")} id={id("ask")} name="ask" wide hint={t("connect.askHint")} draft={ask} words={WORDS} show={(v) => t("connect.ask." + v)}
            options={o.asks.map((a): [string, string] => [a, t("connect.ask." + a)])} />
          <ResultLine res={c.said.value} cls="small cubes-msg server-msg" role="status" />
          <FormFooter submit={t("action.save")} busy={busy} off={!differs} cancel={c.reset} cancelOff={!differs} />
        </form>
      </div>
    </>
  );
}

/** newCore makes the signals of a panel's form, from its options. */
export function newCore(o: ConnectionOptions): Core {
  return {
    o,
    kept: signal(o.kept),
    section: signal(o.tab),
    dot: signal(false),
    said: signal(null),
    now: { differs: false, values: o.kept },
    reset: () => {},
  };
}

/** handleOf is the handle of a panel's form (conn.form); destroy takes the whole panel off, the form's tabs and section with it. */
export function handleOf(c: Core, destroy: () => void): ConnectionHandle {
  return {
    kept: (k) => {
      if (JSON.stringify(k) !== JSON.stringify(c.kept.peek())) c.kept.value = k;
    },
    differs: () => c.now.differs,
    values: () => c.now.values,
    say: (text, ok) => {
      c.said.value = text ? { text, ok } : null;
    },
    show: (key) => {
      c.section.value = key;
    },
    left: (on) => {
      c.dot.value = on;
    },
    destroy,
  };
}
