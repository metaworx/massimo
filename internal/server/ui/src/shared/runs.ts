// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/runs.ts
 *
 * Each Cube's run (GET …/config/run) and the dialog shown for it (AP
 * HouseSettings, Block 5). Every Cube of the page is read once it is known,
 * and again at the stream's config_run and config_run_room events, of any
 * Cube, at a resync, and, where an event cannot come (the stream is closed,
 * or the page follows one Cube, cubes_loaded "one"), every 10 s while its
 * run goes. A run that ends while it is not shown says its failure on the
 * page's message line, naming the Cube. A sign-out forgets all of it, and so
 * does a user's limit to apartments, who reads no Cube (AP Apartments
 * D73-A); an answer that comes after either changes nothing.
 */

import { effect, signal } from "@preact/signals";
import type { ConfigPlan, ConfigRun, RunState } from "../api";
import { burstReader } from "./burst";
import { liveMap } from "./live";
import { can, cubelessOf, stillCube } from "./me";
import { cubePath } from "./path";
import { session } from "./session";
import type { RunRequest } from "./runcost";

/** How often a run whose events cannot come is read again. */
const POLL_MS = 10000;

/** A Cube's run as last read, null where it has none; aborting is the run an abort was taken for, which ends by itself. */
export const runs = liveMap(() => ({ run: null as ConfigRun | null, aborting: "" }));

/** The dialog shown: the review of what is to be sent, or the progress of the runs of serials and of any other that goes. */
export type View =
  | { kind: "review"; items: ReviewItem[]; fromSelection?: boolean; sent?: (serial: string) => void; back?: () => void }
  | { kind: "progress"; serials: string[]; back?: () => void };

/** What a review asks to be sent to one Cube. */
export interface ReviewItem {
  serial: string;
  request: RunRequest;
  /** The settings chosen for a device itself, as "<radio address> <field>", which it does not lose by surprise. */
  chosen?: Set<string>;
}

export const view = signal<View | null>(null);

/** Whether the page follows one Cube at a time: GET /healthz's cubes_loaded "one" (AP HomePage, Block 6c). */
export const oneCube = signal(false);

/** The Cubes read this session. */
const known = new Set<string>();

/** Per Cube, the number of the last read asked for and of the last answer taken, so that an older answer never draws over a newer. */
const reads = new Map<string, { asked: number; taken: number }>();

const ends: ((serial: string, run: ConfigRun) => void)[] = [];

/** onRunEnd calls fn once for each run this page saw going and then over. */
export function onRunEnd(fn: (serial: string, run: ConfigRun) => void): void {
  ends.push(fn);
}

/** isLive says whether a run is running or waiting. */
export function isLive(run: ConfigRun | null): boolean {
  return run?.state === "running" || run?.state === "waiting";
}

/** runOf is the Cube's run, going or over, null where it has none or it was not read. */
export function runOf(serial: string): ConfigRun | null {
  return runs.of(serial).run;
}

/** lockOf is the run that locks the Cube's settings, null where none goes. */
export function lockOf(serial: string): ConfigRun | null {
  const run = runOf(serial);
  return isLive(run) ? run : null;
}

/** liveSerials are the Cubes of the page whose run goes. */
export function liveSerials(): string[] {
  return state.cubes.map((c) => c.serial).filter((s) => isLive(runOf(s)));
}

/** The room states that count as a failure to be said. */
const FAILED = new Set<RunState>(["failed", "partial", "unknown", "skipped"]);

/** troubles is how many rooms of a run failed or, in one interrupted, were not sent. */
function troubles(run: ConfigRun): number {
  return (run.rooms || []).filter((r) => FAILED.has(r.state) || (run.state === "interrupted" && r.state === "unsent")).length;
}

