// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/ConfigDevices.tsx
 *
 * The Devices tab of a room's configuration (Config.tsx): the radiator
 * thermostats' settings where the room has one, or holds changes of them
 * not saved, to be reset, then a form per device,
 * its name, type and identifiers, what it has not confirmed, its name, its
 * offset and a wall thermostat's display, its room, a new one among them
 * (RoomChoice), which asks before a move, and Remove from the Cube, which asks, in the menu ⋯ at the right end of
 * the device's head (AP Dropdowns v1.3, Block 13). Each field that
 * shows stored data is a draft with its "changed meanwhile" notice. The
 * radiator settings and each device are a settings form of their own
 * (useConfigForm, by the forms valves and device:<radio address>), which
 * keep their edit when the tab or the configuration closes; Save says its
 * state, with Reset beside it, and the radiator settings' Cancel resets
 * and closes.
 */

import { useEffect } from "preact/hooks";
import type { Device } from "../api";
import { rule } from "../shared/configrules";
import { useLock } from "../shared/runlock";
import { Notice } from "../shared/badge";
import { Caption } from "../shared/caption";
import { DeviceIds } from "../shared/device";
import { Field, FormFooter, Meanwhile, NumberField, Select, Switch, numberNorm, useDraft, type Draft } from "../shared/field";
import { hasChanges } from "../shared/forms";
import { Icon } from "../shared/icon";
import { ListRow } from "../shared/listrow";
import { can } from "../shared/me";
import { MenuItem } from "../shared/menu";
import { NAME_BYTES } from "../shared/name";
import { NameField, useLabels } from "../shared/names";
import { BusyButton, Question, useAsk } from "../shared/question";
import { RoomChoice, roomChosen, roomValid } from "../shared/roomchoice";
import {
  cancelOf,
  changedFields,
  configWrite,
  lifeAsked,
  lifeChanged,
  removeDevice,
  saving,
  sendLabels,
  sendDevice,
  sending,
  sendRoomConfig,
  startNewLife,
  stored,
  useConfigForm,
  VALVE_FIELDS,
  type ConfigField,
  type ConfigState,
  type DeviceChanges,
} from "./configuration";
import { unsetReason } from "./facts";
import { roomIdPart, roomScope, lockCube } from "./route";
import { cfgFormKey } from "./store";
import { useLook } from "../shared/look";
import { confirmFieldsText, confirmItem } from "../model/room";

const trim = (v: string) => v.trim();

/** A number field of the room's configuration: its field, label and help key, its range and step, and its unit (°C where none is given). */
export type NumberRow = { f: ConfigField; label: string; help: string; min: number; max: number; step: number; unit?: string };

/** NumberRows draws rows of number fields from their drafts. */
export function NumberRows({ room, rows, drafts }: { room: PageRoom; rows: NumberRow[]; drafts: Partial<Record<ConfigField, Draft<string>>> }) {
  return (
    <>
      {rows.map((r) => {
        const d = drafts[r.f];
        if (!d) return null;
        return (
          <NumberField key={r.f} label={t(r.label)} id={"cfg-" + roomIdPart(room) + "-" + r.f} name={r.f} help={r.help} min={r.min} max={r.max} step={r.step}
            unit={r.unit ? (r.unit.startsWith("unit.") ? t(r.unit) : r.unit) : "°C"} draft={d} />
        );
      })}
    </>
  );
}


/**
 * Valves are the radiator thermostats' settings of the room: boost, its
 * valve, the day and hour of descaling, the valve's maximum and offset,
 * each a draft against the configuration as loaded, with their Send, off
 * in a room that cannot be set.
 */
