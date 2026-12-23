// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect.tsx
 *
 * The entry point of the apps' connect page's bundle (AP Dropdowns v1.2,
 * Block 6), which make ui bundles into ui/connect-parts.js and
 * connect.html loads before its own script: the floating box and its
 * confirmation, Info's facts in the shared list, and no region of the web
 * page. The plain script reaches them as window.MassimoParts.confirm and
 * window.MassimoParts.facts (docs/app.md, "A confirmation on the connect
 * page", and the Info bullet of a server's settings), and the boxes open as
 * MassimoParts.open (their count), closeTop and watch, which Back reads
 * (docs/app.md, "Back"), MassimoParts.takeOn, the form of the take-on of
 * another server, the shared TypedConfirm (AP AppPages v1.1, Block 7;
 * docs/app.md), the list's row of page links as MassimoParts.pageLinks
 * (Block 11), the server settings' tabs and Connection's form as
 * MassimoParts.connection (src/connection.tsx, Block 8), the password's
 * dialog as MassimoParts.askPassword(params, host), the host the page's own
 * (Block 5), the dialog's eye as MassimoParts.reveal(on) (Block 18), and
 * the list's ☰ as MassimoParts.menu (src/listmenu.tsx, Block 6), and a server's row, its head and ⋯, as MassimoParts.serverHead
 * (src/serverhead.tsx, Blocks 12 and 14), and the messages at the page's
 * foot as MassimoParts.toast (shared/toast.ts, AP UiCleanup, Block 4), and the
 * lines of the page's own elements, which showResult of components.js hands
 * to MassimoParts.result and lets go of with MassimoParts.resultOut
 * (shared/result.tsx, Block 5), and the frames and the line of a sheet
 * that others wait behind as MassimoParts.sheetWaiting (shared/sheetwait.tsx,
 * AP AppPages v2.2, Block 33), and the two dialogs of the server on the phone,
 * MassimoParts.phoneOwner and MassimoParts.phonePassword (src/connectphone.tsx,
 * AP MobileApp v2.0, Block 7). The page
 * holds what it draws with: the style sheet, the texts of i18n.js and the
 * marks' symbols, mark-warn and mark-x.
 */

import { signal } from "@preact/signals";
import { render } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Outcome } from "./shared/action";
import { ResultLine } from "./shared/badge";
import "./connection";
import "./listmenu";
import "./connectphone";
import "./serverhead";
import { Copy, CopyPair, copyHandlers } from "./shared/copy";
import { type Fact, KvList } from "./shared/kv";
import { live } from "./shared/live";
import { type PageLink, PageLinks } from "./shared/pagelinks";
import { reveal } from "./shared/password";
import { askPassword } from "./shared/passwordask";
import { closeTopPopup, openPopups, watchPopups } from "./shared/popup";
import { type Kind, Question, useAsk, useBusy } from "./shared/question";
import { parts, register } from "./shared/region";
import { resultIn, resultOut } from "./shared/result";
import { SheetWait } from "./shared/sheetwait";
import { toastParts } from "./shared/toast";
import { mountToasts } from "./shared/toasts";
import { mountTooltip } from "./shared/tooltip";
import { TypedConfirm } from "./shared/typedconfirm";

/** What MassimoParts.confirm asks. */
export interface Confirmation {
  /** The question. */
  text: string;
  /** The label of the button that goes on. */
  yes: string;
  /** The label of the other button, Cancel where not given: "Stay" for the unsaved settings' question. */
  no?: string;
  /** Gives the other button the focus as the box opens, in the place of the one that goes on. */
  focusNo?: boolean;
  /** "normal" where not given, "warning" or "error" (Kind of shared/question.tsx). */
  kind?: Kind;
  /** What the button that goes on does: it turns until the promise returned has settled, and the box then goes. */
  onYes: () => unknown;
  /** Told once the box has gone without it: Cancel, Escape, a click outside, another box. */
  onNo?: () => void;
}

/**
 * Asking is the question of one ask, from its first drawing until it is answered; gone then takes it off the page.
 * item is the item of from's menu that has the focus as it is asked, null for none.
 */
