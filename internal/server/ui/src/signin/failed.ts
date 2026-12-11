// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/failed.ts
 *
 * What the notice of the failed sign-ins on the person's own name
 * (FailedSignIns.tsx) is drawn from and what its buttons do (AP
 * FailedSignIns v1.0, Block 2; D7-A, D8-A, D12-A): the attempts who is
 * in lists (failed_sign_ins of shared/me.ts), those the person settled
 * from the notice since that read, and up to which line of the log the
 * person hid them, which takes them off this person's page alone: they
 * stay open for the admins. The hiding is kept as the log's marks are
 * (D8-A): as the preference signins.hidden, {"all": <id>}, of a user
 * with preferences, else in this browser's storage under the user's name.
 * No attempt is listed before the hiding has been read, so that a hidden
 * one does not flash. What is settled and what is hidden are forgotten at
 * a sign-out (forgetFailed).
 *
 * The resets of the person's second factor (factor_resets, AP
 * SecondFactor v1.8, Block 11; FactorReset.tsx) are alerts of the log
 * too, settled by the same call; they have no Hide.
 */

import { computed } from "@preact/signals";
import type { FactorResetNotice, FailedSignIn } from "../api";
import { live } from "../shared/live";
import { me } from "../shared/me";
import { session, stillSession } from "../shared/session";

/** LISTED is how many attempts the notice lists, the newest; the older ones it counts. */
export const LISTED = 5;

/** HIDDEN_PREF is the preference that keeps up to which line a user hid the attempts. */
const HIDDEN_PREF = "signins.hidden";

/** HIDDEN_KEY is where a browser keeps that for a user without preferences: this and the user's name. */
const HIDDEN_KEY = "massimo.signins.hidden.";

/** Whose hiding the notice follows: the user's name, whether the server keeps it (canSync, login.js) or this browser, and the two as one text. */
interface Owner {
  name: string;
  synced: boolean;
  key: string;
}

/** owner is whose hiding the notice follows now, null for nobody signed in as a user. */
function owner(): Owner | null {
  const m = me.value;
  const name = m?.mode === "users" ? m.user?.name : undefined;
  if (!name) return null;
  const synced = canSync();
  return { name, synced, key: (synced ? "server:" : "browser:") + name };
}

/** The notice's own record, beside who is in. */
export const failed = live({
  /** Whose hiding hidden holds (an Owner's key), "" before one is read. */
  hiddenOf: "",
  /** Every attempt up to this line of the log is hidden. */
  hidden: 0,
  /** The attempts and resets settled from the notices, which who is in, read before that, still lists. */
  settled: new Set<number>(),
  /** Where the focus is asked to go once an attempt's That was me has taken its line away: the line of the attempt of this id, 0 for ☰'s button, null for nowhere. */
  focus: null as number | null,
  /** The same, of the resets' notice, once a Dismiss has taken its line away. */
  resetFocus: null as number | null,
});

/** resets are the resets of the person's second factor their notice stands for, newest first: those who is in lists that are not dismissed from here. */
export const resets = computed<FactorResetNotice[]>(() => (me.value?.factor_resets || []).filter((r) => !failed.settled.has(r.id)));

/**
 * attempts are those the notice stands for, newest first: those who is
 * in lists that are newer than what the person hid and not settled from
 * here; none before the hiding of whoever is in has been read.
 */
export const attempts = computed<FailedSignIn[]>(() => {
  const list = me.value?.failed_sign_ins;
  const o = list?.length ? owner() : null;
  if (!list || !o || failed.hiddenOf !== o.key) return [];
  return list.filter((a) => a.id > failed.hidden && !failed.settled.has(a.id));
});

/** hiddenUpTo is the line a kept hiding names, 0 where it is none. */
function hiddenUpTo(v: unknown): number {
  const all = (v as { all?: unknown } | null | undefined)?.all;
  return Number.isSafeInteger(all) && (all as number) > 0 ? (all as number) : 0;
}

/** take takes the hiding read for an owner. */
function take(of: Owner, v: unknown): void {
  failed.hidden = hiddenUpTo(v);
  failed.hiddenOf = of.key;
}

/** The key of the owner whose hiding is being read from the server, "" for none. */
let reading = "";

