// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/header/store.ts
 *
 * What the header's parts are drawn from beside the page's state.cubes,
 * state.found and state.serial, signals underneath (shared/data.ts): the
 * search for Cubes under way, and the certificate the server serves, with
 * whether the app pinned it. The Cube chosen is the model's (chosenCube
 * of model/cube.tsx).
 */

import { signal } from "@preact/signals";
import type { Apartment, CertStatus } from "../api";
import { live } from "../shared/live";
import { can, scopeOf } from "../shared/me";
import { session, stillSession } from "../shared/session";

/** The search for Cubes on the LAN, while it runs (discoverCubes). */
export const discovery = live({ running: false });

/** The certificate the server serves, from GET /healthz's tls; null without TLS (renderTLS). */
export const cert = signal<CertStatus | null>(null);

/** Whether the page runs in the app, which pinned the certificate's fingerprint when the server was added (renderTLS). */
export const pinned = signal(false);

/** What the Cube choice needs of an apartment: its uid, its key and its name. */
export type Listed = Pick<Apartment, "uid" | "key" | "name">;

/**
 * The apartments the Cube choice lists after the Cubes: for a holder of
 * apartments those of GET /api/v1/apartments, as the last read gave them; for
 * a user bounded by a stay or by its maker (AP Apartments v1.4, Block 9) those
 * of me.scope, its own alone.
 */
export const apartments = signal<Listed[]>([]);

/** listed is the apartments the Cube choice lists now: a bounded user's own, as who is in says them, else the last read's. */
export function listed(): Listed[] {
  const own = scopeOf();
  return own ? own.map((a) => ({ uid: a.uid, key: a.key, name: a.name })) : apartments.value;
}

/**
 * loadApartments gives the Cube choice its apartments, each time it opens
 * (Choice.tsx) and where the page restores an apartment (app.js init), not
 * with the poll, which reads the Cubes and the rooms alone. A user whose
 * scope bounds it (me.scope) is given its own apartments from who is in and
 * asks nothing: GET /api/v1/apartments is a holder of apartments' route, and
 * no other user calls it. A holder of apartments reads them all; any other
 * has none listed. An apartment the page has chosen takes the name the list
 * gives it. A read that fails leaves the list as it was, and an answer after
 * a sign-out is dropped.
 */
export async function loadApartments(): Promise<void> {
  const own = scopeOf();
  if (!can("read") || (!own && !can("apartments"))) {
    if (apartments.value.length) apartments.value = [];
    return;
  }
  let list: Listed[];
  if (own) {
    list = listed();
  } else {
    const n = session();
    list = (await api<Apartment[] | null>("GET", "api/v1/apartments")) || [];
    if (!stillSession(n)) return;
  }
  apartments.value = list;
  const chosen = state.apt && list.find((a) => a.uid === state.apt?.uid);
  if (chosen) setApartmentName(chosen.name || chosen.key);
}

/** forgetApartments forgets the list at a sign-out. */
export function forgetApartments(): void {
  apartments.value = [];
}
