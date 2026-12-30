// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/House.tsx
 *
 * The House tile, above the rooms, named after the chosen Cube, the cube
 * before its name, "All rooms of …" its tooltip: ECO, AUTO, COMFORT, MANU
 * and Holiday, its case before it, for the whole house or the rooms
 * ticked, each opening the one panel with its choice (AP RoomsPage v1.0,
 * Block 7, D7-A), which sets what the panel offers and its defaults: a
 * temperature for MANU, the first room's setpoint, and for Holiday, OFF;
 * permanently or until a date and time for all but AUTO, Holiday until a
 * date alone, a week ahead at 06:00 (D6-A), the date shown only with
 * until (D8-A), a field hidden no part of the form; for ECO and COMFORT
 * also until the next switch point of each room's week programme, then
 * Auto, named with the ticked rooms' time or times, a time within the next
 * 24 hours alone, else with its date, and not from a minute before it by the
 * Cube's clock (AP SetpointModes v1.1, Block 6); and
 * a room with a thermostat each. Send refuses an end that has passed, and
 * where it sends auto or manual names the ticked rooms whose holiday it
 * ends (D19-B), and reads the programmes and the rooms again first, sending
 * nothing where the panel would then say another thing (useCheckedSend);
 * else it sets one room after another and says how each went, another Cube
 * chosen meanwhile or not. Under the modes,
 * the house's lowest and highest measured and set
 * temperature, from the rooms' virtual wall thermostats, a stale measured
 * one left out while any is fresh, without a room's name (D9-A, D10-A).
 * Built once and updated in place, so that the rooms ticked, the focus and
 * what is typed stay when the rooms load again.
 */

import { useEffect, useLayoutEffect, useRef } from "preact/hooks";
import { CubeIcon } from "../model/cube";
import { ResultLine, StateLine } from "../shared/badge";
import { Choices } from "../shared/choices";
import { DateTime, FormFooter, Stepper } from "../shared/field";
import { hid } from "../shared/cls";
import { APARTMENT_ICON, Icon } from "../shared/icon";
import { session, stillSession } from "../shared/session";
import { fmtSetpoint, TEMP_OFF } from "../shared/setpoint";
import { Tip } from "../shared/tip";
import { untracked } from "@preact/signals";
import { useLook } from "../shared/look";
import { roomDom, roomKey, roomRoute, roomView } from "./route";
import { houseOf, type House as Panel } from "./store";
import { apiUntil } from "../model/room";
import { come, named, soon, type Switch, untilSwitches, useNextSwitches } from "./Presets";

/** The modes of the House tile, by their value, with their button's id and their text; Holiday the fifth (D7-A). */
const MODES: [string, string, string][] = [["eco", "house-eco", "mode.eco"], ["auto", "house-auto", "mode.auto"], ["comfort", "house-comfort", "mode.comfort"],
  ["manual", "house-manu", "mode.manu"], ["vacation", "house-holiday", "house.holiday"]];

/** A duration of the House panel: permanently, until a date and time, or until the next switch point of each room (switch). */
type Duration = "permanent" | "until" | "switch";

/** withTemp says whether a mode takes the panel's temperature: MANU and Holiday; ECO and COMFORT take each room's own. */
function withTemp(mode: string): boolean {
  return mode === "manual" || mode === "vacation";
}

/**
 * durationsOf are the durations the panel offers for a mode: Holiday's
 * until alone, ECO's and COMFORT's also until the next switch point, else
 * permanently and until (AUTO's row hidden).
 */
function durationsOf(mode: string): Duration[] {
  if (mode === "vacation") return ["until"];
  return mode === "eco" || mode === "comfort" ? ["permanent", "until", "switch"] : ["permanent", "until"];
}

/**
 * durationOf is the duration in effect for a mode: the one chosen where the
 * mode offers it, else its first, permanently or Holiday's until; the one
 * chosen stays as it was.
 */
