// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/serverbackups/send.ts
 *
 * What Maintenance → Server backups reads and sends (docs/api-v1.md,
 * "Server backups"): the list, for a holder of backup.retry; the
 * targets, the keys and the kinds, for a holder of backup.server, the
 * kinds once; a backup now, a file uploaded, a backup downloaded,
 * checked, pinned or unpinned, its copy pushed, pulled, verified or deleted, one
 * that no target holds deleted (backup.server); a failed backup or copy
 * retried (backup.retry); a
 * target added, changed, tested or removed, or the host's key its test
 * stopped at trusted (backup.server); a key
 * pasted or made, confirmed by its last six characters, named anew, or
 * removed (the owner's). Each action is this page's own request: it
 * reads again what it changed, and says how it went in the line of its
 * place, a job's steps that failed among it, each error by its code in
 * the page's language (refusalText), a target saved, tested or
 * trusted well clearing the line under the targets; an event of the
 * stream that a job of the server sent reads the list again while
 * Maintenance is shown, but not
 * while one of this page's own runs, whose reading follows anyway. A
 * read that fails is said where its list is drawn; one that follows a
 * write the server took, in the action's line, after how it went. A
 * target or a key added, a target or a key's label saved and a key
 * confirmed is put into its list as the write answers it: no form sends back what was, and a
 * key made has its row, where its secret part shows; a read of the
 * targets or of the keys that a newer read or such an answer overtook is
 * dropped. An answer after a sign-out is
 * dropped (shared/session.ts).
 */

import type { LogAlerts, ServerBackup, ServerBackupCopy, ServerBackupKey, ServerBackupKind, ServerBackupList, ServerBackupResult, ServerBackupStep, ServerBackupTarget, ServerBackupTargetState } from "../api";
import type { ServerEvent } from "../model/event";
import { actionRunner, type Outcome, taken } from "../shared/action";
import { burstReader, sharedReader } from "../shared/burst";
import { forgetForms } from "../shared/forms";
import { can } from "../shared/me";
import { isShown } from "../shared/pages";
import { saveResponse } from "../shared/save";
import { session, stillSession } from "../shared/session";
import { fmtWhen } from "../shared/time";
import { backupUI, card, dropMade, holdMade, type HostKey, hostAt, keyFormKey, sb, targetFormKey, targetUI } from "./store";

/** The answer of a key added: the key, and for one made its secret part and the key file, once. */
interface KeyAdded {
  key: ServerBackupKey;
  identity?: string;
  key_file?: string;
}

/** An SFTP host's key that an answer names where it stopped at it: the host's, and the one trusted where the host's differs from it. */
interface HostKeyAnswer {
  host_key?: string;
  pinned_host_key?: string;
}

/** The answer of a target added: the target, the backups found on it, the files skipped, why it could not be read, with its code and params, and the host's key to trust. */
interface TargetAdded extends HostKeyAnswer {
  target: ServerBackupTarget;
  found?: number;
  skipped?: string[];
  scan_error?: string;
  scan_error_code?: string;
  scan_error_params?: Record<string, unknown>;
}

/** The answer of a target's test: whether it works, why not, with the error's code and params, and the host's key to trust. */
interface TargetTested extends HostKeyAnswer {
  ok: boolean;
  error?: string;
  code?: string;
  params?: Record<string, unknown>;
}

/** hostOf is the host's key an answer names, met at the host and port of config, the one reached; null where it names none. */
function hostOf(r: HostKeyAnswer, config?: Record<string, string>): HostKey | null {
  return r.host_key ? { key: r.host_key, pinned: r.pinned_host_key || "", at: hostAt(config) } : null;
}

/** This page's own requests under way: an event's read waits for their reading. */
const own = { n: 0 };

const BACKUPS = "api/v1/server-backups";
const TARGETS = "api/v1/server-backup-targets";
const KEYS = "api/v1/server-backup-keys";

/**
 * The number of the newest read of the targets and of the keys asked for,
 * raised too as a write's answer is put into the list: a read overtaken by
 * either writes nothing and says nothing, as of loadUsers (admin/sendUsers.ts).
 */
const newest = { targets: 0, keys: 0 };

/**
 * latest sends a read of what and resolves to its answer, or to null where
 * it was overtaken meanwhile or asked for before a sign-out: nothing of it
 * is shown then, and its failure is none of the caller's.
 */
async function latest<T>(what: keyof typeof newest, send: () => Promise<T>): Promise<{ answer: T } | null> {
  const n = session();
  const read = ++newest[what];
  const counts = () => stillSession(n) && read === newest[what];
  try {
    const answer = await send();
    return counts() ? { answer } : null;
  } catch (e) {
    if (counts()) throw e;
    return null;
  }
}

/**
 * kept runs a read that follows no write the server took: its failure
 * goes to keep, where the list it reads is drawn. A read that follows one
 * is run as it is, and its failure said in the action's line (act).
 */
async function kept(read: () => Promise<void>, keep: (why: string) => void): Promise<void> {
  const n = session();
  try {
    await read();
  } catch (e) {
    if (stillSession(n)) keep((e as Error).message);
  }
}

/** readFailed is the line under the targets or the keys where a read of them failed. */
function readFailed(why: string): Outcome {
  return { text: t("serverbackup.readFailed", { error: why }), ok: false };
}

/** readList reads the backups, the targets' states, the keys set and the daily time, for a holder of backup.retry; a backup gone forgets its fold. */
async function readList(): Promise<void> {
  if (!can("backup.retry")) return;
  const n = session();
  const list = (await api<ServerBackupList>("GET", BACKUPS)) || {};
  if (!stillSession(n)) return;
  const now = new Set((list.backups || []).map((b) => b.uuid));
  for (const b of sb.list?.backups || []) if (!now.has(b.uuid)) backupUI.forget(b.uuid || "");
  sb.list = list;
  sb.failed = "";
}

/** loadList is readList, its failure said at the card's top. */
export function loadList(): Promise<void> {
  return kept(readList, (why) => {
    sb.failed = why;
  });
}

/**
 * readTargets reads the targets with their fields, for a holder of
 * backup.server; a target gone forgets its form and its panel, and one
 * that names another host or port than the one its test reached forgets
 * the host's key met there, which is not the new host's.
 */
async function readTargets(): Promise<void> {
  if (!can("backup.server")) return;
  const got = await latest("targets", () => api<ServerBackupTarget[]>("GET", TARGETS));
  if (!got) return;
  const list = got.answer || [];
  const now = new Set(list.map((tg) => tg.uuid));
  for (const tg of sb.targets) {
    if (now.has(tg.uuid)) continue;
    forgetForms(targetFormKey(tg.uuid || ""));
    targetUI.forget(tg.uuid || "");
  }
  for (const tg of list) {
    const ui = targetUI.of(tg.uuid || "");
    if (ui.host && ui.host.at !== hostAt(tg.config)) ui.host = null;
  }
  sb.targets = list;
  sb.targetsLoaded = true;
}

/** loadTargets is readTargets, its failure said under the targets. */
export function loadTargets(): Promise<void> {
  return kept(readTargets, (why) => {
    card.targets = readFailed(why);
  });
}

/** readKeys reads the keys, for a holder of backup.server; the key made is forgotten once it is no longer pending, and a key gone forgets its label's form. */
async function readKeys(): Promise<void> {
  if (!can("backup.server")) return;
  const got = await latest("keys", () => api<ServerBackupKey[]>("GET", KEYS));
  if (!got) return;
  const list = got.answer || [];
  const made = card.made;
  if (made && !list.some((k) => k.uuid === made.uuid && k.pending)) dropMade(); // confirmed, removed or its hour over: its secret part goes
  const now = new Set(list.map((k) => k.uuid));
  for (const k of sb.keys) if (!now.has(k.uuid)) forgetForms(keyFormKey(k.uuid || ""));
  sb.keys = list;
  sb.keysLoaded = true;
}

/** loadKeys is readKeys, its failure said under the keys. */
export function loadKeys(): Promise<void> {
  return kept(readKeys, (why) => {
    card.keys = readFailed(why);
  });
}

/** readKinds reads the kinds of target and their fields; a failure is said under the targets. */
async function readKinds(): Promise<void> {
  const n = session();
  try {
    const kinds = (await api<ServerBackupKind[]>("GET", TARGETS + "/kinds")) || [];
    if (stillSession(n)) sb.kinds = kinds;
  } catch (e) {
    if (stillSession(n)) card.targets = readFailed((e as Error).message);
  }
}

/** The kinds' reader, whose read under way a later showing takes. */
const kindsReader = sharedReader(readKinds);

/** loadKinds reads the kinds of target and their fields once, for a holder of backup.server: they change only with the server, whose new version loads the page again. */
export async function loadKinds(): Promise<void> {
  if (!sb.kinds && can("backup.server")) await kindsReader.take();
}

/** The questions for the open alerts asked: an answer of an older one is dropped. */
let removedAsked = 0;

/** REMOVED_RETRY_MS is how long the page waits before it asks again for alerts that are being worked out: the server's Retry-After of a settle meanwhile. */
const REMOVED_RETRY_MS = 5000;

/**
 * removedLater asks for the alerts again in a while, since no event says
 * that they are worked out: not where a newer question (q) was asked
 * since, the session changed, or the card is no longer shown, whose next
 * showing asks anyway.
 */
function removedLater(n: number, q: number): void {
  setTimeout(() => {
    if (stillSession(n) && q === removedAsked && isShown("maint") && can("backup.retry")) void loadRemoved();
  }, REMOVED_RETRY_MS);
}

/**
 * loadRemoved reads, for a holder of audit, when all passwords were
 * removed: the time of the newest open alert `invalidated` whose step is
 * passwords or keys, which removes passwords too (AP IncidentTools v1.1,
 * Block 11, P10-A); "" where none is open, so that a settled one takes
 * the warning away. Read as the log's sign reads the alerts
 * (GET /api/v1/log/alerts), seen ones too, with their lines, which name
 * the step, page after page until one is found, so that no flood of newer
 * alerts hides it. A read that fails leaves what was read before, and so
 * does an answer that the alerts are being worked out, after which they
 * are asked for again until they are (removedLater; AP AlertsStored, D7-A).
 */
export async function loadRemoved(): Promise<void> {
  if (!can("audit")) {
    sb.removed = "";
    return;
  }
  const n = session();
  const q = ++removedAsked;
  try {
    let before: number | undefined;
    let removed = "";
    do {
      const a = await api<LogAlerts>("GET", "api/v1/log/alerts?seen=true&lines=true" + (before ? "&before=" + before : ""));
      if (!stillSession(n) || q !== removedAsked) return;
      if (a?.pending) {
        removedLater(n, q);
        return;
      }
      // the answer is newest first
      const found = (a?.alerts || []).find((x) => {
        const step = x.kind === "invalidated" ? (x.line as { summary?: { step?: string } } | undefined)?.summary?.step : "";
        return step === "passwords" || step === "keys";
      });
      removed = found?.time || "";
      before = a?.next_before;
    } while (!removed && before);
    sb.removed = removed;
  } catch {
    // asked again at the next showing
  }
}

/** loadShown reads everything the card shows, as Maintenance is shown: each read asks for the capability it needs. */
export function loadShown(): Promise<unknown> {
  return Promise.all([loadList(), loadTargets(), loadKeys(), loadKinds(), loadRemoved()]);
}

/** both waits for two reads, whatever either does, and fails with the first failure: its reason is said once. */
async function both(a: Promise<void>, b: Promise<void>): Promise<void> {
  for (const r of await Promise.allSettled([a, b])) if (r.status === "rejected") throw r.reason;
}

/** reloadJob reads again what a backup's action changes: the list, and the targets, whose last copy it moves. */
function reloadJob(): Promise<unknown> {
  return both(readList(), readTargets());
}

/** reloadKeys reads again what a key's action changes: the keys, and the list, which counts them. */
function reloadKeys(): Promise<unknown> {
  return both(readKeys(), readList());
}

/**
 * act sends fn's request as this page's own, reads again (reload), and
 * says through set how it went: what said makes of the answer, or what
 * fail makes of the error, a text key with {error}. A read that fails
 * after a request taken leaves said's text and colour, why the list
 * cannot be loaded after it (actionRunner). It resolves to whether the
 * request was taken.
 */
async function act<T>(set: (res: Outcome | null) => void, reload: () => Promise<unknown>, fn: () => Promise<T>, said: (r: T) => Outcome, fail: string): Promise<boolean> {
  let answer: T | undefined;
  own.n++;
  try {
    // the runner's success, run with no text of its own, says only why the reload failed
    let unread = "";
    const runner = actionRunner({
      set: (res) => {
        if (res?.ok) unread = res.text;
        else set(res);
      },
      reload,
      bound: true,
    });
    const ok = await runner.run(async () => {
      answer = await fn();
    }, "", (error) => t(fail, { error }));
    if (ok) {
      const res = said(answer as T);
      set({ ...res, text: res.text + unread });
    }
    return ok;
  } finally {
    own.n--;
  }
}

/** stepsSaid is a job's outcome: ok where every step went through, else ok's text with each step that failed, the target and the error. */
function stepsSaid(steps: ServerBackupStep[] | undefined, ok: string): Outcome {
  const bad = (steps || []).filter((s) => s.ok === false);
  if (!bad.length) return { text: ok, ok: true };
  const lines = bad.map((s) => (s.target ? t("serverbackup.stepFailed", { target: s.target, error: refusalText(s) }) : refusalText(s)));
  return { text: [ok, ...lines].join(" "), ok: false };
}

/** sayCard says a backup's outcome in the line under Back up now. */
const sayCard = (res: Outcome | null) => {
  card.backups = res;
};

/** sayBackup says an outcome in a backup's own line. */
function sayBackup(b: ServerBackup): (res: Outcome | null) => void {
  return (res) => {
    backupUI.of(b.uuid || "").said = res;
  };
}

/** backupPath is a backup's path in the API. */
function backupPath(b: ServerBackup): string {
  return BACKUPS + "/" + encodeURIComponent(b.uuid || "");
}

/** backUpNow makes a backup now, to every target that takes it (POST /api/v1/server-backups). */
export function backUpNow(): Promise<boolean> {
  return act(sayCard, reloadJob, () => api<ServerBackupResult>("POST", BACKUPS, {}),
    (r) => stepsSaid(r.steps, t("serverbackup.made", { when: r.backup?.time ? fmtWhen(r.backup.time) : "" })), "serverbackup.makeFailed");
}

/** upload takes a backup file made elsewhere to the local target, pulled, kept until it is deleted (POST …/upload); off while it runs. */
export async function upload(file: File): Promise<boolean> {
  if (card.uploading) return false;
  card.uploading = true;
  try {
    return await act(sayCard, reloadJob, async () => (await (await apiRaw("POST", BACKUPS + "/upload", file, "application/zip")).json()) as ServerBackupResult,
      (r) => stepsSaid(r.steps, t("serverbackup.uploaded", { when: r.backup?.time ? fmtWhen(r.backup.time) : "" })), "serverbackup.uploadFailed");
  } finally {
    card.uploading = false;
  }
}

/** download saves a backup's file, from a target that holds it (GET …/{id}/file); it resolves to false where it failed, said in the backup's line. */
export async function download(b: ServerBackup): Promise<boolean> {
  const n = session();
  try {
    // a file whose answer comes after a sign-out is not saved
    await saveResponse(await apiRaw("GET", backupPath(b) + "/file"), "massimo-server-backup-" + (b.uuid || "") + ".zip", () => stillSession(n));
    return true;
  } catch (e) {
    if (stillSession(n)) sayBackup(b)({ text: t("serverbackup.failedAction", { error: (e as Error).message }), ok: false });
    return false;
  }
}

/** check reads each copy of a backup back, for its size and its hash, without the key (POST …/{id}/check). */
export function check(b: ServerBackup): Promise<boolean> {
  return act(sayBackup(b), reloadJob, () => api<ServerBackupResult>("POST", backupPath(b) + "/check", {}),
    (r) => stepsSaid(r.steps, t("serverbackup.checked")), "serverbackup.failedAction");
}

/**
 * verify reads one copy of a backup back, the one on c's target, for its
 * size and its hash, without the key (POST …/{id}/check with its target,
 * AP ServerBackup, D28-A); name is the target's, as its button shows it.
 * It says whether the copy is whole, or why not: a copy that differs is
 * failed, one gone missing. Whole only where the answer has the copy's
 * step: a target that holds no copy any more is refused
 * (backup_target_no_copy), and an answer without its step is no check.
 */
export function verify(b: ServerBackup, c: ServerBackupCopy, name: string): Promise<boolean> {
  return act(sayBackup(b), reloadJob, () => api<ServerBackupResult>("POST", backupPath(b) + "/check", { target: c.target || "" }), (r) => {
    const step = (r.steps || []).find((s) => s.step === "check" && s.target === name);
    if (!step) return { text: t("serverbackup.verifyNone", { target: name }), ok: false };
    if (!step.ok) return { text: t("serverbackup.verifyFailed", { target: name, error: refusalText(step) }), ok: false };
    return { text: t("serverbackup.verified", { target: name }), ok: true };
  }, "serverbackup.failedAction");
}

/** pin keeps a backup from every retention until it is unpinned, or unpins it (PUT …/{id}/pin). */
export function pin(b: ServerBackup, on: boolean): Promise<boolean> {
  return act(sayBackup(b), reloadJob, () => api("PUT", backupPath(b) + "/pin", { pinned: on }),
    () => ({ text: t(on ? "serverbackup.pinnedSaid" : "serverbackup.unpinnedSaid"), ok: true }), "serverbackup.failedAction");
}

/** push copies a backup onto a target from a copy that is there (PUT …/{id}/copies/{target}). */
export function push(b: ServerBackup, target: ServerBackupTargetState): Promise<boolean> {
  return act(sayBackup(b), reloadJob, () => api<ServerBackupResult>("PUT", backupPath(b) + "/copies/" + encodeURIComponent(target.uuid || "")),
    (r) => stepsSaid(r.steps, t("serverbackup.pushed", { target: target.name || "" })), "serverbackup.failedAction");
}

/** pull fetches a target's copy of a backup to the local target, where it stays until it is deleted (POST …/copies/{target}/pull). */
export function pull(b: ServerBackup, c: ServerBackupCopy): Promise<boolean> {
  return act(sayBackup(b), reloadJob, () => api<ServerBackupResult>("POST", backupPath(b) + "/copies/" + encodeURIComponent(c.target || "") + "/pull"),
    (r) => stepsSaid(r.steps, t("serverbackup.pulled", { target: c.target_name || "" })), "serverbackup.failedAction");
}

/** deleteCopy removes a backup's copy from a target, its file included; the backup goes with its last copy (DELETE …/copies/{target}). */
export function deleteCopy(b: ServerBackup, c: ServerBackupCopy, last: boolean): Promise<boolean> {
  const set = last ? sayCard : sayBackup(b);
  return act(set, reloadJob, () => api("DELETE", backupPath(b) + "/copies/" + encodeURIComponent(c.target || "")),
    () => ({ text: t(last ? "serverbackup.deletedLast" : "serverbackup.deleted", { target: c.target_name || "", when: b.time ? fmtWhen(b.time) : "" }), ok: true }),
    "serverbackup.failedAction");
}

/**
 * deleteBackup removes a backup of which no target holds a copy from the
 * list: one that failed, or whose copies are missing (DELETE …/{id}).
 * Done, it says so under Back up now, the backup's own line going with
 * it; refused, under the backup.
 */
export function deleteBackup(b: ServerBackup): Promise<boolean> {
  const set = (res: Outcome | null) => (res && !res.ok ? sayBackup(b)(res) : sayCard(res));
  return act(set, reloadJob, () => api("DELETE", backupPath(b)),
    () => ({ text: t("serverbackup.deletedLast", { when: b.time ? fmtWhen(b.time) : "" }), ok: true }), "serverbackup.failedAction");
}

/** retry tries a failed backup, or a backup's failed copies, again at once, as the schedule would (POST …/{id}/retry, backup.retry). */
export function retry(b: ServerBackup): Promise<boolean> {
  return act(sayBackup(b), reloadJob, () => api<ServerBackupResult>("POST", backupPath(b) + "/retry"),
    (r) => stepsSaid(r.steps, t("serverbackup.retried")), "serverbackup.failedAction");
}

/** targetPath is a target's path in the API. */
function targetPath(tg: ServerBackupTarget): string {
  return TARGETS + "/" + encodeURIComponent(tg.uuid || "");
}

/** sayTargets says an outcome in the line under the targets. */
const sayTargets = (res: Outcome | null) => {
  card.targets = res;
};

/** addTarget adds a target and has it scanned for the backups it holds (POST /api/v1/server-backup-targets); added, its panel is open, with the host's key the scan stopped at to trust. */
export function addTarget(body: Record<string, unknown>): Promise<boolean> {
  const name = String(body.name || "");
  return act(sayTargets, reloadJob, () => taken(api<TargetAdded>("POST", TARGETS, body), storeTarget), (r) => {
    if (r.target?.uuid) {
      const ui = targetUI.of(r.target.uuid);
      ui.open = true;
      ui.host = hostOf(r, r.target.config);
    }
    if (r.scan_error) {
      const error = refusalText({ error: r.scan_error, code: r.scan_error_code, params: r.scan_error_params });
      return { text: t("serverbackup.target.scanFailed", { name, error }), ok: false };
    }
    return { text: r.found ? t("serverbackup.target.addedFound", { name, n: r.found }) : t("serverbackup.target.added", { name }), ok: true };
  }, "serverbackup.target.failed");
}

/**
 * sayTarget says an outcome in the line of a target's form; one that
 * went well also clears the line under the targets, which says how an
 * earlier action went, so that an add whose read failed is not still
 * said once the target is saved or tested well.
 */
function sayTarget(uuid: string): (res: Outcome | null) => void {
  return (res) => {
    targetUI.of(uuid).said = res;
    if (res?.ok) card.targets = null;
  };
}

/** putIn is list with now, an entry as a write answered it: in its place, a new one last, as the server lists them, by their age. */
function putIn<T extends { uuid?: string }>(list: T[], now: T): T[] {
  return list.some((x) => x.uuid === now.uuid) ? list.map((x) => (x.uuid === now.uuid ? now : x)) : [...list, now];
}

/** storeTarget puts the target a write answered, the list's entry as it is now, into the list. */
function storeTarget(r?: { target?: ServerBackupTarget }): void {
  if (!r?.target) return;
  newest.targets++; // a read asked for before this answer does not put the old entry back
  sb.targets = putIn(sb.targets, r.target);
}

/** storeKey puts the key a write answered into the list; the secret part of one made stands beside it in the answer, and never in the list. */
function storeKey(r?: { key?: ServerBackupKey }): void {
  if (!r?.key) return;
  newest.keys++;
  sb.keys = putIn(sb.keys, r.key);
}

/** putTarget sends a change of a target (PUT …/{uuid}). */
function putTarget(tg: ServerBackupTarget, body: Record<string, unknown>): Promise<unknown> {
  return taken(api<{ target?: ServerBackupTarget }>("PUT", targetPath(tg), body), storeTarget);
}

/**
 * saveTarget sends a target's fields (PUT …/{uuid}), the secret only
 * where one is typed; saved, the host's key a test met goes, to be met
 * again by the next test. Refused for want of the secret
 * (backup_target_secret_again), the fields sent are kept, so that the
 * form asks for it while it holds them (targetUI's refused).
 */
export function saveTarget(tg: ServerBackupTarget, body: Record<string, unknown>): Promise<boolean> {
  const name = String(body.name || tg.name || "");
  const ui = targetUI.of(tg.uuid || "");
  return act(sayTarget(tg.uuid || ""), reloadJob, () => putTarget(tg, body).catch((e: Error & { code?: string }) => {
    if (e.code === "backup_target_secret_again") ui.refused = (body.config as Record<string, string> | undefined) || null;
    throw e;
  }), () => {
    ui.refused = null;
    ui.host = null;
    return { text: t("serverbackup.target.saved", { name }), ok: true };
  }, "serverbackup.target.failed");
}

/** testTarget has the server reach the target and write to it (POST …/{uuid}/test), and says whether it works, keeping the host's key it stopped at to trust. */
export function testTarget(tg: ServerBackupTarget): Promise<boolean> {
  const name = tg.name || "";
  const uuid = tg.uuid || "";
  targetUI.of(uuid).host = null;
  return act(sayTarget(uuid), async () => undefined, () => api<TargetTested>("POST", targetPath(tg) + "/test"), (r) => {
    targetUI.of(uuid).host = hostOf(r, tg.config);
    return r.ok ? { text: t("serverbackup.target.works", { name }), ok: true } : { text: t("serverbackup.target.fails", { name, error: refusalText(r) }), ok: false };
  }, "serverbackup.target.failed");
}

/**
 * trustHostKey trusts the host's key that a test or an add's scan
 * stopped at (D8-A): the target saved with its host_key set to it, its
 * other fields as stored, not as its form holds them (PUT …/{uuid}); the
 * host's key then goes from its panel.
 */
export function trustHostKey(tg: ServerBackupTarget, key: string): Promise<boolean> {
  const name = tg.name || "";
  const uuid = tg.uuid || "";
  return act(sayTarget(uuid), reloadJob, () => putTarget(tg, { config: { ...(tg.config || {}), host_key: key } }), () => {
    targetUI.of(uuid).host = null;
    return { text: t("serverbackup.target.hostKeyTrusted", { name }), ok: true };
  }, "serverbackup.target.failed");
}

/** removeTarget removes a target and its copies from the list, its files staying (DELETE …/{uuid}). */
export function removeTarget(tg: ServerBackupTarget): Promise<boolean> {
  const name = tg.name || "";
  return act(sayTargets, reloadJob, () => api("DELETE", targetPath(tg)), () => ({ text: t("serverbackup.target.removed", { name }), ok: true }),
    "serverbackup.target.failed");
}

/** sayKeys says an outcome in the line under the keys. */
const sayKeys = (res: Outcome | null) => {
  card.keys = res;
};

/** keyKinds names the kind of the keys set, for the refusal of a mix: post-quantum or classic. */
function keyKinds(): string {
  return t(sb.keys.some((k) => k.kind === "pq") ? "serverbackup.key.group.pq" : "serverbackup.key.group.classic");
}

/**
 * addKey adds a key (POST /api/v1/server-backup-keys, the owner's): a
 * public key pasted (way "paste"), or one made of the kind way names
 * ("pq" or "classic", D17-C), whose secret part the answer gives once
 * and the card shows until it is confirmed. A key of another kind than
 * the keys set is refused, and the card says why, naming the kind of
 * the keys set (server_backup_key_mixed_kinds). The line names the key
 * by the label the server gave it: an ssh-ed25519 line's comment where
 * none was typed (Block 14).
 */
export function addKey(label: string, way: string, recipient: string): Promise<boolean> {
  const body = way === "paste" ? { label, recipient } : { label, make: way };
  return act(sayKeys, reloadKeys, () => taken(api<KeyAdded>("POST", KEYS, body), storeKey).catch((e: Error & { data?: { code?: string } }) => {
    if (e.data?.code === "server_backup_key_mixed_kinds") throw new Error(t("serverbackup.key.mixed", { kinds: keyKinds() }));
    throw e;
  }), (r) => {
    const named = r.key?.label || label || r.key?.fingerprint || "";
    if (r.identity && r.key?.uuid) {
      // shown until its end, when the keys are read again and the server has let it go
      holdMade({ uuid: r.key.uuid, identity: r.identity, file: r.key_file || r.identity + "\n" }, r.key.expires_at, () => void loadKeys());
      return { text: t("serverbackup.key.madeSaid", { label: named }), ok: true };
    }
    return { text: t("serverbackup.key.added", { label: named }), ok: true };
  }, "serverbackup.key.refused");
}

/** saveKeyLabel names a key anew (PUT …/{uuid}, the owner's, Block 14), "" for no label, and says it by the label saved, else its fingerprint; the backups made later carry it. */
export function saveKeyLabel(k: ServerBackupKey, label: string): Promise<boolean> {
  return act(sayKeys, reloadKeys, () => taken(api<{ key?: ServerBackupKey }>("PUT", KEYS + "/" + encodeURIComponent(k.uuid || ""), { label }), storeKey),
    (r) => ({ text: t("serverbackup.key.labelSaved", { name: r?.key?.label || r?.key?.fingerprint || k.fingerprint || "" }), ok: true }), "serverbackup.key.refused");
}

/**
 * confirmKey sends a key made's last six characters (POST …/{uuid}/confirm),
 * which make it a key; others are refused. A key the server no longer
 * has (404: its hour is over) is read again with the others, so that its
 * row, its secret part and Confirm go.
 */
export function confirmKey(k: ServerBackupKey, lastSix: string): Promise<boolean> {
  const n = session();
  return act(sayKeys, reloadKeys, () => taken(api<{ key?: ServerBackupKey }>("POST", KEYS + "/" + encodeURIComponent(k.uuid || "") + "/confirm", { last_six: lastSix }), storeKey).catch(async (e: Error & { status?: number }) => {
    if (e.status === 422) throw new Error(t("serverbackup.key.wrongSix"));
    if (e.status === 404) {
      if (stillSession(n)) await Promise.all([loadKeys(), loadList()]); // no write was taken: a failed read of the list is said at the card's top, one of the keys is overwritten at once by "its hour is over"
      throw new Error(t("serverbackup.key.expired"));
    }
    throw e;
  }), () => {
    dropMade(); // confirmed: its secret part goes from the page
    return { text: t("serverbackup.key.confirmed", { label: k.label || k.fingerprint || "" }), ok: true };
  }, "serverbackup.key.refused");
}

/** removeKey removes a key (DELETE …/{uuid}); backups made before stay encrypted for it. */
export function removeKey(k: ServerBackupKey): Promise<boolean> {
  return act(sayKeys, reloadKeys, () => api("DELETE", KEYS + "/" + encodeURIComponent(k.uuid || "")), () => {
    if (card.made?.uuid === k.uuid) dropMade();
    return { text: t("serverbackup.key.removed", { label: k.label || k.fingerprint || "" }), ok: true };
  }, "serverbackup.failedAction");
}

/** The card's reader of the stream's events: one read for a burst, while Maintenance is shown. */
const reader = burstReader(async (what) => {
  if (what.has("list")) await loadList();
  if (what.has("targets")) await loadTargets();
  if (what.has("keys")) await loadKeys();
  if (what.has("removed")) await loadRemoved();
}, () => isShown("maint"));

/**
 * serverEvent reads again, while Maintenance is shown, what an event of
 * the stream says has changed: everything at a resync of the stream,
 * which is how the page learns of a restart; the list and the targets'
 * last copies at a step of a job of the server's (server_backup: a
 * backup made, copied, pruned, scanned, checked or failed), not while a
 * request of this page's own runs, which reads them after it anyway; the
 * warning's alert at a line that may raise or settle it (invalidated,
 * settled).
 */
export function serverEvent(ev: ServerEvent): void {
  if (!isShown("maint") || !can("backup.retry")) return;
  if (ev.kind === "resync") reader("list", "targets", "keys", "removed");
  else if (ev.kind === "invalidated" || ev.kind === "settled") reader("removed");
  else if (ev.kind === "server_backup" && !own.n) reader("list", "targets");
}
