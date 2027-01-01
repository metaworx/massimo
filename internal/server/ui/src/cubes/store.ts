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
import type { Device, Setting } from "../api";
import type { Outcome } from "../shared/action";
import { sharedReader } from "../shared/burst";
import { live, liveMap } from "../shared/live";
import { can, stillCube } from "../shared/me";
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
  if (!stillCube(n)) return; // after a sign-out, or limited meanwhile: nothing of it is kept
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

/**
 * What a proxy switch keeps beyond its part (ProxySwitch), by its key, a
 * Cube's serial or SERVER_PROXY: whether its question about turning the
 * proxy off is asked and the choice it names (useSetRow's held), and
 * how its last change went.
 */
export const proxyRows = liveMap(() => ({ asking: false, choice: true, said: null as Outcome | null }));

/** The key of the server-wide proxy switch in proxyRows; no serial is empty. */
export const SERVER_PROXY = "";

/** The setting proxy.enabled as GET /api/v1/settings gave it last, for a holder of settings; null until read. */
export const proxySetting = signal<Setting | null>(null);

/** loadProxySetting reads the setting proxy.enabled, with its fixed_by, for a holder of settings; a read that fails leaves the switch disabled as it was. */
export async function loadProxySetting(): Promise<void> {
  if (!can("settings") || !(can("cubes") || can("pair"))) return; // the Cubes card is the holder of cubes or pair's
  const n = session();
  try {
    const all = (await api<Record<string, Setting>>("GET", "api/v1/settings")) || {};
    if (stillSession(n)) proxySetting.value = all["proxy.enabled"] || null;
  } catch {
    // the switch stays as it was
  }
}

/** forgetProxy forgets what the switches kept of the user who was signed in. */
export function forgetProxy(): void {
  proxySetting.value = null;
  proxyRows.clear();
}
