// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/log/setpointsStore.ts
 *
 * What the log's view of setpoint changes is drawn from (AP
 * SetpointHistory v1.3, Block 6): one Cube's rows with a source, that of the Cube seen last,
 * of the room or device of the address, a page at a time, and the live
 * lines of the stream. Which view is on is logState.setpoints, which the
 * log's address holds (address.ts); the plain log's own lines and choices
 * stay as they were.
 */

import { computed, signal } from "@preact/signals";
import { minuteNow } from "../shared/clock";
import { setAddress } from "../shared/pages";
import { cubePath } from "../shared/path";
import { session, stillSession } from "../shared/session";
import { completeEntries, foldSetpoints, readSetpoints, rowKey, type SetpointEntry, type SetpointPages, type SetpointRow, setpointRow } from "../shared/setpoints";
import { deviceKey } from "./address";
import { LOG_COUNT, LOG_COUNT_RANGE, LOG_PAGE, LOG_POLL_PAGES } from "./kinds";
import type { LogEvent } from "./lines";
import { type SetpointsView, logState } from "./state";
import { logRangeStart } from "./text";

const NONE: SetpointPages = { rows: [], before: undefined, ended: false };

/** What was read, the live lines since the load began, and how the load went. */
export const setpointData = signal({ pages: NONE, live: [] as SetpointRow[], loading: false, loaded: false, error: "" });

/** The Cube the view was read from, "" for none yet; a load raises gen, so that an older one's answer is dropped. */
let cube = "";
let gen = 0;
/** A resync noted while a load or Older was on its way. */
let resync = false;

/** roomWithUid is the view's Cube's room the view's address names, undefined where it names none or the rooms are not loaded. */
export function roomWithUid(uid: string): PageRoom | undefined {
  return uid ? roomsOfCube(state.serial).find((r) => r.room_uid === uid) : undefined;
}

/** roomsNow are the uid of each device's room on the view's Cube, by radio address; empty until its rooms are loaded. */
function roomsNow(): Map<string, string> {
  const rooms = new Map<string, string>();
  for (const r of roomsOfCube(state.serial)) for (const d of r.devices) rooms.set(d.rf_address, r.room_uid || String(r.id));
  return rooms;
}

/** ofView reports whether a live row, which no server filtered, is of the view; room is its device's. */
function ofView(r: SetpointRow, v: SetpointsView, room: string | undefined): boolean {
  if (v.show === "no_program" && (r.setBy === "program" || r.setBy === "linked")) return false;
  if (v.device && r.serial !== v.device && r.rf !== v.device) return false;
  return !v.room || room === v.room;
}

/**
 * entriesOf are the view's complete entries of what was read and came live,
 * within its range. Rows fold by their room: a live one's as it came, else
 * its device's now, else the device alone.
 */
function entriesOf(pages: SetpointPages, live: SetpointRow[], v: SetpointsView, now: Date): SetpointEntry[] {
  const rooms = roomsNow();
  const roomOf = (r: SetpointRow) => r.room || rooms.get(r.rf);
  const stored = new Set(pages.rows.map(rowKey));
  let rows = pages.rows.concat(live.filter((r) => ofView(r, v, roomOf(r)) && !stored.has(rowKey(r))));
  const start = logRangeStart(v.range, now);
  if (start) rows = rows.filter((r) => r.time >= start.getTime());
  return completeEntries(foldSetpoints(rows, (r) => (v.room ? "" : roomOf(r) || "device " + r.rf)), pages.rows[0]?.time, pages.ended);
}

/** setpointEntries are the entries the view shows, the newest change first; under the count, LOG_COUNT of them. */
export const setpointEntries = computed((): SetpointEntry[] => {
  const v = logState.setpoints;
  if (!v) return [];
  const d = setpointData.value;
  void minuteNow.value; // a time range rolls on each minute
  // a load that failed reads no further: what comes live is all there is
  let out = entriesOf(d.error ? { ...d.pages, ended: true } : d.pages, d.live, v, new Date());
  if (v.range === LOG_COUNT_RANGE) out = out.slice(0, LOG_COUNT);
  return out.sort((a, b) => b.first.time - a.first.time);
});

/** viewURL is where the view's pages come from: its Cube's log under its filters. */
function viewURL(v: SetpointsView): string {
  let q = "/log?setpoints=" + v.show + "&limit=" + LOG_PAGE;
  if (v.room) q += "&room=" + encodeURIComponent(v.room);
  if (v.device) q += "&device=" + encodeURIComponent(v.device);
  return cubePath(cube) + q;
}

/** read reads on from held until the view has want complete entries or the log ends; null where the answer came too late. */
function read(v: SetpointsView, held: SetpointPages, want: number): Promise<SetpointPages | null> {
  const mine = gen;
  const n = session();
  const start = logRangeStart(v.range);
  const url = viewURL(v) + (start ? "&since=" + encodeURIComponent(start.toISOString()) : "");
  return readSetpoints(held, async (before) => (await api<LogEvent[]>("GET", url + (before ? "&before=" + before : ""))) || [], LOG_PAGE,
    (p) => entriesOf(p, setpointData.peek().live, v, new Date()).length >= want, () => mine !== gen || !stillSession(n));
}

/** newestId is the id of the newest row read of the server's log, 0 for none. */
function newestId(pages: SetpointPages): number {
  return pages.rows.reduce((id, r) => Math.max(id, r.id), 0);
}

