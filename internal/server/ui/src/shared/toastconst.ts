// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastconst.ts
 *
 * The times of the messages at the page's foot, and of the result lines
 * that stay their text's time (AP UiCleanup, D68-J), in one place: named
 * constants, not settings.
 */

/** The characters a second each reading speed reads (My settings, "Reading speed"). */
export const CHARS_PER_SECOND = { fast: 18, medium: 12, slow: 8 } as const;

/** The most a resting pointer or focus holds a message's time, in ms since it last moved (D115-A). */
export const HOLD_MOST_MS = 30000;

/** The least and the most a text's reading time is, in ms. */
export const READING_LEAST_MS = 2000;
export const READING_MOST_MS = 15000;
