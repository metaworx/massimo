// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/result.tsx
 *
 * Result, the one line that says how something went (AP UiCleanup v1.0,
 * D68-E): its text, each line in the colour of its own outcome where the
 * outcome has lines (lines.tsx), a × where asked, and a time after which it
 * goes, which runs only while the line can be seen (not while its page, card
 * or fold is hidden) and stands while the pointer or the focus is on it.
 * The time run
 * and "closed" are kept with the outcome object, so that a line drawn again,
 * or in another place, neither starts its time anew nor comes back, and a
 * new outcome with the same words is a new line: what has a × or a time is
 * one stored object, not one made in the drawing. × gives the focus back to
 * the control that caused the line where that is in the line's card, else to
 * the card's title. lastUsed is that control, the one the user last used.
 * resultIn is the same line in an element the plain scripts own (showResult
 * of components.js): the element stays, with its id and its classes, and the
 * text and the × are drawn in it.
 */

import { type Signal, signal } from "@preact/signals";
import { type ComponentChildren, Fragment, h, render, type RefObject } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import type { Outcome } from "./action";
import { Countdown, type HoldProps, useHold } from "./countdown";
import { tipAttrs } from "./icon";
import { useLang } from "./lang";
import { resultText } from "./lines";
import { msOf } from "./time";

