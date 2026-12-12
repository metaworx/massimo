// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/rowgone.ts
 *
 * Where the focus goes when a row of a list goes (AP Dropdowns v1.3, Block
 * 11): a linked account removed, a device removed, here or from another
 * browser, by a read that no longer lists it. The row's ⋯, its open list
 * or a box that floats from it held the focus, and the page would lose it
 * to the body. It reads no global of the web page.
 */

import type { RefObject } from "preact";
import { useLayoutEffect } from "preact/hooks";

/**
 * useFocusWhenGone gives the focus to the ⋯ of the row after row's, else to
 * title, when row goes from the page with the focus in it: on its ⋯, on an
 * item of its menu or in a box that floats from it, the question or the
 * form it opened (drawn in the row's markup). title is a ref of the part's,
 * read as the row leaves: GroupTitle's titleRef, which takes the focus by
 * script, or, where the part draws nothing at all once its last row is gone
 * (the title is removed after the rows' cleanups, so it is still in the page
 * as they run), an element that stays, cardHead. The row is judged as it
 * leaves, while it is still in the page, so that the row after it is known.
 * A row that goes with the focus elsewhere, a field the user is typing in,
 * leaves it where it is.
 */
export function useFocusWhenGone(row: RefObject<HTMLElement | null>, title: RefObject<HTMLElement | null>): void {
  // biome-ignore lint/correctness/useExhaustiveDependencies: the refs are the part's for its life; the cleanup runs once, as the row leaves.
  useLayoutEffect(() => () => {
    const el = row.current;
    const had = document.activeElement;
    if (!el || !had || had === document.body || !el.contains(had)) return;
    const next = el.nextElementSibling?.querySelector<HTMLElement>("details.dots > summary");
    const to = next || title.current;
    if (to?.isConnected) to.focus();
  }, []);
}

/**
 * cardHead is the head button of the card that holds el, the one the page
 * gives the focus to where it shows a card (showCard): where a part's own
 * title goes with its last row, the focus stays there; null where el is in
 * no card.
 */
export function cardHead(el: Element | null): HTMLElement | null {
  return el?.closest(".section-card")?.querySelector<HTMLElement>(".section-fold") ?? null;
}
