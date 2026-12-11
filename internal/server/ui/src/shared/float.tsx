// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/float.tsx
 *
 * Float is the floating box for any content (AP Dropdowns v1.0, Block 2): a
 * box under a button that is there and stays there, drawn in the caller's
 * markup beside it, open while the caller says (open) and closed by asking
 * the caller (onClose), placed and closed as popup.ts says. Its content
 * scrolls where the box does not fit the window; what the caller gives as
 * foot, a question's answers, stays in view under it. With keep its content
 * stays drawn, hidden, while the box is closed, so that what was typed in it
 * is there when it opens again, until a sign-out drops it.
 *
 * It imports Preact, its signals, popup.ts and cls.ts alone, so that a
 * bundle of its own, the app's page's, can have it.
 */

import { type ComponentChildren, Fragment, type RefObject } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { hid } from "./cls";
import { signOuts, useFloating } from "./popup";

/**
 * Float draws the box: button is the ref of the button it floats from, whose
 * region sets its aria-expanded and aria-controls (id) and moves the focus
 * into the box as it opens, in a layout effect, which runs once the box is
 * placed, and back to the button where an action of the box closes it (Escape
 * does by itself). open and onClose are the caller's state; onClose is asked
 * by Escape, a click outside, a change of page and a sign-out, and by another
 * box opening. held, while something is being sent, keeps it open against all
 * of these but the sign-out. role is the box's, "dialog" by default, and
 * label or labelledBy name it; cls is added to its class "float".
 */
export function Float({ button, open, onClose, held, keep, id, cls, role, label, labelledBy, foot, children }: {
  button: RefObject<HTMLElement | null>;
  open: boolean;
  onClose: () => void;
  held?: boolean;
  keep?: boolean;
  id?: string;
  cls?: string;
  role?: "dialog" | "alertdialog" | "group";
  label?: string;
  labelledBy?: string;
  foot?: ComponentChildren;
  children?: ComponentChildren;
}) {
  const box = useRef<HTMLDivElement>(null);
  const place = useFloating(open, { button: () => button.current, box: () => box.current, close: onClose, held: () => !!held, under: true });
  // placed again at every drawing: its content changes, and what lies above its button comes and goes
  useLayoutEffect(() => {
    place();
  });
  const outs = signOuts.value;
  const openedAt = useRef(-1);
  if (open) openedAt.current = outs;
  const drawn = open || (!!keep && openedAt.current === outs);
  return (
    <div ref={box} id={id} class={"float" + (cls ? " " + cls : "") + hid(!open)} role={role || "dialog"} aria-label={label} aria-labelledby={labelledBy}>
      {drawn && (
        <Fragment key={outs}>
          <div class="float-body">{children}</div>
          {foot && <div class="float-foot">{foot}</div>}
        </Fragment>
      )}
    </div>
  );
}