function Asking({ from, item, q, gone }: { from: HTMLElement; item: Element | null; q: Confirmation; gone: () => void }) {
  const [held] = useState(() => live({ asking: true }));
  const ask = useAsk<HTMLElement>(held);
  const went = useRef(false);
  ask.ref.current = from;
  ask.from.current = item; // the box may take the focus from there, as from its button
  const over = !ask.asking && !ask.sending.busy;
  // after useAsk's effect, which has given the focus back by then
  // biome-ignore lint/correctness/useExhaustiveDependencies: told once, as the question ends
  useLayoutEffect(() => {
    if (!over) return;
    if (!went.current) q.onNo?.();
    queueMicrotask(gone);
  }, [over]);
  if (!ask.asking) return null;
  return (
    <Question ask={ask} kind={q.kind} text={q.text} yes={q.yes} no={q.no} focusNo={q.focusNo} onYes={async () => {
      went.current = true;
      try {
        await q.onYes();
      } finally {
        ask.done();
      }
    }} />
  );
}

/** Each element's box, while it has one. */
const boxes = new WeakMap<Element, Element>();

/**
 * confirm asks whether to go on, in a floating box under from, an element
 * of the page that stays where it is: Cancel, and the button that goes on,
 * which gets the focus unless the user has gone elsewhere than from
 * meanwhile. An element whose question is open or whose answer is still
 * being sent is not asked again. A menu's question is asked from the menu's
 * button, its summary, as its items are hidden once one is chosen; the
 * focus may still be on the item.
 */
function confirm(from: HTMLElement, q: Confirmation): void {
  if (boxes.get(from)?.isConnected) return;
  const host = document.createElement("div");
  host.style.display = "contents"; // takes no place in a row of buttons, nor a gap
  const menu = from.closest("details.menu");
  const item = menu?.contains(document.activeElement) ? document.activeElement : null;
  // beside its element, so that a box asked in a modal dialog is in it; not in a menu, which hides what it holds once closed
  (menu || from).after(host);
  boxes.set(from, host);
  const gone = () => {
    render(null, host);
    host.remove();
    if (boxes.get(from) === host) boxes.delete(from);
  };
  render(<Asking from={from} item={item} q={q} gone={gone} />, host);
}

/** What MassimoParts.takeOn draws. */
export interface TakeOnProps {
  /** Numbers the form's ids: one page holds the take-on of more than one server. */
  n: number;
  /** The id of the server answering, which the user types to take it on. */
  node: string;
  /**
   * Takes the server on, called with the id typed once it is the id; where it fails the form says why under the
   * field, with the error's message. taken tells the form that the app has taken it, which empties the field and
   * the line, before the page reads the list again.
   */
  onTake: (node: string, taken: () => void) => Promise<void>;
}

/** TakeOn is the take-on's form: a TypedConfirm, with what the take-on keeps of its own, what is typed and what the app said. */
function TakeOn({ n, node, onTake }: TakeOnProps) {
  const [typed, setTyped] = useState("");
  const [said, setSaid] = useState<Outcome | null>(null);
  const send = useBusy();
  const matches = (v: string) => !!node && v.trim() === node;
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (send.busy || !matches(typed)) return;
    send.run(async () => {
      try {
        await onTake(node, () => {
          setTyped("");
          setSaid(null);
        });
      } catch (e) {
        setSaid({ text: t("connect.takeOn.failed", { error: (e as Error).message }), ok: false });
      }
    });
  };
  // no copyLabel: the copy is named after the id itself ("Copy …"), so that its name holds the text it shows
  return (
    <form class="keep-open server-take-on" noValidate onSubmit={submit}>
      <TypedConfirm name="server-take-on" ids={{ warning: `server-take-on-warning-${n}`, hint: `server-take-on-hint-${n}`, field: `server-take-on-field-${n}` }}
        warning={t("connect.takeOn.warning")} text={t("connect.takeOn.text")} shown={node}
        enter={t("connect.takeOn.enter")} differs={t("connect.takeOn.differs")} confirm={t("connect.takeOn.confirm")}
        value={typed} setValue={setTyped} matches={matches} busy={send.busy}
        msg={<ResultLine cls="small cubes-msg server-msg server-take-on-msg" role="alert" res={said} />} />
    </form>
  );
}

/**
 * takeOn draws the take-on's form in host, or, with null, takes it away; drawn again with another id it keeps what
 * is typed, as the page keeps the form while the same server answers.
 */
function takeOn(host: HTMLElement, p: TakeOnProps | null): void {
  render(p && <TakeOn {...p} />, host);
}

