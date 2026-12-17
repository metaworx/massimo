// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastbar.tsx
 *
 * The bar under the pile's front card (AP UiCleanup, D84-A, Block 10): the
 * counts of the cards of the pile, one per kind with the kind's sign, and
 * "send the front message to the back" at its right end; the pile's toggle
 * and Clear all come with Block 11, the help "?" with Block 13. It stands
 * in PileFront's bar slot (pilefront.tsx) and shows from two cards in the
 * pile (toasts.tsx), 42 px high with a mouse and 50 px with touch, with a
 * 4 px gray left edge. Its counts say their words to a screen reader ("2
 * errors, 1 warning"); where the numbers do not fit side by side they come
 * closer, and then each stands under its sign.
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { IconButton } from "./icon";
import { useLang } from "./lang";
import { ToastSign } from "./toastsign";
import { frame, pileView, stashOff, stashOne } from "./toaststore";

/** words is what the counts tell in words, kind by kind. */
export function words(counts: readonly (readonly [string, number])[]): string {
  return counts.map(([kind, n]) => tn("toast.count." + kind, n)).join(", ");
}

/** ToastBar is the bar of the pile's front card. */
export function ToastBar() {
  useLang();
  void frame.value;
  const { counts } = pileView.value;
  const box = useRef<HTMLSpanElement>(null);
  // every count in sight on one line: closer together where a row of them is too wide, and then each number under its sign
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    el.classList.remove("tight", "stack");
    for (const cls of ["tight", "stack"]) {
      if (el.scrollWidth <= el.clientWidth) return;
      el.classList.add(cls);
    }
  });
  const off = stashOff();
  return (
    <div class="toast-bar">
      <span ref={box} class="toast-counts" role="img" aria-label={words(counts)}>
        {counts.map(([kind, n]) => (
          <span key={kind} class="toast-chip" data-kind={kind}>
            <ToastSign kind={kind} />
            {String(n)}
          </span>
        ))}
      </span>
      <IconButton symbol="icon-basket-one" cls="toast-one" iconCls="ni toast-basket" label={t("toast.stashOne")} aria-disabled={off ? "true" : undefined}
        onClick={() => {
          if (!stashOff()) stashOne();
        }} />
    </div>
  );
}