function Valves({ room, cs }: { room: PageRoom; cs: ConfigState }) {
  useLook();
  void cs.cfg;
  const form = useConfigForm(room, "valves", "devices", { key: "cfg.form.valves", args: { room: room.name } });
  const drafts: Partial<Record<ConfigField, Draft<string>>> = {};
  drafts.boost_minutes = useDraft(stored(cs, "boost_minutes"), numberNorm, form.place("boost_minutes"));
  drafts.boost_valve_pct = useDraft(stored(cs, "boost_valve_pct"), numberNorm, form.place("boost_valve_pct"));
  drafts.decalc_day = useDraft(stored(cs, "decalc_day"), undefined, form.place("decalc_day"));
  drafts.decalc_hour = useDraft(stored(cs, "decalc_hour"), numberNorm, form.place("decalc_hour"));
  drafts.max_valve_pct = useDraft(stored(cs, "max_valve_pct"), numberNorm, form.place("max_valve_pct"));
  drafts.valve_offset_pct = useDraft(stored(cs, "valve_offset_pct"), numberNorm, form.place("valve_offset_pct"));
  const body = changedFields(cs, VALVE_FIELDS, drafts);
  const changed = Object.keys(body).length > 0;
  form.track(changed, Object.values(drafts));
  const s = sending(cs, "valves");
  const day = drafts.decalc_day;
  const hour = drafts.decalc_hour;
  const id = (f: string) => "cfg-" + roomIdPart(room) + "-" + f;
  const lock = useLock(lockCube(room));
  const unset = !!unsetReason(room); // kept for its changes alone, once the thermostats have left
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (cs.sending || !changed || unset) return;
    form.save(() => configWrite(cs, "valves", () => sendRoomConfig(room, cs, body, t("cfg.deviceSettings"))));
  };
  return (
    <form {...form.props} class="cfg-form" onSubmit={submit}>
      <Caption title={t("cfg.radiators")} />
      <NumberRows room={room} drafts={drafts} rows={[
        { f: "boost_minutes", label: "cfg.boostMinutes", help: "boostMinutes", ...rule("boost_minutes"), unit: "unit.minutes" },
        { f: "boost_valve_pct", label: "cfg.boostValve", help: "boostValve", ...rule("boost_valve_pct"), unit: "%" },
      ]} />
      <Field label={t("cfg.decalc")} id={id("decalc_day")} help="decalc" draft={day}>
        <span class="inline field-control">
          <Select row={false} id={id("decalc_day")} name="decalc_day" draft={day} options={MassimoWeekProgram.DAYS.map((d) => [d, t("day." + d)])} />
          <NumberField row={false} name="decalc_hour" aria={t("cfg.decalcHour")} {...rule("decalc_hour")} draft={hour} />
          <span class="muted">:00</span>
        </span>
      </Field>
      <Meanwhile draft={hour} />
      <NumberRows room={room} drafts={drafts} rows={[
        { f: "max_valve_pct", label: "cfg.maxValve", help: "maxValve", ...rule("max_valve_pct"), unit: "%" },
        { f: "valve_offset_pct", label: "cfg.valveOffset", help: "valveOffset", ...rule("valve_offset_pct"), unit: "%" },
      ]} />
      <FormFooter cancel={cancelOf(form, room)} reset={form.reset} look={form.look} submit={t("action.send")} busy={s.busy} off={!changed || s.other || unset} locked={lock.locked ? lock.press : undefined} />
      {lock.hint}
    </form>
  );
}

/**
 * DeviceForm is a device of the room: its name, type and identifiers,
 * what it has not shown of a write by its deadline, then its name, a
 * thermostat's offset and a wall thermostat's display, each a draft
 * against the device as listed and its configuration as loaded, and its
 * room or a new one with its name; Send writes what differs, a move asked first, from Send, and Remove
 * from the Cube, in the menu ⋯ of the device's head, asks before it removes the
 * device (Question), under ⋯. Cancel of the move leaves the new room chosen,
 * which Reset undoes. A device that goes with the focus in it, on ⋯ or in its
 * question, gives it to the next device's ⋯, else the one before's, else the
 * tab (useHandover).
 */
