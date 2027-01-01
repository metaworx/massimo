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
 * put away, in this browser; that of a run confirmed in every room leaves
 * by itself, the time left on its Dismiss. Where an action takes away the control it was
 * on, the page is asked for the focus (back).
 */

import type { ConfigRun } from "../api";
import { useLook } from "../shared/look";
import { can } from "../shared/me";
import { StateLine } from "../shared/badge";
import { inOrder, orderedCubes } from "../shared/order";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { replan, useSharedPlan } from "../shared/runcost";
import { dismiss, dismissed, leavesAt } from "./dismissed";
import { AbortButton, headText } from "./progress";
import { leftDevices, leftWords } from "./review";
import { barred, type Choice, choices, chosenOf, discard, gone, requestOf, reset, unsent } from "../shared/runselection";
import { isLive, oneCube, review, runOf, runs, show, view } from "../shared/runs";
import { fmtShortTime } from "../shared/time";
import { shownCube } from "./view";

/** lost gives the focus back where an action left it on the page's body. */
function lost(back: () => void): void {
  window.setTimeout(() => {
    if (!document.activeElement || document.activeElement === document.body) back();
  });
}

/** badEnd is a word for a run over that did not end well, "" for one that did. */
function badEnd(run: ConfigRun): string {
  // the word of a run's head, without its colon
  if (run.state === "aborted" || run.state === "interrupted") return t("house.head." + run.state).replace(/\s*:$/, "");
  const has = (state: string) => !!run.rooms?.some((r) => r.state === state);
  const room = ["failed", "partial", "unsent", "unknown"].find(has);
  if (room) return t("house.state." + room);
  return has("unconfirmed") || has("sent") ? t("programmes.mark.unconfirmed") : "";
}

/** Left is the time left until at (ms) as minutes and seconds; over calls once it is up. */
function Left({ at, over }: { at: number; over: () => void }) {
  const [now, setNow] = useState(Date.now());
  const last = useRef(over);
  last.current = over;
  // before the page is drawn: a result whose time ran out while the page was closed never shows
  useLayoutEffect(() => {
    const tick = () => (Date.now() >= at ? last.current() : setNow(Date.now()));
    tick();
    const timer = window.setInterval(tick, 1000);
    return () => window.clearInterval(timer);
  }, [at]);
  const s = Math.max(0, Math.ceil((at - now) / 1000));
  return <span class="house-left-time" aria-hidden="true"> {Math.floor(s / 60)}:{String(s % 60).padStart(2, "0")}</span>;
}

/**
 * RunLine is a Cube's run at the foot. short, a narrow window with
 * something chosen: a result is one line and one button, Undo and Dismiss
 * in its dialog.
 */
function RunLine({ serial, run, short, back }: { serial: string; run: ConfigRun; short: boolean; back: () => void }) {
  useLook();
  const live = isLive(run);
  const name = cubeName(serial);
  const manage = can("configure") && run.kind !== "restore";
  const aborting = live && runs.of(serial).aborting === run.id;
  const [refused, setRefused] = useState("");
  const open = useRef<HTMLButtonElement>(null);
  const row = useRef<HTMLDivElement>(null);
  const brief = short && !live && run.kind !== "restore";
  const rooms = run.rooms || [];
  const bad = brief ? badEnd(run) : "";
  const at = live || run.kind === "restore" ? 0 : leavesAt(run);
  const put = () => {
    dismiss(run.id || "");
    lost(back);
  };
  /** leave puts the result away by itself, not while its dialog shows it: then at the next second after. A focus elsewhere stays there. */
  const leave = () => {
    const v = view.peek();
    if (v?.kind === "progress" && v.serials.includes(serial)) return;
    if (row.current?.contains(document.activeElement)) put();
    else dismiss(run.id || "");
  };
  const words = brief
    ? t("house.tray.short", { cube: name, ok: rooms.filter((r) => r.state === "confirmed").length, n: rooms.length }) + (bad && " · " + bad)
    : (run.kind === "restore" ? t("house.restoreElsewhere") : headText(run, aborting));
  return (
    <div ref={row} class="house-job" data-cube={serial}>
      <span role="status" class="house-job-said">
        {!brief && <span class="house-job-name">{name}<span class="visually-hidden">: </span></span>}
        <span class="house-job-words">{words}</span>
      </span>
      {!brief && run.started && <span class="muted small house-job-started">{t("house.tray.started", { when: fmtShortTime(Date.parse(run.started)) })}</span>}
      {run.kind !== "restore" && <button ref={open} type="button" class="house-show" onClick={() => show([serial], () => lost(back))}>{t(live ? "house.showProgress" : "house.tray.result")}</button>}
      {live && manage && !aborting && <AbortButton serial={serial} done={(error) => {
        setRefused(error);
        if (!error) open.current?.focus();
      }} />}
      {!live && !brief && manage && run.kind === "send" && <button type="button" class="house-tray-undo" onClick={() => show([serial])}>{t("house.tray.undo")}</button>}
      {!live && !brief && run.id && <button type="button" class="house-dismiss" onClick={put}>{t("house.tray.dismiss")}{!!at && <Left at={at} over={leave} />}</button>}
      {brief && !!at && <span hidden><Left at={at} over={leave} /></span>}
      <StateLine text={refused} ok={false} cls="small" role="alert" />
    </div>
  );
}

