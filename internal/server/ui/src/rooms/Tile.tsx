// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/Tile.tsx
 *
 * A room's tile: its head with the room's name, its problems and its ⋯
 * menu, whose problems list its notices too (a room not ready, devices
 * not seen for long, the Cube's lines that differ from its room list;
 * rooms/facts.ts roomEntries); one line while the room's commands are
 * refused; the measured and the set temperature, each beside its icon
 * and short label, a tap on which shows the full term (shared/tip.tsx),
 * with the stepper, the setpoint marked where it is the room's eco or
 * comfort temperature (roomPresets), its chevron opening the list of the
 * room's temperatures and a field (SetValue.tsx); the members' setpoints
 * while they differ; the modes with More; the info and the cog; the
 * holiday form, the deletion's question, the room's repairs, the result
 * line, the device list and the configuration. A room without an RT or
 * WT keeps IS – and SET –, its stepper, SET's list, AUTO, MANU and More
 * greyed, each showing why in a tip where tapped. Built once per room and
 * updated in place, so that an open menu, the focus, a click and what is
 * typed stay when data comes in. The tile's actions are the plain ones
 * (rooms.js, tiles.js), which set the tile's live state (roomUI); the
 * room's repairs are the shared RepairBox, opened from ⋯; the
 * configuration is a part of its own (Config.tsx).
 */

import { Fragment } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { Age, Notice, ResultLine } from "../shared/badge";
import { hid } from "../shared/cls";
import { Dots } from "../shared/dots";
import { DateTime, FormFooter, Stepper } from "../shared/field";
import { Icon, IconButton } from "../shared/icon";
import { Dropdown, MENU_BUTTONS, MenuItem } from "../shared/menu";
import { Problems } from "../shared/problems";
import { busyProps, Question, useAsk } from "../shared/question";
import { HeadingDepth } from "../shared/caption";
import { RepairBox, repairScope, toggleRepair } from "../shared/repair";
import { Config } from "./Config";
import { closeConfig, openConfig } from "./configuration";
import { DeviceList } from "./Devices";
import { Flame, heatOf } from "./heat";
import { problemsLabel, roomEntries, unsetReason } from "./facts";
import { come, Preset, type PresetName, useNextSwitch } from "./Presets";
import { useLook } from "../shared/look";
import { apiUntil, roomActual, roomActualDevice } from "../model/room";
import { cubePath } from "../shared/path";
import { inApartment, roomConnected, roomDom, roomScope } from "./route";
import { fmtSetpoint, PresetMark, presetOf } from "../shared/setpoint";
import { Tip, useTipOn, type Greyed } from "../shared/tip";
import { SetpointsItem } from "./SetpointList";
import { SetValue } from "./SetValue";

/** The tile's writes that set the room's setpoint (tileWrite's keys), beside those that lock. */
const SETPOINT_WRITES = new Set(["setpoint", "auto", "manual", "vacation", "boost", "eco", "comfort"]);

/** The tile's writes that its ⋯ menu sends, while one of which runs ⋯ turns. */
const MENU_WRITES = new Set(["boost", "lock", "unlock", "wakeup"]);

/**
 * settling says whether the room's thermostats may show different
 * setpoints for a while for a reason of their own: a write of the tile to
 * the room's setpoint running, or one the Cube took that they do not all
 * show yet (roomUI's sending and awaiting, rooms.js awaitMembers); a
 * thermostat showing a write of its mode or setpoint pending, the
 * server's (confirmation), also another client's and one from before the
 * page was loaded; an open window of the room, which puts its radiator
 * thermostats at their window-open temperature, as the room checks pause
 * for it: a contact's state, or an out-of-date contact's last report, as
 * the room checks count it.
 */
function settling(room: PageRoom, ui: RoomUI): boolean {
  if ((ui.sending && SETPOINT_WRITES.has(ui.sending)) || ui.awaiting) return true;
  return room.devices.some((d) =>
    (isThermostat(d) && d.confirmation?.state === "pending" && d.confirmation.fields.some((f) => f === "mode" || f === "setpoint")) ||
    (d.type === "shutter_contact" && (d.state?.window_open === true || (!!d.out_of_date && d.last_known?.window_open === true))));
}

/**
 * Members is the line under the setpoint row while the room's thermostats
 * show different setpoints (D17-A): each by its name with its setpoint,
 * OFF included, and the mark of its own eco or comfort temperature
 * (D11-A), " · " between them; not while they are settling, so that a
 * room command reaching the devices one by one does not flicker; gone
 * once they agree. A thermostat without a state is left out. The line is
 * built once, hidden while it says nothing, and its members are updated
 * in place by their radio addresses.
 */
