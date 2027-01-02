// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/changes.tsx
 *
 * Settings as a list: a setting on a line, "name: old → new", and the days
 * of a week programme that have the same old and the same new one joined
 * ("Mon–Fri"), its times as "17.0 °C until 06:30", what the device has and
 * what it gets on lines of their own. Without the old values, the new ones
 * alone (a Retry's).
 */

import { useLook } from "../shared/look";
import { dayName, fieldName, lines, valueText } from "./words";

/** One change; old left out where only what is to be set is listed. */
export interface Change {
  field: string;
  old?: unknown;
  new: unknown;
}

/** ChangeList lists changes. */
export function ChangeList({ changes }: { changes: Change[] }) {
  useLook();
  return (
    <ul class="house-changes small">
      {lines(changes).map((l) => (l.days ? (
        <li key={l.field} class="house-days">
          <span class="house-day-names">{l.days.map(dayName).join(", ")}</span>
          {l.old !== undefined && <span class="house-now">{t("house.now", { value: valueText(l.field, l.old) })}</span>}
          <span class="house-new">{l.old === undefined ? valueText(l.field, l.new) : t("house.new", { value: valueText(l.field, l.new) })}</span>
        </li>
      ) : (
        <li key={l.field}>
          {l.old === undefined
            ? t("house.setting", { name: fieldName(l.field), value: valueText(l.field, l.new) })
            : t("house.settingChange", { name: fieldName(l.field), old: valueText(l.field, l.old), value: valueText(l.field, l.new) })}
        </li>
      )))}
    </ul>
  );
}

/** Changes are a room's changes under the devices they are of, those with the same ones together; a room of one thermostat names none. */
export function Changes({ devices, deviceName, one }: { devices: { rf_address: string; changes: Change[] }[]; deviceName: (rf: string) => string; one: boolean }) {
  useLook();
  const groups = new Map<string, { who: string[]; changes: Change[] }>();
  for (const d of devices) {
    const key = JSON.stringify(d.changes.map((c) => [c.field, c.old, c.new]));
    const group = groups.get(key) || { who: [], changes: d.changes };
    group.who.push(deviceName(d.rf_address));
    groups.set(key, group);
  }
  return (
    <>
      {[...groups].map(([key, g]) => (
        <div key={key} class="house-device">
          {(!one || groups.size > 1) && <h6>{g.who.join(", ")}</h6>}
          <ChangeList changes={g.changes} />
        </div>
      ))}
    </>
  );
}