/**
 * readHidden reads up to which line whoever is in hid the attempts, once
 * for each: the user's preference, else this browser's. A read that
 * fails leaves nothing listed, and the next call reads again (index.tsx:
 * at each read of who is in and at the page's minute). An answer after a
 * sign-out is dropped.
 */
export async function readHidden(): Promise<void> {
  const o = owner();
  if (!o || o.key === failed.hiddenOf || o.key === reading) return;
  if (!o.synced) {
    let v: unknown = null;
    try {
      v = JSON.parse(readStored(HIDDEN_KEY + o.name) || "null");
    } catch {
      v = null;
    }
    take(o, v);
    return;
  }
  const n = session();
  reading = o.key;
  try {
    // every key, {} for none: the key alone would answer 404 before the first Hide
    const prefs = await api<Record<string, unknown>>("GET", "api/v1/me/preferences");
    if (stillSession(n)) take(o, prefs?.[HIDDEN_PREF]);
  } catch {
    // read again at the next call
  } finally {
    if (stillSession(n)) reading = "";
  }
}

/**
 * hideAttempts is Hide: every attempt the notice stands for, those it
 * only counts among them (D12-A), hidden from this person's page, up to
 * the newest of them, and kept (D8-A); a newer one shows again, without
 * these. A save that fails is said on the message line; this page keeps
 * them hidden all the same.
 */
export async function hideAttempts(): Promise<void> {
  const o = owner();
  const newest = attempts.peek().reduce((max, a) => Math.max(max, a.id), 0);
  if (!o || !newest) return;
  failed.hidden = newest;
  const doc = { all: newest };
  if (!o.synced) {
    store(HIDDEN_KEY + o.name, JSON.stringify(doc));
    return;
  }
  const n = session();
  try {
    await api("PUT", "api/v1/me/preferences/" + HIDDEN_PREF, doc);
  } catch (e) {
    if (stillSession(n)) showMessage(t("signins.hideFailed", { error: (e as Error).message }), false);
  }
}

/** next is the id of the line, of those listed once the line of id has gone, that takes its place, the next older one, else the one above; 0 for none. */
function next(lines: () => { id: number }[], id: number): number {
  const at = Math.max(lines().findIndex((a) => a.id === id), 0);
  failed.settled = new Set(failed.settled).add(id);
  const listed = lines().slice(0, LISTED);
  return listed.length ? listed[Math.min(at, listed.length - 1)].id : 0;
}

/**
 * settleLine settles the line of the log of id, for everyone (POST
 * /api/v1/log/alerts/{id}/settle), takes it off its notice (taken) and
 * reads the log's open alerts, which ☰ counts, again. A refusal is said
 * on the message line, in the page's language, as the log's Settle says
 * it; one that says the server holds no such alert open (alert_unknown:
 * settled elsewhere meanwhile) takes the line off too. An answer after a
 * sign-out does nothing.
 */
async function settleLine(id: number, taken: () => void): Promise<void> {
  const n = session();
  let open = false;
  try {
    await api("POST", "api/v1/log/alerts/" + id + "/settle");
  } catch (e) {
    if (!stillSession(n)) return;
    showMessage(t("log.settleFailed", { error: (e as Error).message }), false);
    open = (e as Error & { code?: string }).code !== "alert_unknown";
  }
  if (!stillSession(n)) return;
  if (!open) taken();
  await window.MassimoParts.log.loadAlerts();
}

/** settleAttempt is an attempt's That was me (D12-A): its line settled (settleLine), the focus asked for on the one listed in its place, else on ☰'s button. */
export function settleAttempt(id: number): Promise<void> {
  return settleLine(id, () => {
    failed.focus = next(() => attempts.peek(), id);
  });
}

/** dismissReset is a reset's Dismiss (D94-C): its line settled as settleAttempt settles an attempt's. */
export function dismissReset(id: number): Promise<void> {
  return settleLine(id, () => {
    failed.resetFocus = next(() => resets.peek(), id);
  });
}

/** forgetFailed forgets, at a sign-out, whose hiding was read and what was settled from the notice (MassimoParts.signedOut, index.ts). */
export function forgetFailed(): void {
  reading = "";
  failed.hiddenOf = "";
  failed.hidden = 0;
  failed.settled = new Set();
  failed.focus = null;
  failed.resetFocus = null;
}