/** ended follows a run's end: the listeners, and its failure said where its progress is not shown. */
function ended(serial: string, run: ConfigRun): void {
  for (const fn of ends) fn(serial, run);
  if (run.kind === "restore") return; // the restore says its end itself (backups/)
  const v = view.peek();
  if (v?.kind === "progress" && v.serials.includes(serial)) return;
  const n = troubles(run);
  if (run.state !== "interrupted" && !n) return;
  const key = run.state === "interrupted" ? "house.ended.interrupted" : "house.ended.failed";
  sayElsewhere(t(key, { cube: cubeName(serial), n }), false);
}

/** take keeps the server's answer on a Cube's run. */
function take(serial: string, answer: ConfigRun): void {
  const entry = runs.of(serial);
  const old = entry.run;
  const next = answer.state === "none" ? null : answer;
  entry.run = next;
  if (next && isLive(next)) sentPolls.delete(next.id || ""); // a retry goes on under the run's id, its reads anew
  if (next && isLive(old) && !isLive(next)) ended(serial, next);
  if (!isLive(next)) entry.aborting = "";
  arm();
}

function readsOf(serial: string) {
  let r = reads.get(serial);
  if (!r) reads.set(serial, r = { asked: 0, taken: 0 });
  return r;
}

/** read reads a Cube's run; a read that fails leaves what was shown. */
export async function read(serial: string): Promise<void> {
  if (!serial || !can("read") || cubelessOf()) return;
  known.add(serial);
  const n = session();
  const seq = ++readsOf(serial).asked;
  let r: ConfigRun;
  try {
    r = await api<ConfigRun>("GET", cubePath(serial) + "/config/run");
  } catch {
    return; // the page's own reads say what fails
  }
  if (!stillCube(n) || seq < readsOf(serial).taken) return;
  readsOf(serial).taken = seq;
  take(serial, r);
}

/** The reader of the events' reads: one at a time, and one more for what was asked meanwhile. */
const asked = burstReader((serials) => Promise.all([...serials].map(read)), () => true);

/** runEvent reads the run of an event's Cube again, the chosen one's where the event names none. */
export function runEvent(ev: { cube_serial?: string }): void {
  const serial = ev.cube_serial || state.serial;
  if (serial) asked(serial);
}

/** resynced reads again what a lost stream may have changed: one Cube's run, or every one read. */
export function resynced(serial?: string): void {
  if (serial) asked(serial);
  else for (const s of known) asked(s);
}

/** loaded takes GET /healthz's cubes_loaded, at each look. */
export function loaded(cubesLoaded: unknown): void {
  oneCube.value = cubesLoaded === "one";
  arm();
}

let timer: number | undefined;

/** How often a run over with rooms still sent is read again, at most. */
const SENT_POLLS = 30;

/** Per run id, the reads made since it ended with rooms still sent. */
const sentPolls = new Map<string, number>();

/** settling says whether a run that is over still has a room sent whose confirmation is worth reading for. */
function settling(run: ConfigRun | null): boolean {
  return !!run && !isLive(run) && !!run.rooms?.some((r) => r.state === "sent") && (sentPolls.get(run.id || "") || 0) < SENT_POLLS;
}

/** missed are the Cubes whose run goes, or has rooms still sent, and whose events may not come. */
function missed(): string[] {
  return state.cubes.map((c) => c.serial).filter((s) => {
    const run = runOf(s);
    return (isLive(run) || settling(run)) && (!state.eventsOpen || (oneCube.peek() && s !== state.serial));
  });
}

/** arm sets the next read of the runs whose events cannot come, where there is one and none waits already. */
export function arm(): void {
  if (timer !== undefined || !missed().length) return;
  timer = window.setTimeout(async () => {
    timer = undefined;
    const due = missed();
    for (const s of due) {
      const run = runOf(s);
      if (run && settling(run)) sentPolls.set(run.id || "", (sentPolls.get(run.id || "") || 0) + 1);
    }
    await Promise.all(due.map(read));
    arm();
  }, POLL_MS);
}

/**
 * show opens the progress of the runs of serials, and of every run that
 * goes; back puts the focus, once it is closed, where what opened it
 * cannot take it back by itself.
 */