function durationOf(house: Panel, mode: string): Duration {
  const offered = durationsOf(mode);
  return offered.includes(house.duration) ? house.duration : offered[0];
}

/** weekAhead is Holiday's end by default: a week from today at 06:00 (D6-A). */
function weekAhead(): string {
  const d = new Date();
  d.setDate(d.getDate() + 7);
  d.setHours(6, 0, 0, 0);
  return localDateTimeValue(d);
}

/** passed says whether an end, as the date and time field holds it, is not after now; an end that cannot be read counts as passed. */
function passed(until: string): boolean {
  return !(Date.parse(until) > Date.now());
}

/**
 * choose makes mode the panel's choice with its defaults (D7-A), each
 * where the user has not changed the value: the temperature, MANU's the
 * first room's setpoint (DEFAULT_TEMP where it has none) and Holiday's
 * OFF; the end, Holiday's a week ahead at 06:00, else tomorrow morning.
 * An end refused as passed is no longer marked once another choice is
 * made.
 */
function choose(cube: string, mode: string): void {
  const house = houseOf(cube);
  house.mode = mode;
  if (!house.tempTyped) {
    if (mode === "vacation") house.temp = String(TEMP_OFF);
    else if (mode === "manual") {
      const first = roomsOfCube(cube).find(roomThermostat);
      const s = first ? roomState(first) : null;
      house.temp = String(s && s.setpoint !== undefined ? s.setpoint : DEFAULT_TEMP);
    }
  }
  if (!house.untilTyped) house.until = mode === "vacation" ? weekAhead() : tomorrowMorning();
  house.untilRefused = false;
}

/**
 * Segments is a choice of one among a few, as radio buttons side by side
 * (.seg), each option its value and its label; name groups the buttons.
 */
function Segments({ name, options, value, set }: { name: string; options: [string, string][]; value: string; set: (v: string) => void }) {
  return (
    <span class="seg">
      {options.map(([v, label]) => (
        <label key={v}>
          <input type="radio" name={name} value={v} checked={value === v} onChange={() => set(v)} /> <span>{label}</span>
        </label>
      ))}
    </span>
  );
}

/** What openHouse asks to have the focus once the panel is drawn: the temperature, the end, or the mode chosen. */
let focusNext: "temp" | "until" | "mode" | null = null;

/**
 * openHouse opens the panel of the Cube shown with mode chosen and its defaults (choose):
 * the temperature the choice's each time, the end the choice's where none
 * is typed yet or the one typed has passed, the result of the last Send
 * gone; the focus on the temperature for MANU, on the end for Holiday, as
 * the tile's holiday form has it, else on the mode.
 */
export function openHouse(mode: string): void {
  const cube = state.drawn || "";
  const house = houseOf(cube);
  house.tempTyped = false;
  if (house.untilTyped && passed(house.until)) house.untilTyped = false;
  choose(cube, mode);
  house.result = null;
  house.open = true;
  focusNext = mode === "manual" ? "temp" : mode === "vacation" ? "until" : "mode";
}

/** closeHouse closes the panel; what it holds stays for the next time it opens. */
export function closeHouse(): void {
  houseOf(state.drawn || "").open = false;
}

/**
 * dropHouse closes the Cube's panel and forgets what was filled in, typed or
 * said in it, as the rooms of another Cube are drawn (app.js drawCube); the
 * rooms ticked stay. A run under way goes on.
 */
export function dropHouse(cube: string): void {
  Object.assign(houseOf(cube), { open: false, duration: "permanent", temp: "20", until: "", tempTyped: false, untilTyped: false, untilRefused: false, result: null });
  focusNext = null;
}

/** ticked says whether a room is ticked: every room is, until it is unticked. */
function ticked(room: PageRoom): boolean {
  return houseOf(roomView(room)).ticks[roomKey(room)] !== false;
}

