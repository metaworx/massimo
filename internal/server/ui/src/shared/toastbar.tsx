// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastbar.tsx
 *
 * The bar under the pile's front card (AP UiCleanup, D84-A, D93-A, Block 10,
 * 11 and 13): the help "?" at its left end (toasthelp.tsx), the counts of
 * the cards, one per kind with the kind's sign (of the pile's cards while it
 * is closed, of all cards while it is open), then "send the front message to
 * the back" while it is closed or "Clear all" (toastclear.tsx) while it is
 * open, and at its right end the toggle that opens the pile or closes it. It
 * stands in PileFront's bar slot (pilefront.tsx) and shows from two cards in
 * the pile, or while the pile is open (toasts.tsx), 42 px high with a mouse
 * and 50 px with touch, with a 4 px gray left edge. Its counts say their
 * words to a screen reader ("2 errors, 1 warning"); where the numbers do not
 * fit side by side they come closer, and then each stands under its sign. The
 * toggle's label says what a press does ("Open all messages", "Close the
 * pile"); its icon is the basket with the chevron turned over where it opens.
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { HelpButton } from "./help";
import { IconButton } from "./icon";
import { useLang } from "./lang";
import { clearButton, clearOpen, toggleClear } from "./toastclear";
import { HELP_ID, helpButton, helpCovers, helpOpen, toggleHelp } from "./toasthelp";
import { ToastSign } from "./toastsign";
import { frame, pileOpen, pileView, stashOff, stashOne, togglePile } from "./toaststore";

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
  const open = pileOpen.value;
  return (
    <div class="toast-bar">
      <HelpButton id={HELP_ID} label={t("toast.help.what")}
        box={{ open: helpOpen.value, toggle: toggleHelp, buttonRef: helpButton, title: t("toast.help.title"), cls: "toast-one toast-help-btn", inert: helpCovers.value }} />
      <span ref={box} class="toast-counts" role="img" aria-label={words(counts)}>
        {counts.map(([kind, n]) => (
          <span key={kind} class="toast-chip" data-kind={kind}>
            <ToastSign kind={kind} />
            {String(n)}
          </span>
        ))}
      </span>
      {open ? (
        <IconButton symbol="icon-basket-clear" cls="toast-one toast-clearall" iconCls="ni toast-basket" label={t("toast.clearAll")} buttonRef={clearButton}
          aria-haspopup="dialog" aria-expanded={clearOpen.value ? "true" : "false"} onClick={toggleClear} />
      ) : (
        <IconButton symbol="icon-basket-one" cls="toast-one toast-stash" iconCls="ni toast-basket" label={t("toast.stashOne")} aria-disabled={off ? "true" : undefined}
          onClick={() => {
            if (!stashOff()) stashOne();
          }} />
      )}
      <IconButton symbol={open ? "icon-basket-pile" : "icon-basket-open"} cls="toast-one toast-toggle" iconCls="ni toast-basket"
        label={open ? t("toast.pile.close") : t("toast.pile.open")} onClick={() => togglePile()} />
    </div>
  );
}
