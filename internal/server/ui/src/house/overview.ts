// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/overview.ts
 *
 * Each Cube's rooms with their values (GET …/config), as the pages Week
 * programmes and Room settings show them (AP HouseSettings, Blocks 6 and 7): read
 * when a page draws the Cube, and again once something says a value may have
 * changed (an event of the Cube, a run over, a resync), while such a page is
 * shown and at no other time. A Cube is read once at a time, and once more
 * where something came meanwhile, so that an older answer never draws over
 * a newer; a sign-out forgets all of it. The rooms of a run over are
 * awaited until a read asked after its end has answered.
 */

import { useEffect } from "preact/hooks";
import type { ConfigOverview } from "../api";
import { burstReader } from "../shared/burst";
import { liveMap } from "../shared/live";
import { cubelessOf, stillCube } from "../shared/me";
import { isShown } from "../shared/pages";
import { cubePath } from "../shared/path";
import { onRunEnd } from "../shared/runs";
import { session } from "../shared/session";
import { settle } from "./weeks";

/** The pages' views (chrome/pages.ts), Week programmes and Room settings, which both show the answers. */
export const VIEW = "programmes";
export const SETTINGS_VIEW = "roomsettings";

/** onPage says whether a page with the foot of the runs is shown. */
export const onPage = () => isShown(VIEW) || isShown(SETTINGS_VIEW);

/** What is known of a Cube: the answer last read, why the last read failed, how often it was made stale, the runs seen to end and the rooms of them not read since. */
const entries = liveMap(() => ({ data: null as ConfigOverview | null, error: "", stamp: 0, ends: 0, awaited: [] as number[] }));

const readers = new Map<string, () => void>();

/** The Cubes read this session. */
const known = new Set<string>();

function readerOf(serial: string): () => void {
  let reader = readers.get(serial);
  if (!reader) {
    const ask = burstReader(async () => {
      if (cubelessOf()) return;
      const n = session();
      const ends = entries.of(serial).ends;
      try {
        const data = await api<ConfigOverview>("GET", cubePath(serial) + "/config");
        if (!stillCube(n)) return;
        entries.of(serial).data = data;
        entries.of(serial).error = "";
        if (entries.of(serial).ends === ends) entries.of(serial).awaited = [];
        settle(serial, data);
      } catch (e) {
        if (stillCube(n)) entries.of(serial).error = (e as Error).message;
      }
    }, onPage);
    readers.set(serial, reader = () => ask(serial));
  }
  return reader;
}

/** overviewOf is what is known of a Cube. */
export function overviewOf(serial: string): { data: ConfigOverview | null; error: string; awaited: number[] } {
  return entries.of(serial);
}

/** Reader reads a Cube where the page draws it, and again once it was made stale. */
export function Reader({ serial }: { serial: string }) {
  const { stamp } = entries.of(serial);
  // biome-ignore lint/correctness/useExhaustiveDependencies: stamp says that the read is stale
  useEffect(() => {
    known.add(serial);
    readerOf(serial)();
  }, [serial, stamp]);
  return null;
}

/** stale says that the Cube's values may have changed; without one named, every Cube's. */
export function stale(serial?: string): void {
  for (const s of serial ? [serial] : known) entries.of(s).stamp++;
}

/** forgetOverviews forgets every answer, at a sign-out. */
export function forgetOverviews(): void {
  known.clear();
  readers.clear();
  entries.clear();
}

onRunEnd((serial, run) => {
  const entry = entries.of(serial);
  entry.ends++;
  entry.awaited = [...new Set([...entry.awaited, ...(run.rooms || []).map((r) => r.room_id)])];
  stale(serial);
});
