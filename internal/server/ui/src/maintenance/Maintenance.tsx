// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/maintenance/Maintenance.tsx
 *
 * Maintenance → Maintenance as a part, built once and updated in place,
 * in the owner's order: the announcement on the LAN and the Cube
 * intervals, each disabled until the settings are read, saved at once
 * and kept on while it saves, so that the focus stays on it, its line saying "Saved:" with the value, which goes
 * after a few seconds (useSetRow), the intervals on the shared list of
 * steps, their default first (StepSelect, AP ServerLimits v1.1, D14-A,
 * D15-A) (with settings), and under the refresh's Refresh
 * now, every Cube read again at once (with restart); the settings file
 * read again and the server's restart, which asks first,
 * with the settings that wait for the next start and what that
 * start refuses, which blocks nothing (with restart); the computer's
 * reboot with its delay, which asks naming it, and Take the reboot back
 * (with reboot); for an owner, the switch for the maintenance mode
 * (Switch.tsx, AP IncidentTools v1.1, Block 10); for an owner, "For all
 * users", its sessions ended and its passwords removed (ForAll.tsx, AP
 * IncidentTools v1.3, Block 7); and a Cube's factory
 * reset, which asks for the Cube's serial to be typed (with
 * factory.reset; FactoryReset.tsx). A load that comes in leaves the delay typed, a question and
 * the focus where they are; the card's head counts what waits for the
 * next start and says that start fails while it refuses the settings
 * file, which the restart's and the reboot's questions then say too.
 */

import { Fragment, type Ref } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Refusal, Setting } from "../api";
import { Notice, ResultLine, StateLine } from "../shared/badge";
import { durationLabel, parseGoDuration } from "../shared/duration";
import { MaintenanceSwitch } from "./Switch";
import { ForAll } from "./ForAll";
import { BY_APP } from "../shared/fixedby";
import { NumberField, Select } from "../shared/field";
import { Choices } from "../shared/choices";
import { BusyButton, busyProps, Question, useAsk, useSetRow } from "../shared/question";
import { StepSelect } from "../shared/steps";
import { ZoneList, zoneNamed } from "../shared/zones";
import { FactoryReset } from "./FactoryReset";
import {
  announceLine, cancelReboot, cubesLine, setCubesLoaded, languagesLine, setLanguages, zoneLine, setZone, INTERVALS, type Interval, intervalLine, intervalWaits, announceWaits, reboot, REBOOT_DELAY_MAX, rebootAsk, rebootDelay, refreshNow, reloadSettings, restart, restartAsk, runReboot, runRefreshNow, runRestart, saveInterval, setAnnounce, settings, waiting,
} from "./store";
import { type BadgeSpec, cardBadges } from "../shared/card";
import { useLook } from "../shared/look";

/**
 * Announce is the announcement on the LAN: Automatic, On or Off, and the
 * line under it, which the list names as its description: what it does,
 * and once it is read whether the server announces itself now, that a
 * change waits for the next start, or, where -announce or
 * MASSIMO_ANNOUNCE decides, the choice read-only with what sets it (AP
 * AnnounceSetting, D15-A); saved at once in its row, its line naming the
 * choice (useSetRow, AP ServerLimits v1.1, D18-A), disabled until it is
 * read (AP SteadyTests, D47-A).
 */
function Announce() {
  useLook();
  const v = settings.announce;
  const options: [string, string][] = [["auto", t("maint.announceAuto")], ["on", t("maint.announceOn")], ["off", t("maint.announceOff")]];
  const row = useSetRow(v ? v.value || "auto" : null, setAnnounce, {
    blank: "auto",
    line: announceLine,
    named: (x) => options.find(([o]) => o === x)?.[1] || x,
    failed: (error) => t("maint.announceFailed", { error }),
  });
  let text = t("maint.announceHint");
  if (v) {
    const now = t(v.in_effect === "on" ? "maint.announceNowOn" : "maint.announceNowOff");
    const by = v.fixed_by === BY_APP ? t("maint.announceFixedByApp") : t("maint.announceFixed", { by: v.fixed_by || "" });
    text = v.fixed_by ? by + " " + now : text + " " + (announceWaits(v) ? t("maint.announceWaits") : now);
  }
  return (
    <div class="announce-row needs-settings">
      <Select label={t("maint.announce")} id="announce-mode" labelCls="action-title" value={row.value} disabled={row.unread || !!v?.fixed_by}
        options={options} hint={text} hintId="announce-text" onChange={row.change} />
      <ResultLine id="announce-msg" cls="small cubes-msg" role="status" res={row.line} kept />
    </div>
  );
}

