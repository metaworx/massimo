// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/Programmes.tsx
 *
 * The page Week programmes (#programmes; AP HouseSettings, Block 6): every
 * room's week over the Cubes shown, a room per row and a day per column,
 * equal weeks named by a letter; what is chosen collects in the selection
 * and goes by the foot's Review. Where the window is narrow, a card per
 * room with one day or the whole week. The values are the server's
 * (overview.ts); nothing is read while the page is not shown.
 */

import { useEffect, useRef, useState } from "preact/hooks";
import { Foldable } from "../shared/fold";
import { useLook } from "../shared/look";
import { page, setAddress } from "../shared/pages";
import { useLock } from "../shared/runlock";
import { lockOf, oneCube } from "../shared/runs";
import type { Choice } from "../shared/runselection";
import { Modal } from "../shared/dialog";
import { BudgetStrip } from "./budget";
import { cubesShown, FilterBar } from "./filterbar";
import { WeekEditor } from "./editor";
import { refocus, useGrid } from "./grid";
import { overviewOf, Reader, VIEW } from "./overview";
import { CopyWeek, Days, SetAll } from "./sheets";
import { Room, type Shared } from "./Room";
import { Tray } from "./tray";
import { addressOf, asked, filter, narrow, type Sheet, sheet, shownDay, whole } from "./view";
import { type DayKey, days, differing, keyOfWeek, lettersOf, type Row, rowsOf } from "./weeks";

/** How many rooms with the same week are named before the rest is counted. */
const NAMED = 3;

/** today is the browser's weekday among the editor's days. */
const today = (): DayKey => days()[(new Date().getDay() + 6) % 7];

/** Legend says what each letter is. */
function Legend({ letters }: { letters: ReturnType<typeof lettersOf> }) {
  useLook();
  const [open, setOpen] = useState(false);
  if (!letters.size) return null;
  return (
    <Foldable cls="week-legend" open={open} onToggle={setOpen} summary={t("programmes.legend")}>
      {open && (
        <ul>
          {[...letters.values()].map((l) => (
            <li key={l.letter} data-letter={l.letter}>
              <span class="week-letter">{l.letter}</span>
              <Days week={l.week} />
            </li>
          ))}
        </ul>
      )}
    </Foldable>
  );
}

/** sameAs is what a row says of the other rooms that have its week. */
function sameAs(all: Row[], row: Row): string {
  const key = keyOfWeek(row.week || {});
  const others = all.filter((r) => r.key !== row.key && r.week && keyOfWeek(r.week) === key);
  if (!others.length) return t("programmes.ownWeek");
  const names = others.slice(0, NAMED).map((r) => (r.serial === row.serial ? r.name : cubeName(r.serial) + ": " + r.name)).join(", ");
  return others.length > NAMED ? t("programmes.sameAsMore", { rooms: names, n: others.length - NAMED }) : t("programmes.sameAs", { rooms: names });
}

/** DayChoice is a narrow window's One day or Whole week, and the day. */
function DayChoice({ day }: { day: DayKey }) {
  useLook();
  return (
    <div class="week-view">
      <div class="week-toggle" role="group" aria-label={t("programmes.viewChoice")}>
        <button type="button" class="week-one" aria-pressed={!whole.value} onClick={() => {
          whole.value = false;
        }}>{t("programmes.oneDay")}</button>
        <button type="button" class="week-all" aria-pressed={whole.value} onClick={() => {
          whole.value = true;
        }}>{t("programmes.wholeWeek")}</button>
      </div>
      {!whole.value && (
        <div class="week-days" role="group" aria-label={t("programmes.dayShown")}>
          {days().map((d) => (
            <button key={d} type="button" data-day={d} aria-pressed={d === day} title={t("day." + d)} onClick={() => {
              shownDay.value = d;
            }}>{t("dayShort." + d)}</button>
          ))}
        </div>
      )}
    </div>
  );
}

/** titleOf is the title of the dialog open over the page. */
function titleOf(s: Sheet | null): string {
  if (!s) return "";
  return t(s.kind === "week" ? "programmes.editWeek" : s.kind === "copy" ? "programmes.copyTo" : "programmes.setAllTitle");
}

/** SetAllButton opens Set for all over the rows shown; with every one of their Cubes being sent to it says why not. */
function SetAllButton({ rows }: { rows: Row[] }) {
  useLook();
  const free = rows.filter((r) => !lockOf(r.serial));
  const lock = useLock(free.length ? "" : rows[0]?.serial || "");
  if (!rows.length) return null;
  return (
    <div class="week-all-rooms">
      <button type="button" class="week-set-all-open" aria-disabled={lock.locked ? "true" : undefined} onClick={(ev) => {
        if (lock.locked) return lock.press(ev.currentTarget);
        sheet.value = { kind: "all" };
      }}>{tn("programmes.setAll", free.length || rows.length)}</button>
      {lock.hint}
    </div>
  );
}

/** Page is the page while it is shown. */
function Page() {
  useLook();
  const f = filter.value;
  const shown = cubesShown(f);
  const cubes = shown.map((serial) => {
    const { data, error, awaited } = overviewOf(serial);
    return { serial, data, error, rows: data ? rowsOf(serial, data, awaited) : [] };
  });
  const all = cubes.flatMap((c) => c.rows);
  const visible = f.differing ? all.filter(differing) : all;
  const letters = lettersOf(all);
  const one = narrow.value && !whole.value;
  const day = shownDay.value || today();
  const rowShared: Shared = { letters, same: (row) => sameAs(all, row), cols: one ? [day] : days(), named: narrow.value && whole.value };
  const grid = useRef<HTMLTableElement>(null);
  const loaded = cubes.some((c) => c.data);
  useGrid(grid, loaded);

  // a page that follows one Cube chooses the one its address named; else the address says what is shown
  const serial = state.serial;
  // biome-ignore lint/correctness/useExhaustiveDependencies: asked again once the mode, the address' Cube or the Cubes change
  useEffect(() => {
    const cube = asked.peek();
    if (!oneCube.value || !cube || !state.cubes.some((c) => c.serial === cube)) return;
    asked.value = "";
    if (cube !== state.serial) selectCube(cube);
  }, [oneCube.value, asked.value, state.cubes]);
  // biome-ignore lint/correctness/useExhaustiveDependencies: what addressOf reads
  useEffect(() => {
    if (!oneCube.value || !asked.peek()) setAddress(addressOf(), "replace");
  }, [serial, f.cube, oneCube.value, asked.value]);
  // the page left, its dialog is gone
  useEffect(() => () => {
    sheet.value = null;
  }, []);

  const keys = new Set(visible.map((r) => r.key));
  const hides = (c: Choice) => !shown.includes(c.serial) || (!!overviewOf(c.serial).data && !keys.has(c.serial + "-" + c.room));
  const open = sheet.value;
  const rowOf = (key: string) => all.find((r) => r.key === key);
  const unread = cubes.filter((c) => !c.data).map((c) => c.serial);
  const close = () => {
    const was = sheet.peek();
    sheet.value = null;
    if (was && was.kind !== "all") refocus(was.row);
  };
  const differ = all.reduce((n, r) => n + r.differing.filter((d) => keyOfWeek(d.week) !== keyOfWeek(r.week || {})).length, 0);
  const weeks = new Set(all.flatMap((r) => (r.week ? [keyOfWeek(r.week)] : []))).size;
  const heading = () => document.querySelector<HTMLElement>("#programmes h2");

  return (
    <>
      {shown.map((s) => <Reader key={s} serial={s} />)}
      <div class="week-title">
        <h2 tabIndex={-1}>{t("programmes.title")}</h2>
        {loaded && (
          <p class="muted small week-summary">
            {[tn("programmes.rooms", all.length), tn("programmes.weeks", weeks), tn("programmes.differing", differ)].join(" · ")}
          </p>
        )}
      </div>
      <FilterBar filter={f} set={(next) => {
        filter.value = next;
      }} />
      <BudgetStrip shown={shown} narrow={narrow.value} />
      <SetAllButton rows={visible} />
      {narrow.value && <DayChoice day={day} />}
      <Legend letters={letters} />
      <table ref={grid} class={one ? "week-grid one-day" : "week-grid"} role="grid" aria-label={t("programmes.gridLabel")}>
        <thead>
          <tr role="row">
            <th role="columnheader" scope="col">{t("programmes.room")}</th>
            {rowShared.cols.map((d) => <th key={d} role="columnheader" scope="col"><abbr title={t("day." + d)}>{t("dayShort." + d)}</abbr></th>)}
          </tr>
        </thead>
        {cubes.map((c) => {
          const rows = c.rows.filter((r) => keys.has(r.key));
          return [
            <tbody key={c.serial} class="week-cube" data-cube={c.serial}>
              <tr role="row">
                <th role="rowheader" colSpan={rowShared.cols.length + 1}>
                  <span class="week-cube-name">{cubeName(c.serial)}</span> <span class="muted small mono">{c.serial}</span>
                  {c.error && <span class="small week-error" role="alert"> {c.error}</span>}
                  {!c.data && !c.error && <span class="muted small" role="status"> {t("house.loading")}</span>}
                  {c.data && !rows.length && <span class="muted small"> {t(f.differing && c.rows.length ? "programmes.noDifference" : "programmes.empty")}</span>}
                </th>
              </tr>
            </tbody>,
            ...rows.map((r) => <Room key={r.key} row={r} shared={rowShared} />),
          ];
        })}
      </table>
      <Tray narrow={narrow.value} hides={hides} back={() => (grid.current?.querySelector<HTMLElement>('[tabindex="0"]') || heading())?.focus()} />
      <Modal shown={!!open} title={titleOf(open)} cls="house-dialog week-dialog" onClose={close}>
        {open?.kind === "week" && <WeekEditor row={() => rowOf(open.row)} day={open.day} close={close} />}
        {open?.kind === "copy" && <CopyWeek row={() => rowOf(open.row)} rows={all} close={close} />}
        {open?.kind === "all" && <SetAll rows={visible} all={all} unread={unread} close={close} />}
      </Modal>
    </>
  );
}

/** Programmes is the page, drawn while it is shown. */
export function Programmes() {
  useLook();
  return page.value === VIEW ? <Page /> : null;
}