/** loadSetpoints reads the view anew from the newest. */
export async function loadSetpoints(): Promise<void> {
  const v = logState.setpoints;
  if (!v || !state.serial) return;
  cube = state.serial;
  const mine = ++gen;
  resync = false;
  if (v.device && !deviceKey(v.device)) {
    // no device is named so: nothing to ask for
    setpointData.value = { pages: { ...NONE, ended: true }, live: [], loading: false, loaded: true, error: "" };
    return;
  }
  setpointData.value = { pages: NONE, live: [], loading: true, loaded: false, error: "" };
  let pages: SetpointPages | null = null;
  let error = "";
  try {
    pages = await read(v, NONE, v.range === LOG_COUNT_RANGE ? LOG_COUNT : 1);
  } catch (e) {
    error = (e as Error).message || String(e);
  }
  if (mine !== gen || (!pages && !error)) return;
  setpointData.value = { ...setpointData.peek(), pages: pages || NONE, loading: false, loaded: true, error };
  settled();
}

/**
 * olderSetpoints reads further back, until another entry is complete; where
 * the log the rows came from is gone (409 to the newest row's id), it loads
 * the view again, as the log's Older does.
 */
export async function olderSetpoints(): Promise<void> {
  const v = logState.setpoints;
  const d = setpointData.peek();
  if (!v || d.loading || d.pages.ended) return;
  const mine = gen;
  setpointData.value = { ...d, loading: true };
  let pages: SetpointPages | null = null;
  try {
    const newest = newestId(d.pages);
    if (newest) await api("GET", cubePath(cube) + "/log?limit=1&after=" + newest);
    if (mine !== gen) return;
    pages = await read(v, d.pages, entriesOf(d.pages, d.live, v, new Date()).length + 1);
  } catch (e) {
    if (mine !== gen) return;
    if ((e as { status?: number }).status === 409) return loadSetpoints();
    showMessage(t("log.cannotLoad", { error: (e as Error).message }), false, true);
  }
  if (mine !== gen) return;
  setpointData.value = { ...setpointData.peek(), pages: pages || d.pages, loading: false };
  settled();
}

/** settled reads on once for a resync that came while a load or Older was on its way. */
function settled(): void {
  if (resync) void resyncSetpoints();
}

/**
 * resyncSetpoints follows the stream's resync as the log does: it reads on
 * from the newest row, what was read and the scroll kept; it loads anew
 * where there is no row to read on from, at a 409 and past LOG_POLL_PAGES.
 */
export async function resyncSetpoints(): Promise<void> {
  const v = logState.setpoints;
  const d = setpointData.peek();
  if (!v) return;
  resync = d.loading;
  if (d.loading) return;
  let after = newestId(d.pages);
  if (!after || d.error) return loadSetpoints();
  const mine = gen;
  const n = session();
  setpointData.value = { ...d, loading: true };
  const got: SetpointRow[] = [];
  let reload = false;
  try {
    for (let page = 1; ; page++) {
      const evs = (await api<LogEvent[]>("GET", viewURL(v) + "&after=" + after)) || [];
      if (mine !== gen || !stillSession(n)) return;
      got.push(...evs.map(setpointRow).filter((r): r is SetpointRow => !!r && r.id > after));
      const last = evs.length ? evs[evs.length - 1].id || 0 : 0;
      if (evs.length < LOG_PAGE || last <= after) break;
      reload = page === LOG_POLL_PAGES;
      if (reload) break;
      after = last;
    }
  } catch (e) {
    reload = (e as { status?: number }).status === 409; // any other failure leaves the rest to the next
  }
  if (mine !== gen) return;
  if (reload) return loadSetpoints();
  const now = setpointData.peek();
  setpointData.value = { ...now, pages: { ...now.pages, rows: now.pages.rows.concat(got) }, loading: false };
  settled();
}

/** liveSetpoint takes a live line of the stream, the view's Cube's, while the view is on, with the room its device is in now. */
export function liveSetpoint(ev: LogEvent): void {
  if (!logState.setpoints) return;
  const row = setpointRow(ev);
  if (!row) return;
  row.room = roomsNow().get(row.rf);
  setpointData.value = { ...setpointData.peek(), live: [...setpointData.peek().live, row] };
}

/** forgetSetpoints forgets what was read, an answer on its way with it. */
export function forgetSetpoints(): void {
  gen++;
  cube = "";
  resync = false;
  setpointData.value = { pages: NONE, live: [], loading: false, loaded: false, error: "" };
}

/** leaveSetpoints ends the view: the log is the plain one again, with its own choices. */
export function leaveSetpoints(): void {
  logState.setpoints = null;
  forgetSetpoints();
}

/**
 * chooseSetpointCube takes the view's Cube choice: the changes of that
 * Cube, which is then the one seen (chooseCube); the room or device was the
 * one before's, so the view is of the whole Cube.
 */
export function chooseSetpointCube(serial: string): void {
  if (!logState.setpoints || serial === state.serial) return;
  logState.setpoints = { ...logState.setpoints, room: "", device: "" };
  cube = serial; // so that the change does not end the view
  chooseCube(serial); // the view loaded anew, its address written (logCubeChanged)
}

/** setpointsCubeChanged ends the view where another Cube is seen, and says so: its room or device is the one before's. */
export function setpointsCubeChanged(): boolean {
  if (!logState.setpoints || !cube || cube === state.serial) return false;
  leaveSetpoints();
  return true;
}

/** chooseSetpoints takes the view's range or the week programme switch, into the address and loaded anew. */
export function chooseSetpoints(change: Partial<SetpointsView>, hash: () => string): void {
  if (!logState.setpoints) return;
  logState.setpoints = { ...logState.setpoints, ...change };
  setAddress(hash(), "replace");
  void loadSetpoints();
}