/**
 * ZoneRow is the server's time zone (AP Apartments v1.4, Block 4, D51-E):
 * a name or a fixed offset, typed or taken from the list the browser offers,
 * saved when the field is left or Enter is pressed (emptied, it is sent as
 * null and the server writes the system's own zone, which the line names), its line naming it
 * (useSetRow), disabled until read (with settings). The line under it says
 * what the zone is for, and, where the zone is one that names no place
 * (UTC, an offset, GMT, Etc/*, CET), that stays then do not follow summer
 * time, as the log's warning says.
 */
function ZoneRow() {
  useLook();
  const v = settings.zone;
  const row = useSetRow<string, HTMLInputElement>(v ? v.value : null, setZone, {
    blank: "",
    line: zoneLine,
    named: (x) => x || v?.default || "",
    failed: (error) => t("maint.zoneFailed", { error }),
  });
  const [typed, setTyped] = useState<string | null>(null);
  const commit = () => {
    const x = (typed ?? row.value).trim();
    setTyped(null);
    if (x !== row.value) row.change(x); // an emptied field is sent as null: the server writes the system's zone
  };
  const shown = typed ?? row.value;
  const warn = v && !zoneNamed(v.value);
  return (
    <div class="zone-row needs-settings">
      <label class="action-title" for="server-zone">{t("maint.zone")}</label>
      <input id="server-zone" type="text" class="mono" list="server-zone-names" autocomplete="off" spellcheck={false} maxLength={64} disabled={row.unread}
        aria-describedby="server-zone-text" value={shown} ref={row.ref as Ref<HTMLInputElement>} onInput={(ev) => setTyped(ev.currentTarget.value)} onChange={commit} />
      <ZoneList id="server-zone-names" />
      <p id="server-zone-text" class="muted small">{t("maint.zoneHint")}</p>
      {warn && <p class="notice small" id="server-zone-warn" role="note">{t("maint.zoneUnnamed")}</p>}
      <ResultLine id="server-zone-msg" cls="small cubes-msg" role="status" res={row.line} kept />
    </div>
  );
}

/**
 * LanguagesRow is the languages a name is offered in (labels.languages; AP
 * Apartments v1.4, Block 6, D20-A): a checkbox per UI language, none by
 * default, the list saved at once with each change and its line naming it
 * (useSetRow), disabled until read (with settings). A narrowing deletes no
 * label: the name fields show no row for a language left out, and its
 * labels stay.
 */
function LanguagesRow() {
  useLook();
  const v = settings.languages;
  const row = useSetRow<string, HTMLInputElement>(v ? v.value : null, setLanguages, {
    blank: "",
    line: languagesLine,
    named: (x) => (x ? x.split(",").map((l) => LANGUAGE_NAMES[l] || l).join(", ") : t("maint.languagesNone")),
    failed: (error) => t("maint.languagesFailed", { error }),
  });
  const chosen = row.value === "" ? [] : row.value.split(",");
  const options: [string, string, boolean?][] = Object.keys(LANGUAGE_NAMES).sort().map((l) => [l, LANGUAGE_NAMES[l], row.unread]);
  return (
    <div class="languages-row needs-settings">
      <p class="action-title" id="label-languages-title">{t("maint.languages")}</p>
      <Choices id="label-languages" look="check" label={t("maint.languages")} options={options} chosen={chosen}
        set={(l) => row.change(["de", "en", "fr", "it", "nl", "pl"].filter((x) => l.includes(x)).join(","))} />
      <p id="label-languages-text" class="muted small">{t("maint.languagesHint")}</p>
      <ResultLine id="label-languages-msg" cls="small cubes-msg" role="status" res={row.line} kept />
    </div>
  );
}

/**
 * CubesLoaded is how many Cubes a page loads at once (page.cubes_loaded, AP
 * HomePage v1.1, Block 6c): Automatic, the preset, which says what it is on
 * this server, All or One; saved at once in its row, as the announcement.
 */
function CubesLoaded() {
  useLook();
  const v = settings.cubesLoaded;
  const textOf = (value?: string) => t(value === "one" ? "maint.cubesOne" : "maint.cubesAll");
  const options: [string, string][] = [["auto", v?.auto ? t("maint.cubesAuto", { value: textOf(v.auto) }) : t("maint.announceAuto")],
    ["all", t("maint.cubesAll")], ["one", t("maint.cubesOne")]];
  const row = useSetRow(v ? v.value || "auto" : null, setCubesLoaded, {
    blank: "auto",
    line: cubesLine,
    named: (x) => options.find(([o]) => o === x)?.[1] || x,
    failed: (error) => t("maint.announceFailed", { error }),
  });
  return (
    <div class="cubes-loaded-row needs-settings">
      <Select label={t("maint.cubesLoaded")} id="cubes-loaded" labelCls="action-title" value={row.value} disabled={row.unread}
        options={options} hint={t("maint.cubesHint")} hintId="cubes-loaded-text" onChange={row.change} />
      <ResultLine id="cubes-loaded-msg" cls="small cubes-msg" role="status" res={row.line} kept />
    </div>
  );
}

