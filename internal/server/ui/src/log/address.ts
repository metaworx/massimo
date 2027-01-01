// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/log/address.ts
 *
 * The log's address of its own (AP UiParts, Block 11; line for line from
 * pages.js): its page, then All Cubes, the range, the kind, the source,
 * the device, the level and who, which the pages' store reads at a
 * reload, a link, back and forward, and writes as the log is shown
 * (index.tsx hands it over, ownAddress).
 */

import { LOG_COUNT_RANGE, LOG_KINDS, LOG_LEVEL_CHOICES, LOG_RANGES, LOG_SOURCES } from "./kinds";
import { logState } from "./state";
import { USER_NAME } from "../shared/username";

/**
 * logHash is the log's address: its page, then All Cubes, the range, the
 * kind and the device chosen (by its S/N), in that order, each left out
 * at its default, so that a plain #log is the last 20 of the Cube seen last,
 * events of every kind and device.
 */
export function logHash(): string {
  const q = new URLSearchParams();
  const v = logState.setpoints;
  if (v) {
    // the view of setpoint changes: its own keys alone
    q.set("setpoints", v.show);
    if (v.room) q.set("room", v.room);
    if (v.device) q.set("device", v.device);
    if (v.range !== LOG_COUNT_RANGE) q.set("range", v.range);
    return "#log?" + q;
  }
  if (logState.cubes) q.set("cubes", logState.cubes);
  if (logState.range !== LOG_COUNT_RANGE) q.set("range", logState.range);
  if (logState.kind) q.set("kind", logState.kind);
  if (logState.source) q.set("source", logState.source);
  if (logState.device) q.set("device", logState.device);
  if (logState.level !== "info") q.set("level", logState.level);
  if (logState.user) q.set("user", logState.user);
  const s = q.toString();
  return "#log" + (s ? "?" + s : "");
}

/** deviceKey is a device as an address names it: an S/N or a radio address, "" for neither. */
export function deviceKey(device: string): string {
  if (/^[a-z]{3}[0-9]{7}$/i.test(device)) return device.toUpperCase();
  return /^[0-9a-f]{6}$/i.test(device) ? device.toLowerCase() : "";
}

/**
 * readLogHash takes the log's Cubes, range, kind, source, device, level
 * (level=open for Open alerts) and who from an address of the log, each
 * at its default where it is missing or not one of its values; the device by its S/N, or an old link's radio address,
 * which takes the S/N, and a device the Cube does not have goes, once its
 * devices are loaded (settleChoices). The text filter is not in the
 * address.
 */
export function readLogHash(hash: string): void {
  const i = hash.indexOf("?");
  const q = new URLSearchParams(i < 0 ? "" : hash.slice(i + 1));
  const range = q.get("range") || "";
  const kind = q.get("kind") || "";
  const device = (q.get("device") || "").trim();
  const show = q.get("setpoints");
  if (show === "all" || show === "no_program") {
    // the view of setpoint changes; the log's own choices stay as they were.
    // A room or device no Cube could have is kept as written, so that the
    // view says it is not there rather than showing the whole Cube
    const room = (q.get("room") || "").trim();
    logState.setpoints = {
      show,
      room: room.slice(0, 64).toLowerCase(),
      device: deviceKey(device) || device.slice(0, 64),
      range: LOG_RANGES.includes(range) ? range : LOG_COUNT_RANGE,
    };
    return;
  }
  logState.setpoints = null;
  logState.cubes = q.get("cubes") === "all" ? "all" : "";
  logState.range = LOG_RANGES.includes(range) ? range : LOG_COUNT_RANGE;
  logState.kind = LOG_KINDS.includes(kind) ? kind : "";
  logState.device = deviceKey(device);
  const source = q.get("source") || "";
  logState.source = LOG_SOURCES.includes(source) && !logState.device ? source : "";
  const level = q.get("level") || "";
  logState.level = LOG_LEVEL_CHOICES.includes(level) ? level : "info";
  const user = (q.get("user") || "").trim().toLowerCase();
  logState.user = USER_NAME.test(user) ? user : "";
}
