// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/log/alerts.ts
 *
 * The log's open alerts (AP LogAlerts; AP UiParts, Block 11, from
 * log.js; AP OpenAlerts, Block 3): every warning and error of the log
 * that nothing has settled (GET /api/v1/log/alerts?seen=true), each with
 * whether the person has seen it, by the server's marks or this
 * browser's, and with its line while the log shows Open alerts
 * (lines=true), which the log draws then (onAlertLines). ☰ and its Log
 * entry show the unseen and the open ones and the worst open alert's
 * tone, until every one is settled (MassimoParts.chrome.log, D2-B,
 * D9-A); the log highlights the unseen ones. A line is marked with its
 * Mark seen, the lines shown with Mark shown as seen, one by one (D5-A);
 * opening the log marks nothing. An alert of a kind that only a person
 * settles is settled with its line's Settle, for everyone (D10-B). The
 * marks follow a signed-in user with the capability preferences (the
 * preference log.seen); else this browser keeps them. The page global
 * logAlerts (log.js) is this file's state.
 */

import { computed, type ReadonlySignal } from "@preact/signals";
import type { LogAlert, LogAlerts } from "../api";
import { live } from "../shared/live";
import { me } from "../shared/me";
import { session, stillSession } from "../shared/session";
import { LOG_OPEN } from "./kinds";
import { type LogEvent, type LogLine, logLine } from "./lines";
import { logState } from "./state";

/** LOG_SEEN_KEY is where a browser keeps its marks for nobody signed in. */
const LOG_SEEN_KEY = "massimo.log.seen";

/** LOG_SEEN_LINES is how many lines are kept marked one by one, the server's limit. */
const LOG_SEEN_LINES = 500;

/** An open alert as the page keeps it: the server's, with whether it is seen, by the server's marks or this browser's. */
export interface OpenAlert extends LogAlert {
  seen: boolean;
}

/** The marks: every problem up to all (an older page's Mark all as seen), and lines one by one after it. */
interface Seen {
  all: number;
  lines: number[];
}

/** logAlerts is the log's open alerts, each field a signal underneath. */
export const logAlerts = live({
  /** Every open alert, newest first, each with whether it is seen. */
  list: [] as OpenAlert[],
  /** The unseen ones' ids to their levels: the lines highlighted. */
  levels: new Map<number, string>(),
  /** The ids of those a person settles (settle). */
  settles: new Set<number>(),
  /** The worst open alert's level, seen or not: error, warn or "". */
  level: "",
  /** The marks. */
  seen: { all: 0, lines: [] } as Seen,
  /** Whose marks seen holds: the user's name, "" for this browser's, null before they are read. */
  seenOf: null as string | null,
});

/** The level of each line's id as a signal of its own, made the first time a line asks (levelOf). */
let levelSignals = new Map<number, ReadonlySignal<string>>();

/** Whether each line's id is an alert a person settles, as a signal of its own, made the first time a line asks (settleOf). */
let settleSignals = new Map<number, ReadonlySignal<boolean>>();

/**
 * levelOf is a line's level among the alerts not yet seen, by its id,
 * "" for none: a signal of its own, so that a line drawn reads its own
 * and is drawn again when that changes alone, also after its id changed
 * (a live line a load brought).
 */
export function levelOf(id: number): ReadonlySignal<string> {
  let s = levelSignals.get(id);
  if (!s) {
    s = computed(() => (id ? logAlerts.levels.get(id) || "" : ""));
    levelSignals.set(id, s);
  }
  return s;
}

/** settleOf says, by a line's id, whether the line is an open alert that a person settles (its Settle), as levelOf says its level. */
export function settleOf(id: number): ReadonlySignal<boolean> {
  let s = settleSignals.get(id);
  if (!s) {
    s = computed(() => !!id && logAlerts.settles.has(id));
    settleSignals.set(id, s);
  }
  return s;
}

/** keepLevelsOf forgets the level and settle signals of the ids no longer among lines, at a load and as lines are cut: they go with their lines. */
export function keepLevelsOf(lines: LogLine[]): void {
  if (!levelSignals.size && !settleSignals.size) return;
  const ids = new Set<number>();
  for (const l of lines) if (l.id) ids.add(l.id);
  for (const id of levelSignals.keys()) if (!ids.has(id)) levelSignals.delete(id);
  for (const id of settleSignals.keys()) if (!ids.has(id)) settleSignals.delete(id);
}

