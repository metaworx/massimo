// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/column.tsx
 *
 * A column of its own at the right of rows, a tinted band with a heading
 * (AP SecondFactor v1.14, Block 17): My settings' "only on this device"
 * and Capabilities for every role's "needs 2FA". The column is what the
 * two share; each page draws its own rows: ColumnHead is the cell over
 * the column, ColumnRow a row with anything on the left and the cell's
 * content, ColumnGroup a title's row between two groups. cls adds the
 * caller's classes to the row, cellCls to its cell in the column.
 */

import type { ComponentChildren, Ref } from "preact";
import { GroupTitle } from "./grouptitle";

/** classes joins the part's class with the caller's. */
function classes(own: string, more?: string): string {
  return more ? own + " " + more : own;
}

/** ColumnHead is the column's heading, label, with its tooltip, title. */
export function ColumnHead({ label, title, cls, cellCls }: { label: string; title: string; cls?: string; cellCls?: string }) {
  return (
    <div class={classes("col-head", cls)}>
      <span />
      <span class={classes("col-cell col-colhead", cellCls)} title={title}>{label}</span>
    </div>
  );
}

/** ColumnRow is a row: its children on the left, cell in the column, empty without one; last ends the column's rounded foot. */
export function ColumnRow({ cell, last, cls, cellCls, children }: {
  cell?: ComponentChildren;
  last?: boolean;
  cls?: string;
  cellCls?: string;
  children: ComponentChildren;
}) {
  return (
    <div class={classes(last ? "col-row col-last" : "col-row", cls)}>
      {children}
      <span class={classes("col-cell", cellCls)}>{cell}</span>
    </div>
  );
}

/**
 * ColumnGroup is the row of a title between two groups of rows, the column
 * running through it: the title is the shared section title (GroupTitle,
 * AP Dropdowns v1.3, Block 8) in the row's first cell, the column's cell
 * empty; end is content at the right end of the title's row (its ⋯), and
 * titleRef the title's element.
 */
export function ColumnGroup({ title, end, titleRef, cls, cellCls }: {
  title: string;
  end?: ComponentChildren;
  titleRef?: Ref<HTMLHeadingElement>;
  cls?: string;
  cellCls?: string;
}) {
  return (
    <div class={classes("col-group", cls)}>
      <GroupTitle title={title} end={end} titleRef={titleRef} />
      <span class={classes("col-cell", cellCls)} />
    </div>
  );
}
