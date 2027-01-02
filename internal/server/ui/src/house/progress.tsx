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

import type { ComponentChildren } from "preact";
import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { ConfigPlan, ConfigRun, RunState } from "../api";
import { Badge, Notice, StateLine } from "../shared/badge";
import { Foldable } from "../shared/fold";
import { useLook } from "../shared/look";
import { can } from "../shared/me";
import { busyProps, Question, useAsk, useBusy } from "../shared/question";
import { fmtWhen } from "../shared/time";
import { BudgetLine } from "./budget";
import { dismiss, dismissed } from "./dismissed";
import { onPage } from "./overview";
import { Changes } from "./changes";
import { CEILING, type RunRequest, usedPct, usePlan } from "../shared/runcost";
import { changedSince } from "../shared/runselection";
import { abort, closeView, isLive, liveSerials, read, runOf, runs, send, type View } from "../shared/runs";
import { Stuck } from "./stuck";
import { lines, STATE_KIND } from "./words";

/** How often the runs shown are read again: no event says a change of the budget alone. */
const POLL_MS = 5000;

/** The states of a room that a retry may still send. */
const RETRY = new Set<RunState>(["failed", "partial", "unconfirmed", "unknown", "unsent", "skipped"]);

type Room = NonNullable<ConfigRun["rooms"]>[number];

/** count is how many of rooms are in one of states. */
function count(rooms: Room[], ...states: RunState[]): number {
  return rooms.filter((r) => states.includes(r.state)).length;
}

/** headKey is the first word of a run that is over: finished only once every room is confirmed, sent while one is not yet, ended where one is neither. */
function headKey(run: ConfigRun, open: number): string {
  if (run.state === "aborted" || run.state === "interrupted") return "house.head." + run.state;
  const undo = run.kind === "undo";
  if (open) return undo ? "house.head.undoSent" : "house.head.sent";
  if ((run.rooms || []).every((r) => r.state === "confirmed")) return undo ? "house.head.undone" : "house.head.done";
  return undo ? "house.head.undoEnded" : "house.head.ended";
}

/** headText is the line of a run: what it does and how many rooms are confirmed, with what is not confirmed or went wrong once over. */
export function headText(run: ConfigRun, aborting: boolean): string {
  const rooms = run.rooms || [];
  const done = t("house.count", { ok: count(rooms, "confirmed"), n: rooms.length });
  if (isLive(run)) {
    const key = aborting ? "house.head.aborting" : run.state === "waiting" ? "house.head.waiting" : run.kind === "undo" ? "house.head.undoing" : "house.head.sending";
    return t(key) + " " + done;
  }
  const parts = [done];
  const open = count(rooms, "sent", "unconfirmed");
  if (open) parts.push(t("house.tally.unconfirmed", { n: open }));
  for (const [state, key] of [
    ["partial", "house.tally.partial"], ["failed", "house.tally.failed"],
    ["skipped", "house.tally.skipped"], ["unsent", "house.tally.unsent"], ["unknown", "house.tally.unknown"],
  ] as const) {
    const n = count(rooms, state);
    if (n) parts.push(t(key, { n }));
  }
  return t(headKey(run, open)) + " " + parts.join(", ");
}

/** whyLine says what a waiting run waits for, or why an interrupted one ended; "" for neither. */
function whyLine(run: ConfigRun): string {
  if (!run.why) return "";
  const why = t("log.runWhy." + run.why);
  if (run.state === "waiting") return t("house.waitsFor", { why });
  return run.state === "interrupted" ? t("house.why", { why }) : "";
}

/** How many lines of values a room shows before they are folded away. */
const SHOWN = 4;

