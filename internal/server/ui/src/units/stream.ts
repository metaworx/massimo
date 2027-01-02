// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/units/stream.ts
 *
 * The heating units' data and their stream (AP HeatSource v1.3, Block 6):
 * app.js' syncUnits says whether who is in may see units (sync). Where it may
 * and GET /api/v1/units lists one, the stream GET /api/v1/units/events is
 * opened with a ticket and keeps shared/units.ts current; a server without a
 * unit is asked again at each sync, which the poll brings. sync is single
 * flight, since several hooks of app.js fire in one load. The stream closes
 * with the page's (close), which keeps the units; a sync that says no, and a
 * sign-out, forget them. A unit whose source is gone is "not connected" only
 * after NOT_CONNECTED_MS (D44-A), counted from when the page first saw it so,
 * across reconnects and changes of language.
 */

import { effect, signal, untracked } from "@preact/signals";
import type { Unit } from "../api";
import { lang } from "../shared/lang";
import { session, stillSession } from "../shared/session";
import { units } from "../shared/units";
import { forgetCommands, settleHolds } from "./commands";
import { closeNames, forgetNames } from "./Names";

/** How long a unit reads as not connected before the page says so: the server refuses commands only after that long (docs/api-v1.md, "Units"). */
export const NOT_CONNECTED_MS = 15000;

const RETRY_MS = 2000;
const RETRY_MAX_MS = 60000;

/** The ids of the units not connected for NOT_CONNECTED_MS. */
export const disconnected = signal<ReadonlySet<string>>(new Set());

/** The timers of the units whose source is gone, by id, outside the units, which each event replaces. */
const downSince = new Map<string, ReturnType<typeof setTimeout>>();

let allowed = false;
/** Counts the connections: an answer or an event of an earlier one is dropped. */
let gen = 0;
let source: EventSource | null = null;
let opening = false;
let timer: ReturnType<typeof setTimeout> | null = null;
let retry = RETRY_MS;
/** The last event id read, which the next stream sends as last_event_id; "" for none. */
let lastId = "";
/** Whether who is in has been read again for a refusal since a stream last opened. */
let reread = false;
/** The events that came while the list is read again, applied after it; null while none is read. */
let waiting: (() => void)[] | null = null;

/** watch follows a unit's connection: the 15 s begin where it is first seen gone, and a connected one forgets them. */
function watch(u: Unit): void {
  if (u.connected) {
    forgetDown(u.id);
    return;
  }
  if (downSince.has(u.id)) return;
  downSince.set(u.id, setTimeout(() => {
    disconnected.value = new Set(disconnected.value).add(u.id);
  }, NOT_CONNECTED_MS));
}

function forgetDown(id: string): void {
  const t = downSince.get(id);
  if (t !== undefined) clearTimeout(t);
  downSince.delete(id);
  if (disconnected.value.has(id)) {
    const next = new Set(disconnected.value);
    next.delete(id);
    disconnected.value = next;
  }
}

/** replace takes the whole list. */
function replace(list: Unit[]): void {
  const held = new Set(list.map((u) => u.id));
  for (const id of [...downSince.keys()]) if (!held.has(id)) forgetDown(id);
  for (const u of units.value) if (!held.has(u.id)) forgetCommands(u.id);
  forgetNames(held);
  for (const u of list) watch(u);
  units.value = list;
  settleHolds(list);
}

/** put replaces the unit of u's id, or appends it. */
function put(u: Unit): void {
  watch(u);
  const list = units.value;
  units.value = list.some((x) => x.id === u.id) ? list.map((x) => (x.id === u.id ? u : x)) : [...list, u];
  settleHolds(units.value);
}

function drop(id: string): void {
  forgetDown(id);
  forgetCommands(id);
  units.value = units.value.filter((u) => u.id !== id);
  forgetNames(new Set(units.value.map((u) => u.id)));
}

/** wait sets the next try by the backoff, which sync does not shorten. */
function wait(): void {
  if (timer) clearTimeout(timer);
  timer = setTimeout(() => {
    timer = null;
    if (allowed) void start();
  }, retry);
  retry = Math.min(retry * 2, RETRY_MAX_MS);
}

