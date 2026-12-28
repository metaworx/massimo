// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/log/setpointsStore.ts
 *
 * What the log's view of setpoint changes is drawn from (AP
 * SetpointHistory v1.3, Block 6): the header's Cube's rows with a source,
 * of the room or device of the address, a page at a time, and the live
 * lines of the stream. Where an apartment is chosen, the rows of its rooms
 * (AP Apartments v1.6, Block 19 item 2), read from the server's log room by
 * room, and the live lines of its stream. Which view is on is
 * logState.setpoints, which the log's address holds (address.ts); the plain
 * log's own lines and choices stay as they were.
 */

import { computed, signal } from "@preact/signals";
import { minuteNow } from "../shared/clock";
import { cubelessOf } from "../shared/me";
import { setAddress } from "../shared/pages";
import { session, stillSession } from "../shared/session";
import { completeEntries, foldSetpoints, readSetpoints, rowKey, type SetpointEntry, type SetpointPages, type SetpointRow, setpointRow } from "../shared/setpoints";
import { deviceKey } from "./address";
import { LOG_COUNT, LOG_COUNT_RANGE, LOG_PAGE, LOG_POLL_PAGES } from "./kinds";
import type { LogEvent } from "./lines";
import { type SetpointsView, logState } from "./state";
import { logRangeStart } from "./text";

const NONE: SetpointPages = { rows: [], before: undefined, ended: false };

/** ROOM_PAGE_MIN is the least a room's read backwards asks for, however many rooms share the page. */
const ROOM_PAGE_MIN = 20;

/** RoomRead is one room's log read backwards: the rows fetched and not yet shown, oldest first, the id to read before, and whether no more are. */
interface RoomRead {
  url: string;
  room: string;
  size: number;
  held: LogEvent[];
  before: number | undefined;
  done: boolean;
}

/** ViewPages are what was read; of an apartment's view, how far each room is (RoomRead). */
type ViewPages = SetpointPages & { rooms?: RoomRead[] };

/** What was read, the live lines since the load began, and how the load went. */
export const setpointData = signal({ pages: NONE as ViewPages, live: [] as SetpointRow[], loading: false, loaded: false, error: "" });

/** What the view was read of (viewKey), "" for nothing yet; a load raises gen, so that an older one's answer is dropped. */
let of = "";
let gen = 0;
/** The apartment's rooms the view was read of (roomsKey). */
let readRooms = "";
/** A resync noted while a load or Older was on its way. */
let resync = false;
/** A load waits for the apartment's rooms, which say what to read. */
let waiting = false;

/** viewKey names what the view is of, as state.roomsOf names what the rooms are of: the apartment chosen, else the header's Cube. */
function viewKey(): string {
  return state.apt ? "apt:" + state.apt.uid : state.serial || "";
}

/** viewRooms are the rooms of what the view is of, null until they are loaded. */
export function viewRooms(): PageRoom[] | null {
  return viewKey() && state.roomsOf === viewKey() ? state.rooms : null;
}

/** roomsKey names the rooms of the view, so that one added or lost is seen. */
function roomsKey(): string {
  return (viewRooms() || []).map((r) => r.room_uid || "").sort().join();
}

/** roomWithUid is the room of the view the address names, undefined where it names none or the rooms are not loaded. */
export function roomWithUid(uid: string): PageRoom | undefined {
  return uid ? viewRooms()?.find((r) => r.room_uid === uid) : undefined;
}

/** shownDevice is the device of the view the address names by its S/N or radio address, and the room that holds it; undefined where the page knows none. */
export function shownDevice(key: string) {
  const is = (d: { serial?: string; rf_address: string }) => d.serial === key || d.rf_address === key;
  const rooms = viewRooms();
  if (!rooms) return undefined;
  const room = rooms.find((x) => x.devices.some(is));
  const d = room ? room.devices.find(is) : state.apt ? undefined : state.unlisted.find(is);
  return d && { d, room };
}

/** roomsNow are the uid of each device's room of the view, by radio address; empty until its rooms are loaded. */
function roomsNow(): Map<string, string> {
  const rooms = new Map<string, string>();
  for (const r of viewRooms() || []) for (const d of r.devices) rooms.set(d.rf_address, r.room_uid || String(r.id));
  return rooms;
}

