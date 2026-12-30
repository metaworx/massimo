// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/Room.tsx
 *
 * A room's rows in the grid of the week programmes (AP HouseSettings,
 * Block 6): the room's name, which opens its week in the editor, its
 * letter, its marks and ⋯, a bar per day, and under it a row for each
 * thermostat that differs, with Take the room's, Give it to the room and
 * Take back. A chosen day shows what the device has and what it gets, and
 * says that it is not sent. While the Cube is being sent to, what would
 * change it is aria-disabled and says why.
 */

import { useRef } from "preact/hooks";
import { Badge } from "../shared/badge";
import { Dots } from "../shared/dots";
import { useLook } from "../shared/look";
import { MenuItem } from "../shared/menu";
import { type Lock, useLock } from "../shared/runlock";
import { refocus } from "./grid";
import { sheet } from "./view";
import { DayBar, dayText } from "./weekbar";
import { choosable, type DayKey, days, differsOn, keyOfWeek, type Mark, type Row, setDays, takeBack, type Thermo, type Week } from "./weeks";
import { fieldNames } from "./words";

/** What the rows share: the letters, the rooms with the same week, and the days shown as columns. */
export interface Shared {
  letters: Map<string, { letter: string }>;
  same: (row: Row) => string;
  cols: DayKey[];
  /** Each day's cell says its day: a narrow window's week has no column heads. */
  named: boolean;
}

const equal = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/** Marks are what the server says of a week, in words. */
function Marks({ marks }: { marks: Mark[] }) {
  useLook();
  if (!marks.length) return null;
  return (
    <span class="week-marks">
      {marks.map((m) => <Badge key={m} kind="warn" text={t("programmes.mark." + m)} />)}
    </span>
  );
}

/** Letter is a week's letter, the one to come after it where a choice changes it. */
function Letter({ letters, week, next }: { letters: Shared["letters"]; week: Week | null; next: Week | null }) {
  useLook();
  const of = (w: Week) => letters.get(keyOfWeek(w))?.letter || "?";
  if (!week || !next) return null;
  const now = of(week);
  const then = of(next);
  return (
    <span class="week-letter">
      <span class="visually-hidden">{t("programmes.letter")} </span>
      {now === then ? now : now + " → " + then}
    </span>
  );
}

/** cellWords are what a screen reader is told of a day. */
function cellWords(who: string, day: DayKey, week: Week, next: Week, sending: boolean): string {
  const at = { room: who, day: t("day." + day) };
  if (equal(week[day], next[day])) return t("programmes.cell", { ...at, value: dayText(week[day]) });
  return t(sending ? "programmes.cellInRun" : "programmes.cellChange", { ...at, old: dayText(week[day]), value: dayText(next[day]) });
}

/** Bars are a day's bar, or the one it has and the one it gets; words is what a screen reader is told in their place. */
function Bars({ words, week, next, day, named }: { words: string; week: Week; next: Week; day: DayKey; named: boolean }) {
  useLook();
  const chosen = !equal(week[day], next[day]);
  return (
    <>
      <span class="visually-hidden">{words}</span>
      {named && <span class="week-day-name" aria-hidden="true">{t("dayShort." + day)}</span>}
      <span class="week-bars">
        <DayBar points={week[day]} cls={chosen ? "week-old" : undefined} />
        {chosen && <span class="week-arrow" aria-hidden="true">↓</span>}
        {chosen && <DayBar points={next[day]} cls="week-new" />}
      </span>
    </>
  );
}

/** held are the attributes of a control that would change a Cube being sent to. */
const held = (lock: Lock) => (lock.locked ? "true" : undefined);