/** Values are what a Retry's plan would send, under the devices where they differ, a long list folded away. */
function Values({ serial, plan }: { serial: string; plan: ConfigPlan }) {
  useLook();
  const [open, setOpen] = useState(false);
  return (
    <>
      {plan.rooms.map((r) => {
        const devices = r.devices.map((d) => ({ rf_address: d.rf_address, changes: d.changes.map((c) => ({ field: c.field, new: c.new })) }));
        const all = [...new Map(devices.flatMap((d) => d.changes.map((c) => [JSON.stringify(c), c] as const))).values()];
        const own = roomOfCube(serial, r.room_id)?.devices || [];
        const list = (
          <Changes devices={devices} one={own.filter(isThermostat).length < 2} deviceName={(rf) => {
            const d = own.find((x) => x.rf_address === rf);
            return d ? deviceName(d) : rf;
          }} />
        );
        return lines(all).length <= SHOWN ? <div key={r.room_id}>{list}</div> : (
          <Foldable key={r.room_id} cls="house-values" open={open} onToggle={setOpen} summary={t("house.values", { n: all.length })}>
            {list}
          </Foldable>
        );
      })}
    </>
  );
}

/**
 * Again is a Retry or an Undo of the run that is over: a button with its
 * cost, which the plan says, none where the plan has nothing to send. A
 * plan that cannot be made says why and offers to ask again; one changed
 * meanwhile is made again and said. over is drawn above the button, of the
 * plan; sent is told once it is started.
 */
function Again({ serial, request, stamp, cls, label, name, over, sent }: {
  serial: string;
  request: Extract<RunRequest, { of: string }>;
  stamp: string;
  cls: string;
  label: (cost: number) => string;
  name?: (cost: number) => string;
  over?: (plan: ConfigPlan) => ComponentChildren;
  sent: () => void;
}) {
  useLook();
  const [turn, setTurn] = useState(0);
  const [error, setError] = useState("");
  const planned = usePlan(serial, request, stamp + " " + turn);
  const busy = useBusy();
  const button = useRef<HTMLButtonElement>(null);
  const refused = useRef(false);
  // a refused press: the button, off while it was sent, takes the focus back
  useLayoutEffect(() => {
    if (busy.busy || !refused.current) return;
    refused.current = false;
    button.current?.focus();
  });
  const { plan } = planned;
  if (!plan) {
    if (!planned.error || planned.code === "config_nothing_to_send") return null;
    return (
      <div class="house-again">
        <StateLine text={planned.error} ok={false} cls="small" role="alert" />
        <button type="button" class="house-replan" onClick={() => setTurn((n) => n + 1)}>{t("house.askAgain")}</button>
      </div>
    );
  }
  const used = usedPct(serial);
  return (
    <div class="house-again">
      {over?.(plan)}
      <button ref={button} type="button" {...busyProps(cls, busy.busy)} aria-label={name?.(plan.cost_pct)} onClick={() => busy.run(async () => {
        setError("");
        try {
          await send(serial, request, plan);
          sent();
        } catch (e) {
          refused.current = true;
          const changed = (e as Error & { code?: string }).code === "config_plan_changed";
          setError(changed ? t("house.review.replanned") : (e as Error).message);
          if (changed) setTurn((n) => n + 1);
        }
      })}>{label(plan.cost_pct)}</button>
      {used !== undefined && plan.ceiling_pct !== undefined && used + plan.cost_pct > plan.ceiling_pct && <p class="muted small">{t("house.review.waits", { total: used + plan.cost_pct, n: plan.ceiling_pct })}</p>}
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
  useLook();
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
          ask.done(!!error); // refused, the focus goes back to Abort
          done?.(error);
        }} />
      )}
    </>
  );
}

/** toShow says whether a Cube has a run going, or a result not put away. */
function toShow(serial: string): boolean {
  const run = runOf(serial);
  return !!run && (isLive(run) || (run.kind !== "restore" && !!run.id && !dismissed.peek().includes(run.id)));
}

