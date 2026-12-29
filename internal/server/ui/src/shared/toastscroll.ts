// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastscroll.ts
 *
 * The open pile's scroll (AP UiCleanup, D95-A, D103-A, Block 11): the column
 * of every card is the element .toast-view, laid out in flow from its foot up
 * (column-reverse), so that its scroll position is how far it has been
 * scrolled up from the foot (past: -scrollTop, 0 at the foot) and a card that
 * comes at its top moves nothing in view. The page behind never scrolls, and
 * the column bounces where it is pulled past an end. This file knows the
 * element, the arrows that say cards lie beyond an edge, one page's move
 * (with one card of overlap), keeping the tapped card where it stood as the
 * pile opens, and showing a card the keys went to.
 */

import { signal } from "@preact/signals";
import { FADE, GONE_MS, PULL_MAX, PULL_RATE, SLOP, SPRING_MS, TOP } from "./toastconst";
import { type Keep, lessMotion } from "./toaststore";

let view: HTMLElement | null = null;

/** Cards lie beyond the column's top edge (the arrow "Scroll up" shows) or beyond its foot (the arrow "Scroll down" shows). */
export const moreUp = signal(false);
export const moreDown = signal(false);

/** Where an arrow stood that has just gone, and when: a tap there does nothing for GONE_MS (it would hit what lies under). */
let ghost: { left: number; right: number; top: number; bottom: number; at: number } | null = null;

/** How far the column is scrolled up from its foot, px. */
const pastOf = (el: HTMLElement): number => Math.max(0, -el.scrollTop);
/** How far it can be scrolled up at the most, px. */
const mostOf = (el: HTMLElement): number => Math.max(0, el.scrollHeight - el.clientHeight);

/** The cards of the open column in sight of a screen reader and the keyboard, from its top down (a card that goes is not among them). */
function cells(el: HTMLElement): HTMLElement[] {
  return [...el.querySelectorAll<HTMLElement>(".toast-cell:not(.leaving):not(.waiting)")].sort((a, b) => a.getBoundingClientRect().top - b.getBoundingClientRect().top);
}

/** The foot of the column's room for cards, in the window's coordinates: its bottom edge less the room of the bar, which stands at the window's foot (style.css). */
function footEdge(el: HTMLElement): number {
  return el.getBoundingClientRect().bottom - parseFloat(getComputedStyle(el).paddingBottom || "0");
}

/** The room the column has been given above its top card, px, so that a card can keep its place on the screen (keepPlace): empty room, which goes as the column is scrolled back. */
let filler = 0;

/** The cards' span, from the top of the topmost to the foot of the lowest, px. */
function span(el: HTMLElement): number {
  const all = cells(el);
  return all.length ? Math.max(...all.map((c) => c.getBoundingClientRect().bottom)) - Math.min(...all.map((c) => c.getBoundingClientRect().top)) : 0;
}

/**
 * room gives the column the empty room above its top card that it takes to be scrolled up by past px (the cards then stand that far below where
 * they stand at its foot), where it has not so much to scroll; with less, it takes back what it was given before, as a scroll goes back.
 */
function room(el: HTMLElement, past: number, shrink: boolean): void {
  const below = parseFloat(getComputedStyle(el).paddingBottom || "0");
  const needed = Math.max(0, el.clientHeight + past - (TOP + span(el) + below));
  const to = shrink ? Math.min(filler, needed) : needed;
  if (Math.abs(to - filler) < 0.5) return;
  filler = to;
  el.style.paddingTop = filler > 0 ? TOP + filler + "px" : "";
}

/** setView tells the file the column's element, once drawn, and where it goes. */
export function setView(el: HTMLElement | null): void {
  view = el;
  if (!el) {
    moreUp.value = moreDown.value = false;
    ghost = null;
    filler = 0;
  }
}

/** The column's element while the pile is open. */
export function theView(): HTMLElement | null {
  return view;
}

/** beyondTop: whether some card lies beyond the column's top edge. */
function beyondTop(el: HTMLElement): boolean {
  const all = cells(el);
  return all.length > 0 && all[0].getBoundingClientRect().top < el.getBoundingClientRect().top - 1;
}