function Members({ room, ui }: { room: PageRoom; ui: RoomUI }) {
  const members = room.devices.filter((d) => isThermostat(d) && d.state?.setpoint !== undefined);
  const differ = new Set(members.map((d) => d.state?.setpoint)).size > 1;
  const shown = differ && !settling(room, ui);
  return (
    <p class={"members-line" + hid(!shown)}>
      <span class="members-label">{t("room.members")}</span>{" "}
      {members.map((d, i) => {
        const sp = d.state?.setpoint;
        const preset = presetOf(sp, d.eco_temp, d.comfort_temp);
        return (
          <Fragment key={d.rf_address}>
            {i > 0 && " · "}
            <span class="member" data-rf={d.rf_address}>
              <span class="member-name">{deviceName(d)}</span>
              <span class="member-set">{fmtSetpoint(sp)}</span>
              {preset && <PresetMark preset={preset} cls="di" />}
            </span>
          </Fragment>
        );
      })}
    </p>
  );
}

/**
 * NotReadyLine is the tile's one line while the room's commands are
 * refused, until every device has reported (room.ready), as that is why a
 * change does nothing; its Show opens the pill, which lists the devices
 * that have not reported (roomEntries). The tile's other notices are the
 * pill's entries alone.
 */
function NotReadyLine({ room, tile }: { room: PageRoom; tile: () => HTMLElement | null }) {
  const open = () => {
    // After the click, which the close of an open menu on a click outside
    // it (shared/popup.ts) sees first, as every other listener does.
    setTimeout(() => {
      const list = tile()?.querySelector<HTMLDetailsElement>(".room-problems details.problems");
      if (!list) return;
      list.open = true;
      list.querySelector("summary")?.focus();
    });
  };
  return (
    <Notice cls="tile-notices" hidden={room.ready} text={room.ready ? undefined : t("room.notReady")}>
      {!room.ready && " "}
      {!room.ready && <button type="button" class="tile-notices-show" onClick={open}>{t("action.show")}</button>}
    </Notice>
  );
}

/**
 * RoomMenu is the tile's ⋯ menu (Dots): a Boost, lock and unlock of the room's
 * thermostats, the deletion of an empty room, which asks first, under ⋯
 * (Question), Wake up, a wakeup on demand of a room with devices (AP
 * ClockWakeup v1.1, Block 2), and Repair…,
 * which opens the room's repairs under the tile (RepairBox); the last two
 * for a role with repair. A room with devices but no thermostat has
 * nothing to offer, so its menu is hidden, unless its master is warned of
 * (a master finding): then it shows Wake up and Repair…, which offers the
 * master's repair (AP FakeGroup v1.2, Block 7, D50-A and D52-B).
 */
function RoomMenu({ room, ui, tile }: { room: PageRoom; ui: RoomUI; tile: () => HTMLElement | null }) {
  const thermostats = room.devices.filter(isThermostat).length;
  const off = !!ui.sending;
  const master = (room.mismatches || []).some((m) => m.finding === "master");
  // an apartment's view has no route for Delete, Wake up and Repair…: they are not offered (rooms/route.ts)
  const apt = inApartment(room);
  const remove = useAsk<HTMLElement>({
    get asking() {
      return ui.confirm;
    },
    set asking(v: boolean) {
      ui.confirm = v;
    },
  });
  return (
    <>
      {/* an apartment's room has Boost, Lock, Unlock and Setpoint changes, all for its thermostats: its ⋯ is there where it has one */}
      <Dots cls={apt ? "apt-menu" + hid(!thermostats) : thermostats === 0 && room.devices.length > 0 && !master ? "hidden" : undefined} label={t("room.actions")} title={t("room.actionsTitle")}
        summaryRef={remove.ref} busy={MENU_WRITES.has(ui.sending || "") || remove.sending.busy}>
        <MenuItem cls={"menu-boost needs-setpoint" + hid(!thermostats)} label={t("room.boost")} busy={ui.sending === "boost"} disabled={off} onClick={() => {
          // A boost opens the valves by the thermostats' boost settings for
          // their boost time; they then return to the mode they had.
          closeMenu(tile());
          leaveEditing(room);
          sendRoomSetpoint(room, { mode: "boost" }, t("label.boost"), "boost");
        }} />
        <MenuItem cls={"menu-lock needs-lock" + hid(!thermostats)} label={t("room.lock")} busy={ui.sending === "lock"} disabled={off}
          onClick={() => lockRoom(room, true, tile())} />
        <MenuItem cls={"menu-unlock needs-lock" + hid(!thermostats)} label={t("room.unlock")} busy={ui.sending === "unlock"} disabled={off}
          onClick={() => lockRoom(room, false, tile())} />
        {/* an apartment's room is read from the apartment's log, a Cube's from the Cube's */}
        {thermostats > 0 && room.room_uid && <SetpointsItem cube={apt ? undefined : room.cubeSerial} apt={room.apt} room={room.room_uid} name={room.name} />}
        {!apt && (
          <>
            <MenuItem cls={"menu-delete needs-structure" + hid(room.devices.length > 0)} label={t("room.delete")} onClick={() => {
              closeMenu(tile());
              remove.ask();
            }} />
            <MenuItem cls={"menu-wakeup needs-repair" + hid(room.devices.length === 0)} label={t("room.wakeup")} busy={ui.sending === "wakeup"} disabled={off}
              onClick={() => wakeRoom(room, tile())} />
            <MenuItem cls="menu-repair needs-repair" label={t("repair.open")} onClick={() => {
              closeMenu(tile());
              toggleRepair(repairScope(roomScope(room), "room", room.id), "room", cubePath(room.cubeSerial) + "/rooms/" + room.id);
            }} />
          </>
        )}
      </Dots>
      {!apt && remove.asking && (
        <Question ask={remove} kind="warning" text={t("room.deleteConfirm")} yes={t("action.delete")} onYes={async () => {
          await deleteRoom(room);
          remove.done();
        }} />
      )}
    </>
  );
}

