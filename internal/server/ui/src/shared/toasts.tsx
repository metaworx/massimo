// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toasts.tsx
 *
 * The list of the messages at the page's foot (AP UiCleanup), drawn into
 * #toasts (partials/toast.html and connect.html): the oldest at the foot,
 * newer ones above, each with its own time; where they are taller than the
 * window the list scrolls (style.css .toasts).
 */

import { mounter } from "./region";
import { ToastCard } from "./toastcard";
import { messages } from "./toaststore";

/** Toasts is the cards of the messages, the newest at the top. */
function Toasts() {
  return <>{[...messages.value].reverse().map((e) => <ToastCard key={e.id} entry={e} message={e.message} at={e.startTime} />)}</>;
}

/** mountToasts draws the list into the page's #toasts, once; a page without it draws none. */
export const mountToasts = mounter("toasts", () => <Toasts />);
