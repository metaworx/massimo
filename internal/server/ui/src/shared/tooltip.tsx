// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/tooltip.tsx
 *
 * The tooltip of every icon-only button (AP UiCleanup, Block 9; D83-B,
 * D114-A): one box that shows the text of an element's data-tip, which
 * IconButton, iconButton of components.js and a menu's icon summary
 * (Dropdown's icon) set, to the button's own title where it has one, else its
 * name. It listens on the document, so that a button of the plain scripts and
 * one of Preact are served alike, and it has no region: mountTooltip is
 * called once by each page's entry point.
 *
 * It shows on hover, HOVER_MS after a real move of the mouse onto the
 * button (the page scrolling under a still mouse moves nothing), at once on
 * keyboard focus (:focus-visible), and on touch after a hold of HOLD_MS,
 * the release of a hold that showed it not pressing the button. A hover's
 * tip can be hovered (WCAG 1.4.13): it takes the pointer and stays while
 * the mouse is on it or in the gap between it and its button, and a press
 * on it presses nothing and takes it away, so that a second press reaches
 * what it covered (AP PageLeftovers, D6-D). It goes on
 * leaving, blur, Escape (which it does not take: a menu closes by it as it
 * did), a press, a scroll that moves the button and a resize. Its box is
 * aria-hidden: the button's own accessible name is what a screen reader reads,
 * and a title worded otherwise than the name stays its description
 * (aria-description).
 *
 * The focus that a menu gives back to its button as Escape closes it is
 * :focus-visible, but it is no arrival of the keyboard at the button: after an
 * Escape no tip shows for a focus until the next key, a press or Escape's
 * release (a flag cleared by those events, never by a time, which the tests'
 * paused clock would not run). On a touch screen, a finger down on a button
 * with a tip keeps the browser's own long press away (the context menu of
 * Android 12+, which comes at about 400 ms, before the hold's 500 ms, and
 * cancels the touch), and style.css lets no callout or selection start on it.
 *
 * Its place is popup.ts's: above the button and centred on it, kept inside
 * the window's sides, and under the button where there is no room above (a
 * header's). In a modal dialog the box lies in that dialog, as showBubble's
 * bubble does, or it would lie under it.
 *
 * Why it is neither Tip, useTipOn nor Float: those are click-open boxes in the
 * popup stack, one open at a time, which close the menus and count for the
 * app's Back, and which the button's own press opens. A tooltip is none of
 * these: it must neither close an open menu nor be one thing more for Back to
 * close, and it opens without a press. It takes popup.ts's placing (across)
 * and nothing of its stack.
 */

import { signal } from "@preact/signals";
import { render } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { across, modalOf } from "./popup";

/** How long the mouse rests on a button before its tip shows, in ms. */
const HOVER_MS = 400;

/** How long a finger holds on a button before its tip shows, in ms. */
const HOLD_MS = 500;

/** How far a finger may move during a hold, in px, before it is a scroll or a drag and not a hold. */
const SLOP = 10;

/** What shows the tip: the mouse, the keyboard's focus or a held finger. */
type How = "hover" | "focus" | "touch";

/** The tip that is shown: its button, its text and what showed it. */
interface Shown {
  el: HTMLElement;
  text: string;
  how: How;
}

/** The tip shown, null for none. */
const shown = signal<Shown | null>(null);

/** The element that holds the box, in the page's body or in the modal dialog of the button shown. */
let host: HTMLElement | null = null;

/** The timer of a hover to come and the button it is for, and the timer of a hold. */
let hoverTimer = 0;
let pending: HTMLElement | null = null;
let holdTimer = 0;

/** Where a finger went down, for a hold. */
let touch: { x: number; y: number } | null = null;

/** The button with a tip that a finger is down on, until it is lifted or its hold has shown the tip (then held is the one): the browser's long-press menu is kept from it. */
let down: HTMLElement | null = null;

/** Whether an Escape has been pressed and not yet released or followed by another key or a press: the focus a menu gives back to its button as it closes is no arrival of the keyboard. */
let quiet = false;

/** The button whose click, the release of a hold that showed its tip, is not a press. */
let held: HTMLElement | null = null;

/** Where the button was when the tip was last placed, for a scroll that moves it. */
let at: DOMRect | null = null;

/** What watches the page while a tip shows, for a button that goes or changes. */
let watch: MutationObserver | null = null;

/** tipOf is the element with a tip that a target is, or is in, if it has a text. */
function tipOf(target: EventTarget | null): HTMLElement | null {
  const el = target instanceof Element ? target.closest<HTMLElement>("[data-tip]") : null;
  return el?.dataset.tip ? el : null;
}

