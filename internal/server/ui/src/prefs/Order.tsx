// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/prefs/Order.tsx
 *
 * My settings' order of the cards (AP HomePage v1.1, Block 7), with several
 * Cubes: a row per Cube in the order of the cards, with Move up and Move
 * down, off at the ends, and the setting's "only on this device" switch in
 * the column of the others. A row that moves keeps the focus, on its other
 * button where the one pressed is off now, and a screen reader is told the
 * new place (shared/order.ts). A move is saved at once, as every setting
 * here.
 */

import { useRef } from "preact/hooks";
import { CubeIcon } from "../model/cube";
import { ColumnGroup } from "../shared/column";
import { Icon } from "../shared/icon";
import { useLang } from "../shared/lang";
import { useLook } from "../shared/look";
import { moveCube, moved, orderedCubes } from "../shared/order";
import { DeviceOnly } from "./rows";

/** Order is the group: nothing with one Cube, whose card has no other place. */
export function Order() {
  useLook();
  useLang();
  const list = useRef<HTMLUListElement>(null);
  const cubes = orderedCubes();
  if (cubes.length < 2) return null;
  const move = (serial: string, by: -1 | 1) => {
    moveCube(serial, by);
    // after the drawing: the row has moved, and the button pressed may be off
    requestAnimationFrame(() => {
      const row = list.current?.querySelector('li[data-cube="' + serial + '"]');
      const buttons = [...(row?.querySelectorAll("button") || [])];
      const pressed = buttons[by < 0 ? 0 : 1];
      (pressed?.disabled ? buttons.find((b) => !b.disabled) : pressed)?.focus();
    });
  };
  return (
    <div class="order-group">
      <ColumnGroup cls="order-head" cellCls="dev-cell needs-sync" title={t("settings.order")} cell={<DeviceOnly setting="order" />} />
      <ul ref={list} class="order-list">
        {cubes.map((c, i) => {
          const name = c.name || c.serial;
          return (
            <li key={c.serial} data-cube={c.serial}>
              <CubeIcon />
              <span class="order-name">{name}</span>
              <button type="button" class="order-up" aria-label={t("order.upFor", { name })} disabled={i === 0} onClick={() => move(c.serial, -1)}>
                <Icon symbol="icon-up" cls="ni" />
              </button>
              <button type="button" class="order-down" aria-label={t("order.downFor", { name })} disabled={i === cubes.length - 1} onClick={() => move(c.serial, 1)}>
                <Icon symbol="icon-up" cls="ni way-down" />
              </button>
            </li>
          );
        })}
      </ul>
      <p class="visually-hidden order-moved" role="status">{moved.value}</p>
    </div>
  );
}
