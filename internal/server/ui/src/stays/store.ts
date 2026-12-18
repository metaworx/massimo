// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/stays/store.ts
 *
 * What the stays' parts are drawn from: the signed-in user's own stays
 * (GET /api/v1/me/stays), past, current and coming, as the last read gave
 * them; null before the first read and after a sign-out. They are read for a
 * user that holds stays (me.has_stays) each time who is in is read, and
 * where the personal page is shown, never for any other (AP Apartments v1.4,
 * Block 9, part 9f).
 */

import { signal } from "@preact/signals";
import type { MeStay } from "../api";
import { me } from "../shared/me";
import { session, stillSession } from "../shared/session";

/** The user's stays, null until read. */
export const stays = signal<MeStay[] | null>(null);

/** Why the last read failed, "" for none. */
export const failed = signal("");

/** Whether who is in holds stays: a user bounded by a stay, one of any date. */
export function holdsStays(): boolean {
  return !!me.value?.has_stays;
}

/**
 * loadStays reads the stays of the user signed in, for a user that has some;
 * for any other it has none and reads nothing. A read that fails keeps the
 * list it had and says why; an answer after a sign-out changes nothing.
 */
export async function loadStays(): Promise<void> {
  if (!me.peek()?.has_stays) {
    if (stays.peek() !== null) stays.value = null;
    failed.value = "";
    return;
  }
  const n = session();
  try {
    const list = (await api<MeStay[] | null>("GET", "api/v1/me/stays")) || [];
    if (!stillSession(n)) return;
    stays.value = list;
    failed.value = "";
  } catch (e) {
    if (stillSession(n)) failed.value = (e as Error).message;
  }
}

/** forgetStays forgets the stays at a sign-out. */
export function forgetStays(): void {
  stays.value = null;
  failed.value = "";
}

/** The stays that are not over, soonest first: the coming ones, which the home screen tells the first of. */
export function coming(list: MeStay[] | null): MeStay[] {
  return (list || []).filter((s) => s.state === "coming").sort((a, b) => Date.parse(a.starts_at || "") - Date.parse(b.starts_at || ""));
}

/** The order the stays' card lists: the current ones, the coming ones soonest first, the past ones last first. */
export function ordered(list: MeStay[]): MeStay[] {
  const at = (s: MeStay) => Date.parse(s.starts_at || s.ends_at || "") || 0;
  const rank = { current: 0, coming: 1, past: 2 };
  return [...list].sort((a, b) => rank[a.state] - rank[b.state] || (a.state === "past" ? at(b) - at(a) : at(a) - at(b)));
}
