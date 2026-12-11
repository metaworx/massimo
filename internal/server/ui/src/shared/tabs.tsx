// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/tabs.tsx
 *
 * A row of tabs as a part: the tabs in a tab list, each a button with its
 * key in data-tab, the one shown active and selected, and what follows
 * the list in the row (a close button). A tab can be unavailable: greyed
 * (aria-disabled, never disabled, which would swallow the tap), a click on
 * it, a tap, Enter or Space showing why in a tip under it (useTipOn,
 * tip.tsx) and picking nothing. The caller keeps which tab is shown and
 * draws its panel.
 */

import type { ComponentChildren } from "preact";
import { useTipOn } from "./tip";

/** A tab: its key, its label, classes it adds to tab (a capability's needs-…), and whether it is unavailable (off), showing the row's why instead of being picked. */
export interface Tab {
  key: string;
  label: string;
  cls?: string;
  off?: boolean;
}

/**
 * Tabs is the row (its class cls) with the tab list (listCls, named label
 * for a screen reader): tabs, current the key of the one shown, onPick
 * told of a click on one that is available, why the reason the tabs that
 * are off show instead; children follow the list in the row.
 */
export function Tabs({ cls, listCls, label, tabs, current, onPick, why, children }: {
  cls: string;
  listCls: string;
  label: string;
  tabs: Tab[];
  current: string;
  onPick: (key: string) => void;
  why?: string;
  children?: ComponentChildren;
}) {
  const tip = useTipOn(why || "");
  return (
    <div class={cls}>
      <span class={listCls} role="tablist" aria-label={label}>
        {tabs.map((tb) => (
          <button key={tb.key} type="button" class={"tab" + (tb.cls ? " " + tb.cls : "") + (tb.key === current ? " active" : "")} role="tab"
            data-tab={tb.key} aria-selected={tb.key === current ? "true" : "false"} {...(tb.off ? tip.greyed : { onClick: () => onPick(tb.key) })}>
            {tb.label}
          </button>
        ))}
      </span>
      {children}
      {tip.box}
    </div>
  );
}
