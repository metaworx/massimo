// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/backups/store.ts
 *
 * What a Cube's box of its backups is drawn from, read and sent, line
 * for line as backup.js did: kept by the Cube's serial, so that its
 * boxes on Cube settings and in Maintenance's Cube backups show the same. A Cube's
 * backups the server keeps (GET …/backups), whether it keeps them at all
 * (a 503 says it does not), when its configuration changed against the
 * newest one and when the automatic one follows, the comparisons asked
 * for, the restore shown and the one sent; a backup taken by hand (POST
 * …/backups), deleted (DELETE …/backups/{id}), a download of the Cube as
 * it is now or of a stored backup, a restore's plan (POST
 * …/restore/plan) and its steps sent (POST …/restore), and the Cube's
 * restore as the server keeps it (GET …/restore), read with the list and
 * again at the stream's events, so that another user and a reload see it,
 * with its abort and retry. Each box has its own message line and its format. An
 * answer after a sign-out is dropped (shared/session.ts). The Cubes the
 * server keeps backups of and does not serve (unserved) are its list of
 * them (GET /api/v1/backups/unserved, AP BackupWatch v1.0, D4-B and
 * D6-A), read when Maintenance is shown and after a delete, also
 * those discovery does not hear.
 */

import type { BackupList, Device, RestorePlan, RestoreState, RestoreStep, StoredBackup, UnservedCube } from "../api";
import type { Outcome } from "../shared/action";
import { sharedReader } from "../shared/burst";
import { live, liveMap } from "../shared/live";
import { cubePath } from "../shared/path";
import { saveResponse } from "../shared/save";
import { session, stillSession } from "../shared/session";
import { fmtWhen } from "../shared/time";
import { can, cubelessOf, me, stillCube } from "../shared/me";

/** A restore shown: its title, the stored backup or the file's body and type, and its plan. */
export interface Plan {
  title: string;
  backup?: number;
  body?: string;
  type?: string;
  plan: RestorePlan;
}

/**
 * Per serial, what the Cube has: its list, whether the server keeps its
 * backups (history) and whether the list was loaded, when its
 * configuration changed and when the automatic backup follows, the
 * comparisons by backup id, the restore planned (plan) and the Cube's
 * restore as the server last answered it.
 */
export const cubeData = liveMap(() => ({
  list: [] as StoredBackup[],
  history: true,
  loaded: false,
  changed: null as string | null,
  due: null as string | null,
  diff: {} as Record<number, { steps?: { what?: string }[] }>,
  plan: null as Plan | null,
  /** The restore going or over, null where there is none or it was not read. */
  restore: null as RestoreState | null,
  /** A send, a retry or an abort is under way. */
  sending: false,
  /** Its progress view open; null until the user opens or closes it, or it is seen running (then open). */
  open: null as boolean | null,
  /** The Cube's devices, read to name those a restore left in no room or not in their planned room. */
  devices: null as Device[] | null,
  /** The place whose box asked for the plan shown, which brings it into view once (PlanBox); "" once it has. */
  asked: "",
  /** The place whose progress view takes the focus once drawn, after a send or a retry. */
  focus: "",
}));

/**
 * Per place ("cube" or "sys") and serial, a box's message line, the one by
 * its restore (a refused Send, Retry or Abort, which the list's length must
 * not put out of sight) and the format of its downloads.
 */
export const boxUI = liveMap(() => ({ said: null as Outcome | null, restoreSaid: null as Outcome | null, format: "yaml" }));

/** Per serial, its fold in Cube backups open; a single Cube's is open at first. */
export const foldUI = liveMap(() => ({ open: null as boolean | null }));

/** The serials whose data the region holds, for the stream's events and a sign-out. */
const known = new Set<string>();

/** Per serial, the number of the last read of its restore asked for and of the last answer taken, so that an older answer never draws over a newer. */
const reads = new Map<string, { asked: number; taken: number }>();

function readsOf(serial: string) {
  let r = reads.get(serial);
  if (!r) reads.set(serial, r = { asked: 0, taken: 0 });
  return r;
}

