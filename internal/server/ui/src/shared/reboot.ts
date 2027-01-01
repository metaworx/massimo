// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/reboot.ts
 *
 * The question before a Cube's reboot, the same wherever it is offered: in
 * the Cube's ⋯ and beside a run whose Cube sends nothing on.
 */

import type { Cube } from "../api";
import { fmtShortTime } from "./time";

/**
 * rebootQuestion is Reboot's question: what a restart costs, the Cube gone
 * for a minute and its rooms refusing commands for a while, the radiograms
 * pending now and as of when, and for a Cube busy with another client that
 * the client may take it back.
 */
export function rebootQuestion(c: Cube): string {
  const n = c.pending_radiograms || 0;
  const parts = [t("cubes.rebootConfirm", { serial: c.serial })];
  if (n > 0) {
    const at = Date.parse(c.budget?.updated_at || "");
    parts.push(tn("cubes.rebootPending", n, { time: isNaN(at) ? "–" : fmtShortTime(at) }));
  }
  if (linkState(c) === "busy") parts.push(t("cubes.rebootBusy"));
  return parts.join(" ");
}
