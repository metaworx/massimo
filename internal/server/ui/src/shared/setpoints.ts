// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/setpoints.ts
 *
 * The setpoint changes of the log as entries (AP SetpointHistory v1.3,
 * Block 6; Block 7's list reads them too): the log's rows that say who or
 * what changed a setpoint (set_by), folded into entries, an entry's words,
 * and the paging until there are enough complete ones. Nothing here keeps
 * state or draws.
 */

import { fmtSetpoint } from "./setpoint";

/** FOLD_WINDOW_MS is how far before an entry's newest row another may lie and still be of the entry. */
export const FOLD_WINDOW_MS = 5 * 60 * 1000;

/** SetpointEvent is a line of the log, or of the stream, as far as a setpoint's row reads it (the log's LogEvent is one). */
export interface SetpointEvent {
  id?: number;
  time?: string;
  kind?: string;
  device?: string;
  serial?: string;
  set_by?: string;
  state?: Record<string, any>;
  changes?: Record<string, any>;
  summary?: Record<string, any>;
  by?: { name: string; display_name?: string };
  real_user?: { display?: string };
  /** The uid of the apartment's room the line was read for (log/setpointsStore.ts); the server sends none. */
  apt_room?: string;
}

/** SetpointRow is a row of the log that changed a setpoint, a mode or a holiday's end. */
export interface SetpointRow {
  /** The event's id in the server's log, 0 for a live line of the stream. */
  id: number;
  /** The time as the server sent it, and in milliseconds. */
  at: string;
  time: number;
  /** The device: its radio address, its S/N, its name and type as the row's state kept them. */
  rf: string;
  serial: string;
  name: string;
  type: string;
  setBy: string;
  /** Who asked, as the page shows a user; "" where the row names nobody. */
  who: string;
  /** A proxy client's address. */
  remote: string;
  via: string;
  /** A linked change's other device, by its radio address. */
  partner: string;
  /** The setpoint after the row, null where not known. */
  setpoint: number | null;
  /** Whether the row changed the setpoint, and the one before. */
  moved: boolean;
  from: number | null;
  /** The mode the row changed to, "" where it changed none. */
  mode: string;
  /** The holiday's end the row changed to, "" where it set none. */
  until: string;
  /** A live line's: the uid of the room its device was in as it came; an apartment's stored line's, the room it was read for. */
  room?: string;
}

/** SetpointEntry is one change as the views show it: the rows folded into it, oldest first. */
export interface SetpointEntry {
  /** The first row's time and device: the same while newer rows join. */
  key: string;
  /** The newest row's time, which the fold window is counted back from. */
  newest: number;
  rows: SetpointRow[];
  /** The first row: the change's time and the device seen first. */
  first: SetpointRow;
  from: number | null;
  to: number | null;
  moved: boolean;
  mode: string;
  until: string;
  /** How it was asked, where every row says the same; "" otherwise. */
  via: string;
}

const num = (v: unknown): number | null => (typeof v === "number" ? v : null);

/** setpointRow is the row of an event, null for one that says no source (set_by). */
export function setpointRow(ev: SetpointEvent): SetpointRow | null {
  if (ev.kind !== "state" || !ev.set_by || !ev.device) return null;
  const st = ev.state || {};
  const now = st.state || {};
  const ch = ev.changes || {};
  return {
    id: ev.id || 0,
    at: ev.time || "",
    time: ev.time ? Date.parse(ev.time) : Date.now(),
    rf: ev.device,
    serial: ev.serial || st.serial || "",
    name: st.name || "",
    type: st.type || "",
    setBy: ev.set_by,
    who: ev.real_user?.display || ev.by?.display_name || ev.by?.name || "",
    remote: ev.summary?.remote || "",
    via: ev.summary?.via || "",
    partner: ev.summary?.partner || "",
    setpoint: num(ch.setpoint ? ch.setpoint.to : now.setpoint),
    moved: !!ch.setpoint,
    from: num(ch.setpoint?.from),
    mode: ch.mode?.to || "",
    until: ch.until?.to || "",
    room: ev.apt_room,
  };
}

/** rowKey names a row by what a live line and the stored one share. */
export function rowKey(r: SetpointRow): string {
  return r.at + " " + r.rf;
}

/** Group is an entry while it is folded: its rows, the newest first, and their places in the order read; what they changed. */
interface Group {
  rows: SetpointRow[];
  /** The newest row's place, and each device's newest here. */
  place: number;
  devices: Map<string, number>;
  mode: string;
  until: string;
  modes: Set<string>;
  untils: Set<string>;
  /** Whether it holds a row of a boost alone, and one whose setpoint moved without a boost. */
  boost: boolean;
  set: boolean;
}

/** boostAlone reports whether r is a boost that asked for no setpoint. */
const boostAlone = (r: SetpointRow) => r.mode === "boost" && !r.moved;

/**
 * foldSetpoints makes the entries of rows (in any order), the entry with
 * the newest row first. A row joins the last entry of its room (roomOf),
 * source, asker and new setpoint where that entry's newest row is at most
 * the window after it; unless it, or a device of the entry, changed to
 * another setpoint in between; unless it changes the mode or a holiday's
 * end a second time for its device, or to another one than the entry's. A
 * boost that moved no setpoint is never one with a setpoint that was moved.
 * Only newer rows decide, so that older rows read later never regroup them.
 */
export function foldSetpoints(rows: SetpointRow[], roomOf: (r: SetpointRow) => string, windowMs = FOLD_WINDOW_MS): SetpointEntry[] {
  const newestFirst = [...rows].sort((a, b) => a.time - b.time || a.id - b.id).reverse();
  const groups: Group[] = [];
  const open = new Map<string, Group>();
  /** Each device's rows read so far that moved its setpoint, all newer than the one in hand: their places and setpoints. */
  const read = new Map<string, { place: number; setpoint: number | null }[]>();
  /** Whether the device left the setpoint after (read after) the place since. */
  const left = (rf: string, since: number, setpoint: number | null) => {
    const seen = read.get(rf);
    for (let i = (seen?.length || 0) - 1; seen && i >= 0 && seen[i].place > since; i--) {
      if (setpoint !== null && seen[i].setpoint !== null && seen[i].setpoint !== setpoint) return true;
    }
    return false;
  };
  const joins = (g: Group, r: SetpointRow) =>
    g.rows[0].time - r.time <= windowMs &&
    !(r.mode && (g.modes.has(r.rf) || (g.mode && g.mode !== r.mode))) &&
    !(r.until && (g.untils.has(r.rf) || (g.until && g.until !== r.until))) &&
    !(boostAlone(r) ? g.set : g.boost && r.moved && r.mode !== "boost") &&
    !left(r.rf, g.devices.get(r.rf) ?? g.place, r.setpoint) &&
    ![...g.devices].some(([rf, place]) => left(rf, place, r.setpoint));
  newestFirst.forEach((r, place) => {
    const key = JSON.stringify([roomOf(r), r.setBy, r.who, r.remote, r.setpoint]);
    let g = open.get(key);
    if (!g || !joins(g, r)) {
      g = { rows: [], place, devices: new Map(), mode: "", until: "", modes: new Set(), untils: new Set(), boost: false, set: false };
      groups.push(g);
      open.set(key, g);
    }
    g.rows.push(r);
    if (!g.devices.has(r.rf)) g.devices.set(r.rf, place);
    if (r.mode) {
      g.mode = r.mode;
      g.modes.add(r.rf);
    }
    if (r.until) {
      g.until = r.until;
      g.untils.add(r.rf);
    }
    g.boost ||= boostAlone(r);
    g.set ||= r.moved && r.mode !== "boost";
    if (!r.moved) return; // a row of a mode alone says nothing of leaving a setpoint
    const seen = read.get(r.rf);
    if (seen) seen.push({ place, setpoint: r.setpoint });
    else read.set(r.rf, [{ place, setpoint: r.setpoint }]);
  });
  return groups.map((g) => {
    const oldestFirst = [...g.rows].reverse();
    const first = oldestFirst[0];
    const moved = oldestFirst.find((r) => r.moved);
    return {
      key: rowKey(first),
      newest: g.rows[0].time,
      rows: oldestFirst,
      first,
      from: moved ? moved.from : null,
      to: g.rows[0].setpoint,
      moved: !!moved,
      mode: g.mode,
      until: g.until,
      via: oldestFirst.every((r) => r.via === first.via) ? first.via : "",
    };
  });
}

/**
 * completeEntries are the entries no row still unread can join: every one
 * once the log ended, else those newer by more than the window than the
 * oldest row read.
 */
export function completeEntries(entries: SetpointEntry[], oldestRead: number | undefined, ended: boolean, windowMs = FOLD_WINDOW_MS): SetpointEntry[] {
  return ended ? entries : entries.filter((e) => oldestRead !== undefined && oldestRead < e.newest - windowMs);
}

/** SetpointPages is what was read of the log: the rows, the id the next older page ends before, and whether the log ended. */
export interface SetpointPages {
  rows: SetpointRow[];
  before: number | undefined;
  ended: boolean;
}

/**
 * readSetpoints reads pages older than held, one at least, until enough
 * says so or the log ends: get answers the page before an id (the newest
 * without one), oldest first, and a page shorter than size is the last, or
 * ended says it for a get whose pages are of no one size.
 * null where stale says, between two pages, that nobody waits any more.
 */
export async function readSetpoints(held: SetpointPages, get: (before: number | undefined) => Promise<SetpointEvent[]>, size: number,
  enough: (p: SetpointPages) => boolean, stale: () => boolean, ended?: () => boolean): Promise<SetpointPages | null> {
  let p = held;
  do {
    const evs = await get(p.before);
    if (stale()) return null;
    const rows = evs.map(setpointRow).filter((r): r is SetpointRow => !!r);
    p = { rows: rows.concat(p.rows), before: evs[0]?.id || p.before, ended: ended ? ended() : evs.length < size || !evs[0]?.id };
  } while (!p.ended && !enough(p));
  return p;
}

/** setpointText is what an entry changed: "19.0 → 21.0 °C", or the setpoint alone where the entry moved none or the one before is not known. */
export function setpointText(e: SetpointEntry): string {
  if (e.moved && e.from !== null) return fmtSetpoint(e.from, "") + " → " + fmtSetpoint(e.to);
  return fmtSetpoint(e.to);
}

/** setpointUntil is the holiday's end an entry set, "holiday until 03.01., 18:00"; "" where it set none. */
export function setpointUntil(e: SetpointEntry): string {
  return e.until ? t("setpoints.holidayUntil", { until: fmtUntil(e.until) }) : "";
}

/**
 * setpointSource is who or what made an entry, device the device seen
 * first as it is to be named (for "At the device"), partner a linked
 * change's other device as it is to be named, "" where not known; a
 * request that names nobody reads "By Massimo".
 */
export function setpointSource(e: SetpointEntry, device: string, partner = ""): string {
  const r = e.first;
  let text: string;
  if (r.setBy === "user") text = r.who || t("setpoints.byMassimo");
  else if (r.setBy === "proxy") text = r.remote ? t("setpoints.proxy", { remote: r.remote }) : t("setpoints.proxyUnknown");
  else if (r.setBy === "device") text = t("setpoints.by.device", { device });
  else if (r.setBy === "linked") text = partner ? t("setpoints.by.linked", { device: partner }) : t("setpoints.by.linkedUnknown");
  else {
    const key = "setpoints.by." + r.setBy;
    text = t(key) === key ? r.setBy : t(key);
  }
  if (!e.via) return text;
  const key = "setpoints.via." + e.via;
  return t("setpoints.via", { source: text, via: t(key) === key ? e.via : t(key) });
}
