// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/pilefront.tsx
 *
 * PileFront is the front of the pile of messages at the page's foot (AP
 * UiCleanup, D84-A, Block 10) as one component: the front card and its bar
 * in one wrapper, two boxes of one width and one left edge, the card above
 * and the bar below, 4 px apart, each with its own border, and frames behind
 * the card for the cards that lie hidden. It knows nothing of the toasts'
 * model: which card is in front and what lies behind it is the caller's, and
 * so is the wrapper's place and height (a cell of the column, toasts.tsx).
 *
 *   behind  at most two kinds, those of the pile's second and third card, in
 *           order: a frame for each, a card's look stepped up and to the right
 *           behind the card at its height, with its kind's colour as its left
 *           mark; none or an empty array: no frames
 *   card    the card slot: the card itself, its time line along its foot
 *           included; it stands above the bar's room
 *   bar     the bar slot: handed in as it is; none draws no bar, and the card
 *           stands at the wrapper's foot. It comes before the card in the
 *           page's order, so that the keyboard reaches its buttons first
 *           (the card's own controls open the pile, toastgesture.ts)
 *
 * The wrapper owns the layer behind the card and the frames, which lets no
 * click or selection through to the page, and the card's room (style.css,
 * --room, which the column's cell sets); the bar's own look and whether it
 * shows are the cell's classes (toasts.tsx). Every cell of the column is one:
 * a preview, a card hidden in the pile, a leaving card have no frames and
 * no bar, so that a card is the same element whether it stands over the
 * pile or is its front, and keeps its focus, its selection and its
 * pointer's hold when it changes from one to the other.
 */

import type { ComponentChildren } from "preact";
import type { ToastKind } from "./toastkinds";

/** The two frames of a pile behind its front card, the far one drawn first. */
const FRAMES = ["far", "near"] as const;

/** PileFront draws the wrapper of a card: see the file's comment. */
export function PileFront({ behind = [], card, bar }: { behind?: readonly ToastKind[]; card: ComponentChildren; bar?: ComponentChildren }) {
  return (
    <>
      <span class="toast-shadow" aria-hidden="true">
        {FRAMES.map((name) => {
          const tone = behind[name === "near" ? 0 : 1];
          return <i key={name} class={"toast-strip " + name + (tone ? " on" : "")} data-kind={tone} />;
        })}
      </span>
      <div class="toast-under pile-under" aria-hidden="true" />
      {bar ? <div class="toast-barslot">{bar}</div> : null}
      <div class="toast-slot">{card}</div>
    </>
  );
}
