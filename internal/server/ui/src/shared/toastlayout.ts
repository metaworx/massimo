// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastlayout.ts
 *
 * Where each message of the column stands (AP UiCleanup, Block 10): one
 * function, arrange, works the places of every card out of the pile, the
 * heights the cards have and what the pointers hold, and the functions it
 * calls say how much of the window the previews may take (fitting, seating)
 * and how far a text is shrunk for it (cuts). Everything is in px along the
 * column's own axis, y the distance from its foot; the direction the column
 * grows is one parameter of the drawing (toward), and only the foot is built
 * (UiCleanup.D88-A). The store (toaststore.ts) asks for these with what it
 * knows of the page in an Env, so that nothing here reads the page.
 */

import { EDGES, GAP, LEAST_TEXT, NEAR, STEP } from "./toastconst";
import type { ToastEntry } from "./toaststore";

/**
 * The way a column grows from its anchor: up from the window's foot;
 * the top-right column UiCleanup.D88-A leaves for a later need is not built.
 */
export type Direction = "up";

/** toward is a distance along the column's axis as a signed offset on the page's vertical axis. */
export function toward(direction: Direction, y: number): number {
  if (direction !== "up") throw new Error("the column grows up from the window's foot only (AP UiCleanup, D88-A)");
  return -y;
}

/** A card's place: a preview ("full"), the pile's front card with its bar ("top"), or hidden behind it ("behind"); in the open pile every card's is "open". */
export type Place = "full" | "top" | "behind" | "open";

/** Where a card stands, as arrange gives it. */
export interface Spot {
  /** Its foot's distance from the column's foot; a front card's is its wrapper's. */
  y: number;
  /** Its height; the front card's wrapper's is the card's and the bar's room. */
  h: number;
  /** Its offset to the right of the column's margin, px (negative: the front card stands in from it). */
  x: number;
  place: Place;
  /** The bar's room under the front card, which a hidden card's height also leaves out. */
  room: number;
  /** How much of its text is cut off, px. */
  cut: number;
  /** How many steps behind the front card. */
  d: number;
  /** Behind the frames that show: not drawn at all. */
  deep: boolean;
  z: number;
  /** How far the front card's frames reach above it. */
  reach: number;
  /** In the open pile, its place from the column's foot, the front card 0 (the cell's order); else 0. */
  rank: number;
}

/** The oldest preview that is held and where it stands: it and the newer ones stay. */
export interface Held {
  n: number;
  y: number;
}

/** The places of the cards, with the place of "hide previews" and whether older cards would reach into a held one. */
export class Spots extends Map<ToastEntry, Spot> {
  overlaps = false;
  /** The distance of "hide previews" from the column's foot, null for no previews. */
  hide: number | null = null;
}

/** What arrange and its helpers need to know of the page. */
export interface Env {
  /** The share of the window's height the column may take, in percent (the setting "Shown in full"). */
  limitPct: number;
  viewHeight: number;
  /** The bar's height and "hide previews" button's, px. */
  barHeight: number;
  hideHeight: number;
  /** A card's own height and its text's whole height, px. */
  natural(e: ToastEntry): number;
  textHeight(e: ToastEntry): number;
  /** Whether a pointer or the focus is on the card, or a held preview is older: it keeps its size and place. */
  holds(e: ToastEntry): boolean;
  /** The oldest held preview, null for none. */
  hold: Held | null;
  /** Whether the mouse, a finger or the keyboard is on the card at a spot. */
  rests(e: ToastEntry, spot: { x: number; y: number; h: number; place: Place; reach: number }): boolean;
  /** How far the front card stands in from the margin now, and the room its bar had when it was placed. */
  shift: number;
  stood: number | null;
}

/** The bar's room below the front card, for so many cards in the pile (none before the second). */
export const roomFor = (cards: number, barHeight: number): number => (cards >= 2 ? barHeight + NEAR : 0);

/** How many frames show behind the front card of a pile of so many cards. */
export const frames = (cards: number): number => Math.max(0, Math.min(cards - 1, EDGES));

/** turn orders the pile: by its place in the queue, a card without one last. */
export const turn = (a: ToastEntry, b: ToastEntry): number => (a.pos || Infinity) - (b.pos || Infinity) || a.id - b.id;

/** pileOf is the cards of the pile in its order, the front card first. */
export const pileOf = (cards: readonly ToastEntry[], pile: ReadonlySet<ToastEntry>): ToastEntry[] => cards.filter((e) => pile.has(e)).sort(turn);

/**
 * promoted is the pile once some cards have gone: it keeps a card, the
 * oldest of the cards where it would be empty.
 */
