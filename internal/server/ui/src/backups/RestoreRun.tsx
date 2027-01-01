// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/backups/RestoreRun.tsx
 *
 * A Cube's restore as it goes and as it went (AP HouseSettings, Block 8):
 * its state and what it waits for, who started it, the budget and the
 * ceiling, every step with its state, and Abort, which asks first; once
 * over, how it ended, the devices not in their planned room, the steps and
 * settings not sent, Retry and the backup from before; above all the rest,
 * and closed too, each device a move left in no room. Closed, it is one line that opens
 * it again. A component of its own, which the shared progress view of a
 * later block replaces; it draws what the store keeps of GET …/restore.
 */

import { useEffect, useRef } from "preact/hooks";
import type { RestoreState, RestoreStep } from "../api";
import { Badge, ResultLine, StateLine } from "../shared/badge";
import { Mark } from "../shared/icon";
import { useLook } from "../shared/look";
import { can } from "../shared/me";
import { isShown } from "../shared/pages";
import { BusyButton, Question, useAsk } from "../shared/question";
import { fmtWhen } from "../shared/time";
import { abortRestore, of, planBefore, readRestore, retryRestore, stepDone, stillGoing } from "./store";

/** How often a restore that goes is read again: the stream says its steps of the Cube seen last alone, and no change of its budget. */
const POLL_MS = 5000;

/** The page of each place's boxes. */
const placeView: Record<string, string> = { cube: "cube", sys: "maint" };

/** The badge of a step's state; its word is the state, the mark and colour add to it. */
const STATE_KIND: Record<string, string> = {
  waiting: "mode", sending: "mode", sent: "mode", confirmed: "ok", unconfirmed: "warn", partial: "warn", failed: "bad", skipped: "warn", unsent: "warn", unknown: "warn",
};

/**
 * endOf is how a restore that is over ended: done, aborted, interrupted or
 * failed. Its why says an abort or an interruption also where the code
 * names a move it parted.
 */
function endOf(r: RestoreState): "done" | "aborted" | "interrupted" | "failed" {
  if (r.state === "done") return "done";
  if (r.why === "aborted" || r.code === "restore_aborted") return "aborted";
  return r.why || r.code === "restore_interrupted" ? "interrupted" : "failed";
}

/** endText says how it ended, with the reason where there is one, and the error beside an abort or an interruption that names one of its own. */
function endText(r: RestoreState, serial: string): string {
  const end = endOf(r);
  const error = refusalText(r, serial, r.error || "");
  if (end === "failed") return t("restore.end.failed", { error });
  const said = [t("restore.end." + end)];
  if (end === "interrupted") {
    const key = "restore.why." + (r.why === "idle" ? "cube" : r.why);
    if (t(key) !== key) said.push(t(key));
  }
  // the move's words are a sentence of their own after the end's
  if (end !== "done" && r.code && r.code !== "restore_aborted" && r.code !== "restore_interrupted") said.push(error.charAt(0).toUpperCase() + error.slice(1));
  return said.join(" ");
}

/** whyText is a step's reason in the page's words, "" for none. */
function whyText(s: RestoreStep, serial: string): string {
  if (s.result?.error) return refusalText(s.result, serial, s.result.error);
  if (!s.why) return "";
  const key = "restore.stepWhy." + s.why;
  return t(key) === key ? "" : t(key);
}

/** Step is one step with its state and, where it has one, its reason. */
function Step({ s, serial }: { s: RestoreStep; serial: string }) {
  const state = s.state || "waiting";
  // a waiting step's reason is the run's, said once above
  const why = state === "waiting" || stepDone(s) ? "" : whyText(s, serial);
  return (
    <li>
      <span>{s.what}</span>{" "}
      <Badge kind={STATE_KIND[state] || "mode"} text={t("restore.step." + state)} />
      {why && <span class="muted"> {why}</span>}
    </li>
  );
}

