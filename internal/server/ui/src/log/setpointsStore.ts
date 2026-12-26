// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/log/setpointsStore.ts
 *
 * What the log's view of setpoint changes is drawn from (AP
 * SetpointHistory v1.3, Block 6): the header's Cube's rows with a source,
 * of the room or device of the address, a page at a time, and the live
 * lines of the stream. Which view is on is logState.setpoints, which the
 * log's address holds (address.ts); the plain log's own lines and choices
 * stay as they were.
 */

import { computed, signal } from "@preact/signals";
import { minuteNow } from "../shared/clock";
import { setAddress } from "../shared/pages";
import { session, stillSession } from "../shared/session";
import { completeEntries, foldSetpoints, readSetpoints, rowKey, type SetpointEntry, type SetpointPages, type SetpointRow, setpointRow } from "../shared/setpoints";
import { LOG_COUNT, LOG_COUNT_RANGE, LOG_PAGE } from "./kinds";
import type { LogEvent } from "./lines";
import { type SetpointsView, logState } from "./state";
import { logRangeStart, logRoomsOf } from "./text";

const NONE: SetpointPages = { rows: [], before: undefined, ended: false };

/** What was read, the live lines since the load began, and how the load went. */
export const setpointData = signal({ pages: NONE, live: [] as SetpointRow[], loading: false, loaded: false, error: "" });

/** The Cube the view was read from, "" for none yet; a load raises gen, so that an older one's answer is dropped. */
let cube = "";
let gen = 0;

/** roomWithUid is the header Cube's room the view's address names, undefined where it names none or the rooms are not loaded. */
export function roomWithUid(uid: string): PageRoom | undefined {
  return uid && state.roomsOf === state.serial ? state.rooms.find((r) => r.room_uid === uid) : undefined;
}

/** roomOfRow is the room a row folds in: the address's, else its device's room now, else its device alone. */
function roomOfRow(r: SetpointRow): string {
  if (logState.setpoints?.room) return "";
  const room = logRoomsOf()?.rooms.find((x) => x.devices.some((d) => d.rf_address === r.rf));
  return room ? "room " + room.id : "device " + r.rf;
}

/** ofView reports whether a live row, which no server filtered, is of the view. */
function ofView(r: SetpointRow, v: SetpointsView): boolean {
  if (v.show === "no_program" && r.setBy === "program") return false;
  if (v.device && r.serial !== v.device && r.rf !== v.device) return false;
  return !v.room || !!roomWithUid(v.room)?.devices.some((d) => d.rf_address === r.rf);
}

/** entriesOf are the view's complete entries of what was read and came live, within its range. */
function entriesOf(pages: SetpointPages, live: SetpointRow[], v: SetpointsView, now: Date): SetpointEntry[] {
  const stored = new Set(pages.rows.map(rowKey));
  let rows = pages.rows.concat(live.filter((r) => ofView(r, v) && !stored.has(rowKey(r))));
  const start = logRangeStart(v.range, now);
  if (start) rows = rows.filter((r) => r.time >= start.getTime());
  return completeEntries(foldSetpoints(rows, roomOfRow), pages.rows[0]?.time, pages.ended);
}

/** setpointEntries are the entries the view shows, the newest change first; under the count, LOG_COUNT of them. */
export const setpointEntries = computed((): SetpointEntry[] => {
  const v = logState.setpoints;
  if (!v) return [];
  const d = setpointData.value;
  void minuteNow.value; // a time range rolls on each minute
  let out = entriesOf(d.pages, d.live, v, new Date());
  if (v.range === LOG_COUNT_RANGE) out = out.slice(0, LOG_COUNT);
  return out.sort((a, b) => b.first.time - a.first.time);
});

/** read reads on from held until the view has want complete entries or the log ends; null where the answer came too late. */
function read(v: SetpointsView, held: SetpointPages, want: number): Promise<SetpointPages | null> {
  const mine = gen;
  const n = session();
  const start = logRangeStart(v.range);
  let q = "/log?setpoints=" + v.show + "&limit=" + LOG_PAGE;
  if (v.room) q += "&room=" + encodeURIComponent(v.room);
  if (v.device) q += "&device=" + encodeURIComponent(v.device);
  if (start) q += "&since=" + encodeURIComponent(start.toISOString());
  const url = base() + q;
  return readSetpoints(held, async (before) => (await api<LogEvent[]>("GET", url + (before ? "&before=" + before : ""))) || [], LOG_PAGE,
    (p) => entriesOf(p, setpointData.peek().live, v, new Date()).length >= want, () => mine !== gen || !stillSession(n));
}

/** loadSetpoints reads the view anew from the newest. */
export async function loadSetpoints(): Promise<void> {
  const v = logState.setpoints;
  if (!v || !state.serial) return;
  cube = state.serial;
  const mine = ++gen;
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
}

/** olderSetpoints reads further back, until another entry is complete. */
export async function olderSetpoints(): Promise<void> {
  const v = logState.setpoints;
  const d = setpointData.peek();
  if (!v || d.loading || d.pages.ended) return;
  const mine = gen;
  setpointData.value = { ...d, loading: true };
  let pages: SetpointPages | null = null;
  try {
    pages = await read(v, d.pages, entriesOf(d.pages, d.live, v, new Date()).length + 1);
  } catch (e) {
    if (mine === gen) showMessage(t("log.cannotLoad", { error: (e as Error).message }), false, true);
  }
  if (mine !== gen) return;
  setpointData.value = { ...setpointData.peek(), pages: pages || d.pages, loading: false };
}

/** liveSetpoint takes a live line of the stream, the header Cube's, while the view is on. */
export function liveSetpoint(ev: LogEvent): void {
  if (!logState.setpoints) return;
  const row = setpointRow(ev);
  if (row) setpointData.value = { ...setpointData.peek(), live: [...setpointData.peek().live, row] };
}

/** forgetSetpoints forgets what was read, an answer on its way with it. */
export function forgetSetpoints(): void {
  gen++;
  cube = "";
  setpointData.value = { pages: NONE, live: [], loading: false, loaded: false, error: "" };
}

/** leaveSetpoints ends the view: the log is the plain one again, with its own choices. */
export function leaveSetpoints(): void {
  logState.setpoints = null;
  forgetSetpoints();
}

/** setpointsCubeChanged ends the view where another Cube was chosen: its room or device is the one before's. */
export function setpointsCubeChanged(): void {
  if (logState.setpoints && cube && cube !== state.serial) leaveSetpoints();
}

/** chooseSetpoints takes the view's range or the week programme switch, into the address and loaded anew. */
export function chooseSetpoints(change: Partial<SetpointsView>, hash: () => string): void {
  if (!logState.setpoints) return;
  logState.setpoints = { ...logState.setpoints, ...change };
  setAddress(hash(), "replace");
  void loadSetpoints();
}