export function promoted(cards: readonly ToastEntry[], pile: ReadonlySet<ToastEntry>): Set<ToastEntry> {
  const left = new Set(cards.filter((e) => pile.has(e)));
  if (cards.length && !left.size) left.add(cards[0]);
  return left;
}

/**
 * shares says how much of its text each card gives up to keep the column
 * within the limit, where the front card and no more than one preview are
 * too high by themselves: the longer text first, down to the other's length,
 * then both alike, none below LEAST_TEXT. A card the user is on keeps its
 * size, and the other gives for it.
 */
function shares(env: Env, cards: readonly ToastEntry[], piled: readonly ToastEntry[], column: readonly ToastEntry[]): Map<ToastEntry, number> {
  const given = new Map<ToastEntry, number>();
  if (column.length > 1 || !cards.length) return given;
  const head = piled[0];
  const some = head ? [head, ...column] : [...column];
  const high = some.reduce((sum, e) => sum + env.natural(e), 0) + roomFor(piled.length, env.barHeight) + frames(piled.length) * STEP +
    (head && column.length ? GAP : 0) + (column.length ? GAP + env.hideHeight : 0);
  let over = Math.ceil(high - (env.viewHeight * env.limitPct) / 100 - 0.01);
  const free: { e: ToastEntry; text: number; spare: number }[] = [];
  for (const e of some) {
    if (env.holds(e) && e.sized && e.spot && e.spot.place === (e === head ? "top" : "full")) {
      given.set(e, e.cut);
      over -= e.cut;
    } else {
      const text = env.textHeight(e);
      free.push({ e, text, spare: Math.max(0, text - LEAST_TEXT) });
    }
  }
  if (over <= 0 || !free.length) return given;
  const [a, b] = free.sort((x, y) => y.text - x.text);
  if (!b) {
    given.set(a.e, Math.min(over, a.spare));
    return given;
  }
  const lead = Math.min(over, a.text - b.text); // the longer alone, down to the other's length
  let ofB = Math.min(b.spare, Math.floor((over - lead) / 2));
  const ofA = Math.min(a.spare, over - ofB);
  ofB = Math.min(b.spare, over - ofA);
  given.set(a.e, ofA);
  given.set(b.e, ofB);
  return given;
}

/** cuts is shares, the front card of a held ladder keeping what it gave up. */
function cuts(env: Env, cards: readonly ToastEntry[], piled: readonly ToastEntry[], column: readonly ToastEntry[]): Map<ToastEntry, number> {
  const given = shares(env, cards, piled, column);
  const head = piled[0];
  if (env.hold && head && head.sized && head.spot?.place === "top" && head.cut) given.set(head, Math.max(head.cut, given.get(head) || 0));
  return given;
}

/**
 * fitting is the newest of some previews that may stand in full above a pile
 * of so many cards with head in front: the limit covers the whole column,
 * the front card and its bar, the frames behind it, the previews and "hide
 * previews". One preview shows whatever that makes.
 */
function fitting(env: Env, some: readonly ToastEntry[], head: ToastEntry | undefined, piled: number): ToastEntry[] {
  if (!some.length) return [...some];
  const room = (env.viewHeight * env.limitPct) / 100;
  const front = head ? env.natural(head) : 0;
  const under = (cards: number): ToastEntry[] => {
    let used = front + roomFor(cards, env.barHeight) + frames(cards) * STEP + GAP + env.hideHeight;
    let from = some.length;
    while (from > 0) {
      const more = env.natural(some[from - 1]) + GAP;
      if (from < some.length && used + more > room) break;
      used += more;
      from--;
    }
    return some.slice(from);
  };
  let cards = piled;
  let fit = under(cards);
  // what does not fit joins the pile, which may then show a frame more
  while (cards <= EDGES && piled + some.length - fit.length > cards) fit = under(++cards);
  return fit;
}

/**
 * seating is the pile as the limit wants it: what went in (now) stays in, one
 * card is always in it, and the oldest previews beyond the limit join it.
 */
export function seating(env: Env, cards: readonly ToastEntry[], now: ReadonlySet<ToastEntry>): Set<ToastEntry> {
  const pile = promoted(cards, now);
  const waiting = cards.filter((e) => !pile.has(e));
  const fits = fitting(env, waiting, pileOf(cards, pile)[0], pile.size);
  for (const e of waiting) if (!fits.includes(e)) pile.add(e);
  return pile;
}