/** Steps is a list of steps under its heading. */
function Steps({ steps, serial, cls, label }: { steps: RestoreStep[]; serial: string; cls: string; label: string }) {
  return (
    <ol class={"restore-steps small " + cls} aria-label={label}>
      {steps.map((s, i) => <Step key={i} s={s} serial={serial} />)}
    </ol>
  );
}

/** names are the devices of steps, by their names, else their addresses, each once. */
function names(serial: string, steps: RestoreStep[]): string[] {
  const devices = of(serial).devices || [];
  return [...new Set(steps.flatMap((s) => (s.device ? [devices.find((d) => d.rf_address === s.device)?.name || s.device] : [])))];
}

/** NoRoom names each device a move left in no room, the most important thing a restore can say, and what puts it right. */
function NoRoom({ serial, steps, runs }: { serial: string; steps: RestoreStep[]; runs: boolean }) {
  const key = !can("restore") ? "restore.noRoomOther" : runs ? "restore.noRoomRunning" : "restore.noRoom";
  return (
    <>
      {names(serial, steps.filter((s) => s.no_room)).map((device) => (
        <p key={device} class="restore-noroom" role="alert"><Mark state="bad" /> {t(key, { device })}</p>
      ))}
    </>
  );
}

/** RestoreRun is the Cube's restore in the box of place, nothing where there is none. */
export function RestoreRun({ place, serial }: { place: string; serial: string }) {
  useLook();
  const c = of(serial);
  const r = c.restore;
  const title = useRef<HTMLHeadingElement>(null);
  const opener = useRef<HTMLButtonElement>(null);
  const toggled = useRef(false);
  const ask = useAsk<HTMLButtonElement>();
  const open = c.open === true;
  const go = stillGoing(r);
  const focus = c.focus === place && open;
  const runs = r?.state === "running";

  useEffect(() => {
    if (!go) return;
    const timer = setInterval(() => {
      if (isShown(placeView[place])) void readRestore(serial);
    }, POLL_MS);
    return () => clearInterval(timer);
  }, [go, place, serial]);
  // a restore sent or set going again from this box: its title takes the focus
  useEffect(() => {
    if (!focus) return;
    of(serial).focus = "";
    title.current?.focus();
  }, [focus, serial]);
  // closed or opened here: the focus goes to what took its place
  useEffect(() => {
    if (!toggled.current) return;
    toggled.current = false;
    (open ? title.current : opener.current)?.focus();
  }, [open]);
  // the question was asked of a restore that runs
  // biome-ignore lint/correctness/useExhaustiveDependencies: ask.done and ask.asking are of the drawing that sees the end; this runs on that change alone.
  useEffect(() => {
    if (!runs && ask.asking) ask.done(false);
  }, [runs]);

  if (!r) return null;
  const toggle = (v: boolean) => {
    toggled.current = true;
    of(serial).open = v;
  };
  const steps = r.steps || [];
  const n = steps.length;
  const notDone = steps.filter((s) => !stepDone(s));
  const status = runs ? (r.waiting ? "waiting" : "running") : endOf(r);
  const kind = status === "done" ? "ok" : status === "failed" ? "bad" : status === "running" || status === "waiting" ? "mode" : "warn";
  const badge = <Badge kind={kind} text={t("restore.state." + status)} />;
  const when = r.started ? fmtWhen(r.started) : "–";

  if (!open) {
    return (
      <>
        <NoRoom serial={serial} steps={steps} runs={runs} />
        <p class="restore-closed small">
          <span>{t("restore.closed", { when })}</span> {badge}{" "}
          <button ref={opener} type="button" class="restore-open" onClick={() => toggle(true)}>{t("restore.show")}</button>
        </p>
      </>
    );
  }
  const budget = r.budget?.updated_at && !r.budget.updated_at.startsWith("0001") ? String(r.budget.duty_cycle_pct ?? "?") : "?";
  // a device in no room has its own line; one gone from the Cube is in no planned room's debt
  const moved = runs ? [] : names(serial, notDone.filter((s) => s.kind === "move" && !s.no_room && s.why !== "gone"));
  const settings = notDone.filter((s) => s.kind === "device" || s.kind === "state");
  const others = notDone.filter((s) => !settings.includes(s));
  const counted = r.waiting === "budget" && (r.counted_pct ?? 0) > (r.budget?.duty_cycle_pct ?? 0) ? r.counted_pct : undefined;
  const manage = can("restore");
  return (
    <section class="panel restore-run" aria-labelledby={"restore-run-" + place + "-" + serial}>
      <h4 ref={title} id={"restore-run-" + place + "-" + serial} class="restore-title" tabIndex={-1}>{t("restore.progressTitle")} {badge}</h4>
      <NoRoom serial={serial} steps={steps} runs={runs} />
      <p class="restore-by muted small">{r.by ? t("restore.startedBy", { when, by: r.by }) : t("restore.started", { when })}</p>
      {runs ? (
        <StateLine cls="restore-status small" role="status" kept text={r.waiting ? t("restore.wait." + r.waiting) : t("restore.sendingNow")} />
      ) : (
        <StateLine cls="restore-status small" role="status" kept ok={status === "done"} text={endText(r, serial)} />
      )}
      <p class="restore-count small">{t("restore.count", { done: n - notDone.length, n })}</p>
      {runs && r.ceiling_pct !== undefined && (counted === undefined
        ? <p class="restore-budget muted small">{t("restore.budget", { now: budget, ceiling: r.ceiling_pct })}</p>
        : <p class="restore-budget small">{t("restore.budgetCounted", { counted, now: budget, ceiling: r.ceiling_pct })}</p>)}
      {runs && <p class="restore-locks muted small">{t("restore.locks")}</p>}
      {runs && <Steps steps={steps} serial={serial} cls="restore-all" label={t("restore.steps")} />}
      {!runs && !!moved.length && <p class="restore-misplaced small">{t("restore.misplaced", { devices: moved.join(", ") })}</p>}
      {!runs && !!others.length && (
        <>
          <p class="restore-notsent small">{t("restore.notSent", { n: others.length })}</p>
          <Steps steps={others} serial={serial} cls="restore-rest" label={t("restore.notSent", { n: others.length })} />
        </>
      )}
      {!runs && !!settings.length && (
        <>
          <p class="restore-notsent small">{t("restore.settingsNotSent", { n: settings.length })}</p>
          <Steps steps={settings} serial={serial} cls="restore-rest restore-settings" label={t("restore.settingsNotSent", { n: settings.length })} />
        </>
      )}
      {!runs && n > notDone.length && (
        <details class="restore-every">
          <summary class="small">{t("restore.allSteps", { n })}</summary>
          <Steps steps={steps} serial={serial} cls="restore-all" label={t("restore.steps")} />
        </details>
      )}
      <ResultLine cls="restore-working small" role="status" res={c.sending ? { text: t("restore.sendingNow"), ok: true, state: true } : null} />
      <div class="actions restore-run-actions">
        <button type="button" class="restore-close" onClick={() => toggle(false)}>{t("action.close")}</button>
        {runs && manage && (
          <button ref={ask.ref} type="button" class="restore-abort" disabled={ask.sending.busy} onClick={ask.ask}>{t("restore.abort")}</button>
        )}
        {ask.asking && runs && (
          <Question ask={ask} kind="warning" text={t("restore.abortAsk")} yes={t("restore.abort")} onYes={async () => {
            if (await abortRestore(place, serial)) {
              // Abort goes with the run: the title takes the focus
              ask.done(false);
              title.current?.focus();
            } else ask.done();
          }} />
        )}
        {!runs && manage && !!r.before_backup_id && (
          <BusyButton cls="restore-before" label={t("restore.before")} run={() => planBefore(place, serial, r.before_backup_id as number)} />
        )}
        {r.state === "failed" && !go && manage && !!notDone.length && (
          <BusyButton cls="restore-retry primary" label={t("restore.retry")} run={() => retryRestore(place, serial)} />
        )}
      </div>
    </section>
  );
}
