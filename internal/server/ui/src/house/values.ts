// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/values.ts
 *
 * The settings as the page Room settings shows them (AP HouseSettings, Block 7):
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
import { type Choice, barred, choiceOf, choose, discard, isSending, takes } from "../shared/runselection";
import { fmtSetpoint } from "../shared/setpoint";
import type { Mark } from "./weeks";
import { valueText } from "./words";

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
  return s.fields.every((f) => takes(d.device.type, f));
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

/** dead says whether a choice will never be sent: no run has it, and the user may no longer send it. */
const dead = (c: Choice) => !isSending(c) && barred(c);

/** next is the value the device will have once what is chosen is sent; a choice that cannot be sent counts for nothing. */
export function next(d: Dev, s: Setting): Value | undefined {
  return valueOf(s.fields.map((f) => {
    const c = choiceFor(d, f);
    return c && !dead(c) ? c.value : present(d, f);
  }));
}

/** chosen says whether a choice of the setting is not sent yet, dropped whether one is there that cannot be sent, sending whether a run has one. */
export const chosen = (d: Dev, s: Setting) => s.fields.some((f) => !!choiceFor(d, f) && !isSending(choiceFor(d, f) as Choice) && !barred(choiceFor(d, f) as Choice));
export const dropped = (d: Dev, s: Setting) => s.fields.some((f) => !!choiceFor(d, f) && dead(choiceFor(d, f) as Choice));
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

/** text is a value in words; the descaling's day, short, with its hour. */
export function text(s: Setting, v: Value | undefined): string {
  if (v === undefined || s.fields.length === 1) return valueText(s.fields[0], v);
  const [day, hour] = v as [string, number];
  return t("dayShort." + day) + " " + valueText(s.fields[1], hour);
}

/** order puts numbers by size, off before on, and the descaling by the week's days, then the hour. */
function order(a: Value, b: Value): number {
  if (Array.isArray(a)) {
    const [day, hour] = b as [string, number];
    return MassimoWeekProgram.DAYS.indexOf(a[0]) - MassimoWeekProgram.DAYS.indexOf(day) || a[1] - hour;
  }
  return Number(a) - Number(b);
}

/** distinct are the values once each, in order; the unknown left out. */
export function distinct(values: (Value | undefined)[]): Value[] {
  const out: Value[] = [];
  for (const v of values) if (v !== undefined && !out.some((x) => same(x, v))) out.push(v);
  return out.sort(order);
}

export const nowValues = (devs: Dev[], s: Setting) => distinct(devs.map((d) => now(d, s)));
export const nextValues = (devs: Dev[], s: Setting) => distinct(devs.map((d) => next(d, s)));
export const inUse = (devs: Dev[], s: Setting) => distinct([...devs.map((d) => now(d, s)), ...devs.map((d) => next(d, s))]);

/** listed are devs' values now or once sent, in words, unknown named among them. */
export function listed(devs: Dev[], s: Setting, of: typeof now): string[] {
  const values = devs.map((d) => of(d, s));
  return [...distinct(values), ...(values.includes(undefined) ? [undefined] : [])].map((v) => text(s, v));
}

/**
 * differs says whether a thermostat is the one of its room that differs, by
 * the values once sent, an unknown one aside: whether it differs, nobody
 * knows. Where all known ones will be equal, none does; else each whose
 * value is not the most common, and where none is the most common, every one.
 */
export function differs(d: Dev, room: Dev[], s: Setting): boolean {
  if (s.perDevice || s.id === "display_actual" || s.id === "locked") return false;
  if (next(d, s) === undefined) return false;
  const count = new Map<string, number>();
  for (const v of room.map((x) => next(x, s))) if (v !== undefined) count.set(idOf(v), (count.get(idOf(v)) || 0) + 1);
  if (count.size < 2) return false;
  const most = Math.max(...count.values());
  return [...count.values()].filter((n) => n === most).length > 1 || count.get(idOf(next(d, s))) !== most;
}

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
 * words are the keys that say it: those of a refusal by default.
 */
export function crossing(devs: Dev[], s: Setting, target: (d: Dev) => Value | undefined, words = ["roomsettings.minAbove", "roomsettings.maxBelow"]): string {
  const min = s.id === "min_setpoint";
  if (!min && s.id !== "max_setpoint") return "";
  const other = SETTINGS.find((x) => x.id === (min ? "max_setpoint" : "min_setpoint")) as Setting;
  for (const d of devs) {
    const v = target(d) as number | undefined;
    const o = next(d, other) as number | undefined;
    if (v === undefined || o === undefined || (min ? v <= o : v >= o)) continue;
    return t(words[min ? 0 : 1], { value: fmtSetpoint(v), other: fmtSetpoint(o), device: d.name });
  }
  return "";
}

/** refusal is why value cannot be chosen for devs, "" where it can; of the descaling's two it is the hour that has a range. */
export function refusal(devs: Dev[], s: Setting, value: Value): string {
  const field = s.fields[s.fields.length - 1];
  const n = Array.isArray(value) ? value[1] : value;
  if (typeof n === "number") {
    if (!Number.isFinite(n)) return t("roomsettings.enter", { range: rangeText(field) });
    if (!fits(field, n)) return t("roomsettings.refused", { value: amount(n), range: rangeText(field) });
  }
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