/**
 * Asked is what a press of Send asks for, taken as it is pressed, as the
 * panel may have gone with another Cube's rooms by the time it is sent
 * (dropHouse): the view whose rooms are drawn (a Cube's serial, or
 * "apt:<uid>") and its name, the rooms ticked
 * that have a thermostat, the mode, the duration, the end (until, "" where
 * none is sent) and the temperature.
 */
type Asked = { cube: string; name: string; rooms: PageRoom[]; mode: string; duration: Duration; until: string; temp: number };

/** askNow is what the panel asks for as it stands. */
function askNow(): Asked {
  const cube = state.drawn || "";
  const house = houseOf(cube);
  const mode = house.mode;
  const duration = durationOf(house, mode);
  return {
    cube,
    name: viewName(cube),
    rooms: roomsOfCube(cube).filter((r) => roomThermostat(r) && ticked(r)),
    mode,
    duration,
    until: duration === "until" && mode !== "auto" ? apiUntil(house.until) : "",
    temp: clampTemp(parseFloat(house.temp) || DEFAULT_TEMP),
  };
}

/**
 * houseRequests sends what a press asked for (asked): one room command after
 * another, a choice with an end sent as a holiday until it (Holiday always),
 * each room's outcome in the panel's result line as it comes, its setpoint
 * as the devices show it (OFF for 4.5 °C), and each room's tile waiting for
 * its thermostats to show it, as after the tile's own write. Until the next
 * switch point, each room is sent auto with its temperature, and its outcome
 * names the time seen has for it.
 */
async function houseRequests(asked: Asked, seen: Record<string, Switch>): Promise<void> {
  const { cube, name, rooms, mode, duration, until } = asked;
  if (mode === "vacation" && !until) return; // a holiday has an end: the field asks for it (required)
  const house = houseOf(cube);
  if (!rooms.length) {
    house.result = { text: t("house.noRoom"), ok: true, state: true };
    return;
  }
  house.result = { text: t("house.sending"), ok: true, state: true };
  const n = session();
  const elsewhere = (line: string) => t("result.elsewhereCube", { cube: name, text: line });
  const results: string[] = [];
  const failures: string[] = [];
  for (const room of rooms) {
    if (!stillSession(n)) return; // signed out meanwhile: the next rooms are not written, nothing is said
    if (lostView(cube)) return; // the apartment is not the user's any more: the same, and nothing names it (app.js)
    if (!roomThermostat(room)) continue;
    try {
      let temp: number | undefined = asked.temp;
      if (mode === "eco" || mode === "comfort") {
        temp = (await presetTemps(room))[mode]; // the room's (RoomMajority.D19-A)
        if (!stillSession(n)) return; // a read answered after a sign-out, sent again for whoever signed in: no setpoint after it
        if (temp === undefined) throw new Error(t(mode === "eco" ? "house.noEco" : "house.noComfort"));
      }
      let body: Record<string, unknown> = { mode: "auto" };
      if (duration === "switch") body = { mode: "auto", temp };
      else if (mode !== "auto") body = until ? { mode: "vacation", temp, until } : { mode: "manual", temp };
      const res = await api<{ discarded?: boolean } | null>("PUT", roomRoute(room) + "/setpoint", body);
      if (!stillSession(n)) return;
      awaitMembers(room, body, res); // the room's tile waits for its thermostats, as after its own write
      let what = t("house.auto");
      if (duration === "switch") what = untilNext(fmtSetpoint(temp), seen[roomKey(room)]);
      else if (mode !== "auto") what = until ? t("house.tempUntil", { temp: fmtSetpoint(temp), until }) : fmtSetpoint(temp);
      results.push(res && res.discarded ? t("house.roomDiscarded", { room: room.name }) : t("house.roomOk", { room: room.name, what }));
      if (res && res.discarded) failures.push(results[results.length - 1]);
    } catch (e) {
      results.push(t("house.roomError", { room: room.name, error: (e as Error).message }));
      failures.push(results[results.length - 1]);
    }
    if (!stillSession(n) || lostView(cube)) return;
    house.result = { text: results.join("\n"), ok: true, state: true }; // rooms still to come
  }
  if (lostView(cube)) return;
  house.result = { text: results.join("\n"), ok: !failures.length };
  // the panel shows a run only while it is open over its Cube's rooms: else the failures, or all of it, go to the message line
  if (!cubeShown(cube) || !house.open) {
    if (failures.length) for (const line of failures) sayElsewhere(elsewhere(line), false);
    else sayElsewhere(results.map(elsewhere).join("\n"), true);
  }
  loadCubes().catch(() => {});
}

