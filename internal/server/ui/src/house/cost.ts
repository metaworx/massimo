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

import { useEffect, useState } from "preact/hooks";
import type { ConfigPlan } from "../api";
import { cubePath } from "../shared/path";
import { session, stillSession } from "../shared/session";
import { runOf } from "./store";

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

/** planRun asks what the request would send to the Cube; nothing is sent. */
export function planRun(serial: string, request: RunRequest): Promise<ConfigPlan> {
  return api<ConfigPlan>("POST", cubePath(serial) + "/config/plan", request);
}

/** usedPct is the share of the hour's budget the Cube last reported, by its run where that is newer than its list; undefined where it never did. */
export function usedPct(serial: string): number | undefined {
  const budgets = [runOf(serial)?.budget, state.cubes.find((c) => c.serial === serial)?.budget]
    .filter((b) => b && !b.updated_at.startsWith("0001"))
    .sort((a, b) => Date.parse(b?.updated_at || "") - Date.parse(a?.updated_at || ""));
  return budgets[0]?.duty_cycle_pct;
}

/** What a part knows of a plan: the plan, or why there is none; neither while it is asked for. */
export interface Planned {
  plan: ConfigPlan | null;
  error: string;
}

/**
 * usePlan is the plan of request on the Cube, asked again where the
 * request or again changes; none for no request.
 */
export function usePlan(serial: string, request: RunRequest | null, again: string | number = ""): Planned {
  const [planned, set] = useState<Planned>({ plan: null, error: "" });
  const key = request ? serial + " " + JSON.stringify(request) + " " + again : "";
  // biome-ignore lint/correctness/useExhaustiveDependencies: key holds serial, request and again
  useEffect(() => {
    set({ plan: null, error: "" });
    if (!request) return;
    let over = false;
    const n = session();
    planRun(serial, request).then(
      (plan) => {
        if (!over && stillSession(n)) set({ plan, error: "" });
      },
      (e: Error) => {
        if (!over && stillSession(n)) set({ plan: null, error: e.message });
      },
    );
    return () => {
      over = true;
    };
  }, [key]);
  return planned;
}
