// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/dots.tsx
 *
 * The menu ⋯ of what can be done with one thing (AP Dropdowns v1.2, Block
 * 5): a room's tile, a server backup's head, a row of a user's sessions and
 * keys, a Cube backup's row. A Dropdown, so a floating box, whose button
 * shows ⋯.
 */

import { type ComponentChildren, type Ref, type TargetedMouseEvent, toChildArray } from "preact";
import { Dropdown, MENU_BUTTONS } from "./menu";

/**
 * Dots is the menu ⋯: label names its button after what it acts on (its
 * name for a screen reader and, without title, its tooltip), its items are
 * its children (MenuItem), between which the arrow keys move; cls is added
 * to its classes "menu dots" and summaryCls is its button's. busy makes ⋯
 * turn while a request sent from it runs. A choice of an item puts the focus
 * back on ⋯, so that what the item opens gives it back there; a question or
 * a form it opens floats from ⋯ too, the caller handing summaryRef, ⋯'s
 * element, to it (useAsk's ref, Float's button) and drawing it beside the
 * menu. onClick sees every click in the menu (a fold's head, which one must
 * not fold). Without a child that is drawn there is no ⋯: a caller gives
 * each item that may be left out as false.
 */
export function Dots({ label, title, cls, summaryCls, summaryRef, busy, onClick, children }: {
  label: string;
  title?: string;
  cls?: string;
  summaryCls?: string;
  summaryRef?: Ref<HTMLElement>;
  busy?: boolean;
  onClick?: (ev: TargetedMouseEvent<HTMLDetailsElement>) => void;
  children?: ComponentChildren;
}) {
  if (!toChildArray(children).length) return null;
  return (
    <Dropdown cls={cls ? "dots " + cls : "dots"} summaryCls={summaryCls} summaryRef={summaryRef} label={label} title={title} busy={busy} arrows={MENU_BUTTONS}
      focusBack onClick={onClick} summary="⋯">
      {children}
    </Dropdown>
  );
}
