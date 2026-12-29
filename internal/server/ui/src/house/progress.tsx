// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/progress.tsx
 *
 * The runs as they go and as they went, per Cube: its budget and how many
 * rooms are confirmed, each room with its state, Abort, which asks first
 * and says what stays, and once over, Retry per room with its values and
 * cost, and Undo with its cost. Closed, the runs go on; it opens again
 * from where they were started. A state is said as the server has it: a
 * room not confirmed may still have taken the change. A restore is shown
 * by its own view (backups/).
 */

import { useEffect, useRef, useState } from "preact/hooks";
import type { ConfigRun, RunState } from "../api";
import { Badge, Notice, StateLine } from "../shared/badge";
import { can } from "../shared/me";
import { busyProps, Question, useAsk, useBusy } from "../shared/question";
import { fmtWhen } from "../shared/time";
import { BudgetLine } from "./budget";
import { CEILING, type RunRequest, usedPct, usePlan } from "./cost";
import { changedSince } from "./selection";
import { abort, closeView, isLive, liveSerials, read, runOf, runs, send, type View } from "./store";
import { fieldName, STATE_KIND, valueText } from "./words";

/** How often the runs shown are read again: no event says a change of the budget alone. */
const POLL_MS = 5000;

/** The states of a room that a retry may still send. */
const RETRY = new Set<RunState>(["failed", "partial", "unconfirmed", "unknown", "unsent", "skipped"]);

type Room = NonNullable<ConfigRun["rooms"]>[number];

/** count is how many of rooms are in one of states. */
function count(rooms: Room[], ...states: RunState[]): number {
  return rooms.filter((r) => states.includes(r.state)).length;
}

/** headText is the line of a run: what it does and how many rooms are confirmed, with what went wrong once over. */
export function headText(run: ConfigRun, aborting: boolean): string {
  const rooms = run.rooms || [];
  const done = t("house.count", { ok: count(rooms, "confirmed"), n: rooms.length });
  if (isLive(run)) {
    const key = aborting ? "house.head.aborting" : run.state === "waiting" ? "house.head.waiting" : run.kind === "undo" ? "house.head.undoing" : "house.head.sending";
    return t(key) + " " + done;
  }
  const parts = [done];
  for (const [state, key] of [["unconfirmed", "house.tally.unconfirmed"], ["failed", "house.tally.failed"], ["unsent", "house.tally.unsent"], ["unknown", "house.tally.unknown"]] as const) {
    const n = count(rooms, state);
    if (n) parts.push(t(key, { n }));
  }
  const key = run.state === "aborted" ? "house.head.aborted" : run.state === "interrupted" ? "house.head.interrupted" : run.kind === "undo" ? "house.head.undone" : "house.head.done";
  return t(key) + " " + parts.join(", ");
}

/** whyLine says what a waiting run waits for, or why an interrupted one ended; "" for neither. */
function whyLine(run: ConfigRun): string {
  if (!run.why) return "";
  const why = t("log.runWhy." + run.why);
  if (run.state === "waiting") return t("house.waitsFor", { why });
  return run.state === "interrupted" ? t("house.why", { why }) : "";
}

/** values are what a room's run sets, each value once. */
function values(r: Room): string {
  return [...new Set(r.devices.flatMap((d) => d.changes.map((c) => fieldName(c.field) + " " + valueText(c.field, c.new))))].join("; ");
}

/**
 * Again is a Retry or an Undo of the run that is over: a button with its
 * cost, which the plan says, none where the plan has nothing to send; the
 * plan changed meanwhile is made again and said.
 */
function Again({ serial, request, stamp, cls, label }: {
  serial: string;
  request: Extract<RunRequest, { of: string }>;
  stamp: string;
  cls: string;
  label: (cost: number) => string;
}) {
  const [turn, setTurn] = useState(0);
  const [error, setError] = useState("");
  const { plan } = usePlan(serial, request, stamp + turn);
  const busy = useBusy();
  if (!plan) return error ? <StateLine text={error} ok={false} cls="small" role="alert" /> : null;
  const used = usedPct(serial) ?? plan.duty_cycle_pct;
  return (
    <div class="house-again">
      <button type="button" {...busyProps(cls, busy.busy)} onClick={() => busy.run(async () => {
        setError("");
        try {
          await send(serial, request, plan);
        } catch (e) {
          const changed = (e as Error & { code?: string }).code === "config_plan_changed";
          setError(changed ? t("house.review.replanned") : (e as Error).message);
          if (changed) setTurn((n) => n + 1);
        }
      })}>{label(plan.cost_pct)}</button>
      {used + plan.cost_pct > plan.ceiling_pct && <p class="muted small">{t("house.review.waits", { total: used + plan.cost_pct, n: plan.ceiling_pct })}</p>}
      {!!plan.changed?.length && <p class="muted small">{tn("house.leftAlone", plan.changed.length)}</p>}
      <StateLine text={error} ok={false} cls="small" role="alert" />
    </div>
  );
}