/**
 * arrows reads where the open column is scrolled and says whether cards lie
 * beyond its top edge or its foot, which the arrows show (read again at each
 * scroll, layout and resize); an arrow that has just gone leaves its place
 * behind (ghosted), where a tap does nothing for a moment.
 */
export function arrows(open: boolean): void {
  if (!open && filler && view) {
    filler = 0;
    view.style.paddingTop = "";
  }
  const up = open && !!view && beyondTop(view);
  const down = open && !!view && pastOf(view) > 1;
  if (open && moreUp.peek() && !up) vanished(".toast-jump.up");
  if (open && moreDown.peek() && !down) vanished(".toast-jump.down");
  if (moreUp.peek() !== up) moreUp.value = up;
  if (moreDown.peek() !== down) moreDown.value = down;
}

/** vanished notes where an arrow stood, which a tap does nothing at for a moment; the keyboard goes on from the card at its end. */
function vanished(sel: string): void {
  const el = document.querySelector<HTMLElement>("#toasts " + sel);
  if (!el) return;
  const r = el.getBoundingClientRect();
  ghost = { left: r.left, right: r.right, top: r.top, bottom: r.bottom, at: performance.now() };
  if (document.activeElement === el && el.matches(":focus-visible") && view) {
    const all = cells(view);
    const end = sel.endsWith("up") ? all[0] : all[all.length - 1];
    end?.querySelector<HTMLElement>(".toast-close")?.focus({ preventScroll: true });
  }
}

/** ghosted says whether a click is one at the place an arrow has just gone from: it does nothing, and the one after it either, in a quick row. */
export function ghosted(e: MouseEvent): boolean {
  if (!ghost || !e.detail || performance.now() - ghost.at >= GONE_MS || (e.target as Element).closest?.(".toast-jump")) return false;
  const { left, right, top, bottom } = ghost;
  if (e.clientX < left - SLOP || e.clientX > right + SLOP || e.clientY < top - SLOP || e.clientY > bottom + SLOP) return false;
  ghost.at = performance.now();
  return true;
}

/** scrollTo moves the column to past px up from its foot, in a smooth move unless less motion is asked for. */
function scrollTo(el: HTMLElement, past: number, smooth: boolean): void {
  el.scrollTo({ top: -Math.max(0, Math.min(past, mostOf(el))), behavior: smooth && !lessMotion.peek() ? "smooth" : "instant" });
}

/**
 * page moves the column one page towards its top (up) or its foot, with one
 * card of overlap: the card that the edge cuts then shows in full at the
 * other; where less is left it goes to the end.
 */
export function page(up: boolean, smooth = true): void {
  if (!view) return;
  const top = view.getBoundingClientRect().top;
  const foot = footEdge(view);
  const all = cells(view);
  const cut = up
    ? all.find((c) => c.getBoundingClientRect().top < top + TOP && c.getBoundingClientRect().bottom > top)
    : [...all].reverse().find((c) => c.getBoundingClientRect().bottom > foot && c.getBoundingClientRect().top < foot);
  const room = foot - top;
  const step = room - Math.min((cut ? cut.getBoundingClientRect().height : 0) + FADE, room / 2);
  const past = pastOf(view);
  scrollTo(view, up ? past + step : past - step, smooth);
}

/** toTop and toFoot move the column to one of its ends at once (Home and End). */
export function toEnd(top: boolean): void {
  if (view) scrollTo(view, top ? mostOf(view) : 0, false);
}

/**
 * showCard scrolls the column just far enough that a card shows in full,
 * clear of its top edge and of the fade at its foot; a card higher than the
 * room shows its top.
 */
export function showCard(card: HTMLElement): void {
  if (!view) return;
  const box = view.getBoundingClientRect();
  const r = card.getBoundingClientRect();
  const least = box.top + TOP - r.top; // moves the card down so that its top shows
  const most = footEdge(view) - FADE - r.bottom; // and up as far as its foot may go
  let by = 0;
  if (r.top < box.top + TOP) by = least;
  else if (r.bottom > footEdge(view) - FADE) by = Math.max(most, least); // up, but not so far that its top leaves
  if (Math.abs(by) < 0.5) return;
  scrollTo(view, pastOf(view) + by, false);
}

