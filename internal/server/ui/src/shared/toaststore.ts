// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toaststore.ts
 *
 * The messages at the page's foot, apart from the handle that names one
 * (toast.ts) and the parts that draw them (toasts.tsx, toastcard.tsx) (AP
 * UiCleanup, D85-A): the list, oldest first, as a signal; how long each
 * stays (timeOf) with the time its countdown keeps (countdown.ts); a
 * message put again under its key; taking one, or many, away; and the
 * hold of every time, the UI tests' (held_timers).
 *
 * A message's text is a string, shown as written, or the parts of a
 * translated text with its tags (tTags of i18n.js): no text is read for
 * tags here.
 */

import { signal } from "@preact/signals";
import { Countdown } from "./countdown";
import { autoMs, msOf } from "./time";
import { timesOut, type ToastKind } from "./toastkinds";

/** A part of a text with tags (tTags of i18n.js): a string, a tag around parts, or a line break. */
export type TagPart = string | { tag: "b" | "i" | "code"; parts: TagPart[] } | { tag: "br" };

/** A message's text: a string, shown as written, or the parts of a text with tags. */
export type MessageText = string | TagPart[];

/** A button of a message: it does run, and the message is answered. */
export interface ToastButton {
  label: string;
  run: () => void;
}

/** A link of a message, opened in a tab of its own; the message stays. */
export interface ToastLink {
  label: string;
  href: string;
}

/** What a message says. */
export interface Message {
  text: MessageText;
  title?: string;
  kind: ToastKind;
  buttons: ToastButton[];
  links: ToastLink[];
}

/**
 * Where a message is: a preview above the pile or in the pile, shown or
 * hidden behind it, waiting for room, or gone. The list without a pile
 * shows a message as a preview until it is gone.
 */
export type ToastState = "waiting" | "preview" | "pileHidden" | "pileVisible" | "gone";

/**
 * Why a message is gone: closed by its ×, its time over, answered by a
 * button, cancelled by what showed it, or cleared with others.
 */
export type ToastEnd = "closed" | "timedOut" | "answered" | "cancelled" | "cleared";

/** A message of the list. */
export interface ToastEntry {
  readonly id: number;
  /** A message put under the same key again takes this one's place. */
  readonly key?: string;
  message: Message;
  /** When it was added, or last put under its key, in ms (Date.now). */
  startTime: number;
  /** How long it stays, in ms, 0 until closed (timeOf). */
  time: number;
  state: ToastState;
  readonly clock: Countdown;
  /** The control used last when it was added, which gets the focus back where there is nothing else to give it to. */
  readonly from: HTMLElement | null;
  /** Lets go of the hold of every time (holdMessages), where one is on. */
  thaw?: () => void;
  readonly done: Promise<ToastEnd>;
  /** Resolves done. */
  readonly resolve: (why: ToastEnd) => void;
}

/** The messages, the oldest first. */
export const messages = signal<readonly ToastEntry[]>([]);

/** Whether every message stays until closed, as the user chose; false until the web page says where to read it (stayHost). */
let stays: () => boolean = () => false;

/** stayHost registers where the user's "Messages stay until closed" is read (the web page's index.ts). */
export function stayHost(read: () => boolean): void {
  stays = read;
}

/** plainText is a message's text without its tags, br as given ("\n" for a copy, "" for its reading time). */
export function plainText(text: MessageText, br: string): string {
  if (typeof text === "string") return text;
  return text.map((p) => (typeof p === "string" ? p : p.tag === "br" ? br : plainText(p.parts, br))).join("");
}

/**
 * timeOf is how long a message stays, in ms, 0 until closed: with
 * "Messages stay until closed" every message stays; else timeout says,
 * -1 the reading time, 0 until closed; left out, its kind says: an error
 * and a question stay, the others their reading time. The reading time is
 * that of the title, the text and the links.
 */
function timeOf(m: Message, timeout: number | undefined): number {
  if (stays()) return 0;
  const read = (m.title ?? "") + plainText(m.text, "") + m.links.map((l) => l.label).join("");
  if (timeout === undefined) return timesOut(m.kind) ? autoMs(read) : 0;
  return msOf(timeout, read);
}

/** How many messages were added, each numbered. */
let added = 0;
/** Whether every time is held (holdMessages). */
let frozen = false;

/**
 * addMessage adds message to the list, or puts it in the place of the one
 * of key, its time started anew; timeout as timeOf's, from as ToastEntry's.
 */
export function addMessage(message: Message, { key, timeout, from }: { key?: string; timeout?: number; from: HTMLElement | null }): ToastEntry {
  const same = key === undefined ? undefined : messages.peek().find((e) => e.key === key);
  if (same) {
    same.message = message;
    same.startTime = Date.now();
    same.time = timeOf(message, timeout);
    same.clock.restart(same.time);
    messages.value = [...messages.peek()];
    return same;
  }
  let resolve: (why: ToastEnd) => void = () => {};
  const done = new Promise<ToastEnd>((r) => {
    resolve = r;
  });
  const entry: ToastEntry = {
    id: ++added,
    key,
    message,
    startTime: Date.now(),
    time: timeOf(message, timeout),
    state: "preview",
    clock: new Countdown(() => removeMessage(entry, "timedOut")),
    from,
    done,
    resolve,
  };
  if (frozen) entry.thaw = entry.clock.hold();
  entry.clock.restart(entry.time);
  messages.value = [...messages.peek(), entry];
  return entry;
}

/** removeMessage takes entry away for why; nothing for one gone already. */
export function removeMessage(entry: ToastEntry, why: ToastEnd): void {
  if (entry.state === "gone") return;
  entry.state = "gone";
  entry.clock.stop();
  messages.value = messages.peek().filter((e) => e !== entry);
  entry.resolve(why);
}

/**
 * clearMessages takes away the messages that have a time, which would go by
 * themselves, so that one that stays until closed (an error, a question, a
 * "Cube offline") is not lost; with all, every message.
 */
export function clearMessages(all = false): void {
  for (const e of messages.peek()) if (all || e.time) removeMessage(e, "cleared");
}

/** holdMessages holds the time of every message, one added later too, until what it returns is called; the UI tests' (held_timers). */
export function holdMessages(): () => void {
  if (frozen) throw new Error("the messages' times are held already");
  frozen = true;
  for (const e of messages.peek()) e.thaw = e.clock.hold();
  return () => {
    frozen = false;
    for (const e of messages.peek()) e.thaw?.();
  };
}