/** Cost is a Cube's share of the radio budget for what is chosen. */
function Cost({ serial }: { serial: string }) {
  useLook();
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
  useLook();
  const all = unsent();
  if (!all.length) return null;
  const serials = inOrder([...new Set(all.map((c) => c.serial))]);
  const stale = serials.flatMap(gone);
  const noRight = all.filter((c) => barred(c) && !stale.includes(c));
  const waiting = all.filter((c) => !stale.includes(c) && !barred(c));
  const devices = new Set(waiting.map((c) => c.serial + " " + c.rf)).size;
  const rooms = new Set(waiting.map((c) => c.serial + " " + c.room)).size;
  // under "one" another Cube's choices are not filtered away: their Cube is named
  const elsewhere = oneCube.value ? waiting.filter((c) => c.serial !== shownCube()) : [];
  const count = (list: Choice[]) => new Set(list.map((c) => c.serial + " " + c.rf)).size;
  const other = count(elsewhere);
  const hidden = count(waiting.filter((c) => hides(c) && !elsewhere.includes(c)));
  return (
    <div class="house-draft">
      {!!waiting.length && <span role="status">{t("house.tray.selected", { devices: tn("house.devices", devices), rooms: tn("house.inRooms", rooms) })}</span>}
      {serials.map((s) => <Cost key={s} serial={s} />)}
      {!!hidden && <span class="muted small">{tn("house.tray.hidden", hidden)}</span>}
      {!!other && (
        <span class="muted small house-elsewhere">
          {tn("house.tray.otherCube", other, { cubes: serials.filter((s) => elsewhere.some((c) => c.serial === s)).map(cubeName).join(", ") })}
        </span>
      )}
      {leftDevices(stale).map((of) => (
        <div key={of[0].serial + of[0].rf + of[0].room} class="house-left">
          <span class="small">{leftWords(of)}</span>
          <button type="button" class="house-left-remove" onClick={() => {
            of.forEach(discard);
            lost(back);
          }}>{t("house.removeChoice")}</button>
        </div>
      ))}
      {!!noRight.length && (
        <div class="house-left">
          <span class="small" role="alert">{tn("house.lockNotSent", new Set(noRight.map((c) => c.serial + " " + c.rf)).size)}</span>
          <button type="button" class="house-left-remove" onClick={() => {
            noRight.forEach(discard);
            lost(back);
          }}>{t("house.removeChoice")}</button>
        </div>
      )}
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
export function Tray({ narrow, hides, back }: { narrow: boolean; hides: (c: Choice) => boolean; back: () => void }) {
  useLook();
  const jobs = orderedCubes().flatMap((c) => {
    const run = runOf(c.serial);
    // a restore that is over is told where it was started (backups/)
    return run && (isLive(run) || (run.kind !== "restore" && run.id && !dismissed.value.includes(run.id))) ? [{ serial: c.serial, run }] : [];
  });
  if (!jobs.length && !choices.value.length) return null;
  return (
    <section class="house-tray" aria-label={t("house.tray.label")}>
      {!!jobs.length && (
        <div class={narrow ? "house-jobs" : "house-jobs in-columns"}>
          {jobs.map((j) => <RunLine key={j.serial} serial={j.serial} run={j.run} short={narrow && !!unsent().length} back={back} />)}
        </div>
      )}
      <Draft hides={hides} back={back} />
    </section>
  );
}
