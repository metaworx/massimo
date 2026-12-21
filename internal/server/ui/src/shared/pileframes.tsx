// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/pileframes.tsx
 *
 * PileFrames are the two frames of a pile behind its front element (AP
 * AppPages v2.2, Block 33): the layer behind the front, which lets no click
 * or selection through, and in it a frame for each element that lies hidden,
 * at most two, a card's look stepped up and to the right behind the front,
 * with a kind's colour as its left mark (style.css, .toast-shadow and
 * .toast-strip). The message pile's front card draws them (PileFront), and
 * so does the connect page's sheet while others wait behind it
 * (sheetwait.tsx).
 *
 * It knows nothing of what lies behind: the caller says how many frames
 * show and in which kind, and sets the steps (--s1, --s2) and the layer's
 * place.
 */

import type { ToastKind } from "./toastkinds";

/** The two frames of a pile behind its front, the far one drawn first. */
const FRAMES = ["far", "near"] as const;

/**
 * PileFrames draws the layer and its two frames: behind holds the kinds of
 * the hidden elements in order, the near frame's first; a frame without a
 * kind stays off.
 */
export function PileFrames({ behind = [] }: { behind?: readonly ToastKind[] }) {
  return (
    <span class="toast-shadow" aria-hidden="true">
      {FRAMES.map((name) => {
        const tone = behind[name === "near" ? 0 : 1];
        return <i key={name} class={"toast-strip " + name + (tone ? " on" : "")} data-kind={tone} />;
      })}
    </span>
  );
}
