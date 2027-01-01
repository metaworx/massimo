// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/Devices.tsx
 *
 * A device's row, in a tile's device list and among the devices without a
 * room: its type's icon before its name, its problems as icons that list
 * them, its badges in words, in expert mode its type, serial and radio
 * address; a thermostat's values; and the row's menu ⋯ at the right end of
 * its first line (AP Dropdowns v1.3, Block 13): New batteries while its
 * battery is weak or low and its flag off, with its result line under the
 * row's facts, Lock or Unlock and the device's Repair…, whose box
 * (the shared RepairBox) opens under the row, and what the caller adds
 * (Put into a room…, Remove from the Cube). The room's
 * virtual wall thermostat, in expert mode, has its two settings under it,
 * a settings form kept by the room (shared/forms.ts), whose unsaved
 * changes its row's pill and the tile's show. Built once per device and
 * updated in place, so that a focused ⋯ and an address typed stay when
 * data comes in. Its row and its head are the shared ListRow (AP Dropdowns
 * v1.5, Block 19), with ⋯ the head's right-most item.
 */

import { useLock as useSettingsLock } from "../shared/runlock";
import type { ComponentChildren, Ref } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import type { Device, DeviceDetail } from "../api";
import { deviceEntry, deviceIcon, mismatchText } from "../model/device";
import { actionRunner, type Outcome } from "../shared/action";
import { Age, Badge, ResultLine } from "../shared/badge";
import { DeviceIds } from "../shared/device";
import { FormFooter, Select, TextField, useDraft } from "../shared/field";
import { hasChanges, useForm } from "../shared/forms";
import { Icon } from "../shared/icon";
import { ListRow } from "../shared/listrow";
import { can } from "../shared/me";
import { candidatesOf, LifeBox, lifeOpen, lifeScope, readCandidates, toggleLife } from "../shared/lives";
import { MenuItem } from "../shared/menu";
import { Problems } from "../shared/problems";
import { useBusy } from "../shared/question";
import { RepairBox, repairOpen, repairScope, toggleRepair } from "../shared/repair";
import { session, stillSession } from "../shared/session";
import { useTipOn } from "../shared/tip";
import { fmtSetpoint, type Preset, PresetMark, presetOf, TEMP_OFF } from "../shared/setpoint";
import { deviceBadges, deviceItems, mismatchWords, problemsLabel, vwtItems } from "./facts";
import { useLook } from "../shared/look";
import { deviceCube, inApartment, lockCube, roomIdPart, roomView } from "./route";
import { SetpointsItem } from "./SetpointList";
import { openSettings, vwtFormKey } from "./store";
import { fmtShortTime } from "../shared/time";

/**
 * useDetail is the detail of a device of the Cube cube (deviceDetail of app.js, which keeps it in
 * state.details), where want says that its row shows some of it (a
 * thermostat's offset, the virtual thermostat's settings): asked for again
 * at every drawing of the row, so that the row follows once a write
 * had the details forgotten (forgetDetails), a read under way taken where
 * there is one; undefined before it came or where it failed,
 * error then what failed ("" once it came). again asks for it again and
 * resolves once it is there; where it cannot be had, the detail known
 * takes the settings sent (sent), which the server took.
 */
function useDetail(cube: string, d: Device, want: boolean): {
  detail: DeviceDetail | undefined;
  error: string;
  again: (sent: DeviceDetail["settings"]) => Promise<void>;
} {
  const [detail, setDetail] = useState<DeviceDetail | undefined>(state.details[devicePath(cube, d)]);
  const [error, setError] = useState("");
  useEffect(() => {
    if (!want) return;
    let gone = false;
    const n = session(); // an answer after a sign-out is dropped as one for a row gone
    deviceDetail(cube, d).then((x) => {
      if (gone || !stillSession(n)) return;
      setDetail(x);
      setError("");
    }, (e: Error) => {
      if (!gone && stillSession(n)) setError(e.message);
    });
    return () => {
      gone = true;
    };
  }, [want, cube, d]); // read where it is wanted, again where the device reported (a write forgets the details), as each report drew the row again before
  const again = (sent: DeviceDetail["settings"]) => {
    const n = session();
    return deviceDetail(cube, d).then((x) => {
      if (stillSession(n)) setDetail(x);
    }, () => {
      if (stillSession(n)) setDetail((x) => (x ? { ...x, settings: { ...x.settings, ...sent } } : x));
    });
  };
  return { detail, error, again };
}