/** Tooltip draws the tip shown, placed in a layout effect, before it is first painted. */
function Tooltip() {
  const tip = shown.value;
  const box = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    if (!tip || !box.current || !host) return;
    const where = modalOf(tip.el) || document.body;
    if (host.parentNode !== where) where.append(host);
    across(box.current, tip.el, true, "center", true);
    at = tip.el.getBoundingClientRect();
  });
  if (!tip) return null;
  return <div ref={box} id="tooltip" class={"tooltip" + (tip.how === "hover" ? " hover" : "")} role="tooltip" aria-hidden="true">{tip.text}</div>;
}

/** drawn says whether a button can be seen: it has a box and is not in a closed fold's body (which keeps its boxes but is not drawn; the fold's summary is, and a button in it). */
function drawn(el: HTMLElement): boolean {
  if (!el.getClientRects().length) return false;
  for (let d = el.closest("details"); d; d = d.parentElement?.closest("details") ?? null) {
    if (!d.open && !d.querySelector(":scope > summary")?.contains(el)) return false;
  }
  return true;
}

/** show shows the tip of a button, one that is hidden has none. */
function show(el: HTMLElement, how: How): void {
  const text = el.dataset.tip;
  if (!text || !drawn(el)) return;
  shown.value = { el, text, how };
  watch ??= new MutationObserver(changed);
  watch.observe(document.documentElement, { subtree: true, childList: true, attributes: true, attributeFilter: ["data-tip", "hidden", "class", "style", "open"] });
}

/** hide takes the tip away and cancels any that is to come. */
function hide(): void {
  clearTimeout(hoverTimer);
  clearTimeout(holdTimer);
  hoverTimer = 0;
  holdTimer = 0;
  pending = null;
  touch = null;
  down = null;
  watch?.disconnect();
  at = null;
  if (shown.value) shown.value = null;
}

/** changed follows the page while a tip shows: gone with a button that goes or hides, its text new where the button's changed, its place new where the button moved. */
function changed(): void {
  const tip = shown.value;
  if (!tip) return;
  if (!tip.el.isConnected || !drawn(tip.el) || !tip.el.dataset.tip) {
    hide();
    return;
  }
  if (tip.el.dataset.tip !== tip.text) shown.value = { ...tip, text: tip.el.dataset.tip };
  else if (at && moved(tip.el)) shown.value = { ...tip };
}

/** moved says whether a button is not where the tip was placed for it. */
function moved(el: HTMLElement): boolean {
  const r = el.getBoundingClientRect();
  return !at || Math.abs(r.left - at.left) >= 0.5 || Math.abs(r.top - at.top) >= 0.5;
}

/** onTip says whether a target is in the tip's box, which takes the pointer only where the mouse showed it. */
function onTip(target: EventTarget | null): boolean {
  return !!host && target instanceof Node && host.contains(target);
}

/** inGap says whether the mouse is between the tip's box and its button: between the two edges that face each other, across the width of both, with 1 px of play. */
function inGap(ev: PointerEvent, button: HTMLElement): boolean {
  const box = host?.firstElementChild?.getBoundingClientRect();
  if (!box) return false;
  const b = button.getBoundingClientRect();
  const [top, bottom] = box.bottom <= b.top ? [box.bottom, b.top] : [b.bottom, box.top];
  return ev.clientY >= top - 1 && ev.clientY <= bottom + 1 && ev.clientX >= Math.min(box.left, b.left) - 1 && ev.clientX <= Math.max(box.right, b.right) + 1;
}

/** A real move of the mouse: onto a button with a tip, which shows after HOVER_MS; off it and off its tip, which takes the tip away. */
function mouseMoved(ev: PointerEvent): void {
  if (ev.pointerType !== "mouse") return;
  const el = tipOf(ev.target);
  const now = shown.value;
  // on a hover's tip, or on the way to it, the tip stays; another button with a tip takes over
  if (now?.how === "hover" && (onTip(ev.target) || (!el && inGap(ev, now.el)))) {
    clearTimeout(hoverTimer);
    pending = null;
    return;
  }
  if (el === (now?.el ?? pending)) return;
  if (!el) {
    // off a button: the tip of a hover goes, and one to come; the keyboard's and a held finger's stay
    clearTimeout(hoverTimer);
    pending = null;
    if (now?.how === "hover") hide();
    return;
  }
  hide();
  pending = el;
  hoverTimer = window.setTimeout(() => {
    pending = null;
    if (el.isConnected) show(el, "hover");
  }, HOVER_MS);
}