/** The step states of a step that went to the Cube. */
const DONE = new Set(["sent", "confirmed", "unconfirmed"]);

/** stepDone says whether a step went to the Cube. */
export function stepDone(s: RestoreStep): boolean {
  return DONE.has(s.state || "");
}

/** stillGoing says whether a restore is running, or its last step is still being sent after an abort. */
export function stillGoing(r: RestoreState | null): boolean {
  return r?.state === "running" || !!r?.steps?.some((s) => s.state === "sending");
}

/** of is a Cube's data, by its serial. */
export function of(serial: string) {
  known.add(serial);
  return cubeData.of(serial);
}

/** boxOf is a box's state, by its place and its Cube's serial. */
export function boxOf(place: string, serial: string) {
  return boxUI.of(place + ":" + serial);
}

/** say shows text in a box's message line, ok green, else red; no text hides it; nothing where n, the session it was asked in, has ended. */
export function say(place: string, serial: string, text: string, ok?: boolean, n = session()): void {
  if (stillSession(n)) boxOf(place, serial).said = text ? { text, ok: !!ok } : null;
}

/** sayRestore shows a refusal in the line by the box's restore, no text hiding it; nothing where n, the session it was asked in, has ended. */
function sayRestore(place: string, serial: string, text: string, n = session()): void {
  if (stillSession(n)) boxOf(place, serial).restoreSaid = text ? { text, ok: false } : null;
}

/** The Cubes the server keeps backups of and does not serve, as GET /api/v1/backups/unserved last listed them, by serial. */
export const unservedList = live({ cubes: [] as UnservedCube[] });

/**
 * unserved lists the Cubes the server keeps backups of and does not
 * serve, whose routes still list, give out, compare and delete them; a
 * Cube served since the list was read is left out, its fold being a
 * served Cube's.
 */
export function unserved(): UnservedCube[] {
  return unservedList.cubes.filter((c) => !state.cubes.some((s) => s.serial === c.serial));
}

/** loadUnserved reads the Cubes not served that keep backups; a read that fails leaves their folds as they were. */
export async function loadUnserved(): Promise<void> {
  // the list names Cubes by their serials: not before who is in is known, nor for a user the page reads no Cube route for
  if (!me.value || cubelessOf() || !can("backup")) return;
  const n = session();
  let r: UnservedCube[] | null;
  try {
    r = await api<UnservedCube[]>("GET", "api/v1/backups/unserved");
  } catch {
    return; // the folds as they were; each box says what its own reads meet
  }
  if (stillSession(n)) unservedList.cubes = r || [];
}

/** running says whether a restore of the Cube goes or is being sent: its Restore… and Restore from file… are off meanwhile, in both places. */
export function running(serial: string): boolean {
  const c = of(serial);
  return c.sending || c.restore?.state === "running";
}

/** loadBackups reads a Cube's list; a 503 says that the server keeps none of it (no row in its store). */
async function loadBackups(serial: string): Promise<void> {
  if (!serial || !can("backup")) return;
  const n = session();
  const b = of(serial);
  try {
    const r = await api<BackupList>("GET", cubePath(serial) + "/backups");
    if (!stillCube(n)) return; // signed out or limited meanwhile: nothing of it is kept
    b.history = true;
    b.list = r?.backups || [];
    b.changed = r?.changed || null;
    b.due = r?.due || null;
  } catch (e) {
    if (!stillSession(n)) return;
    if ((e as Error & { status?: number }).status !== 503) throw e;
    b.history = false;
    b.list = [];
    b.changed = b.due = null;
  }
  b.loaded = true;
  // a stored backup's plan goes with the backup, once a load no longer lists it
  if (b.plan?.backup && !b.sending && !b.list.some((x) => x.id === b.plan?.backup)) b.plan = null;
}

/**
 * takeRestore keeps the server's answer on a Cube's restore. Another
 * restore than the one kept is shown open where it runs and closed where it
 * is over; one seen running stays open at its end, which reads the list
 * again. The devices are read where one is to be named: a move not done once
 * it is over, or one that left its device in no room.
 */
