// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/maintenance/store.ts
 *
 * What Maintenance → Maintenance is drawn from, read and sent, line for
 * line as maintenance.js did: the announcement on the LAN and the Cube
 * intervals (GET and PUT /api/v1/settings, each saved at once), and the
 * Limits card's window limits, stale thresholds and the days the log,
 * the audit and the finished commands are kept read with them, a
 * shorter time asked first, each row's question its own (AP
 * ServerLimits, D7-A; v1.1, D10-A), each row's line
 * kept here for its list (useSetRow, AP ServerLimits v1.1, D18-A), the
 * settings file read again (POST /api/v1/reload), the server's restart
 * (GET and POST /api/v1/restart) with what waits for the next start and
 * what that start refuses, every Cube read again at once (POST
 * /api/v1/cubes/{sn}/refresh, one after the other) and the computer's
 * reboot (GET, POST and DELETE /api/v1/reboot), the restart and the
 * reboot each followed by /healthz every two seconds until the server
 * reports a new start (shared/restart.ts). While Maintenance is shown, an event of the
 * stream that says one of these changed reads it again
 * (serverEvent); a window limit or a stale threshold set, from any page,
 * reads the rooms again whatever page is shown, so that the tiles' signs follow at once
 * (AP ServerLimits, D5-A). The state is what the section shows, live, so that the part draws it in place; an answer after a
 * sign-out is dropped (shared/session.ts), and a sign-out ends what
 * follows the server while it is away.
 */

import type { Me, RebootInfo, Refusal, RestartInfo, Setting } from "../api";
import { type ServerEvent, settingsChanged } from "../model/event";
import type { Outcome } from "../shared/action";
import { burstReader } from "../shared/burst";
import { parseGoDuration } from "../shared/duration";
import { live } from "../shared/live";
import type { RowLine } from "../shared/question";
import { stepOf } from "../shared/steps";
import { session, stillSession } from "../shared/session";
import { isShown } from "../shared/pages";
import { can, me } from "../shared/me";
import { cubePath } from "../shared/path";
import { followStart, RESTART_POLL_MS, RESTART_WAIT_MS, serverBack, startedAt } from "../shared/restart";

/** A text said in the page's language at its drawing. */
export type Say = () => string;

/** REBOOT_WAIT_MS is how long the page waits for the computer to come back, from the reboot's time; REBOOT_DELAY_MAX the longest delay. */
const REBOOT_WAIT_MS = 5 * 60 * 1000;
export const REBOOT_DELAY_MAX = 3600;

/** The restart's row and the settings file's, as the last answers left them. */
export const restart = live({
  /** Restart the server is offered. */
  shown: false,
  /** It is off while its request runs and while the page follows the server. */
  off: false,
  /** How the restart stands, under its title; null hides the line. */
  text: null as Say | null,
  /** The settings file's settings that wait for the next start. */
  pending: [] as string[],
  /** What the next start refuses, as the server's last read of the settings file found it: each setting, or the file itself, with the start's text and its code where it has one. */
  refused: [] as Refusal[],
  /** The settings file and when it was last read. */
  file: null as Say | null,
  /** The page follows the server through its restart. */
  following: false,
  /** How Reload now went. */
  reloaded: null as Outcome | null,
});

/** The restart's question, under its button. */
export const restartAsk = live({ asking: false });

/** The reboot's row, as the last answers left it. */
export const reboot = live({
  /** The delay and Reboot are offered. */
  shown: false,
  /** Take the reboot back is offered: a reboot waits. */
  cancel: false,
  /** Reboot is off while its request runs. */
  off: false,
  /** How the reboot stands, under its title; null hides the line. */
  text: null as Say | null,
  /** How the last request went, or a delay refused. */
  msg: null as Outcome | null,
  /** The page follows the computer through its reboot. */
  following: false,
  /** The delay typed, in seconds, 60 to begin with. */
  delay: "60",
});

/** The reboot's question, under its button, and the delay it names. */
export const rebootAsk = live({ asking: false, delay: 0 });

/** How a row's last change went, or, with read, that the settings' last read failed, which a read that succeeds takes back. */
type Said = Outcome & { read?: boolean };

/** The settings of the cards, Maintenance's and Limits', for a holder of settings, as GET /api/v1/settings answered them. */
export const settings = live({
  announce: null as Setting | null,
  /** The server's time zone (server.time_zone; AP Apartments v1.4, Block 4, D51-E). */
  zone: null as Setting | null,
  /** The languages a name is offered in (labels.languages; AP Apartments v1.4, Block 6, D20-A), a comma-separated list. */
  languages: null as Setting | null,
  /** The setting page.cubes_loaded, null before it is read, and how its last change went. */
  cubesLoaded: null as Setting | null,
  cubesSaid: null as Said | null,
  intervals: {} as Record<string, Setting | null>,
  /** The Limits card's settings, by their keys (AP ServerLimits). */
  limits: {} as Record<string, Setting | null>,
  /** How the announcement's last change went (useSetRow), or why the settings could not be read. */
  announceSaid: null as Said | null,
  /** How the time zone's last change went (useSetRow), or why the settings could not be read. */
  zoneSaid: null as Said | null,
  /** How the label languages' last change went (useSetRow), or why the settings could not be read. */
  languagesSaid: null as Said | null,
  /** How each interval's last change went (useSetRow), or why the settings could not be read, by its setting. */
  intervalSaid: {} as Record<string, Said | null>,
  /** How each limit's last change went (useSetRow), or why the settings could not be read, by its setting. */
  limitSaid: {} as Record<string, Said | null>,
});

/** One of the Cube intervals of the card (AP CubePoll v1.0, D119-B). */
export interface Interval {
  /** The setting. */
  key: string;
  /** Its select's id. */
  id: string;
  /** The text key of what it does. */
  hint: string;
  /** Its title's text key. */
  title: string;
  /** The steps offered in seconds, 0 for off, within the API's range. */
  steps: number[];
}