/** A press: it takes the tip away, but on the tip itself, which its click takes away (clicked); a finger down on a button with a tip starts its hold. */
function pressed(ev: PointerEvent): void {
  if (onTip(ev.target)) return; // gone between press and release, the click could reach the page
  hide();
  held = null;
  quiet = false;
  if (ev.pointerType !== "touch") return;
  const el = tipOf(ev.target);
  if (!el) return;
  touch = { x: ev.clientX, y: ev.clientY };
  down = el;
  holdTimer = window.setTimeout(() => {
    touch = null;
    down = null;
    if (!el.isConnected) return;
    held = el;
    show(el, "touch");
  }, HOLD_MS);
}

/** A finger that moves farther than a hold allows is a scroll or a drag. */
function dragged(ev: PointerEvent): void {
  if (ev.pointerType !== "touch" || !touch) return;
  if (Math.hypot(ev.clientX - touch.x, ev.clientY - touch.y) > SLOP) {
    clearTimeout(holdTimer);
    holdTimer = 0;
    touch = null;
  }
}

/** A finger lifted, or taken away by the system, before its hold ended. */
function lifted(ev: PointerEvent): void {
  if (ev.pointerType !== "touch") return;
  clearTimeout(holdTimer);
  holdTimer = 0;
  touch = null;
  down = null;
}

/** A click on the tip, and the click that ends a hold that showed one, presses nothing. */
function clicked(ev: MouseEvent): void {
  if (onTip(ev.target)) {
    // before the popups' click outside; the tip goes, and the next press reaches what it covered
    ev.preventDefault();
    ev.stopPropagation();
    hide();
    return;
  }
  if (!held) return;
  const was = held;
  held = null;
  if (!ev.detail || !was.contains(ev.target as Node)) return;
  ev.preventDefault();
  ev.stopPropagation();
}

/** The keyboard's focus on a button with a tip, where it shows a focus ring: the tip at once. */
function focusedIn(ev: FocusEvent): void {
  const el = tipOf(ev.target);
  if (quiet || !el || !(ev.target as Element).matches(":focus-visible")) return;
  hide();
  show(el, "focus");
}

/** The focus leaving the button whose tip shows. */
function focusedOut(ev: FocusEvent): void {
  const el = tipOf(ev.target);
  if (el && el === (shown.value?.el ?? pending)) hide();
}

/** Escape, and a press of a key that presses a button, take the tip away; the key goes on, to whatever it is for. */
function keyed(ev: KeyboardEvent): void {
  held = null;
  quiet = ev.key === "Escape";
  if (ev.key === "Escape" || ev.key === "Enter" || ev.key === " ") hide();
}

/** Escape's release ends the quiet that its focus return, in the same keydown, was met with. */
function released(ev: KeyboardEvent): void {
  if (ev.key === "Escape") quiet = false;
}

/** A scroll that has moved the button takes its tip away, or, under the keyboard's focus, which may have scrolled it into view, places it again; one that moves nothing leaves it. */
function scrolled(): void {
  clearTimeout(hoverTimer);
  hoverTimer = 0;
  pending = null;
  const tip = shown.value;
  if (!tip || !moved(tip.el)) return;
  if (tip.how === "focus") shown.value = { ...tip };
  else hide();
}

/** A mouse pressed on the tip leaves the focus where it is. */
function mouseDown(ev: MouseEvent): void {
  if (onTip(ev.target)) ev.preventDefault();
}

/** A long press on a button with a tip is no request for the browser's menu: while a finger is down on it and once its hold has shown the tip. */
function menued(ev: Event): void {
  if (held || (down && down.contains(ev.target as Node))) ev.preventDefault();
}

/** The mouse leaving the window. */
function left(ev: MouseEvent): void {
  if (!ev.relatedTarget && shown.value?.how !== "focus") hide();
}

let mounted = false;

/** mountTooltip makes the tooltip of the page, once: its box's place and its listeners on the window. */
export function mountTooltip(): void {
  if (mounted) return;
  mounted = true;
  host = document.createElement("div");
  host.id = "tooltip-host";
  host.className = "tooltip-host";
  document.body.append(host);
  render(<Tooltip />, host);
  // on the way down, before any listener of the page's, which may stop an event
  const on = (type: string, fn: (ev: never) => void) => window.addEventListener(type, fn as EventListener, { capture: true, passive: true });
  on("pointermove", mouseMoved);
  on("pointermove", dragged);
  on("pointerdown", pressed);
  on("pointerup", lifted);
  on("pointercancel", lifted);
  on("focusin", focusedIn);
  on("focusout", focusedOut);
  on("keydown", keyed);
  on("keyup", released);
  on("scroll", scrolled);
  on("mouseout", left);
  // the click of a hold's release and on the tip, the tip's focus move and the menu are stopped, which a passive listener cannot do
  window.addEventListener("click", clicked, true);
  window.addEventListener("mousedown", mouseDown, true);
  window.addEventListener("contextmenu", menued, true);
  window.addEventListener("resize", hide);
  window.addEventListener("blur", hide);
}