function takeRestore(serial: string, answer: RestoreState | null): void {
  const c = of(serial);
  const old = c.restore;
  const next = answer && answer.state !== "none" ? answer : null;
  if (next?.id !== old?.id) {
    c.open = null;
    c.devices = null;
  }
  c.restore = next;
  if (!next) return;
  const over = next.state !== "running";
  if (next.steps?.some((s) => s.no_room || (over && s.kind === "move" && !stepDone(s)))) void readDevices(serial);
  if (!over) {
    if (c.open === null) c.open = true;
    return;
  }
  if (old?.id === next.id && old?.state === "running") void refreshBackups(serial);
}

/** readDevices reads the Cube's devices; a failure leaves them named by their addresses. */
async function readDevices(serial: string): Promise<void> {
  const n = session();
  try {
    const d = await api<Device[]>("GET", cubePath(serial) + "/devices");
    if (stillCube(n)) of(serial).devices = d || [];
  } catch {
    // the addresses stand for the names
  }
}

/** readRestore reads a Cube's restore, none of a Cube that is not served; a read that fails leaves what was shown. */
export async function readRestore(serial: string): Promise<void> {
  // on a load onto the page the Cube seen last is read before the page knows its Cubes: only one known as not served is left out
  if (!serial || !can("read") || unserved().some((c) => c.serial === serial)) return;
  const n = session();
  const seq = ++readsOf(serial).asked;
  let r: RestoreState | null;
  try {
    r = await api<RestoreState>("GET", cubePath(serial) + "/restore");
  } catch {
    return; // the box's other reads say what fails
  }
  if (!stillCube(n) || seq < readsOf(serial).taken) return;
  readsOf(serial).taken = seq;
  takeRestore(serial, r);
}

/** answered takes an answer a change brought, over any read still on its way. */
function answered(serial: string, r: RestoreState): void {
  const x = readsOf(serial);
  x.taken = ++x.asked;
  takeRestore(serial, r);
}

/** readList reads a Cube's list and its restore and draws its boxes; a failure of the list is said in each of them. */
async function readList(serial: string): Promise<void> {
  const n = session();
  void readRestore(serial);
  try {
    await loadBackups(serial);
  } catch (e) {
    for (const place of ["cube", "sys"]) say(place, serial, t("backup.failed", { error: (e as Error).message }), false, n);
  }
}

/** The reader of the Cubes' lists, by their serials, so that a box drawn while its Cube's is read does not ask again (readUnloaded). */
const listReader = sharedReader(readList);

/** refreshBackups reads a Cube's list again and draws its boxes; a failure is said in each of them. */
export function refreshBackups(serial: string): Promise<void> {
  return listReader.fresh(serial);
}

/**
 * readUnloaded reads a Cube's list where it has not loaded and no read of
 * it is under way: a box drawn before its page knew its Cubes (a load
 * onto Maintenance, or onto Cube settings without a Cube stored),
 * whose page's showing read no list for it.
 */
export function readUnloaded(serial: string): void {
  if (serial && !of(serial).loaded) void listReader.take(serial);
}

/** downloadNow saves the Cube as it is now, in the box's format. */
export async function downloadNow(place: string, serial: string): Promise<void> {
  const n = session();
  const f = boxOf(place, serial).format === "json" ? "json" : "yaml";
  try {
    await saveResponse(await apiRaw("GET", cubePath(serial) + "/backup?format=" + f), "massimo-backup-" + serial + "." + f);
  } catch (e) {
    say(place, serial, t("backup.failed", { error: (e as Error).message }), false, n);
  }
}

/** downloadStored saves a stored backup, in the box's format. */
export async function downloadStored(place: string, serial: string, b: StoredBackup): Promise<void> {
  const n = session();
  const f = boxOf(place, serial).format === "json" ? "json" : "yaml";
  try {
    await saveResponse(await apiRaw("GET", cubePath(serial) + "/backups/" + b.id + "?format=" + f), "massimo-backup-" + serial + "-" + b.id + "." + f);
  } catch (e) {
    say(place, serial, t("backup.failed", { error: (e as Error).message }), false, n);
  }
}