/** INTERVALS are the Cube intervals of the card, in its order. */
export const INTERVALS: Interval[] = [
  { key: "poll_interval", id: "interval-poll", title: "maint.poll", hint: "maint.pollHint", steps: [10, 15, 20, 30, 60, 120, 300, 600, 1800, 3600] },
  { key: "refresh_interval", id: "interval-refresh", title: "maint.refresh", hint: "maint.refreshHint", steps: [0, 1800, 3600, 7200, 10800, 21600, 43200, 86400, 172800, 604800] },
  { key: "discover_interval", id: "interval-discover", title: "maint.discover", hint: "maint.discoverHint", steps: [0, 60, 300, 600, 900, 1800, 3600, 7200, 21600, 43200, 86400] },
  // How long radio commands wait at a full duty cycle before the Cube's
  // budget is read again (AP LegacyLogs v1.0, D143-A).
  { key: "duty_wait", id: "interval-duty", title: "maint.dutyWait", hint: "maint.dutyWaitHint", steps: [60, 300, 600, 900, 1800, 3600] },
];

/**
 * One of the Limits card's rows (AP ServerLimits): a setting the server
 * applies at once, chosen from steps (StepSelect), its default a choice
 * of its own, which is sent as null: a duration in seconds, written as
 * the API reads one, or with days a whole number of days, 0 for ever.
 * notAbove and notUnder name the setting whose value in effect it may
 * not be above or under, equal allowed, as the server refuses it
 * (D4-A); rooms says that the server gives the rooms' devices their
 * times or flags by it, so that a change reads the rooms again (D5-A);
 * asks, that a choice under the value in effect asks first, with its
 * question's text (D7-A); needs, a capability besides settings that who
 * is in needs for the row, the audit's own for the audit's days (D10-A).
 */
export interface LimitSetting {
  /** The setting. */
  key: string;
  /** Its select's id. */
  id: string;
  /** Its title's text key. */
  title: string;
  /** The text key of what it does. */
  hint: string;
  /** The steps offered, in seconds or with days in days, within the API's range. */
  steps: number[];
  /** A whole number of days, 0 for ever, not a duration. */
  days?: boolean;
  /** The setting whose value in effect it may not be above. */
  notAbove?: string;
  /** The setting whose value in effect it may not be under. */
  notUnder?: string;
  /** The rooms' devices take their times or flags by it. */
  rooms?: boolean;
  /** A choice under the value in effect asks first: the text key of the question, which names the value. */
  asks?: string;
  /** A capability besides settings that who is in needs for the row. */
  needs?: string;
}

/** WINDOW_STEPS are the window limits' steps in seconds: 1, 2, 3, 5, 10, 15, 20, 30 and 45 min, 1, 2, 4, 8, 12 and 24 h, the API's 1 min to 24 h. */
const WINDOW_STEPS = [60, 120, 180, 300, 600, 900, 1200, 1800, 2700, 3600, 7200, 14400, 28800, 43200, 86400];

/** HOUR and DAY are an hour and a day in seconds. */
const HOUR = 3600;
const DAY = 24 * HOUR;

/** STALE_STEPS are a radiator thermostat's stale threshold's steps in seconds: 12, 24, 36 and 50 h, 3, 4, 5, 7, 14 and 30 days (the API's 1 h to 30 days). */
const STALE_STEPS = [12 * HOUR, 24 * HOUR, 36 * HOUR, 50 * HOUR, 3 * DAY, 4 * DAY, 5 * DAY, 7 * DAY, 14 * DAY, 30 * DAY];

/** STALE_WALL_STEPS are a wall thermostat's: 6, 12, 24, 36 and 48 h, 3 and 7 days. */
const STALE_WALL_STEPS = [6 * HOUR, 12 * HOUR, 24 * HOUR, 36 * HOUR, 48 * HOUR, 3 * DAY, 7 * DAY];

/** KEEP_STEPS are the log's days, and the finished commands': 14, 30, 60, 90, 180 and 365 days, 2, 5 and 10 years, and Forever, 0 (the API's 0 to 3650). */
const KEEP_STEPS = [14, 30, 60, 90, 180, 365, 730, 1825, 3650, 0];

/** AUDIT_KEEP_STEPS are the audit's days: 30, 60, 90, 180 and 365 days, 2, 5 and 10 years, and Forever, 0. */
const AUDIT_KEEP_STEPS = [30, 60, 90, 180, 365, 730, 1825, 3650, 0];

/**
 * LIMITS are the Limits card's rows, in its order: how long a window may
 * stay open before its sign warns, and before it alerts, never before the
 * warning (D2-A, D4-A); how long a radiator and a wall thermostat may
 * report nothing new before they count as stale; how long the log keeps
 * the Cubes' events, the audit its rows, for who may read them, and the
 * server its finished commands, a shorter time asking first in each
 * (D1-A, D7-A; v1.1, D10-A).
 */
