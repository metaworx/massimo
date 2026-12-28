// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/setpointline.tsx
 *
 * One setpoint change as a line (AP SetpointHistory v1.3, Blocks 6 and 7):
 * the log's view of them (log/Setpoints.tsx) and the list in a room's or
 * device's menu ⋯ (rooms/SetpointList.tsx) draw it. The entries are
 * setpoints.ts'.
 */

import { Icon } from "./icon";
import { useLook } from "./look";
import { type SetpointEntry, type SetpointRow, setpointSource, setpointText, setpointUntil } from "./setpoints";
import { Tip } from "./tip";

/** kindOf is what a device's name is led by, RT or WT by its type. */
const kindOf = (type: string) => (type === "wall_thermostat" ? "WT " : type.startsWith("radiator_thermostat") ? "RT " : "");

/** deviceSeen names the device seen first by its kind, RT or WT, and its name, else its S/N; d is the device as the page knows it. */
export function deviceSeen(r: SetpointRow, d: { type?: string; name?: string } | null | undefined): string {
  return kindOf(d?.type || r.type) + (d?.name || r.name || r.serial || r.rf);
}

/** devicePartner names a linked change's other device as deviceSeen does, "" where the page does not know it. */
export function devicePartner(d: { type?: string; name?: string; serial?: string; rf_address: string } | null | undefined): string {
  return d ? kindOf(d.type || "") + (d.name || d.serial || d.rf_address) : "";
}

/**
 * SetpointLine is one change: device is the device seen first as it is to
 * be named (deviceSeen), partner a linked change's other one
 * (devicePartner), name the device the line is of, where the list is of no
 * one room or device. menu says that the line lies in a menu's box,
 * whose help button then leaves the menu open.
 */
export function SetpointLine({ entry, device, partner, name, menu }:
  { entry: SetpointEntry; device: string; partner?: string; name?: string; menu?: boolean }) {
  useLook();
  const source = setpointSource(entry, device, partner);
  const until = setpointUntil(entry);
  // "holiday until …" says the mode too
  const mode = until && entry.mode === "vacation" ? "" : entry.mode;
  const word = t("log.mode." + mode);
  return (
    <div class="log-line sp-entry" data-set-by={entry.first.setBy}>
      <span class="log-time mono">{fmtTimeOfDay(new Date(entry.first.time))}</span>
      {name !== undefined && <span class="log-device">{name}</span>}
      <span class="sp-change">{setpointText(entry)}</span>
      {mode && <span class="sp-mode">{word === "log.mode." + mode ? mode : word}</span>}
      {until && <span class="sp-until">{until}</span>}
      <span class="sp-source">
        {entry.first.setBy === "device" ? (
          <Tip text={t("setpoints.deviceHelp")} label={source} cls="sp-help" keepOpen={menu}>
            <Icon symbol="icon-help" cls="hi" />
          </Tip>
        ) : source}
      </span>
    </div>
  );
}
