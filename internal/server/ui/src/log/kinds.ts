// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/log/kinds.ts
 *
 * The log's fixed lists and sizes (AP UiParts, Block 11, from log.js):
 * the kinds of event the server sends, which TestLogKinds compares with
 * the server's, the sources, the levels and the level choice's values,
 * the ranges of how far back, and how many lines a page asks for and the
 * view holds.
 */

/** LOG_MAX_LINES is how many lines live events may grow the log to before the oldest go, beyond the pages Older fetched. */
import { LOG_PAGE } from "../shared/roomlog";

export const LOG_MAX_LINES = 2000;

export { LOG_PAGE };

// LOG_KINDS are the kinds of event the server sends, in its order
// (eventKinds in internal/server/log.go, which TestLogKinds compares).
export const LOG_KINDS = ["connected", "disconnected", "hello", "metadata", "config", "state", "pairing_started", "paired", "pairing_ended",
  "device_forgotten", "device_revived", "device_replaces", "device_returned", "cube_found", "restore_step", "restore_done", "config_run", "config_run_room", "disagree", "drift",
  "cube_gone", "address_changed", "server_started", "server_stopping", "settings_read", "restart", "reboot", "reboot_cancelled",
  "update", "update_result", "update_postponed", "backup", "backup_deleted", "backups_pruned", "log_pruned", "log_rotated", "restore_started", "open_setup", "settled",
  "key_file", "key_file_ok", "time_zone", "time_zone_ok", "server_backup", "mail", "change", "command", "hold", "structure", "unconfirmed", "battery", "wall_reset", "error_reset", "error_watch", "slots", "cube_clock", "clock_set", "clock", "mismatch", "login", "login_pending", "login_failed", "second_factor_reset", "password_reset", "locked_out", "audit_pruned", "maintenance", "invalidated",
  "unit_acknowledged", "unit_refused", "unit_unanswered", "unit_late", "unit_cancelled", "unit_mode", "unit_label", "unit_label_remove", "unit_describe", "unit_delete", "unit_change", "unit_settled",
  "proxy_connected", "proxy_disconnected", "proxy_refused", "proxy_discarded", "proxy_deleted", "proxy_delete_refused", "proxy_pairing", "proxy_warning", "proxy_apartments", "proxy_reset_refused", "proxy_command_refused"];

/**
 * LOG_RANGES are the choices of how far back the log goes: the newest
 * LOG_COUNT events, the last 10 minutes, the last hour, today, this week
 * (from Monday), this month, or all; LOG_COUNT_RANGE by default.
 */
export const LOG_RANGES = ["20", "10m", "1h", "today", "week", "month", "all"];
export const LOG_COUNT_RANGE = "20";
export const LOG_COUNT = 20;

/** LOG_POLL_MS is how often the log asks for new lines under All Cubes, where the stream, which gives one Cube's, brings none (D9-A). */
export const LOG_POLL_MS = 10000;

/**
 * LOG_POLL_PAGES is how many full pages a poll reads on before it loads
 * the log again instead (pollLog): a backlog of more, as after a laptop's
 * sleep with the log open, is drawn as the log's newest page, once, in
 * place of a walk through every line since.
 */
export const LOG_POLL_PAGES = LOG_MAX_LINES / LOG_PAGE;

/** LOG_SOURCES are the sources of an event, as the server names them, in the order of the source choice. */
export const LOG_SOURCES = ["system", "config", "cube", "device", "queue", "server", "proxy"];

/** LOG_KIND_SOURCE groups the kinds by the source they come from, for the kind choice; a kind of more than one (config) goes with the devices, and one it does not name is the system's, as the server's own lines and settled are. */
export const LOG_KIND_SOURCE: Record<string, string> = {
  state: "device", config: "device", paired: "device", device_forgotten: "device", device_revived: "device", device_replaces: "device", device_returned: "device", battery: "device", wall_reset: "device",
  error_reset: "device", error_watch: "device", unconfirmed: "device", clock: "device",
  connected: "cube", disconnected: "cube", hello: "cube", metadata: "cube", pairing_started: "cube", pairing_ended: "cube",
  cube_found: "cube", cube_gone: "cube", address_changed: "cube", cube_clock: "cube", clock_set: "cube",
  disagree: "cube", drift: "device",
  change: "config",
  command: "queue", hold: "queue",
  unit_acknowledged: "queue", unit_refused: "queue", unit_unanswered: "queue", unit_late: "queue", unit_cancelled: "queue",
  unit_label: "config", unit_label_remove: "config", unit_describe: "config", unit_delete: "config", unit_change: "config",
  login: "server", login_pending: "server", login_failed: "server", second_factor_reset: "server", password_reset: "server", locked_out: "server", maintenance: "server", invalidated: "server",
  proxy_connected: "proxy", proxy_disconnected: "proxy", proxy_refused: "proxy", proxy_discarded: "proxy",
  proxy_deleted: "proxy", proxy_delete_refused: "proxy", proxy_pairing: "proxy", proxy_warning: "proxy", proxy_reset_refused: "proxy", proxy_command_refused: "proxy",
};

/** LOG_LEVELS are the levels of an event, lowest first, as the server names them. */
export const LOG_LEVELS = ["debug", "info", "warn", "error"];

/** LOG_OPEN is the level choice's Open alerts: the log's open alerts, of every level they have (AP OpenAlerts, D3-A). */
export const LOG_OPEN = "open";

/** LOG_LEVEL_CHOICES are the level choice's values, in its order: each level and above, but error alone, then Open alerts, last. */
export const LOG_LEVEL_CHOICES = ["debug", "info", "warn", LOG_OPEN];