export const LIMITS: LimitSetting[] = [
  { key: "window_warn_after", id: "limit-window-warn", title: "limits.windowWarn", hint: "limits.windowWarnHint", steps: WINDOW_STEPS, notAbove: "window_alert_after", rooms: true },
  { key: "window_alert_after", id: "limit-window-alert", title: "limits.windowAlert", hint: "limits.windowAlertHint", steps: WINDOW_STEPS, notUnder: "window_warn_after", rooms: true },
  { key: "stale_after", id: "limit-stale", title: "limits.stale", hint: "limits.staleHint", steps: STALE_STEPS, rooms: true },
  { key: "stale_after_wall", id: "limit-stale-wall", title: "limits.staleWall", hint: "limits.staleWallHint", steps: STALE_WALL_STEPS, rooms: true },
  { key: "log.keep_days", id: "limit-log-keep", title: "limits.keepLog", hint: "limits.keepLogHint", steps: KEEP_STEPS, days: true, asks: "limits.keepAsk" },
  { key: "audit.keep_days", id: "limit-audit-keep", title: "limits.keepAudit", hint: "limits.keepAuditHint", steps: AUDIT_KEEP_STEPS, days: true, asks: "limits.keepAuditAsk", needs: "audit" },
  { key: "commands.keep_days", id: "limit-commands-keep", title: "limits.keepCommands", hint: "limits.keepCommandsHint", steps: KEEP_STEPS, days: true, asks: "limits.keepCommandsAsk" },
];

/** limitValue is a limit's value as the API writes it, in the limit's unit: seconds, or days with 0 for ever; NaN for none. */
export function limitValue(lim: LimitSetting, text: string | undefined): number {
  if (!lim.days) return parseGoDuration(text);
  const s = String(text ?? "").trim();
  return /^\d+$/.test(s) ? Number(s) : NaN;
}

/** The questions of the limits that ask first, one per row by its setting: whether it asks, and the choice of its list it names. */
const asks: Record<string, { asking: boolean; choice: string }> = Object.fromEntries(
  LIMITS.filter((x) => x.asks).map((x) => [x.key, live({ asking: false, choice: "" })]),
);

/**
 * limitAsk is the question of a limit that asks first, by its setting,
 * its row's own, so that each row asks on its own (AP ServerLimits v1.1,
 * Block 6): whether it asks, and the choice of its list it names;
 * undefined for a limit that never asks.
 */
export function limitAsk(key: string): { asking: boolean; choice: string } | undefined {
  return asks[key];
}

/**
 * limitLowers reports whether a choice of a limit that asks first, a
 * step or null for the default, is under its value in effect: fewer days
 * than it keeps now, or any number of days where it keeps everything;
 * Forever lowers nothing (D7-A).
 */
export function limitLowers(lim: LimitSetting, n: number | null): boolean {
  const v = settings.limits[lim.key];
  if (!lim.asks || !v) return false;
  const now = limitValue(lim, v.in_effect);
  const c = n === null ? limitValue(lim, v.default) : n;
  if (isNaN(now) || isNaN(c) || c === 0) return false;
  return now === 0 || c < now;
}

/**
 * settleAsk takes each row's question back where its choice no longer
 * shortens the value in effect, the limits just written: another browser
 * shortened the time further, or this one's save made it longer; a row
 * whose choice still shortens it keeps its own. Its store takes it back
 * as the restart's and the reboot's take theirs, and useAsk gives the
 * focus back where it was in the question.
 */
function settleAsk(): void {
  for (const lim of LIMITS) {
    const a = asks[lim.key];
    if (a?.asking && !limitLowers(lim, stepOf(a.choice))) a.asking = false;
  }
}

/**
 * limitRefused reports whether the server would refuse sec for the
 * limit: above the value in effect of the setting it may not be above,
 * or under that of the one it may not be under; equal is allowed. Nothing
 * is refused while the other is not read (D4-A).
 */
export function limitRefused(lim: LimitSetting, n: number): boolean {
  const inEffect = (key?: string) => (key ? parseGoDuration(settings.limits[key]?.in_effect) : NaN);
  return n > inEffect(lim.notAbove) || n < inEffect(lim.notUnder); // false against NaN
}

/** The timer following the server through a reboot, its wait or its step, and the end of the restart's following (followStart), null for none. */
const timers = { reboot: 0 as ReturnType<typeof setTimeout> | 0, restart: null as (() => void) | null };

/** rebootBefore is the start the page waits to see change through a reboot. */
let rebootBefore = "";

/** waitAt is the time of the reboot whose wait the reboot's timer holds, NaN for none. */
let waitAt = NaN;

/**
 * This page's own requests of the settings (a PUT of the announcement or
 * an interval) and of the reboot (asked for, taken back), each with the
 * reads that follow it: how many are under way, and a count of them, so
 * that an event's read of the same thing is dropped while one is under
 * way, and its answer shows nothing where one was made meanwhile.
 */
const owns = { settings: { n: 0, seq: 0, missed: false, what: "settings" }, reboot: { n: 0, seq: 0, missed: false, what: "reboot" } };

/** One of this page's own kinds of request: how many run, a count of them, an event's read skipped meanwhile, and the read it asks for. */
type Own = (typeof owns)["settings"];

/** own runs fn as one of this page's own requests of o. */
async function own<T>(o: Own, fn: () => Promise<T>): Promise<T> {
  o.n++;
  o.seq++;
  try {
    return await fn();
  } finally {
    o.n--;
    // an event's read skipped meanwhile is made once, now
    if (!o.n && o.missed) {
      o.missed = false;
      reader(o.what);
    }
  }
}

/** eventMine says, for an event's read of o begun now, whether its answer may still be shown: no own request of o made or under way since. */
function eventMine(o: Own): () => boolean {
  const seq = o.seq;
  return () => o.seq === seq && !o.n;
}

/** lastRestart is the restart's row as GET /api/v1/restart last gave it, which a settings_read event updates. */
let lastRestart: RestartInfo | null = null;

/** apiDuration writes seconds as the API reads a duration: 10s, 30m, 6h, 0. */
function apiDuration(sec: number): string {
  if (sec === 0) return "0";
  if (sec % 3600 === 0) return sec / 3600 + "h";
  if (sec % 60 === 0) return sec / 60 + "m";
  return sec + "s";
}

