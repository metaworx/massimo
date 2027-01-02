// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/pagehold.ts
 *
 * The page behind a dialog holds still: while one is shown, a wheel, a
 * finger or a key scrolls the dialog, where it has more than it shows, or
 * nothing, never the page, and a pull down does not reload it in a phone's
 * browser (style.css .page-held). Every dialog of the web page and of the apps'
 * connect page asks for it (dialog.tsx, connect/sheets.tsx).
 */

import { useLayoutEffect } from "preact/hooks";

/** How many dialogs hold the page. */
let holds = 0;

/**
 * hold keeps the page from being scrolled until the function it returns
 * is called. The scroll bar goes with it, so its room is kept where the
 * page had one: the page does not move sideways (style.css .page-held).
 */
function hold(): () => void {
  const root = document.documentElement;
  if (!holds++) {
    root.classList.toggle("bar-kept", window.innerWidth > root.clientWidth);
    root.classList.add("page-held");
  }
  return () => {
    if (!--holds) root.classList.remove("page-held", "bar-kept");
  };
}

/** usePageHold holds the page while shown is true. */
export function usePageHold(shown: boolean): void {
  useLayoutEffect(() => (shown ? hold() : undefined), [shown]);
}
