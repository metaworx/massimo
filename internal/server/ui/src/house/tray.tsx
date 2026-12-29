// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/tray.tsx
 *
 * The foot of a page of the house-wide settings: the runs, going or over,
 * with their progress or result, Abort, and Undo once over, and what is
 * chosen and not sent yet, with its share of the radio budget, how much of
 * it the page's filter hides, Reset and Review. A finished result can be
 * put away, in this browser.
 */

import { signal } from "@preact/signals";
import type { ConfigRun } from "../api";
import { can } from "../shared/me";
import { usePlan } from "./cost";
import { AbortButton, headText } from "./progress";
import { choices, requestOf, reset, unsent } from "./selection";
import { isLive, review, runOf, runs, show } from "./store";

const KEY = "house.dismissed";

/** The ids of the results put away, the latest few. */
const dismissed = signal<string[]>(String(readStored(KEY) || "").split(" ").filter(Boolean));

function dismiss(id: string): void {
  dismissed.value = [...dismissed.peek(), id].slice(-20);
  store(KEY, dismissed.peek().join(" "));
}

/** RunLine is a Cube's run at the foot. */
function RunLine({ serial, run }: { serial: string; run: ConfigRun }) {
  const live = isLive(run);
  const name = cubeName(serial);
  const manage = can("configure") && run.kind !== "restore";
  const aborting = live && runs.of(serial).aborting === run.id;
  return (
    <div class="house-job" data-cube={serial}>
      <span role="status">{name}: {run.kind === "restore" ? t("house.restoreElsewhere") : headText(run, aborting)}</span>
      {run.kind !== "restore" && <button type="button" class="house-show" onClick={() => show(serial)}>{t(live ? "house.showProgress" : "house.tray.result")}</button>}
      {live && manage && !aborting && <AbortButton serial={serial} />}
      {!live && manage && run.kind === "send" && <button type="button" class="house-tray-undo" onClick={() => show(serial)}>{t("house.tray.undo")}</button>}
      {!live && run.id && <button type="button" class="house-dismiss" onClick={() => dismiss(run.id || "")}>{t("house.tray.dismiss")}</button>}
    </div>
  );
}

/** Cost is a Cube's share of the radio budget for what is chosen. */
function Cost({ serial }: { serial: string }) {
  const { plan, error } = usePlan(serial, requestOf(serial));
  if (error) return <span class="small" role="alert">{cubeName(serial)}: {error}</span>;
  return plan ? <span class="muted small">{t("house.tray.about", { cube: cubeName(serial), cost: plan.cost_pct })}</span> : null;
}

/** Draft is what is chosen and not sent yet, shown being the serial numbers of the Cubes the page shows. */
function Draft({ shown }: { shown: string[] }) {
  const waiting = unsent();
  if (!waiting.length) return null;
  const devices = new Set(waiting.map((c) => c.serial + " " + c.rf)).size;
  const rooms = new Set(waiting.map((c) => c.serial + " " + c.room)).size;
  const hidden = new Set(waiting.filter((c) => !shown.includes(c.serial)).map((c) => c.serial + " " + c.rf)).size;
  const serials = [...new Set(waiting.map((c) => c.serial))];
  return (
    <div class="house-draft">
      <span role="status">{t("house.tray.selected", { devices: tn("house.devices", devices), rooms: tn("house.inRooms", rooms) })}</span>
      {serials.map((s) => <Cost key={s} serial={s} />)}
      {!!hidden && <span class="muted small">{tn("house.tray.hidden", hidden)}</span>}
      <button type="button" class="house-reset" onClick={reset}>{t("action.reset")}</button>
      {can("configure") && (
        <button type="button" class="house-review-open primary" onClick={() => review({
          items: serials.flatMap((serial) => {
            const request = requestOf(serial);
            return request ? [{ serial, request }] : [];
          }),
        })}>{t("house.tray.review")}</button>
      )}
    </div>
  );
}

/** Tray is the foot, shown being the serial numbers of the Cubes the page shows; nothing where there is nothing to say. */
export function Tray({ shown }: { shown: string[] }) {
  const jobs = state.cubes.flatMap((c) => {
    const run = runOf(c.serial);
    // a restore that is over is told where it was started (backups/)
    return run && (isLive(run) || (run.kind !== "restore" && run.id && !dismissed.value.includes(run.id))) ? [{ serial: c.serial, run }] : [];
  });
  if (!jobs.length && !choices.value.length) return null;
  return (
    <section class="house-tray" aria-label={t("house.tray.label")}>
      {jobs.map((j) => <RunLine key={j.serial} serial={j.serial} run={j.run} />)}
      <Draft shown={shown} />
    </section>
  );
}
