// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/plain/components.d.ts
 *
 * The globals of the plain script ui/components.js that the parts call:
 * the signs' drawings, the blink of a mark, a menu that drops down with
 * its arrow keys, the clipboard, the bubble of a short text, the result
 * line of an action, a button busy while it sends and a message at the
 * page's foot. The builders of elements stay out: a part draws its own.
 */

import type { MessageText, ToastHandle, ToastOptions } from "../shared/toast";

declare global {
  /** How long the check on a form's Save stays shown, in ms. */
  const RESULT_FADE_MS: number;
  /** A kind's sign: its icon where all is well, else its base and the mark of a state. */
  interface SignDrawing {
    icon: string;
    base?: string;
    warn?: string;
    bad?: string;
  }
  /** The drawing of the window or the radio the person chose: the window's closed type icon, and the sign. */
  function iconChoice(kind: "window" | "radio"): { type?: string; sign: SignDrawing };
  /** The sign of a kind of SIGNS, or of the person's choice for the window and the radio. */
  function signOf(kind: string): SignDrawing;
  /** The state a badge's kind stands for, where a mark shows it: "warn" or "bad". */
  function badgeState(kind: string): "warn" | "bad" | undefined;
  /** Starts a mark's blinking where the mark of this key was first drawn. */
  function keepBlink(use: Element, key?: string): void;
  /**
   * Gives a details.menu the arrow keys of a menu button, its items those shown that match selector: closed, ArrowDown and
   * Alt+ArrowDown on its summary open it, a choice's (choice) Alt+ArrowUp and F4 too, the list placed by place, the focus
   * on a choice's current item, else the first; open, the arrow keys move the focus between them, a list, a field or a
   * radio button in the menu keeping its own.
   */
  function menuArrows(details: HTMLDetailsElement, selector: string, choice: boolean, place: (details: HTMLDetailsElement) => void): void;
  /** Puts text on the clipboard; whether it did. */
  function copyText(text: string): Promise<boolean>;
  /** Says in a bubble above el, or with el null at the window's foot, and to a screen reader, that something was copied, or that it could not be. */
  function copied(el: HTMLElement | null, ok: boolean): void;
  /**
   * Shows text for a moment (ms, 1.4 s by default) in a bubble above ctrl, or below it where the window
   * has no room above, or at the window's bottom centre without one; said once to a screen reader.
   */
  function showBubble(text: string, ctrl?: HTMLElement | null, opts?: { ms?: number }): void;
  /**
   * Says how an action went in a message element, as a result line (shared/result.tsx): a success has a × and goes by itself,
   * an error has a × and stays, a state (a read that failed, a hint under a field) has neither; from is the control that
   * caused it, which the × gives the focus back to, the one last used where it is not given (a function finds it when the × is pressed, for
   * a control that is drawn after the line or in place of the one that was pressed, as an Outcome's `from` may be); plain is a state's neutral
   * line, with neither the green nor the red of a result; no text hides it. It returns what takes this text back, and only while the line
   * still says it: a failed save's line is taken back by a later save of the same thing that works, and never another message the line has
   * been given meanwhile, nor a line the × or its time has closed.
   */
  function showResult(el: HTMLElement, text: string, ok?: boolean, state?: boolean, from?: HTMLElement | null | (() => HTMLElement | null), plain?: boolean): () => void;
  /** Takes back the line of el where it says a state, as a read that worked does; a result is not taken back. */
  function takeBackState(el: HTMLElement): void;
  /** Takes back every line showResult shows, a success, an error or a state, for a user who is gone. */
  function forgetLines(): void;
  /** Lets go of the line of el, an element that leaves the page: its part is unmounted and the page's lists forget it. */
  function dropResult(el: HTMLElement): void;
  /** Runs fn, which sends a request, with btn busy; nothing while it is busy. */
  function whileBusy<T>(btn: HTMLElement | null, fn: () => Promise<T>): Promise<T | undefined>;
  /** Shows a message at the page's foot (shared/toast.ts), and returns its handle. */
  function showToast(text: MessageText, opts?: ToastOptions): ToastHandle;
  /** Makes the calls of showToast and hideToast kept until the parts were there. */
  function toastsReady(): void;
  /** Saves a blob as a file of the name given. */
  function downloadBlob(name: string, blob: Blob): void;
}

export {};
