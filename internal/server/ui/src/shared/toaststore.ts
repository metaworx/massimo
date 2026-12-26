// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toaststore.ts
 *
 * The messages at the page's foot, apart from the handle that names one
 * (toast.ts) and the parts that draw them (toasts.tsx, toastcard.tsx,
 * pilefront.tsx, toastbar.tsx) (AP UiCleanup, D85-A, Block 10): the queue,
 * the plan of times, settling, seating, arranging and the height limit.
 *
 * A message is in one of five states: waiting (arrived, without room until a
 * held card is let go, or not yet drawn), preview (shown in full above the
 * pile), pileVisible (the pile's front card), pileHidden (behind it) and
 * gone. The pile is a queue; its front card is the one with the lowest
 * place in it, and a card that becomes the front restarts at its full time.
 *
 * The plan (plan) is the one place that says which time runs: a preview
 * that is bound for the pile runs its own 5 s from its arrival, the lowest
 * preview of those that will be gone counts its full time, and the front
 * card waits for it (UiCleanup.D79-A, UiCleanup.D91-A);
 * a card's own time runs only while it is seen and not held,
 * hidden cards and waiting arrivals count nothing, and no time runs while a
 * card moves, and none while the help is open (UiCleanup.D90-A, setHelp):
 * the store knows its own moves (moveUntil) and the ticker counts when all
 * rested at its two last ticks.
 *
 * A move the page makes by itself guards the cards that moved (their buttons
 * do nothing and look dimmed for a moment), the user's own close shields
 * what comes into its place, and the ladder's cards fall only once the
 * leaving card has gone a part of its way (FRACTIONS). Where the cards
 * stand is toastlayout.ts's; this file keeps the facts and the state, and
 * the parts draw them (toasts.tsx writes each card's place).
 *
 * A message's text is a string, shown as written, or the parts of a
 * translated text with its tags (tTags of i18n.js): no text is read for
 * tags here.
 */

import { signal } from "@preact/signals";
import { focusedNode, pointing, sinceMouse, startInput, touching } from "./toastinput";
import { autoMs, msOf } from "./time";
import {
  BRIEF_MS, BUTTON, BAR_EXTRA, CROSS_MS, CURVES, DURATIONS, EDGES, FLASH_MS, FRACTIONS, GUARD_MS, NEAR, PREVIEW_MS, ROUND_MS, SHIELD_MS,
  SHOWN_DEFAULT, SHOWN_PERCENTS, STEP, timeAt, type ToastShown,
} from "./toastconst";
import { type Env, type Held, type Spot, type Spots, arrange, arrangeOpen, columnHeight, inside, pileOf, promoted, sameSpot, seating, turn } from "./toastlayout";
import { type ToastKind, timesOut, TOAST_KINDS } from "./toastkinds";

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
 * Where a message is: waiting (no room yet, or not drawn yet), a preview
 * above the pile, the pile's front card (pileVisible), hidden behind it
 * (pileHidden), or gone.
 */
export type ToastState = "waiting" | "preview" | "pileHidden" | "pileVisible" | "gone";

/**
 * Why a message is gone: closed by its ×, its time over, answered by a
 * button, cancelled by what showed it, or cleared with others.
 */
export type ToastEnd = "closed" | "timedOut" | "answered" | "cancelled" | "cleared";

/** What a card does by itself when its time is up, until the next settling: leave for good, go into the pile, or to the back of it. */
type Due = "" | "gone" | "pile" | "back";

/** A message of the column. */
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
  /** How long its time has run, in ms, as a preview and as the front card. */
  elapsed: number;
  /** The control used last when it was added, which gets the focus back where there is nothing else to give it to. */
  readonly from: HTMLElement | null;
  /** Settled once it is gone; a new one where the message was taken back in the open pile and is shown again under its key (addMessage). */
  done: Promise<ToastEnd>;
  /** Resolves done. */
  resolve: (why: ToastEnd) => void;
  /** Its place in the pile's queue, 0 outside the pile. */
  pos: number;
  /** How long it has counted as a preview, ms. */
  seen: number;
  /** How much of its time is left as the front card, ms. */
  left: number;
  due: Due;
  /** Its card's element, once drawn. */
  el: HTMLElement | null;
  /** Where it stands now, null before its first place. */
  spot: Spot | null;
  /** How long its move waits for the ladder, ms, and when it will have begun (performance.now). */
  wait: number;
  fallAt: number;
  /** Placed once at least, so that it is measured at its place. */
  sized: boolean;
  /** How much of its text is cut off, px, and the height its text is held to, 0 for none. */
  cut: number;
  textTo: number;
  /** Its last height measured, px. */
  height: number;
  /** Its card has not been given its place yet (it slides in). */
  fresh: boolean;
  guarded: boolean;
  shielded: boolean;
  guardTimer: ReturnType<typeof setTimeout> | undefined;
  shieldTimer: ReturnType<typeof setTimeout> | undefined;
  /**
   * What a screen reader has been told of it (toastcard.tsx): "new" not yet,
   * "told" it has been drawn in sight, "quiet" it was told and lay hidden
   * since, so that it comes forward without a live role (and is not told
   * again); a message put under its key again is "new" again.
   */
  told: "new" | "told" | "quiet";
  /**
   * Withdrawn by what showed it (cancel) while the pile was open:
   * the card stays, marked resolved, until it is closed or the pile is
   * (UiCleanup.D108-A).
   */
  resolved?: boolean;
  /** How it left: gone off to the right, its time up ("ran"), or closed ("away"); undefined while it is there. */
  leave?: "ran" | "away";
  /** Lets go of the hold of every time (holdMessages), where one is on. */
  thaw?: () => void;
}

/** The messages that are there, the oldest first. */
export const messages = signal<readonly ToastEntry[]>([]);
/** The messages that have gone and are still sliding out of the column, for what draws them. */
export const leaving = signal<readonly ToastEntry[]>([]);
/** Raised whenever what the column shows has changed: a place, a state, a guard, the bar's counts. */
export const frame = signal(0);
/** Raised at every tick, for the lines that show the times. */
export const ticks = signal(0);
/**
 * How high the column stands, px, 0 for none: the page's "back to top" button
 * stands above it (UiCleanup.D98-A).
 */
export const columnExtent = signal(0);
/** Whether the user's own close is quick: the next card is there at once. */
export const quick = signal(false);
let quickTimer: ReturnType<typeof setTimeout> | undefined;
/** Whether the system asks for less motion, followed live (UiCleanup.D96-A). */
export const lessMotion = signal(false);
/**
 * Whether the pile is open: every card in one column that scrolls,
 * the page dimmed behind it, and no time running (UiCleanup.D95-A,
 * "the open pile").
 */
export const pileOpen = signal(false);
/** The cards that flash: the one that was tapped, and the one on the other side of a gap that was. */
export const flashing = signal<ReadonlySet<number>>(new Set());

/** What the column's element tells the store of the page. */
export interface ColumnHost {
  /** The box of the column's foot: it has no height, its bottom edge is the foot, its right edge the cards'. */
  box(): DOMRect | null;
  /** The button "hide previews", where it is drawn. */
  hideButton(): HTMLElement | null;
  /** The column's element (#toasts), whose classes say that the pile is open (open) and that nothing slides for a moment (still). */
  root(): HTMLElement | null;
}

let host: ColumnHost | null = null;

/** columnHost registers the column's element; it returns what takes it off. */
export function columnHost(h: ColumnHost): () => void {
  host = h;
  return () => {
    if (host === h) host = null;
  };
}

/** Whether every message stays until closed, as the user chose; false until the web page says where to read it (stayHost). */
let stays: () => boolean = () => false;

/** stayHost registers where the user's "Messages stay until closed" is read (the web page's index.ts). */
export function stayHost(read: () => boolean): void {
  stays = read;
}

/** messagesStay says whether every message stays until closed now, as the user chose (the help tells which it is, toasthelp.tsx); a signal read where the setting is one. */
export const messagesStay = (): boolean => stays();

/**
 * How much of the window the previews may take: 40 % until the web page says
 * where to read the setting (shownHost); the apps' connect page has none
 * (UiCleanup.D106-A).
 */
let shownAt: () => number = () => SHOWN_DEFAULT;

/** shownHost registers where the user's "Shown in full" is read (the web page's index.ts). */
export function shownHost(read: () => number): void {
  shownAt = read;
}

/** shownPercent is the setting "Shown in full" in effect, in percent: one of 25, 40 and 60. */
export function shownPercent(): ToastShown {
  const v = shownAt();
  return SHOWN_PERCENTS.find((p) => p === v) ?? SHOWN_DEFAULT;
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

/* ---- what a card is ------------------------------------------------------------------------------ */

/** sticky: a message that has no time (an error, a question, a caller's 0, any with "Messages stay until closed") takes turns at the front. */
const sticky = (e: ToastEntry): boolean => e.time === 0;
/** goes: whether a preview is gone for good after its whole time, and never piled. */
const goes = (e: ToastEntry): boolean => !sticky(e) && e.time <= BRIEF_MS;
/** span is a preview's time as the lowest one, ms. */
const span = (e: ToastEntry): number => (goes(e) ? e.time : PREVIEW_MS);
/** inPile: the front card or hidden behind it. */
const inPile = (e: ToastEntry): boolean => e.state === "pileVisible" || e.state === "pileHidden";

/** inSight: whether a card is where it can be seen and reached, not a waiting arrival, not one hidden in the pile (unless the pile is open), not one that has gone. */
export const inSight = (e: ToastEntry): boolean => e.state === "preview" || e.state === "pileVisible" || (pileOpen.value && e.state === "pileHidden");

/** The messages that have room or are placed: not waiting. */
const shown = (): ToastEntry[] => messages.peek().filter((e) => e.state !== "waiting");
/** The previews above the pile, the oldest first. */
const previews = (): ToastEntry[] => shown().filter((e) => !inPile(e));
/** shownCards are the cards that are placed in the column (not waiting for room): in the order they came. */
export const shownCards = (): ToastEntry[] => shown();
/** The preview next to the pile: the one that counts. */
const lowest = (): ToastEntry | undefined => previews()[0];
/** How many cards lie behind the front card. */
const behind = (): number => shown().filter(inPile).length - 1;
const topPreview = (): ToastEntry | undefined => previews().at(-1);

const coarse = typeof matchMedia === "function" ? matchMedia("(pointer: coarse)") : null;
const reduced = typeof matchMedia === "function" ? matchMedia("(prefers-reduced-motion: reduce)") : null;
if (reduced) {
  lessMotion.value = reduced.matches;
  reduced.addEventListener("change", () => {
    lessMotion.value = reduced.matches;
    ticks.value++;
  });
}
const barSize = (): number => (coarse?.matches ? BUTTON.coarse : BUTTON.fine) + BAR_EXTRA;
const hideSize = (): number => (coarse?.matches ? BUTTON.coarse : BUTTON.fine);

/** How many messages were added, each numbered. */
let added = 0;
/** The last place given in the pile. */
let queue = 0;
/** The card on the pile. */
let pileTop: ToastEntry | null = null;
/** When the user last closed a card (performance.now): a tap on a card does not open the pile at once, so that a double click on a × does not. */
let closedAt = -1e9;

/** frontOf is the pile's front card, null where there is none. */
export const frontOf = (): ToastEntry | null => pileTop;
/** sinceClose is how long ago the user closed a card, in ms. */
export const sinceClose = (): number => now() - closedAt;
/**
 * The oldest held preview and where it stands: it and the newer previews stay
 * (UiCleanup.D79-A, "Holding").
 */
let hold: Held | null = null;
/** The bar's room the front card stands on now, px; null: whatever it is owed. */
let stood: number | null = null;
/** How far the front card stands in from the margin now, and how far it belongs. */
let shift = 0;
let owed = 0;
/** Whether every time is held (holdMessages). */
let frozenAll = false;
/** The column steps aside (a question box is open), the page's window is hidden: no time runs. */
let aside = false;
/**
 * The help of the bar is open: all times stand (UiCleanup.D90-A,
 * toasthelp.tsx).
 */
let helped = false;
/**
 * Until when something of the column moves, performance.now:
 * no time runs meanwhile (UiCleanup.D90-A).
 */
let moveUntil = 0;
/** When the last tick was, whether something moved at it, and whether it counted. */
let lastTick = 0;
let stirring = false;
let counting = true;
let ticker: ReturnType<typeof setInterval> | undefined;
/** The tones of the frames behind the front card, and what the bar says. */
export const pileView = signal<{ tones: ToastKind[]; room: number; shift: number; owed: number; cards: number; counts: [ToastKind, number][] }>({
  tones: [], room: 0, shift: 0, owed: 0, cards: 0, counts: [],
});
/** "Hide previews": where it stands above the column's foot (null: not there), how long its move waits, and whether it is off for a moment. */
export const hideView = signal<{ y: number | null; wait: number; off: boolean; fresh: boolean }>({ y: null, wait: 0, off: false, fresh: true });
let hideAt: number | null = null;
let hideFallAt = 0;
let hideUntil = 0;
let hideTimer: ReturnType<typeof setTimeout> | undefined;

const now = (): number => performance.now();

/* ---- the page as the layout sees it --------------------------------------------------------------- */

/** The height of a card as it is, px: what it needs, and what of its text is cut off, with its two borders. */
function natural(e: ToastEntry): number {
  const el = e.el;
  const inner = el?.querySelector<HTMLElement>(".toast-in");
  if (!el || !inner || !el.isConnected) return e.height;
  const msg = el.querySelector<HTMLElement>(".toast-message");
  e.height = inner.offsetHeight + 2 + (msg ? Math.max(0, msg.scrollHeight - msg.clientHeight) : 0);
  return e.height;
}

/** textHeight is the whole height of a card's message, the title and the text. */
function textHeight(e: ToastEntry): number {
  return e.el?.querySelector<HTMLElement>(".toast-message")?.scrollHeight ?? 0;
}

/** boxOf is the column's foot, or a box at the window's bottom right where nothing is drawn. */
function boxOf(): DOMRect {
  return host?.box() ?? new DOMRect(0, window.innerHeight, 0, 0);
}

/** ownerOf is the card that a node belongs to: a node of its cell, which holds the bar and the frames of the pile's front card too; a card hidden in the pile is the front card's. */
export function ownerOf(node: Node | null): ToastEntry | undefined {
  const el = node instanceof Element ? node : node?.parentElement;
  const cell = el?.closest<HTMLElement>(".toast-cell");
  if (!cell) return undefined;
  const e = messages.peek().find((x) => String(x.id) === cell.dataset.id);
  return e?.spot?.place === "behind" ? (pileTop ?? undefined) : e;
}

/** restsOn: whether the mouse, a finger or the keyboard is on a card at a spot. */
function restsOn(e: ToastEntry, s: { x: number; y: number; h: number; place: Spot["place"]; reach: number }): boolean {
  const p = pointing();
  const focus = focusedNode();
  const box = boxOf();
  return touching().some((t) => ownerOf(t) === e) || (!!focus && ownerOf(focus) === e) || (!!p && inside(box, p, s as Spot));
}

/** under is the card of the column at a point, by where the cards are going to be. */
function under(point: { x: number; y: number }): ToastEntry | undefined {
  const box = boxOf();
  return messages.peek().find((e) => e.spot && e.spot.place !== "behind" && e.state !== "waiting" && inside(box, point, e.spot));
}

/** selected: whether some text in the card of e is selected. */
export function selected(e: ToastEntry): boolean {
  const s = getSelection();
  return !!e.el && !!s && !s.isCollapsed && s.toString() !== "" && s.containsNode(e.el, true);
}

/** onHide: whether the mouse, a finger or the keyboard is on "hide previews". */
function onHide(): boolean {
  if (hideAt === null) return false;
  const button = host?.hideButton();
  if (button && (touching().some((t) => button.contains(t)) || (focusedNode() && button.contains(focusedNode())))) return true;
  const p = pointing();
  if (!p) return false;
  const box = boxOf();
  const up = box.bottom - p.y;
  return p.x >= box.right - hideSize() && p.x <= box.right && up > hideAt && up <= hideAt + hideSize();
}

/** frozen are the cards that the pointers and the focus are on: they stay where they are, with their time stopped. */
function frozen(): Set<ToastEntry> {
  const set = new Set<ToastEntry>();
  for (const t of touching()) {
    const e = ownerOf(t);
    if (e && messages.peek().includes(e)) set.add(e);
  }
  const focus = focusedNode();
  if (focus) {
    const e = ownerOf(focus);
    if (e) set.add(e);
  }
  const p = pointing();
  if (p) {
    const e = under(p);
    if (e) set.add(e);
  }
  if (onHide()) {
    const e = topPreview();
    if (e) set.add(e);
  }
  return set;
}

/** kept: a preview that is newer than the held one stays where it is, with its time stopped. */
const kept = (e: ToastEntry): boolean => !!hold && !inPile(e) && e.id >= hold.n;

/** inGap: whether the mouse is moving through a gap of the column. */
function inGap(): boolean {
  const p = pointing();
  if (!p || sinceMouse() >= CROSS_MS) return false;
  return !!document.elementFromPoint(p.x, p.y)?.classList.contains("toast-under");
}

/** refreshHold sees what is held now; true where a preview was let go of. */
function refreshHold(): boolean {
  const was = hold;
  let oldest: ToastEntry | null = null;
  for (const e of frozen()) if (!inPile(e) && e.spot?.place === "full" && (!oldest || e.id < oldest.id)) oldest = e;
  if (!oldest && was && inGap()) return false; // on the way from one to the next, through a gap: not yet let go
  if (!oldest || !oldest.spot) hold = null;
  else if (!hold || hold.n !== oldest.id) hold = { n: oldest.id, y: oldest.spot.y };
  return !!was && (!hold || hold.n !== was.n);
}

function env(): Env {
  const held = frozen();
  return {
    limitPct: shownPercent(),
    viewHeight: document.documentElement.clientHeight,
    barHeight: barSize(),
    hideHeight: hideSize(),
    natural,
    textHeight,
    holds: (e) => held.has(e) || kept(e),
    hold,
    rests: restsOn,
    shift,
    stood,
  };
}

/* ---- adding, taking away ------------------------------------------------------------------------- */

/** The cause of a move: the page made it by itself ("auto": its guard follows), or the user did ("user": it guards nothing). */
type Cause = "auto" | "user" | "";

/** startTicking runs the ticker while there are messages. */
function startTicking(): void {
  startInput();
  if (ticker !== undefined) return;
  lastTick = now();
  ticker = setInterval(tick, 100);
}

function stopTicking(): void {
  if (ticker === undefined || messages.peek().length || leaving.peek().length) return;
  clearInterval(ticker);
  ticker = undefined;
}

/** settling is a promise of how a message ends, and what settles it. */
function settling(): { done: Promise<ToastEnd>; resolve: (why: ToastEnd) => void } {
  let resolve: (why: ToastEnd) => void = () => {};
  const done = new Promise<ToastEnd>((r) => {
    resolve = r;
  });
  return { done, resolve };
}

/**
 * addMessage adds message to the column, or puts it in the place of the one
 * of key, its time started anew (UiCleanup.D109-A); timeout as timeOf's,
 * from as ToastEntry's. The message is waiting until its card is drawn and
 * measured (arrived).
 */
export function addMessage(message: Message, { key, timeout, from }: { key?: string; timeout?: number; from: HTMLElement | null }): ToastEntry {
  const same = key === undefined ? undefined : messages.peek().find((e) => e.key === key);
  if (same) {
    same.message = message;
    same.startTime = Date.now();
    same.time = timeOf(message, timeout);
    same.seen = 0;
    same.elapsed = 0;
    same.left = sticky(same) ? ROUND_MS : same.time;
    same.due = "";
    same.told = "new";
    // shown again while the pile is open after what showed it took it back: it is live again, not marked resolved, and the pile's close leaves it;
    // what took it back settled its promise, so that the message shown again has one of its own, which the new handle holds
    if (same.resolved) Object.assign(same, settling());
    same.resolved = false;
    messages.value = [...messages.peek()];
    if (pileOpen.peek()) {
      // the open pile's bar counts every card, and the new message may be of another kind: counted again at once (it bumps); the cards stand in
      // the browser's flow, so that a card grown by the new text takes its room at once, and the store measures its height at the next tick
      layoutOpen();
      return same;
    }
    // the new message may be of another kind, at the same height: the frames and the bar's counts follow at once
    const cards = shown();
    pileView.value = { ...pileView.peek(), ...kindsOf(pileOf(cards, new Set(cards.filter(inPile)))) };
    bump();
    return same;
  }
  const { done, resolve } = settling();
  const time = timeOf(message, timeout);
  const entry: ToastEntry = {
    id: ++added, key, message, startTime: Date.now(), time, state: "waiting", elapsed: 0, from, done, resolve,
    pos: 0, seen: 0, left: time, due: "", el: null, spot: null, wait: 0, fallAt: 0, sized: false, cut: 0, textTo: 0, height: 0, fresh: true,
    guarded: false, shielded: false, guardTimer: undefined, shieldTimer: undefined, told: "new",
  };
  if (frozenAll) entry.thaw = () => {};
  messages.value = [...messages.peek(), entry];
  startTicking();
  return entry;
}

let arriveQueued = false;

/** drawn tells the store that a card has been drawn, so that it is measured and given its place; arrivals drawn together arrive together. */
export function drawn(entry: ToastEntry, el: HTMLElement | null): void {
  entry.el = el;
  if (!el || entry.state !== "waiting") return;
  if (arriveQueued) return;
  arriveQueued = true;
  queueMicrotask(() => {
    arriveQueued = false;
    arrive();
  });
}

/** arrive shows the messages just drawn. */
function arrive(): void {
  if (pileOpen.peek()) {
    // the open pile has no room to wait for: a new message lands at the column's top, and the cards in view stay
    for (const e of messages.peek()) if (e.state === "waiting" && e.el) e.state = "preview";
    crown();
    layoutOpen();
    return;
  }
  refreshHold();
  apply(true);
}

/** removeMessage takes entry away for why; nothing for one gone already. The user's own close and answer guard nothing and shield what comes into the place. */
export function removeMessage(entry: ToastEntry, why: ToastEnd): void {
  if (entry.state === "gone") return;
  if (why === "cancelled" && pileOpen.peek()) {
    // what showed it has taken it back: in the open pile the card stays, marked resolved, until it is closed (or the pile is)
    entry.resolved = true;
    entry.resolve(why);
    bump();
    return;
  }
  if (why === "closed" || why === "answered") clearCard(entry, why);
  else removeCards([entry], "auto", why, []);
}

/** clearCard closes one card at the user's own hand: an error or a question that comes into its place is shielded, so that a quick second press does not dismiss it unread. */
function clearCard(entry: ToastEntry, why: ToastEnd = "closed"): void {
  let at: { x: number; y: number } | null = null; // where its × stands, or will stand once it has arrived
  if (pileOpen.peek()) {
    removeCards([entry], "user", why, []); // nothing is guarded in the open pile, nothing shields
    return;
  }
  const x = entry.el?.querySelector<HTMLElement>(".toast-close");
  if (entry.spot && entry.el && x) {
    const card = entry.el.getBoundingClientRect();
    const b = x.getBoundingClientRect();
    const box = boxOf();
    const foot = entry.spot.place === "top" ? entry.spot.room : 0; // the front card stands above its bar
    at = { x: box.right + entry.spot.x - (card.right - b.left - b.width / 2), y: box.bottom - entry.spot.y - foot - (card.bottom - b.top - b.height / 2) };
  }
  removeCards([entry], "user", why, []);
  if (!at) return;
  const box = boxOf();
  for (const c of shown()) if (sticky(c) && c.spot && c.spot.place !== "behind" && inside(box, at, c.spot)) shield(c, true);
}

/**
 * removeCards takes cards away; those above come down. cause "user": closed,
 * which guards nothing; "auto": their time was up, or the page took them. out:
 * those that slide off the whole way.
 */
function removeCards(gone: ToastEntry[], cause: Cause, why: ToastEnd, out: ToastEntry[]): void {
  const here = gone.filter((e) => e.state !== "gone");
  if (!here.length) return;
  const open = pileOpen.peek();
  for (const e of here) {
    const moved = !open && !!e.spot && e.spot.place !== "behind" && e.state !== "waiting";
    e.state = "gone";
    clearTimeout(e.guardTimer);
    clearTimeout(e.shieldTimer);
    if (moved) e.leave = out.includes(e) ? "ran" : "away";
  }
  messages.value = messages.peek().filter((e) => !here.includes(e));
  if (cause === "user") {
    // only what the close itself brings about: what waits for a held card waits on
    const cards = shown();
    const pile = promoted(cards, new Set(cards.filter(inPile)));
    for (const e of cards) e.state = pile.has(e) ? (inPile(e) ? e.state : "pileHidden") : "preview";
  }
  crown();
  const sliding = here.filter((e) => e.leave);
  if (sliding.length) leaving.value = [...leaving.peek(), ...sliding];
  for (const e of sliding) {
    const ms = lessMotion.value ? 0 : e.leave === "ran" ? DURATIONS.ran : DURATIONS.slide;
    moveUntil = Math.max(moveUntil, now() + ms);
    setTimeout(() => {
      leaving.value = leaving.peek().filter((x) => x !== e);
      stopTicking();
    }, ms);
  }
  if (cause === "user") {
    closedAt = now();
    quick.value = true;
    clearTimeout(quickTimer); // a second close within the 200 ms has its own 200 ms
    quickTimer = setTimeout(() => {
      quick.value = false;
    }, 200);
  }
  layout(cause, here);
  for (const e of here) e.resolve(why);
  if (open && !messages.peek().length) closePile();
  stopTicking();
}

/**
 * clearMessages takes away the messages that have a time, which would go by
 * themselves, so that one that stays until closed (an error, a question, a
 * "Cube offline") is not lost; with all, every message. The page takes
 * every one (clearToasts); without all, only the UI tests' kit calls it.
 */
export function clearMessages(all = false): void {
  const gone = messages.peek().filter((e) => all || e.time);
  removeCards(gone, "auto", "cleared", []);
}

/** holdMessages holds the time of every message, one added later too, until what it returns is called; the UI tests' (held_timers). */
export function holdMessages(): () => void {
  if (frozenAll) throw new Error("the messages' times are held already");
  frozenAll = true;
  return () => {
    frozenAll = false;
  };
}

/* ---- the pile ------------------------------------------------------------------------------------ */

/**
 * crown gives each card new to the pile its place at the back, picks the
 * pile's front card, and gives a card that comes to the front its whole time
 * again, whatever it has run before (an error or a question: its turn). A
 * card's own time only runs while it is in sight and not held: one that lies
 * hidden in the pile or waits to arrive has none.
 */
function crown(): void {
  const cards = shown();
  for (const e of cards) {
    if (!inPile(e)) e.pos = 0;
    else if (!e.pos) {
      e.pos = ++queue;
      if (e.due === "pile") e.due = "";
    }
  }
  const head = cards.filter(inPile).sort(turn)[0] ?? null;
  for (const e of cards) if (inPile(e)) e.state = e === head ? "pileVisible" : "pileHidden";
  if (head && head !== pileTop) {
    head.left = sticky(head) ? ROUND_MS : head.time;
    head.due = "";
  }
  pileTop = head;
}

/** stashOne sends the front card behind all others of the pile: the user's own act. Nothing where it is guarded or nothing lies behind it. */
export function stashOne(): void {
  if (pileOpen.peek() || behind() < 1 || !pileTop || pileTop.guarded) return;
  pileTop.pos = ++queue;
  pileTop.due = "";
  crown();
  layout("user");
}

/** reseat brings the pile in line with the limit at once, for the user's own act. */
function reseat(): void {
  hold = null;
  stood = null; // the user's own act: nothing waits
  const cards = shown();
  const pile = seating(env(), cards, new Set(cards.filter(inPile)));
  for (const e of cards) e.state = pile.has(e) ? (inPile(e) ? e.state : "pileHidden") : "preview";
  crown();
}

/** hidePreviews puts the previews into the pile, where they wait; new ones show as ever. */
export function hidePreviews(): void {
  if (pileOpen.peek() || !previews().length) return;
  hold = null;
  for (const e of shown()) {
    if (!inPile(e)) e.state = "pileHidden";
    if (e.due === "pile") e.due = "";
  }
  crown();
  layout("user");
}

/* ---- the plan of times --------------------------------------------------------------------------- */

/** hasTime: whether the front card runs towards disappearing by itself. */
const hasTime = (e: ToastEntry): boolean => !sticky(e);

/** What the plan says: whose time runs, the front card, and the preview that waits for a counting front card (it shows no line). */
interface Plan {
  runs: Set<ToastEntry>;
  head: ToastEntry | null;
  waiting: ToastEntry | undefined;
  free(e: ToastEntry): boolean;
}

/**
 * plan says whose time runs now. The front card waits while the lowest
 * preview counts, whether that one then is gone or goes into the pile; so no
 * two cards ever run out at once. The other way round only where nothing lies
 * behind the front card and the lowest preview would be gone: then the front
 * card counts and the preview waits, unless the front card has no time or a
 * held preview stops it. Every preview bound for the pile runs its own time at
 * once, above the lowest too. The front card only ever stands for a preview
 * that moves on: one that is there to count now, or that the user holds or
 * reads. waiting: the preview that stands only because the pile is one card,
 * which counts: it has no line at all (a stopped time otherwise shows gray).
 */
function plan(): Plan {
  const held = frozen();
  const head = pileTop && pileTop.state !== "waiting" ? pileTop : null;
  const low = lowest();
  const leaves = !!low && goes(low);
  const lowWaits = leaves && behind() === 0 && !!head && !hold && hasTime(head);
  const headWaits = !!low && !lowWaits;
  const free = (e: ToastEntry) => !e.due && !held.has(e) && !kept(e) && !selected(e);
  const runs = new Set<ToastEntry>();
  // the lowest preview: not while it is held, and, if it would be gone, not while the front card is
  if (low && free(low) && !(leaves && head && held.has(head)) && !lowWaits) runs.add(low);
  // the others bound for the pile each count their own 5 s
  for (const e of previews()) if (e !== low && !goes(e) && free(e)) runs.add(e);
  // the front card: not while it is held, nor while a preview is
  if (head && !head.due && !held.has(head) && !hold && !headWaits && !selected(head)) runs.add(head);
  return { runs, head, free, waiting: lowWaits && head && runs.has(head) ? low : undefined };
}

/** A card's line along its foot: the part of its time still to run, and whether the card is gone at its end (solid) or moves on (dashed). */
export interface Line {
  part: number;
  gone: boolean;
  /** Its time stands: gray. */
  idle: boolean;
}

/** The last plan, for the lines. */
let planned: Plan = { runs: new Set(), head: null, waiting: undefined, free: () => true };

/** lineOf is what the line of e shows, null for none. */
export function lineOf(e: ToastEntry): Line | null {
  void ticks.value;
  if (e.state === "waiting" || e.state === "gone") return null;
  let share: { part: number; gone: boolean } | null = null;
  if (!inPile(e)) {
    if (e === lowest()) share = { part: 1 - e.seen / span(e), gone: goes(e) };
  } else if (e === pileTop) {
    if (sticky(e)) share = behind() > 0 ? { part: e.left / ROUND_MS, gone: false } : null;
    else share = { part: e.left / e.time, gone: true };
  }
  if (!share || e === planned.waiting) return null;
  const halted = !counting || moving() || aside || helped;
  return { ...share, idle: halted || !planned.runs.has(e) };
}

/**
 * moving: whether something of the column moves, by what the store has set
 * going (UiCleanup.D90-A).
 */
export function moving(): boolean {
  return now() < moveUntil;
}

/** setAside tells the store the column steps aside for a question box, or comes back: no time runs meanwhile. */
export function setAside(on: boolean): void {
  if (aside === on) return;
  aside = on;
  bump();
}

/**
 * setHelp tells the store that the help of the bar is open,
 * or has closed (toasthelp.tsx): all times stand meanwhile (UiCleanup.D90-A),
 * and the lines are gray.
 */
export function setHelp(on: boolean): void {
  if (helped === on) return;
  helped = on;
  bump();
}

/** The tick: counts the time that has run, once all rested at it and at the tick before, and settles what is due. */
function tick(): void {
  const t = now();
  if (pileOpen.peek()) {
    // all times stand in the open pile; a card that grew or shrank is laid out again
    lastTick = t;
    counting = false;
    stirring = true;
    if (shown().map((e) => natural(e)).join(",") !== heights) layoutOpen();
    return;
  }
  const moved = moving();
  counting = !moved && !stirring && !aside && !helped && !frozenAll && document.visibilityState !== "hidden";
  const passed = counting ? Math.min(t - lastTick, 250) : 0;
  stirring = moved;
  lastTick = t;
  const freed = refreshHold();
  planned = plan();
  const { runs, head, free } = planned;
  for (const e of runs) {
    e.elapsed += passed;
    if (e !== head) e.seen += passed;
    else if (sticky(e)) {
      if (behind() < 1) e.left = ROUND_MS; // alone: nothing to take turns with
      else if ((e.left -= passed) <= 0) e.due = "back";
    } else if (hasTime(e) && (e.left -= passed) <= 0) e.due = "gone";
  }
  // A preview whose time is used up goes when it is the lowest, and so does the next one after it, if its time is used up too. Not while it is held.
  for (const e of previews()) {
    if (e.due || e.seen < span(e) || !free(e)) break;
    e.due = goes(e) ? "gone" : "pile";
    if (goes(e)) break;
  }
  ticks.value++;
  apply(freed);
}

/** Looks for a change of any card's height, which asks for a new layout. */
let heights = "";

/** apply settles what is due and shows it; always also where nothing changed (an arrival, a release). */
function apply(always: boolean): void {
  const top = pileTop;
  const { gone, changed } = settle();
  if (gone.length) {
    removeCards(gone, "auto", "timedOut", gone.filter((e) => e === top || !inPile(e)));
    return;
  }
  crown();
  const sig = shown().map((e) => natural(e)).join(",");
  const resized = sig !== heights;
  if (changed || always || resized || shiftDue() || cutDue()) layout("auto");
}

/**
 * settle applies what happens by itself: messages whose time is up leave,
 * previews go into the pile, held back arrivals appear and what no longer fits
 * is piled. Each only where no held card moves for it.
 */
function settle(): { gone: ToastEntry[]; changed: boolean } {
  const held = frozen();
  const stayed = (e: ToastEntry) => held.has(e) || kept(e);
  const e0 = env();
  let cards = shown();
  let pile = new Set(cards.filter(inPile));
  const was = held.size || hold ? arrange(e0, cards, pile) : null;
  const onButton = onHide(); // "hide previews" stays under the pointer
  const allowed = (some: ToastEntry[], into: Set<ToastEntry>): boolean => {
    if (!was) return true;
    const spots = arrange(env(), some, into);
    if (spots.overlaps && !was.overlaps) return false;
    if (onButton && spots.hide !== null && was.hide !== null && Math.abs(spots.hide - was.hide) > 0.5) return false;
    // one that only now appears has no place yet that it could leave
    return cards.every((e) => !stayed(e) || !was.has(e) || sameSpot(was.get(e) as Spot, spots.get(e)));
  };
  const gone: ToastEntry[] = [];
  let changed = false;

  for (const e of cards.filter((x) => x.due === "gone" && !stayed(x))) {
    const rest = cards.filter((x) => x !== e);
    const into = promoted(rest, pile);
    if (!allowed(rest, into)) continue;
    cards = rest;
    pile = into;
    gone.push(e);
  }
  // the front card's turn is over: to the back
  const head = pileTop;
  if (head && head.due === "back" && cards.includes(head) && !stayed(head)) {
    const place = head.pos;
    head.pos = queue + 1;
    if (pile.size > 1 && allowed(cards, pile)) {
      queue++;
      head.due = "";
      changed = true;
    } else {
      head.pos = place;
      if (pile.size < 2) head.due = ""; // nothing left to take its place
    }
  }
  for (const e of cards.filter((x) => x.due === "pile" && !stayed(x))) {
    const into = new Set(pile).add(e);
    if (!allowed(cards, into)) continue;
    pile = into;
    e.due = "";
    changed = true;
  }
  // in their order: while one has to wait, the newer ones wait behind it
  const live = messages.peek();
  for (const e of live.filter((x) => x.state === "waiting")) {
    if (!e.el) break; // not drawn yet
    const more = live.filter((x) => x === e || cards.includes(x));
    if (hold || !allowed(more, pile)) break; // while a preview is held an arrival waits, room or none
    cards = more;
    e.state = "preview";
    changed = true;
  }
  // while previews are held, nothing is pushed out to make room
  const want = hold ? pile : seating(env(), cards, pile);
  if (cards.some((e) => want.has(e) !== pile.has(e)) && allowed(cards, want)) pile = want;
  for (const e of cards) {
    if (inPile(e) === pile.has(e)) continue;
    e.state = pile.has(e) ? "pileHidden" : "preview";
    changed = true;
  }
  return { gone, changed };
}

/* ---- where each card stands ---------------------------------------------------------------------- */

/** sideways gives every card of the column its place from left to right: previews at the margin, the backmost card too, the others stepped in from it. */
function sideways(spots: Spots): void {
  const [card, at] = [...spots].find(([, s]) => s.place === "top") ?? [];
  owed = STEP * Math.min([...spots.values()].filter((s) => s.place === "behind").length, EDGES);
  if (!card || !at || !restsOn(card, { ...at, x: -shift })) shift = owed;
  for (const s of spots.values()) s.x = s.place === "top" ? -shift : s.place === "behind" ? Math.min(0, s.d * STEP - shift) : 0;
}

/** shiftDue: whether the front card was let go of and its step is still to be made. */
function shiftDue(): boolean {
  const card = shown().find((e) => e.spot?.place === "top");
  const room = card && card.spot && card.spot.room !== (shown().filter(inPile).length >= 2 ? barSize() + NEAR : 0); // the bar's, too
  if (shift === owed && !room) return false;
  return !card || !card.spot || !restsOn(card, card.spot);
}

/** cutDue: whether some card's text should now show more or less than it does. */
function cutDue(): boolean {
  const cards = shown();
  const spots = arrange(env(), cards, new Set(cards.filter(inPile)));
  return cards.some((e) => (spots.get(e)?.cut ?? 0) !== e.cut);
}

type Waits = { of: Map<ToastEntry, number>; hide: number };

/**
 * fallWaits says how long each card waits before it moves, in ms: the cards
 * above a card that leaves (gone: the closed ones; the previews that go into
 * the pile), a card that arrives, and "hide previews". The ladder falls once
 * the leaving card has gone FRACTIONS.LADDER_FALL_FRACTION of its way, which
 * the durations and curves of toastconst.ts, the style's too, give; with less
 * motion asked for none. A card that arrives meanwhile waits with them. Waits
 * that are still running are kept. A preview whose own time is used up and
 * that goes into the pile by itself does not move before the ladder falls;
 * its move then begins with the fall, and the next such one follows when this
 * one has gone its part of the way.
 */
function fallWaits(spots: Spots, gone: ToastEntry[], cause: Cause): Waits {
  const part = lessMotion.value ? 0 : FRACTIONS.LADDER_FALL_FRACTION;
  const t = now();
  const left = (at: number) => Math.max(0, at - t);
  const marks: [number, number][] = []; // [where a card leaves from, ms until it has gone its part of the way]
  const starts = new Map<ToastEntry, number>(); // a leaving card whose own move begins late
  const leaves = (e: ToastEntry, s: Spot) => !!e.spot && e.spot.place === "full" && s.place !== "full";
  if (part) {
    for (const e of gone) {
      if (e.spot?.place !== "full") continue;
      const ran = e.leave === "ran";
      marks.push([e.spot.y, timeAt(part, ran ? DURATIONS.ran : DURATIONS.slide, ran ? CURVES.ran : CURVES.slide)]);
    }
    let gate = 0; // when the last used-up one has gone its part
    const out = [...spots].filter(([e, s]) => leaves(e, s)).sort(([a], [b]) => (a.spot?.y ?? 0) - (b.spot?.y ?? 0));
    for (const [e] of out) {
      const spent = cause === "auto" && !goes(e) && e.seen >= span(e);
      const begin = spent ? Math.max(left(e.fallAt), gate) : 0;
      const ms = begin + timeAt(part, DURATIONS.move, CURVES.move);
      if (spent) gate = ms;
      if (begin) starts.set(e, begin);
      marks.push([e.spot?.y ?? 0, ms]);
    }
  }
  const over = (y: number) => Math.max(0, ...marks.filter(([from]) => from < y).map(([, ms]) => ms));
  const waits: Waits = { of: new Map(), hide: Math.max(hideAt === null ? 0 : over(hideAt), left(hideFallAt)) };
  let all = Math.max(0, ...marks.map(([, ms]) => ms), left(hideFallAt));
  for (const [e, s] of spots) {
    all = Math.max(all, left(e.fallAt));
    if (!e.spot || leaves(e, s)) continue;
    const ms = Math.max(over(e.spot.y), left(e.fallAt));
    if (ms) waits.of.set(e, ms);
  }
  for (const [e] of spots) if (!e.spot && all) waits.of.set(e, all);
  for (const [e, ms] of starts) waits.of.set(e, ms);
  return waits;
}

/** guard dims the buttons of a card that has moved by itself, and turns them off for GUARD_MS (and wait, until it moves); the user's own act never does. */
function guard(e: ToastEntry, wait = 0): void {
  clearTimeout(e.guardTimer);
  e.guardTimer = setTimeout(() => {
    e.guarded = false;
    bump();
  }, GUARD_MS + wait);
  e.guarded = true;
}

function unguard(e: ToastEntry): void {
  clearTimeout(e.guardTimer);
  e.guarded = false;
}

/** shield turns a card's ×, its answers and its swipe off for a moment; links, "send to the back" and a tap on the card stay as they are. */
function shield(e: ToastEntry, on: boolean): void {
  clearTimeout(e.shieldTimer);
  e.shielded = on;
  if (on) {
    e.shieldTimer = setTimeout(() => {
      e.shielded = false;
      bump();
    }, SHIELD_MS);
  }
  bump();
}

/** watch notes where a card goes. It is guarded only where it moves by itself ("auto"); the user's own act ("user") never guards, and frees what it moves. */
function watch(e: ToastEntry, spot: Spot, cause: Cause, wait: number): void {
  const was = e.spot;
  e.spot = spot;
  if (!cause || spot.place === "behind") return;
  if (was && sameSpot(was, spot)) return;
  if (cause === "auto") guard(e, wait);
  else unguard(e);
}

/** differs says whether a card goes to another place, for the time it moves. */
function differs(a: Spot | null, b: Spot): boolean {
  return !a || Math.abs(a.y - b.y) > 0.5 || Math.abs(a.h - b.h) > 0.5 || Math.abs(a.x - b.x) > 0.5 || a.place !== b.place || a.room !== b.room;
}

/** raise tells what draws the column that something changed. */
function bump(): void {
  frame.value++;
}

/** kindsOf is what the frames behind the front card and the bar say of the pile's cards, which are in the pile's order: their kinds. */
function kindsOf(ordered: ToastEntry[]): { tones: ToastKind[]; counts: [ToastKind, number][] } {
  const counts: [ToastKind, number][] = [];
  for (const kind of TOAST_KINDS) {
    const n = ordered.filter((e) => e.message.kind === kind).length;
    if (n) counts.push([kind, n]);
  }
  return { tones: ordered.slice(1, 1 + EDGES).map((e) => e.message.kind), counts };
}

/**
 * layout puts every card where it belongs. cause: see watch. gone: the cards
 * just closed. It works the places out (toastlayout.arrange), gives each card
 * its wait before it moves, guards what moved, notes how long the moves take
 * (no time runs meanwhile), and hands what draws the column the result.
 */
function layout(cause: Cause, gone: ToastEntry[] = []): void {
  if (pileOpen.peek()) {
    layoutOpen();
    return;
  }
  const cards = shown();
  const pile = new Set(cards.filter(inPile));
  const spots = arrange(env(), cards, pile);
  sideways(spots);
  const waits = fallWaits(spots, gone, cause);
  placeHide(spots.hide, cause, waits.hide);
  const ordered = pileOf(cards, pile);
  stood = ordered.length ? (spots.get(ordered[0])?.room ?? null) : null;
  const t = now();
  for (const [e, s] of spots) {
    const wait = waits.of.get(e) ?? 0;
    if (!lessMotion.value && differs(e.spot, s)) moveUntil = Math.max(moveUntil, t + wait + (e.fresh ? DURATIONS.slide : DURATIONS.move));
    e.wait = wait;
    if (wait) e.fallAt = t + wait;
    e.cut = s.cut;
    e.textTo = s.cut ? textHeight(e) - s.cut : 0;
    e.sized = true;
    watch(e, s, cause, wait);
  }
  heights = cards.map((e) => e.height).join(",");
  pileView.value = {
    ...kindsOf(ordered),
    room: ordered.length ? (spots.get(ordered[0])?.room ?? 0) : 0,
    shift,
    owed,
    cards: ordered.length,
  };
  columnExtent.value = cards.length ? columnHeight(spots, hideSize()) : 0;
  planned = plan();
  ticks.value++;
  bump();
}

/* ---- "hide previews" ----------------------------------------------------------------------------- */

/** guardHide turns "hide previews" off for so long, never cutting short what is left; 0: at once on. */
function guardHide(ms: number): void {
  clearTimeout(hideTimer);
  hideUntil = ms ? Math.max(hideUntil, now() + ms) : 0;
  if (!hideUntil) {
    hideView.value = { ...hideView.value, off: false };
    return;
  }
  hideView.value = { ...hideView.value, off: true };
  hideTimer = setTimeout(() => guardHide(0), hideUntil - now());
}

/** placeHide notes where "hide previews" stands above the previews, and guards it when it has moved: by the page for GUARD_MS, by the user for SHIELD_MS, a wait longer where the page moved it late. */
function placeHide(y: number | null, cause: Cause, wait: number): void {
  const was = hideAt;
  hideAt = y;
  if (y === null) {
    guardHide(0);
    hideView.value = { y: null, wait: 0, off: false, fresh: true };
    return;
  }
  const moves = was !== null && Math.abs(was - y) > 0.5;
  if (moves && wait) hideFallAt = now() + wait;
  if (moves && !lessMotion.value) moveUntil = Math.max(moveUntil, now() + wait + DURATIONS.move);
  hideView.value = { ...hideView.value, y, wait: moves ? wait : 0, fresh: was === null };
  // wherever it has moved to, by the page or by the user's own act, it is not yet ready
  if (was !== null && !moves) return;
  guardHide((cause === "auto" ? GUARD_MS : SHIELD_MS) + wait);
}

/** pressHide is a press on "hide previews": it does nothing while it is off. */
export function pressHide(): boolean {
  if (hideView.peek().off) return false;
  hidePreviews();
  return true;
}

/* ---- the open pile ------------------------------------------------------------------------------- */

/** Where a card stood on the screen as the pile opened, which it keeps (toastscroll.ts keepPlace). */
export interface Keep {
  id: number;
  /** The distance of the card's top from the window's top, px. */
  top: number;
}
let keep: Keep | null = null;

/** takeKeep hands over, once, the card that opening the pile asked to keep its place; the column's drawing calls it. */
export function takeKeep(): Keep | null {
  const k = keep;
  keep = null;
  return k;
}

/** unflash stops every card's flash. */
function unflash(): void {
  clearTimeout(flashTimer);
  if (flashing.peek().size) flashing.value = new Set();
}

let flashTimer: ReturnType<typeof setTimeout> | undefined;

/** flash lets cards flash, about a second (FLASH_MS); the same card again starts it anew. */
export function flash(cards: readonly ToastEntry[]): void {
  clearTimeout(flashTimer);
  flashing.value = new Set(cards.map((e) => e.id));
  flashTimer = setTimeout(unflash, FLASH_MS);
}

/** nothingMoves tells the style sheet that nothing slides while the column changes into the open pile or back (#toasts.still): the column's drawing takes it off once it has written the places. */
function nothingMoves(on: boolean): void {
  host?.root()?.classList.toggle("still", on);
}

/**
 * openPile opens the pile (UiCleanup.D95-A): every card in one column from the
 * front card at its foot, the page dimmed, no time running, nothing guarded,
 * every text in full. card, the one a tap or the keyboard came by, keeps its
 * vertical place on the screen (toastscroll.ts keepPlace, as far as it then
 * shows in full) and also, the card on the other side of the gap a tap fell
 * in, flash with it. Nothing for an open pile or an empty column; says
 * whether it opened.
 */
export function openPile(how: { card?: ToastEntry; also?: ToastEntry; flash?: boolean } = {}): boolean {
  if (pileOpen.peek() || !shown().length) return false;
  const card = how.card && how.card.spot && how.card.state !== "waiting" ? how.card : undefined;
  // where the card stands, or is on its way to, if it is still sliding: before anything moves
  const s = card?.spot;
  const top = s ? boxOf().bottom - s.y - s.h : null;
  for (const e of messages.peek()) {
    for (const a of e.el?.closest(".toast-cell")?.getAnimations() ?? []) a.cancel();
    if (e.state === "waiting" && e.el) e.state = "preview";
    unguard(e);
    clearTimeout(e.shieldTimer);
    e.shielded = false;
  }
  hold = null;
  stirring = true;
  nothingMoves(true);
  host?.root()?.classList.add("open");
  pileOpen.value = true;
  planned = { runs: new Set(), head: null, waiting: undefined, free: () => true };
  crown();
  keep = card && top !== null ? { id: card.id, top } : null;
  layoutOpen();
  if (how.flash && card) flash(how.also && how.also !== card ? [card, how.also] : [card]);
  return true;
}

/**
 * closePile closes the pile: the cards the app took back while it was open
 * (resolved) go, the others are seated again by the height limit, as they
 * stand after a resize, and the time runs on from the next rest. Nothing for
 * a closed pile.
 */
export function closePile(): void {
  if (!pileOpen.peek()) return;
  unflash();
  keep = null;
  const done = messages.peek().filter((e) => e.resolved);
  for (const e of done) {
    e.state = "gone";
    clearTimeout(e.guardTimer);
    clearTimeout(e.shieldTimer);
  }
  if (done.length) messages.value = messages.peek().filter((e) => !e.resolved);
  nothingMoves(true);
  host?.root()?.classList.remove("open");
  pileOpen.value = false;
  hold = null;
  stood = null;
  stirring = true;
  counting = false;
  lastTick = now();
  if (!messages.peek().length) {
    crown();
    columnExtent.value = 0;
    pileView.value = { tones: [], room: 0, shift: 0, owed: 0, cards: 0, counts: [] };
    shift = owed = 0;
    bump();
    stopTicking();
    return;
  }
  reseat();
  layout("user");
}

/** togglePile opens the pile, or closes it. */
export function togglePile(card?: ToastEntry): void {
  if (pileOpen.peek()) closePile();
  else openPile({ card });
}

/**
 * layoutOpen puts every card of the open pile in its place: the places are
 * the browser's (the column is laid out in flow, from its foot up, in the
 * order arrangeOpen says), so what is given here is each card's height and
 * rank, and the counts of the bar, which are of all the cards while open.
 */
function layoutOpen(): void {
  const cards = shown();
  const pile = new Set(cards.filter(inPile));
  const spots = arrangeOpen(env(), cards, pile);
  for (const [e, s] of spots) {
    e.spot = s;
    e.wait = 0;
    e.cut = 0;
    e.textTo = 0;
    e.sized = true;
  }
  heights = cards.map((e) => e.height).join(",");
  const ordered = pileOf(cards, pile);
  const all = [...ordered, ...cards.filter((e) => !pile.has(e))];
  pileView.value = { ...kindsOf(all), room: 0, shift, owed, cards: ordered.length };
  ticks.value++;
  bump();
}

/**
 * clearKinds takes away the messages of some kinds (Clear all,
 * UiCleanup.D86-A), the user's own act: the pile stays open,
 * and closes with the last card. It says how many went.
 */
export function clearKinds(kinds: readonly ToastKind[]): number {
  const gone = messages.peek().filter((e) => kinds.includes(e.message.kind));
  removeCards(gone, "user", "cleared", []);
  return gone.length;
}

/* ---- the window ---------------------------------------------------------------------------------- */

if (typeof addEventListener === "function") {
  addEventListener("resize", () => {
    if (!messages.peek().length) return;
    hold = null;
    if (pileOpen.peek()) {
      layoutOpen();
      return;
    }
    reseat();
    layout("user");
  });
}

/** A snapshot of the messages, for the UI tests: each card's state and what it counts, and the store's own facts, whether less motion is asked for among them (less). */
export function inspect(): {
  cards: { id: number; text: string; kind: ToastKind; state: ToastState; pos: number; time: number; seen: number; left: number; due: Due; elapsed: number; guarded: boolean; shielded: boolean; cut: number; runs: boolean; resolved: boolean; flash: boolean }[];
  counts: Record<string, number>;
  front: number | null;
  held: number[];
  hold: number | null;
  moving: boolean;
  counting: boolean;
  extent: number;
  hide: { y: number | null; off: boolean };
  bar: boolean;
  less: boolean;
  open: boolean;
  help: boolean;
} {
  const cards = messages.peek();
  const counts: Record<string, number> = { waiting: 0, preview: 0, pileHidden: 0, pileVisible: 0 };
  for (const e of cards) counts[e.state]++;
  return {
    cards: cards.map((e) => ({
      id: e.id, text: plainText(e.message.text, ""), kind: e.message.kind, state: e.state, pos: e.pos, time: e.time, seen: Math.round(e.seen), left: Math.round(e.left), due: e.due,
      elapsed: Math.round(e.elapsed), guarded: e.guarded, shielded: e.shielded, cut: e.cut, runs: planned.runs.has(e),
      resolved: !!e.resolved, flash: flashing.peek().has(e.id),
    })),
    counts,
    front: pileTop?.id ?? null,
    held: [...frozen()].map((e) => e.id),
    hold: hold?.n ?? null,
    moving: moving(),
    counting,
    extent: columnExtent.peek(),
    hide: { y: hideView.peek().y, off: hideView.peek().off },
    bar: pileView.peek().room > 0 || pileOpen.peek(),
    less: lessMotion.peek(),
    open: pileOpen.peek(),
    help: helped,
  };
}

/** stashOff says whether "send to the back" does nothing now: nothing lies behind the front card, or the front card has just moved. */
export function stashOff(): boolean {
  void frame.value;
  return behind() < 1 || !pileTop || pileTop.guarded;
}

/**
 * heirOf is the card the focus goes to when entry, which has it, goes: the
 * one standing below it, else the one above it; none where it is alone or
 * the others lie hidden in the pile.
 */
export function heirOf(entry: ToastEntry): ToastEntry | undefined {
  const there = shown().filter((e) => e !== entry && e.spot && e.spot.place !== "behind");
  const y = entry.spot?.y ?? 0;
  const by = (e: ToastEntry) => e.spot?.y ?? 0;
  return there.filter((e) => by(e) < y).sort((a, b) => by(b) - by(a))[0] ?? there.filter((e) => by(e) > y).sort((a, b) => by(a) - by(b))[0];
}
