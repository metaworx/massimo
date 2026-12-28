// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastgesture.ts
 *
 * What a hand or a key does to the column of messages at the page's foot,
 * beyond holding it (toastinput.ts) (AP UiCleanup, D95-A, D81-A, D104-A,
 * D105-C, Block 11): a tap or a click on a card, a gap, a frame, the bar or the
 * layer behind them opens the pile, and in the open pile closes it; a hold, a
 * drag, a swipe, a selection, the second click of a double click, and a press
 * on a button or a link do none of that. A swipe to the right, by a finger or
 * a pen, takes a card with it past SWIPE_COMMIT_FRACTION of its width. The
 * keyboard: Tab or Shift+Tab that reaches a card opens the pile, Tab past its
 * ends closes it, Escape closes it and gives the focus back, and Up, Down, Page
 * Up, Page Down, Home and End move through it. mountGestures is called once
 * by the column (toasts.tsx), swipeable by each card (toastcard.tsx).
 */

import { effect } from "@preact/signals";
import { clearOpen } from "./toastclear";
import { helpOpen } from "./toasthelp";
import { AFTER_MS, DOUBLE_MS, FRACTIONS, PRESS_MS, SLOP, SWIPE_FADE_TO } from "./toastconst";
import { byTab, drawing, enteredFrom, inColumn } from "./toastinput";
import { page, release, ghosted, setView, showCard, theView, toEnd, wheel } from "./toastscroll";
import {
  type ToastEntry, closePile, frontOf, messages, openPile, ownerOf, pileOpen, removeMessage, selected, shownCards, sinceClose,
} from "./toaststore";

/** A press on the column, under way or just ended: where, when, whether it moved, was held or only drops a selection. */
interface Press {
  id: number;
  type: string;
  x: number;
  y: number;
  at: number;
  moved: boolean;
  long: boolean;
  clears: boolean;
}

let press: Press | null = null;
/** The tap that last opened or closed the pile: its second click, in a quick double one, does nothing. */
let toggled = -1e9;

/** again says whether a click or a press is the second of a double one whose first opened or closed the pile: what it would hit has only just appeared there. */
function again(e: MouseEvent): boolean {
  return performance.now() - toggled < DOUBLE_MS && e.detail > 1;
}

/** cellOf is the cell of the column an element is in. */
const cellOf = (el: Element | null): HTMLElement | null => el?.closest<HTMLElement>(".toast-cell") ?? null;

/** besides are the cards on the two sides of the gap of the closed column at the height y, the nearer first; where there is one only, that one. The pile's frames count as its front card. */
function besides(y: number): ToastEntry[] {
  const blocks = shownCards().flatMap((e) => {
    const cell = cellOf(e.el);
    if (!cell || !e.spot || e.spot.place === "behind") return [];
    const r = cell.getBoundingClientRect();
    return [{ e, top: r.top - e.spot.reach, bottom: r.bottom }];
  });
  const above = blocks.filter((b) => b.bottom <= y).sort((a, b) => b.bottom - a.bottom)[0];
  const under = blocks.filter((b) => b.top >= y).sort((a, b) => a.top - b.top)[0];
  const far = (b: { top: number; bottom: number }) => Math.max(b.top - y, y - b.bottom);
  return [above, under].filter((b) => !!b).sort((a, b) => far(a) - far(b)).map((b) => b.e);
}

/** focusCard gives a card of the open pile the focus, without a scroll: the keyboard goes on from it. */
export function focusCard(card: ToastEntry | null | undefined): void {
  if (!card?.el) return;
  card.el.tabIndex = -1;
  card.el.focus({ preventScroll: true });
}

/** leave closes the pile at the keyboard's word and gives the focus back to where it was before it came into the column (Escape). */
function leave(): void {
  closePile();
  const back = enteredFrom();
  if (back) back.focus({ preventScroll: true });
  else (document.activeElement as HTMLElement | null)?.blur();
}

/**
 * tapped is what a tap did: the pile opens by the card tapped (a frame or the
 * bar counts as the front card, a gap as the cards on its two sides), which keeps
 * its place and flashes, and has the focus; in the open pile it closes. Nothing
 * where the press was a hold, a drag, a selection or on a button or a link.
 */