/**
 * Cell is one cell of the values: label, number, unit, an icon and
 * the value's age after it. The number sits right-aligned in a fixed-width
 * span so the decimal points of a column line up. Temperatures (an icon given) are bold. A preset, where given,
 * takes the icon's place with its mark (the setpoint at the device's eco
 * or comfort temperature, D18), so that it costs no width. A cell of the
 * right column carries the class end, by which its values end at the
 * row's right edge.
 */
function Cell({ label, value, unit, icon, preset, at, stale, end }: {
  label: string;
  value: string;
  unit: string;
  icon?: string;
  preset?: Preset | null;
  at?: string;
  stale?: boolean;
  end?: boolean;
}) {
  const aged = !!at && value !== "";
  return (
    <span class={(aged ? (icon ? "cell aged" : "cell aged no-icon") : "cell") + (end ? " end" : "")}>
      <span class="k">{label}</span>
      <span class={icon ? "num temp" : "num"}>{value}</span>
      <span class="u">{value === "" ? "" : unit}</span>
      {icon && value !== "" && (preset ? <PresetMark preset={preset} cls="di" /> : <Icon symbol={icon} cls="di" />)}
      {aged && <Age at={at} stale={stale} />}
    </span>
  );
}

/** A cell's values, as Cell takes them. */
type CellOf = { label: string; value: string; unit: string; icon?: string; preset?: Preset | null; at?: string };

/**
 * Values is a thermostat's values in two columns: valve and offset on the
 * left, set and actual on the right, which goes under the left one where
 * the row is too narrow for both, a holiday's end under them; shown is the
 * device as its values are shown (an out-of-date one's last report). The
 * setpoint is OFF at 4.5 °C, without a unit, as the device shows it, and
 * marked in place of its gauge where it is the device's own eco or
 * comfort temperature (D11-A, D18).
 */
function Values({ d, shown, offset }: { d: Device; shown: Device; offset?: number }) {
  const s = shown.state || {};
  const left: CellOf[] = [];
  if (s.valve_pct !== undefined) left.push({ label: t("val.valve"), value: String(s.valve_pct), unit: "%", at: received(shown, "valve_pct") });
  if (isThermostat(shown)) left.push({ label: t("val.offset"), value: offset === undefined ? "" : (offset > 0 ? "+" : "") + fmtNum(offset, 1), unit: "°C" });
  const right: CellOf[] = [
    { label: t("val.set"), value: fmtSetpoint(s.setpoint, ""), unit: s.setpoint === TEMP_OFF ? "" : "°C", icon: "icon-set",
      preset: presetOf(s.setpoint, shown.eco_temp, shown.comfort_temp) },
    { label: t("val.actual"), value: fmtTemp(s.actual_temp, ""), unit: "°C", icon: "icon-is", at: received(shown, "actual_temp") },
  ];
  const col = "vals-col" + (left.length === right.length ? " level" : ""); // a WT's one value on the left has no line to be level with
  const cls = "device-vals" + (d.reported ? "" : " out-of-date") + (shown.stale ? " stale" : "");
  return (
    <div class={cls}>
      <span class={col}>{left.map((c) => <Cell key={c.label} {...c} stale={shown.stale} />)}</span>
      <span class={col}>{right.map((c) => <Cell key={c.label} {...c} stale={shown.stale} end />)}</span>
      {s.until && (
        // The vacation end spans the row, under the temperatures.
        <span class="cell wide">
          <span class="k">{t("val.until")}</span>
          <span>{fmtUntil(s.until)}</span>
        </span>
      )}
    </div>
  );
}

/**
 * useLock is a thermostat's Lock or Unlock, an item of its row's menu ⋯: a
 * write of its room's tile, busy while it runs and off while another write of
 * the tile does; a device in no room turns by itself.
 */
function useLock(cube: string, d: Device, ui?: RoomUI) {
  const own = useBusy();
  const locked = !!d.state?.panel_locked;
  const key = "device:" + d.rf_address;
  const busy = ui ? ui.sending === key : own.busy;
  return {
    locked,
    busy,
    off: !!ui?.sending && !busy,
    send() {
      if (ui) lockDevice(cube, d, !locked, null);
      else void own.run(() => lockDevice(cube, d, !locked, null));
    },
  };
}

/**
 * newBatteriesOffered says whether a device's row offers New batteries
 * (AP RefreshBatteries v1.0, D8-A): its battery level weak or low and its
 * battery flag off, as the Cube shows it now; with the flag still on the
 * device has not reported its new batteries yet.
 */
