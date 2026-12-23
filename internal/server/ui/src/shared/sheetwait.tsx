// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/sheetwait.tsx
 *
 * SheetWait is what the connect page's open sheet shows while other sheets
 * wait behind it (AP AppPages v2.2, Block 33): a frame behind it for each
 * that waits, two at most, drawn by PileFrames as the message pile's front
 * card has them, and a line that says how many wait, a polite status, so
 * that a screen reader hears one that joins. The sheet's card (style.css,
 * .sheet-card, opaque and in the flow) lies over the frames, so that only
 * their steps show, above it and to its right, as the pile's front card
 * does. The frames pulse once as an ask joins the queue, and not at all
 * where less motion is asked for (style.css, .sheet-wait). The queue
 * (src/connect/queue.ts) gives the sheets' part (src/connect/sheets.tsx,
 * AP AppPages v2.2, Block 34) which sheet has others waiting, how many, and
 * how many asks have joined; sheets.tsx makes the line's text; this knows
 * no sheet.
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { PileFrames } from "./pileframes";

/**
 * SheetWait draws the frames for n waiting sheets and text, the line that
 * says so, empty for none; the frames pulse when joined, the number of asks
 * that have joined the queue so far, has grown.
 */
export function SheetWait({ n, text, joined }: { n: number; text: string; joined: number }) {
  const box = useRef<HTMLSpanElement>(null);
  const before = useRef(joined);
  // an ask that joins: the frames pulse once, again at each one that joins
  useLayoutEffect(() => {
    const el = box.current;
    if (el && n > 0 && joined > before.current) {
      el.classList.remove("pulse");
      void el.offsetWidth; // the animation starts again
      el.classList.add("pulse");
    }
    before.current = joined;
  }, [joined, n]);
  return (
    <span ref={box} class={"sheet-wait" + (n > 0 ? " waits" : "")} onAnimationEnd={() => box.current?.classList.remove("pulse")}>
      <PileFrames behind={n > 0 ? (n > 1 ? ["question", "question"] : ["question"]) : []} />
      <span class="sheet-wait-line muted small" role="status">{n > 0 ? text : ""}</span>
    </span>
  );
}