/**
 * untilNext words a room's outcome of a temperature kept until its next
 * switch point, named where the room's read (at) has one still to come
 * (named): its time of day alone within the next 24 hours by the Cube's
 * clock, else with its date.
 */
function untilNext(temp: string, at: Switch | undefined): string {
  const next = at ? named(at) : "";
  if (!at || !next) return t("label.presetAuto", { label: temp });
  const time = soon(next, at);
  return time ? t("house.tempUntilTime", { temp, time }) : t("house.tempUntil", { temp, until: fmtUntil(next) });
}

/** endsHolidays says whether Send then sends auto or manual, which ends a room's holiday: every choice but one with an end, which sends a holiday. */
function endsHolidays(house: Panel, mode: string): boolean {
  return mode === "auto" || durationOf(house, mode) !== "until";
}

/**
 * Holiday is a room, by its roomKey, whose holiday Send ends: end the latest
 * of its holidays, "" where one's is unknown, and at the read of its
 * programme, undefined before one.
 */
type Holiday = { key: string; name: string; end: string; at: Switch | undefined };

/** holidaysEnded are those of rooms with a holiday (holidayEnds) that does not count as over (come) by the read of the room's programme in at (D19-B). */
function holidaysEnded(rooms: PageRoom[], at: Record<string, Switch>): Holiday[] {
  return rooms.flatMap((r) => {
    const read = at[roomKey(r)] as Switch | undefined;
    const ends = holidayEnds(r).filter((end) => !end || !read || !come(end, read)).sort();
    if (!ends.length) return [];
    return [{ key: roomKey(r), name: r.name, end: ends.includes("") ? "" : ends[ends.length - 1], at: read }];
  });
}

/**
 * holidayLine says whose holidays Send ends, each end written by the rule of
 * the next 24 hours (soon), and in which of these rooms, the programme not
 * read, it could not be checked whether the holiday is still on; "" for
 * none. A room is named either way: its holiday is the rooms' read's.
 */
function holidayLine(ended: Holiday[]): string {
  const rooms = ended.map(({ name, end, at }) => {
    if (!end) return name;
    const time = at ? soon(end, at) : "";
    return time ? t("house.holidayRoomTime", { room: name, time }) : t("house.holidayRoomDate", { room: name, date: fmtUntil(end) });
  });
  if (!rooms.length) return "";
  const unread = ended.filter((h) => h.at?.failed).map((h) => h.name);
  const line = t("house.endsHoliday", { rooms: rooms.join(", ") });
  return unread.length ? line + " " + t("house.holidayUnchecked", { rooms: unread.join(", ") }) : line;
}

/**
 * readAnew reads the rooms of the view (a Cube's serial, or "apt:<uid>"), a
 * press's, again, whether it is shown or not, and gives the rooms read, none
 * where the view is not the user's any more (lostView). A Cube is read by
 * loadRooms, and so is the apartment chosen. An apartment left is read by its
 * own read (fetchApartmentRooms), drawn as they come while its rooms still
 * are. A view chosen again while it reads is read once more: its rooms may
 * have changed since the read was asked for.
 */