/** takeBackup keeps a backup taken by hand, and reads the list again. */
export async function takeBackup(place: string, serial: string): Promise<void> {
  const n = session();
  say(place, serial, "");
  try {
    await api("POST", cubePath(serial) + "/backups", {});
    if (!stillSession(n)) return;
    say(place, serial, t("backup.taken"), true);
    await refreshBackups(serial);
  } catch (e) {
    say(place, serial, t("backup.failed", { error: (e as Error).message }), false, n);
  }
}

/** compareBackup asks what changed from the backup before: the planner's steps, shown under the row in both boxes. */
export async function compareBackup(place: string, serial: string, b: StoredBackup, older: StoredBackup): Promise<void> {
  const n = session();
  try {
    const d = await api<{ steps?: { what?: string }[] }>("GET", cubePath(serial) + "/backups/" + b.id + "/diff?against=" + older.id);
    if (!stillCube(n)) return;
    const c = of(serial);
    c.diff = { ...c.diff, [b.id]: d };
  } catch (e) {
    say(place, serial, t("backup.failed", { error: (e as Error).message }), false, n);
  }
}

/** deleteBackup deletes a stored backup and reads the list again; it resolves to whether the deletion was taken. */
export async function deleteBackup(place: string, serial: string, b: StoredBackup): Promise<boolean> {
  const n = session();
  try {
    await api("DELETE", cubePath(serial) + "/backups/" + b.id);
    if (!stillSession(n)) return false;
    say(place, serial, t("backup.deleted"), true);
    const c = of(serial);
    const { [b.id]: _gone, ...rest } = c.diff;
    c.diff = rest;
    await refreshBackups(serial);
    // a Cube not served whose last backup went has no fold any more
    if (unservedList.cubes.some((u) => u.serial === serial)) await loadUnserved();
    return true;
  } catch (e) {
    say(place, serial, t("backup.failed", { error: (e as Error).message }), false, n);
    return false;
  }
}

/** showPlan asks the server what restoring the source would send and shows it in the Cube's boxes; nothing is sent yet. */
async function showPlan(place: string, serial: string, src: Omit<Plan, "plan">): Promise<boolean> {
  if (running(serial)) return false; // a running restore stays in sight
  const n = session();
  say(place, serial, "");
  sayRestore(place, serial, "");
  const q = src.backup ? "?backup=" + src.backup : "";
  try {
    const resp = await apiRaw("POST", cubePath(serial) + "/restore/plan" + q, src.body, src.type);
    const plan = (await resp.json()) as RestorePlan;
    if (!stillSession(n) || running(serial)) return false;
    const c = of(serial);
    c.plan = { ...src, plan };
    c.asked = place;
    return true;
  } catch (e) {
    say(place, serial, t("restore.planFailed", { error: (e as Error).message }), false, n);
    return false;
  }
}

/** planStored shows the plan of a stored backup's restore. */
export function planStored(place: string, serial: string, b: StoredBackup): Promise<boolean> {
  return showPlan(place, serial, { title: t("restore.planStored", { when: fmtWhen(b.taken_at) }), backup: b.id });
}

/** planFile shows the plan of a file's restore, YAML or JSON by its name or its first character. */
export async function planFile(place: string, serial: string, file: File): Promise<boolean> {
  const text = await file.text();
  const yaml = /\.ya?ml$/i.test(file.name) || text.trimStart()[0] !== "{";
  return showPlan(place, serial, { title: t("restore.planFile", { file: file.name }), body: text, type: yaml ? "application/yaml" : "application/json" });
}

/** planBefore shows the plan of the backup taken before the restore, the only undo. */
export function planBefore(place: string, serial: string, id: number): Promise<boolean> {
  return showPlan(place, serial, { title: t("restore.planBefore"), backup: id });
}

/** closePlan takes the restore planned away. */
export function closePlan(serial: string): void {
  of(serial).plan = null;
}

