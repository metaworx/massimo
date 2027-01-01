// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/editor.tsx
 *
 * A room's week in the editor of the room's tile (<massimo-week-program>,
 * week-program.js), choosing into the selection in place of sending (AP
 * HouseSettings, Block 6): the days changed are chosen for every
 * thermostat of the room.
 */

import { useRef, useState } from "preact/hooks";
import { StateLine } from "../shared/badge";
import { Island } from "../shared/island";
import { useLook } from "../shared/look";
import { useLock } from "../shared/runlock";
import { oneCube } from "../shared/runs";
import { shownCube } from "./view";
import { type DayKey, days, type Row, setDays } from "./weeks";

/** useEditor is an editor on the model made of week, the day given open. */
export function useEditor(week: Row["next"], day?: DayKey): { model: WeekModel; element: MassimoWeekProgram } {
  const [made] = useState(() => {
    const model = MassimoWeekProgram.model(week as never);
    if (day) MassimoWeekProgram.selectDay(model, day);
    const element = document.createElement("massimo-week-program") as MassimoWeekProgram;
    element.kit = weekKit();
    element.model = model;
    element.storedOn = "";
    return { model, element };
  });
  return made;
}

/** Editor places the editor with its resets. */
export function Editor({ element, model }: { element: MassimoWeekProgram; model: WeekModel }) {
  return (
    <>
      <Island cls="prog-slot" keys={[element]} fill={(el) => {
        if (element.parentElement !== el) el.replaceChildren(element);
        else element.render();
      }} />
      <Island cls="prog-resets" keys={[model]} fill={(el) => el.replaceChildren(...element.resetControls())} />
    </>
  );
}

/** checked says why one of the days cannot be chosen, "" where all can, its switch points put in order. */
export function checked(model: WeekModel, which: string[]): string {
  for (const day of which) {
    MassimoWeekProgram.sortPoints(model.days[day]);
    const error = MassimoWeekProgram.validateDay(model.days[day], t);
    if (error) return t("prog.dayError", { day: t("dayShort." + day), error });
  }
  return "";
}

/** WeekEditor is the dialog's content for a room, row the room as it is when asked. */
export function WeekEditor({ row, day, close }: { row: () => Row | undefined; day?: DayKey; close: () => void }) {
  useLook();
  const [first] = useState(row);
  const { model, element } = useEditor(first?.next || null, day);
  const [error, setError] = useState("");
  const lock = useLock(first?.serial || "");
  const button = useRef<HTMLButtonElement>(null);
  const choose = () => {
    if (lock.locked) return lock.press(button.current as HTMLElement);
    const changed = MassimoWeekProgram.dirtyDays(model).filter((d) => days().includes(d as DayKey)) as DayKey[];
    const wrong = checked(model, changed);
    if (wrong) return setError(wrong);
    // under "one" another Cube shown meanwhile takes its rooms from the page: the edit is still of its own room
    const other = oneCube.peek() && first && first.serial !== shownCube() && state.cubes.some((c) => c.serial === first.serial);
    const now = row() || (other ? first : undefined);
    // the edit stays where its room is gone
    if (!now) return setError(t("programmes.roomGone", { room: first?.name || "" }));
    setDays(now, now.devices, model.days as never, changed);
    close();
  };
  if (!first) return null;
  return (
    <div class="week-editor">
      <p class="muted small">{cubeName(first.serial)} · {first.name}</p>
      <Editor element={element} model={model} />
      <p class="muted small">{t("programmes.chooseNote")}</p>
      <StateLine text={error} ok={false} cls="small" role="alert" />
      <div class="actions house-foot">
        <button type="button" class="week-cancel" onClick={close}>{t("action.cancel")}</button>
        <button ref={button} type="button" class="week-choose primary" aria-disabled={lock.locked ? "true" : undefined} onClick={choose}>{t("programmes.choose")}</button>
      </div>
      {lock.hint}
    </div>
  );
}