async function readAnew(view: string): Promise<PageRoom[]> {
  const n = session();
  const apartment = view.startsWith("apt:");
  if (apartment && view !== viewOf()) {
    if (lostView(view)) return []; // the apartment gone: the press is dropped
    const { rooms } = await fetchApartmentRooms(view.slice(4));
    if (!stillSession(n) || lostView(view)) return [];
    if (view === viewOf()) return readAnew(view);
    if (view === state.drawn) setCubeData(view, rooms, []);
    return rooms;
  }
  const chosen = view === viewOf();
  const read = await loadRooms(view);
  if (!stillSession(n) || lostView(view)) return [];
  if (apartment && view !== viewOf()) return readAnew(view); // left while it was read, which kept nothing: by its own read
  if (!read) return [];
  return !chosen && view === viewOf() ? readAnew(view) : roomsOfCube(view);
}

/** roomSet is which rooms rooms are, whatever their order. */
function roomSet(rooms: PageRoom[]): string {
  return rooms.map(roomKey).sort().join(" ");
}

/**
 * useCheckedSend is the panel's Send where it sends auto or manual: it reads
 * the programmes (reread) and the rooms of the press's Cube again
 * (readAnew), and sends only where they say what the panel showed at the
 * press (changed), of the same rooms, each result line by the fresh answers.
 * Else nothing is sent, and that is said: a programme or a holiday may have
 * changed elsewhere, and a tab that slept has read nothing since; so where
 * the rooms cannot be read, with why. The rooms judged are those drawn as
 * the answers are in, so that a holiday a newer load or a state event
 * brought meanwhile counts (D19-B).
 *
 * Another Cube or apartment chosen meanwhile does not drop the press: it goes
 * to that of the tile it was made on, while it is still the user's (lostView),
 * the Cube (AP HomePage v1.1, Block 1). Where the panel
 * has gone with the other Cube's rooms (dropHouse), the press's Cube is read
 * once more, as a change made while the reads were out may be missing from
 * them. What is not sent is
 * said in the panel while it holds the press, and on the message line, with
 * the Cube's name, where the panel has gone or the Cube is not the one
 * chosen.
 *
 * The press is dropped where the user changes what it was made for (chosen:
 * the panel open, the mode, the duration, the temperature where the mode
 * takes it (withTemp) and the ticks) while the reads are out, and by a
 * sign-out. For half a second after the choice until the next switch point
 * (label, "" where not chosen) or the rooms whose holiday Send ends
 * (holidays) change by themselves, a press does nothing, as in MORE's boxes
 * (Presets.tsx): it was aimed at what was there before. The first time the
 * choice names a time is what it meant before.
 */
function useCheckedSend(chosen: string, label: string, holidays: string, reread: () => Promise<Record<string, Switch>>,
  changed: (at: Record<string, Switch>, rooms: PageRoom[]) => boolean) {
  // the press whose reads are out: dropped by the user, or away, its panel gone with another Cube's rooms
  const asking = useRef<{ cube: string; dropped: boolean; away: boolean } | null>(null);
  // biome-ignore lint/correctness/useExhaustiveDependencies: chosen is what a press is made for.
  useLayoutEffect(() => () => {
    const press = asking.current;
    if (!press || press.away) return;
    if (state.drawn !== press.cube) press.away = true;
    else press.dropped = true;
  }, [chosen]);
  const quiet = useRef(0);
  const drawn = useRef({ chosen, label, holidays });
  useLayoutEffect(() => {
    const was = drawn.current;
    drawn.current = { chosen, label, holidays };
    if (was.chosen !== chosen) return;
    if ((was.label !== label && was.label !== t("room.presetUntilSwitch")) || was.holidays !== holidays) quiet.current = performance.now() + 500;
  });
  return async () => {
    if (performance.now() < quiet.current) return;
    const asked = askNow();
    const { cube } = asked;
    const press = { cube, dropped: false, away: false };
    asking.current = press;
    const n = session();
    const dropped = () => press.dropped || !stillSession(n);
    // asked of the state too: another Cube's rooms may be drawn before the panel is drawn anew
    const gone = () => press.away || state.drawn !== cube;
    const notSent = (result: { text: string; state?: boolean }, line: string) => {
      if (lostView(cube)) return; // nothing names an apartment the user has lost
      const left = gone();
      if (!left) houseOf(cube).result = { ok: false, ...result };
      if (left || !cubeShown(cube)) sayElsewhere(t("result.elsewhereCube", { cube: asked.name, text: line }), false);
    };
    houseOf(cube).result = null;
    let at: Record<string, Switch>;
    let read: PageRoom[];
    try {
      [at, read] = await Promise.all([reread(), readAnew(cube)]);
      if (!dropped() && gone()) read = await readAnew(cube);
    } catch (e) {
      const error = (e as Error).message;
      if (!dropped()) notSent({ text: error }, t("house.notSent", { error }));
      return;
    }
    if (dropped() || lostView(cube)) return;
    const rooms = (cubeLoaded(cube) ? roomsOfCube(cube) : read).filter((r) => roomThermostat(r) && ticked(r));
    if (roomSet(rooms) === roomSet(asked.rooms) && !changed(at, rooms)) return houseRequests({ ...asked, rooms }, at);
    notSent({ text: t("house.changed"), state: true }, t("house.changed"));
  };
}