/** The list's pages, in the row's order (AP AppPages v1.1, Block 11): Servers, Add server and the app's Settings. */
const LIST_PAGES: PageLink[] = [
  { view: "servers", icon: "icon-servers", key: "connect.servers" },
  { view: "add", icon: "icon-plus", key: "connect.pageAdd" },
  { view: "app", icon: "icon-cog", key: "connect.pageApp" },
];

/** What the plain code holds of the row it mounted: show names the page shown, and whether the app has Settings. */
export interface PageLinksHandle {
  show: (current: string, settings: boolean) => void;
}

/**
 * mountPageLinks draws the list's row of page links into box, and returns
 * the handle that says which page is shown; a click on another page is
 * told to onPick with its view ("servers", "add" or "app").
 */
function mountPageLinks(box: HTMLElement, onPick: (view: string) => void): PageLinksHandle {
  const state = signal({ current: "", settings: false });
  const Row = () => {
    const { current, settings } = state.value;
    // the names are measured again at each show, the language being the page's own at its start and the plain code's to change
    return <PageLinks pages={settings ? LIST_PAGES : LIST_PAGES.filter((p) => p.view !== "app")} current={current} onPick={onPick} watch={[state.value]} label="connect.pages" />;
  };
  render(<Row />, box);
  return { show: (current, settings) => { state.value = { current, settings }; } };
}

/** A fingerprint a fact shows: it copies itself, its class (cls) on its own element, its copy named name. */
export interface FingerprintFact {
  cls: string;
  name: string;
}

/** What MassimoParts.facts draws, a fact each: the name, the value (a text, the fingerprint itself with fingerprint), whether it is monospaced, a class its value takes. */
export interface InfoFact {
  name: string;
  value: string;
  mono?: boolean;
  cls?: string;
  fingerprint?: FingerprintFact;
  /** A value that copies itself on a tap, its copy named after the value, so that the name holds the text shown. */
  copy?: { cls: string };
}

/**
 * Fingerprint is a certificate's fingerprint as the bare text a user
 * compares, its lines breaking after a colon only (a wbr after each), that
 * copies its colon form on a tap, Enter or Space, with its copy icon
 * beside it. Its own text is its accessible name, so it has no aria-label,
 * which would replace it; the name is its title and its icon's name.
 */
function Fingerprint({ fp, cls, name }: { fp: string } & FingerprintFact) {
  const groups = fp.split(":");
  return (
    <CopyPair get={() => fp} label={name}>
      <span class={"mono tls-fp copyable " + cls} role="button" tabIndex={0} title={name} {...copyHandlers(() => fp)}>
        {groups.map((part, i) => (i < groups.length - 1 ? [part + ":", <wbr key={i} />] : part))}
      </span>
    </CopyPair>
  );
}

/** facts draws Info's facts into the element host of the page (a list of KvList), again in place at each call. */
function facts(host: HTMLElement, rows: InfoFact[]): void {
  const list: Fact[] = rows.map((r) => [
    r.name,
    r.fingerprint ? <Fingerprint fp={r.value} cls={r.fingerprint.cls} name={r.fingerprint.name} />
      : r.copy ? <Copy text={r.value} cls={"mono " + r.copy.cls} icon /> : r.value,
    r.mono,
    r.cls,
  ]);
  render(<KvList facts={list} />, host);
}

/**
 * sheetWaiting draws what a sheet shows of the others that wait behind it into host: a frame for each, two at most,
 * and the line that says how many (text), none for 0; joined counts the asks that have waited, which the frames
 * pulse for (AP AppPages v2.2, Block 33).
 */
function sheetWaiting(host: HTMLElement, n: number, text: string, joined: number): void {
  render(<SheetWait n={n} text={text} joined={joined} />, host);
}

register("confirm", confirm);
register("sheetWaiting", sheetWaiting);
register("takeOn", takeOn);
register("facts", facts);
register("askPassword", askPassword);
// whether the password dialog offers its eye, which the page sets at each opening from the probe's answer (connect.js askPassword; AP AppPages v1.4, Block 18)
register("reveal", (on: boolean) => {
  if (reveal.peek() !== on) reveal.value = on;
});
register("pageLinks", mountPageLinks);
register("open", openPopups);
register("closeTop", closeTopPopup);
register("watch", watchPopups);
register("toast", toastParts);
register("result", resultIn);
register("resultOut", resultOut);
(window as unknown as { MassimoParts: typeof parts }).MassimoParts = parts;
mountToasts();
mountTooltip();
toastsReady(); // the calls made before the parts ran (components.js)