/** ofView reports whether a live row, which no server filtered, is of the view; room is its device's. */
function ofView(r: SetpointRow, v: SetpointsView, room: string | undefined): boolean {
  if (v.show === "no_program" && (r.setBy === "program" || r.setBy === "linked")) return false;
  // a scoped reader's lines name no S/N: the apartment's device is matched by its radio address
  const rf = state.apt && v.device ? shownDevice(v.device)?.d.rf_address : undefined;
  if (v.device && r.serial !== v.device && r.rf !== v.device && r.rf !== rf) return false;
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

/**
 * viewReads are the reads one page of the view takes: the header Cube's log
 * under its filters. For an apartment, the server's log of each of its rooms,
 * or of the one the address names: the server's room filter says what is the
 * room's, and its pages are of the rows after it; none for a room or device
 * the apartment does not have.
 */
function viewReads(v: SetpointsView, limit = LOG_PAGE): { url: string; room?: string }[] {
  const q = "?setpoints=" + v.show + "&limit=" + limit;
  const enc = encodeURIComponent;
  if (!state.apt) return [{ url: base() + "/log" + q + (v.room ? "&room=" + enc(v.room) : "") + (v.device ? "&device=" + enc(v.device) : "") }];
  let device = "";
  if (v.device) {
    const shown = shownDevice(v.device);
    if (!shown) return [];
    device = "&device=" + enc(shown.d.rf_address);
  }
  const uids = (viewRooms() || []).map((r) => r.room_uid || "").filter((uid) => uid && (!v.room || uid === v.room));
  return uids.map((uid) => ({ url: "api/v1/log" + q + device + "&room=" + enc(uid), room: uid }));
}

/**
 * viewPage is one page of the view under the cursor and range of extra: a
 * Cube's, or forward an apartment's, its reads' rows by id, the oldest
 * LOG_PAGE of them (an apartment's backwards is roomsPage).
 */
async function viewPage(v: SetpointsView, extra: string): Promise<LogEvent[]> {
  const pages = await Promise.all(viewReads(v).map(async (r) => {
    const evs = (await api<LogEvent[]>("GET", r.url + extra)) || [];
    return r.room ? evs.map((e) => ({ ...e, apt_room: r.room })) : evs;
  }));
  if (pages.length === 1) return pages[0];
  const all = pages.flat().sort((a, b) => (a.id || 0) - (b.id || 0));
  return all.slice(0, LOG_PAGE);
}

/**
 * roomReads are the reads backwards of an apartment's view, none begun: each
 * room asks for its share of a page, ROOM_PAGE_MIN at least.
 */
function roomReads(v: SetpointsView): RoomRead[] {
  const size = Math.max(ROOM_PAGE_MIN, Math.ceil(LOG_PAGE / Math.max(1, viewReads(v).length)));
  return viewReads(v, size).map((r) => ({ url: r.url, room: r.room || "", size, held: [], before: undefined, done: false }));
}

/**
 * roomsPage is the next page backwards of an apartment's view, oldest first,
 * empty at the end. A room is read on, from its own oldest row, once none of
 * its rows is held; and the rows given out are those down to the id to which
 * every room with more is read, so that none lies between two pages. It
 * writes what is held into rooms.
 */
async function roomsPage(rooms: RoomRead[], extra: string): Promise<LogEvent[]> {
  let out: LogEvent[] = [];
  do {
    await Promise.all(rooms.filter((r) => !r.done && !r.held.length).map(async (r) => {
      const evs = (await api<LogEvent[]>("GET", r.url + extra + (r.before ? "&before=" + r.before : ""))) || [];
      r.held = evs.map((e) => ({ ...e, apt_room: r.room }));
      r.before = evs[0]?.id || r.before;
      r.done = evs.length < r.size || !evs[0]?.id;
    }));
    const floor = Math.max(0, ...rooms.filter((r) => !r.done).map((r) => r.before || 0));
    out = rooms.flatMap((r) => {
      const at = r.held.findIndex((e) => (e.id || 0) >= floor);
      if (at < 0) return [];
      const given = r.held.slice(at);
      r.held = r.held.slice(0, at);
      return given;
    });
  } while (!out.length && rooms.some((r) => !r.done || r.held.length));
  return out.sort((a, b) => (a.id || 0) - (b.id || 0));
}

/** read reads on from held until the view has want complete entries or the log ends; null where the answer came too late. */
async function read(v: SetpointsView, held: ViewPages, want: number): Promise<ViewPages | null> {
  const mine = gen;
  const n = session();
  const start = logRangeStart(v.range);
  const since = start ? "&since=" + encodeURIComponent(start.toISOString()) : "";
  const enough = (p: SetpointPages) => entriesOf(p, setpointData.peek().live, v, new Date()).length >= want;
  const stale = () => mine !== gen || !stillSession(n);
  if (!state.apt) return readSetpoints(held, (before) => viewPage(v, since + (before ? "&before=" + before : "")), LOG_PAGE, enough, stale);
  // a copy, kept with the pages alone: a read that fails leaves each room where it was
  const rooms = (held.rooms || roomReads(v)).map((r) => ({ ...r }));
  const p = await readSetpoints(held, () => roomsPage(rooms, since), LOG_PAGE, enough, stale, () => rooms.every((r) => r.done && !r.held.length));
  return p && { ...p, rooms };
}

/** newestId is the id of the newest row read of the server's log, 0 for none. */
function newestId(pages: SetpointPages): number {
  return pages.rows.reduce((id, r) => Math.max(id, r.id), 0);
}

/**
 * setpointsOffered says whether the view of setpoint changes is offered: not
 * to a user the page reads no Cube route for with no apartment chosen, as it
 * then has no rooms to show (AP Apartments v1.6).
 */
export function setpointsOffered(): boolean {
  return !!state.apt || !cubelessOf();
}

/** loadSetpoints reads the view anew from the newest. */
export async function loadSetpoints(): Promise<void> {
  const v = logState.setpoints;
  if (!v || !viewKey()) return;
  of = viewKey();
  readRooms = roomsKey();
  const mine = ++gen;
  resync = false;
  waiting = false;
  if (v.device && !deviceKey(v.device)) {
    // no device is named so: nothing to ask for
    setpointData.value = { pages: { ...NONE, ended: true }, live: [], loading: false, loaded: true, error: "" };
    return;
  }
  setpointData.value = { pages: NONE, live: [], loading: true, loaded: false, error: "" };
  if (state.apt && !viewRooms()) {
    waiting = true; // loaded once they are there (roomsForSetpoints)
    return;
  }
  let pages: ViewPages | null = null;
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

/** roomsForSetpoints loads the view that waited for the apartment's rooms, once they are there, and anew where a room was added or lost. */
export function roomsForSetpoints(): void {
  if (!viewRooms()) return;
  if (waiting || (state.apt && logState.open && logState.setpoints && of === viewKey() && readRooms !== roomsKey())) void loadSetpoints();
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
  let pages: ViewPages | null = null;
  try {
    const newest = newestId(d.pages);
    if (newest) await api("GET", (state.apt ? "api/v1/log" : base() + "/log") + "?limit=1&after=" + newest);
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
      const evs = await viewPage(v, "&after=" + after);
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

/** liveSetpoint takes a live line of the view's stream while the view is on, with the room its device is in now; an apartment's view takes none of another room. */
export function liveSetpoint(ev: LogEvent): void {
  if (!logState.setpoints) return;
  const row = setpointRow(ev);
  if (!row) return;
  row.room = roomsNow().get(row.rf);
  if (state.apt && !row.room) return;
  setpointData.value = { ...setpointData.peek(), live: [...setpointData.peek().live, row] };
}

/** forgetSetpoints forgets what was read, an answer on its way with it. */
export function forgetSetpoints(): void {
  gen++;
  of = "";
  resync = false;
  waiting = false;
  setpointData.value = { pages: NONE, live: [], loading: false, loaded: false, error: "" };
}

/** leaveSetpoints ends the view: the log is the plain one again, with its own choices. */
export function leaveSetpoints(): void {
  logState.setpoints = null;
  forgetSetpoints();
}

/** setpointsCubeChanged ends the view where another Cube was chosen, and says so: its room or device is the one before's. An apartment's view stays. */
export function setpointsCubeChanged(): boolean {
  if (!logState.setpoints || !of || of === viewKey()) return false;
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