/** logSeenOwner is whose marks the page keeps: the signed-in user's where they follow the user (canSync, login.js), else this browser's. */
function logSeenOwner(): string {
  return canSync() && me.value?.user ? me.value.user.name : "";
}

/** validSeen is a marks document as the page keeps it, or none. */
function validSeen(v: unknown): Seen {
  if (!v || typeof v !== "object") return { all: 0, lines: [] };
  const doc = v as { all?: unknown; lines?: unknown };
  const all = Number.isSafeInteger(doc.all) && (doc.all as number) > 0 ? (doc.all as number) : 0;
  const lines = Array.isArray(doc.lines) ? doc.lines.filter((id) => Number.isSafeInteger(id) && id > all) : [];
  return { all, lines: lines.slice(-LOG_SEEN_LINES) };
}

/** marked says whether the page's marks hold a line seen. */
function marked(id: number): boolean {
  return id <= logAlerts.seen.all || logAlerts.seen.lines.includes(id);
}

/** loadLogSeen reads the marks of whoever the page is for now: the user's preference, else this browser's. */
async function loadLogSeen(): Promise<boolean> {
  const owner = logSeenOwner();
  if (logAlerts.seenOf === owner) return true;
  let v: unknown = null;
  if (owner) {
    const n = session();
    try {
      // every key, {} for none: the key alone would answer 404 before the first mark
      v = ((await api<Record<string, unknown>>("GET", "api/v1/me/preferences")) || {})["log.seen"];
    } catch {
      return true; // asked again at the next poll
    }
    if (!stillSession(n)) return false;
  } else {
    try {
      v = JSON.parse(readStored(LOG_SEEN_KEY) || "null");
    } catch {
      v = null;
    }
  }
  logAlerts.seen = validSeen(v);
  logAlerts.seenOf = owner;
  return true;
}

/** What takes back the message line's failure of the last save of the marks, once a later save of them works (saveLogSeen), and never another message the line has been given since. */
let markFailed: (() => void) | null = null;

/** saveLogSeen keeps the marks: as the user's preference, else in this browser. A save that fails says so on the message line; the next one that works takes that line back. */
async function saveLogSeen(): Promise<void> {
  const doc = { all: logAlerts.seen.all, lines: logAlerts.seen.lines };
  if (!logAlerts.seenOf) {
    store(LOG_SEEN_KEY, JSON.stringify(doc));
    return;
  }
  const n = session();
  try {
    await api("PUT", "api/v1/me/preferences/log.seen", doc);
    markFailed?.();
    markFailed = null;
  } catch (e) {
    if (stillSession(n)) markFailed = showMessage(t("log.markFailed", { error: (e as Error).message }), false);
  }
}

/** What takes the open alerts' lines, the log's store (onAlertLines). */
let alertLines: (lines: LogLine[]) => void = () => {};

/** onAlertLines names what takes the open alerts' lines, oldest first, from each answer that has them: the log's store, which draws them under Open alerts. */
export function onAlertLines(take: (lines: LogLine[]) => void): void {
  alertLines = take;
}

/** The questions for the alerts asked, and the newest whose answer was taken: an answer of an older question than one taken is dropped. */
let asked = 0;
let taken = 0;

/**
 * readLogAlerts asks for every open alert, the seen ones too, with their
 * lines where lines is true, and takes them: each seen where the server
 * or the page's marks say so (a mark on its way to the server counts);
 * ☰'s sign and the lines' highlights follow, and the lines go to the log
 * (onAlertLines). An answer that comes after a sign-out, or after the
 * answer of a later question, is dropped. It resolves to the request's
 * error where it failed, which leaves everything as it was, else null.
 */