/** stateLine says what an interval does, and once it is read this run's value, that a change waits for the restart, or what sets it. */
function stateLine(iv: Interval, v: Setting | null): string {
  if (!v) return t(iv.hint);
  const now = durationLabel(parseGoDuration(v.in_effect), t("maint.off"));
  const state = v.fixed_by ? t("maint.intervalFixed", { by: v.fixed_by, value: now })
    : intervalWaits(v) ? t("maint.intervalWaits", { value: now })
      : t("maint.intervalNow", { value: now });
  // a unit that ends in a full stop ("10 Sek.") ends the sentence too
  return t(iv.hint) + " " + state.replace(/\.\.$/, ".");
}

/**
 * IntervalRow is one Cube interval on the shared list of steps: its
 * default first, sent as null (AP ServerLimits v1.1, D15-A), the line
 * saying what it does, which the list names; read-only with what sets it
 * where a flag decides (as the announcement, AP AnnounceSetting, D15-A).
 */
function IntervalRow({ iv }: { iv: Interval }) {
  useLook();
  const v = settings.intervals[iv.key] || null;
  return (
    <StepSelect id={iv.id} title={t(iv.title)} cls="interval-row needs-settings" setting={v} read={parseGoDuration} steps={iv.steps} kind="duration"
      zero={t("maint.off")} hint={stateLine(iv, v)} save={(sec) => saveInterval(iv, sec)} line={intervalLine(iv)}
      failed={(error) => t("maint.intervalFailed", { error })} />
  );
}

/**
 * RefreshNow is the row under the refresh's interval (with restart, so
 * shown to a manager without the interval): Refresh now reads every Cube
 * the server serves again at once, one after the other, turning until
 * the last has answered, and each Cube's outcome shows under the row as
 * its answer comes (AP RefreshBatteries, D10-B).
 */
function RefreshNow() {
  useLook();
  const cubes = state.cubes;
  const said = refreshNow.said;
  return (
    <div class="action-row refresh-now needs-restart needs-cube-route">
      <div>
        <p class="action-title">{t("maint.refreshNowTitle")}</p>
        <p class="muted small">{t("maint.refreshNowText")}</p>
        <div class="refresh-results">
          {cubes.map((c) => <ResultLine key={c.serial} cls="small cubes-msg refresh-result" role="status" res={said[c.serial]} />)}
        </div>
      </div>
      <div class="actions">
        <button type="button" id="refresh-now" {...busyProps("", refreshNow.running, !cubes.length)} onClick={runRefreshNow}>{t("maint.refreshNow")}</button>
      </div>
    </div>
  );
}

/**
 * downUntilFixed is the restart's or the reboot's question, with the
 * sentence that the server stays down until the settings file is fixed
 * while the next start refuses it (AP StartConfiguration, D10-C): both
 * questions promise a server back otherwise.
 */
function downUntilFixed(question: string): string {
  return restart.refused.length ? question + " " + t("restart.confirmRefused") : question;
}

/**
 * refusalLine is one thing the next start refuses: its text in the page's
 * language by its code (refusalText), else the server's English, after
 * the settings it names where it names any (AP ErrorCauses, D2-A).
 */
function refusalLine(f: Refusal): string {
  const error = refusalText(f, "", f.error);
  return f.settings && f.settings.length ? t("restart.refusal", { names: f.settings.join(", "), error }) : error;
}

/**
 * Restart is the restart's row: what it does or why it is not offered,
 * its button, which asks first; then what waits for it, and what
 * the next start refuses, a line each, as text (refusalLine): the owner
 * reads it where the restart is asked for, and the button stays (AP
 * ReloadChecks, D8-B), its question saying the server stays down.
 */