/** RoomRow is the room's own row. */
function RoomRow({ row, shared, lock }: { row: Row; shared: Shared; lock: Lock }) {
  useLook();
  const menu = useRef<HTMLElement>(null);
  const act = (control: HTMLElement, fn: () => void) => (lock.locked ? lock.press(control) : fn());
  const open = (day?: DayKey) => {
    sheet.value = { kind: "week", row: row.key, day };
  };
  const unsent = row.chosen || row.sending;
  return (
    <tr role="row" class="week-row" data-row={row.key}>
      <th role="rowheader" scope="row">
        <div class="week-head">
          <button type="button" class="week-name" data-nav="name" data-col="0" aria-disabled={held(lock)}
            onClick={(ev) => act(ev.currentTarget, () => open())}>{row.name}</button>
          <Letter letters={shared.letters} week={row.week} next={row.next} />
          <Dots label={t("programmes.actionsFor", { room: row.name })} summaryRef={menu} cls="week-menu">
            <MenuItem cls="week-edit" label={t("programmes.editWeek")} held={lock.locked}
              onClick={() => act(menu.current as HTMLElement, () => open())} />
            {row.next && <MenuItem cls="week-copy" label={t("programmes.copyTo")} held={lock.locked}
              onClick={() => act(menu.current as HTMLElement, () => {
                sheet.value = { kind: "copy", row: row.key };
              })} />}
          </Dots>
        </div>
        <p class="muted small week-same">{row.week ? shared.same(row) : t("programmes.notRead")}</p>
        <Marks marks={row.marks} />
        {unsent && (
          <p class="small week-pending">
            <strong>{t(row.chosen ? "programmes.notSent" : "programmes.inRun")}</strong>
            {row.chosen && (
              <button type="button" class="week-back" data-nav="back" data-col="0" onClick={() => {
                takeBack(row);
                refocus(row.key);
              }}>{t("programmes.takeBack")}</button>
            )}
          </p>
        )}
        {lock.hint}
      </th>
      {shared.cols.map((day) => {
        const col = days().indexOf(day) + 1;
        const week = row.week;
        const next = row.next;
        return (
          <td role="gridcell" key={day} data-day={day}>
            {week && next ? (
              <button type="button" class={equal(week[day], next[day]) ? "week-cell" : "week-cell changed"} data-nav="day" data-col={col}
                aria-disabled={held(lock)}
                onClick={(ev) => act(ev.currentTarget, () => open(day))}>
                <Bars words={cellWords(row.name, day, week, next, row.sending)} week={week} next={next} day={day} named={shared.named} />
              </button>
            ) : <span class="muted small" data-nav="day" data-col={col}>–</span>}
          </td>
        );
      })}
    </tr>
  );
}

/** DeviceRow is the row of a thermostat that differs from its room. */
function DeviceRow({ row, device, shared, lock }: { row: Row; device: Thermo; shared: Shared; lock: Lock }) {
  useLook();
  const act = (control: HTMLElement, fn: () => void) => {
    if (lock.locked) return lock.press(control);
    fn();
    refocus(row.key + "-" + device.rf);
  };
  const on = differsOn(row, device);
  const who = (device.wall ? "WT " : "RT ") + device.name;
  const can = choosable(row, device);
  return (
    <tr role="row" class="week-device" data-row={row.key + "-" + device.rf} data-rf={device.rf}>
      <th role="rowheader" scope="row">
        <p class="small week-differs">{t("programmes.differs", { device: who, days: fieldNames(on.map((d) => "program." + d)) })}</p>
        <Marks marks={device.marks} />
        <div class="week-actions">
          {can && (
            <button type="button" class="week-take" data-nav="take" data-col="0" aria-disabled={held(lock)}
              onClick={(ev) => act(ev.currentTarget, () => setDays(row, [device], row.next as Week, days(), true))}>{t("programmes.takeRooms")}</button>
          )}
          {can && row.devices.length > 1 && (
            <button type="button" class="week-give" data-nav="give" data-col="0" aria-disabled={held(lock)}
              onClick={(ev) => act(ev.currentTarget, () => setDays(row, row.devices.filter((d) => d.rf !== device.rf), device.week, days()))}>
              {t("programmes.giveRoom")}
            </button>
          )}
          {device.chosen && (
            <button type="button" class="week-back" data-nav="back" data-col="0" onClick={() => {
              takeBack(row, device.rf);
              refocus(row.key + "-" + device.rf);
            }}>{t("programmes.takeBack")}</button>
          )}
        </div>
      </th>
      {shared.cols.map((day) => (
        <td role="gridcell" key={day} data-day={day} class={on.includes(day) ? "week-own" : "week-as-room"} data-nav="day" data-col={days().indexOf(day) + 1}>
          <Bars words={cellWords(who, day, device.week, device.next, device.sending)} week={device.week} next={device.next} day={day} named={shared.named} />
        </td>
      ))}
    </tr>
  );
}

/** Room is a room's rows, a card where the window is narrow. */
export function Room({ row, shared }: { row: Row; shared: Shared }) {
  const lock = useLock(row.serial);
  return (
    <tbody class="week-room" data-cube={row.serial} data-room={row.id}>
      <RoomRow row={row} shared={shared} lock={lock} />
      {row.differing.map((d) => <DeviceRow key={d.rf} row={row} device={d} shared={shared} lock={lock} />)}
    </tbody>
  );
}
