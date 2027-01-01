// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/runlock.tsx
 *
 * The lock of a Cube's settings while its run or its restore goes: a
 * control that would change the Cube is aria-disabled, and pressing it
 * says which Cube is sent to, that temperature and mode stay free, and
 * offers Show progress. The server refuses the writes all the same.
 */

import type { RefObject, VNode } from "preact";
import { useRef, useState } from "preact/hooks";
import { pagesPart } from "./pages";
import { ConfirmBox } from "./question";
import { lockOf, show } from "./runs";

/** A Cube's lock as a part follows it. */
export interface Lock {
  /** Its settings are locked. */
  locked: boolean;
  /** A restore is what locks it, which locks names and rooms too. */
  restore: boolean;
  /** press says why, at the control pressed; give it to a control only while locked. */
  press: (control: HTMLElement) => void;
  /** The box that says it, to be drawn beside the control. */
  hint: VNode | null;
}

/** lockWords says which Cube the settings are locked of, and what stays free. */
export function lockWords(serial: string): string {
  const run = lockOf(serial);
  const cube = cubeName(serial);
  const key = run?.kind === "restore" ? "house.locked.restore" : run?.state === "waiting" ? "house.locked.waiting" : "house.locked.running";
  return t(key, { cube });
}

/** useLock is the lock of the Cube's settings. */
export function useLock(serial: string): Lock {
  const run = lockOf(serial);
  const [asked, setAsked] = useState(false);
  const button = useRef<HTMLElement | null>(null);
  const restore = run?.kind === "restore";
  // the run over, the box is gone, and the next run's does not open by itself
  if (asked && !run) setAsked(false);
  return {
    locked: !!run,
    restore,
    press(control) {
      button.current = control;
      setAsked(true);
    },
    hint: asked && run ? (
      <ConfirmBox button={button as RefObject<HTMLElement>} cls="house-lock" text={lockWords(serial)} answers={[
        { type: "escape", cls: "confirm-no", label: t("action.close"), press: (clicked) => {
          setAsked(false);
          if (clicked) button.current?.focus();
        } },
        { type: "default", cls: "confirm-yes", label: t("house.showProgress"), press: () => {
          setAsked(false);
          // a restore is shown where it was started, on that Cube's settings
          if (restore) {
            if (state.serial !== serial || state.apt) selectCube(serial); // an apartment chosen is left too
            pagesPart.showView("cube");
          } else {
            show([serial], () => button.current?.focus());
          }
        } },
      ]} />
    ) : null,
  };
}
