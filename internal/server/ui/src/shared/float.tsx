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
 * region sets its aria-expanded and aria-controls (id) and gives the focus
 * back to it where an action of the box closes it (Escape does by itself).
 * align is the button's edge the box lines up with, "right" where not given,
 * or "left"; where the window lacks the room for that, it is moved just far
 * enough to be inside. above puts the box above its button, for one at the
 * window's foot (the bar of the messages' pile): fixed in the window, its
 * foot just over the button, no higher than the room there is above the
 * button, its content scrolling inside where that is less; also in a dialog.
 * With whole, where the room above the button is less than that many px the
 * box takes the whole window instead, over its button (popup.ts, whole).
 * The focus moves into the box as it opens in one of two ways, both once the
 * box is placed: focus, a selector of what in it takes it, or a layout effect
 * of the component that draws Float. One of the box's content would run
 * before the box is placed, and the page would scroll to where it is not yet.
 * placed is told after every placing whether the box takes the whole window, over its button (popup.ts, Floating.placed).
 * leave closes it where the focus moves out of it too, to anything but its
 * button, or a Tab without Shift is pressed on its last control, which may
 * leave the page for the browser's own controls (a box that takes the focus,
 * and the keyboard can leave while it stays over what it explains); the focus
 * is not given back then.
 * grown is a value whose change scrolls the page for the box again, as when it
 * opened: what was read into it came after it was placed.
 * scrolls puts the box's body in the Tab order, for content without a
 * control of its own, which a keyboard could not scroll else; quiet keeps a
 * screen reader from telling the content as the box opens in a live region
 * (the column of messages), where the focus gives it already.
 * open and onClose are the caller's state; onClose is asked by Escape, a
 * click outside, a change of page and a sign-out, and by another box opening.
 * held, while something is being sent, keeps it open against all of these but
 * the sign-out. role is the box's, "dialog" by default, and label or
 * labelledBy name it; cls is added to its class "float"; boxRef, where
 * given, holds the box.
 */
export function Float({ button, boxRef, align = "right", above, whole, open, onClose, held, stays, back, keep, focus, leave, placed, grown, scrolls, quiet, id, cls, role, label, labelledBy, foot, children }: {
  button: RefObject<HTMLElement | null>;
  boxRef?: RefObject<HTMLDivElement | null>;
  align?: "left" | "right";
  above?: boolean;
  whole?: number;
  open: boolean;
  onClose: () => void;
  held?: boolean;
  stays?: boolean;
  back?: () => HTMLElement | null | undefined;
  keep?: boolean;
  focus?: string;
  leave?: boolean;
  placed?: (covering: boolean) => void;
  grown?: unknown;
  scrolls?: boolean;
  quiet?: boolean;
  id?: string;
  cls?: string;
  role?: "dialog" | "alertdialog" | "group";
  label?: string;
  labelledBy?: string;
  foot?: ComponentChildren;
  children?: ComponentChildren;
}) {
  const own = useRef<HTMLDivElement>(null);
  const box = boxRef || own;
  const place = useFloating(open, { button: () => button.current, box: () => box.current, close: onClose, held: () => !!held, stays: () => !!stays, back, under: true, align, above, whole, leave, placed });
  // placed again at every drawing: its content changes, and what lies above its button comes and goes
  useLayoutEffect(() => {
    place();
  });
  // biome-ignore lint/correctness/useExhaustiveDependencies: place is a new function at every drawing; the page is scrolled again where grown changes alone.
  useLayoutEffect(() => {
    if (open && grown) place(true);
  }, [grown]);
  // after the effects above, which have placed it
  // biome-ignore lint/correctness/useExhaustiveDependencies: the focus goes in as it opens, not again where the caller's selector changes
  useLayoutEffect(() => {
    if (open && focus) box.current?.querySelector<HTMLElement>(focus)?.focus();
  }, [open]);
  const outs = signOuts.value;
  const openedAt = useRef(-1);
  if (open) openedAt.current = outs;
  const drawn = open || (!!keep && openedAt.current === outs);
  return (
    <div ref={box} id={id} class={"float" + (cls ? " " + cls : "") + hid(!open)} role={role || "dialog"} aria-label={label} aria-labelledby={labelledBy}
      aria-live={quiet ? "off" : undefined}>
      {drawn && (
        <Fragment key={outs}>
          <div class="float-body" tabIndex={scrolls ? 0 : undefined}>{children}</div>
          {foot && <div class="float-foot">{foot}</div>}
        </Fragment>
      )}
    </div>
  );
}
