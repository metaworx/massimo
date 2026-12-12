// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/card.ts
 *
 * A page's section cards (AP UiParts, Block 14): what a card's head shows
 * at a glance, and its fold. A card is the page's skeleton, a
 * section.section-card with an id: its head an h3 holding a
 * button.section-fold (aria-controls its body) with the title, then a
 * span.section-badges, its pill, its help and span.section-menu; its body
 * the element the button controls. Its badges are a signal per card's id,
 * which a region sets from a layout effect of its drawing, or from an
 * effect of the data they count (cardBadges), and the page's chrome draws
 * into the head (chrome/Cards.tsx), also while it is folded. So is its
 * menu ⋯ (AP Dropdowns v1.4, Block 18), a signal per card's id of the items
 * the region offers (cardMenu): Add a user, Look again. Its fold is
 * kept in this browser (massimo.fold.<card id>) and set on the skeleton
 * at once, so that a card shown is open before it is scrolled to; a
 * region may have something run as its card is folded (onFold). A card
 * shown, or a row in one, is kept in view while the page settles
 * (keepInView). The caller names the card by its id; this file knows no
 * region's.
 */

import { type Signal, signal } from "@preact/signals";

/** A badge of a card's head: its text and kind (ok, warn, bad, mode), as the shared Badge draws it. */
export interface BadgeSpec {
  text: string;
  kind: string;
}

/** The badges of each card, by its id. */
const badges = new Map<string, Signal<BadgeSpec[]>>();

/** badgesOf is the signal of a card's badges, made on first use: the chrome reads it, cardBadges writes it. */
export function badgesOf(id: string): Signal<BadgeSpec[]> {
  let s = badges.get(id);
  if (!s) {
    s = signal<BadgeSpec[]>([]);
    badges.set(id, s);
  }
  return s;
}

/** cardBadges shows what a card holds in its head, also while it is folded: the badges given in place of the ones it had, [] for none. */
export function cardBadges(id: string, list: BadgeSpec[]): void {
  const s = badgesOf(id);
  const was = s.peek();
  if (was.length === list.length && was.every((b, i) => b.text === list[i].text && b.kind === list[i].kind)) return;
  s.value = list;
}

/** An item of a card's menu ⋯: the id of its button, its text and what it does (cardMenu). */
export interface CardItem {
  id: string;
  label: string;
  run: () => void;
}

/** What a card's menu ⋯ shows: its items, and whether a request sent from it runs (⋯ turns). */
export interface CardMenu {
  items: CardItem[];
  busy: boolean;
}

/** A card's menu: what it shows, and what each item does as the region gave it last. */
interface Menu {
  shown: Signal<CardMenu>;
  runs: Map<string, () => void>;
}

/** The menu ⋯ of each card, by its id. */
const menus = new Map<string, Menu>();

/** menuOf is a card's menu, made on first use: the chrome reads its signal, cardMenu writes it. */
function menuOf(id: string): Menu {
  let m = menus.get(id);
  if (!m) {
    m = { shown: signal<CardMenu>({ items: [], busy: false }), runs: new Map() };
    menus.set(id, m);
  }
  return m;
}

/** cardMenuOf is the signal of what a card's menu ⋯ shows, made on first use: the chrome reads it. */
export function cardMenuOf(id: string): Signal<CardMenu> {
  return menuOf(id).shown;
}

/**
 * cardMenu gives a card's head the menu ⋯ with the items given in place of
 * the ones it had, [] for none, which leaves the head without ⋯; busy makes
 * ⋯ turn while a request sent from an item runs. A region gives it from a
 * layout effect of its drawing, as it gives its badges. The items' text
 * and ids are what the menu is drawn from, so that a new drawing of the same
 * items changes nothing in the page; what each item does is the newest given,
 * and the menu calls it, so that an item acts on what the region holds now.
 * It reads no global of the web page.
 */
export function cardMenu(id: string, items: CardItem[], busy = false): void {
  const m = menuOf(id);
  m.runs = new Map(items.map((i) => [i.id, i.run]));
  const was = m.shown.peek();
  if (was.busy === busy && was.items.length === items.length && was.items.every((i, n) => i.id === items[n].id && i.label === items[n].label)) return;
  m.shown.value = { items: items.map((i) => ({ id: i.id, label: i.label, run: () => m.runs.get(i.id)?.() })), busy };
}

/** cardMenuButton is the button ⋯ of the head of the card of the id, null where the card has no menu (cardMenu): where the focus goes back as a form that an item opened closes. */
export function cardMenuButton(id: string): HTMLElement | null {
  return document.getElementById(id)?.querySelector<HTMLElement>(".section-menu > details.dots > summary") ?? null;
}

