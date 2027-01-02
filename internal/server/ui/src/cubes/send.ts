// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/cubes/send.ts
 *
 * What the Cubes' parts send: a change of a Cube's settings, a Cube
 * added, read again, searched for, its clock set, its time-zone rules corrected,
 * rebooted or removed. Each runs through the Cubes' action runner
 * (shared/action.ts): a reload of the page's data afterwards, so that the
 * header, the tiles and the Cubes follow, and the outcome under the list
 * or under Cube settings' panel.
 */

import type { ClockResult, Cube, Discovery, FoundCube, Setting, ZoneRulesResult } from "../api";
import { hostPort } from "../model/cube";
import { shiftText } from "../model/zone";
import { actionRunner, Cancelled, type OkText } from "../shared/action";
import { cubePath } from "../shared/path";
import { isShown } from "../shared/pages";
import { session, stillSession } from "../shared/session";
import { proxySetting } from "./store";

/** The Cubes' runner: its message under the list, under Cube settings' panel while that page is shown, or on Home's message line (Search again of a card). */
const runner = actionRunner({
  bound: true, // an answer after a sign-out reloads nothing and says nothing
  where: () => $(isShown("cube") ? "cube-page-msg" : isShown("tiles") ? "message" : "cubes-msg"),
  reload: () => refresh(),
});

/** msg shows text in the Cubes' message line; no text hides it. */
export const msg = runner.say;

/** named is the last outcome said with its Cube's name in front, being of another than Cube settings shows. */
let named = { serial: "", text: "" };

/**
 * speaksOf reports whether Cube settings' message line holds an outcome of
 * the Cube serial said while another was shown, which a choice of that
 * Cube keeps.
 */
export function speaksOf(serial: string): boolean {
  const el = $("cube-page-msg");
  return !!el && named.serial === serial && !!named.text && !el.classList.contains("hidden") && !!el.textContent?.includes(named.text);
}

/**
 * run sends a Cube's request with its message on success, a text or what
 * makes it once the answer is in; the error names the Cube. Under Cube
 * settings of another of several Cubes, either has the Cube's name in front.
 */
function run(serial: string, fn: () => Promise<unknown>, ok: OkText): Promise<boolean> {
  const cube = state.cubes.find((c) => c.serial === serial)?.name || serial; // before the request, which may remove it
  const said = (text: string): string => {
    if (!isShown("cube") || serial === state.serial || state.cubes.length < 2) return text;
    named = { serial, text: t("result.elsewhereCube", { cube, text }) };
    return named.text;
  };
  return runner.run(fn, () => said(typeof ok === "function" ? ok() : ok), (error) => said(t("cubes.failed", { serial, error })));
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
 * searchWait is how long Search again waits for the Cube to connect after
 * the search: a little over one dial, which may take 10 s (holdDialer,
 * internal/cubelan/hold.go) and which the search does not cut short, so that
 * the dial the search asks for may only start once the one in flight ends.
 * searchPause is the time between two looks.
 */
const searchWait = 12000;
const searchPause = 1000;

/**
 * searchOutcome says what came of a search for a Cube that is still not
 * connected: found at another address than its fixed one, its connection
 * held (no new one is made), or whether it answered the search; after that
 * the server's sentence of its link, where it has one.
 */
function searchOutcome(c: Cube, hit: FoundCube | undefined): string {
  const serial = c.serial;
  const f = c.found_elsewhere;
  if (f) return t("cubes.searchElsewhere", { serial, found: f.address, configured: f.configured });
  const answer = hit ? t("cubes.searchAt", { address: hit.address }) : t("cubes.searchNoAnswer");
  if (linkState(c) === "held") return [t("cubes.searchHeld", { serial }), linkText(c), answer].join(" ");
  const said = hit ? t("cubes.searchAnswered", { serial, address: hit.address }) : t("cubes.searchMissed", { serial });
  return [said, linkText(c)].filter(Boolean).join(" ");
}

/**
 * searchCube searches the LAN (POST …/discover), after which the server
 * dials every Cube that is not connected, and says what came of it for this
 * one: connected, or what searchOutcome says. It looks at the list until the
 * Cube is connected, for searchWait at most, and not beyond the first look
 * for a held connection that the search left where it was. A look that fails
 * is looked again; where the last one failed too, its error is said. A Cube
 * that is served no more, removed meanwhile, ends the search with nothing
 * said (Cancelled).
 */
export function searchCube(serial: string): Promise<boolean> {
  const served = () => state.cubes.find((c) => c.serial === serial);
  const failed = (e: unknown) => new Error(t("cubes.failed", { serial, error: (e as Error).message }));
  return runner.run(
    async () => {
      const n = session();
      const before = hostPort(served()?.address).host;
      let res: Discovery | null;
      try {
        res = await api<Discovery | null>("POST", "api/v1/cubes/discover");
      } catch (e) {
        throw failed(e);
      }
      const hit = res?.found?.find((f) => f.serial === serial);
      const until = Date.now() + searchWait;
      for (;;) {
        if (!stillSession(n)) return;
        let error: unknown = null;
        try {
          await loadCubes();
        } catch (e) {
          error = e;
        }
        if (!stillSession(n)) return;
        const last = Date.now() >= until;
        if (error) {
          if (last) throw failed(error);
        } else {
          const c = served();
          if (!c) throw new Cancelled();
          if (c.connected) return;
          const held = linkState(c) === "held" && (!hit || hit.address === before);
          if (held || last) throw new Error(searchOutcome(c, hit));
        }
        await new Promise((done) => setTimeout(done, searchPause));
      }
    },
    t("cubes.searchConnected", { serial }),
    (error) => error,
  );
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

/**
 * correctRules gives a Cube the time-zone rules of the server's zone (POST
 * …/time-zone; AP Apartments v1.6, D75-A): its message says the Cube took
 * them and, where its clock moves by them at once, that the clocks are to
 * be set too; a line the Cube did not take is a failure.
 */
export function correctRules(serial: string): Promise<boolean> {
  let ok = "";
  return run(serial, async () => {
    const res = await api<ZoneRulesResult>("POST", cubePath(serial) + "/time-zone");
    if (res.accepted === false) throw new Error(t("cubes.rulesNotTaken"));
    const text = t("cubes.rulesTaken", { serial, zone: res.time_zone });
    ok = res.shift_s ? text + " " + t("cubes.rulesShift", { by: shiftText(res.shift_s) }) : text;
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