/** refused reads who is in again, once, where a read or a ticket is refused for want of a right. */
function refused(e: unknown): void {
  const status = (e as { status?: number } | null)?.status;
  if ((status === 403 || status === 404) && !reread) {
    reread = true;
    rereadScope().catch(() => {});
  }
}

/** start reads the list where none is held and opens the stream where there is a unit. */
async function start(): Promise<void> {
  const mine = ++gen;
  const n = session();
  const current = () => mine === gen && stillSession(n);
  opening = true;
  try {
    if (!units.value.length) {
      const list = await api<Unit[]>("GET", "api/v1/units");
      if (!current()) return;
      replace(list); // an empty one too: what a unit that went left behind goes
      if (!list.length) return;
    }
    const { ticket } = await api<{ ticket: string }>("POST", "api/v1/units/events/ticket");
    if (!current()) return;
    open(ticket, mine, n);
  } catch (e) {
    if (!current()) return;
    wait(); // before the reread, which syncs
    refused(e);
  } finally {
    if (mine === gen) opening = false;
  }
}

function open(ticket: string, mine: number, n: number): void {
  const current = () => mine === gen && stillSession(n);
  const resumed = lastId !== "";
  const es = new EventSource("api/v1/units/events?lang=" + encodeURIComponent(i18n.lang) + "&ticket=" + encodeURIComponent(ticket) +
    (resumed ? "&last_event_id=" + encodeURIComponent(lastId) : ""));
  source = es;
  waiting = null;
  const on = (kind: string, fn: (data: any) => void) => es.addEventListener(kind, (ev) => {
    if (!current()) return;
    const m = ev as MessageEvent<string>;
    // a resync names no event to resume after; another event keeps the last id where it carries none
    if (kind === "resync") lastId = "";
    else if (m.lastEventId) lastId = m.lastEventId;
    const apply = () => fn(m.data ? JSON.parse(m.data) : null);
    if (kind === "resync") void again(current);
    else if (waiting) waiting.push(apply);
    else apply();
  });
  on("unit", put);
  on("unit_state", put);
  on("unit_gone", (d) => drop(d.id));
  on("resync", () => {});
  es.onopen = () => {
    if (!current()) return;
    retry = RETRY_MS;
    reread = false;
    // a stream opened without an id sends no unit_gone for a unit that went since the list was read
    if (!resumed) void again(current);
  };
  es.onerror = () => {
    if (!current()) return;
    es.close();
    source = null;
    waiting = null;
    wait();
  };
}

/** again reads the list anew, with the events that come meanwhile applied after it. */
async function again(current: () => boolean): Promise<void> {
  const held: (() => void)[] = (waiting = []);
  try {
    const list = await api<Unit[]>("GET", "api/v1/units");
    if (!current() || waiting !== held) return;
    replace(list);
  } catch (e) {
    if (!current() || waiting !== held) return;
    // opened anew after the backoff, and read then: a unit that went meanwhile would stay
    close();
    lastId = "";
    wait();
    refused(e);
    return;
  }
  waiting = null;
  for (const apply of held) apply();
}

/** close closes the stream and drops a connect under way; the units stay. */
export function close(): void {
  gen++;
  opening = false;
  waiting = null;
  if (timer) clearTimeout(timer);
  timer = null;
  if (source) source.close();
  source = null;
}

/** forget closes the stream and forgets the units. */
export function forget(): void {
  close();
  allowed = false;
  lastId = "";
  retry = RETRY_MS;
  reread = false;
  for (const id of [...downSince.keys()]) forgetDown(id);
  forgetCommands();
  closeNames();
  if (units.value.length) units.value = [];
}

/** sync opens the stream where who is in may see units, and forgets them where not. */
export function sync(ok: boolean): void {
  if (!ok) {
    forget();
    return;
  }
  allowed = true;
  if (source || opening || timer) return;
  void start();
}

// A change of language opens the stream anew: its units are named in the
// language asked for, and no id of the old one's is resumed.
let spoken = "";
effect(() => {
  const now = lang.value;
  untracked(() => {
    const changed = spoken !== "" && spoken !== now;
    spoken = now;
    if (!changed || !(source || opening || timer)) return;
    close();
    lastId = "";
    if (allowed) void start();
  });
});