/** announceWaits reports whether the stored choice differs from this run's announcement: On or Off chosen, the other in effect. */
export function announceWaits(v: Setting | null): boolean {
  if (!v || v.fixed_by) return false;
  const wants = v.value === "on" ? "on" : v.value === "off" ? "off" : "";
  return !!wants && wants !== v.in_effect;
}

/** intervalWaits reports whether a stored interval differs from this run's, so that it waits for the next start. */
export function intervalWaits(v: Setting | null | undefined): boolean {
  return !!v && !v.fixed_by && parseGoDuration(v.value) !== parseGoDuration(v.in_effect);
}

/** waiting counts what waits for the next start: the settings file's settings and the card's own (the card's badge). */
export function waiting(): number {
  return restart.pending.length + (announceWaits(settings.announce) ? 1 : 0) + INTERVALS.filter((iv) => intervalWaits(settings.intervals[iv.key])).length;
}

/** backAt is the start the server reports, as the page says it. */
function backAt(key: string, now: string): Say {
  return () => t(key, { time: fmtInstant(new Date(Date.parse(now))) });
}

// --- the settings of the card (with settings) ----------------------------

/**
 * readSaid writes said, a failed read's line, on each row of a record of
 * the settings' lines whose line does not say already that its own
 * change failed; with null it takes back what a failed read wrote there,
 * and leaves a change's outcome. The record is written whole where a
 * line changes.
 */
function readSaid(record: "intervalSaid" | "limitSaid", keys: string[], said: Said | null): void {
  const rows: Record<string, Said | null> = { ...settings[record] };
  let changed = false;
  for (const k of keys) {
    const was = rows[k];
    if (said ? !was || was.ok || was.read : was?.read) {
      rows[k] = said;
      changed = true;
    }
  }
  if (changed) settings[record] = rows;
}

/**
 * loadSettings reads the announcement, the Cube intervals and the limits,
 * in one read, for a holder of settings. A read that fails says so under
 * the announcement, the Cube intervals and the Limits card's rows, each
 * that does not say already that its own change failed; a read that
 * succeeds takes back what a failed one said there, and leaves a
 * change's outcome.
 */
export async function loadSettings(mine: () => boolean = () => true): Promise<void> {
  if (!can("settings")) return;
  const n = session();
  try {
    const all = (await api<Record<string, Setting>>("GET", "api/v1/settings")) || {};
    if (!stillSession(n) || !mine()) return;
    settings.announce = all.announce || null;
    settings.zone = all["server.time_zone"] || null;
    settings.languages = all["labels.languages"] || null;
    shareLanguages();
    settings.cubesLoaded = all[CUBES_LOADED] || null;
    if (settings.cubesSaid?.read) settings.cubesSaid = null;
    const iv: Record<string, Setting | null> = {};
    for (const x of INTERVALS) iv[x.key] = all[x.key] || null;
    settings.intervals = iv;
    const lim: Record<string, Setting | null> = {};
    for (const x of LIMITS) lim[x.key] = all[x.key] || null;
    settings.limits = lim;
    settleAsk();
    if (settings.announceSaid?.read) settings.announceSaid = null;
    if (settings.zoneSaid?.read) settings.zoneSaid = null;
    if (settings.languagesSaid?.read) settings.languagesSaid = null;
    readSaid("intervalSaid", INTERVALS.map((x) => x.key), null);
    readSaid("limitSaid", LIMITS.map((x) => x.key), null);
  } catch (e) {
    if (!stillSession(n) || !mine()) return;
    const said: Said = { text: t("maint.cannotAsk", { error: (e as Error).message }), ok: false, read: true };
    const was = settings.announceSaid;
    if (!was || was.ok || was.read) settings.announceSaid = said; // a change that failed keeps its own line
    const zoneWas = settings.zoneSaid;
    if (!zoneWas || zoneWas.ok || zoneWas.read) settings.zoneSaid = said;
    const langsWas = settings.languagesSaid;
    if (!langsWas || langsWas.ok || langsWas.read) settings.languagesSaid = said;
    const loaded = settings.cubesSaid;
    if (!loaded || loaded.ok || loaded.read) settings.cubesSaid = said;
    readSaid("intervalSaid", INTERVALS.map((x) => x.key), said);
    readSaid("limitSaid", LIMITS.map((x) => x.key), said);
  }
}

/**
 * A row's line in a record of the settings' lines, by its setting, for
 * useSetRow: read as a signal, written whole.
 */
function lineOf(record: "intervalSaid" | "limitSaid", key: string): RowLine {
  return {
    get: () => settings[record][key] || null,
    set: (res) => {
      settings[record] = { ...settings[record], [key]: res };
    },
  };
}

/** announceLine, intervalLine and limitLine are the rows' lines, which useSetRow writes, a failed read and quiet too. */
export const announceLine: RowLine = {
  get: () => settings.announceSaid,
  set: (res) => {
    settings.announceSaid = res;
  },
};
export const zoneLine: RowLine = {
  get: () => settings.zoneSaid,
  set: (res) => {
    settings.zoneSaid = res;
  },
};
export const languagesLine: RowLine = {
  get: () => settings.languagesSaid,
  set: (res) => {
    settings.languagesSaid = res;
  },
};
export const intervalLine = (iv: Interval): RowLine => lineOf("intervalSaid", iv.key);
export const limitLine = (lim: LimitSetting): RowLine => lineOf("limitSaid", lim.key);

/** CUBES_LOADED is the setting's key: how many Cubes a page loads at once. */
export const CUBES_LOADED = "page.cubes_loaded";

export const cubesLine: RowLine = {
  get: () => settings.cubesSaid,
  set: (res) => {
    settings.cubesSaid = res;
  },
};

/** setCubesLoaded stores the choice, auto, the default, sent as null; this page follows it at once (app.js takeCubesLoaded). */
export function setCubesLoaded(value: string): Promise<void> {
  return own(owns.settings, () => putCubesLoaded(value));
}

