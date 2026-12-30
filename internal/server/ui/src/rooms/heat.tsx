// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/heat.tsx
 *
 * Whether a room is heating, and its sign, the flame (AP HomePage v1.1,
 * Block 6): filled where a radiator thermostat whose values are current
 * reports an open valve, an outline where none does, a dash where that is
 * not known: the Cube not connected, every radiator thermostat stale, or
 * none that reports a valve.
 */

import { Icon } from "../shared/icon";

/** Heat is a room's heating: on, off, or not known. */
export type Heat = "on" | "off" | "unknown";

/** heatOf is the heating of a room, whose Cube is connected or not. */
export function heatOf(room: PageRoom, connected: boolean): Heat {
  if (!connected) return "unknown";
  const valves = room.devices.filter((d) => d.type.startsWith("radiator_thermostat") && !d.stale && d.state?.valve_pct !== undefined);
  if (!valves.length) return "unknown";
  return valves.some((d) => (d.state?.valve_pct || 0) > 0) ? "on" : "off";
}

/** The words of each heating state, for its tooltip and a screen reader. */
const WORDS: Record<Heat, string> = { on: "card.heating", off: "card.notHeating", unknown: "card.heatUnknown" };

/** Flame is the sign of a room's heating. */
export function Flame({ heat }: { heat: Heat }) {
  const word = t(WORDS[heat]);
  return (
    <span class={"flame flame-" + heat} role="img" aria-label={word} title={word}>
      {heat === "unknown" ? "–" : <Icon symbol="icon-flame" cls="ni" />}
    </span>
  );
}