/**
 * arrange works out where each card stands in the closed column: y from its
 * foot, its height and its place; d counts the steps of a card behind. The
 * pile's front card stands in a wrapper as high as the card and its bar. A
 * held preview stays at its height and the newer ones stand on it, even with
 * a gap below; "overlaps" says that what is older would reach into it.
 */
export function arrange(env: Env, cards: readonly ToastEntry[], pile: ReadonlySet<ToastEntry>): Spots {
  const spots = new Spots();
  const piled = pileOf(cards, pile);
  const column = cards.filter((e) => !pile.has(e));
  const top = piled[0];
  const edges = frames(piled.length); // as much room above the front card as it has frames
  const cut = cuts(env, cards, piled, column);
  const size = (e: ToastEntry) => env.natural(e) - (cut.get(e) || 0);
  // The bar's room below the front card is owed as soon as the rule says so. A card that the user is on
  // stays where it is all the same, and takes or gives the room once let go, like its step to the left.
  // The previews stand clear of both, so that none of them rises when it does.
  const owes = roomFor(piled.length, env.barHeight);
  const room = top && env.stood !== null && env.stood !== owes &&
    env.rests(top, { x: -env.shift, y: 0, h: size(top) + env.stood, place: "top", reach: edges * STEP })
    ? env.stood : owes;
  let y = top ? size(top) + Math.max(room, owes) + edges * STEP + GAP : 0; // where the previews begin
  let anchored = false;
  const stand = (e: ToastEntry, i: number) => {
    if (env.hold && !anchored && e.id >= env.hold.n) {
      anchored = true;
      spots.overlaps = y > env.hold.y + 0.5;
      y = env.hold.y;
    }
    const height = size(e);
    spots.set(e, { y, h: height, x: 0, place: "full", room: 0, cut: cut.get(e) || 0, d: 0, deep: false, z: 600 + i, reach: 0, rank: 0 });
    y += height + GAP;
  };
  column.forEach(stand);
  spots.hide = column.length ? y : null; // "hide previews": above the top one
  const h = top ? size(top) + room : 0;
  piled.forEach((e, k) => {
    const d = Math.min(k, EDGES);
    spots.set(e, { y: d * STEP, h, x: 0, place: k ? "behind" : "top", room, cut: k ? 0 : cut.get(e) || 0, d, deep: k > EDGES, z: 500 - k, reach: k ? 0 : edges * STEP, rank: 0 });
  });
  return spots;
}

/**
 * arrangeOpen works out where each card stands in the open pile (AP
 * UiCleanup, D95-A, Block 11): every card in one column from its foot up, in
 * the pile's order, the front card first, then the cards behind it in the
 * queue's order, then the previews, the oldest first (a new message lands at
 * the top). Every card shows its whole text (no cut), and the bar is not in
 * the column: it stands at the window's foot (style.css). A card's y is its
 * foot's distance from the column's foot; the browser lays the column out
 * (flow, column-reverse), so that it is read, not written; rank is the order
 * it is laid out in.
 */
export function arrangeOpen(env: Env, cards: readonly ToastEntry[], pile: ReadonlySet<ToastEntry>): Spots {
  const spots = new Spots();
  let y = 0;
  [...pileOf(cards, pile), ...cards.filter((e) => !pile.has(e))].forEach((e, rank) => {
    const h = env.natural(e);
    spots.set(e, { y, h, x: 0, place: "open", room: 0, cut: 0, d: 0, deep: false, z: 0, reach: 0, rank });
    y += h + GAP;
  });
  return spots;
}

/** columnHeight is how high the column stands as arranged: its highest card with the frames above the front one, or "hide previews". */
export function columnHeight(spots: Spots, hideHeight: number): number {
  return Math.max(0, ...[...spots.values()].filter((s) => s.place !== "behind").map((s) => s.y + s.h + s.reach), spots.hide === null ? 0 : spots.hide + hideHeight);
}

/** sameSpot says whether a card stands as high and as high as it did, in or out of the pile's hidden cards. */
export const sameSpot = (a: Spot, b: Spot | undefined): boolean =>
  !!b && Math.abs(a.y - b.y) <= 0.5 && Math.abs(a.h - b.h) <= 0.5 && (a.place === "behind") === (b.place === "behind");

/** The places in a column's own coordinates a point on the page is tested against (inside). */
export function inside(box: { left: number; right: number; bottom: number }, point: { x: number; y: number }, s: Spot): boolean {
  const up = box.bottom - point.y;
  const right = box.right + (s.place === "top" ? 0 : s.x);
  return point.x >= box.left + s.x && point.x <= right && up > s.y && up <= s.y + s.h + s.reach;
}
