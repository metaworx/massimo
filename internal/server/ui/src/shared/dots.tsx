// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/dots.tsx
 *
 * The menu ⋯ of what can be done with one thing (AP Dropdowns v1.2, Block
 * 5): a room's tile, the head of a server backup, a provider, a role or an
 * integration, a row of a user's sessions and keys, a Cube backup's row. A
 * Dropdown, so a floating box, whose button shows ⋯. It reads no global of
 * the web page.
 */

import { type ComponentChildren, type Ref, type TargetedMouseEvent, toChildArray } from "preact";
import { Dropdown, MENU_BUTTONS } from "./menu";

/**
 * keepFold is Dots' onClick for a ⋯ in a fold's head (FoldHead's menu; a
 * server backup's, a provider's, a role's, an integration's; AP Dropdowns
 * v1.3, Block 10): the head is the fold's summary, whose click folds it, so
 * a click in the menu, other than on the menu's own button, which opens the
 * menu alone, is kept from folding it. The menu is the event's current
 * target, its button the first summary in it. A box that floats from the
 * menu and is drawn in the head too (a Cube's questions, Block 12) sits in an
 * element of its own, the current target there, which holds no summary: every
 * click in it is kept from folding the panel.
 */
export function keepFold(ev: TargetedMouseEvent<HTMLElement>): void {
  const own = ev.currentTarget.querySelector(":scope > summary");
  if (!own || !own.contains(ev.target as Node)) ev.preventDefault();
}

/**
 * Dots is the menu ⋯: label names its button after what it acts on (its
 * name for a screen reader and, without title, its tooltip), its items are
 * its children (MenuItem), between which the arrow keys move; cls is added
 * to its classes "menu dots" and summaryCls is its button's. busy makes ⋯
 * turn while a request sent from it runs. A choice of an item puts the focus
 * back on ⋯, so that what the item opens gives it back there; a question or
 * a form it opens floats from ⋯ too, the caller handing summaryRef, ⋯'s
 * element, to it (useAsk's ref, Float's button) and drawing it beside the
 * menu. onClick sees every click in the menu (a fold's head, which keepFold
 * keeps from folding), onOpen and onClose are told as the menu opens and closes. Without a child that is drawn there is no ⋯: a caller gives
 * each item that may be left out as false.
 */
export function Dots({ label, title, cls, summaryCls, summaryRef, busy, onClick, onOpen, onClose, children }: {
  label: string;
  title?: string;
  cls?: string;
  summaryCls?: string;
  summaryRef?: Ref<HTMLElement>;
  busy?: boolean;
  onClick?: (ev: TargetedMouseEvent<HTMLDetailsElement>) => void;
  onOpen?: () => void;
  onClose?: () => void;
  children?: ComponentChildren;
}) {
  if (!toChildArray(children).length) return null;
  return (
    <Dropdown cls={cls ? "dots " + cls : "dots"} summaryCls={summaryCls} summaryRef={summaryRef} label={label} title={title} icon busy={busy} arrows={MENU_BUTTONS}
      focusBack onClick={onClick} onOpen={onOpen} onClose={onClose} summary="⋯">
      {children}
    </Dropdown>
  );
}