/** going shows the restore the server has taken, until its first read: its progress view open, taking the focus. */
function going(place: string, serial: string, id: string, steps: RestoreStep[]): void {
  const c = of(serial);
  c.plan = null;
  c.open = null;
  c.focus = place;
  answered(serial, { id, state: "running", steps, started: new Date().toISOString() });
}

/** sendRestore sends the plan's steps; a refusal leaves the plan and is said. */
export async function sendRestore(place: string, serial: string): Promise<void> {
  const c = of(serial);
  const p = c.plan;
  if (!p || running(serial)) return;
  const n = session();
  sayRestore(place, serial, "");
  let q = "?plan=" + encodeURIComponent(p.plan.plan);
  if (p.backup) q += "&backup=" + p.backup;
  c.sending = true;
  try {
    const r = (await (await apiRaw("POST", cubePath(serial) + "/restore" + q, p.body, p.type)).json()) as { id: string };
    if (!stillSession(n)) return;
    going(place, serial, r.id, (p.plan.steps || []).map((s) => ({ ...s, state: "waiting" })));
    void readRestore(serial);
  } catch (e) {
    sayRestore(place, serial, t("restore.refused", { error: (e as Error).message }), n);
  } finally {
    if (stillSession(n)) c.sending = false;
  }
}

/** retryRestore sends the steps not done of the restore that is over. */
export async function retryRestore(place: string, serial: string): Promise<void> {
  const c = of(serial);
  const r = c.restore;
  if (!r?.id || running(serial)) return;
  const n = session();
  sayRestore(place, serial, "");
  c.sending = true;
  try {
    await api("POST", cubePath(serial) + "/restore?retry=" + encodeURIComponent(r.id));
    if (!stillSession(n)) return;
    c.focus = place;
    c.open = true;
    answered(serial, { ...r, state: "running", waiting: undefined, finished: undefined, error: undefined, code: undefined, params: undefined,
      steps: (r.steps || []).map((s) => (stepDone(s) ? s : { ...s, state: "waiting", why: undefined, result: undefined })) });
    void readRestore(serial);
  } catch (e) {
    if (!stillSession(n)) return;
    sayRestore(place, serial, t("restore.refused", { error: (e as Error).message }));
    await readRestore(serial);
  } finally {
    if (stillSession(n)) c.sending = false;
  }
}

/** abortRestore aborts the running restore; resolves to whether it was taken. */
export async function abortRestore(place: string, serial: string): Promise<boolean> {
  const n = session();
  sayRestore(place, serial, "");
  try {
    const r = await api<RestoreState>("DELETE", cubePath(serial) + "/restore");
    if (!stillSession(n)) return false;
    answered(serial, r);
    return true;
  } catch (e) {
    if (!stillSession(n)) return false;
    sayRestore(place, serial, t("restore.abortFailed", { error: (e as Error).message }));
    await readRestore(serial); // over meanwhile
    return false;
  }
}

/** An event of the stream about a restore: restore_started, restore_step, restore_done or a restore's config_run. */
export interface RestoreEvent {
  kind?: string;
  cube?: string;
  /** The stream's name of the event's Cube. */
  cube_serial?: string;
  summary?: Record<string, unknown>;
}

/** restoreEvent reads the restore of the event's Cube again. */
export function restoreEvent(ev: RestoreEvent): void {
  const serial = ev?.cube || ev?.cube_serial;
  if (serial && known.has(serial)) void readRestore(serial);
}

/** resynced takes a resync of the stream, which lost what restores said meanwhile (app.js): each is read again. */
export function resynced(): void {
  for (const s of known) void readRestore(s);
}

/** forgetBackups forgets what the boxes kept of the user who was signed in (MassimoParts.signedOut): every Cube's data and every box's message; a read under way is not taken by the next user (sharedReader). */
export function forgetBackups(): void {
  known.clear();
  reads.clear();
  cubeData.clear();
  boxUI.clear();
  foldUI.clear();
  unservedList.cubes = [];
}