/** putCubesLoaded is setCubesLoaded's request; an answer after a sign-out changes nothing, and its error is dropped. */
async function putCubesLoaded(value: string): Promise<void> {
  const n = session();
  try {
    const all = (await api<Record<string, Setting>>("PUT", "api/v1/settings", { [CUBES_LOADED]: value === "auto" ? null : value })) || {};
    if (!stillSession(n)) return;
    const now = all[CUBES_LOADED];
    settings.cubesLoaded = now || settings.cubesLoaded;
    if (now) takeCubesLoaded(now.in_effect === "one" ? "one" : "all");
  } catch (e) {
    if (stillSession(n)) throw e;
  }
}

/** setAnnounce stores the choice, auto, the default, sent as null; it fails with the error, the row saying how it went (useSetRow). */
export function setAnnounce(value: string): Promise<void> {
  return own(owns.settings, () => putAnnounce(value));
}

/** putAnnounce is setAnnounce's request; an answer after a sign-out changes nothing, and its error is dropped. */
async function putAnnounce(value: string): Promise<void> {
  const n = session();
  try {
    const all = (await api<Record<string, Setting>>("PUT", "api/v1/settings", { announce: value === "auto" ? null : value })) || {};
    if (stillSession(n)) settings.announce = all.announce || settings.announce;
  } catch (e) {
    if (stillSession(n)) throw e;
  }
}

/** setZone stores the server's time zone, "" the system's, sent as null; it fails with the error, the row saying how it went (useSetRow). */
export function setZone(value: string): Promise<void> {
  return own(owns.settings, () => putZone(value));
}

/** putZone is setZone's request; an answer after a sign-out changes nothing, and its error is dropped. */
async function putZone(value: string): Promise<void> {
  const n = session();
  try {
    const all = (await api<Record<string, Setting>>("PUT", "api/v1/settings", { "server.time_zone": value === "" ? null : value })) || {};
    if (stillSession(n)) settings.zone = all["server.time_zone"] || settings.zone;
  } catch (e) {
    if (stillSession(n)) throw e;
  }
}

/** shareLanguages gives the list the settings hold to who is in (me.label_languages), where the name fields read it, so that a change shows in them without a new sign-in. */
function shareLanguages(): void {
  const v = settings.languages?.value ?? "";
  const list = v === "" ? undefined : (v.split(",") as NonNullable<Me["label_languages"]>);
  if (me.value && (me.value.label_languages ?? []).join(",") !== v) me.value = { ...me.value, label_languages: list };
}

/** setLanguages stores the label languages, a comma-separated list, "" for none, sent as a list; it fails with the error, the row saying how it went (useSetRow). */
export function setLanguages(value: string): Promise<void> {
  return own(owns.settings, () => putLanguages(value));
}

/** putLanguages is setLanguages's request; the page's own list, which the name fields read, follows it; an answer after a sign-out changes nothing, and its error is dropped. */
async function putLanguages(value: string): Promise<void> {
  const n = session();
  try {
    const all = (await api<Record<string, Setting>>("PUT", "api/v1/settings", { "labels.languages": value === "" ? [] : value.split(",") })) || {};
    if (!stillSession(n)) return;
    settings.languages = all["labels.languages"] || settings.languages;
    shareLanguages();
  } catch (e) {
    if (stillSession(n)) throw e;
  }
}

/**
 * saveInterval stores the interval chosen, a step in seconds or null for
 * the default, which is sent as null, so that the store keeps no copy of
 * it (D15-A); it fails with the error, the row saying how it went
 * (useSetRow).
 */
export function saveInterval(iv: Interval, sec: number | null): Promise<void> {
  return own(owns.settings, () => putInterval(iv, sec));
}

/** putInterval is saveInterval's request; an answer after a sign-out changes nothing, and its error is dropped. */
async function putInterval(iv: Interval, sec: number | null): Promise<void> {
  const n = session();
  try {
    const all = (await api<Record<string, Setting>>("PUT", "api/v1/settings", { [iv.key]: sec === null ? null : apiDuration(sec) })) || {};
    if (stillSession(n)) settings.intervals = { ...settings.intervals, [iv.key]: all[iv.key] || settings.intervals[iv.key] || null };
  } catch (e) {
    if (stillSession(n)) throw e;
  }
}

/**
 * saveLimit stores a limit's choice, a step or null for its default,
 * which is sent as null, a step in seconds as a duration; it fails with
 * the error, the row saying how it went (useSetRow). A change that failed
 * reads the settings again once it has ended: the server refuses a step
 * by the other limit's value in effect, which may have changed since the
 * page read it (D4-A); a change made meanwhile drops that read's answer.
 */
export async function saveLimit(lim: LimitSetting, n: number | null): Promise<void> {
  try {
    await own(owns.settings, () => putLimit(lim, n));
  } catch (e) {
    loadSettings(eventMine(owns.settings));
    throw e;
  }
}

/**
 * putLimit is saveLimit's request: the answer gives every limit again,
 * the other's value in effect among them, which the steps refused follow.
 * An answer after a sign-out changes nothing, and its error is dropped,
 * so that nothing is read again for the next user.
 */
async function putLimit(lim: LimitSetting, n: number | null): Promise<void> {
  const at = session();
  try {
    const value = n === null ? null : lim.days ? n : apiDuration(n);
    const all = (await api<Record<string, Setting>>("PUT", "api/v1/settings", { [lim.key]: value })) || {};
    if (!stillSession(at)) return;
    const next = { ...settings.limits };
    for (const x of LIMITS) next[x.key] = all[x.key] || next[x.key] || null;
    settings.limits = next;
    settleAsk();
  } catch (e) {
    if (stillSession(at)) throw e;
  }
}