/** foldKey is where a card's fold is kept in this browser. */
function foldKey(card: HTMLElement): string {
  return "massimo.fold." + card.id;
}

/** What runs when a card is folded, by the card's id (onFold). */
const folders = new Map<string, (() => void)[]>();

/**
 * onFold has fn run each time the card of the id is folded, by its
 * button or as the page loads it folded: a region that shows something
 * only while it is in sight takes it away (a key made's secret part,
 * Server backups).
 */
export function onFold(id: string, fn: () => void): void {
  folders.set(id, [...(folders.get(id) || []), fn]);
}

/** foldCard folds a card or opens it: the body hidden, the head with its badges still shown. */
function foldCard(card: HTMLElement, folded: boolean): void {
  const btn = card.querySelector<HTMLElement>(".section-fold");
  if (!btn) return;
  btn.setAttribute("aria-expanded", folded ? "false" : "true");
  document.getElementById(btn.getAttribute("aria-controls") || "")?.classList.toggle("hidden", folded);
  card.classList.toggle("folded", folded);
  if (folded) for (const fn of folders.get(card.id) || []) fn();
}

/**
 * wireCards makes the cards of the page fold from the button in their
 * heading, each card's fold kept in this browser and taken up again as
 * the page loads. Cards wired once are left alone.
 */
export function wireCards(): void {
  for (const card of document.querySelectorAll<HTMLElement>(".section-card")) {
    const btn = card.querySelector<HTMLElement>(".section-fold");
    if (!btn || btn.dataset.wired) continue;
    btn.dataset.wired = "1";
    foldCard(card, readStored(foldKey(card)) === "1");
    btn.addEventListener("click", () => {
      const folded = btn.getAttribute("aria-expanded") === "true";
      foldCard(card, folded);
      store(foldKey(card), folded ? "1" : null);
    });
  }
}

/**
 * unfoldCard opens the card of the id, as its button does, kept in this
 * browser, without scrolling to it or moving the focus: a card's menu item
 * that shows a form in its body (showCard does both of the others).
 */
export function unfoldCard(id: string): void {
  const card = document.getElementById(id);
  if (card?.classList.contains("folded")) {
    foldCard(card, false);
    store(foldKey(card), null);
  }
}

/**
 * showCard brings the card of the id into view, opened, with the focus on
 * its heading's button (a page-section's on its summary, where it has
 * one). On a page just opened (instant) the cards above it still grow as
 * their data comes, and a smooth scroll keeps the target it started with
 * and stops short: the card is brought there at once, and again while the
 * cards around it change size for two seconds, until the user scrolls.
 */
export function showCard(id: string, instant?: boolean): void {
  const card = document.getElementById(id);
  if (!card) return;
  unfoldCard(id);
  const smooth = !instant && !matchMedia("(prefers-reduced-motion: reduce)").matches;
  card.scrollIntoView({ behavior: smooth ? "smooth" : "auto", block: "start" });
  const head = card.querySelector<HTMLElement>(".section-fold") || card.querySelector<HTMLElement>("summary");
  if (head) head.focus({ preventScroll: true });
  if (instant) keepCardInView(card, 2000);
}

/** keepCardInView brings a card to the top again whenever the page's content changes size, for ms or until the user scrolls by hand (keepInView). */
function keepCardInView(card: HTMLElement, ms: number): void {
  keepInView(card, ms, "start");
}

/** stopKeeping ends the keeping of keepInView that runs, null for none. */
let stopKeeping: (() => void) | null = null;

/**
 * keepInView brings an element into view again whenever the page's
 * content changes size, for ms or until the user scrolls by hand: a card
 * at the top (block "start"), a row in the middle ("center", clear of
 * the header). Keeping another element ends the keeping of the last, so
 * that a row inside a card just shown (My profile's marked key) takes
 * over from its card.
 */
export function keepInView(el: Element, ms: number, block: ScrollLogicalPosition = "start"): void {
  if (stopKeeping) stopKeeping();
  const by = ["wheel", "touchstart", "keydown", "pointerdown"];
  const ro = new ResizeObserver(() => el.scrollIntoView({ block }));
  const stop = () => {
    ro.disconnect();
    for (const ev of by) removeEventListener(ev, stop);
    if (stopKeeping === stop) stopKeeping = null;
  };
  stopKeeping = stop;
  const main = document.querySelector("main");
  if (main) ro.observe(main);
  for (const ev of by) addEventListener(ev, stop, { passive: true });
  setTimeout(stop, ms);
}
