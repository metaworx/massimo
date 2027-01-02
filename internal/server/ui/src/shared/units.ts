// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/units.ts
 *
 * The heating units as the page holds them (AP HeatSource v1.3, Block 6): the
 * list of GET /api/v1/units, kept current by the units' stream
 * (ui/src/units/stream.ts), which alone writes it, whole. It is here because
 * another region may draw from it, and a region imports no other.
 */

import { signal } from "@preact/signals";
import type { Unit } from "../api";

/** The units, in the server's order; none where the page reads none. */
export const units = signal<Unit[]>([]);
