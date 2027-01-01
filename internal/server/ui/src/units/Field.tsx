// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/units/Field.tsx
 *
 * One field of a heating unit (AP HeatSource v1.3, Block 6): its label and
 * its value. A fault field that is true stands in the warning's style, but
 * only while the unit is available and connected: older, it is plain.
 */

import type { Unit, UnitField } from "../api";
import { Mark } from "../shared/icon";
import { shownValue } from "./value";

/** Field is a field's row; stale says that the unit is greyed. */
export function Field({ u, f, stale }: { u: Unit; f: UnitField; stale: boolean }) {
  const v = u.values[f.key];
  const fault = f.role === "fault" && v === true && !stale;
  return (
    <div class="field unit-field" data-field={f.key}>
      <span class="field-label"><bdi>{f.label}</bdi></span>
      <span class={fault ? "unit-value warn-text" : "unit-value"}>
        {fault && <Mark state="warn" />}
        <bdi>{shownValue(f, v)}</bdi>
      </span>
    </div>
  );
}
