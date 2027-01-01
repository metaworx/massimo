// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/preview.tsx
 *
 * What a radio write shows before it is sent, as a part (AP Apartments
 * v1.4, Block 3, D32-A): the cost of a preview, its notes, its lines in
 * expert mode, the refusal for now, and Run…, which asks before it sends
 * and names the cost. The repair box (repair.tsx), the life restore and
 * the replacement of a device (lives.tsx) draw it, each from its own
 * route's preview and with its own gate, so that a role with structure
 * and without repair sees the replacement, as the server lets it run.
 * A question never outlives its preview: the caller sets ask to "" where
 * it reads the preview again, and Run… asks again about the new one.
 */

import type { ComponentChildren } from "preact";
import { useLang } from "./lang";
import type { RepairPlan, RepairResult } from "../api";
import { outcomeOf } from "./action";
import { ResultLine } from "./badge";
import { Fold } from "./fold";
import { busyProps, type Kind, Question, useAsk } from "./question";
import type { Lock } from "./runlock";

/**
 * What a preview is shown with, live (the caller keeps it by its scope):
 * the question open under Run…, "confirm", or for a run that warns first
 * the "warn" and then the "again" step, "" for none, and whether the
 * lines' fold is open.
 */
export interface PlanState {
  ask: "" | "confirm" | "warn" | "again";
  lines: boolean;
}

/** repairCost says what a preview costs: its radiograms, their duty cycle and memory slots, or that it costs no radio time. */
export function repairCost(p: RepairPlan): string {
  if (p.radiograms > 0) {
    return t("repair.costRadio", { radiograms: p.radiograms, duty: fmtNum(p.duty_cost_pct, 1), slots: p.slots, held: p.held_slots, wakeups: p.wakeups });
  }
  if (p.metadata) return t("repair.costMetadata");
  return t("repair.costResets", { n: p.resets });
}

/** repairOutcome says how a run went: the lines the Cube accepted, that the devices take it at their next wakeup, the flags still set. */
export function repairOutcome(res: RepairResult): string {
  let lines = 0;
  let accepted = 0;
  for (const st of res.steps || []) {
    lines += st.lines || 0;
    accepted += st.accepted || 0;
  }
  const parts = [t("repair.done", { accepted, lines })];
  if (res.confirmation === "pending") parts.push(t("result.structurePending"));
  if (res.still_flagged) {
    parts.push(res.still_flagged.length ? t("repair.stillFlagged", { devices: res.still_flagged.join(", ") }) : t("repair.cleared"));
  }
  return parts.join(" ");
}

/**
 * PlanPreview is a preview p: its cost, its notes, the lines of its steps
 * in expert mode (a fold kept in st), a refusal for now (refused, its
 * text in the page's language, "" for none), what the run says more of
 * itself under its cost (info), and Run…, which asks before
 * it sends, naming the cost (Question, whose Cancel puts the focus back
 * on Run…). what names the run in the question ("Run Re-link?"); question
 * gives its own text and Yes where the run says more than that (the
 * replacement's: what happens to the predecessor), and kind says what it
 * is, a warning where the run overwrites or takes something away. With
 * warn, Run… warns first, by the texts of "unlink all and re-link" (what
 * it costs, that it has not run on hardware, what a run that stops
 * halfway leaves), and Continue asks once more, in the same box. run
 * sends the run with the plan; busy turns Run… while it is sent. lock,
 * given for a run the Cube's lock holds, keeps Run… aria-disabled while it
 * is locked, a press saying why.
 */
export function PlanPreview({ p, st, what, kind, warn, question, refused, info, lock, busy, run }: {
  p: RepairPlan;
  st: PlanState;
  what: string;
  kind?: Kind;
  warn?: boolean;
  question?: { text: string; yes: string };
  refused?: string;
  info?: ComponentChildren;
  lock?: Lock;
  busy: boolean;
  run: () => Promise<void>;
}) {
  useLang(); // its texts follow the page's language
  const ask = useAsk<HTMLButtonElement>({
    get asking() {
      return st.ask !== "";
    },
    set asking(v: boolean) {
      st.ask = v ? (warn ? "warn" : "confirm") : "";
    },
  });
  const lines: string[] = [];
  for (const step of p.steps) {
    if (step.room) lines.push("z:…,G," + String(step.room).padStart(2, "0"));
    lines.push(...(step.lines || []));
  }
  const go = async () => {
    ask.done(false);
    await run();
  };
  const warns = st.ask === "warn";
  const again = st.ask === "again";
  const cost = repairCost(p);
  return (
    <>
      <p class="small repair-cost">{cost}</p>
      {info}
      {p.notes.map((n, i) => <p key={i} class="muted small repair-note">{n}</p>)}
      {lines.length > 0 && (
        <Fold cls="repair-lines expert-only" open={st.lines} onToggle={(o) => {
          st.lines = o;
        }} summary={t("repair.lines", { n: lines.length })}>
          <pre class="mono small">{lines.join("\n")}</pre>
        </Fold>
      )}
      {refused ? <ResultLine cls="repair-refused" res={outcomeOf(p, { text: t("repair.refusedNow", { reason: refused }), ok: false })} /> : (
        <div class="actions repair-actions">
          <button ref={ask.ref} type="button" {...busyProps("repair-run", busy)} aria-disabled={lock?.locked ? "true" : undefined}
            onClick={(ev) => (lock?.locked ? lock.press(ev.currentTarget) : ask.ask())}>{t("repair.run")}</button>
          {lock?.hint}
          {ask.asking && !lock?.locked && (
            <Question ask={ask} kind={kind} step={st.ask} cls={warns ? "repair-warning" : undefined}
              text={warns ? t("repair.unlinkRelinkWarning", { cost }) : again ? t("repair.unlinkRelinkConfirm") : question ? question.text : t("repair.confirm", { what, cost })}
              yes={warns ? t("repair.continue") : again ? t("repair.unlinkRelinkNow") : question ? question.yes : t("repair.runNow")}
              onYes={warns ? async () => {
                st.ask = "again";
              } : go} />
          )}
        </div>
      )}
    </>
  );
}
