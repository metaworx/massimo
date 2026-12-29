// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/plain/components.d.ts
 *
 * The globals of the plain script ui/components.js that the parts call:
 * the signs' drawings, the blink of a mark, a menu that drops down with
 * its arrow keys, the clipboard, the bubble of a short text, the result
 * line of an action, a button busy while it sends and a message at the
 * page's foot. The builders of elements stay out: a part draws its own,
 * but for the few of them that a moved section of the connect page
 * (src/connect/, AP AppPages v2.1, Block 23) still calls: elem, textEl,
 * button, clear, setOff, setBusy and the copy builders (copyable, copyLabel, copyIcon, copyEl), and the OPAQUE client of the
 * shared sign-in code (opaqueModule, keyStretching, NO_KE3).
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
  /** Makes the calls of showToast and clearToasts kept until the parts were there. */
  function toastsReady(): void;
  /** Removes every child of an element. */
  function clear(el: Element): void;
  /** An element of a tag with a text and a class. */
  function textEl<K extends keyof HTMLElementTagNameMap>(tag: K, text: string, cls?: string): HTMLElementTagNameMap[K];
  /** An element of a tag with a class and children (elements, or strings, which become text). */
  function elem<K extends keyof HTMLElementTagNameMap>(tag: K, cls?: string, ...children: (Node | string)[]): HTMLElementTagNameMap[K];
  /** The options of a button: a string is the class; an object gives cls, aria (the accessible name), title and, for an icon-only button, icon. */
  type ButtonOpts = string | { cls?: string; aria?: string; title?: string; icon?: boolean };
  /** A type=button with a text, its options and a click handler. */
  function button(label: string, opts?: ButtonOpts, onClick?: (ev: MouseEvent) => void): HTMLButtonElement;
  /** Marks a button as sending, or ends that: off, with a spinner and aria-busy while on; no button does nothing. */
  function setBusy(btn: HTMLElement | null, on: boolean): void;
  /** Makes an element copy what get() returns on a click, Enter or Space, named by label (with foot, the bubble at the window's foot); the element. */
  function copyable<E extends HTMLElement>(el: E, get: () => string, label: string, opts?: { foot?: boolean }): E;
  /** Names a copyable element: what it copies, for a screen reader and as its tooltip. */
  function copyLabel(el: HTMLElement | null, label: string): void;
  /** A small button with the copy icon that copies what get() returns; label names what it copies. */
  function copyIcon(get: () => string, label: string, opts?: { foot?: boolean }): HTMLElement;
  /** A text that copies itself, as a mono span, and with icon a copy icon after it; label names what. */
  function copyEl(text: string, opts?: { label?: string; icon?: boolean; cls?: string }): HTMLElement;
  /** Turns a button off or on; a busy one keeps turning, and is off or on as set here once its request has answered. */
  function setOff(btn: HTMLElement | null, off: boolean): void;
  /** The vendored OPAQUE client (ui/vendor/opaque.js), loaded when first needed. */
  interface OpaqueClient {
    client: {
      startRegistration(p: { password: string }): { clientRegistrationState: string; registrationRequest: string };
      finishRegistration(p: { clientRegistrationState: string; registrationResponse: string; password: string; keyStretching: unknown }): { registrationRecord: string };
      startLogin(p: { password: string }): { clientLoginState: string; startLoginRequest: string };
      finishLogin(p: { clientLoginState: string; loginResponse: string; password: string; keyStretching: unknown }): { finishLoginRequest: string } | undefined | null;
    };
  }
  function opaqueModule(): Promise<OpaqueClient>;
  /** The argon2id a record asks for ("m=19456,t=2,p=1"), in the client's terms. */
  function keyStretching(ksf: string | undefined): unknown;
  /** A KE3 the server refuses as a wrong password, which ends a sign-in whose answer the password did not open. */
  const NO_KE3: string;
  /** Saves a blob as a file of the name given. */
  function downloadBlob(name: string, blob: Blob): void;
}

export {};
