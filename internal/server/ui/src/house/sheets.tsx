// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/sheets.tsx
 *
 * The dialogs of the week programmes that choose for several rooms (AP
 * HouseSettings, Block 6): Copy to…, a room's days to other rooms, and Set
 * for all rooms shown, a present programme or a new week. Both only add to
 * the selection, and leave out the Cubes being sent to.
 */

import { useState } from "preact/hooks";
import { StateLine } from "../shared/badge";
import { lockOf } from "../shared/runs";
import { checked, Editor, useEditor } from "./editor";
import { DayBar, dayText } from "./weekbar";
import { type DayKey, days, keyOfWeek, lettersOf, type Row, setDays, type Week } from "./weeks";
import { dayName, lines } from "./words";

/** How many rooms of a letter are named before the rest is counted. */
const NAMED = 3;

/** Days shows a week's days with the same programme on one line, a bar and its words. */
export function Days({ week }: { week: Week }) {
  return (
    <ul>
      {lines(days().map((d) => ({ field: "program." + d, new: week[d] }))).map((line) => (
        <li key={line.field}>
          <span class="week-legend-days">{(line.days || []).map(dayName).join(", ")}</span>
          <DayBar points={line.new as never} />
          <span class="small">{dayText(line.new as never)}</span>
        </li>
      ))}
    </ul>
  );
}

/** Foot is Cancel and Add to selection, off while there is nothing to add. */
function Foot({ off, choose, close }: { off: boolean; choose: () => void; close: () => void }) {
  return (
    <div class="actions house-foot">
      <button type="button" class="week-cancel" onClick={close}>{t("action.cancel")}</button>
      <button type="button" class="week-choose primary" aria-disabled={off ? "true" : undefined} onClick={() => {
        if (!off) choose();
      }}>{t("programmes.choose")}</button>
    </div>
  );
}

/** toggled is the set with key in it or not. */
function toggled<T>(set: Set<T>, key: T): Set<T> {
  const next = new Set(set);
  if (!next.delete(key)) next.add(key);
  return next;
}

/** CopyWeek copies days of a room's week to the rooms ticked. */
export function CopyWeek({ from, rows, close }: { from: Row; rows: Row[]; close: () => void }) {
  const [rooms, setRooms] = useState(new Set<string>());
  const [which, setDaysTicked] = useState(() => new Set(days()));
  const others = rows.filter((r) => r.key !== from.key);
  const free = others.filter((r) => !lockOf(r.serial));
  const targets = free.filter((r) => rooms.has(r.key));
  const serials = [...new Set(others.map((r) => r.serial))];
  const week = from.next;
  if (!week) return null;
  const choose = () => {
    for (const r of targets) setDays(r, r.devices, week, days().filter((d) => which.has(d)));
    close();
  };
  return (
    <div class="week-copy-to">
      <p class="muted small">{t("programmes.copy.from", { room: cubeName(from.serial) + " · " + from.name })}</p>
      <fieldset class="week-pick week-pick-rooms">
        <legend>{t("programmes.copy.rooms")}</legend>
        <div class="week-quick">
          <button type="button" class="week-rooms-all" onClick={() => setRooms(new Set(free.map((r) => r.key)))}>{t("programmes.copy.all")}</button>
          <button type="button" class="week-rooms-none" onClick={() => setRooms(new Set())}>{t("programmes.copy.none")}</button>
        </div>
        {serials.map((serial) => (
          <div key={serial} class="week-pick-cube" data-cube={serial}>
            {serials.length > 1 && <p class="small"><strong>{cubeName(serial)}</strong>{lockOf(serial) ? " · " + t("programmes.copy.locked") : ""}</p>}
            {serials.length === 1 && lockOf(serial) && <p class="small">{t("programmes.copy.locked")}</p>}
            {others.filter((r) => r.serial === serial).map((r) => (
              <label key={r.key} class="week-check">
                <input type="checkbox" name="room" value={r.key} checked={!lockOf(serial) && rooms.has(r.key)} disabled={!!lockOf(serial)}
                  onChange={() => setRooms(toggled(rooms, r.key))} />
                <span>{r.name}</span>
              </label>
            ))}
          </div>
        ))}
      </fieldset>
      <fieldset class="week-pick week-pick-days">
        <legend>{t("programmes.copy.days")}</legend>
        <div class="week-quick">
          <button type="button" class="week-days-all" onClick={() => setDaysTicked(new Set(days()))}>{t("programmes.copy.all")}</button>
          <button type="button" class="week-days-none" onClick={() => setDaysTicked(new Set<DayKey>())}>{t("programmes.copy.none")}</button>
        </div>
        {days().map((d) => (
          <label key={d} class="week-check">
            <input type="checkbox" name="day" value={d} checked={which.has(d)} onChange={() => setDaysTicked(toggled(which, d))} />
            <span>{t("day." + d)}</span>
          </label>
        ))}
      </fieldset>
      <Foot off={!targets.length || !which.size} choose={choose} close={close} />
    </div>
  );
}

