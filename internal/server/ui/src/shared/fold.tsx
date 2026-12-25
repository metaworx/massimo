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

import type { ComponentChildren, HTMLAttributes } from "preact";
import { useRef } from "preact/hooks";
import { useHandover } from "./handover";

/**
 * Fold is a details of the class cls ("panel cube-panel"; a plain fold
 * without "panel"), open as the caller says, onToggle told of the user's
 * open and close; summary is what its summary shows (FoldHead for a
 * panel's name, serial and badges), summaryProps its summary's attributes
 * (a tabIndex, a click handler), the rest the fold's body; data are its
 * data- attributes, id its element's (a fold the page names).
 *
 * leaveTo is the focus's way out of a fold in a list of such folds, the
 * panels of one parent (AP Dropdowns v1.3, Block 10): it gives the elements,
 * each null where it is not drawn, that take the focus when no fold next to
 * it can, in order, as useHandover's fallback, whose contract holds for the
 * fold: the list's Add button, which is hidden while the new item's form is
 * open, or its card's ⋯ where that holds the item that adds one (Users,
 * Roles, Sign-in providers; AP Dropdowns v1.4, Block 18), the buttons that
 * act on the list as a whole, or its card's title. It
 * covers a fold that is taken away from the page, whatever takes it: a
 * Remove answered Yes, a poll or a change from another browser that the list
 * no longer has it after; it does not cover a fold that is only closed, a
 * question's Cancel or a form's closing, which give the focus back to their
 * button (useAsk), nor a row that is no fold (useHandover).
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
  useHandover(ref, { fallback: leaveTo || (() => []), on: !!leaveTo });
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
 * wrap in a span of their own, panel-head, and ⋯ follows it: the span is a
 * head row (head-row, style.css), the badges its end (head-end), with ⋯ over
 * its top right, so that ⋯ keeps that place whatever wraps and badges that do
 * not fit end under it. The menu takes Dots' keepFold, so that a click in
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
      {shown.length > 0 && <span class={menu ? "panel-badges head-end" : "panel-badges"}>{shown}</span>}
    </>
  );
  return menu ? (
    <>
      <span class="panel-head head-row">{head}</span>
      {menu}
    </>
  ) : head;
}
