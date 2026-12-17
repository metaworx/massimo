// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastkinds.ts
 *
 * The kinds of a message at the page's foot (AP UiCleanup, D92-A), in the
 * order they are listed: what something reports, not where it comes from (a
 * notification takes the kind of what it reports, notify.js). Each is a
 * colour of the card's edge (style.css, .toast-card[data-kind]): error
 * --bad, question --accent, warning --warn-mark, success --ok, info --muted.
 * A success, a warning and an info message go by themselves once read
 * (timesOut); an error and a question stay until closed.
 */

/** The kinds, in their order. */
export const TOAST_KINDS = ["error", "question", "warning", "success", "info"] as const;

/** A kind of message. */
export type ToastKind = (typeof TOAST_KINDS)[number];

/** kindOf is kind where it is one of the kinds, else "info": a plain script's caller is not type-checked. */
export function kindOf(kind: string | undefined): ToastKind {
  return TOAST_KINDS.find((k) => k === kind) ?? "info";
}

/** timesOut says whether a message of the kind goes by itself after its reading time. */
export function timesOut(kind: ToastKind): boolean {
  return kind === "success" || kind === "warning" || kind === "info";
}
