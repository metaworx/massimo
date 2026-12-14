// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/handover.ts
 *
 * Where the focus goes when what holds it goes (AP Dropdowns v1.3, Blocks 10
 * to 13): a panel of a list of panels or a row of a list of rows that is
 * taken from the page, by a Remove answered Yes, a poll or a change from
 * another browser, with the focus in it. useFocusTrail says where the focus
 * was last put; useHandover is the one hand-over for an item of a list, the
 * panels' (Fold's leaveTo) and the rows'; cardHead is a way out that stays
 * where a list goes with its last item. It reads no global of the web page.
 */

import type { RefObject } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";

/**
 * useFocusTrail says whether the focus was last put in the element of within,
 * for a part that gives the focus on as what held it goes (an item taken from
 * the page, a run or a box that ends). Where the element that has the focus
 * goes or turns off, the focus is on the page's body and says nothing of where
 * the user was; this does: it follows the element that last took the focus or
 * was pressed (focusin and pointerdown on the document, from the part's mount
 * on, while on), and the ref it returns holds whether that element lies in
 * within. A click on plain text is a press too, which takes the focus out, so
 * a user who went elsewhere is not followed back.
 */
export function useFocusTrail(within: RefObject<Element | null>, on = true) {
  const had = useRef(false);
  useLayoutEffect(() => {
    if (!on) return;
    const track = (ev: Event) => {
      had.current = !!within.current?.contains(ev.target as Node);
    };
    document.addEventListener("focusin", track);
    document.addEventListener("pointerdown", track);
    return () => {
      document.removeEventListener("focusin", track);
      document.removeEventListener("pointerdown", track);
    };
  }, [within, on]);
  return had;
}

/**
 * cardHead is the head button of the card that holds el, the one the page
 * gives the focus to where it shows a card (showCard): where a part's own
 * title goes with its last row, the focus can stay there; null where el is in
 * no card.
 */
export function cardHead(el: Element | null): HTMLElement | null {
  return el?.closest(".section-card")?.querySelector<HTMLElement>(".section-fold") ?? null;
}

/** The ⋯ of a panel of a list of panels: in its summary, a head's menu (FoldHead). */
const PANEL_DOTS = ":scope > summary > details.dots > summary";

/** The ⋯ of a row: the first of the row, where the row holds no row of its own. */
const ROW_DOTS = ":scope details.dots > summary";

/**
 * useHandover is the focus's way out of an item of a list, a panel (a Fold,
 * whose leaveTo calls it) or a row, taken from the page. Its contract, which
 * every user of it shares:
 *
 * - The item is the element item holds. The focus counts as the item's where
 *   it is in it as the item goes (on its ⋯, on an item of its menu, in a box
 *   that floats from it: a question, a form drawn in its markup), or was
 *   last put there and no other element nor click has had it since
 *   (useFocusTrail) while it is on the page's body now: a Yes presses a
 *   button that is off while its request runs, and a button that is gone
 *   leaves the focus on the body. Anywhere else, a field the user is typing
 *   in, the focus stays.
 * - It goes to the first of these that can take it, in the page, not off and
 *   drawn: the ⋯ of the item's next sibling, the head of that sibling where
 *   the item is a panel, the ⋯ and the head of the sibling before, and then
 *   the elements fallback gives, in order: the list's Add button, which is
 *   hidden while the new item's form is open, or its card's ⋯ where the card
 *   holds the item that adds one (cardMenuButton; AP Dropdowns v1.4, Block 18),
 *   its other buttons, its title, what stays of its card (cardHead). A sibling is of the item's kind: the
 *   same element and the item's first class. An item's ⋯ is found under the
 *   item itself, never by its place in the page: dots is a selector read
 *   with the item as its :scope, ":scope > summary > details.dots > summary"
 *   for a panel and ":scope details.dots > summary", the first ⋯ in the row,
 *   for any other element; a row that holds rows or other menus of its own
 *   gives the selector of its own.
 * - The item is judged as it goes, while it and its siblings are still in
 *   the page, so that the neighbours are known; the focus is given after
 *   the drawing that takes the item away, in a microtask, and to the first
 *   candidate that is still in the page then: a neighbour taken away in the
 *   same drawing, a title that goes with the list's last item (a part that
 *   draws nothing once its list is empty), is passed over. Items taken away
 *   together pass the focus on from one to the next.
 * - The focus is given without scrolling the page where the element is in
 *   view already, which is where a neighbour or a list's Add button stands;
 *   one out of view (a card's title above a long list) brings the browser's
 *   scroll to it, so that the focus is not lost out of sight.
 *
 * fallback is read as the item goes, so that a ref the part holds is read
 * then; it returns elements, each null or undefined where it is not drawn.
 * With on false, which a panel that is in no list says, the item hands over
 * nothing and follows nothing.
 */
export function useHandover(
  item: RefObject<Element | null>,
  { dots, fallback, on = true }: { dots?: string; fallback: () => (HTMLElement | null | undefined)[]; on?: boolean },
): void {
  const had = useFocusTrail(item, on);
  const out = useRef(fallback);
  out.current = fallback;
  const live = useRef(on);
  live.current = on;
  // biome-ignore lint/correctness/useExhaustiveDependencies: the refs and the selector are the part's for its life; the cleanup runs once, as the item leaves.
  useLayoutEffect(() => {
    return () => {
      const el = item.current;
      const now = document.activeElement;
      if (!live.current || !el || !(el.contains(now) || (had.current && (!now || now === document.body)))) return;
      const sel = dots || (el.matches("details") ? PANEL_DOTS : ROW_DOTS);
      const kin = (n: Element | null): n is Element => !!n && n.localName === el.localName && (!el.classList.length || n.classList.contains(el.classList[0]));
      const heads = (n: Element | null): (HTMLElement | null)[] =>
        kin(n) ? [n.querySelector<HTMLElement>(sel), n.matches("details") ? n.querySelector<HTMLElement>(":scope > summary") : null] : [];
      const list = [...heads(el.nextElementSibling), ...heads(el.previousElementSibling), ...out.current()];
      queueMicrotask(() => {
        // another part has given the focus meanwhile: it stays there
        const at = document.activeElement;
        if (at && at !== document.body && !el.contains(at)) return;
        const takes = (e: HTMLElement | null | undefined): e is HTMLElement =>
          !!e && e.isConnected && !(e as HTMLButtonElement).disabled && e.getClientRects().length > 0;
        const target = list.find(takes);
        if (!target) return;
        const box = target.getBoundingClientRect();
        target.focus({ preventScroll: box.top >= 0 && box.bottom <= document.documentElement.clientHeight });
      });
    };
  }, []);
}

/**
 * useFocusReturn gives the focus back to the element to holds where a box
 * that held it closes (a repairs box, whose Close is pressed and goes with
 * it): as shown turns off, if the focus was last put in the element of within
 * (useFocusTrail) and is on the page's body now, it goes to to. A user who
 * clicked elsewhere meanwhile keeps the focus there. The focus is given in the
 * drawing that closes the box, in its own turn.
 */
export function useFocusReturn(shown: boolean, within: RefObject<Element | null>, to: RefObject<HTMLElement | null>): void {
  const was = useRef(shown);
  const had = useFocusTrail(within);
  useLayoutEffect(() => {
    const closed = was.current && !shown;
    was.current = shown;
    const at = document.activeElement;
    if (closed && had.current && (!at || at === document.body)) to.current?.focus();
  }, [shown, to, had]);
}