function newBatteriesOffered(d: Device): boolean {
  return !d.virtual && d.reported && (d.battery === "weak" || d.battery === "low") && !d.state?.battery_low;
}

/** The answer of POST …/devices/{rf}/battery: the level, the one before, and whether it changed. */
interface BatteryAnswer {
  battery: string;
  from: string;
  changed: boolean;
}

/**
 * useNewBatteries is a device's New batteries, an item of its row's menu ⋯,
 * for a role with configure: it tells the server that the device has new
 * batteries, whose level is then ok at once, and turns ⋯ until the answer,
 * which say gives the row's result line, the error's text where it failed.
 * The item and the badge go with the level's battery event, or with the next
 * device list, not with the answer.
 */
function useNewBatteries(cube: string, d: Device, say: (res: Outcome | null) => void) {
  const own = useBusy();
  const send = async () => {
    const n = session();
    // the row is gone with its Cube: the message line then says it, with the names as at the tap
    const named = cubeName(cube);
    const device = deviceName(d);
    const out = (res: Outcome) => {
      if (cubeShown(cube)) say(res);
      else sayElsewhere(t("result.elsewhere", { cube: named, room: device, text: res.text }), res.ok);
    };
    try {
      const res = await api<BatteryAnswer>("POST", devicePath(cube, d) + "/battery", { replaced: true });
      if (stillSession(n)) out({ text: t(res?.changed === false ? "device.newBatteriesOk" : "device.newBatteriesDone"), ok: true });
    } catch (e) {
      if (stillSession(n)) out({ text: t("device.newBatteriesFailed", { error: (e as Error).message }), ok: false });
    }
  };
  return { busy: own.busy, send: () => void own.run(send) };
}

const rfNorm = (x: string) => x.trim().toLowerCase();

/**
 * VirtualSettings are the two settings of the room's virtual wall
 * thermostat: how a room without a wall thermostat takes its temperature
 * from its radiator thermostats, and its radio address. Each is a draft
 * against the value stored (useDraft), which comes with the device's
 * detail, kept by the room (useForm, vwtFormKey), so that what is typed
 * stays when the device list closes, the rooms load again or a device
 * reports, until it is saved, reset or the room or its virtual
 * thermostat is gone. A form that has its drafts draws them at once, from
 * the stored values they hold, before the detail comes again; one that
 * has none yet keeps its fields and Save off until it has come, or says
 * in its result line that it could not be had. Save writes both, then
 * asks for the detail again before the drafts take it; where that cannot
 * be had, they take what was sent.
 */
function VirtualSettings({ v, room, serial, detail, error, saved }: {
  v: Device;
  room: PageRoom;
  serial: string;
  detail?: DeviceDetail;
  error: string;
  saved: (sent: DeviceDetail["settings"]) => Promise<void>;
}) {
  const form = useForm({ key: vwtFormKey(serial, room.id), name: { key: "vwt.formName", args: { room: room.name } }, open: () => openSettings(serial, room.id) });
  const s = detail?.settings || {};
  const methodAt = form.place<string>("temp_method");
  const addrAt = form.place<string>("rf_address");
  const kept = { method: methodAt.known(), addr: addrAt.known() };
  // the stored values: the detail's, else those the drafts hold (a form drawn again); none before either
  const ready = !!detail || (kept.method !== undefined && kept.addr !== undefined);
  const method = useDraft<string>(detail ? s.temp_method || "median" : kept.method ?? "median", undefined, ready ? methodAt : undefined);
  const addr = useDraft<string>(detail ? s.rf_address || "" : kept.addr ?? "", rfNorm, ready ? addrAt : undefined);
  const [result, setResult] = useState<Outcome | null>(null);
  const changed = method.changed || addr.changed;
  if (ready) form.track(changed, [method, addr]); // before, the form keeps what it said last
  const id = (f: string) => "vwt-" + (room.cube ? roomIdPart(room) : serial) + "-" + v.rf_address + "-" + f;
  const runner = actionRunner({ set: setResult, bound: true }); // an answer after a sign-out says nothing
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (!ready || !changed) return;
    const sent = { temp_method: method.value as "median" | "mean", rf_address: rfNorm(addr.value) };
    form.save(() => runner.run(async () => {
      const n = session();
      await api("PUT", devicePath(serial, v) + "/config", sent);
      if (!stillSession(n)) return; // an answer after a sign-out: no detail read after it
      forgetDetails();
      await saved(sent); // its detail asked for again, before the drafts take it
    }, t("vwt.saved"), (e) => e));
  };
  const failed: Outcome | null = !ready && error ? { text: t("msg.cannotLoad", { error }), ok: false, state: true } : null;
  return (
    <form {...form.props} class="vwt-settings needs-configure" onSubmit={submit}>
      <Select label={t("vwt.method")} id={id("method")} hint={t("vwt.methodHint")} name="temp_method" draft={method} disabled={!ready}
        options={["median", "mean"].map((m) => [m, t("vwt." + m)])} />
      <TextField label={t("vwt.address")} id={id("address")} hint={t("vwt.addressHint")} name="rf_address" maxLength={6}
        pattern="[0-9a-fA-F]{6}" placeholder={v.rf_address} draft={addr} disabled={!ready} />
      <FormFooter submit={t("action.save")} look={form.look} reset={form.reset} off={!ready || !changed} />
      <ResultLine res={result || failed} cls="tile-result" />
    </form>
  );
}

