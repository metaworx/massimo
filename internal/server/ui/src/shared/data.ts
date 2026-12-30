// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/data.ts
 *
 * The page's data as signals (AP UiParts, Block 15, D123-A): app.js'
 * state and theme.js' themeState stay the plain objects the plain
 * scripts read and write, and their fields become signals underneath as
 * parts.js loads, before init runs. A plain write is an assignment, as
 * before, and a part that reads a field in its drawing is drawn again
 * when it is written: one place writes each collection, and nothing tells
 * a part besides. A collection is written whole, never in place
 * (TestStateWrittenWhole); the settings are a live object, a signal per
 * setting, written by key. This file is imported first by index.ts.
 */

import { signal } from "@preact/signals";
import { adopt } from "./adopt";
import { live } from "./live";
import type { Device } from "../api";
import { me } from "./me";

// The settings in effect, a signal per setting: app.js writes them by key
// (loadSettings, setSetting); the field holds that one live object, and
// the overrides kept for this device alone beside it (storeDeviceOverrides).
state.settings = live({ ...state.settings });
adopt(state, ["device"]);
// Who is in: state.me is shared/me.ts' signal me underneath, so that
// applyCaps' write and a sign-out's clearing are the parts' at once.
me.value = state.me;
Object.defineProperty(state, "me", { enumerable: true, configurable: true, get: () => me.value, set: (v) => { me.value = v; } });
// The Cubes the server serves and those found on the network, the Cube
// chosen, each Cube's daylight-saving rules, and the server's state: the
// loads of app.js and the stream write them (loadCubes, selectCube,
// addFound, loadTimeZone, serverReached, checkVersion).
adopt(state, ["cubes", "cubesLoaded", "found", "serial", "apt", "tz", "serverDown", "cannotSign", "newVersion"]);
// What was read of each view, a Cube or an apartment (app.js, "the Cubes' data"): the map, written
// whole as a Cube is added or forgotten, and whose rooms the page shows.
// A Cube's record has a signal for its rooms, its devices in no room and
// whether it was read, so that a Cube's load draws again what reads that
// Cube alone. Each room is a live item, a signal per field: a state event
// writes a room's devices (updateDevice), so that its tile alone is drawn
// again, and a load writes the list whole, each room made live as it
// comes.
const madeLive = new WeakSet<object>();
const liveRoom = (r: PageRoom): PageRoom => {
  if (madeLive.has(r)) return r;
  const l = live<PageRoom>({ ...r, vwt: r.vwt ?? null, stale: r.stale }); // every field a state event writes
  madeLive.add(l);
  return l;
};
makeCubeData = () => {
  const rooms = signal<PageRoom[]>([]);
  const rest = live({ unlisted: [] as Device[], loaded: false, old: false, failed: "" });
  return Object.defineProperties({ stale: false }, {
    rooms: { enumerable: true, get: () => rooms.value, set: (v: PageRoom[]) => { rooms.value = v.map(liveRoom); } },
    unlisted: { enumerable: true, get: () => rest.unlisted, set: (v: Device[]) => { rest.unlisted = v; } },
    loaded: { enumerable: true, get: () => rest.loaded, set: (v: boolean) => { rest.loaded = v; } },
    old: { enumerable: true, get: () => rest.old, set: (v: boolean) => { rest.old = v; } },
    failed: { enumerable: true, get: () => rest.failed, set: (v: string) => { rest.failed = v; } },
  }) as CubeData;
};
adopt(state, ["data"]);

// The user's colour schemes, the editor's draft and the scheme it started
// from (theme.js themeState), each written whole.
adopt(themeState, ["custom", "draft", "base"]);