/** The state of AUTO and MANU: pressed, or partly where the room's thermostats differ and use it. */
function pressed(mode: string | null, modes: string[], m: string): { cls: string; aria: "true" | "false" | "mixed" } {
  const mixed = modes.length > 1;
  const on = !mixed && (mode === m || (m === "manual" && mode === "boost"));
  const part = mixed && modes.includes(m);
  return { cls: (on ? " active" : "") + (part ? " partial" : ""), aria: part ? "mixed" : on ? "true" : "false" };
}

/**
 * More is the tile's More menu (D99): Eco and Comfort, the room's eco or
 * comfort temperature (presetTemps, RoomMajority.D19-A), each with its
 * temperature once the menu has opened and a box of its own that says how
 * long it is to stay (Presets.tsx); and Holiday…, the holiday form. The
 * arrow keys move between these three. On holiday it says until when
 * (D99), and with the thermostats' modes differing it is outlined where
 * one is on holiday. Greyed, it does not open.
 */
function More({ room, ui, mode, modes, tile, greyed }: { room: PageRoom; ui: RoomUI; mode: string | null; modes: string[]; tile: () => HTMLElement | null; greyed?: Greyed }) {
  const [temps, setTemps] = useState<{ eco?: number; comfort?: number }>({});
  const [open, setOpen] = useState(false);
  const [box, setBox] = useState<PresetName | null>(null); // the entry whose box is open
  const end = holidayEnd(room);
  const [seen, reread] = useNextSwitch(room, open, end);
  const keepable = end && !come(end, seen) ? end : ""; // the holiday's end, while the holiday counts
  const mixed = modes.length > 1;
  const s = roomState(room);
  const holiday = mode === "vacation" ? t("mode.holidayUntil", { until: fmtUntil(s?.until) }) : "";
  const cls = "more-sum" + (!mixed && mode === "vacation" ? " active" : "") + (mixed && modes.includes("vacation") ? " partial" : "");
  const busy = ui.sending === "vacation" || ui.sending === "eco" || ui.sending === "comfort";
  const off = !!ui.sending; // the menu's buttons send, or open what sends
  return (
    <Dropdown cls="more-menu" summaryCls={cls} title={holiday || t("room.moreTitle")} busy={busy} arrows={MENU_BUTTONS} greyed={greyed}
      onOpen={() => {
        setOpen(true);
        if (roomThermostat(room)) presetTemps(room).then(setTemps).catch(() => {});
      }}
      onClose={() => {
        setOpen(false);
        setBox(null);
      }}
      summary={<><span class="more-label">{holiday || t("mode.more")}</span><Icon symbol="icon-chevron-down" cls="ni caret" /></>}>
      {(["eco", "comfort"] as const).map((which) => (
        <Preset key={which} room={room} which={which} temp={temps[which]} seen={seen} reread={reread} holiday={keepable} off={off} tile={tile}
          open={box === which} toggle={() => setBox((b) => (b === which ? null : which))} close={() => setBox((b) => (b === which ? null : b))} />
      ))}
      <hr class="menu-sep" />
      <MenuItem cls="menu-holiday" label={t("room.holidayForm")} disabled={off} onClick={() => openVacation(room, tile())} />
    </Dropdown>
  );
}

