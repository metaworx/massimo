// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/filterbar.tsx
 *
 * The head of a page of the house-wide settings (AP HouseSettings, D15-A):
 * all Cubes or one, and only what differs. Where the page follows one Cube
 * (cubes_loaded "one") there are no all Cubes: the choice is of the one the
 * page shows (view.ts).
 */

import { useLook } from "../shared/look";
import { orderedCubes } from "../shared/order";
import { oneCube } from "../shared/runs";
import { chooseCube, shownCube } from "./view";

/** What a page shows: one Cube by its serial number, "" for all, and whether only the differences. */
export interface Filter {
  cube: string;
  differing: boolean;
}

/** cubesShown are the serial numbers of the Cubes a page shows. */
export function cubesShown(filter: Filter): string[] {
  // none before the Cubes are listed: an address may name another than the one seen last (app.js's loadCubes)
  if (oneCube.value) return state.cubes.length && shownCube() ? [shownCube()] : [];
  const all = orderedCubes().map((c) => c.serial).filter(Boolean);
  return filter.cube && all.includes(filter.cube) ? [filter.cube] : all;
}

/** FilterBar is a page's head, only its words for only the differences, set told of each change. */
export function FilterBar({ filter, only, set }: { filter: Filter; only: string; set: (next: Filter) => void }) {
  useLook();
  const one = oneCube.value;
  const cubes = orderedCubes().filter((c) => c.serial);
  return (
    <div class="house-filters">
      {cubes.length > 1 && (
        <label class="house-filter">
          <span>{t("house.cubeFilter")}</span>
          <select name="cube" value={one ? shownCube() : filter.cube} onChange={(ev) => {
            const cube = ev.currentTarget.value;
            if (one) chooseCube(cube);
            else set({ ...filter, cube });
          }}>
            {!one && <option value="">{t("house.allCubes")}</option>}
            {cubes.map((c) => <option key={c.serial} value={c.serial}>{cubeName(c.serial)}</option>)}
          </select>
        </label>
      )}
      <label class="house-filter">
        <input type="checkbox" name="differing" checked={filter.differing} onChange={(ev) => set({ ...filter, differing: ev.currentTarget.checked })} />
        <span>{only}</span>
      </label>
    </div>
  );
}
