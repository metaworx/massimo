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
 * tip.tsx) and picking nothing. A tab may carry an id and the id of the
 * panel it controls (aria-controls), and a mark drawn inside it after its
 * label (a state's sign, a dot). The caller keeps which tab is shown and
 * draws its panel.
 */

import type { ComponentChildren } from "preact";
import { useTipOn } from "./tip";

/**
 * A tab: its key, its label, classes it adds to tab (a capability's needs-…), and whether it is unavailable (off), showing the row's why instead of being picked;
 * id is its button's, controls the id of the panel it controls, mark what is drawn inside the button after its label.
 */
export interface Tab {
  key: string;
  label: string;
  cls?: string;
  off?: boolean;
  id?: string;
  controls?: string;
  mark?: ComponentChildren;
}

/**
 * Tabs is the row (its class cls) with the tab list (listCls, named label
 * for a screen reader): tabs, current the key of the one shown, onPick
 * told of a click on one that is available, why the reason the tabs that
 * are off show instead; children follow the list in the row. A page whose
 * tabs look otherwise gives tabCls (the button's class, "tab" where not
 * given), currentCls (the shown one's, "active") and labelCls, which wraps
 * each label in a span of that class.
 */
export function Tabs({ cls, listCls, label, tabs, current, onPick, why, tabCls, currentCls, labelCls, children }: {
  cls: string;
  listCls: string;
  tabCls?: string;
  currentCls?: string;
  labelCls?: string;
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
          <button key={tb.key} type="button" id={tb.id} class={(tabCls || "tab") + (tb.cls ? " " + tb.cls : "") + (tb.key === current ? " " + (currentCls || "active") : "")} role="tab"
            data-tab={tb.key} aria-selected={tb.key === current ? "true" : "false"} aria-controls={tb.controls} {...(tb.off ? tip.greyed : { onClick: () => onPick(tb.key) })}>
            {labelCls ? <span class={labelCls}>{tb.label}</span> : tb.label}
            {tb.mark}
          </button>
        ))}
      </span>
      {children}
      {tip.box}
    </div>
  );
}
