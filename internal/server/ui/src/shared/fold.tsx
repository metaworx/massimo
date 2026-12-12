// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/fold.tsx
 *
 * A fold that opens and closes, as components.js' detailsPanel built a
 * panel: a details whose open state the caller keeps (live state, so that
 * it outlives the fold's being drawn in another place), told of every
 * open and close the user makes. The toggle event a details fires when it
 * is made open, or when the caller's state opens it, is not the user's,
 * and is not passed on.
 */

import type { ComponentChildren, HTMLAttributes, RefObject } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";

/**
 * useFocusTrail says whether the focus was last put in the element of within,
 * for a part that gives the focus on as what held it goes (a fold taken from
 * the page, a run or a box that ends). Where the element that has the focus
 * goes or turns off, the focus is on the page's body and says nothing of where
 * the user was; this does: it follows the element that last took the focus or
 * was pressed (focusin and pointerdown on the document, from the part's mount
 * on, while on), and the ref it returns holds whether that element lies in
 * within. A click on plain text is a press too, which takes the focus out, so
 * a user who went elsewhere is not followed back. It reads no global of the
 * web page.
 */
export function useFocusTrail(within: RefObject<Element | null>, on = true) {
  const had = useRef(false);
  useLayoutEffect(() => {
    if (!on) return;
    const track = (ev: Event) => {
      had.current = !!within.current?.contains(ev.target as Node);
    };
    document.addEventListener("focusin", track);
    document.addEventListener("pointerdown", track);
    return () => {
      document.removeEventListener("focusin", track);
      document.removeEventListener("pointerdown", track);
    };
  }, [within, on]);
  return had;
}

/**
 * Fold is a details of the class cls ("panel cube-panel"; a plain fold
 * without "panel"), open as the caller says, onToggle told of the user's
 * open and close; summary is what its summary shows (FoldHead for a
 * panel's name, serial and badges), summaryProps its summary's attributes
 * (a tabIndex, a click handler), the rest the fold's body; data are its
 * data- attributes, id its element's (a fold the page names).
 *
 * leaveTo is the focus's way out of a fold in a list of such folds, the
 * panels of one parent (AP Dropdowns v1.3, Block 10). It covers a fold that
 * is taken away from the page, whatever takes it: a Remove answered Yes, a
 * poll or a change from another browser that the list no longer has it
 * after; it does not cover a fold that is only closed, a question's Cancel
 * or a form's closing, which give the focus back to their button
 * (useAsk), nor a row that is no fold. The focus counts as the fold's where
 * it is in it as the fold goes, or was last put there and no other element
 * nor click has had it since: a Yes presses a button that is off while its
 * request runs, which leaves the focus on the page's body. It goes to the
 * first of these that can take it (in the page, not off, drawn): the ⋯ of
 * the next fold of its list, the head of that fold, the ⋯ and the head of
 * the one before, and then the elements leaveTo gives, in order: the list's
 * Add button, which is hidden while the new item's form is open, the
 * buttons that act on the list as a whole, or its card's title. It gives
 * the focus without scrolling the page where the element is in view
 * already. A fold taken away together with its neighbour passes the focus
 * on from one to the next, as each one goes.
 */
export function Fold({ id, cls, open, onToggle, summary, summaryProps, data, leaveTo, children }: {
  id?: string;
  cls: string;
  open: boolean;
  onToggle?: (open: boolean) => void;
  summary: ComponentChildren;
  summaryProps?: HTMLAttributes<HTMLElement>;
  data?: Record<string, string>;
  leaveTo?: () => (HTMLElement | null | undefined)[];
  children?: ComponentChildren;
}) {
  const attrs: Record<string, string> = {};
  for (const [k, v] of Object.entries(data || {})) attrs["data-" + k] = v;
  const ref = useRef<HTMLDetailsElement>(null);
  const to = useRef(leaveTo);
  to.current = leaveTo;
  const had = useFocusTrail(ref, !!leaveTo);
  // as the fold goes, its element and its neighbours still in the page: a part's cleanup runs before its element is taken out
  useLayoutEffect(() => {
    return () => {
      const fold = ref.current;
      const now = document.activeElement;
      if (!to.current || !fold || !(fold.contains(now) || (had.current && (!now || now === document.body)))) return;
      // the fold's ⋯, else its head, which comes first in the document and so cannot be one selector's alternative
      const heads = (f: Element | null) => (f?.matches("details")
        ? [f.querySelector<HTMLElement>(":scope > summary > details.dots > summary"), f.querySelector<HTMLElement>(":scope > summary")] : []);
      const takes = (e: HTMLElement | null | undefined): e is HTMLElement => !!e && e.isConnected && !(e as HTMLButtonElement).disabled && e.getClientRects().length > 0;
      const target = [...heads(fold.nextElementSibling), ...heads(fold.previousElementSibling), ...to.current()].find(takes);
      if (!target) return;
      const at = target.getBoundingClientRect();
      target.focus({ preventScroll: at.top >= 0 && at.bottom <= document.documentElement.clientHeight });
    };
  }, [had]);
  return (
    <details ref={ref} id={id} class={cls} open={open} {...attrs} onToggle={(ev) => {
      const now = ev.currentTarget.open;
      if (now !== open && onToggle) onToggle(now);
    }}>
      <summary {...summaryProps}>{summary}</summary>
      {children}
    </details>
  );
}

/**
 * Foldable is a plain fold of one class, foldable (AP Dropdowns v1.3,
 * Block 8): a Fold with a muted summary of 0.9 rem and the chevron of a
 * panel's or a sub-fold's, for what is rarely used and sits in a card's
 * flow, as My profile's Change password and Second factor (2FA). Its
 * arguments and its toggle are Fold's; cls adds the caller's classes
 * beside foldable. It reads no global of the web page.
 */
export function Foldable({ cls, ...fold }: {
  id?: string;
  cls?: string;
  open: boolean;
  onToggle?: (open: boolean) => void;
  summary: ComponentChildren;
  summaryProps?: HTMLAttributes<HTMLElement>;
  data?: Record<string, string>;
  children?: ComponentChildren;
}) {
  return <Fold {...fold} cls={cls ? "foldable " + cls : "foldable"} />;
}

/**
 * FoldHead is a panel's summary: before (a sign,
 * a count), the name, a monospaced part (a serial), after (a sign of the
 * thing's state after its serial) and the badges, each left out where not
 * given. With menu, the panel's ⋯ (Dots; AP Dropdowns v1.3, Block 10), those
 * wrap in a span of their own, panel-head, and ⋯ follows it: the summary is
 * then a grid of the chevron, the head and ⋯ (style.css), so that ⋯ keeps the
 * top right whatever wraps. The menu takes Dots' keepFold, so that a click in
 * it does not fold the panel.
 */
export function FoldHead({ before, name, mono, after, badges, menu }: {
  before?: ComponentChildren;
  name?: string;
  mono?: string;
  after?: ComponentChildren;
  badges?: ComponentChildren[];
  menu?: ComponentChildren;
}) {
  const shown = (badges || []).filter(Boolean);
  const head = (
    <>
      {before}
      {name && <span class="panel-name">{name}</span>}
      {mono && <span class="mono">{mono}</span>}
      {after}
      {shown.length > 0 && <span class="panel-badges">{shown}</span>}
    </>
  );
  return menu ? (
    <>
      <span class="panel-head">{head}</span>
      {menu}
    </>
  ) : head;
}
