// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/result.tsx
 *
 * Result, the one line that says how something went (AP UiCleanup v1.0,
 * D68-E): its text, a × where asked, and a time after which it goes, which
 * runs only while the line can be seen (not while its page, card or fold is
 * hidden) and stands while the pointer or the focus is on it. The time run
 * and "closed" are kept with the outcome object, so that a line drawn again,
 * or in another place, neither starts its time anew nor comes back, and a
 * new outcome with the same words is a new line: what has a × or a time is
 * one stored object, not one made in the drawing. × gives the focus back to
 * the control that caused the line where that is in the line's card, else to
 * the card's title. lastUsed is that control, the one the user last used.
 */

import { type Signal, signal } from "@preact/signals";
import { type ComponentChildren, Fragment, h } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import type { Outcome } from "./action";
import { Countdown, useHold } from "./countdown";
import { tipAttrs } from "./icon";
import { useLang } from "./lang";
import { msOf } from "./time";

/** What is kept with an outcome: whether its line is closed, the time it has left and what caused it. */
interface Life {
  /** Its number, by which its text is drawn: the same words of a new outcome are new to a screen reader. */
  n: number;
  closed: Signal<boolean>;
  /** Its time, from the first drawing on, run while one of its lines is seen and none held (countdown.ts). */
  clock: Countdown;
  /** The control that caused it, undefined before its line is drawn. */
  from?: HTMLElement | null;
}

const lives = new WeakMap<Outcome, Life>();
/** How many outcomes have a line with a × or a time, each numbered. */
let numbered = 0;

function lifeOf(res: Outcome): Life {
  let l = lives.get(res);
  if (!l) {
    const closed = signal(false);
    lives.set(res, (l = { n: ++numbered, closed, clock: new Countdown(() => { closed.value = true; }) }));
  }
  return l;
}

/**
 * closedOf is whether the line of res is closed, as a signal: set by its ×
 * or its time, and by what closes it from elsewhere (closeResult), so that a
 * message of the same outcome at the page's foot and the line close as one.
 */
export function closedOf(res: Outcome): Signal<boolean> {
  return lifeOf(res).closed;
}

/** closeResult closes the line of res, as its × does, without giving the focus anywhere. */
export function closeResult(res: Outcome): void {
  const life = lifeOf(res);
  life.clock.stop();
  life.closed.value = true;
}

/** The controls a user uses. */
const CONTROLS = "button, input, select, textarea, summary, a[href]";

/**
 * openerOf is what was used where el was: el, but for a control that goes
 * with its box, a menu's item or one of a floating box, what opened the box,
 * or nothing where that is not known.
 */
function openerOf(el: HTMLElement): HTMLElement | null {
  const menu = el.closest(".menu-items");
  if (menu) return menu.parentElement?.querySelector<HTMLElement>(":scope > summary") ?? null;
  const box = el.closest<HTMLElement>("[role=dialog][id]");
  if (box) return document.querySelector<HTMLElement>('[aria-controls="' + box.id + '"]');
  return el.closest(".float") ? null : el;
}

let used: HTMLElement | null = null;

/** note takes a control the user clicked or changed, by hand or by key, and not one the page clicks itself, nor a line's ×. */
function note(ev: Event): void {
  const el = ev.isTrusted ? (ev.target as Element).closest?.<HTMLElement>(CONTROLS) : null;
  // a file's input is clicked by its button
  // nor a control of a message at the page's foot: it is no cause of what a part says
  if (!el || el.matches("input[type=file], .result-x") || el.closest(".toasts")) return;
  used = openerOf(el) || used;
}

document.addEventListener("click", note, true);
document.addEventListener("change", note, true);

/** lastUsed is the control the user last used, null for none. */
export function lastUsed(): HTMLElement | null {
  return used;
}

