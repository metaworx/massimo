// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/tray.tsx
 *
 * The foot of a page of the house-wide settings: the runs, going or over,
 * with their progress or result, Abort, and Undo once over, and what is
 * chosen and not sent yet, with its share of the radio budget, how much of
 * it the page's filter hides, Reset and Review. A chosen device that has
 * left its room is named and can be taken away. A finished result can be
 * put away, in this browser. Where an action takes away the control it was
 * on, the page is asked for the focus (back).
 */

import { signal } from "@preact/signals";
import type { ConfigRun } from "../api";
import { can } from "../shared/me";
import { StateLine } from "../shared/badge";
import { useRef, useState } from "preact/hooks";
import { replan, useSharedPlan } from "../shared/runcost";
import { AbortButton, headText } from "./progress";
import { leftDevices, leftWords } from "./review";
import { type Choice, choices, chosenOf, discard, gone, requestOf, reset, unsent } from "../shared/runselection";
import { isLive, review, runOf, runs, show } from "../shared/runs";

const KEY = "house.dismissed";

/** The ids of the results put away, the latest few. */
const dismissed = signal<string[]>(String(readStored(KEY) || "").split(" ").filter(Boolean));

function dismiss(id: string): void {
  dismissed.value = [...dismissed.peek(), id].slice(-20);
  store(KEY, dismissed.peek().join(" "));
}

/** lost gives the focus back where an action left it on the page's body. */
function lost(back: () => void): void {
  window.setTimeout(() => {
    if (!document.activeElement || document.activeElement === document.body) back();
  });
}

/** RunLine is a Cube's run at the foot. */
function RunLine({ serial, run, back }: { serial: string; run: ConfigRun; back: () => void }) {
  const live = isLive(run);
  const name = cubeName(serial);
  const manage = can("configure") && run.kind !== "restore";
  const aborting = live && runs.of(serial).aborting === run.id;
  const [refused, setRefused] = useState("");
  const open = useRef<HTMLButtonElement>(null);
  return (
    <div class="house-job" data-cube={serial}>
      <span role="status">{name}: {run.kind === "restore" ? t("house.restoreElsewhere") : headText(run, aborting)}</span>
      {run.kind !== "restore" && <button ref={open} type="button" class="house-show" onClick={() => show([serial])}>{t(live ? "house.showProgress" : "house.tray.result")}</button>}
      {live && manage && !aborting && <AbortButton serial={serial} done={(error) => {
        setRefused(error);
        if (!error) open.current?.focus();
      }} />}
      {!live && manage && run.kind === "send" && <button type="button" class="house-tray-undo" onClick={() => show([serial])}>{t("house.tray.undo")}</button>}
      {!live && run.id && <button type="button" class="house-dismiss" onClick={() => {
        dismiss(run.id || "");
        lost(back);
      }}>{t("house.tray.dismiss")}</button>}
      <StateLine text={refused} ok={false} cls="small" role="alert" />
    </div>
  );
}

/** Cost is a Cube's share of the radio budget for what is chosen. */
function Cost({ serial }: { serial: string }) {
  const { plan, error } = useSharedPlan(serial, requestOf(serial));
  if (error) {
    return (
      <span class="house-cost-error">
        <span class="small" role="alert">{cubeName(serial)}: {error}</span>
        <button type="button" class="house-replan" onClick={() => replan(serial)}>{t("house.askAgain")}</button>
      </span>
    );
  }
  return plan ? <span class="muted small">{t("house.tray.about", { cube: cubeName(serial), cost: plan.cost_pct })}</span> : null;
}

/** Draft is what is chosen and not sent yet, hides saying of a choice whether the page's filter hides it. */
function Draft({ hides, back }: { hides: (c: Choice) => boolean; back: () => void }) {
  const all = unsent();
  if (!all.length) return null;
  const serials = [...new Set(all.map((c) => c.serial))];
  const stale = serials.flatMap(gone);
  const waiting = all.filter((c) => !stale.includes(c));
  const devices = new Set(waiting.map((c) => c.serial + " " + c.rf)).size;
  const rooms = new Set(waiting.map((c) => c.serial + " " + c.room)).size;
  const hidden = new Set(waiting.filter(hides).map((c) => c.serial + " " + c.rf)).size;
  return (
    <div class="house-draft">
      {!!waiting.length && <span role="status">{t("house.tray.selected", { devices: tn("house.devices", devices), rooms: tn("house.inRooms", rooms) })}</span>}
      {serials.map((s) => <Cost key={s} serial={s} />)}
      {!!hidden && <span class="muted small">{tn("house.tray.hidden", hidden)}</span>}
      {leftDevices(stale).map((of) => (
        <div key={of[0].serial + of[0].rf + of[0].room} class="house-left">
          <span class="small">{leftWords(of)}</span>
          <button type="button" class="house-left-remove" onClick={() => {
            of.forEach(discard);
            lost(back);
          }}>{t("house.removeChoice")}</button>
        </div>
      ))}
      <button type="button" class="house-reset" onClick={() => {
        reset();
        lost(back);
      }}>{t("action.reset")}</button>
      {can("configure") && !!waiting.length && (
        <button type="button" class="house-review-open primary" onClick={() => review({
          fromSelection: true,
          // the button is gone once what it chose is sent
          back: () => lost(back),
          items: serials.flatMap((serial) => {
            const request = requestOf(serial);
            return request ? [{ serial, request, chosen: chosenOf(serial) }] : [];
          }),
        })}>{t("house.tray.review")}</button>
      )}
    </div>
  );
}

/** Tray is the foot, hides saying of a choice whether the page's filter hides it, back taking a focus left with nothing; nothing where there is nothing to say. */
export function Tray({ hides, back }: { hides: (c: Choice) => boolean; back: () => void }) {
  const jobs = state.cubes.flatMap((c) => {
    const run = runOf(c.serial);
    // a restore that is over is told where it was started (backups/)
    return run && (isLive(run) || (run.kind !== "restore" && run.id && !dismissed.value.includes(run.id))) ? [{ serial: c.serial, run }] : [];
  });
  if (!jobs.length && !choices.value.length) return null;
  return (
    <section class="house-tray" aria-label={t("house.tray.label")}>
      {jobs.map((j) => <RunLine key={j.serial} serial={j.serial} run={j.run} back={back} />)}
      <Draft hides={hides} back={back} />
    </section>
  );
}
