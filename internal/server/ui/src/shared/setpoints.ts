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
  /** The setpoint after the row, null where not known. */
  setpoint: number | null;
  /** Whether the row changed the setpoint, and the one before. */
  moved: boolean;
  from: number | null;
  /** The mode the row changed to, "" where it changed none. */
  mode: string;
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
    setpoint: num(ch.setpoint ? ch.setpoint.to : now.setpoint),
    moved: !!ch.setpoint,
    from: num(ch.setpoint?.from),
    mode: ch.mode?.to || "",
  };
}

/** rowKey names a row by what a live line and the stored one share. */
export function rowKey(r: SetpointRow): string {
  return r.at + " " + r.rf;
}

/**
 * foldSetpoints makes the entries of rows (in any order), the entry with
 * the newest row first. A row joins an entry of its room (roomOf), source,
 * asker and new setpoint whose newest row is at most the window after it,
 * unless its device changed to something else in between. Counting back
 * from the newest row, older rows read later never regroup newer ones.
 */
export function foldSetpoints(rows: SetpointRow[], roomOf: (r: SetpointRow) => string, windowMs = FOLD_WINDOW_MS): SetpointEntry[] {
  const newestFirst = [...rows].sort((a, b) => a.time - b.time || a.id - b.id).reverse();
  const groups: SetpointRow[][] = [];
  const open = new Map<string, SetpointRow[]>();
  /** Each device's row read last, the next newer one: its entry and time. */
  const ofDevice = new Map<string, { g: SetpointRow[]; time: number }>();
  for (const r of newestFirst) {
    const key = JSON.stringify([roomOf(r), r.setBy, r.who, r.remote, r.setpoint]);
    let g = open.get(key);
    const later = ofDevice.get(r.rf);
    if (!g || g[0].time - r.time > windowMs || (later && later.g !== g && later.time <= g[0].time)) {
      g = [];
      groups.push(g);
      open.set(key, g);
    }
    g.push(r);
    ofDevice.set(r.rf, { g, time: r.time });
  }
  return groups.map((g) => {
    const oldestFirst = [...g].reverse();
    const first = oldestFirst[0];
    const moved = oldestFirst.find((r) => r.moved);
    return {
      key: rowKey(first),
      newest: g[0].time,
      rows: oldestFirst,
      first,
      from: moved ? moved.from : null,
      to: g[0].setpoint,
      moved: !!moved,
      mode: g.find((r) => r.mode)?.mode || "",
      via: g.every((r) => r.via === first.via) ? first.via : "",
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
 * without one), oldest first, and a page shorter than size is the last.
 * null where stale says, between two pages, that nobody waits any more.
 */
export async function readSetpoints(held: SetpointPages, get: (before: number | undefined) => Promise<SetpointEvent[]>, size: number,
  enough: (p: SetpointPages) => boolean, stale: () => boolean): Promise<SetpointPages | null> {
  let p = held;
  do {
    const evs = await get(p.before);
    if (stale()) return null;
    const rows = evs.map(setpointRow).filter((r): r is SetpointRow => !!r);
    p = { rows: rows.concat(p.rows), before: evs[0]?.id || p.before, ended: evs.length < size || !evs[0]?.id };
  } while (!p.ended && !enough(p));
  return p;
}

/** setpointText is what an entry changed: "19.0 → 21.0 °C", or the setpoint alone where the entry moved none or the one before is not known. */
export function setpointText(e: SetpointEntry): string {
  if (e.moved && e.from !== null) return fmtSetpoint(e.from, "") + " → " + fmtSetpoint(e.to);
  return fmtSetpoint(e.to);
}

/**
 * setpointSource is who or what made an entry, device the device seen
 * first as it is to be named (for "At the device"); a request that names
 * nobody reads "By Massimo".
 */
export function setpointSource(e: SetpointEntry, device: string): string {
  const r = e.first;
  let text: string;
  if (r.setBy === "user") text = r.who || t("setpoints.byMassimo");
  else if (r.setBy === "proxy") text = r.remote ? t("setpoints.proxy", { remote: r.remote }) : t("setpoints.proxyUnknown");
  else if (r.setBy === "device") text = t("setpoints.by.device", { device });
  else {
    const key = "setpoints.by." + r.setBy;
    text = t(key) === key ? r.setBy : t(key);
  }
  if (!e.via) return text;
  const key = "setpoints.via." + e.via;
  return t("setpoints.via", { source: text, via: t(key) === key ? e.via : t(key) });
}
