// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/units/index.tsx
 *
 * The heating units as a part (AP HeatSource v1.3, Block 6): the card drawn
 * into #units-slot, and their stream (stream.ts). The plain code calls
 * MassimoParts.units: app.js' syncUnits says whether who is in may see them,
 * and closeEvents closes their stream with the page's.
 */

import { mounter, register } from "../shared/region";
import { UnitsCard } from "./Card";
import { close, forget, sync } from "./stream";

const mount = mounter("units-slot", () => <UnitsCard />);

const unitsPart = {
  sync(allowed: boolean): void {
    mount();
    sync(allowed);
  },
  close,
};

/** What the plain code calls of the units. */
export type UnitsPart = typeof unitsPart;

register("units", unitsPart);

/** signedOut forgets the units of who was signed in (MassimoParts.signedOut). */
export function signedOut(): void {
  forget();
}