// --- the settings file and the restart (with restart) --------------------

/**
 * renderRestart takes GET /api/v1/restart: the restart's button while
 * this page may restart the server, and otherwise why not; the settings
 * that wait for the next start, and what that start refuses, which
 * blocks nothing; the settings file and when it was last read. The
 * question goes where the restart is no longer offered.
 */
function renderRestart(v: RestartInfo): void {
  lastRestart = v;
  restart.shown = v.available;
  // blocked in the page's language by its code (refusalText)
  const reason = refusalText({ error: v.blocked, code: v.blocked_code, params: v.blocked_params }, "", v.blocked || "");
  restart.text = !v.available && reason ? () => t("restart.unavailable", { reason }) : () => t("maint.restartText");
  restart.pending = v.pending || [];
  restart.refused = v.refused || [];
  restart.file = () => {
    const file: string[] = [];
    if (v.file) file.push(t("maint.fileText", { file: v.file }));
    if (v.read_at) file.push(t("maint.lastRead", { time: fmtInstant(new Date(Date.parse(v.read_at))) }));
    return file.join(" ");
  };
  if (!v.available) restartAsk.asking = false;
}

/** loadRestart asks whether the server can be restarted from here, for a holder of restart, not while the page follows a restart. */
export async function loadRestart(): Promise<void> {
  if (!can("restart") || restart.following) return;
  const n = session();
  try {
    const v = await api<RestartInfo>("GET", "api/v1/restart");
    if (stillSession(n)) renderRestart(v);
  } catch (e) {
    if (!stillSession(n)) return;
    const error = (e as Error).message;
    restart.shown = false;
    restartAsk.asking = false;
    restart.text = () => t("restart.cannotAsk", { error });
  }
}

/** reloadSettings reads the settings file again at once (POST /api/v1/reload), says what changed, and reads the restart's row again. */
export async function reloadSettings(): Promise<void> {
  const n = session();
  try {
    const r = await api<{ changed?: string[] }>("POST", "api/v1/reload", {});
    if (!stillSession(n)) return;
    restart.reloaded = { text: r.changed && r.changed.length ? t("maint.reloaded", { names: r.changed.join(", ") }) : t("maint.reloadedNone"), ok: true };
  } catch (e) {
    if (!stillSession(n)) return;
    restart.reloaded = { text: t("maint.reloadFailed", { error: (e as Error).message }), ok: false };
  }
  await loadRestart();
}

// --- the Cubes read again at once (with restart) -------------------------

/** The Cubes read again at once (Refresh now): whether it runs, and each Cube's outcome by its serial. */
export const refreshNow = live({
  /** Refresh now runs: its button turns. */
  running: false,
  /** How each Cube's read went, by its serial, as its answer came. */
  said: {} as Record<string, Outcome>,
});

/**
 * runRefreshNow reads every Cube the server serves again at once, one
 * after the other (POST /api/v1/cubes/{sn}/refresh, AP RefreshBatteries,
 * D10-B): a new connection, nothing sent by radio. Each Cube's outcome
 * shows beside it as its answer comes, read again with the time, or the
 * error; then the page's data are read again, so that the tiles show what
 * the Cubes hold now. A run under way is not started twice, and an answer
 * after a sign-out ends it with nothing shown.
 */
export async function runRefreshNow(): Promise<void> {
  if (refreshNow.running) return;
  const n = session();
  refreshNow.running = true;
  refreshNow.said = {};
  try {
    for (const c of state.cubes.slice()) {
      const cube = c.name || c.serial;
      let said: Outcome;
      try {
        await api("POST", cubePath(c.serial) + "/refresh", {});
        said = { text: t("maint.refreshDone", { cube, time: fmtTimeOfDay(new Date()) }), ok: true };
      } catch (e) {
        said = { text: t("maint.refreshFailed", { cube, error: (e as Error).message }), ok: false };
      }
      if (!stillSession(n)) return;
      refreshNow.said = { ...refreshNow.said, [c.serial]: said };
    }
    await refresh();
  } finally {
    // a sign-out has set it back already (forgetMaintenance), and a run of the next user may be under way
    if (stillSession(n)) refreshNow.running = false;
  }
}

/**
 * followRestart follows the server until it reports another start than
 * before (followStart), then says since when it is back, the data read
 * and the stream opened again; after RESTART_WAIT_MS it gives up and says
 * so. A sign-out ends it.
 */
function followRestart(before: string): void {
  timers.restart?.();
  timers.restart = followStart(before, Date.now() + RESTART_WAIT_MS, (now) => {
    timers.restart = null;
    restart.following = false;
    restart.off = false;
    restart.text = backAt("restart.back", now);
  }, () => {
    timers.restart = null;
    restart.following = false;
    restart.off = false;
    restart.text = () => t("restart.notBack");
  });
}

/** runRestart asks the server to restart and follows it until /healthz reports a new start. */
export async function runRestart(): Promise<void> {
  const n = session();
  restart.off = true;
  const before = await startedAt();
  if (!stillSession(n)) return;
  try {
    await api("POST", "api/v1/restart", {});
  } catch (e) {
    if (!stillSession(n)) return;
    const error = (e as Error).message;
    restart.off = false;
    restart.text = () => t("restart.failed", { error });
    return;
  }
  if (!stillSession(n)) return;
  restart.text = () => t("restart.restarting");
  restart.following = true;
  followRestart(before);
}

// --- the reboot of the computer (with reboot) ----------------------------

/**
 * renderReboot takes GET /api/v1/reboot: the delay and the button while
 * this page may reboot the computer, and otherwise why not; while a
 * reboot waits, when, and the button that takes it back; once it has
 * begun, the page follows the computer back. The question goes where
 * the reboot is no longer offered, a reboot waiting among it.
 */
