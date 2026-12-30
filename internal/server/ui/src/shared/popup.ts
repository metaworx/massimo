// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/popup.ts
 *
 * The floating box (AP Dropdowns v1.0, Block 2): a box that floats from a
 * button, whatever it holds: a menu's list (menu.tsx), a tip's text
 * (tip.tsx), a room tile's list of temperatures, or any content
 * (float.tsx). The box is its caller's, in the caller's markup beside its
 * button; float takes it while it is open, places it and closes it.
 *
 * One box is open at a time, but for one opened from a button inside
 * another, which stays: a box that opens closes the others, and so does the
 * click that opens it. A click outside a box closes it, and, for a box that
 * takes the focus (leave), the focus moving out of it, or a Tab without Shift
 * on its last control (which may leave the page, and so no focus event). Escape closes the one
 * opened last and nothing else, seen on its way down, before any other
 * listener of the page, it goes no further, and the focus goes back to the
 * box's button where it was in the box. Under a modal dialog that the box is
 * not in, the Escape is the dialog's, and so is a click in it. A change of
 * page (pages.ts, dismissPopups) and a sign-out (closePopups) close them. A
 * box that is held (while something is being sent) is closed by a sign-out
 * alone, and takes an Escape pressed in it without doing anything. A box
 * whose button is gone from the page is closed as it would be placed.
 *
 * The app's Back (AP AppPages v1.1, Block 3): openPopups counts the boxes
 * that are shown, closeTopPopup closes the one opened last as Escape does
 * (a held one stays), and watchPopups tells a page whenever one opens or
 * goes, so that the page can tell the app whether Back has something to
 * close. A modal dialog of dialog.tsx (Modal, and PageModal, which is
 * modal without the browser's top layer) joins the stack for those
 * three (joinDialog) and for them alone: no click, focus or page change
 * closes it. A dialog that joined counts as modal for the rest of the
 * file too, as one in the top layer (:modal) does: the boxes opened in it
 * are placed in the window, a click in it is not outside the boxes that
 * are not in it, and it keeps its Escape from them; a click on the backdrop
 * that such a dialog draws for itself (joinDialog's backdrop) is one on it.
 *
 * Its place (D11-A): under its button, as wide as its content, kept EDGE
 * inside the window's sides; one placed by script (under) lines up with its
 * button's left edge, or with align "right" its right one, and is moved from
 * there just as far as it takes to be inside. Where it does not fit above the window's
 * bottom, the page scrolls until it does, grown by the box where that ends
 * it, but no further than its button just under what is pinned at the
 * window's top, the header and a page's row under it, as they are after that
 * scroll; only then does the box scroll
 * inside, in the part of it that scrolls, LEAST high at least. Placed again,
 * it leaves the page where it is, but where it fitted the window and has
 * grown, or the window shrunk, so far that not even LEAST of it fits there:
 * then the page is scrolled for it as when it opened. A button that
 * is pinned itself, in the header or a page's row, stays where it is
 * whatever the page does, so the page does not scroll for it. No box of the
 * stack opens upward, but one in a modal dialog, whose edge would cut it off: a
 * box placed under its button (under) is fixed in the window there, past the
 * dialog's edge, follows its button as the dialog scrolls, and is moved up
 * where it would end below the window. A box that asks for above (a button at
 * the window's foot, the bar of the messages' pile) is placed so too, in a
 * dialog or not, above its button, scrolling inside where the room there is
 * short; with whole (the help of the messages) it takes the whole window
 * instead, over its button, where the room there is less than whole, and
 * placed tells its part so after every placing, for what it draws then. What opens above its button is a
 * tooltip (tooltip.tsx), which is no box of the stack: it closes no menu or
 * tip and counts nothing for Back. It is placed by across, which the file
 * exports for it, above its button and centred on it, under it where there is
 * no room above, and lies in the modal dialog its button is in (modalOf).
 *
 * It imports Preact and its signals alone, so that a bundle of its own, the
 * app's page's, can have it.
 */

import { signal } from "@preact/signals";
import { useLayoutEffect, useRef, useState } from "preact/hooks";

/** The room a box keeps to the window's edges. */
const EDGE = 16;

/**
 * The gap between a button and the box under it where the style sheet does
 * not place it (as under a menu's button, .menu-items), and between what is
 * pinned at the window's top and a button scrolled up to it.
 */
const GAP = 4;

/** The least height of a box's part that scrolls where the window is short, so that it still shows a few entries. */
const LEAST = 160;

/** What a page keeps at the window's top, over what scrolls under it, where it is sticky: its header and a page's row (style.css .top, .page-bar). */
const PINNED = "header.top, .page-bar";

/** A box that floats from a button, as float takes it; each function is asked anew at each use. */
export interface Floating {
  /** The button it floats from: the box lies under it, the page scrolls for it, and Escape gives it the focus back. */
  button: () => HTMLElement | null | undefined;
  /** The box. */
  box: () => HTMLElement | null | undefined;
  /** The part of the box that scrolls inside where the box does not fit the window; the box itself where there is none. */
  scroll?: () => HTMLElement | null | undefined;
  /** Closes the box: called by Escape, a click outside, the focus leaving, a change of page, a sign-out and another box opening. */
  close: () => void;
  /** While true, nothing closes it but a sign-out: something is being sent. */
  held?: () => boolean;
  /** While true, only Escape, Back, its own controls and a sign-out close it: what it holds was changed and is not sent. */
  stays?: () => boolean;
  /** Where Escape gives the focus back to, for a box whose button is not the control that opened it. */
  back?: () => HTMLElement | null | undefined;
  /** Closes it where the focus moves out of it too, or a Tab without Shift is pressed on its last control, for a box that takes the focus. */
  leave?: boolean;
  /** Puts it under its button, for a box that the style sheet does not place there; without it the style's place is moved only where it runs out of the window. */
  under?: boolean;
  /** With under, the button's edge the box lines up with, or "center" on its middle; "left" where not given. */
  align?: "left" | "right" | "center";
  /** With under, the box lies above its button, fixed in the window, and scrolls inside where the room above does not hold it (a button at the window's foot). */
  above?: boolean;
  /** With above, how many px of room there must be above the button (less the gap and the window's margin) for the box to stay above it: with less the box takes the whole window, over its button, its margin kept. */
  whole?: number;
  /**
   * Called after every placing of the box with whether it now takes the whole window over its button (whole), and with false once it is taken off
   * where it did: the part draws what that needs, as a button of its own in the box where the button's is covered.
   */
  placed?: (covering: boolean) => void;
}

/** A box float has taken. */
export interface Floated {
  /** Places it again, as its content or its button's place changed; with page, scrolling the page for it as when it opened. */
  place: (page?: boolean) => void;
  /** Takes it off, once it is closed. */
  off: () => void;
}

/**
 * An open box; where in the window its top was when the page was last
 * scrolled for it, whether it fitted the window there, what keeps the page
 * long enough under it, and what watches the page for a box placed under its
 * button.
 */
interface Open {
  f: Floating;
  /** A modal dialog (joinDialog): it counts and Back closes it, and nothing else of the file's closes or places it; the file counts it as modal (modals). */
  dialog?: boolean;
  /** A joined dialog's backdrop of its own, where it draws one: a click on it is one on the dialog. */
  backdrop?: () => Element | null | undefined;
  top: number;
  fitted?: boolean;
  foot?: HTMLElement;
  watch?: ResizeObserver;
  /** Whether the box took the whole window, over its button, at its last placing. */
  covering?: boolean;
}

/** The open boxes, the one opened last at the end. */
const stack: Open[] = [];

/** The open boxes that float, as the file's closing and placing reach them: not the dialogs that joined for Back. */
function floats(): Open[] {
  return stack.filter((o) => !o.dialog);
}

/** What watchPopups was given. */
const watchers = new Set<() => void>();

/** changed tells the watchers that a box opened or went. */
function changed(): void {
  for (const w of [...watchers]) w();
}

/** Counts the sign-outs, so that what a closed box keeps is dropped at one (float.tsx). */
export const signOuts = signal(0);

/**
 * float takes an open box: the others closed, but those it is opened from,
 * placed, the page scrolled for it, and closed from then on as the file
 * says. It is called once the box is shown.
 */
export function float(f: Floating): Floated {
  const button = f.button();
  for (const o of floats()) {
    if (!(button && o.f.box()?.contains(button))) dismiss(o);
  }
  const o: Open = { f, top: 0 };
  if (!floats().length) listen(true);
  stack.push(o);
  place(o, true);
  // a box placed by script follows its button where the page above it grows or shrinks, or the dialog it is in
  if (f.under && stack.includes(o)) {
    o.watch = new ResizeObserver(() => place(o, false));
    o.watch.observe(document.body);
    const dialog = modalOf(button);
    if (dialog) o.watch.observe(dialog);
  }
  changed();
  return {
    place: (page) => {
      if (stack.includes(o)) place(o, !!page);
    },
    off: () => drop(o),
  };
}

/** drop takes a box off the open ones. */
function drop(o: Open): void {
  const i = stack.indexOf(o);
  if (i < 0) return;
  stack.splice(i, 1);
  o.watch?.disconnect();
  o.foot?.remove();
  if (o.covering) {
    o.covering = false;
    o.f.placed?.(false);
  }
  if (!o.dialog && !floats().length) listen(false);
  changed();
}

/** shut closes a box. */
function shut(o: Open): void {
  drop(o);
  o.f.close();
}

/** dismiss closes a box, unless it is held or stays. */
function dismiss(o: Open): void {
  if (!o.f.held?.() && !o.f.stays?.()) shut(o);
}

/** dismissPopups closes every open box that is not held: at a change of page (pages.ts). */
export function dismissPopups(): void {
  for (const o of floats()) dismiss(o);
}

/** closePopups closes every open box, a held one too: at a sign-out (MassimoParts.signedOut), so that nothing of one stays for the next user. */
export function closePopups(): void {
  for (const o of floats()) shut(o);
  signOuts.value++;
}

/** placePopups places again, without scrolling the page, the open boxes whose button is in root: where the header's row has changed (header/fold.ts). */
export function placePopups(root: Node): void {
  for (const o of floats()) {
    const b = o.f.button();
    if (b && root.contains(b)) place(o, false);
  }
}

/** inside says whether an event's path goes through a box or its button. */
function inside(o: Open, path: EventTarget[]): boolean {
  const box = o.f.box();
  const button = o.f.button();
  return path.some((n) => n === box || n === button);
}

/** The boxes open as a click started: those it may close, not one it opens. */
const before = new WeakMap<Event, Open[]>();

// A modal dialog lies over the boxes that are not in it, and a click in it, or
// on the backdrop it draws for itself, is not outside them: the password
// prompt that a held box's send opens, whose Cancel leaves the box with what
// it holds. Asked as the click starts, as the dialog may be closed by the time
// it ends.
function clickStarts(ev: Event): void {
  const path = ev.composedPath();
  const behind = stack.find((o) => o.backdrop && path.includes(o.backdrop() as EventTarget));
  const over = behind ? behind.f.box() : path.find((n): n is HTMLDialogElement => n instanceof HTMLDialogElement && modals().includes(n));
  before.set(ev, floats().filter((o) => !over || over.contains(o.f.box() || null)));
}

// Seen after the page's own handlers, so that a button that has just taken a
// box over (useTipOn) is its button by now.
function clicked(ev: Event): void {
  const path = ev.composedPath();
  for (const o of before.get(ev) || []) {
    if (stack.includes(o) && !inside(o, path)) dismiss(o);
  }
}

function focused(ev: Event): void {
  const path = ev.composedPath();
  for (const o of floats()) {
    if (o.f.leave && !inside(o, path)) dismiss(o);
  }
}

/** A control the Tab key stops at: a link, a button, a field, a summary or an element given a tabindex. */
const TABBABLE = "a[href], button, input, select, textarea, summary, [tabindex]";

/** lastTabbable is the last control of a box that the Tab key stops at, in the page's order: not a disabled one, one with a negative tabindex, one that is not shown or one in an inert part. */
function lastTabbable(box: HTMLElement): Element | undefined {
  return [...box.querySelectorAll<HTMLElement>(TABBABLE)].reverse().find((c) => c.tabIndex >= 0 && !(c as HTMLButtonElement).disabled && !c.closest("[inert]") && c.getClientRects().length);
}

// A Tab, without Shift, on the last control of a box that closes where the
// focus leaves it (leave) closes it, the Tab going on as it does: where the
// Tab leaves the page for the browser's own controls no focus event reaches
// the page, so that focused() would leave the box open. Shift+Tab off its
// first control stays in the page and is focused()'s.
function tabbed(ev: KeyboardEvent): void {
  if (ev.shiftKey || ev.ctrlKey || ev.altKey || ev.metaKey) return;
  for (const o of floats()) {
    const box = o.f.box();
    if (o.f.leave && box && lastTabbable(box) === ev.target) dismiss(o);
  }
}

// Marked and stopped, so that no listener after it takes the Escape too: not
// the room tiles' open panels (closePanels of rooms.js), nor a card or a
// field that Escape leaves. A modal dialog that the box is not in lies over
// it and keeps its Escape: the password prompt that a held box's send opens.
function pressed(ev: Event): void {
  if ((ev as KeyboardEvent).key === "Tab") tabbed(ev as KeyboardEvent);
  if ((ev as KeyboardEvent).key !== "Escape") return;
  // the one opened last that is seen: one left on a page not shown, a held one, is not
  const o = floats().reverse().find((x) => x.f.box()?.getClientRects().length);
  const box = o?.f.box();
  if (!o || !box || modals().some((d) => !d.contains(box))) return;
  const held = !!o.f.held?.();
  if (held && !box.contains(ev.target as Node)) return;
  ev.preventDefault();
  ev.stopPropagation();
  if (held) return;
  closeOne(o);
}

/** closeOne closes a box that is not held as Escape does, the focus going to its button where it was in the box or on the button. */
function closeOne(o: Open): void {
  const box = o.f.box();
  const button = o.f.button();
  const had = !!box?.contains(document.activeElement) || !!button?.contains(document.activeElement);
  shut(o);
  if (had) (o.f.back ? o.f.back() : button)?.focus({ preventScroll: true });
}

/** seen says whether an open box counts for Back: a box still in the page and shown, a dialog that is open. */
function seen(o: Open): boolean {
  const box = o.f.box();
  if (!box?.isConnected) return false;
  return o.dialog ? (box as HTMLDialogElement).open : box.getClientRects().length > 0;
}

/** openPopups counts the open boxes that are still in the page and shown, and the open dialogs that joined (joinDialog): what Back may close. A stale entry, whose box has left the page, does not count. */
export function openPopups(): number {
  return stack.filter(seen).length;
}

/**
 * closeTopPopup closes the box opened last that is counted (openPopups) as
 * Escape does, the focus given back to its button where it was in the box,
 * and says whether there was one. A held box stays open (and counts as the
 * one Back found): it is closed by a sign-out alone, a held dialog by its
 * own end.
 */
export function closeTopPopup(): boolean {
  const o = [...stack].reverse().find(seen);
  if (!o) return false;
  if (o.f.held?.()) return true;
  if (o.dialog) o.f.close();
  else closeOne(o);
  return true;
}

/** onTopPopup says whether a box is the one opened last that is counted (openPopups): the one Escape and Back are for. */
export function onTopPopup(box: HTMLElement): boolean {
  return [...stack].reverse().find(seen)?.f.box() === box;
}

/** watchPopups calls fn whenever a box opens or goes, and returns the function that stops it. */
export function watchPopups(fn: () => void): () => void {
  watchers.add(fn);
  return () => {
    watchers.delete(fn);
  };
}

/**
 * joinDialog has a modal dialog join the stack for Back (openPopups,
 * closeTopPopup) while it is open: box is the dialog, close what Back does
 * to it (as its Cancel does; without it, the dialog's own close, which a
 * dialog that is shown or hidden by its caller's state has run by that
 * state, as PageModal does), held that Back leaves it open, and backdrop the
 * element of its own that dims the page behind it, where it draws one. It
 * returns the function that takes it off the stack.
 */
export function joinDialog(f: { box: () => HTMLDialogElement | null | undefined; backdrop?: () => Element | null | undefined; close?: () => void; held?: () => boolean }): () => void {
  const o: Open = { f: { button: () => null, box: f.box, close: f.close ?? (() => f.box()?.close()), held: f.held }, backdrop: f.backdrop, top: 0, dialog: true };
  stack.push(o);
  changed();
  return () => drop(o);
}

function resized(): void {
  for (const o of floats()) place(o, false);
}

// A box fixed in the window over a modal dialog follows its button as the dialog is scrolled.
function dialogScrolled(ev: Event): void {
  for (const o of floats()) {
    if (o.f.under && ev.target === modalOf(o.f.button())) place(o, false);
  }
}

/** listen adds the page's listeners while a box is open, and takes them away. */
function listen(on: boolean): void {
  const how = on ? "addEventListener" : "removeEventListener";
  document[how]("click", clickStarts, true);
  document[how]("click", clicked);
  document[how]("keydown", pressed, true);
  document[how]("focusin", focused, true);
  document[how]("scroll", dialogScrolled, true);
  window[how]("resize", resized);
}

/**
 * place puts an open box where the file says; with page, the page scrolled
 * for it first, as when it opens. Without, it is as high at most as where the
 * page had brought it, however the page has been scrolled since, and the page
 * is scrolled only for a box that fitted there and whose least height no
 * longer does, which would else end below the window. The part that scrolls
 * keeps its scroll.
 */
function place(o: Open, page: boolean): void {
  const box = o.f.box();
  const button = o.f.button();
  // nothing left to float from
  if (!button?.isConnected) {
    dismiss(o);
    return;
  }
  if (!box?.getClientRects().length) return;
  const part = o.f.scroll?.() || box;
  const scrolled = part.scrollTop;
  part.style.maxHeight = "";
  if (o.f.under && (o.f.above || modalOf(button))) {
    o.covering = inWindow(box, button, part, o.f.align, o.f.above, o.f.whole);
    part.scrollTop = scrolled;
    o.f.placed?.(o.covering);
    return;
  }
  across(box, button, o.f.under, o.f.align);
  const fixed = isPinned(button);
  if (!fixed) pageUnder(o, box);
  const end = window.innerHeight - EDGE;
  const bring = !fixed && (page || (!!o.fitted && o.top + Math.min(box.getBoundingClientRect().height, LEAST) > end + 1));
  if (bring) bringUp(box, button);
  let top = box.getBoundingClientRect().top;
  if (bring || fixed) o.top = top;
  else top = Math.max(Math.min(top, o.top), pinnedBottom() + button.offsetHeight + GAP);
  cap(box, part, end - top);
  across(box, button, o.f.under, o.f.align); // a box capped may get a scrollbar, which widens it
  if (!fixed) pageUnder(o, box);
  if (bring) o.fitted = top + box.getBoundingClientRect().height <= end + 1;
  part.scrollTop = scrolled;
}

/**
 * pageUnder keeps EDGE of page under a box, so that the page can be scrolled
 * to show the box with that room where the box ends the page: by an empty
 * element there, as the margin of a box that floats lengthens no page.
 */
function pageUnder(o: Open, box: HTMLElement): void {
  if (!o.foot) {
    o.foot = document.createElement("div");
    o.foot.setAttribute("aria-hidden", "true");
    Object.assign(o.foot.style, { position: "absolute", left: "0", top: "0px", width: "1px", height: EDGE + "px", visibility: "hidden", pointerEvents: "none" });
  }
  if (!o.foot.isConnected) document.body.append(o.foot);
  // moved from where it is, never by way of the page's start: a page made shorter for that moment would be scrolled up
  o.foot.style.top = parseFloat(o.foot.style.top) + box.getBoundingClientRect().bottom - o.foot.getBoundingClientRect().top + "px";
}

/**
 * across puts a box inside the window's sides, EDGE from them. With under, it
 * is put GAP under its button, wherever the markup holds it (placed where a
 * left and top of 0 put it, and moved from there), its left edge with the
 * button's, or with align "right" its right one, or with "center" its middle
 * on the button's, and from there just as far as it takes to be inside; with
 * above too, GAP above the button where the box then stays EDGE inside the
 * window's top, else under it as before. Without under it stays where the
 * style sheet puts it; where that runs out of the window, it goes to its
 * button's other edge where it fits there, else just inside. Exported for a
 * box that is not in the file's stack (tooltip.tsx).
 */
export function across(box: HTMLElement, button: HTMLElement, under?: boolean, align?: Floating["align"], above?: boolean): void {
  Object.assign(box.style, under ? { left: "0px", right: "auto", top: "0px" } : { left: "", right: "" });
  const b = button.getBoundingClientRect();
  const r = box.getBoundingClientRect();
  const width = document.documentElement.clientWidth;
  const inside = (x: number) => Math.max(EDGE, Math.min(x, width - EDGE - r.width));
  if (under) {
    const x = inside(align === "right" ? b.right - r.width : align === "center" ? b.left + (b.width - r.width) / 2 : b.left);
    const up = b.top - GAP - r.height;
    const y = above && up >= EDGE ? up : b.bottom + GAP;
    Object.assign(box.style, { left: x - r.left + "px", top: y - r.top + "px" });
    return;
  }
  const fits = (x: number) => x >= EDGE - 0.5 && x + r.width <= width - EDGE + 0.5;
  if (fits(r.left)) return;
  const other = Math.abs(r.left + r.width - b.right) < 1 ? b.left : b.right - r.width;
  const x = fits(other) ? other : inside(r.left);
  if (Math.abs(x - r.left) > 0.5) Object.assign(box.style, { left: parseFloat(getComputedStyle(box).left) + x - r.left + "px", right: "auto" });
}

/**
 * modals are the modal dialogs that are open: those in the browser's top
 * layer (:modal), and those that joined (joinDialog), which may be modal
 * without it (PageModal).
 */
function modals(): HTMLDialogElement[] {
  const all = new Set(document.querySelectorAll<HTMLDialogElement>("dialog:modal"));
  for (const o of stack) {
    const box = o.f.box() as HTMLDialogElement | null | undefined;
    if (o.dialog && box?.open) all.add(box);
  }
  return [...all];
}

/** modalOf is the modal dialog (modals) an element is in, null for none. */
export function modalOf(el: Element | null | undefined): Element | null {
  return (el && modals().find((d) => d.contains(el))) || null;
}

/**
 * inWindow places a box whose button is in a modal dialog, which cuts off what
 * reaches past its edge: fixed in the window, under its button, at most as
 * high as the window less EDGE above and below, and moved up, over its button
 * if need be, where it would end below that. With above (a button at the
 * window's foot) it lies above its button, GAP over it and no higher than the
 * room above the button less EDGE, LEAST at least, scrolling inside; where
 * even that does not fit it stays EDGE under the window's top. With whole,
 * where that room is less than whole it may take the whole window, EDGE
 * inside it at the top and the foot, and so lie over its button; it says
 * whether it did (Floating.placed).
 */
function inWindow(box: HTMLElement, button: HTMLElement, part: HTMLElement, align?: Floating["align"], above?: boolean, whole?: number): boolean {
  box.style.position = "fixed";
  across(box, button, true, align);
  const room = above ? button.getBoundingClientRect().top - GAP - EDGE : window.innerHeight - 2 * EDGE;
  const took = !!above && whole !== undefined && room < whole;
  cap(box, part, took ? window.innerHeight - 2 * EDGE : room);
  across(box, button, true, align);
  if (above) {
    const up = button.getBoundingClientRect().top - GAP - box.getBoundingClientRect().height;
    box.style.top = parseFloat(box.style.top) + Math.max(EDGE, up) - box.getBoundingClientRect().top + "px";
    return took;
  }
  const over = box.getBoundingClientRect().bottom - (window.innerHeight - EDGE);
  if (over > 0) box.style.top = parseFloat(box.style.top) - over + "px";
  return false;
}

/** isPinned says whether an element stays where it is in the window whatever the page scrolls: in what is sticky or fixed. */
function isPinned(el: Element): boolean {
  for (let e: Element | null = el; e; e = e.parentElement) {
    const p = getComputedStyle(e).position;
    if (p === "sticky" || p === "fixed") return true;
  }
  return false;
}

/** pinnedBottom is how far down the window what the page pins at its top reaches, once it is stuck there. */
function pinnedBottom(): number {
  let bottom = 0;
  for (const el of document.querySelectorAll(PINNED)) {
    const s = getComputedStyle(el);
    if (!el.getClientRects().length || (s.position !== "sticky" && s.position !== "fixed")) continue;
    bottom = Math.max(bottom, (parseFloat(s.top) || 0) + el.getBoundingClientRect().height);
  }
  return bottom;
}

/**
 * bringUp scrolls the page so that a box ends above the window's bottom, but
 * no further than its button just under what is pinned at the top. The
 * header gets smaller once the page has scrolled (chrome/scroll.ts), which
 * leaves room to scroll further: it is told of the scroll at once, not at the
 * next frame, and measured again.
 */
function bringUp(box: HTMLElement, button: HTMLElement): void {
  for (let i = 0; i < 3; i++) {
    const over = box.getBoundingClientRect().bottom - (window.innerHeight - EDGE);
    const most = button.getBoundingClientRect().top - pinnedBottom() - GAP;
    const by = Math.min(Math.ceil(over), Math.floor(most));
    if (by <= 0) return;
    window.scrollBy({ top: by, behavior: "instant" });
    window.dispatchEvent(new Event("scroll"));
  }
}

/**
 * cap makes a box at most room px high by the part of it that scrolls, LEAST
 * high at least. A box that scrolls whole is capped whether it needs it or
 * not, so that what comes into it later scrolls too.
 */
function cap(box: HTMLElement, part: HTMLElement, room: number): void {
  // whole pixels: a part's height with a fraction is rounded for what it
  // scrolls by, which then ends short of its last entry
  if (part === box) {
    box.style.maxHeight = Math.floor(Math.max(room, LEAST)) + "px";
    return;
  }
  const over = box.getBoundingClientRect().height - room;
  if (over <= 0) return;
  const height = part.getBoundingClientRect().height;
  part.style.maxHeight = Math.floor(Math.max(height - over, Math.min(height, LEAST))) + "px";
}

/**
 * useFloating takes a part's box (float) while shown is true: the box and its
 * button are the part's own, in its markup, and f.close is how the part is
 * asked to close it. What it returns places the box again, as float's place.
 */
export function useFloating(shown: boolean, f: Floating): (page?: boolean) => void {
  const now = useRef(f);
  now.current = f;
  const taken = useRef<Floated | null>(null);
  // in the drawing that shows the box, so that an Escape or a click right after the one that opened it finds it
  useLayoutEffect(() => {
    if (!shown) return;
    const floated = float({
      button: () => now.current.button(),
      box: () => now.current.box(),
      scroll: () => now.current.scroll?.(),
      close: () => now.current.close(),
      held: () => !!now.current.held?.(),
      stays: () => !!now.current.stays?.(),
      back: now.current.back && (() => now.current.back?.()),
      leave: now.current.leave,
      under: now.current.under,
      align: now.current.align,
      above: now.current.above,
      whole: now.current.whole,
      placed: (covering) => now.current.placed?.(covering),
    });
    taken.current = floated;
    return () => {
      taken.current = null;
      floated.off();
    };
  }, [shown]);
  return (page) => taken.current?.place(page);
}

/** Counts the popups made, so that each has an id of its own for the page's life. */
let made = 0;

/**
 * usePopup is a floating box with its state, for a part whose own button
 * opens it: its id, prefix and a number, whether it is open, toggle for the
 * button, close for its actions, and place, as useFloating's. While held, the
 * button does not close it.
 */
export function usePopup(prefix: string, opts: Omit<Floating, "close">): {
  id: string;
  open: boolean;
  toggle: () => void;
  close: () => void;
  place: (page?: boolean) => void;
} {
  const [id] = useState(() => prefix + "-" + ++made);
  const [open, setOpen] = useState(false);
  const close = () => setOpen(false);
  const place = useFloating(open, { ...opts, close });
  const toggle = () => {
    if (!(open && opts.held?.())) setOpen(!open);
  };
  return { id, open, toggle, close, place };
}
