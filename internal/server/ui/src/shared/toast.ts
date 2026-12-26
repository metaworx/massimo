// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toast.ts
 *
 * A message at the page's foot (AP UiCleanup, D85-A): createToast adds one
 * and returns its handle. The plain scripts reach it as showToast of
 * components.js, which the parts call too; MassimoParts.toast is what both
 * go through (toastParts). The list itself is toaststore.ts', its drawing
 * toasts.tsx'.
 */

import { lastUsed } from "./result";
import { DURATIONS, FRACTIONS } from "./toastconst";
import { kindOf, type ToastKind } from "./toastkinds";
import {
  addMessage, clearMessages, holdMessages, inspect, removeMessage,
  type Message, type MessageText, type ToastButton, type ToastEnd, type ToastEntry, type ToastLink, type ToastState,
} from "./toaststore";

export type { MessageText, ToastButton, ToastEnd, ToastLink, ToastState };

/** What a message takes besides its text. */
export interface ToastOptions {
  title?: string;
  /** "info" where not given; a message with a button is a question whatever is given here. */
  kind?: ToastKind;
  /** Buttons, two at most by convention: each does its own thing and takes the message away. */
  buttons?: ToastButton[];
  /** Links, which open and leave the message. */
  links?: ToastLink[];
  /** A message of a key already shown takes that one's place, its time started anew, instead of a second. */
  key?: string;
  /**
   * 0 it stays until closed, -1 its reading time, any other number the milliseconds; left out, as its kind.
   * "Messages stay until closed" goes before whatever is given.
   */
  timeout?: number;
}

/** A message shown, as what showed it holds it. */
export interface ToastHandle {
  readonly id: number;
  readonly key?: string;
  readonly state: ToastState;
  /** When it was added, or last put under its key, in ms (Date.now). */
  readonly startTime: number;
  /** How long its time has run, in ms. */
  readonly elapsed: number;
  /** Takes it away; nothing for one gone already. */
  cancel(): void;
  /**
   * Not built yet (UiCleanup.D85-A): it throws. Cancel, and create anew,
   * or create under the same key.
   */
  replace(text: MessageText, opts?: ToastOptions): never;
  /** Resolves once it is gone, with why. */
  readonly done: Promise<ToastEnd>;
}

function handleOf(entry: ToastEntry): ToastHandle {
  return {
    get id() {
      return entry.id;
    },
    get key() {
      return entry.key;
    },
    get state() {
      return entry.state;
    },
    get startTime() {
      return entry.startTime;
    },
    get elapsed() {
      return entry.elapsed;
    },
    cancel: () => removeMessage(entry, "cancelled"),
    replace: () => {
      throw new Error("toast.replace is not built yet (AP UiCleanup, D85-A): cancel() and create anew, or create under the same key");
    },
    done: entry.done,
  };
}

/** createToast shows text at the page's foot, with opts, and returns its handle. */
export function createToast(text: MessageText, opts: ToastOptions = {}): ToastHandle {
  const buttons = opts.buttons ?? [];
  const message: Message = {
    text,
    title: opts.title,
    kind: buttons.length ? "question" : kindOf(opts.kind),
    buttons,
    links: opts.links ?? [],
  };
  return handleOf(addMessage(message, { key: opts.key, timeout: opts.timeout, from: lastUsed() }));
}

/**
 * What MassimoParts.toast is: create a message; clear those that have a time,
 * or all; hold every time, look at what the column holds (inspect) and set the
 * fractions (FRACTIONS, UiCleanup.D81-A) and read the durations (DURATIONS,
 * which the style sheet takes from the column's custom properties),
 * the last four for the UI tests.
 */
export const toastParts = { create: createToast, clear: clearMessages, hold: holdMessages, inspect, fractions: FRACTIONS, durations: DURATIONS };

/** The type of MassimoParts.toast. */
export type ToastPart = typeof toastParts;
