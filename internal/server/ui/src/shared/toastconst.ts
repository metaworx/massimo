// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastconst.ts
 *
 * The times and sizes of the messages at the page's foot, and of the result
 * lines that stay their text's time (AP UiCleanup, D68-J), in one place:
 * named constants, not settings, but for the three settings of UiCleanup.D75-E
 * and the two fractions of UiCleanup.D81-A (FRACTIONS, which a test may set).
 */

/** The characters a second each reading speed reads (My settings, "Reading speed"). */
export const CHARS_PER_SECOND = { fast: 18, medium: 12, slow: 8 } as const;

/**
 * The most a resting pointer or focus holds a message's time,
 * in ms since it last moved (UiCleanup.D115-A).
 */
export const HOLD_MOST_MS = 30000;

/** The least and the most a text's reading time is, in ms. */
export const READING_LEAST_MS = 2000;
export const READING_MOST_MS = 15000;

/**
 * How much of the window's height the messages above the pile may take,
 * in percent (My settings, "Shown in full"; UiCleanup.D75-E).
 */
export const SHOWN_PERCENTS = [25, 40, 60] as const;
export type ToastShown = (typeof SHOWN_PERCENTS)[number];
/**
 * What the apps' connect page, which has no settings, takes (UiCleanup.D106-A).
 */
export const SHOWN_DEFAULT: ToastShown = 40;

/** The time a preview that is bound for the pile counts from its arrival, in ms. */
export const PREVIEW_MS = 5000;
/** A message whose time is up to this stays a preview until it is gone; a longer one is bound for the pile, in ms. */
export const BRIEF_MS = 10000;
/** An error's or a question's turn at the front of the pile, in ms. */
export const ROUND_MS = 15000;
/** A press this long is a hold: no tap and no swipe, in ms (the open pile's tap reads it, the help names it). */
export const PRESS_MS = 500;
/** A pointer that moves farther than this while it is down, in px, is a drag, no tap. */
export const SLOP = 10;
/** The tapped card flashes this long, in ms (a steady outline with less motion asked for). */
export const FLASH_MS = 1000;
/** Where a scroll arrow has just gone, a tap does nothing for this long, in ms. */
export const GONE_MS = 1000;
/** After a close at the user's hand, a tap on a card does not open the pile this soon, in ms (a double click on a ×). */
export const AFTER_MS = 350;
/** The second click or tap of a double one, this soon after the first opened or closed the pile, does nothing, in ms. */
export const DOUBLE_MS = 500;
/** What the open column fades at its foot, in px (style.css, the mask of .toasts.open.more .toast-view), and the overlap of one page of a scroll with the next. */
export const FADE = 12;
/** The gap between the open column's cards, and the room above its first and below its last, in px (style.css, .toast-view). */
export const TOP = 8;
/** The most the open column is pulled beyond an end by the wheel, in px: the pull goes ever harder toward it (toastscroll.ts, stretch). */
export const PULL_MAX = 160;
/** How much of the wheel's turn beyond an end the column follows at first, as a share (toastscroll.ts, stretch). */
export const PULL_RATE = 0.55;
/** The wheel that stops turning for this long lets the pulled column spring back, in ms. */
export const SPRING_MS = 150;
/** A card dragged to the right by a swipe fades out to this share of its opacity, at the most (toastgesture.ts, swipeable). */
export const SWIPE_FADE_TO = 0.3;
/** After a move the page makes by itself, the buttons of the cards that moved do nothing for this long, in ms. */
export const GUARD_MS = 1000;
/** An error or a question that comes into the place of a card the user cleared has its × and answers off this long, in ms; so has "hide previews" after it moved. */
export const SHIELD_MS = 500;
/** A mouse that moves through a gap of the column keeps what it held this long, in ms. */
export const CROSS_MS = 250;
/** A card's text is shrunk to no less than this high, in px: a line and a half, so that it shows there is more. */
export const LEAST_TEXT = 35;

/**
 * The room above the bar, in px, under which the help takes the whole window
 * instead of the room above its button (UiCleanup.D94-A).
 */
export const HELP_ROOM = 240;

/** The gap between two cards of the column, in px. */
export const GAP = 8;
/** Each hidden card of the pile stands this far up and to the right behind the front card, in px. */
export const STEP = 6;
/** How many hidden cards of the pile show as frames, at most. */
export const EDGES = 2;
/** The gap between the front card and its bar, in px. */
export const NEAR = 4;
/** The column's distance to the window's foot and side, in px (style.css). */
export const FOOT = 16;
/** A button of the bar and of a card stands this high, in px, with a mouse and with touch (style.css, --btn). */
export const BUTTON = { fine: 36, coarse: 44 } as const;
/** The bar's own height is its buttons' and 6 px of its borders and paddings. */
export const BAR_EXTRA = 6;

/**
 * The fractions of UiCleanup.D81-A, in one object so that a test can set
 * others: the ladder falls once the leaving card has gone this part of its way
 * (0: at once), and a swipe closes a card at this part of its width (Block 11).
 */
export const FRACTIONS = {
  LADDER_FALL_FRACTION: 1 / 3,
  SWIPE_COMMIT_FRACTION: 1 / 3,
};

/**
 * The durations the style sheet and the store share: style.css reads them
 * from the custom properties the column sets from these (--toast-move,
 * --toast-slide, --toast-ran, --toast-quick), the store works the wait before
 * the ladder falls out of them and the length of a move, in ms.
 */
export const DURATIONS = {
  /** A card moves to its place (transform, height). */
  move: 350,
  /** A card the user closed goes 48 px to the right and fades. */
  slide: 300,
  /** A card whose time ran out goes off to the right, whole. */
  ran: 450,
  /** After a close of the user's own the next card is there at once. */
  quick: 120,
};

/** The curves of those moves, which the style sheet reads as --toast-ease-move, --toast-ease-slide and --toast-ease-ran. */
export const CURVES = {
  move: [0.2, 0.7, 0.2, 1],
  slide: [0.25, 0.1, 0.25, 1],
  ran: [0.42, 0, 1, 1],
} as const;

/** The custom properties of the column's element that carry DURATIONS and CURVES to the style sheet. */
export function styleProperties(): Record<string, string> {
  const css = (c: readonly number[]) => "cubic-bezier(" + c.join(", ") + ")";
  return {
    "--toast-move": DURATIONS.move + "ms",
    "--toast-slide": DURATIONS.slide + "ms",
    "--toast-ran": DURATIONS.ran + "ms",
    "--toast-quick": DURATIONS.quick + "ms",
    "--toast-ease-move": css(CURVES.move),
    "--toast-ease-slide": css(CURVES.slide),
    "--toast-ease-ran": css(CURVES.ran),
  };
}

/**
 * timeAt is how long a move of ms with the cubic Bézier curve takes to go part
 * (0 to 1) of its way, in ms: the curve's progress solved for its time.
 */
export function timeAt(part: number, ms: number, curve: readonly number[]): number {
  if (part <= 0) return 0;
  if (part >= 1) return ms;
  const [x1, y1, x2, y2] = curve;
  const bez = (s: number, a: number, b: number) => 3 * (1 - s) * (1 - s) * s * a + 3 * (1 - s) * s * s * b + s ** 3;
  let lo = 0;
  let hi = 1;
  for (let k = 0; k < 24; k++) {
    const s = (lo + hi) / 2;
    if (bez(s, y1, y2) < part) lo = s;
    else hi = s;
  }
  return ms * bez((lo + hi) / 2, x1, x2);
}
