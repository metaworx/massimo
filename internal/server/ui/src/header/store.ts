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
import { can } from "../shared/me";
import { session, stillSession } from "../shared/session";

/** The search for Cubes on the LAN, while it runs (discoverCubes). */
export const discovery = live({ running: false });

/** The certificate the server serves, from GET /healthz's tls; null without TLS (renderTLS). */
export const cert = signal<CertStatus | null>(null);

/** Whether the page runs in the app, which pinned the certificate's fingerprint when the server was added (renderTLS). */
export const pinned = signal(false);

/** The apartments the Cube choice lists after the Cubes, for a holder of apartments (GET /api/v1/apartments), as the last read gave them. */
export const apartments = signal<Apartment[]>([]);

/**
 * loadApartments reads the apartments for the choice each time it opens
 * (Choice.tsx) and where the page restores an apartment (app.js init), not
 * with the poll, which reads the Cubes and the rooms alone; a holder without apartments reads none and has
 * none listed, and an apartment the page has chosen takes the name the list
 * gives it. A read that fails leaves the list as it was, and an answer after
 * a sign-out is dropped.
 */
export async function loadApartments(): Promise<void> {
  if (!can("apartments") || !can("read")) {
    if (apartments.value.length) apartments.value = [];
    return;
  }
  const n = session();
  const list = (await api<Apartment[] | null>("GET", "api/v1/apartments")) || [];
  if (!stillSession(n)) return;
  apartments.value = list;
  const chosen = state.apt && list.find((a) => a.uid === state.apt?.uid);
  if (chosen) setApartmentName(chosen.name || chosen.key);
}

/** forgetApartments forgets the list at a sign-out. */
export function forgetApartments(): void {
  apartments.value = [];
}
