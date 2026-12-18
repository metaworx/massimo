// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastinput.ts
 *
 * What the user's hands and the keyboard are doing, as far as the messages at
 * the page's foot need to know (AP UiCleanup, Block 10): where the mouse is
 * and when it last really moved, which node has the focus and since when,
 * and which element each finger on the column rests on. The column holds the
 * cards these are on (toaststore.ts, "holding"); a card that merely slides
 * under a mouse at rest is no hover, so a position counts only from a real
 * movement, and a pointer or a focus that rests holds for HOLD_MOST_MS at
 * most (D115-A). The listeners are the document's, added once, at the first
 * message.
 */

import { HOLD_MOST_MS } from "./toastconst";

/** Where the mouse is, while it is over the window, in the window's coordinates. */
let mouse: { x: number; y: number } | null = null;
/** When the mouse last moved or pressed, and when anything of the user's last moved the pointer or the focus or pressed a key (performance.now). */
let stirred = -1e9;
let used = -1e9;
/** The element each finger down on the column rests on, by the finger's id. */
const fingers = new Map<number, Element>();
/** The kind of pointer that pressed last ("mouse", "touch", "pen"), and when. */
let pressed = "";
let pressedAt = -1e9;

/** pointing is where the mouse is, while it has moved within HOLD_MOST_MS; null for none. */
export function pointing(): { x: number; y: number } | null {
  return performance.now() - stirred < HOLD_MOST_MS ? mouse : null;
}

/** sinceMouse is how long ago the mouse last moved or pressed, in ms. */
export function sinceMouse(): number {
  return performance.now() - stirred;
}

/** focusedNode is the node that has the focus, while the keyboard or a pointer has been used within HOLD_MOST_MS; null for none. */
export function focusedNode(): Element | null {
  const at = document.activeElement;
  return at && at !== document.body && performance.now() - used < HOLD_MOST_MS ? at : null;
}

/** touching are the elements the fingers on the column rest on. */
export function touching(): Element[] {
  return [...fingers.values()];
}

/** stir notes the user's own use of the column's mouse and focus, as a card that scrolls its text does. */
export function stir(): void {
  stirred = used = performance.now();
}

/**
 * touchMenu says whether a context menu (contextmenu) is the long press of a
 * finger or a pen, which a card of the messages does not give (AP UiCleanup,
 * D97-A): not one of a mouse, not one the keyboard asks for, and not one on a
 * link, where the browser's own menu is of use.
 */
export function touchMenu(ev: MouseEvent): boolean {
  if ((ev.target as Element | null)?.closest?.("a")) return false;
  const type = (ev as PointerEvent).pointerType;
  if (type === "touch" || type === "pen") return true;
  if (type === "mouse") return false;
  // a browser that does not say: the last press was a finger's or a pen's, and is still down or was lately
  return (pressed === "touch" || pressed === "pen") && (fingers.size > 0 || performance.now() - pressedAt < 3000);
}

/** Only a real movement counts: cards that slide under a mouse at rest do not. */
function noted(e: PointerEvent, down: boolean): void {
  if (down) {
    pressed = e.pointerType;
    pressedAt = performance.now();
  }
  const moved = !mouse || mouse.x !== e.clientX || mouse.y !== e.clientY;
  if (e.pointerType !== "mouse") {
    used = performance.now();
    return;
  }
  if (moved || down) stirred = used = performance.now();
  mouse = { x: e.clientX, y: e.clientY };
}

let started = false;

/** startInput listens to the document, once. */
export function startInput(): void {
  if (started) return;
  started = true;
  addEventListener("pointermove", (e) => noted(e, false), true);
  addEventListener("pointerdown", (e) => noted(e, true), true);
  addEventListener("keydown", () => {
    used = performance.now();
  }, true);
  addEventListener("focusin", () => {
    used = performance.now();
  }, true);
  document.documentElement.addEventListener("pointerleave", (e) => {
    if (e.pointerType === "mouse") mouse = null;
  });
  // touch events, not pointer events: they go on while the finger scrolls
  document.addEventListener("touchstart", (e) => {
    if (e.touches.length === e.changedTouches.length) fingers.clear(); // the first finger down
    for (const finger of e.changedTouches) {
      const el = finger.target instanceof Element ? finger.target : null;
      if (el?.closest(".toasts")) fingers.set(finger.identifier, el);
    }
  }, { capture: true, passive: true });
  for (const end of ["touchend", "touchcancel"]) {
    addEventListener(end, (e) => {
      for (const finger of (e as TouchEvent).changedTouches) fingers.delete(finger.identifier);
    }, { capture: true, passive: true });
  }
}
