// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/filterbar.tsx
 *
 * The head of a page of the house-wide settings (AP HouseSettings, D15-A):
 * all Cubes or one, and only what differs. Where the page follows one Cube
 * (cubes_loaded "one") there are no all Cubes and no choice of one: the
 * page shows the header's.
 */

import { useLook } from "../shared/look";
import { orderedCubes } from "../shared/order";
import { oneCube } from "../shared/runs";
import { shownCube } from "./view";

/** What a page shows: one Cube by its serial number, "" for all, and whether only the differences. */
export interface Filter {
  cube: string;
  differing: boolean;
}

/** cubesShown are the serial numbers of the Cubes a page shows. */
export function cubesShown(filter: Filter): string[] {
  if (oneCube.value) return shownCube() ? [shownCube()] : [];
  const all = orderedCubes().map((c) => c.serial).filter(Boolean);
  return filter.cube && all.includes(filter.cube) ? [filter.cube] : all;
}

/** FilterBar is a page's head, only its words for only the differences, set told of each change. */
export function FilterBar({ filter, only, set }: { filter: Filter; only: string; set: (next: Filter) => void }) {
  useLook();
  return (
    <div class="house-filters">
      {!oneCube.value && state.cubes.filter((c) => c.serial).length > 1 && (
        <label class="house-filter">
          <span>{t("house.cubeFilter")}</span>
          <select name="cube" value={filter.cube} onChange={(ev) => set({ ...filter, cube: ev.currentTarget.value })}>
            <option value="">{t("house.allCubes")}</option>
            {orderedCubes().filter((c) => c.serial).map((c) => <option key={c.serial} value={c.serial}>{cubeName(c.serial)}</option>)}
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
