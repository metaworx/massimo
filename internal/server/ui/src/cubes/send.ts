// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/cubes/send.ts
 *
 * What the Cubes' parts send: a change of a Cube's settings, a Cube
 * added, read again, its clock set, rebooted or removed. Each runs through the Cubes' action runner
 * (shared/action.ts): a reload of the page's data afterwards, so that the
 * header, the tiles and the Cubes follow, and the outcome under the list
 * or under Cube settings' panel.
 */

import type { ClockResult, Setting } from "../api";
import { actionRunner, type OkText } from "../shared/action";
import { cubePath } from "../shared/path";
import { isShown } from "../shared/pages";
import { session, stillSession } from "../shared/session";
import { proxySetting } from "./store";

/** The Cubes' runner: its message under the list, or under Cube settings' panel while that page is shown. */
const runner = actionRunner({
  bound: true, // an answer after a sign-out reloads nothing and says nothing
  where: () => $(isShown("cube") ? "cube-page-msg" : "cubes-msg"),
  reload: () => refresh(),
});

/** msg shows text in the Cubes' message line; no text hides it. */
export const msg = runner.say;

/** run sends a Cube's request with its message on success, a text or what makes it once the answer is in; the error names the Cube. */
function run(serial: string, fn: () => Promise<unknown>, ok: OkText): Promise<boolean> {
  return runner.run(fn, ok, (error) => t("cubes.failed", { serial, error }));
}

/** saveCube sends a change of a Cube's settings, the fields that differ (PUT). */
export function saveCube(serial: string, body: Record<string, unknown>): Promise<boolean> {
  return run(serial, () => api("PUT", cubePath(serial), body), t("cubes.saved", { serial }));
}

/**
 * addCube serves a found Cube (POST): as new, or with restore the
 * removed row of its serial that uuid names, with its history.
 */
export function addCube(serial: string, restore?: string): Promise<boolean> {
  const body = restore ? { serial, restore } : { serial };
  return run(serial, () => api("POST", "api/v1/cubes", body), t(restore ? "cubes.restored" : "cubes.added", { serial }));
}

/** rebootCube restarts a Cube, with the radiograms pending its question named (POST …/reboot). */
export function rebootCube(serial: string, pending: number): Promise<boolean> {
  return run(serial, () => api("POST", cubePath(serial) + "/reboot", { pending }), t("cubes.rebooted", { serial }));
}

/** refreshCube reads a Cube again at once by a new connection, nothing sent by radio (POST …/refresh). */
export function refreshCube(serial: string): Promise<boolean> {
  return run(serial, () => api("POST", cubePath(serial) + "/refresh", {}), t("cubes.refreshed", { serial }));
}

/**
 * setClocks sets a Cube's clock to the server's time, which the Cube then
 * sends to its devices by radio (POST …/clock; AP ClockWakeup v1.1,
 * Block 3): its message says the points the queue held it for, with the
 * budget the Cube last reported; a line the Cube did not take is a
 * failure.
 */
export function setClocks(serial: string): Promise<boolean> {
  let ok = "";
  return run(serial, async () => {
    const res = await api<ClockResult>("POST", cubePath(serial) + "/clock", {});
    if (res.accepted === false) throw new Error(t("cubes.clockNotTaken"));
    const text = t("cubes.clocksSet", { serial, estimate: res.estimate_pct });
    const duty = res.budget?.duty_cycle_pct, slots = res.budget?.free_memory_slots;
    ok = duty === undefined || slots === undefined ? text : t("result.budget", { text, duty, slots });
  }, () => ok);
}

/** removeCube stops serving a Cube (DELETE). */
export function removeCube(serial: string): Promise<boolean> {
  return run(serial, () => api("DELETE", cubePath(serial)), t("cubes.removed", { serial }));
}

/**
 * setServerProxy turns the setting proxy.enabled on or off, saved at once
 * (PUT /api/v1/settings; the proxy switch's row says how it went): the
 * answer's setting is what the switch shows, and the Cubes are read
 * again, which say which of them it stops. It throws the error of a
 * refusal, unless the user has signed out meanwhile.
 */
export async function setServerProxy(on: boolean): Promise<void> {
  const n = session();
  try {
    const all = (await api<Record<string, Setting>>("PUT", "api/v1/settings", { "proxy.enabled": on })) || {};
    if (!stillSession(n)) return;
    proxySetting.value = all["proxy.enabled"] || proxySetting.value;
    await loadCubes().catch(() => undefined); // taken: a failed read is the next poll's
  } catch (e) {
    if (stillSession(n)) throw e;
  }
}

/** setCubeProxy turns a Cube's own proxy switch on or off, saved at once (PUT proxy_enabled); the Cubes are read again, which show what stopped. It throws the error of a refusal, unless the user has signed out meanwhile. */
export async function setCubeProxy(serial: string, on: boolean): Promise<void> {
  const n = session();
  try {
    await api("PUT", cubePath(serial), { proxy_enabled: on });
    if (stillSession(n)) await loadCubes().catch(() => undefined); // taken: a failed read is the next poll's
  } catch (e) {
    if (stillSession(n)) throw e;
  }
}