function tapped(e: MouseEvent): void {
  if (e.detail === 0) return; // by the keyboard: the toggle is there for that
  const p = press;
  press = null;
  const target = e.target as Element;
  if (!p || p.moved || p.long || target.closest("button, a, input, select, textarea, label, .float")) return;
  if (clearOpen.peek() || helpOpen.peek()) return; // a press outside the box that Clear all asks with, or the help's, only takes it back (popup.ts)
  if (p.clears) {
    // a press that only drops a selection, also one on the selected text
    getSelection()?.removeAllRanges();
    return;
  }
  const text = target.closest<HTMLElement>(".toast-message.cut");
  if (text && e.clientX >= text.getBoundingClientRect().left + text.clientWidth) return; // the scroll bar of a shrunk text is the bar's
  const here = ownerOf(cellOf(target));
  if (here && selected(here)) return;
  if (!shownCards().length || sinceClose() < AFTER_MS) return; // nothing to open; a double click on a ×
  toggled = performance.now();
  if (pileOpen.peek()) {
    closePile();
    if (inColumn(document.activeElement)) (document.activeElement as HTMLElement).blur();
    return;
  }
  const front = frontOf();
  const [card, also] = here ? [here] : besides(e.clientY);
  const one = !card || !card.spot || card.spot.place === "behind" ? front : card;
  if (!one) return;
  openPile({ card: one, also, flash: true });
  focusCard(one);
}

/** Where the pile's keys go, in the order of the column from its top. */
function column(): HTMLElement[] {
  const view = theView();
  return view
    ? [...view.querySelectorAll<HTMLElement>(".toast-cell:not(.leaving):not(.waiting)")].sort((a, b) => a.getBoundingClientRect().top - b.getBoundingClientRect().top)
    : [];
}

/** go moves the focus to a card of the open pile and shows it in full. */
function go(cell: HTMLElement | undefined): void {
  const entry = ownerOf(cell ?? null);
  if (!cell || !entry) return;
  focusCard(entry);
  showCard(cell);
}

/**
 * The keys of the open pile (UiCleanup.D104-A): Up and Down by one card,
 * Page Up and Page Down by one page, Home and End to the ends;
 * Escape closes it.
 */
