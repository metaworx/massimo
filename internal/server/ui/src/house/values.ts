// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/values.ts
 *
 * The settings as the page Settings shows them (AP HouseSettings, Block 7):
 * what each setting is, the rooms of a Cube with their thermostats' values
 * as the server says them and as they will be once what is chosen is sent,
 * and what a choice or a Reset puts into the selection. A value is the
 * server's (GET …/config): the page guesses none, and one it does not say
 * is unknown. Rooms are told apart by their Cube and number.
 */

import type { ConfigOverview, OverviewDevice } from "../api";
import { fits, ruleOf } from "../shared/configrules";
import { can } from "../shared/me";
import { lockOf } from "../shared/runs";
import { type Choice, choiceOf, choose, discard, isSending, takes } from "../shared/runselection";
import { fmtSetpoint } from "../shared/setpoint";
import type { Mark } from "./weeks";

/** A setting: a card, and the fields it sets together (the descaling's day and hour). */
export interface Setting {
  id: string;
  fields: string[];
  /** The text key of its name. */
  name: string;
  /** Each device's own: never set for a room, a Cube or all. */
  perDevice?: boolean;
}

const one = (id: string, name: string, perDevice?: boolean): Setting => ({ id, fields: [id], name, perDevice });

/** The settings, in the page's order; the week programme, a page of its own, is not among them. */
export const SETTINGS: Setting[] = [
  one("comfort_temp", "cfg.comfort"),
  one("eco_temp", "cfg.eco"),
  one("window_open_temp", "roomsettings.windowTemp"),
  one("window_open_minutes", "roomsettings.windowMinutes"),
  one("max_setpoint", "cfg.maxTemp"),
  one("min_setpoint", "cfg.minTemp"),
  one("boost_minutes", "cfg.boostMinutes"),
  one("boost_valve_pct", "cfg.boostValve"),
  { id: "decalc", fields: ["decalc_day", "decalc_hour"], name: "cfg.decalc" },
  one("max_valve_pct", "cfg.maxValve"),
  one("valve_offset_pct", "cfg.valveOffset"),
  one("temp_offset", "cfg.tempOffset", true),
  one("display_actual", "roomsettings.display"),
  one("locked", "house.keyLock"),
];

/** A value: a number, on or off, or the descaling's day and hour. */
export type Value = number | boolean | [string, number];

/** A thermostat of a room, as the Cube says it; awaited where a run over has not been read since. */
export interface Dev {
  serial: string;
  room: number;
  roomName: string;
  rf: string;
  name: string;
  wall: boolean;
  device: OverviewDevice;
  awaited: boolean;
}

/** A room with its thermostats; its key tells it from every other. */
export interface SettingsRoom {
  serial: string;
  id: number;
  name: string;
  key: string;
  devices: Dev[];
}

/** roomsRead are the rooms of a Cube's values that have a thermostat, named as the page holds them. */
export function roomsRead(serial: string, overview: ConfigOverview, awaited: number[]): SettingsRoom[] {
  return overview.rooms.flatMap((r) => {
    const own = roomOfCube(serial, r.id);
    const name = own?.name || r.name;
    const devices = r.devices.map((d): Dev => {
      const known = own?.devices.find((x) => x.rf_address === d.rf_address);
      return { serial, room: r.id, roomName: name, rf: d.rf_address, name: known ? deviceName(known) : d.name || d.rf_address,
        wall: d.type === "wall_thermostat", device: d, awaited: awaited.includes(r.id) };
    });
    return devices.length ? [{ serial, id: r.id, name, key: serial + "-" + r.id, devices }] : [];
  });
}

/** holds says whether the thermostat has the setting. */
export function holds(d: Dev, s: Setting): boolean {
  return s.fields.every((f) => takes(d.device.type, f) && (f !== "display_actual" || d.wall));
}

const present = (d: Dev, field: string) => (d.device.config as unknown as Record<string, unknown>)[field];

/** choiceFor is the device's choice of a field; one made while it was in another room is not this room's. */
function choiceFor(d: Dev, field: string): Choice | undefined {
  const c = choiceOf(d.serial, d.rf, field);
  return c?.room === d.room ? c : undefined;
}

function valueOf(values: unknown[]): Value | undefined {
  if (values.some((v) => v === undefined || v === null)) return undefined;
  return (values.length === 1 ? values[0] : values) as Value;
}

/** now is the value the server says the device has, undefined where it says none. */
export function now(d: Dev, s: Setting): Value | undefined {
  return valueOf(s.fields.map((f) => present(d, f)));
}

/** next is the value the device will have once what is chosen is sent. */
export function next(d: Dev, s: Setting): Value | undefined {
  return valueOf(s.fields.map((f) => choiceFor(d, f)?.value ?? present(d, f)));
}

/** chosen says whether a choice of the setting is not sent yet, sending whether a run has one. */
export const chosen = (d: Dev, s: Setting) => s.fields.some((f) => !!choiceFor(d, f) && !isSending(choiceFor(d, f) as Choice));
export const sending = (d: Dev, s: Setting) => s.fields.some((f) => !!choiceFor(d, f) && isSending(choiceFor(d, f) as Choice));

