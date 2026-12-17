// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastover.ts
 *
 * Where the column of messages stands among the boxes of the page (AP
 * UiCleanup, D112-B, D107-A, Block 10). The column is outside #page-root,
 * which the password box makes inert, and above that box's layer (style.css);
 * a modal dialog in the browser's top layer (Restore a backup, the second
 * factor box, FormsDialog, the app's fingerprint, move and link boxes) makes
 * everything outside it inert, so while one is open the column stands in it,
 * in the topmost where two are open, and goes back to where it was when the
 * last closes, and where a dialog is taken out of the page with the column
 * in it. While a question box is open the column steps aside and drops
 * nothing, and no time runs (the store's setAside).
 */

import { watchPopups } from "./popup";
import { setAside } from "./toaststore";

/** The modal dialogs in the order they opened, the one that opened last at the end: the top layer's own order. */
const opened: HTMLDialogElement[] = [];

/** topDialog is the modal dialog in the top layer that opened last, null for none. */
function topDialog(): HTMLDialogElement | null {
  const now = [...document.querySelectorAll<HTMLDialogElement>("dialog:modal")];
  for (const d of now) if (!opened.includes(d)) opened.push(d);
  for (let i = opened.length - 1; i >= 0; i--) if (!now.includes(opened[i])) opened.splice(i, 1);
  return opened.at(-1) ?? null;
}

/** asking says whether a question box is open: shown, in the page. */
function asking(): boolean {
  return [...document.querySelectorAll<HTMLElement>(".float.confirm-box")].some((el) => el.getClientRects().length > 0);
}

/**
 * watchOver keeps box, the column's element, where it belongs, and steps it
 * aside for a question box; it returns what takes it off and puts the column
 * back. The column's element is the one thing it moves: what is drawn into it
 * stays.
 */
export function watchOver(box: HTMLElement): () => void {
  const home = box.parentNode;
  const settle = () => {
    const to = topDialog() ?? home;
    if (to && box.parentNode !== to) to.appendChild(box);
    const aside = asking();
    box.classList.toggle("aside", aside);
    setAside(aside);
  };
  const seen = new MutationObserver(settle);
  seen.observe(document.documentElement, { subtree: true, childList: true, attributes: true, attributeFilter: ["open", "hidden"] });
  const stop = watchPopups(settle);
  document.addEventListener("close", settle, true);
  settle();
  return () => {
    seen.disconnect();
    stop();
    document.removeEventListener("close", settle, true);
    if (home && box.parentNode !== home) home.appendChild(box);
    box.classList.remove("aside");
    setAside(false);
  };
}