function keys(e: KeyboardEvent): void {
  if (!pileOpen.peek() || e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return;
  if (e.key === "Escape") {
    e.preventDefault();
    leave();
    return;
  }
  const target = e.target as Element | null;
  const scrolls = ["ArrowUp", "ArrowDown", "PageUp", "PageDown", "Home", "End"].includes(e.key);
  // a box opened from the bar has its keys, and a field its own: they scroll the box's body where it has more than it shows, never the page behind
  const body = target?.closest?.<HTMLElement>(".float-body");
  if (target?.closest?.(".float")) {
    if (scrolls && !(body && body.scrollHeight > body.clientHeight)) e.preventDefault();
    return;
  }
  if (target?.closest?.("input, textarea, select, [contenteditable]")) return;
  const all = column();
  if (!all.length || !scrolls) return;
  e.preventDefault();
  const at = all.findIndex((c) => c.contains(document.activeElement));
  const now = at < 0 ? all.length - 1 : at; // from the front card, at the foot
  switch (e.key) {
    case "ArrowUp":
      go(all[Math.max(0, now - 1)]);
      break;
    case "ArrowDown":
      go(all[Math.min(all.length - 1, now + 1)]);
      break;
    case "Home":
      toEnd(true);
      go(all[0]);
      break;
    case "End":
      toEnd(false);
      go(all[all.length - 1]);
      break;
    default: {
      // a page, at once; the card that then stands at that end has the focus
      const up = e.key === "PageUp";
      page(up, false);
      const view = theView();
      if (!view) break;
      const box = view.getBoundingClientRect();
      const seen = column().filter((c) => c.getBoundingClientRect().top >= box.top - 1 && c.getBoundingClientRect().bottom <= box.bottom + 1);
      go(up ? seen[0] : seen.at(-1));
    }
  }
}

/** mountGestures listens for the taps and keys of the column in root, once it is drawn; it returns what takes them off. */
export function mountGestures(root: HTMLElement): () => void {
  const off: (() => void)[] = [];
  const on = <E extends Event>(target: EventTarget, type: string, fn: (e: E) => void, opts?: AddEventListenerOptions | boolean) => {
    target.addEventListener(type, fn as EventListener, opts);
    off.push(() => target.removeEventListener(type, fn as EventListener, opts));
  };
  on<PointerEvent>(root, "pointerdown", (e) => {
    press = null; // a second finger makes it no tap
    if (!e.isPrimary || e.button !== 0) return;
    const s = getSelection();
    press = {
      id: e.pointerId, type: e.pointerType, x: e.clientX, y: e.clientY, at: performance.now(), moved: false, long: false,
      clears: !!s && !s.isCollapsed && !!s.anchorNode && inColumn(s.anchorNode),
    };
  });
  const follow = (e: PointerEvent) => {
    if (press && e.pointerId === press.id && Math.hypot(e.clientX - press.x, e.clientY - press.y) > SLOP) press.moved = true;
  };
  on<PointerEvent>(window, "pointermove", follow, true);
  on<PointerEvent>(window, "pointerup", (e) => {
    follow(e);
    if (press && e.pointerId === press.id) press.long = performance.now() - press.at >= PRESS_MS;
  }, true);
  on<PointerEvent>(window, "pointercancel", (e) => {
    if (press && e.pointerId === press.id) press.moved = true; // the browser took it, for a scroll
  }, true);
  // letting go after a hold is no click, on the card or on what can be pressed
  on<MouseEvent>(root, "click", (e) => {
    if (e.detail === 0 || !press || !press.long || press.type === "mouse") return;
    e.stopPropagation();
    e.preventDefault();
    press = null;
  }, true);
  // the second click of a double one whose first opened or closed the pile does nothing, and a click where an arrow has just gone
  on<MouseEvent>(window, "click", (e) => {
    if (e.detail === 0 || !(again(e) || ghosted(e))) return;
    e.stopPropagation();
    e.preventDefault();
    press = null;
  }, true);
  on<MouseEvent>(window, "mousedown", (e) => {
    if (again(e) || ghosted(e)) e.preventDefault(); // nor selects a word
  }, true);
  on<MouseEvent>(root, "click", tapped);
  // while the column stands aside for a question box (it is hidden, and the pile stays open behind it, as it was) the keys and the wheel are the
  // box's and the page's: the pile takes none, and comes back with the question's end
  const aside = () => root.classList.contains("aside");
  on<KeyboardEvent>(window, "keydown", (e) => {
    if (!aside()) keys(e);
  });
  // the wheel scrolls the pile wherever it is turned while the pile is open, and never the page behind it; the listener cancels, so it is on only while
  // the pile is open: the closed column holds back no scroll of the page (a listener that may cancel makes the browser wait for it)
  off.push(effect(() => {
    if (!pileOpen.value) return;
    const turned = (e: WheelEvent) => {
      if (!aside()) wheel(e);
    };
    window.addEventListener("wheel", turned, { passive: false });
    return () => window.removeEventListener("wheel", turned);
  }));
  // the keyboard: a card that Tab or Shift+Tab reaches opens the pile;
  // the focus that a click or the app gives opens nothing (UiCleanup.D105-C)
  on<FocusEvent>(window, "focusin", (e) => {
    const t = e.target as Element;
    if (pileOpen.peek() || !byTab() || !t.closest?.(".toast-card")) return;
    const card = ownerOf(t);
    if (card) openPile({ card });
  }, true);
  // Tab past the last stop of the open pile, or Shift+Tab before its first, leaves it and closes it; not a focus that a cell's move in the page lets go of
  // (a browser without moveBefore: the cells take the open pile's order as the focus has just come into one of them)
  on<FocusEvent>(window, "focusout", (e) => {
    if (drawing() || !pileOpen.peek() || !byTab() || !inColumn(e.target) || inColumn(e.relatedTarget)) return;
    closePile();
  }, true);
  off.push(() => {
    press = null;
    release();
    setView(null);
  });
  return () => {
    for (const f of off) f();
  };
}

/**
 * swipeable lets a card be dragged to the right by a finger or a pen (a
 * mouse drag selects text): it follows the finger, the bar and the frames
 * stay, and past SWIPE_COMMIT_FRACTION of its width it closes
 * (UiCleanup.D81-A), else it springs back; the page's vertical scroll still
 * works (the style sheet's touch-action), and no other direction does anything.
 * A card that has just moved or came into a cleared card's place does not
 * swipe, nor does a card that is held for PRESS_MS (a selection).
 * It returns what takes it off.
 */
export function swipeable(el: HTMLElement, entry: ToastEntry): () => void {
  let from: { x: number; y: number; id: number; at: number; moving: boolean } | null = null;
  let dx = 0;
  const reset = () => {
    from = null;
    el.classList.remove("dragging");
    el.style.translate = el.style.opacity = "";
  };
  const down = (e: PointerEvent) => {
    if (e.pointerType === "mouse" || !e.isPrimary || e.button !== 0 || entry.guarded || entry.shielded) return;
    if (entry.spot?.place === "behind" || (e.target as Element).closest("button, a")) return;
    from = { x: e.clientX, y: e.clientY, id: e.pointerId, at: performance.now(), moving: false };
    dx = 0;
  };
  const move = (e: PointerEvent) => {
    if (!from || e.pointerId !== from.id) return;
    if (entry.guarded || entry.shielded) {
      reset(); // it moved under the finger: let go of it
      return;
    }
    const x = e.clientX - from.x;
    const y = e.clientY - from.y;
    if (!from.moving) {
      if (Math.abs(x) < SLOP && Math.abs(y) < SLOP) return;
      if (x <= Math.abs(y) || performance.now() - from.at > PRESS_MS) {
        from = null; // up, down, left, or selecting
        return;
      }
      from.moving = true;
      el.setPointerCapture(e.pointerId);
      el.classList.add("dragging");
    }
    dx = Math.max(0, x);
    el.style.translate = dx + "px 0";
    el.style.opacity = String(Math.max(SWIPE_FADE_TO, 1 - dx / el.offsetWidth));
  };
  const end = (e: PointerEvent) => {
    if (!from || e.pointerId !== from.id) return;
    const moved = from.moving;
    from = null;
    if (!moved) return;
    el.classList.remove("dragging");
    el.style.opacity = "";
    if (e.type === "pointerup" && dx > el.offsetWidth * FRACTIONS.SWIPE_COMMIT_FRACTION && messages.peek().includes(entry) && !entry.guarded && !entry.shielded) {
      el.style.translate = "110% 0";
      removeMessage(entry, "closed");
    } else {
      el.style.translate = ""; // springs back
    }
  };
  // nothing stays dragged: a capture lost without either of them lets the card spring back
  const lost = (e: PointerEvent) => {
    if (e.target === el) end(e);
  };
  // no fling at a swipe's end: the browser would eat the next tap to stop it. The listener stays for the card's life, though it cancels only a
  // swipe under way: a touchmove listener that is added once the finger is down (at the first move past SLOP) is not asked about a cancel by the
  // browser, which has decided at touchstart whether the sequence's moves may be cancelled, so that it would stop nothing; it costs the scroll that
  // starts on a card (a small part of the page) a wait for the listener, and none elsewhere
  const touch = (e: TouchEvent) => {
    if (from?.moving && e.cancelable) e.preventDefault();
  };
  el.addEventListener("pointerdown", down);
  el.addEventListener("pointermove", move);
  el.addEventListener("pointerup", end);
  el.addEventListener("pointercancel", end);
  el.addEventListener("lostpointercapture", lost);
  el.addEventListener("touchmove", touch, { passive: false });
  return () => {
    el.removeEventListener("pointerdown", down);
    el.removeEventListener("pointermove", move);
    el.removeEventListener("pointerup", end);
    el.removeEventListener("pointercancel", end);
    el.removeEventListener("lostpointercapture", lost);
    el.removeEventListener("touchmove", touch);
  };
}