function renderReboot(v: RebootInfo | null): void {
  const waits = !!(v && v.at && !v.begun);
  // the wait this page holds for the same reboot keeps its timer: a read brings data, and moves nothing of it
  const same = waits && !!timers.reboot && Date.parse((v && v.at) || "") === waitAt;
  if (!same) {
    if (timers.reboot) clearTimeout(timers.reboot);
    timers.reboot = 0;
    waitAt = NaN;
  }
  reboot.shown = !!(v && v.available);
  reboot.cancel = waits;
  if (!reboot.shown || waits) rebootAsk.asking = false;
  if (!v) return;
  if (v.begun) {
    followReboot(Date.parse(v.at || ""));
    return;
  }
  if (waits) {
    const at = Date.parse(v.at || "");
    reboot.text = () => t("reboot.waiting", { time: fmtInstant(new Date(at)) });
    // The start the page waits to see change; a page opened while the
    // reboot waits takes the server's start now.
    if (!rebootBefore) {
      const n = session();
      startedAt().then((s) => {
        if (stillSession(n)) rebootBefore = rebootBefore || s;
      });
    }
    if (same) return;
    // setTimeout fires at once beyond 2^31 ms; the delay is an hour at most.
    waitAt = at;
    timers.reboot = setTimeout(() => followReboot(at), Math.min(Math.max(0, at - Date.now()), 2147483647));
    return;
  }
  // why not, and why the last one failed, in the page's language by their codes (refusalText)
  const blocked = refusalText({ error: v.blocked, code: v.blocked_code, params: v.blocked_params }, "", v.blocked || "");
  const text = [v.available ? t("maint.rebootText") : t("reboot.unavailable", { reason: blocked })];
  if (v.error) text.push(t("reboot.lastFailed", { error: refusalText(v, "", v.error) }));
  const said = text.join(" ");
  reboot.text = () => said;
}

/** loadReboot asks whether the computer can be rebooted from here, for a holder of reboot, not while the page follows a reboot. */
export async function loadReboot(mine: () => boolean = () => true): Promise<void> {
  if (!can("reboot") || reboot.following) return;
  const n = session();
  try {
    const v = await api<RebootInfo>("GET", "api/v1/reboot");
    if (stillSession(n) && mine()) renderReboot(v);
  } catch (e) {
    if (!stillSession(n) || !mine()) return;
    renderReboot(null);
    const error = (e as Error).message;
    reboot.text = () => t("reboot.cannotAsk", { error });
  }
}

/** rebootDelay is the delay typed, in whole seconds, or null when it is not one the server takes. */
export function rebootDelay(): number | null {
  const raw = reboot.delay.trim();
  const n = Number(raw);
  return raw !== "" && Number.isInteger(n) && n >= 0 && n <= REBOOT_DELAY_MAX ? n : null;
}

/** runReboot asks the server for the reboot after delay seconds, then draws the wait, or follows the computer at once. */
export function runReboot(delay: number): Promise<void> {
  return own(owns.reboot, () => postReboot(delay));
}

/** postReboot is runReboot's request and the read that follows it. */
async function postReboot(delay: number): Promise<void> {
  const n = session();
  reboot.off = true;
  rebootBefore = await startedAt();
  if (!stillSession(n)) return;
  try {
    await api("POST", "api/v1/reboot", { delay });
  } catch (e) {
    if (!stillSession(n)) return;
    reboot.off = false;
    reboot.msg = { text: t("reboot.failed", { error: (e as Error).message }), ok: false };
    return;
  }
  if (!stillSession(n)) return;
  reboot.off = false;
  await loadReboot();
}

/** cancelReboot takes a reboot that waits back (DELETE /api/v1/reboot). */
export function cancelReboot(): Promise<void> {
  return own(owns.reboot, deleteReboot);
}

/** deleteReboot is cancelReboot's request and the read that follows it. */
async function deleteReboot(): Promise<void> {
  const n = session();
  try {
    await api("DELETE", "api/v1/reboot");
    if (!stillSession(n)) return;
    reboot.msg = { text: t("reboot.cancelled"), ok: true };
  } catch (e) {
    if (!stillSession(n)) return;
    reboot.msg = { text: t("reboot.cancelFailed", { error: (e as Error).message }), ok: false };
  }
  await loadReboot();
}

/**
 * followReboot follows the computer from the reboot's time: it asks
 * /healthz every RESTART_POLL_MS until the server answers with another
 * start than before, then reads the data and opens the stream again;
 * while the old server still answers it asks whether the reboot failed,
 * and after REBOOT_WAIT_MS it gives up and says so. A sign-out ends it.
 */
function followReboot(at: number): void {
  if (timers.reboot) clearTimeout(timers.reboot);
  timers.reboot = 0;
  waitAt = NaN;
  if (reboot.following) return;
  const n = session();
  reboot.following = true;
  reboot.shown = false;
  reboot.cancel = false;
  rebootAsk.asking = false;
  reboot.text = () => t("reboot.rebooting");
  const until = Math.max(at || 0, Date.now()) + REBOOT_WAIT_MS;
  const step = async () => {
    timers.reboot = 0;
    const now = await startedAt();
    if (!stillSession(n)) return;
    if (!rebootBefore && now) rebootBefore = now; // a page that saw no request of its own
    if (now && now !== rebootBefore) {
      reboot.following = false;
      reboot.text = backAt("reboot.back", now);
      serverBack();
      return;
    }
    if (now) {
      // The old server still answers: the reboot may have failed.
      try {
        const v = await api<RebootInfo>("GET", "api/v1/reboot");
        if (!stillSession(n)) return;
        if (!v.at) {
          reboot.following = false;
          renderReboot(v);
          return;
        }
      } catch {
        // going down
      }
      if (!stillSession(n)) return;
    }
    if (Date.now() > until) {
      reboot.following = false;
      reboot.text = () => t("reboot.notBack");
      return;
    }
    timers.reboot = setTimeout(step, RESTART_POLL_MS);
  };
  timers.reboot = setTimeout(step, RESTART_POLL_MS);
}