function Restart() {
  useLook();
  const asking = useAsk<HTMLButtonElement>(restartAsk);
  const text = restart.text;
  const pending = restart.pending;
  const refused = restart.refused;
  return (
    <>
      <div ref={asking.row as Ref<HTMLDivElement>} class="action-row restart needs-restart">
        <div>
          <p class="action-title">{t("maint.restart")}</p>
          <StateLine id="restart-text" text={text ? text() : ""} cls="muted small" />
        </div>
        <div class="actions">
          <button ref={asking.ref} type="button" id="restart-btn" class={restart.shown ? undefined : "hidden"} disabled={restart.off} onClick={asking.ask}>
            {t("restart.button")}
          </button>
          {asking.asking && (
            <Question ask={asking} kind="warning" text={downUntilFixed(t("restart.confirm"))} yes={t("restart.button")}
              onYes={async () => {
                await runRestart();
                asking.done(false);
              }} />
          )}
        </div>
      </div>
      <Notice id="restart-pending" cls="small needs-restart" hidden={!pending.length} text={pending.length ? t("restart.pending", { names: pending.join(", ") }) : ""} />
      <Notice id="restart-refused" cls="small needs-restart restart-refused" role="status" hidden={!refused.length} text={refused.length ? t("restart.refused") : ""}>
        {refused.map((f, i) => <span key={i} class="restart-refusal">{refusalLine(f)}</span>)}
      </Notice>
    </>
  );
}

/**
 * Reboot is the reboot's row: what it does, why it is not offered, when
 * a reboot that waits comes or how the following goes; the delay, which
 * the question names, Reboot, which asks first, saying the server
 * stays down while the next start refuses the settings file, and Take the
 * reboot back.
 */
function Reboot() {
  useLook();
  const asking = useAsk<HTMLButtonElement>(rebootAsk);
  const delayRef = useRef<HTMLInputElement>(null);
  const text = reboot.text;
  const start = () => {
    const delay = rebootDelay();
    if (delay === null) {
      reboot.msg = { text: t("reboot.badDelay", { max: REBOOT_DELAY_MAX }), ok: false };
      delayRef.current?.focus();
      return;
    }
    reboot.msg = null;
    rebootAsk.delay = delay;
    asking.ask();
  };
  const delay = rebootAsk.delay;
  return (
    <div ref={asking.row as Ref<HTMLDivElement>} class="action-row reboot needs-reboot">
      <div>
        <p class="action-title">{t("maint.reboot")}</p>
        <StateLine id="reboot-text" text={text ? text() : ""} cls="muted small" />
        {reboot.shown && (
          <NumberField label={t("maint.rebootDelay")} id="reboot-delay" cls="reboot-delay" min={0} max={REBOOT_DELAY_MAX} step={1} unit={t("unit.seconds")}
            inputMode="numeric" value={reboot.delay} set={(v) => {
              reboot.delay = v;
            }} inputRef={delayRef} />
        )}
        <ResultLine id="reboot-msg" cls="small cubes-msg" role="status" res={reboot.msg} />
      </div>
      <div class="actions">
        <button ref={asking.ref} type="button" id="reboot-btn" class={reboot.shown ? undefined : "hidden"} disabled={reboot.off} onClick={start}>{t("reboot.button")}</button>
        <BusyButton id="reboot-cancel" cls={reboot.cancel ? "" : "hidden"} label={t("reboot.cancel")} run={cancelReboot} />
        {asking.asking && (
          <Question ask={asking} kind="warning" text={downUntilFixed(delay === 0 ? t("reboot.confirmNow") : tn("reboot.confirm", delay))} yes={t("reboot.button")}
            onYes={async () => {
              await runReboot(delay);
              asking.done(false);
            }} />
        )}
      </div>
    </div>
  );
}

/** Maintenance is the card's body, with its head's badges. */
export function Maintenance() {
  useLook();
  const n = waiting();
  const badge = n ? tn("maint.badge.pending", n) : "";
  const fails = restart.refused.length ? t("maint.badge.refused") : "";
  // the card's head counts what waits for the next start, and says that start fails while it refuses the settings file (D9-A)
  useLayoutEffect(() => {
    const list: BadgeSpec[] = [];
    if (badge) list.push({ text: badge, kind: "warn" });
    if (fails) list.push({ text: fails, kind: "warn" });
    cardBadges("sys-maint", list);
  }, [badge, fails]);
  const file = restart.file;
  return (
    <>
      <Announce />
      <CubesLoaded />
      <ZoneRow />
      <LanguagesRow />
      {INTERVALS.map((iv) => (
        <Fragment key={iv.key}>
          <IntervalRow iv={iv} />
          {iv.key === "refresh_interval" && <RefreshNow />}
        </Fragment>
      ))}
      <div class="action-row needs-restart">
        <div>
          <p class="action-title">{t("maint.file")}</p>
          <StateLine id="settings-file-text" text={file ? file() : ""} cls="muted small" kept />
          <ResultLine id="settings-reload-msg" cls="small cubes-msg" role="status" res={restart.reloaded} />
        </div>
        <div class="actions"><BusyButton id="settings-reload" label={t("maint.reload")} run={reloadSettings} /></div>
      </div>
      <Restart />
      <Reboot />
      <MaintenanceSwitch />
      <ForAll />
      <FactoryReset />
    </>
  );
}
