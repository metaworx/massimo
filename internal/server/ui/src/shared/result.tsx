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
import { type ComponentChildren, Fragment } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Outcome } from "./action";
import { useLang } from "./lang";

/** The automatic time: AUTO_MS, and AUTO_STEP_MS for every AUTO_CHARS characters of the text, at most AUTO_MAX_MS. */
const AUTO_MS = 10_000;
const AUTO_STEP_MS = 1_000;
const AUTO_CHARS = 12;
const AUTO_MAX_MS = 30_000;

/** msOf is how many milliseconds a line of text stays for timeout: -1 the automatic time, 0 no end, else timeout. */
function msOf(timeout: number, text: string): number {
  if (timeout !== -1) return timeout;
  return Math.min(AUTO_MAX_MS, AUTO_MS + AUTO_STEP_MS * Math.floor(text.length / AUTO_CHARS));
}

/** What is kept with an outcome: whether its line is closed, the time it has left, the lines that draw it and what caused it. */
interface Life {
  /** Its number, by which its text is drawn: the same words of a new outcome are new to a screen reader. */
  n: number;
  closed: Signal<boolean>;
  /** The time it has left, null before its line is drawn and where it has none. */
  left: number | null;
  /** When it was last counted (performance.now), and whether the time ran from then on. */
  at: number;
  running: boolean;
  timer: ReturnType<typeof setTimeout> | null;
  /** The lines on the page that draw it. */
  lines: Set<HTMLElement>;
  /** The lines of it that the pointer or the focus is on, while which the time stands. */
  holds: number;
  /** The control that caused it, undefined before its line is drawn. */
  from?: HTMLElement | null;
}

const lives = new WeakMap<Outcome, Life>();
/** How many outcomes have a line with a × or a time, each numbered. */
let numbered = 0;

function lifeOf(res: Outcome): Life {
  let l = lives.get(res);
  if (!l) lives.set(res, (l = { n: ++numbered, closed: signal(false), left: null, at: 0, running: false, timer: null, lines: new Set(), holds: 0 }));
  return l;
}

/** How often a line with a time looks whether it can be seen. */
const TICK_MS = 250;

/** seen is whether the line can be seen: not in a page, a card or a fold that is hidden. */
function seen(line: HTMLElement): boolean {
  // a browser without checkVisibility (an older Safari) is asked whether it draws it at all
  return line.checkVisibility?.() ?? line.getClientRects().length > 0;
}

/**
 * tick takes off what is left the time run since the last look, at most a
 * look's worth (a page the browser holds still is not seen), closes the line
 * at its end, and looks again: the time runs from now while a line of it can
 * be seen, the page's window shown, and none is held. Without a line on the
 * page it waits for one.
 */
function tick(l: Life): void {
  if (l.timer !== null) clearTimeout(l.timer);
  l.timer = null;
  if (l.left === null || l.closed.peek()) return;
  const now = performance.now();
  if (l.running) l.left -= Math.min(now - l.at, TICK_MS);
  l.at = now;
  if (l.left <= 0) {
    l.closed.value = true;
    return;
  }
  l.running = !l.holds && document.visibilityState !== "hidden" && [...l.lines].some(seen);
  if (l.lines.size) l.timer = setTimeout(() => tick(l), Math.ceil(Math.min(TICK_MS, l.left)));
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
  if (!el || el.matches("input[type=file], .result-x")) return;
  used = openerOf(el) || used;
}

document.addEventListener("click", note, true);
document.addEventListener("change", note, true);

/** lastUsed is the control the user last used, null for none. */
export function lastUsed(): HTMLElement | null {
  return used;
}

/** focusOn gives el the focus where it can take it: on the page, drawn and not off; it says whether it took it. */
function focusOn(el: HTMLElement | null | undefined): boolean {
  if (!el?.isConnected || !el.getClientRects().length) return false;
  el.focus();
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
 * cls is the line's class, id its element's (for a field it describes, or a
 * section's message line the page names), role the text's, which a screen
 * reader is told (status each, alert at once), and not of the × beside it;
 * with kept it stays in its place while there is none, empty, so that the
 * role stays in the accessibility tree; children stand beside the text.
 */
export function Result({ res, x, timeout = 0, cls, role, id, kept, children }: {
  res: Outcome | null | undefined;
  x?: boolean;
  timeout?: number;
  cls: string;
  role?: "status" | "alert";
  id?: string;
  kept?: boolean;
  children?: ComponentChildren;
}) {
  useLang(); // the ×'s name follows the page's language
  const ref = useRef<HTMLParagraphElement>(null);
  const [over, setOver] = useState(false);
  const [within, setWithin] = useState(false);
  const life = res && (x || timeout) ? lifeOf(res) : null;
  const shown = res && !life?.closed.value ? res : null;
  // the time and the cause from the first drawing on, the time counted while this line is on the page
  useLayoutEffect(() => {
    const line = ref.current;
    if (!res || !life || !line) return;
    if (life.from === undefined) life.from = res.from ?? used;
    if (life.left === null) life.left = msOf(timeout, res.text) || null;
    life.lines.add(line);
    tick(life);
    return () => {
      life.lines.delete(line);
      tick(life);
    };
  }, [res, life, timeout]);
  const held = over || within;
  useLayoutEffect(() => {
    if (!life || !held) return;
    life.holds++;
    tick(life);
    return () => {
      life.holds--;
      tick(life);
    };
  }, [life, held]);
  // a line hidden under the pointer, or with the focus in it, is told of neither leaving
  useLayoutEffect(() => {
    if (!shown && !kept) setOver(false);
    if (within && !ref.current?.contains(document.activeElement)) setWithin(false);
  });
  const close = () => {
    if (!life || !ref.current) return;
    giveBack(ref.current, life.from); // before the × is gone
    life.closed.value = true;
    tick(life); // takes its timer away
  };
  return (
    <p ref={ref} id={id} class={cls + (shown ? (shown.ok ? " ok" : " bad") : kept ? "" : " hidden") + (x && shown ? " result-closable" : "")}
      onPointerEnter={() => setOver(true)} onPointerLeave={() => setOver(false)} onFocusIn={() => setWithin(true)}
      onFocusOut={(ev) => {
        if (!ref.current?.contains(ev.relatedTarget as Node | null)) setWithin(false);
      }}>
      <span class="result-text" role={role}><Fragment key={life?.n}>{shown?.text}</Fragment></span>
      {children}
      {x && res && <button type="button" class="result-x" hidden={!shown} aria-label={t("action.close")} title={t("action.close")} onClick={close} />}
    </p>
  );
}
