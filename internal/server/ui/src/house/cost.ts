// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/cost.ts
 *
 * What a run would send and cost, which the server says (POST
 * …/config/plan): the page estimates nothing of its own. The request of a
 * plan and of a run, the share of the hour's radio budget a Cube has used,
 * and the plan of a request as a part follows it.
 */

import { useEffect, useRef, useState } from "preact/hooks";
import type { ConfigPlan } from "../api";
import { liveMap } from "../shared/live";
import { cubePath } from "../shared/path";
import { session, stillSession } from "../shared/session";
import { isLive, runOf } from "./store";

/** The share of the hour's budget a run never passes, until a plan or a run says its own. */
export const CEILING = 70;

/** One change of a plan: the values set on a room, or with rf_address on one device of it. */
export interface RunChange {
  room_id: number;
  rf_address?: string;
  set: Record<string, unknown>;
}

/** The body of a plan and of a run: changes, or a retry or an undo of the run held. */
export type RunRequest = { changes: RunChange[] } | { of: string; action: "retry" | "undo"; room_id?: number };

/** The longest request of a plan or a run the server reads (config_plan.go maxConfigRunBody). */
const MAX_BODY = 1 << 16;

/** planRun asks what the request would send to the Cube; nothing is sent. A request the server would not read is refused here, in words. */
export function planRun(serial: string, request: RunRequest): Promise<ConfigPlan> {
  if (new TextEncoder().encode(JSON.stringify(request)).length > MAX_BODY) return Promise.reject(new Error(t("house.tooLarge")));
  return api<ConfigPlan>("POST", cubePath(serial) + "/config/plan", request);
}

/** usedPct is the share of the hour's budget the Cube last reported, by its run where that is newer than its list; undefined where it never did. */
export function usedPct(serial: string): number | undefined {
  const budgets = [runOf(serial)?.budget, state.cubes.find((c) => c.serial === serial)?.budget]
    .filter((b) => b && !b.updated_at.startsWith("0001"))
    .sort((a, b) => Date.parse(b?.updated_at || "") - Date.parse(a?.updated_at || ""));
  return budgets[0]?.duty_cycle_pct;
}

/** What a part knows of a plan: the plan, or why there is none, with the refusal's code; neither while it is first asked for. */
export interface Planned {
  plan: ConfigPlan | null;
  error: string;
  code?: string;
}

/** refusalOf is a failed plan's answer. */
function refusalOf(e: Error & { code?: string }): Planned {
  return { plan: null, error: e.message, code: e.code };
}

/**
 * usePlan is the plan of request on the Cube, asked again where the
 * request or again changes; the last one stays until the next has come,
 * unless the request is another. None for no request.
 */
export function usePlan(serial: string, request: RunRequest | null, again: string | number = ""): Planned {
  const [planned, set] = useState<Planned>({ plan: null, error: "" });
  const of = request ? serial + " " + JSON.stringify(request) : "";
  const shown = useRef("");
  // biome-ignore lint/correctness/useExhaustiveDependencies: of holds serial and request
  useEffect(() => {
    if (shown.current !== of) set({ plan: null, error: "" });
    shown.current = of;
    if (!request) return;
    let over = false;
    const n = session();
    planRun(serial, request).then(
      (plan) => {
        if (!over && stillSession(n)) set({ plan, error: "" });
      },
      (e: Error) => {
        if (!over && stillSession(n)) set(refusalOf(e));
      },
    );
    return () => {
      over = true;
    };
  }, [of, again]);
  return planned;
}

/** How long a Cube's choices rest before their plan is asked. */
const PAUSE_MS = 300;

/** Per Cube, how often its shared plan was made stale: by new values, a stream that lost events, or a press to ask again. */
const stale = liveMap(() => ({ n: 0 }));

/** replan has the Cube's shared plan asked again; without one named, every Cube's. */
export function replan(serial?: string): void {
  for (const s of serial ? [serial] : state.cubes.map((c) => c.serial)) stale.of(s).n++;
}

/** Per Cube, the one plan of its choices, which the strip and the foot both show. */
const shared = liveMap(() => ({ plan: null as ConfigPlan | null, error: "", asked: "" }));
const timers = new Map<string, number>();

/**
 * useSharedPlan is the plan of the Cube's choices, one for all that show
 * it: asked after a short pause in the choosing, and again once a run of
 * the Cube ended or its values changed (replan), the figures there staying
 * until the next have come.
 */
export function useSharedPlan(serial: string, request: RunRequest | null): Planned {
  const entry = shared.of(serial);
  const run = runOf(serial);
  const of = request ? [JSON.stringify(request), stale.of(serial).n, run?.id, isLive(run)].join() : "";
  // biome-ignore lint/correctness/useExhaustiveDependencies: of holds the request and what it was asked after
  useEffect(() => {
    if (entry.asked === of) return;
    entry.asked = of;
    window.clearTimeout(timers.get(serial));
    if (!request) {
      entry.plan = null;
      entry.error = "";
      return;
    }
    const n = session();
    timers.set(serial, window.setTimeout(() => {
      const current = () => stillSession(n) && shared.of(serial).asked === of;
      planRun(serial, request).then(
        (plan) => {
          if (!current()) return;
          entry.plan = plan;
          entry.error = "";
        },
        (e: Error) => {
          if (!current()) return;
          entry.plan = null;
          entry.error = e.message;
        },
      );
    }, PAUSE_MS));
  }, [serial, of]);
  return { plan: of ? entry.plan : null, error: of ? entry.error : "" };
}

/** forgetPlans forgets the shared plans, at a sign-out. */
export function forgetPlans(): void {
  for (const t of timers.values()) window.clearTimeout(t);
  timers.clear();
  shared.clear();
  stale.clear();
}