export async function readLogAlerts(lines: boolean): Promise<Error | null> {
  const n = session();
  if (!(await loadLogSeen()) || !stillSession(n)) return null;
  const q = ++asked;
  let a: LogAlerts | null;
  try {
    a = await api<LogAlerts>("GET", "api/v1/log/alerts?seen=true" + (lines ? "&lines=true" : ""));
  } catch (e) {
    return e as Error; // the sign stays as it was
  }
  if (!stillSession(n) || q < taken) return null;
  taken = q;
  const list = ((a && a.alerts) || []).map((x): OpenAlert => ({ ...x, seen: x.seen === true || marked(x.id) }));
  setLogAlerts(list);
  if (lines) {
    alertLines(
      list
        .filter((x) => x.line)
        .map((x) => logLine(x.line as LogEvent))
        .reverse(),
    );
  }
  return null;
}

/**
 * loadLogAlerts asks for the log's open alerts (readLogAlerts), with
 * their lines while the log shows Open alerts, and hands ☰ its sign; the
 * lines' highlights follow. The poll asks so, and refresh.
 */
export async function loadLogAlerts(): Promise<void> {
  await readLogAlerts(logState.open && logState.level === LOG_OPEN);
}

/** sameLevels says whether two maps of ids to levels are the same, in order. */
function sameLevels(a: Map<number, string>, b: Map<number, string>): boolean {
  return [...a].join() === [...b].join();
}

/** setLogAlerts takes the open alerts; the lines whose level or Settle changed are drawn again, alone. */
function setLogAlerts(list: OpenAlert[]): void {
  const levels = new Map(list.filter((x) => !x.seen).map((x) => [x.id, x.level]));
  const settles = new Set(list.filter((x) => x.settle).map((x) => x.id));
  logAlerts.list = list;
  if (!sameLevels(levels, logAlerts.levels)) logAlerts.levels = levels;
  if ([...settles].join() !== [...logAlerts.settles].join()) logAlerts.settles = settles;
  logAlerts.level = list.some((x) => x.level === "error") ? "error" : list.length ? "warn" : "";
  renderLogSign();
}

/**
 * renderLogSign hands ☰ the log's open alerts: the unseen ones, the open
 * ones and the worst open alert's tone, for its Log entry's sign and
 * count and ☰'s mark (ui/src/chrome/, MassimoParts.chrome.log).
 */
export function renderLogSign(): void {
  const tone = logAlerts.level === "error" ? "bad" : logAlerts.level ? "warn" : "";
  const list = logAlerts.list;
  window.MassimoParts.chrome.log(list.filter((x) => !x.seen).length, list.length, tone);
}

/** markLogSeen marks lines seen, one by one: each stays open, without its highlight. */
export function markLogSeen(ids: number[]): void {
  if (!ids.length) return;
  const seen = logAlerts.seen;
  const add = ids.filter((id) => id > seen.all && !seen.lines.includes(id));
  if (add.length) logAlerts.seen = { all: seen.all, lines: seen.lines.concat(add).slice(-LOG_SEEN_LINES) };
  const now = new Set(ids);
  setLogAlerts(logAlerts.list.map((x) => (now.has(x.id) && !x.seen ? { ...x, seen: true } : x)));
  saveLogSeen();
}

/**
 * settleLogAlert settles an open alert that a person settles, for
 * everyone (POST /api/v1/log/alerts/{id}/settle), then asks for the
 * alerts again; a refusal is said on the message line, in the page's
 * language, and the alerts are asked for all the same.
 */
export async function settleLogAlert(id: number): Promise<void> {
  const n = session();
  try {
    await api("POST", "api/v1/log/alerts/" + id + "/settle");
  } catch (e) {
    if (!stillSession(n)) return;
    showMessage(t("log.settleFailed", { error: (e as Error).message }), false);
  }
  if (stillSession(n)) await loadLogAlerts();
}

/** forgetLogAlerts forgets the alerts and whose marks they were, at a sign-out: ☰ shows none until the next user's are read. */
export function forgetLogAlerts(): void {
  logAlerts.list = [];
  logAlerts.levels = new Map();
  logAlerts.settles = new Set();
  logAlerts.level = "";
  logAlerts.seen = { all: 0, lines: [] };
  logAlerts.seenOf = null;
  levelSignals = new Map();
  settleSignals = new Map();
  taken = asked;
  renderLogSign();
}