function DeviceForm({ room, cs, d }: { room: PageRoom; cs: ConfigState; d: Device }) {
  useLook();
  const loaded = (cs.cfg?.devices || []).find((x) => x.rf_address === d.rf_address) || {};
  const key = "device:" + d.rf_address;
  const label = deviceName(d);
  const form = useConfigForm(room, key, "devices", { key: "cfg.form.device", args: { room: room.name, device: label } });
  const name = useDraft(d.stored_name ?? d.name ?? "", trim, form.place<string>("name"));
  const offset = useDraft(loaded.temp_offset === undefined ? "" : String(loaded.temp_offset), numberNorm, form.place<string>("temp_offset"));
  const display = useDraft(!!loaded.display_actual, undefined, form.place<boolean>("display_actual"));
  const inRoom = useDraft(String(room.id), undefined, form.place<string>("room_id"));
  // a move keeps the device's life or starts a new one in the room it goes to (AP Apartments v1.4, Block 3): keep, until chosen
  const life = useDraft("keep", undefined, form.place<string>("life"));
  const newRoom = useDraft("", trim, form.place<string>("room_name"));
  const move = useAsk<HTMLButtonElement>();
  const remove = useAsk<HTMLElement>();
  // the offer to start a new life goes once the device's life is another (a new life, a replacement, a removal)
  const offered = lifeAsked(room.cubeSerial, d);
  // read again where the device reported (the details a write forgot come again), as useDetail's is
  useEffect(() => {
    if (offered) void lifeChanged(room.cubeSerial, d);
  }, [offered, d, room.cubeSerial]);
  const asked = move.sending.busy || remove.sending.busy;
  const thermostat = isThermostat(d);
  const wall = d.type === "wall_thermostat";
  const changes: DeviceChanges = { meta: {}, cfg: {} };
  const typed = name.value.trim();
  if (typed && typed !== (d.stored_name ?? d.name ?? "")) changes.meta.name = typed;
  const chosen = roomChosen(inRoom.value, newRoom.value);
  if ("room_name" in chosen) changes.meta.room_name = chosen.room_name;
  else if (chosen.room_id !== room.id) changes.meta.room_id = chosen.room_id;
  const moving = changes.meta.room_id !== undefined || changes.meta.room_name !== undefined;
  const fits = roomValid(inRoom.value, newRoom.value);
  if (moving && life.value === "new") changes.meta.life = "new";
  if (thermostat && offset.value.trim() !== "" && Number(offset.value) !== Number(loaded.temp_offset)) changes.cfg.temp_offset = Number(offset.value);
  if (wall && display.value !== !!loaded.display_actual) changes.cfg.display_actual = display.value;
  const sends = Object.keys(changes.meta).length + Object.keys(changes.cfg).length > 0;
  // the virtual wall thermostat has no labels: its name is its room's
  const labels = useLabels(form, d.virtual ? null : { path: devicePath(room.cubeSerial, d), cap: "rename", reload: loadRooms });
  const changed = sends || labels.changed;
  form.track(changed, [name, offset, display, inRoom, newRoom, life, labels.taker]);
  const s = sending(cs, key);
  const target = roomOfCube(room.cubeSerial, Number(inRoom.value));
  const unconfirmed = confirmItem(d);
  const id = (f: string) => "cfg-" + roomIdPart(room) + "-" + d.rf_address + "-" + f;
  // another write of the configuration under way: nothing is sent, and that is no failed save
  // the device's changes first, then the changed translations of its name
  const send = () => (cs.sending ? Promise.resolve(false) : saving(form, () => configWrite(cs, key, async () => (!sends || (await sendDevice(room, cs, d, changes))) && (await sendLabels(cs, labels, sends)))));
  const lock = useLock(lockCube(room));
  // during a run a name is free, and a move without the room's settings; a restore holds them too, but not the translations, the store's alone
  const moves = changes.meta.room_id !== undefined || changes.meta.room_name !== undefined;
  const heldSend = lock.locked && ((lock.restore && sends) || Object.keys(changes.cfg).length > 0 || (moves && can("configure")));
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (cs.sending || !changed || labels.invalid || !fits || heldSend) return;
    if (moving) {
      move.ask(); // a move is asked first
      return;
    }
    void send();
  };
  return (
    <ListRow as="form" cls="cfg-form cfg-device" rootRef={form.props.ref}
      rootProps={{ onFocusOut: form.props.onFocusOut, onPointerDown: form.props.onPointerDown, onSubmit: submit }}
      fallback={() => [form.props.ref.current?.closest(".tile")?.querySelector<HTMLElement>(".config-tabs .tab.active")]}
      headCls="device-main" whoCls="device-who" title={<span class="device-name">{label}</span>}
      badges={(
        <>
          <span class="muted expert-only">{typeName(d.type)}</span>
          <span class="muted expert-only"><DeviceIds serial={d.serial} rf={d.rf_address} /></span>
        </>
      )}
      menuCls="device-menu" menuSummaryCls="device-menu-sum" menuRef={remove.ref} busy={remove.sending.busy} label={t("device.menuLabel", { device: label })}
      items={can("structure") && (
        <MenuItem cls="remove-device" label={t("device.remove")} aria={t("device.removeLabel", { device: label })} disabled={asked}
          onClick={() => {
            if (!lock.restore) return remove.ask();
            if (remove.ref.current) lock.press(remove.ref.current);
          }} />
      )}>
      {unconfirmed && (
        <Notice cls="device-unconfirmed">
          <Icon symbol="icon-unconfirmed" cls="ni tone-warn" />
          <span>{t("device.notConfirmed", { fields: confirmFieldsText(d) })}</span>
        </Notice>
      )}
      <NameField labels={labels} label={t("cfg.name")} id={id("name")} name="name" help="deviceName" cls="needs-rename" maxLength={NAME_BYTES} draft={name} />
      {thermostat && (
        <NumberField label={t("cfg.tempOffset")} id={id("temp_offset")} name="temp_offset" help="tempOffset" {...rule("temp_offset")} unit="°C" draft={offset} />
      )}
      {thermostat && wall && <Switch name="display_actual" label={t("cfg.displayActual")} help="displayActual" draft={display} />}
      <RoomChoice label={t("cfg.room")} id={id("room")} name="room_id" help="deviceRoom" cls="needs-structure" draft={inRoom} newName={newRoom}
        rooms={roomsOfCube(room.cubeSerial).map((r) => [String(r.id), r.id === room.id ? t("cfg.thisRoom", { name: r.name }) : r.name])} />
      {moving && can("structure") && (
        <Select label={t("cfg.life")} id={id("life")} name="life" help="deviceLife" cls="needs-structure" draft={life}
          options={[["keep", t("cfg.lifeKeep")], ["new", t("cfg.lifeNew")]]} />
      )}
      <FormFooter reset={form.reset} look={form.look} submit={t("action.send")} busy={s.busy} off={!changed || s.other || labels.invalid || !fits} held={asked}
        submitRef={move.ref} locked={heldSend ? lock.press : undefined} />
      {lock.hint}
      {offered && can("structure") && (
        <Notice cls="device-life-retry needs-structure">
          <span>{t("life.retry", { device: label })}</span>
          <BusyButton cls="life-start" label={t("life.start")} aria={t("life.startLabel", { device: label })}
            run={() => configWrite(cs, "life:" + d.rf_address, () => startNewLife(room, cs, d))} />
        </Notice>
      )}
      {move.asking && (
        <Question ask={move} kind={life.value === "new" ? "warning" : undefined} yes={t("cfg.move")}
          text={changes.meta.room_name !== undefined
            ? t(life.value === "new" ? "cfg.moveNewConfirmNew" : "cfg.moveNewConfirm", { device: label, room: changes.meta.room_name })
            : t(life.value === "new" ? "cfg.moveConfirmNew" : "cfg.moveConfirm", { device: label, room: target ? target.name : inRoom.value })}
          onYes={async () => {
            if (cs.sending || !fits) return; // held to submit's guard: asked again once the other write is done
            await send();
            move.done(false);
          }} />
      )}
      {remove.asking && (
        <Question ask={remove} kind="warning" text={t("device.removeConfirm", { device: label })} yes={t("device.remove")} onYes={async () => {
          if (cs.sending) return;
          await configWrite(cs, "remove", () => removeDevice(room, cs, d));
          remove.done(false);
        }} />
      )}
    </ListRow>
  );
}

/**
 * ConfigDevices is the Devices tab: the radiator settings where the room
 * has a thermostat or changes of them wait, then its devices, each a form,
 * or that it has none.
 */
export function ConfigDevices({ room, cs }: { room: PageRoom; cs: ConfigState }) {
  useLook();
  return (
    <div>
      {(room.devices.some(isThermostat) || hasChanges(cfgFormKey(roomScope(room), room.id, "valves"))) && <Valves room={room} cs={cs} />}
      <Caption title={t("cfg.devices")} />
      {room.devices.length === 0 && <p class="muted">{t("room.noDevices")}</p>}
      {room.devices.map((d) => <DeviceForm key={d.rf_address} room={room} cs={cs} d={d} />)}
    </div>
  );
}