/** SHOWN_SETTINGS are the settings the cards show: a change event that sets one reads them again. */
const SHOWN_SETTINGS = ["announce", CUBES_LOADED, "labels.languages", "server.time_zone", ...INTERVALS.map((iv) => iv.key), ...LIMITS.map((l) => l.key)];

/** ROOM_SETTINGS are the limits the rooms' devices take their times or stale flags by: a change event that sets one reads the rooms again (D5-A). */
const ROOM_SETTINGS = LIMITS.filter((l) => l.rooms).map((l) => l.key);

/**
 * The card's reads for the stream's events, one at a time while
 * Maintenance is shown: the settings, the restart's row, the reboot's;
 * the settings' and the reboot's dropped while this page's own request of
 * them is under way, their answers showing nothing where one was made
 * meanwhile.
 */
const reader = burstReader(async (what) => {
  for (const o of [owns.settings, owns.reboot]) if (what.has(o.what) && o.n) o.missed = true; // read once the own request has ended
  if (what.has("settings") && !owns.settings.n) await loadSettings(eventMine(owns.settings));
  if (what.has("restart")) await loadRestart();
  if (what.has("reboot") && !owns.reboot.n) await loadReboot(eventMine(owns.reboot));
}, () => isShown("maint"));

/**
 * pendingOf takes a settings_read event at info, which carries what waits
 * for the next start (at_next_start) and when the file was read, and
 * says that the next start refuses nothing (AP ReloadChecks, D8-B): the
 * restart's row shows them with nothing read. Not while the page follows
 * a restart.
 */
function pendingOf(ev: ServerEvent): void {
  const p = (ev.summary || {}).at_next_start;
  if (!can("restart") || restart.following || !lastRestart || !Array.isArray(p)) return;
  renderRestart({ ...lastRestart, pending: p.map(String), read_at: ev.time || lastRestart.read_at, refused: undefined });
}

/**
 * serverEvent reads the rooms again, whatever page is shown, where a
 * change event says a window limit or a stale threshold was set, here
 * or elsewhere: the server gives each open window its times and each
 * thermostat its stale flag by them, and sends no state event for a
 * change of them, so the tiles' signs follow at once
 * (app.js loadAllRooms; AP ServerLimits, D5-A). While Maintenance is
 * shown it reads again what an event of the stream says has changed:
 * everything the cards show at a resync of the stream, which is how the
 * page learns of a restart (the server's start is written before any
 * stream opens); the announcement, an interval or a limit set (change);
 * a reboot asked for, begun, failed or taken back
 * (reboot, reboot_cancelled); a settings_read event at info says itself
 * what waits for the next start, and that the start refuses nothing; one
 * at warn or above, a read that found the next start refuses something
 * or a note on the file, reads the restart's row, which names what the
 * next start refuses and of which setting, never a note. A restart or a
 * reboot this page follows reads by its own pace (loadRestart and
 * loadReboot read nothing meanwhile), and a reboot's wait keeps its
 * timer.
 */
export function serverEvent(ev: ServerEvent): void {
  const set = settingsChanged(ev);
  if (set.some((k) => ROOM_SETTINGS.includes(k))) loadAllRooms().catch(() => {}); // a failure is the next poll's or event's
  if (!isShown("maint")) return;
  if (set.some((k) => SHOWN_SETTINGS.includes(k))) reader("settings");
  if (ev.kind === "resync") reader("settings", "restart", "reboot");
  else if (ev.kind === "settings_read" && ev.level && ev.level !== "info") reader("restart");
  else if (ev.kind === "settings_read") pendingOf(ev);
  else if (ev.kind === "reboot" || ev.kind === "reboot_cancelled") reader("reboot");
}

/** quiet takes the settings' messages back, as Maintenance is shown, and the Cubes' reads where none runs. */
export function quiet(): void {
  settings.announceSaid = null;
  settings.cubesSaid = null;
  settings.intervalSaid = {};
  settings.limitSaid = {};
  if (!refreshNow.running) refreshNow.said = {}; // a run under way keeps saying how it goes
}

/**
 * forgetMaintenance forgets what the card kept of the user who was
 * signed in (MassimoParts.signedOut): the following of a restart or a
 * reboot ends with its timers, the questions go, the limits' among them, the delay typed is 60
 * again, the Cubes' reads say nothing, and the restart's, the reboot's
 * and the settings' rows, the limits' among them, are read again for the next user.
 */
export function forgetMaintenance(): void {
  timers.restart?.();
  if (timers.reboot) clearTimeout(timers.reboot);
  timers.restart = null;
  timers.reboot = 0;
  rebootBefore = "";
  waitAt = NaN;
  lastRestart = null;
  for (const o of [owns.settings, owns.reboot]) o.missed = false; // a read skipped for the user who was is no read of the next one's
  Object.assign(restart, { shown: false, off: false, text: null, pending: [], refused: [], file: null, following: false, reloaded: null });
  Object.assign(reboot, { shown: false, cancel: false, off: false, text: null, msg: null, following: false, delay: "60" });
  restartAsk.asking = false;
  rebootAsk.asking = false;
  for (const a of Object.values(asks)) Object.assign(a, { asking: false, choice: "" });
  Object.assign(refreshNow, { running: false, said: {} });
  Object.assign(settings, { announce: null, cubesLoaded: null, cubesSaid: null, zone: null, languages: null, intervals: {}, limits: {}, announceSaid: null, zoneSaid: null, languagesSaid: null, intervalSaid: {}, limitSaid: {} });
}