/** What is kept with an outcome: whether its line is closed, the time it has left and what caused it. */
interface Life {
  /** Its number, by which its text is drawn: the same words of a new outcome are new to a screen reader. */
  n: number;
  closed: Signal<boolean>;
  /** Its time, from the first drawing on, run while one of its lines is seen and none held (countdown.ts). */
  clock: Countdown;
  /** The control that caused it, or the function that finds it, undefined before its line is drawn. */
  from?: HTMLElement | null | (() => HTMLElement | null);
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
const TITLES = ".section-fold, .room-name-btn, :is(h1, h2, h3):not(.visually-hidden), summary";

/**
 * giveBack gives the focus to from, the control that caused the line, where
 * it is in the line's own card, else to the card's title: what was used
 * elsewhere meanwhile takes neither the focus nor the scroll away.
 */
function giveBack(line: Element, from: HTMLElement | null | undefined): void {
  const card = line.closest(CARDS);
  if ((!card || card.contains(from ?? null)) && focusOn(from)) return;
  // a line in no card (the page's message line): from is gone or not shown, and the focus goes to the page's first heading
  // shown (a title that only a screen reader meets, as Rooms' own, is none), else to the page's main, never to the × that is about to go
  const title = card ? card.querySelector<HTMLElement>(TITLES) : (firstDrawn(document.querySelectorAll<HTMLElement>("main :is(h1, h2, h3):not(.visually-hidden)")) ?? document.querySelector<HTMLElement>("main"));
  if (!title) return;
  if (!title.matches(CONTROLS) && !title.hasAttribute("tabindex")) {
    title.tabIndex = -1;
    title.addEventListener("blur", () => title.removeAttribute("tabindex"), { once: true });
  }
  focusOn(title);
}

/** firstDrawn is the first of els that is drawn, or null. */
function firstDrawn(els: Iterable<HTMLElement>): HTMLElement | null {
  for (const el of els) if (el.getClientRects().length) return el;
  return null;
}

/**
 * useLife is what is shown of res: its life, where it has a × or a time, and
 * res itself while its line is not closed (shown), else null. x and timeout
 * are Result's.
 */
function useLife(res: Outcome | null | undefined, x: boolean | undefined, timeout: number) {
  useLang(); // the ×'s name follows the page's language
  const life = res && (x || timeout) ? lifeOf(res) : null;
  const shown = res && !life?.closed.value ? res : null;
  return { life, shown };
}

/**
 * useTime is what makes a result line a line, whatever element it is drawn
 * in (ref), after its element is as it is to be seen: its time from the
 * first drawing on, run while the line can be seen, and the hold of the
 * pointer and the focus (hold, the handlers of the line's element); close is
 * what its × does. kept is Result's.
 */
function useTime(res: Outcome | null | undefined, life: Life | null, shown: Outcome | null, timeout: number, ref: RefObject<HTMLElement | null>, kept?: boolean) {
  // the time and the cause from the first drawing on, the time counted while this line is on the page
  useLayoutEffect(() => {
    const line = ref.current;
    if (!res || !life || !line) return;
    if (life.from === undefined) life.from = res.from ?? used;
    const off = life.clock.watch(line);
    life.clock.start(msOf(timeout, res.text));
    return off;
  }, [res, life, timeout, ref]);
  const hold = useHold(life?.clock ?? null, ref, !!shown || !!kept);
  const close = () => {
    if (!life || !res || !ref.current) return;
    giveBack(ref.current, typeof life.from === "function" ? life.from() : life.from); // before the × is gone
    closeResult(res);
  };
  return { hold, close };
}

/**
 * Said is a line's text, the one a screen reader is told (role, status each,
 * alert at once, and not of the × beside it): the same words of a new
 * outcome (n) are put in anew.
 */
function Said({ n, role, text }: { n?: number; role?: "status" | "alert"; text?: ComponentChildren }) {
  return <span class="result-text" role={role}><Fragment key={n}>{text}</Fragment></span>;
}

/** Cross is a line's ×: "Close" to a screen reader, without a text of its own, so that the line's text stays its message. */
function Cross({ hidden, onClick }: { hidden: boolean; onClick: () => void }) {
  return <button type="button" class="result-x" hidden={hidden} aria-label={t("action.close")} {...tipAttrs(t("action.close"))} onClick={onClick} />;
}

/**
 * Result is the line that says how something went: res its text, green
 * where it went well, red where not, and where it has lines, each line by
 * its own outcome (resultText, lines.tsx); hidden while there is none or
 * once it is closed; with x a × closes it ("Close" to a screen reader, without a
 * text of its own, so that the line's text stays its message); timeout is
 * how long it stays, seen: 0 no end, -1 the automatic time, else
 * milliseconds.
 * cls is the line's class (none where the line had none), id its element's
 * (for a field it describes, or a section's message line the page names),
 * role the text's, which a screen reader is told (status each, alert at
 * once), and not of the × beside it;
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
  const ref = useRef<HTMLElement>(null);
  const { life, shown } = useLife(res, x, timeout);
  const { hold, close } = useTime(res, life, shown, timeout, ref, kept);
  const state = shown ? (plain ? "" : shown.ok ? "ok" : "bad") : kept ? "" : "hidden";
  const klass = [cls, state, x && shown ? "result-closable" : ""].filter(Boolean).join(" ");
  // h, not JSX: the tag is one of three, and a ref to an HTMLElement fits none of the three tags' own types
  return h(
    as ?? "p",
    { ref, id, class: klass || undefined, ...hold },
    <Said n={life?.n} role={role} text={resultText(shown)} />,
    children,
    x && res && <Cross hidden={!shown} onClick={close} />,
  );
}

/** The handlers of a hold, as listeners of a plain element's own events, taken off by what it returns. */
function listen(el: HTMLElement, hold: HoldProps): () => void {
  const on: [string, EventListener][] = [
    ["pointerenter", hold.onPointerEnter],
    ["pointermove", hold.onPointerMove],
    ["pointerleave", hold.onPointerLeave],
    ["focusin", hold.onFocusIn],
    ["focusout", hold.onFocusOut as unknown as EventListener],
  ];
  for (const [name, fn] of on) el.addEventListener(name, fn);
  return () => {
    for (const [name, fn] of on) el.removeEventListener(name, fn);
  };
}

/**
 * Within is the line of an element of the plain page: the element itself
 * is the line, as Result makes its own paragraph: its classes (hidden, ok,
 * bad, result-closable) are set on it, its hold listens on it, and the text
 * and the × are drawn in it. As Result does by the outcome's flags, a
 * success has a × and goes by itself, an error has a × and stays, a state
 * or a hint has neither. role is the text's, gone what is called once the
 * line is closed; with plain the line has no green or red of its own, as a
 * state's neutral line is (the element's own classes colour it).
 */
function Within({ el, res, gone, role, plain }: { el: HTMLElement; res: Outcome | null; gone?: () => void; role?: "status" | "alert"; plain?: boolean }) {
  const x = !!res && !res.state;
  const ref = useRef(el);
  const timeout = x && res?.ok ? -1 : 0;
  const { life, shown } = useLife(res, x, timeout);
  // the element as it is to be seen before its time starts: a time counts while the line is drawn
  useLayoutEffect(() => {
    el.classList.toggle("hidden", !shown);
    el.classList.toggle("ok", !plain && !!shown?.ok);
    el.classList.toggle("bad", !plain && !!shown && !shown.ok);
    el.classList.toggle("result-closable", x && !!shown);
  });
  const { hold, close } = useTime(res, life, shown, timeout, ref);
  useLayoutEffect(() => listen(el, hold));
  // a line closed, by its × or its time, is told to the script that said it
  useLayoutEffect(() => {
    if (res && !shown) gone?.();
  }, [res, shown, gone]);
  return (
    <>
      <Said n={life?.n} role={role} text={shown?.text} />
      {x && res && <Cross hidden={!shown} onClick={close} />}
    </>
  );
}

/** The role of each element a line was drawn in (resultIn), taken from the element at the first call. */
const roles = new WeakMap<HTMLElement, "status" | "alert" | undefined>();

/**
 * resultIn says res in el, an element of the page the plain scripts own, as
 * a Result does (showResult of components.js; MassimoParts.result), at once:
 * res null takes the line back. gone is called once the line is closed, by
 * its × or its time; with plain the line is neither ok nor bad, a neutral
 * state. The first call takes the element's own role for the text's, as
 * Result gives it to its text, and what the plain script wrote before the
 * parts were there.
 */
export function resultIn(el: HTMLElement, res: Outcome | null, gone?: () => void, plain?: boolean): void {
  if (!roles.has(el)) {
    roles.set(el, (el.getAttribute("role") as "status" | "alert" | null) ?? undefined);
    el.removeAttribute("role");
    el.replaceChildren();
  }
  render(<Within el={el} res={res} gone={gone} role={roles.get(el)} plain={plain} />, el);
}

/**
 * resultOut lets go of the line of el, an element that leaves the page (a
 * server's settings, closed): its tree is unmounted, so that the detached
 * element is kept by no language subscription and no time runs for it.
 */
export function resultOut(el: HTMLElement): void {
  render(null, el);
}