/** marks are what the server says of the device's value, in words. */
export function marks(d: Dev, s: Setting): Mark[] {
  const set: Record<Mark, boolean> = {
    outOfDate: d.device.out_of_date,
    notReported: d.device.silent && !d.device.out_of_date,
    onItsWay: s.fields.some((f) => d.device.pending.includes(f)),
    unconfirmed: s.fields.some((f) => d.device.unconfirmed.includes(f)),
    notReread: d.awaited,
  };
  return (Object.keys(set) as Mark[]).filter((m) => set[m]);
}

export const idOf = (v: Value | undefined) => JSON.stringify(v ?? null);

export const same = (a: Value | undefined, b: Value | undefined) => idOf(a) === idOf(b);

/** number formats a signed offset. */
const signed = (v: number) => (v > 0 ? "+" : "") + fmtTemp(v);

/** text is a value in words. */
export function text(s: Setting, v: Value | undefined): string {
  if (v === undefined) return t("roomsettings.unknown");
  if (s.id === "decalc") {
    const [day, hour] = v as [string, number];
    return t("dayShort." + day) + " " + hour + ":00";
  }
  if (s.id === "display_actual") return t(v ? "roomsettings.displayMeasured" : "roomsettings.displaySet");
  if (s.id === "locked") return t(v ? "roomsettings.lockOn" : "roomsettings.lockOff");
  if (s.id === "temp_offset") return signed(v as number);
  if (s.id.endsWith("_minutes")) return v + " " + t("unit.minutes");
  if (s.id.endsWith("_pct")) return v + " %";
  return fmtSetpoint(v as number);
}

/** distinct are the values once each, in their order; the unknown left out. */
export function distinct(values: (Value | undefined)[]): Value[] {
  const out: Value[] = [];
  for (const v of values) if (v !== undefined && !out.some((x) => same(x, v))) out.push(v);
  return out.sort((a, b) => (typeof a === "number" ? a - (b as number) : idOf(a).localeCompare(idOf(b))));
}

export const nowValues = (devs: Dev[], s: Setting) => distinct(devs.map((d) => now(d, s)));
export const nextValues = (devs: Dev[], s: Setting) => distinct(devs.map((d) => next(d, s)));
export const inUse = (devs: Dev[], s: Setting) => distinct([...devs.map((d) => now(d, s)), ...devs.map((d) => next(d, s))]);

/** single is the one value of devs once sent, undefined where they differ or one is unknown. */
export function single(devs: Dev[], s: Setting): Value | undefined {
  const v = devs.length ? next(devs[0], s) : undefined;
  return devs.every((d) => same(next(d, s), v)) ? v : undefined;
}

/** mayChoose says whether the user may choose a value of the setting: the key lock needs lock. */
export const mayChoose = (s: Setting) => s.id !== "locked" || can("lock");

/** free are the devices of the Cubes not being sent to. */
export const free = (devs: Dev[]) => devs.filter((d) => !lockOf(d.serial));

/** amount is a number as the page's language writes it. */
const amount = (v: number) => fmtNum(v, Number.isInteger(v) ? 0 : 1);

/** rangeText says what a number setting takes. */
export function rangeText(field: string): string {
  if (field === "boost_minutes") return t("roomsettings.rangeBoost");
  const r = ruleOf(field);
  return r ? t("roomsettings.range", { min: amount(r.min), max: amount(r.max), step: amount(r.step) }) : "";
}

/**
 * crossing is why a minimum or maximum cannot be what target says: once
 * sent, the minimum of a device would be above its maximum. "" where none.
 */
function crossing(devs: Dev[], s: Setting, target: (d: Dev) => Value | undefined): string {
  const min = s.id === "min_setpoint";
  if (!min && s.id !== "max_setpoint") return "";
  const other = SETTINGS.find((x) => x.id === (min ? "max_setpoint" : "min_setpoint")) as Setting;
  for (const d of devs) {
    const v = target(d) as number | undefined;
    const o = next(d, other) as number | undefined;
    if (v === undefined || o === undefined || (min ? v <= o : v >= o)) continue;
    return t(min ? "roomsettings.minAbove" : "roomsettings.maxBelow", { value: fmtSetpoint(v), other: fmtSetpoint(o), device: d.name });
  }
  return "";
}

/** refusal is why value cannot be chosen for devs, "" where it can. */
export function refusal(devs: Dev[], s: Setting, value: Value): string {
  if (typeof value === "number" && !fits(s.fields[0], value)) return t("roomsettings.refused", { value: amount(value), range: rangeText(s.fields[0]) });
  return crossing(devs, s, () => value);
}

/**
 * apply chooses value for devs, or says why not. ownOf says whether the
 * choice is for that device alone rather than for its room.
 */
export function apply(devs: Dev[], s: Setting, value: Value, ownOf: (d: Dev) => boolean): string {
  const why = refusal(devs, s, value);
  if (why) return why;
  const values = s.fields.length > 1 ? (value as unknown[]) : [value];
  for (const d of devs) {
    s.fields.forEach((field, i) => {
      choose({ serial: d.serial, room: d.room, rf: d.rf, field, value: values[i], own: ownOf(d) }, present(d, field));
    });
  }
  return "";
}

/** reset takes back devs' choices of the setting that no run sends, or says why not. */
export function reset(devs: Dev[], s: Setting): string {
  const why = crossing(devs.filter((d) => chosen(d, s)), s, (d) => now(d, s));
  if (why) return why;
  for (const d of devs) {
    for (const field of s.fields) {
      const c = choiceFor(d, field);
      if (c && !isSending(c)) discard(c);
    }
  }
  return "";
}
