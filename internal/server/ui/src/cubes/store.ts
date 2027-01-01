// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/cubes/store.ts
 *
 * What the Cubes' parts are drawn from beside the page's state.cubes and
 * state.found, signals underneath (shared/data.ts): where they are drawn,
 * what is kept per Cube and per fold, and the devices loaded for the
 * hide choice.
 */

import { signal } from "@preact/signals";
import type { Device } from "../api";
import { sharedReader } from "../shared/burst";
import { live, liveMap } from "../shared/live";
import { cubePath } from "../shared/path";
import { session, stillSession } from "../shared/session";
import { loadCubeRooms, loadPairing } from "./flow";

/**
 * Where the Cubes' panels are drawn: System settings → Cubes, or Cube
 * settings, one Cube's alone; a panel is in one place at a time,
 * as its ids are its serial's.
 */
export const place = signal<"list" | "page">("list");

/** What a Cube's panel keeps across its being drawn in another place: open, in System settings' list. */
export const cubeUI = liveMap(() => ({ open: false, hide: "", window: "60" }));

/** The found Cubes' fold and its lines for the settings file, open or not (showFound opens the first). */
export const folds = live({ found: false, lines: false });

/** Per serial, the Cube's visible devices, for the hide choice; loaded when its panel opens. */
export const devices = signal<Record<string, Device[]>>({});

/** deviceOf is a device of any Cube's list loaded, by its radio address, for the names in the hidden list. */
export function deviceOf(rf: string): Device | undefined {
  for (const list of Object.values(devices.value)) {
    const d = list.find((x) => x.rf_address === rf);
    if (d) return d;
  }
  return undefined;
}

/** readDevices reads a Cube's visible devices for the hide choice; none on an error. */
async function readDevices(serial: string): Promise<void> {
  const n = session();
  let list: Device[] = [];
  try {
    list = (await api<Device[]>("GET", cubePath(serial) + "/devices?devices=real")) || [];
  } catch {
    list = [];
  }
  if (!stillSession(n)) return; // an answer after a sign-out: nothing of it for the next user
  devices.value = { ...devices.value, [serial]: list };
}

/** The reader of the Cubes' devices, by their serials: a panel that has none yet takes the read under way (panelLoads). */
const devicesReader = sharedReader(readDevices);

/** loadDevices reads a Cube's visible devices anew, for the hide choice. */
export function loadDevices(serial: string): Promise<void> {
  return devicesReader.fresh(serial);
}

/**
 * openPanel opens a Cube's panel in System settings' list for what an item
 * of its ⋯ shows in its body, loading what it shows as a click on its head
 * does (panelLoads); one that is open stays as it is.
 */
export function openPanel(serial: string): void {
  const ui = cubeUI.of(serial);
  if (ui.open) return;
  ui.open = true;
  panelLoads(serial);
}

/**
 * panelLoads are what a panel loads when it is opened or shown: its
 * devices where not yet loaded, a read of them under way taken, its
 * pairing, and the rooms its pairing offers (flow.ts).
 */
export function panelLoads(serial: string): void {
  if (!devices.value[serial]) devicesReader.take(serial);
  loadPairing(serial);
  loadCubeRooms(serial);
}