/**
 * keepPlace scrolls the column, just opened, so that the card that asked
 * keeps the height on the screen it had: as far as it then shows in full,
 * else just far enough for that; a card at the column's foot stands where it
 * is, a card higher than the room shows its top.
 */
export function keepPlace(k: Keep): void {
  if (!view) return;
  filler = 0;
  view.style.paddingTop = "";
  const cell = view.querySelector<HTMLElement>('.toast-cell[data-id="' + k.id + '"]');
  if (!cell) return;
  const box = view.getBoundingClientRect();
  const r = cell.getBoundingClientRect();
  const least = box.top + TOP - r.top; // its top shows
  // its foot shows, clear of the fade; the card at the column's foot stands where it is
  const foot = footEdge(view);
  const most = Math.max(foot - FADE - r.bottom, Math.min(0, foot - r.bottom));
  const want = least > most ? least : Math.min(most, Math.max(least, k.top - r.top));
  room(view, pastOf(view) + want, false);
  scrollTo(view, pastOf(view) + want, false);
}

/** scrolled: the column has been scrolled; room it was given for a card to keep its place goes as the column goes back. */
export function scrolled(): void {
  if (view && filler > 0) room(view, pastOf(view), true);
}

/** The wheel's pull beyond an end of the column, px: up past the foot > 0, down past the top < 0. */
let pull = 0;
let letGo: ReturnType<typeof setTimeout> | undefined;

const atFoot = (el: HTMLElement): boolean => pastOf(el) < 1;
/** The top end counts only where the column is taller than its window. */
const atTop = (el: HTMLElement): boolean => mostOf(el) > 1 && mostOf(el) - pastOf(el) < 1;

/** stretch draws the column pulled far beyond an end, ever harder, by a property of the style sheet. */
function stretch(el: HTMLElement, far: number): void {
  pull = pull > 0 ? Math.max(0, far) : pull < 0 ? Math.min(0, far) : far; // never from one end to the other
  const lift = Math.sign(pull) * PULL_MAX * (1 - 1 / ((Math.abs(pull) * PULL_RATE) / PULL_MAX + 1));
  el.classList.add("pulled");
  el.style.setProperty("--pull", -lift + "px");
}

/** release lets the column spring back from what it was pulled to. */
export function release(): void {
  clearTimeout(letGo);
  pull = 0;
  if (!view) return;
  view.classList.remove("pulled");
  view.style.removeProperty("--pull");
}

/**
 * wheel keeps the page still while the pile is open: the column scrolls by
 * itself where it can, and where the wheel goes on past an end, or the column
 * cannot scroll, it is pulled and bounces back (UiCleanup.D95-A).
 * A box opened from the bar scrolls itself where it has to.
 */
export function wheel(e: WheelEvent): void {
  if (!view || e.ctrlKey) return;
  const box = (e.target as Element).closest?.(".float");
  if (box) {
    // over a box's head or foot, or its body where that has no more than it shows, nothing scrolls: not the column, not the page
    const body = (e.target as Element).closest(".float-body");
    if (!body || body.scrollHeight <= body.clientHeight) e.preventDefault();
    return;
  }
  const dy = e.deltaY * (e.deltaMode === 1 ? 16 : e.deltaMode === 2 ? view.clientHeight : 1);
  const beyond = pull !== 0 || (dy > 0 && atFoot(view)) || (dy < 0 && atTop(view));
  // a column that can scroll does so by itself, as smoothly as the browser does it
  if (!beyond && view.contains(e.target as Node) && mostOf(view) > 0) return;
  e.preventDefault();
  if (beyond) {
    stretch(view, pull + dy);
    clearTimeout(letGo);
    letGo = setTimeout(release, SPRING_MS);
  } else {
    view.scrollTop += dy;
  }
}
