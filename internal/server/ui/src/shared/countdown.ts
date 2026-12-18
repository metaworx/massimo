// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/countdown.ts
 *
 * A time that runs only while what shows it can be seen and nobody holds it
 * (AP UiCleanup): a result line's (result.tsx) and a message's at the page's
 * foot (toaststore.ts). Countdown keeps the time left, counts it in steps of
 * a quarter second while one of the elements it watches is drawn (not in a
 * page, a card or a fold that is hidden), and where the element says so also
 * in view, and the page's window is shown; it calls what is to happen at its
 * end; useHold holds it while the pointer or
 * the focus is on an element, for a message at most 30 s since either last
 * moved. A countdown without a time never ends and runs no timer.
 */

import type { RefObject, TargetedFocusEvent } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";

/** How often a countdown with a time looks whether it can be seen. */
const TICK_MS = 250;

/** seen is whether an element can be seen: not in a page, a card or a fold that is hidden. */
function seen(el: HTMLElement): boolean {
  // a browser without checkVisibility (an older Safari) is asked whether it draws it at all
  return el.checkVisibility?.() ?? el.getClientRects().length > 0;
}

/** Countdown is one time, run while it is seen and not held. */
export class Countdown {
  /** The time left, null before it is set and where there is no end. */
  private left: number | null = null;
  /** When it was last counted (performance.now), and whether it ran from then on. */
  private at = 0;
  private running = false;
  private timer: ReturnType<typeof setTimeout> | null = null;
  /** What shows it on the page, each with what else it takes to be seen. */
  private readonly shown = new Map<HTMLElement, ((el: HTMLElement) => boolean) | undefined>();
  /** How many hold it. */
  private holds = 0;
  private over = false;
  /** The time it has run, in ms. */
  elapsed = 0;

  constructor(private readonly ended: () => void) {}

  /** start gives it a time of ms, 0 none, where it has none yet: a line drawn again does not start anew. */
  start(ms: number): void {
    if (this.left === null) this.left = ms || null;
    this.tick();
  }

  /** restart gives it a whole new time of ms, 0 none, as for a message updated. */
  restart(ms: number): void {
    this.left = ms || null;
    this.elapsed = 0;
    this.running = false;
    this.over = false;
    this.tick();
  }

  /**
   * watch counts while el is on the page and seen, and, where given, view
   * says so (a card scrolled out of its list is not seen); it returns what
   * takes it off.
   */
  watch(el: HTMLElement, view?: (el: HTMLElement) => boolean): () => void {
    this.shown.set(el, view);
    this.tick();
    return () => {
      this.shown.delete(el);
      this.tick();
    };
  }

  /** hold holds it; it returns what lets it go, once. */
  hold(): () => void {
    this.holds++;
    this.tick();
    let held = true;
    return () => {
      if (!held) return;
      held = false;
      this.holds--;
      this.tick();
    };
  }

  /** stop ends it for good: nothing is counted or called any more. */
  stop(): void {
    this.over = true;
    this.clear();
  }

  private clear(): void {
    if (this.timer !== null) clearTimeout(this.timer);
    this.timer = null;
  }

  /**
   * tick takes off what is left the time run since the last look, at most a
   * look's worth (a page the browser holds still is not seen), ends at its
   * end, and looks again: the time runs from now while something that shows
   * it can be seen, the page's window shown, and none holds it. Without
   * anything on the page it waits for one.
   */
  private tick(): void {
    this.clear();
    if (this.left === null || this.over) return;
    const now = performance.now();
    if (this.running) {
      const run = Math.min(now - this.at, TICK_MS);
      this.left -= run;
      this.elapsed += run;
    }
    this.at = now;
    if (this.left <= 0) {
      this.over = true;
      this.ended();
      return;
    }
    this.running = !this.holds && document.visibilityState !== "hidden" && [...this.shown].some(([el, view]) => seen(el) && (!view || view(el)));
    if (this.shown.size) this.timer = setTimeout(() => this.tick(), Math.ceil(Math.min(TICK_MS, this.left)));
  }
}

/** The handlers useHold gives an element. */
export interface HoldProps {
  onPointerEnter: () => void;
  onPointerMove: () => void;
  onPointerLeave: () => void;
  onFocusIn: () => void;
  onFocusOut: (ev: TargetedFocusEvent<HTMLElement>) => void;
}

/**
 * useResting is a state that moved() sets and left() clears, and that goes by
 * itself most ms after the last moved(); with most 0 it stays until left().
 */
function useResting(most: number): [boolean, () => void, () => void] {
  const [on, setOn] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const stop = () => clearTimeout(timer.current);
  useLayoutEffect(() => () => clearTimeout(timer.current), []); // an element gone takes its timer with it
  const moved = () => {
    stop();
    if (most) timer.current = setTimeout(() => setOn(false), most);
    setOn(true);
  };
  const left = () => {
    stop();
    setOn(false);
  };
  return [on, moved, left];
}

/**
 * useHold holds clock while the pointer or the focus is on the element of
 * ref, whose props the handlers returned are. there is whether the element
 * is on the page to be held: hidden, it is told of neither leaving, and the
 * hold goes. With most, the pointer and the focus each hold at most most ms
 * since they last moved (AP UiCleanup, D115-A): one that rests lets the time
 * run on, and a movement holds it anew.
 */
export function useHold(clock: Countdown | null, ref: RefObject<HTMLElement | null>, there = true, most = 0): HoldProps {
  const [over, pointerMoved, pointerLeft] = useResting(most);
  const [within, focusMoved, focusLeft] = useResting(most);
  const held = over || within;
  useLayoutEffect(() => (clock && held ? clock.hold() : undefined), [clock, held]);
  // an element hidden under the pointer, or with the focus in it, is told of neither leaving
  useLayoutEffect(() => {
    if (!there) pointerLeft();
    if (within && !ref.current?.contains(document.activeElement)) focusLeft();
  });
  return {
    onPointerEnter: pointerMoved,
    onPointerMove: pointerMoved,
    onPointerLeave: pointerLeft,
    onFocusIn: focusMoved,
    onFocusOut: (ev) => {
      if (!ref.current?.contains(ev.relatedTarget as Node | null)) focusLeft();
    },
  };
}