/**
 * Vacation is the holiday form: a temperature kept until a date and time.
 * Its fields hold what is typed while it is open; it starts from the
 * room's setpoint and tomorrow morning each time it opens, the focus on
 * its end.
 */
function Vacation({ room, ui }: { room: PageRoom; ui: RoomUI }) {
  const open = ui.vacation;
  const [temp, setTemp] = useState("17");
  const [until, setUntil] = useState("");
  const untilRef = useRef<HTMLInputElement>(null);
  // biome-ignore lint/correctness/useExhaustiveDependencies: the form is filled from the room only when it opens; with room listed, every state event would write over what the user typed.
  useLayoutEffect(() => {
    if (!open) return;
    const s = roomState(room);
    setTemp(String(s && s.setpoint !== undefined ? s.setpoint : 17));
    setUntil(tomorrowMorning());
    untilRef.current?.focus();
  }, [open]);
  const send = (ev: Event) => {
    ev.preventDefault();
    const v = clampTemp(parseFloat(temp));
    const u = apiUntil(until);
    if (!u) return;
    closeVacation(room);
    sendRoomSetpoint(room, { mode: "vacation", temp: v, until: u }, t("label.vacation", { temp: fmtSetpoint(v), until: u }), "vacation");
  };
  return (
    <form class={"panel vacation-panel" + hid(!open)} onSubmit={send}>
      <div class="panel-row">
        <span class="muted">{t("room.vacation")}</span>
        <Stepper value={temp} set={setTemp} min={MIN_TEMP} max={MAX_TEMP} step={STEP} cls="vacation-temp">
          <span class="muted">{t("room.degUntil")}</span>
        </Stepper>
        <DateTime inputRef={untilRef} cls="vacation-until" step={1800} required value={until} set={setUntil} />
      </div>
      <FormFooter cancel={() => closeVacation(room)} submit={t("action.send")} off={!!ui.sending} />
    </form>
  );
}