export function show(serials: string[], back?: () => void): void {
  view.value = { kind: "progress", serials: [...new Set([...serials, ...liveSerials()])], back };
}

/** closeView closes the dialog shown, as the user closes it. */
export function closeView(): void {
  const back = view.peek()?.back;
  const kind = view.peek()?.kind;
  view.value = null;
  // after the dialog is closed; a review closed goes back to its button by the browser
  if (back && kind === "progress") window.setTimeout(back);
}

/** review opens the review of items. */
export function review(v: Omit<Extract<View, { kind: "review" }>, "kind">): void {
  view.value = { kind: "review", ...v };
}

/** waiting is what a run is known to be before its first read, from the plan it was started by. */
function starting(id: string, plan: ConfigPlan, kind: ConfigRun["kind"]): ConfigRun {
  return {
    id,
    kind,
    state: "running",
    ceiling_pct: plan.ceiling_pct,
    rooms: plan.rooms.map((r) => ({
      room_id: r.room_id,
      state: "waiting",
      devices: r.devices.map((d) => ({
        rf_address: d.rf_address,
        state: "waiting",
        changes: d.changes.map((c) => ({ ...c, state: "waiting" })),
      })),
    })),
  };
}

/**
 * send starts the run of request as planned (POST …/config/run?plan=…)
 * and resolves to its id, "" for an answer after a sign-out; a refusal is
 * thrown.
 */
export async function send(serial: string, request: RunRequest, plan: ConfigPlan): Promise<string> {
  const n = session();
  const seq = ++readsOf(serial).asked;
  const res = await api<{ id: string }>("POST", cubePath(serial) + "/config/run?plan=" + encodeURIComponent(plan.plan), request);
  if (!stillCube(n)) return "";
  const r = readsOf(serial);
  const old = runs.of(serial).run;
  // a read asked after the start and answered before it knows the run better than the plan does
  if (seq < r.taken && old?.id === res.id) {
    void read(serial); // that read may have been answered before the server started a retry, which keeps the id
    return res.id;
  }
  r.taken = ++r.asked; // over any read still on its way
  const kind = "action" in request ? (request.action === "undo" ? "undo" : old?.kind) : "send";
  // a retry goes on with the run held: its rooms stay
  take(serial, "action" in request && request.action === "retry" && old ? { ...old, state: "running", why: undefined } : starting(res.id, plan, kind));
  void read(serial);
  return res.id;
}

/** abort aborts the Cube's run; a refusal is thrown, and the run read again. */
export async function abort(serial: string): Promise<void> {
  const n = session();
  // ordered with the reads: this answer is dropped where one asked later has come, and one asked earlier after it
  const seq = ++readsOf(serial).asked;
  try {
    const r = await api<ConfigRun>("DELETE", cubePath(serial) + "/config/run");
    if (!stillCube(n)) return;
    runs.of(serial).aborting = r.id || "";
    if (seq >= readsOf(serial).taken) {
      readsOf(serial).taken = seq;
      take(serial, r); // it may still say running: the room being sent finishes
    }
    await read(serial);
  } catch (e) {
    if (stillCube(n)) await read(serial);
    throw e;
  }
}

/**
 * forgetRuns forgets every run read and closes the dialog. The reads'
 * numbers go on: within one session, for a user limited to apartments and
 * free again, an answer from before would else count as the newest.
 */
export function forgetRuns(): void {
  known.clear();
  sentPolls.clear();
  runs.clear();
  view.value = null;
  if (timer !== undefined) window.clearTimeout(timer);
  timer = undefined;
}

// every Cube of the page is read once, as soon as who is in may read it; index.ts imports this after the data are signals
effect(() => {
  const serials = state.cubes.map((c) => c.serial).filter(Boolean);
  if (!can("read") || cubelessOf()) return;
  for (const s of serials) if (!known.has(s)) void read(s);
});
