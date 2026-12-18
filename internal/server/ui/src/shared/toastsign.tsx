// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastsign.tsx
 *
 * The signs of the five kinds of message at the page's foot (AP UiCleanup,
 * Block 10), which the bar's counts show: an octagon with an exclamation mark
 * for an error, a circle with a question mark for a question, a triangle with
 * an exclamation mark for a warning, a tick for a success and a rounded
 * square with an i for an info message. Each stands in its kind's colour (the
 * card's left edge's, style.css .toast-sign) with its mark in the card's
 * colour, so that the shape tells the kind apart where colours do not. Drawn
 * as elements, never as markup written into the page.
 */

import type { ToastKind } from "./toastkinds";

/** ToastSign is the sign of kind, 16 px, hidden from a screen reader: the count that holds it says the kind in words. */
export function ToastSign({ kind }: { kind: ToastKind }) {
  return (
    <svg class={"toast-sign toast-sign-" + kind} viewBox="0 0 16 16" aria-hidden="true">
      {kind === "error" ? (
        <>
          <path fill="currentColor" d="M5 .5h6L15.5 5v6L11 15.5H5L.5 11V5z" />
          <path class="mark" d="M8 4v4.5M8 11.6v.1" />
        </>
      ) : kind === "question" ? (
        <>
          <circle fill="currentColor" cx="8" cy="8" r="7.8" />
          <path class="mark" d="M5.8 6.1a2.2 2.2 0 1 1 3.3 1.9c-.8.5-1.1.8-1.1 1.6M8 12v.1" />
        </>
      ) : kind === "warning" ? (
        <>
          <path fill="currentColor" stroke="currentColor" stroke-width="1" stroke-linejoin="round" d="M8 1l7.5 13.7H.5z" />
          <path class="mark" d="M8 6.2v3.4M8 12.4v.1" />
        </>
      ) : kind === "success" ? (
        <path fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" d="M2 8.5l4 4 8-9" />
      ) : (
        <>
          <rect fill="currentColor" x=".5" y=".5" width="15" height="15" rx="3.5" />
          <path class="mark" d="M8 7.3V12M8 4.2v.1" />
        </>
      )}
    </svg>
  );
}