/** roomNames are the names of the devices of a room of the Cube, as the page holds them: those a repair's listing leaves free. */
function roomNames(cube: string, id: number): string[] {
  return (roomOfCube(cube, id)?.devices || []).map((x) => x.name || "");
}

/**
 * DeviceRow is a device of a room's list or of the devices without a
 * room: ui is its room's tile's, absent for a device in no room; room
 * names the sources of a virtual wall thermostat by the room's devices.
 * Its menu ⋯ (AP Dropdowns v1.3, Block 13) holds, each where the role holds
 * what it needs (can) and the device offers it: New batteries, Lock or Unlock,
 * Repair…, marked current while its box is open, Replaces… (structure) and
 * Restore settings (configure), whose boxes (shared/lives.tsx) open under the
 * row, each greyed, with the reason in a tip, where it needs what the Cube or
 * the device lacks (AP Apartments v1.4, Block 3), and then items, what the
 * caller adds (MenuItems, drawn in the markup); menuRef is ⋯'s button, which a
 * caller's question floats from and gives the focus back to, busy turns ⋯ while
 * what the caller sent from it runs. Without an item there is no ⋯, as for the
 * room's virtual wall thermostat; children follow the row (a form, a question).
 * A row that goes with the focus in it gives it to the next row's ⋯, else the
 * one before's, else a tile's device the tile's own ⋯, and the last device
 * without a room, which has no tile, the name of its Cube's card (ListRow's
 * useHandover); a repairs box that closes with the focus
 * last in the row, its Close pressed, gives the focus to ⋯ (its useFocusReturn).
 */
