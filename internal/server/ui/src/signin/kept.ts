// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/kept.ts
 *
 * What the notice of the changes not saved (KeptChanges.tsx) is drawn
 * from (AP SteadyTests v2.5, Block 18, D98-C): the changes the sign-in
 * held that the same user's sign-in did not send (login.js
 * loadPreferences), each a setting, a colour scheme or a notification
 * rule with its value, and why: superseded, changed meanwhile, or
 * dropped, more than 12 hours old. They are kept in this browser's
 * storage with whose they are, so that the notice stays until its Hide,
 * a reload included, and shows to that user alone; a sign-out forgets
 * them (forgetKept), and another user's sign-in, which is one, too.
 * Nothing secret: the names and the values alone.
 */

import { computed } from "@preact/signals";
import { live } from "../shared/live";
import { me } from "../shared/me";

/** A change not saved: what it was (a setting by its key, a colour scheme or a rule by its name), its value (a setting's, a rule's), whether it deleted the scheme, and why it was not saved. */
export interface KeptChange {
  what: "setting" | "scheme" | "rule";
  name: string;
  value?: unknown;
  gone?: boolean;
  why: "superseded" | "dropped";
}

/** NOTICE_KEY is where the browser keeps the notice: {who, list}, who the user as login.js whoIs names it. */
const NOTICE_KEY = "massimo.kept";

/** The notice's own record: whose changes, and the changes, in the order told. */
export const kept = live({ who: "", list: [] as KeptChange[] });

/** isChange says whether a value read from the storage is a change the notice can tell of. */
function isChange(c: unknown): c is KeptChange {
  const v = c as KeptChange | null;
  return !!v && typeof v === "object" && ["setting", "scheme", "rule"].includes(v.what) && typeof v.name === "string" && ["superseded", "dropped"].includes(v.why);
}

/** readKept reads the notice the browser keeps, as the page loads. */
function readKept(): void {
  try {
    const v = JSON.parse(readStored(NOTICE_KEY) || "null");
    if (!v || typeof v.who !== "string" || !Array.isArray(v.list)) return;
    kept.list = v.list.filter(isChange);
    kept.who = v.who;
  } catch {
    // nothing kept
  }
}
readKept();

/** whoIn names who is in as login.js whoIs does, "" for nobody signed in as a user. */
function whoIn(): string {
  const m = me.value;
  return m?.mode === "users" && m.user ? "user:" + m.user.name : "";
}

/** shownKept are the changes the notice lists: those of who is in alone. */
export const shownKept = computed<KeptChange[]>(() => {
  const who = whoIn();
  return who && who === kept.who ? kept.list : [];
});

/**
 * tellKept adds the changes of who's that a sign-in did not save to the
 * notice, each in place of one of the same thing told before, and keeps
 * it (login.js loadPreferences, MassimoParts.signIn.keptNotice).
 */
export function tellKept(who: string, list: KeptChange[]): void {
  const told = list.filter(isChange);
  if (!who || !told.length) return;
  const before = kept.who === who ? kept.list.filter((c) => !told.some((t) => t.what === c.what && t.name === c.name)) : [];
  kept.list = [...before, ...told];
  kept.who = who;
  store(NOTICE_KEY, JSON.stringify({ who, list: kept.list }));
}

/**
 * forgetKeptOrder takes the order of the cards, a list of Cube serials,
 * out of who's notice and the browser, as who is in is limited to
 * apartments (login.js forgetOrder).
 */
export function forgetKeptOrder(who: string): void {
  const isOrder = (c: KeptChange) => c.what === "setting" && c.name === "order";
  if (kept.who !== who || !kept.list.some(isOrder)) return;
  kept.list = kept.list.filter((c) => !isOrder(c));
  if (kept.list.length) store(NOTICE_KEY, JSON.stringify({ who, list: kept.list }));
  else forgetKept();
}

/** forgetKept is the notice's Hide, and a sign-out's forgetting (MassimoParts.signedOut): the changes gone from the page and the browser. */
export function forgetKept(): void {
  kept.list = [];
  kept.who = "";
  store(NOTICE_KEY, null);
}