/** lowHigh is the lowest and the highest of the values, those undefined passed over; null where none is left. */
function lowHigh(values: (number | undefined)[]): [number, number] | null {
  const known = values.filter((v): v is number => typeof v === "number");
  return known.length ? [Math.min(...known), Math.max(...known)] : null;
}

/**
 * RangeRow is a row of the House tile's lowest and highest: the icon and
 * the short label, a tip with the full term (shared/tip.tsx), then the
 * lowest, a dash and the highest, each as fmt shows it, greyed where
 * stale, as a tile greys a stale measured temperature; "–" alone where
 * no room has a value. A value is a text and does nothing on a tap
 * (D9-A): the rows name no room.
 */
function RangeRow({ cls, symbol, label, text, values, fmt, stale }: {
  cls: string;
  symbol: string;
  label: string;
  text: string;
  values: [number, number] | null;
  fmt: (v: number) => string;
  stale?: boolean;
}) {
  const val = "range-val" + (stale ? " stale" : "");
  return (
    <div class={"range-row " + cls}>
      <Tip cls="range-tag" label={label} labelCls="temp-label" text={text}><Icon symbol={symbol} cls="ti" /></Tip>
      <span class={val + " range-low"}>{values ? fmt(values[0]) : "–"}</span>
      <span class="range-dash">{values ? "–" : ""}</span>
      <span class={val + " range-high"}>{values ? fmt(values[1]) : ""}</span>
    </div>
  );
}

/**
 * Range is the House tile's lowest and highest under its modes (D9-A,
 * D10-A): of the measured temperature and of the setpoint, OFF where it
 * is, over the rooms' virtual wall thermostats (room.vwt), the rooms
 * without a value passed over. A stale measured temperature is left out
 * while any room has a fresh one, as the server leaves a stale thermostat
 * out within a room (internal/view/vwt.go); with only stale ones, they
 * are shown, greyed. It reads each room's virtual thermostat as the
 * signal it is (shared/data.ts), so that a state event of one draws these
 * rows again, in place, and not the panel.
 */
function Range({ cube }: { cube: string }) {
  useLook();
  const vwts = roomsOfCube(cube).map((r) => r.vwt);
  const measured = vwts.filter((v) => v?.state?.actual_temp !== undefined);
  const fresh = measured.filter((v) => !v?.stale);
  const stale = fresh.length === 0 && measured.length > 0;
  return (
    <div class="house-range">
      <RangeRow cls="range-is" symbol="icon-is" label={t("room.is")} text={t("room.measured")}
        values={lowHigh((stale ? measured : fresh).map((v) => v?.state?.actual_temp))} fmt={(v) => fmtTemp(v, "°")} stale={stale} />
      <RangeRow cls="range-set" symbol="icon-set" label={t("room.set")} text={t("room.setTemp")} values={lowHigh(vwts.map((v) => v?.state?.setpoint))}
        fmt={(v) => fmtSetpoint(v, "°")} />
    </div>
  );
}