/** CubePart is one Cube's run. */
function CubePart({ serial, shown }: { serial: string; shown: string[] }) {
  useLook();
  const run = runOf(serial);
  const name = cubeName(serial);
  const head = useRef<HTMLParagraphElement>(null);
  const [error, setError] = useState("");
  const live = isLive(run);
  const aborting = live && !!run?.id && runs.of(serial).aborting === run.id;
  // the rooms' and devices' names: a page that follows one Cube has not read another's (cubes_loaded "one")
  useEffect(() => {
    if (!cubeLoaded(serial)) loadRooms(serial).catch(() => {});
  }, [serial]);
  if (!run || run.kind === "restore") {
    return (
      <section class="house-cube" aria-label={name}>
        <h4>{name}</h4>
        <p class="muted small">{t(!run ? "house.noRun" : isLive(run) ? "house.restoreElsewhere" : "house.restoreOver")}</p>
      </section>
    );
  }
  const rooms = run.rooms || [];
  const again = rooms.filter((r) => RETRY.has(r.state));
  const why = whyLine(run);
  const manage = can("configure");
  // the plans of Retry and Undo are of the rooms as they are: asked again where one's state changes
  const stamp = [run.id, run.state, ...rooms.map((r) => r.state)].join();
  const headFocus = () => head.current?.focus();
  return (
    <section class="house-cube" aria-label={name}>
      <h4>{name}</h4>
      <BudgetLine used={usedPct(serial)} ceiling={run.ceiling_pct ?? CEILING} waits={run.state === "waiting" && run.why === "budget"} />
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
                : (
                  <Again serial={serial} stamp={stamp} cls="house-retry" request={{ of: run.id, action: "retry", room_id: r.room_id }}
                    label={(cost) => t("house.retry", { cost })} name={(cost) => t("house.retryRoom", { room, cost })} sent={headFocus}
                    over={(plan) => <Values serial={serial} plan={plan} />} />
                ))}
            </li>
          );
        })}
      </ul>
      {/* the rooms' own Retry each, in one: not where a choice made since would be sent the run's value instead */}
      {!live && manage && run.id && again.length > 1 && !again.some((r) => changedSince(serial, r)) && (
        <Again serial={serial} stamp={stamp} cls="house-retry-all" request={{ of: run.id, action: "retry" }} label={(cost) => t("house.retryAll", { n: again.length, cost })} sent={headFocus} />
      )}
      {aborting && <Notice text={t("house.aborting")} />}
      {live && !aborting && run.why === "stuck" && <Stuck serial={serial} text={t("house.stuck.run")} />}
      {live && run.state === "waiting" && run.why === "budget" && <p class="muted small">{t("house.budgetReturns")}</p>}
      <StateLine text={error} ok={false} cls="small" role="alert" />
      {live && manage && !aborting && (
        <div class="actions">
          <AbortButton serial={serial} done={(refused) => {
            setError(refused);
            if (!refused) headFocus(); // refused, the button keeps it
          }} />
        </div>
      )}
      {/* a room unsent or left out may have arrived all the same (an aborted Retry): the server knows, and plans nothing where nothing did */}
      {!live && manage && run.id && run.kind === "send" && (
        <Again serial={serial} stamp={stamp} cls="house-undo" request={{ of: run.id, action: "undo" }} label={(cost) => t("house.undo", { cost })} sent={headFocus} />
      )}
      {/* on a page whose foot the result is put away from; elsewhere it would do nothing */}
      {!live && onPage() && run.id && !dismissed.value.includes(run.id) && (
        <div class="actions">
          <button type="button" class="house-result-dismiss" onClick={() => {
            dismiss(run.id || "");
            // a run going, or a result not put away, keeps the dialog
            if (shown.some(toShow)) headFocus();
            else closeView();
          }}>{t("house.tray.dismiss")}</button>
        </div>
      )}
    </section>
  );
}

/** Progress is the dialog's content for v. */
export function Progress({ v }: { v: Extract<View, { kind: "progress" }> }) {
  useLook();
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
      {v.serials.map((s) => <CubePart key={s} serial={s} shown={v.serials} />)}
      <p class="muted small">{t("house.confirmedMeans")}</p>
      <div class="actions house-foot">
        <button ref={close} type="button" class="house-close" onClick={closeView}>{t("action.close")}</button>
      </div>
    </div>
  );
}