/** focusOn gives el the focus where it can take it: on the page, drawn and not off; it says whether it took it. opts as focus()'s. */
export function focusOn(el: HTMLElement | null | undefined, opts?: FocusOptions): boolean {
  if (!el?.isConnected || !el.getClientRects().length) return false;
  el.focus(opts);
  return document.activeElement === el;
}

/** A line's card, and the card's title. */
const CARDS = "dialog, .section-card, .tile, .server-panel, .cube-panel, .settings-page";
const TITLES = ".section-fold, .room-name-btn, h1, h2, h3, summary";

/**
 * giveBack gives the focus to from, the control that caused the line, where
 * it is in the line's own card, else to the card's title: what was used
 * elsewhere meanwhile takes neither the focus nor the scroll away.
 */
function giveBack(line: Element, from: HTMLElement | null | undefined): void {
  const card = line.closest(CARDS);
  if ((!card || card.contains(from ?? null)) && focusOn(from)) return;
  const title = card?.querySelector<HTMLElement>(TITLES);
  if (!title) return;
  if (!title.matches(CONTROLS) && !title.hasAttribute("tabindex")) {
    title.tabIndex = -1;
    title.addEventListener("blur", () => title.removeAttribute("tabindex"), { once: true });
  }
  focusOn(title);
}

/**
 * Result is the line that says how something went: res its text, green
 * where it went well, red where not, hidden while there is none or once it
 * is closed; with x a × closes it ("Close" to a screen reader, without a
 * text of its own, so that the line's text stays its message); timeout is
 * how long it stays, seen: 0 no end, -1 the automatic time, else
 * milliseconds.
 * cls is the line's class (none where the line had none), id its element's (for a field it describes, or a
 * section's message line the page names), role the text's, which a screen
 * reader is told (status each, alert at once), and not of the × beside it;
 * with kept it stays in its place while there is none, empty, so that the
 * role stays in the accessibility tree; children stand beside the text.
 * plain draws a line that is neither green nor red (a fact or a hint, not an
 * outcome: no ok and no bad in its class); as is the line's element where it
 * is not a paragraph: a list's item (li) or a line of text's span.
 */
export function Result({ res, x, timeout = 0, cls, role, id, kept, plain, as, children }: {
  res: Outcome | null | undefined;
  x?: boolean;
  timeout?: number;
  cls?: string;
  role?: "status" | "alert";
  id?: string;
  kept?: boolean;
  plain?: boolean;
  as?: "p" | "li" | "span";
  children?: ComponentChildren;
}) {
  useLang(); // the ×'s name follows the page's language
  const ref = useRef<HTMLElement>(null);
  const life = res && (x || timeout) ? lifeOf(res) : null;
  const shown = res && !life?.closed.value ? res : null;
  // the time and the cause from the first drawing on, the time counted while this line is on the page
  useLayoutEffect(() => {
    const line = ref.current;
    if (!res || !life || !line) return;
    if (life.from === undefined) life.from = res.from ?? used;
    const off = life.clock.watch(line);
    life.clock.start(msOf(timeout, res.text));
    return off;
  }, [res, life, timeout]);
  const hold = useHold(life?.clock ?? null, ref, !!shown || !!kept);
  const state = shown ? (plain ? "" : shown.ok ? "ok" : "bad") : kept ? "" : "hidden";
  const klass = [cls, state, x && shown ? "result-closable" : ""].filter(Boolean).join(" ");
  const close = () => {
    if (!life || !res || !ref.current) return;
    giveBack(ref.current, life.from); // before the × is gone
    closeResult(res);
  };
  // h, not JSX: the tag is one of three, and a ref to an HTMLElement fits none of the three tags' own types
  return h(
    as ?? "p",
    { ref, id, class: klass || undefined, ...hold },
    <span class="result-text" role={role}><Fragment key={life?.n}>{shown?.text}</Fragment></span>,
    children,
    x && res && <button type="button" class="result-x" hidden={!shown} aria-label={t("action.close")} {...tipAttrs(t("action.close"))} onClick={close} />,
  );
}