/**
 * AbortButton aborts the Cube's run, asked first, what stays said; aborted
 * is run once the server took it, done where it refused.
 */
export function AbortButton({ serial, done }: { serial: string; done?: (error: string) => void }) {
  const ask = useAsk<HTMLButtonElement>();
  return (
    <>
      <button ref={ask.ref} type="button" class="house-abort" disabled={ask.sending.busy} onClick={ask.ask}>{t("house.abort")}</button>
      {ask.asking && (
        <Question ask={ask} kind="warning" text={t("house.abortAsk", { cube: cubeName(serial) })} yes={t("house.abort")} onYes={async () => {
          let error = "";
          try {
            await abort(serial);
          } catch (e) {
            error = (e as Error).message;
          }
          ask.done(false);
          done?.(error);
        }} />
      )}
    </>
  );
}

/** CubePart is one Cube's run. */
function CubePart({ serial }: { serial: string }) {
  const run = runOf(serial);
  const name = cubeName(serial);
  const head = useRef<HTMLParagraphElement>(null);
  const [error, setError] = useState("");
  const live = isLive(run);
  const aborting = live && !!run?.id && runs.of(serial).aborting === run.id;
  if (!run || run.kind === "restore") {
    return (
      <section class="house-cube" aria-label={name}>
        <h4>{name}</h4>
        <p class="muted small">{t(run ? "house.restoreElsewhere" : "house.noRun")}</p>
      </section>
    );
  }
  const rooms = run.rooms || [];
  const why = whyLine(run);
  const manage = can("configure");
  const stamp = (run.id || "") + run.state;
  return (
    <section class="house-cube" aria-label={name}>
      <h4>{name}</h4>
      <BudgetLine name={name} used={usedPct(serial)} ceiling={run.ceiling_pct ?? CEILING} waits={run.state === "waiting" && run.why === "budget"} />
      <p ref={head} class="house-head" role="status" tabIndex={-1}>{headText(run, aborting)}</p>
      {why && <p class="small house-why">{why}</p>}
      {run.started && <p class="muted small">{t(run.by ? "restore.startedBy" : "restore.started", { when: fmtWhen(run.started), by: run.by || "" })}</p>}
      <ul class="house-rooms">
        {rooms.map((r) => {
          const room = roomOfCube(serial, r.room_id)?.name || String(r.room_id);
          const skipped = r.state === "skipped" && r.why ? t("log.runWhy." + r.why) : "";
          return (
            <li key={r.room_id} data-room={r.room_id}>
              <span class="house-room-name">{room}</span>
              <Badge kind={STATE_KIND[r.state]} text={t("house.state." + r.state)} />
              {skipped && <span class="muted small">{skipped}</span>}
              {!live && manage && run.id && RETRY.has(r.state) && (changedSince(serial, r)
                ? <span class="muted small house-changed">{t("house.changedSince")}</span>
                : <Again serial={serial} stamp={stamp} cls="house-retry" request={{ of: run.id, action: "retry", room_id: r.room_id }}
                  label={(cost) => t("house.retry", { room, values: values(r), cost })} />)}
            </li>
          );
        })}
      </ul>
      {aborting && <Notice text={t("house.aborting")} />}
      {live && run.state === "waiting" && run.why === "budget" && <p class="muted small">{t("house.budgetReturns")}</p>}
      <StateLine text={error} ok={false} cls="small" role="alert" />
      {live && manage && !aborting && (
        <div class="actions">
          <AbortButton serial={serial} done={(refused) => {
            setError(refused);
            head.current?.focus();
          }} />
        </div>
      )}
      {!live && manage && run.id && run.kind === "send" && (
        <Again serial={serial} stamp={stamp} cls="house-undo" request={{ of: run.id, action: "undo" }} label={(cost) => t("house.undo", { cost })} />
      )}
    </section>
  );
}

/** Progress is the dialog's content for v. */
export function Progress({ v }: { v: Extract<View, { kind: "progress" }> }) {
  // a run that starts while it is open joins it, and stays once over
  for (const s of liveSerials()) if (!v.serials.includes(s)) v.serials.push(s);
  const close = useRef<HTMLButtonElement>(null);
  const going = v.serials.some((s) => isLive(runOf(s)));
  // after the dialog is open (a layout effect of its own, above)
  useEffect(() => close.current?.focus(), []);
  useEffect(() => {
    if (!going) return;
    const timer = setInterval(() => {
      for (const s of v.serials) if (isLive(runOf(s))) void read(s);
    }, POLL_MS);
    return () => clearInterval(timer);
  }, [going, v]);
  return (
    <div class="house-progress">
      {v.serials.map((s) => <CubePart key={s} serial={s} />)}
      <p class="muted small">{t("house.confirmedMeans")}</p>
      <div class="actions">
        <button ref={close} type="button" class="house-close" onClick={closeView}>{t("action.close")}</button>
      </div>
    </div>
  );
}