/** named are the rooms of a week in words, the Cube said where there are several. */
function named(rooms: Row[], several: boolean): string {
  const names = rooms.slice(0, NAMED).map((r) => (several ? cubeName(r.serial) + ": " : "") + r.name).join(", ");
  return rooms.length > NAMED ? names + ", +" + (rooms.length - NAMED) : names;
}

/** NewWeek is the editor on a week of its own. */
function NewWeek({ made }: { made: (model: WeekModel) => void }) {
  const { model, element } = useEditor(null);
  made(model);
  return <Editor element={element} model={model} />;
}

/** SetAll chooses one week for every room shown, rows those, all the rows whose weeks can be taken. */
export function SetAll({ rows, all, close }: { rows: Row[]; all: Row[]; close: () => void }) {
  const letters = [...lettersOf(all.map((r) => ({ ...r, next: r.week, differing: [] }))).entries()];
  const [pick, setPick] = useState(() => letters[0]?.[0] || "");
  const [made] = useState<{ model?: WeekModel }>({});
  const [error, setError] = useState("");
  const targets = rows.filter((r) => !lockOf(r.serial));
  const left = [...new Set(rows.filter((r) => lockOf(r.serial)).map((r) => r.serial))];
  const several = new Set(all.map((r) => r.serial)).size > 1;
  // a letter whose week no room has any more gives way to the new week
  const present = letters.find(([key]) => key === pick)?.[1];
  const choose = () => {
    let week: Week | undefined = present?.week;
    if (!week) {
      const model = made.model;
      if (!model) return;
      const wrong = checked(model, days());
      if (wrong) return setError(wrong);
      week = model.days as never;
    }
    for (const r of targets) setDays(r, r.devices, week as Week, days());
    close();
  };
  return (
    <div class="week-set-all">
      <label class="week-pick-week">
        <span>{t("programmes.all.week")}</span>
        <select name="week" value={present ? pick : ""} onChange={(ev) => {
          setPick(ev.currentTarget.value);
          setError("");
        }}>
          {letters.map(([key, l]) => (
            <option key={key} value={key}>{t("programmes.all.ofLetter", { letter: l.letter, rooms: named(all.filter((r) => r.week && keyOfWeek(r.week) === key), several) })}</option>
          ))}
          <option value="">{t("programmes.all.new")}</option>
        </select>
      </label>
      {present ? <div class="week-preview"><Days week={present.week} /></div> : <NewWeek made={(m) => {
        made.model = m;
      }} />}
      <p class="week-count">{tn("programmes.all.count", targets.length)}</p>
      {!!left.length && <p class="small week-left-out">{t("programmes.all.left", { cubes: left.map(cubeName).join(", ") })}</p>}
      <StateLine text={error} ok={false} cls="small" role="alert" />
      <Foot off={!targets.length} choose={choose} close={close} />
    </div>
  );
}
