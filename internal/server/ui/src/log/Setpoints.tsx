// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/log/Setpoints.tsx
 *
 * The log's view of setpoint changes (AP SetpointHistory v1.3, Block 6),
 * in the log's page in place of the log: the changes of one room's or one
 * device's setpoints, each as time, from → to, the mode where it changed
 * and the source; how far back, the week programme's switch, the way back
 * to the whole log, and Older. The entries are shared/setpoints.ts'.
 */

import { Select, Switch } from "../shared/field";
import { Icon } from "../shared/icon";
import { useLook } from "../shared/look";
import { setAddress } from "../shared/pages";
import { type SetpointEntry, type SetpointRow, setpointSource, setpointText, setpointUntil } from "../shared/setpoints";
import { Tip } from "../shared/tip";
import { roomName } from "../model/device";
import { logHash } from "./address";
import { rangeOptions } from "./choices";
import { LOG_COUNT_RANGE, LOG_RANGES } from "./kinds";
import { Line } from "./Line";
import { errorLine } from "./lines";
import { chooseSetpoints, leaveSetpoints, olderSetpoints, roomWithUid, setpointData, setpointEntries, shownDevice, viewRooms } from "./setpointsStore";
import { logState } from "./state";
import { focusHead, loadLog } from "./store";
import { logDevice, logDeviceName, logNamePath, logWord } from "./text";

/** lineOf is as much of a log line as names a row's device (text.ts). */
function lineOf(r: SetpointRow) {
  return { ...errorLine(""), kind: "state", device: r.rf, serial: r.serial, state: { name: r.name, type: r.type } };
}

/** deviceSeen names the device seen first by its kind, RT or WT, and its name, else its S/N. */
function deviceSeen(r: SetpointRow): string {
  const d = state.apt ? shownDevice(r.rf)?.d : logDevice(r.rf);
  const type = d?.type || r.type;
  const kind = type === "wall_thermostat" ? "WT " : type.startsWith("radiator_thermostat") ? "RT " : "";
  return kind + (d?.name || r.name || r.serial || r.rf);
}

/** named is an entry's device by its room and name: an apartment's from its rooms, a Cube's as the log names it. */
function entryDevice(r: SetpointRow): string {
  if (!state.apt) return logDeviceName(lineOf(r));
  const shown = shownDevice(r.rf);
  const name = shown?.d.name || r.name || r.serial || r.rf;
  return shown?.room ? logNamePath(roomName(shown.room.id, shown.room.name), name) : name;
}

/** Entry is one change; named says that the view is of no room or device, so that each entry names its own. */
function Entry({ entry, named }: { entry: SetpointEntry; named: boolean }) {
  useLook();
  const source = setpointSource(entry, deviceSeen(entry.first));
  const until = setpointUntil(entry);
  // "holiday until …" says the mode too
  const mode = until && entry.mode === "vacation" ? "" : entry.mode;
  return (
    <div class="log-line sp-entry" data-set-by={entry.first.setBy}>
      <span class="log-time mono">{fmtTimeOfDay(new Date(entry.first.time))}</span>
      {named && <span class="log-device">{entryDevice(entry.first)}</span>}
      <span class="sp-change">{setpointText(entry)}</span>
      {mode && <span class="sp-mode">{logWord("log.mode.", mode)}</span>}
      {until && <span class="sp-until">{until}</span>}
      <span class="sp-source">
        {entry.first.setBy === "device" ? (
          <Tip text={t("setpoints.deviceHelp")} label={source} cls="sp-help">
            <Icon symbol="icon-help" cls="hi" />
          </Tip>
        ) : source}
      </span>
    </div>
  );
}

/** title names the view's room or device, where the page knows it. */
function title(room: string, device: string): string {
  const r = roomWithUid(room);
  let name = r ? roomName(r.id, r.name) : "";
  if (device) {
    const shown = shownDevice(device);
    const own = shown?.d.name || device;
    name = shown?.room ? logNamePath(roomName(shown.room.id, shown.room.name), own) : own;
  }
  return name ? t("setpoints.titleOf", { name }) : t("setpoints.title");
}

/** nothing says why the view is empty: its room or device is not this Cube's or apartment's, or it has no change. */
function nothing(room: string, device: string): string {
  if (viewRooms()) {
    if (room && !roomWithUid(room)) return t(state.apt ? "setpoints.noRoomApartment" : "setpoints.noRoom");
    if (device && !shownDevice(device)) return t(state.apt ? "setpoints.noDeviceApartment" : "setpoints.noDevice");
  }
  return t("setpoints.none");
}

/** wholeLog leaves the view for the plain log, as a new entry of the history, so that Back returns. */
function wholeLog(): void {
  leaveSetpoints();
  setAddress(logHash());
  focusHead();
  void loadLog();
}

/** Setpoints is the view; nothing while it is off. */
export function Setpoints() {
  useLook();
  const v = logState.setpoints;
  if (!v) return null;
  const d = setpointData.value;
  const entries = setpointEntries.value;
  const named = !v.room && !v.device;
  return (
    <>
      <header class="tile-head sp-head">
        <h2 tabIndex={-1}>{title(v.room, v.device)}</h2>
        <Select row={false} id="sp-range" aria={t("log.rangeAria")} options={rangeOptions()} value={v.range}
          onChange={(range) => chooseSetpoints({ range: LOG_RANGES.includes(range) ? range : LOG_COUNT_RANGE }, logHash)} />
        <Switch row={false} id="sp-program" label={t("setpoints.program")} checked={v.show === "all"}
          onChange={(on) => chooseSetpoints({ show: on ? "all" : "no_program" }, logHash)} />
        <button type="button" id="sp-whole" class="subtle" onClick={wholeLog}>
          {t("setpoints.wholeLog")}
        </button>
      </header>
      <div id="sp-lines" class="log-lines sp-lines" aria-busy={d.loading ? "true" : "false"}>
        {entries.map((e) => <Entry key={e.key} entry={e} named={named} />)}
        {d.error && <Line line={errorLine(t("log.cannotLoad", { error: d.error }))} />}
        {d.loaded && !d.error && !entries.length && <p class="sp-none muted">{nothing(v.room, v.device)}</p>}
      </div>
      <div class={"log-older" + (v.range === LOG_COUNT_RANGE ? " hidden" : "")}>
        <button type="button" id="sp-older" class="subtle" disabled={d.loading || d.pages.ended || !!d.error} onClick={() => void olderSetpoints()}>
          {t(d.pages.ended || d.error ? "log.noOlder" : "log.older")}
        </button>
      </div>
    </>
  );
}