/**
 * House is the House tile's modes, its lowest and highest, and its panel,
 * of the Cube shown, drawn into #house-slot; rooms.js shows and hides the
 * tile, as there is a room with a thermostat. What the panel holds, its
 * ticks and a Send under way are its Cube's (houseOf).
 */
export function House() {
  useLook();
  const cube = state.drawn || "";
  const house = houseOf(cube);
  const send = async (fn: () => Promise<unknown>) => {
    if (house.sending) return;
    house.sending = true;
    try {
      await fn();
    } finally {
      house.sending = false;
    }
  };
  const panel = useRef<HTMLFormElement>(null);
  const untilRef = useRef<HTMLInputElement>(null);
  // the rooms by the list, which it follows; their devices' states draw nothing here, but for the holidays while Send would end them
  const list = roomsOfCube(cube);
  const rooms = untracked(() => list.filter((r) => roomThermostat(r)));
  const any = rooms.some(ticked);
  const res = house.result;
  const mode = house.mode;
  const ticks = rooms.filter(ticked);
  // where Send sends auto or manual, the panel names the ticked rooms whose holiday that ends (D19-B)
  const ends = endsHolidays(house, mode);
  const onHoliday = house.open && ends ? ticks.filter((r) => holidayEnds(r).length) : [];
  // The programmes, for the next switch points and the Cube's clock: every
  // room's while the mode offers the next switch point, else of the rooms on
  // holiday alone, which the clock tells whether their holiday is over.
  const read = durationsOf(mode).includes("switch") ? rooms : onHoliday;
  const [seen, reread] = useNextSwitches(read, house.open && read.length > 0, onHoliday.flatMap(holidayEnds));
  const over = (at: Record<string, Switch>) => untilSwitches(ticks.flatMap((r) => at[roomKey(r)] || []));
  const label = over(seen);
  const switching = durationOf(house, mode) === "switch";
  const ended = holidaysEnded(onHoliday, seen);
  const keysOf = (list: Holiday[]) => list.map((h) => h.key).join(" ");
  const holidays = keysOf(ended);
  // changed says whether the panel would say another thing after the reads (at), of the rooms (now) just read
  const changed = (at: Record<string, Switch>, now: PageRoom[]) => (switching && over(at) !== label) || keysOf(holidaysEnded(now, at)) !== holidays;
  // the user's own choices alone: what the reads bring is judged (useCheckedSend)
  const chosen = [cube, house.open, mode, durationOf(house, mode), withTemp(mode) ? house.temp : "", JSON.stringify(house.ticks)].join(" ");
  const sendChecked = useCheckedSend(chosen, switching ? label : "", holidays, reread, changed);
  const durationLabel = (d: Duration) => (d === "switch" ? label : t("house." + d));
  const dated = mode !== "auto" && durationOf(house, mode) === "until";
  useLayoutEffect(() => {
    if (!focusNext || !house.open) return;
    const el = panel.current?.querySelector<HTMLElement>(focusNext === "temp" ? "#house-temp" : focusNext === "until" ? "#house-until" : 'input[name="house-mode"]:checked');
    focusNext = null;
    el?.focus();
  });
  useEffect(() => {
    // A click outside closes the panel once it has sent (and an open
    // menu, Dropdown of shared/menu.tsx).
    const outside = (ev: MouseEvent) => {
      const shown = houseOf(state.drawn || "");
      if (shown.open && shown.result && !(ev.target as Element).closest("#house")) closeHouse();
    };
    document.addEventListener("click", outside);
    return () => document.removeEventListener("click", outside);
  }, []);
  // the view whose rooms are shown, which Send writes to, another chosen or not: a Cube's name as the Cubes' list last gave it,
  // or the apartment's (viewName)
  const view = cube || viewOf() || "";
  const apartment = view.startsWith("apt:");
  const listed = apartment ? undefined : state.cubes.find((c) => c.serial === view);
  const name = apartment ? viewName(view) : listed ? listed.name || listed.serial : t("house.title");
  const whole = apartment || listed ? t("house.roomsOf", { cube: name }) : name;
  return (
    <>
      <header class="tile-head">
        <h3 class="house-title" title={whole} aria-label={whole}>
          {apartment ? <Icon symbol={APARTMENT_ICON} cls="ni cube-icon" /> : <CubeIcon />}
          <span class="house-name">{name}</span>
        </h3>
      </header>
      <div class="house-modes">
        <span class="muted">{t("house.mode")}</span>
        {MODES.map(([m, id, key]) => (
          <button key={m} type="button" id={id} class={m === "vacation" ? "house-holiday" : undefined} onClick={() => openHouse(m)}>
            {m === "vacation" && <Icon symbol="icon-suitcase" cls="ni" />}
            {t(key)}
          </button>
        ))}
      </div>
      <Range cube={cube} />
      <form ref={panel} id="house-panel" class={house.open ? "panel" : "panel hidden"} onSubmit={(ev) => {
        ev.preventDefault();
        if (dated && passed(house.until)) {
          // An end that has passed is sent to no room: the field says why, with the focus.
          house.untilRefused = true;
          untilRef.current?.focus();
          return;
        }
        void send(ends ? sendChecked : () => houseRequests(askNow(), seen));
      }}>
        <div class="panel-row">
          <span class="muted">{t("house.mode")}</span>
          <Segments name="house-mode" options={MODES.map(([m, , key]) => [m, t(key)])} value={mode} set={(m) => choose(cube, m)} />
          <Stepper id="house-temp" hidden={!withTemp(mode)} disabled={!withTemp(mode)} value={house.temp} set={(v) => {
            house.temp = v;
            house.tempTyped = true;
          }} min={MIN_TEMP} max={MAX_TEMP} step={STEP}>
            <span class="muted">{Number(house.temp) === TEMP_OFF ? t("house.unitOff", { off: t("temp.off") }) : "°C"}</span>
          </Stepper>
        </div>
        <div class={"panel-row" + hid(mode === "auto")}>
          <span class="muted">{t("house.duration")}</span>
          <Segments name="house-duration" options={durationsOf(mode).map((d) => [d, durationLabel(d)])} value={durationOf(house, mode)} set={(d) => {
            house.duration = d as Duration;
          }} />
          <DateTime id="house-until" inputRef={untilRef} cls={"house-until" + hid(!dated)} step={1800} required={dated} disabled={!dated}
            limit={{ text: t("house.untilPast"), over: dated && house.untilRefused }} value={house.until} set={(v) => {
              house.until = v;
              house.untilTyped = true;
              house.untilRefused = false;
            }} />
        </div>
        <div class="panel-row rooms-row">
          <span class="muted">{t("house.rooms")}</span>
          <Choices look="check" id="house-rooms" label={t("house.rooms")} all={{ all: t("house.allRooms") }}
            options={rooms.map((r) => [roomDom(r), r.name])} chosen={rooms.filter(ticked).map(roomDom)}
            set={(chosen) => {
              house.ticks = { ...house.ticks, ...Object.fromEntries(rooms.map((r) => [roomKey(r), chosen.includes(roomDom(r))])) };
            }} />
        </div>
        <StateLine text={holidayLine(ended)} cls="small warn-text house-holidays" role="status" kept />
        <FormFooter cancel={closeHouse} submit={t("action.send")} busy={house.sending} off={!any} />
        <ResultLine res={res} cls="tile-result" />
      </form>
    </>
  );
}
