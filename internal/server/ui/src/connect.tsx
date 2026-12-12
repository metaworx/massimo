// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect.tsx
 *
 * The entry point of the apps' connect page's bundle (AP Dropdowns v1.2,
 * Block 6), which make ui bundles into ui/connect-parts.js and
 * connect.html loads before its own script: the floating box and its
 * confirmation, and no region of the web page. The plain script reaches it
 * as window.MassimoParts.confirm (docs/app.md, "A confirmation on the
 * connect page"), and the boxes open as MassimoParts.open (their count),
 * closeTop and watch, which Back reads (docs/app.md, "Back"), and the list's
 * row of page links as MassimoParts.pageLinks (Block 11). The page
 * holds what it draws with: the style sheet, the texts of i18n.js and the
 * marks' symbols, mark-warn and mark-x.
 */

import { signal } from "@preact/signals";
import { render } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { live } from "./shared/live";
import { type PageLink, PageLinks } from "./shared/pagelinks";
import { closeTopPopup, openPopups, watchPopups } from "./shared/popup";
import { type Kind, Question, useAsk } from "./shared/question";
import { parts, register } from "./shared/region";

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
  const sending = useRef(false);
  sending.current = ask.sending.busy;
  ask.ref.current = from;
  ask.from.current = item; // the box may take the focus from there, as from its button
  const over = !ask.asking && !ask.sending.busy;
  // A menu's question goes as the menu opens again, as where the menu is a floating box too: the connect page's ☰ is
  // not one, and popup.ts keeps a box whose button is in the menu that opens.
  // biome-ignore lint/correctness/useExhaustiveDependencies: listens from the first drawing on; done writes through held and refs
  useLayoutEffect(() => {
    const menu = from.closest<HTMLDetailsElement>("details.menu");
    const opened = () => {
      if (menu?.open && !sending.current) ask.done(false);
    };
    menu?.addEventListener("toggle", opened);
    return () => menu?.removeEventListener("toggle", opened);
  }, []);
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

register("confirm", confirm);
register("pageLinks", mountPageLinks);
register("open", openPopups);
register("closeTop", closeTopPopup);
register("watch", watchPopups);
(window as unknown as { MassimoParts: typeof parts }).MassimoParts = parts;