/** Tile is a room's tile. */
export function Tile({ room }: { room: PageRoom }) {
  useLook(); // a device of the room changed: room.devices, a signal (shared/data.ts)
  const ui = roomUI(room);
  const ref = useRef<HTMLElement>(null);
  const tile = () => ref.current;
  const th = roomThermostat(room);
  const s = roomState(room);
  const current = s && s.setpoint !== undefined ? s.setpoint : null;
  // the setpoint shown, a stepped one too, and its mark by the room's eco and comfort (D10-A, D19-A)
  const shown = ui.pending !== null ? ui.pending : current;
  const presets = roomPresets(room);
  const preset = th ? presetOf(shown, presets.eco, presets.comfort) : null;
  const modes = roomModes(room);
  const mode = modes.length > 1 ? null : s ? s.mode || null : null;
  const actual = roomActual(room);
  const src = roomActualDevice(room);
  const entries = roomEntries(room);
  const res = ui.result;
  const cfgOpen = ui.config;
  const off = !!ui.sending;
  const auto = pressed(mode, modes, "auto");
  const manual = pressed(mode, modes, "manual");
  // a room without an RT or WT keeps its setpoint row and modes, greyed, and says why (D5-A)
  const why = unsetReason(room);
  const tip = useTipOn(why);
  const greyed = why ? tip.greyed : undefined;
  // a stepped value waiting and an open holiday form could still send: both dropped where the room can no longer be set
  const unset = !!why;
  useLayoutEffect(() => {
    if (unset) leaveEditing(room);
  }, [unset, room]);
  // a write of the tile turns its button and keeps the others off (tileWrite)
  const write = (cls: string, key: string) => busyProps(cls, ui.sending === key, off);
  const modeButton = (cls: string, key: string, send: () => void) => (greyed ? { class: cls, ...greyed } : { ...write(cls, key), onClick: send });
  // under the room's h4, the titles and captions of what the tile opens are a level lower
  return (
    <HeadingDepth.Provider value={1}>
      <article ref={ref} class="tile room" data-cube={room.cubeSerial || undefined} data-id={roomDom(room)}>
        <header class="tile-head">
          <button type="button" class="room-name-btn" onClick={() => toggleDevices(room, tile())}><h4 class="room-name">{room.name}</h4></button>
          <Flame heat={heatOf(room, roomConnected(room) === true)} />
          <span class="room-problems"><Problems entries={entries} label={problemsLabel(entries.flatMap((e) => e.items || []))} /></span>
          <RoomMenu room={room} ui={ui} tile={tile} />
        </header>
        <NotReadyLine room={room} tile={tile} />
        <div class="setpoint-row">
          <div class="temp-block">
            <Tip cls="temp-tag" label={t("room.is")} labelCls="temp-label" text={t("room.measured")}><Icon symbol="icon-is" cls="ti" /></Tip>
            <span class={"temp-val" + (src?.stale ? " stale" : "")}>
              <span class="temp-big temp-is" aria-label={t("room.measured")} title={t(actual === undefined ? "room.noMeasured" : "room.measured")}>{fmtTemp(actual, "°")}</span>
              <span class="temp-age">{src && <Age at={received(src, "actual_temp")} stale={src.stale} />}</span>
            </span>
          </div>
          <div class="temp-block">
            <Tip cls="temp-tag" label={t("room.set")} labelCls="temp-label" text={t("room.setTemp")}><Icon symbol="icon-set" cls="ti" /></Tip>
            <SetValue room={room} ui={ui} shown={shown} preset={preset} greyed={greyed} />
          </div>
          <div class="stepper needs-setpoint">
            <IconButton glyph="⌃" cls="step step-plus" label={t("temp.more")} title={t("temp.moreTitle")} {...(greyed || { disabled: off, onClick: () => stepSetpoint(room, STEP) })} />
            <IconButton glyph="⌄" cls="step step-minus" label={t("temp.less")} title={t("temp.lessTitle")} {...(greyed || { disabled: off, onClick: () => stepSetpoint(room, -STEP) })} />
          </div>
        </div>
        <Members room={room} ui={ui} />
        <div class={"pending-row" + hid(ui.pending === null)}>
          <button type="button" {...write("pending-save primary", "setpoint")} onClick={() => flushSetpoint(room)}>{t("action.save")}</button>
          <button type="button" class="pending-cancel" disabled={off} onClick={() => cancelSetpoint(room)}>{t("action.cancel")}</button>
        </div>
        <div class="mode-row">
          <span class="mode-group needs-setpoint" role="group" aria-label={t("room.modeGroup")}>
            <button type="button" {...modeButton("mode-auto" + auto.cls, "auto", () => {
              leaveEditing(room);
              sendRoomSetpoint(room, { mode: "auto" }, t("label.auto"), "auto");
            })} aria-pressed={auto.aria}>{t("mode.auto")}</button>
            <button type="button" {...modeButton("mode-manual" + manual.cls, "manual", () => {
              // Manual keeps the room's current setpoint; a pending stepper value
              // is dropped. Without a known setpoint nothing is guessed: the user
              // picks a temperature with the stepper first, which keeps the
              // room's mode (rooms.js stepperBody).
              leaveEditing(room);
              if (current === null) showTileResult(tileAt(room), t("room.noSetpoint"), false);
              else sendRoomSetpoint(room, { mode: "manual", temp: current }, t("label.manual", { temp: fmtSetpoint(current) }), "manual");
            })} aria-pressed={manual.aria}>{t("mode.manu")}</button>
            <More room={room} ui={ui} mode={mode} modes={modes} tile={tile} greyed={greyed} />
          </span>
          <span class="tile-tools">
            <IconButton symbol="icon-info" cls={"tool-btn tile-info" + (ui.open ? " active" : "")} label={t("room.devices")} title={t("room.devicesTitle")}
              aria-expanded={ui.open ? "true" : "false"} onClick={() => toggleDevices(room, tile())} />
            <IconButton symbol="icon-cog" cls={"tool-btn tile-cog needs-configure" + (cfgOpen ? " active" : "")} label={t("room.configure")}
              title={t("room.configureTitle")} aria-expanded={cfgOpen ? "true" : "false"}
              onClick={() => (cfgOpen ? closeConfig(room) : openConfig(room, tile()))} />
          </span>
        </div>
        {tip.box}
        <Vacation room={room} ui={ui} />
        {!inApartment(room) && <RepairBox scope={repairScope(roomScope(room), "room", room.id)} />}
        <ResultLine res={res} cls="tile-result" />
        <div class={"devices" + hid(!ui.open)}>{ui.open && <DeviceList room={room} ui={ui} />}</div>
        <Config room={room} ui={ui} />
      </article>
    </HeadingDepth.Provider>
  );
}