export function DeviceRow({ d, ui, room, cube, items, menuRef, busy, children }: {
  d: Device;
  /** The Cube of a row without a room (the devices without one). */
  cube?: string;
  ui?: RoomUI;
  room?: PageRoom;
  items?: ComponentChildren;
  menuRef?: Ref<HTMLElement>;
  busy?: boolean;
  children?: ComponentChildren;
}) {
  useLook();
  const serial = room ? roomView(room) : cube || ""; // the view the row is of: its Cube, or in an apartment's view the apartment
  // New batteries' outcome, kept by the row while its item goes with the level
  const [battery, setBattery] = useState<Outcome | null>(null);
  const batteries = useNewBatteries(serial, d, setBattery);
  const lock = useLock(serial, d, ui);
  const hold = useSettingsLock(room ? lockCube(room) : serial);
  // ⋯, which the hold's box floats from, handed on to the caller too
  const menu = useRef<HTMLElement | null>(null);
  const menuButton = (el: HTMLElement | null) => {
    menu.current = el;
    if (typeof menuRef === "function") menuRef(el);
    else if (menuRef) (menuRef as { current: HTMLElement | null }).current = el;
  };
  const virtual = !!d.virtual;
  // a device of an apartment's view has the routes of its lock and setpoint alone: no detail, no battery, repair or life items (rooms/route.ts)
  // by the room where there is one: the page's rooms are of one view alone
  const apt = room ? inApartment(room) : !!deviceCube(d);
  // An out-of-date device shows the values of its last report.
  const values = isThermostat(d) && !!(d.reported || (d.out_of_date && d.last_known));
  const { detail, error, again } = useDetail(serial, d, (values || virtual) && !apt);
  // the virtual thermostat's row is an expert's, but while its settings have changes not saved
  const expert = virtual && !(room && hasChanges(vwtFormKey(serial, room.id)));
  const type = virtual ? t("vwt.type") : typeName(d.type);
  // the virtual thermostat's row lists its settings while unsaved (vwtItems), as the tile's head does
  const rowItems = virtual && room ? [...deviceItems(d), ...vwtItems(room)] : deviceItems(d);
  const seen = Date.parse(d.last_seen || "");
  const seenLine = isNaN(seen) ? "" : t("age.lastSeen", { time: fmtShortTime(seen) });
  // the virtual thermostat's sources by their serial, the radio address of one not in the room
  const known = new Map((room?.devices || []).map((x) => [x.rf_address, x]));
  const from = virtual ? (d.sources?.actual_temp || []).map((rf) => known.get(rf)?.serial || rf) : [];
  const cfg = detail?.thermostat || detail?.wall_thermostat;
  const scope = repairScope(serial, "device", d.rf_address); // the Cube the row's rooms are of, also while another one's load is on its way
  const row = useRef<HTMLDivElement>(null);
  const repairing = repairOpen(scope);
  const name = deviceName(d);
  // Replaces…, Restore settings and the life history: their boxes' scopes, and the reason one is greyed
  const replaceScope = lifeScope(serial, d.rf_address, "replace");
  const restoreScope = lifeScope(serial, d.rf_address, "restore");
  const historyScope = lifeScope(serial, d.rf_address, "history");
  const replacing = lifeOpen(replaceScope);
  const restoring = lifeOpen(restoreScope);
  const historic = lifeOpen(historyScope);
  // the life the store keeps of it: none for a device the Cube's list does not name (one without a room, as a device paired
  // and not put anywhere), where all three items are greyed; what the server offers it to replace (its Cube, its type family)
  // is read as the menu opens (lifeItemsRead), with the detail, and not before
  const lived = detail || state.details[devicePath(serial, d)];
  const life = lived?.life;
  const noLife = !virtual && lived && !life ? t("life.noLife", { device: name }) : "";
  const candidates = virtual ? undefined : candidatesOf(serial, d);
  const noReplace = useTipOn(noLife || (!virtual && candidates?.length === 0 ? t("life.replaceNone") : ""));
  const noRestore = useTipOn(!isThermostat(d) ? t("life.restoreNone") : noLife || (life?.provisional ? t("life.restoreProvisional") : life?.restorable === false ? t("life.restoreNoSource") : ""));
  const noHistory = useTipOn(noLife);
  // what greys the life items, the device's detail and the lives it may replace, is read as the menu opens: nothing for a row whose menu stays shut
  const lifeItemsRead = (open: boolean) => {
    if (!open || virtual || apt) return;
    const n = session();
    deviceDetail(serial, d).then((x) => {
      if (!stillSession(n)) return;
      void again({});
      if (x.life && can("structure")) void readCandidates(serial, d);
    }, () => {});
  };
  return (
    <ListRow cls={virtual ? "device virtual" + (expert ? " expert-only" : "") : "device"} rootRef={row} rootProps={{ "data-rf": d.rf_address }}
      fallback={() => [row.current?.closest(".tile")?.querySelector<HTMLElement>(".tile-head details.dots > summary"),
        document.querySelector<HTMLElement>('.cube-card[data-cube="' + serial + '"] .card-fold')]}
      focusBack={repairing || replacing || restoring || historic} onMenu={lifeItemsRead} headCls="device-head head-row" icon={virtual ? "icon-room" : deviceIcon(d)} iconCls="device-type-icon" iconLabel={type}
      whoCls="device-who"
      title={<span class="device-name">{d.name || t("device.unnamed") + " · " + (d.serial || d.rf_address)}</span>}
      badges={(
        <span class="device-badges head-end">
          <Problems entries={[deviceEntry(d, rowItems)]} label={problemsLabel(rowItems)} />
          {(d.mismatches || []).map((m, i) => (
            <Badge key={"m" + i} kind="warn mismatch-badge" text={mismatchWords(m, serial)} title={mismatchText(m, serial)} />
          ))}
          {deviceBadges(d).map((b) => (
            <Badge key={b.kind + ":" + b.text} kind={b.kind} text={b.text} title={b.kind.includes("stale-badge") && seenLine ? seenLine : undefined}>
              <Age at={b.at} stale={d.stale} />
            </Badge>
          ))}
        </span>
      )}
      sub={(
        <div class="device-sub muted expert-only">
          <span class="device-type">{type}</span>
          <span class="device-rf mono"><DeviceIds serial={d.serial} rf={d.rf_address} /></span>
          {seenLine && <span class="device-seen expert-only">{seenLine}</span>}
          {from.length > 0 && <span class="device-seen">{t("vwt.from", { devices: from.join(", ") })}</span>}
        </div>
      )}
      menuCls="device-menu" menuSummaryCls="device-menu-sum" menuRef={menuButton} busy={!!busy || batteries.busy || lock.busy}
      label={t("device.menuLabel", { device: name })}
      items={(
        <>
          {!apt && newBatteriesOffered(d) && can("configure") && (
            <MenuItem cls="device-batteries" label={t("device.newBatteries")} title={t("device.newBatteriesTitle")} aria={t("device.newBatteriesLabel", { device: name })}
              busy={batteries.busy} onClick={batteries.send} />
          )}
          {isThermostat(d) && !virtual && can("lock") && (
            <MenuItem cls="device-lock" label={t(lock.locked ? "device.unlock" : "device.lock")} busy={lock.busy} disabled={lock.off} held={hold.locked}
              onClick={() => {
                if (!hold.locked) return lock.send();
                if (menu.current) hold.press(menu.current);
              }} />
          )}
          {/* an apartment's device is named by its radio address, the one name a scoped reader's lines have */}
          {isThermostat(d) && !virtual && <SetpointsItem cube={apt ? undefined : serial} apt={room?.apt} device={apt ? d.rf_address : d.serial || d.rf_address} name={name} />}
          {!apt && !virtual && can("repair") && (
            // The device's repairs: its configuration for a thermostat, its
            // room by radio or in the list, under the name its room's
            // devices leave free.
            <MenuItem cls="repair-open" label={t("repair.open")} aria={t("repair.openLabel", { what: name })} current={repairing}
              onClick={() => toggleRepair(scope, "device", devicePath(serial, d), { skip: isThermostat(d) ? [] : ["config"], names: (id: number) => roomNames(serial, id) })} />
          )}
          {!apt && !virtual && can("structure") && (
            <MenuItem cls="life-replace-open" label={t("life.replaceOpen")} aria={t("life.replaceOpenLabel", { device: name })} current={replacing}
              greyed={noReplace.box ? noReplace.greyed : undefined}
              onClick={() => toggleLife(replaceScope, "replace", serial, d)} />
          )}
          {!apt && !virtual && can("configure") && (
            <MenuItem cls="life-restore-open" label={t("life.restoreOpen")} aria={t("life.restoreOpenLabel", { device: name })} current={restoring}
              greyed={noRestore.box ? noRestore.greyed : undefined}
              onClick={() => toggleLife(restoreScope, "restore", serial, d)} />
          )}
          {!apt && !virtual && (
            // The device's lives, across the Cubes: every role reads them.
            <MenuItem cls="life-history-open" label={t("life.historyOpen")} aria={t("life.historyOpenLabel", { device: name })} current={historic}
              greyed={noHistory.box ? noHistory.greyed : undefined}
              onClick={() => toggleLife(historyScope, "history", serial, d)} />
          )}
          {!apt && !virtual && noReplace.box}
          {!apt && !virtual && noRestore.box}
          {!apt && !virtual && noHistory.box}
          {items}
        </>
      )}>
      {values ? <Values d={d} shown={d.reported ? d : { ...d, state: d.last_known }} offset={cfg?.temp_offset} /> : <div class="device-vals hidden" />}
      {!virtual && !apt && <ResultLine res={battery} cls="tile-result battery-result" role="status" />}
      {hold.hint}
      {!virtual && !apt && <RepairBox scope={scope} />}
      {!virtual && !apt && <LifeBox scope={restoreScope} />}
      {!virtual && !apt && <LifeBox scope={replaceScope} />}
      {!virtual && !apt && <LifeBox scope={historyScope} />}
      {virtual && room && <VirtualSettings v={d} room={room} serial={serial} detail={detail} error={error} saved={again} />}
      {children}
    </ListRow>
  );
}

/**
 * DeviceList is a tile's device list: its devices, or that it has none,
 * then in expert mode the room's virtual wall thermostat.
 */
export function DeviceList({ room, ui }: { room: PageRoom; ui: RoomUI }) {
  useLook();
  return (
    <>
      {room.devices.length === 0 && <p class="muted">{t("room.noDevices")}</p>}
      {room.devices.map((d) => <DeviceRow key={d.rf_address} d={d} ui={ui} room={room} />)}
      {room.vwt && !room.cube && <DeviceRow key={"vwt:" + room.id} d={room.vwt} ui={ui} room={room} />}
    </>
  );
}
