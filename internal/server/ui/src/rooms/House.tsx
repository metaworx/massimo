// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/House.tsx
 *
 * What a card does with its whole Cube (AP HomePage v1.1, Block 6): the
 * summary of an open card, the house's lowest and highest measured and set
 * temperature, from the rooms' virtual wall thermostats, a stale measured
 * one left out while any is fresh, without a room's name (D9-A, D10-A),
 * and how many rooms are heating; and the one panel the card's head opens
 * with its choice of ECO, AUTO, COMFORT, MANU or Holiday, a floating box,
 * for the whole Cube or the rooms ticked (AP
 * RoomsPage v1.0, Block 7, D7-A), which sets what the panel offers and its
 * defaults: a temperature for MANU, the first room's setpoint, and for
 * Holiday, OFF; permanently or until a date and time for all but AUTO,
 * Holiday until a date alone, a week ahead at 06:00 (D6-A), the date shown
 * only with until (D8-A), a field hidden no part of the form; for ECO and
 * COMFORT also until the next switch point of each room's week programme,
 * then Auto, named with the ticked rooms' time or times, a time within the
 * next 24 hours alone, else with its date, and not from a minute before it
 * by the Cube's clock (AP SetpointModes v1.1, Block 6); and a room with a
 * thermostat each. Where Send sends auto or manual, the panel names the
 * ticked rooms whose holiday that ends (D19-B). Send refuses an end that
 * has passed, and of every choice reads the rooms again first, and the
 * programmes it goes by, sending nothing where the panel would then say
 * another thing (useCheckedSend); else it sets one room after another and
 * says how each went, to the Cube of its card, whichever Cube is chosen.
 * Built once and updated in place, so that the rooms ticked, the focus and
 * what is typed stay when the rooms load again.
 */

import { useLayoutEffect, useMemo, useRef } from "preact/hooks";
import { ResultLine, StateLine } from "../shared/badge";
import { Choices } from "../shared/choices";
import { Float } from "../shared/float";
import { DateTime, FormFooter, Stepper } from "../shared/field";
import { hid } from "../shared/cls";
import { Icon } from "../shared/icon";
import { isShown } from "../shared/pages";
import { session, stillSession } from "../shared/session";
import { fmtSetpoint, TEMP_OFF } from "../shared/setpoint";
import { Tip } from "../shared/tip";
import { untracked } from "@preact/signals";
import { useLook } from "../shared/look";
import { Flame, heatOf } from "./heat";
import { cardOpen } from "./cards";
import { roomConnected, roomDom, roomKey, roomRoute, roomView } from "./route";
import { forgetHouses, houseOf, type House as Panel } from "./store";
import { apiUntil } from "../model/room";
import { come, named, soon, type Switch, untilSwitches, useNextSwitches } from "./Presets";

/** The modes of a whole Cube, by their value, with their button's class and their text; Holiday the fifth (D7-A). */
export const MODES: [string, string, string][] = [["eco", "house-eco", "mode.eco"], ["auto", "house-auto", "mode.auto"], ["comfort", "house-comfort", "mode.comfort"],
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

/** What openHouse asks to have the focus once the panel is drawn: of which Cube's, the temperature, the end, or the mode chosen. */
let focusNext: { cube: string; what: "temp" | "until" | "mode" } | null = null;

/** What each Cube's panel was opened from: the control pressed, and the place of the card's head that stays, which the panel hangs from. */
const anchors = new Map<string, { from: HTMLElement; place: HTMLElement }>();

/** The press of each view's Send whose reads are out, until the user changes what it was made for (useCheckedSend). */
const presses = new Map<string, { dropped: boolean }>();

/** The panels whose Send is under way, of every view, the views left among them (houseOpen). */
const sends = new Set<Panel>();

/**
 * placeOf is the place the view's panel hangs from, as it is now: a card
 * drawn anew since the panel was opened, as an apartment's after the view
 * was left, gives its head's.
 */
function placeOf(view: string): HTMLElement | null {
  const anchor = anchors.get(view);
  if (!anchor) return null;
  if (!anchor.place.isConnected) {
    const head = document.querySelector<HTMLElement>('.cube-card[data-view="' + view + '"] .head-end');
    if (head) anchors.set(view, { from: anchor.from, place: head }); // the control pressed is gone: focusBack passes it over
  }
  return anchors.get(view)?.place || null;
}

/** focusBack is the control of a Cube's card that takes the focus as its panel closes: the one pressed where it is seen, else the one seen in its place, else the card's name. */
function focusBack(cube: string): HTMLElement | null {
  const anchor = anchors.get(cube);
  if (!anchor) return null;
  const { from, place } = anchor;
  const seen = (e: HTMLElement | null | undefined): e is HTMLElement => !!e && e.getClientRects().length > 0;
  const mode = MODES.find(([m]) => m === houseOf(cube).mode);
  const button = mode ? place.querySelector<HTMLElement>(".mode-btn." + mode[1].replace("house-", "mode-")) : null;
  return [from, place.querySelector<HTMLElement>(".mode-menu > summary"), button, place.closest(".cube-card")?.querySelector<HTMLElement>(".card-fold")].find(seen) || null;
}

/** forget drops what was chosen in a panel that closes without sending it: the next opening starts anew. */
function forget(house: Panel): void {
  house.changed = false;
  house.duration = "permanent";
  house.tempTyped = false;
  house.untilTyped = false;
  house.untilRefused = false;
  house.ticks = {};
}

/**
 * openHouse opens the panel of a Cube, under the control from, with mode
 * chosen and its defaults (choose): the temperature the choice's each time,
 * the result of the last Send gone; the focus on the temperature for MANU,
 * on the end for Holiday, as the tile's holiday form has it, else on the
 * mode. Nothing is sent. A panel that is open and was changed takes the
 * mode alone, what was typed staying.
 */
export function openHouse(cube: string, mode: string, from: HTMLElement): void {
  const house = houseOf(cube);
  // what a panel held that was closed is gone, also while its Send is still under way (closeHouse)
  if (!house.open) forget(house);
  const kept = house.changed;
  if (!kept) house.tempTyped = false;
  choose(cube, mode);
  if (!kept) house.result = null;
  anchors.set(cube, { from, place: from.closest<HTMLElement>(".head-end") || from });
  house.open = true;
  focusNext = { cube, what: mode === "manual" ? "temp" : mode === "vacation" ? "until" : "mode" };
}

/**
 * panelShown says whether the Cube's open panel is drawn: under "one" (page.cubes_loaded) only on its open card, once the
 * Cube is read again; what it holds stays meanwhile.
 */
function panelShown(cube: string): boolean {
  if (!shownViews().includes(cube)) return false;
  // an apartment chosen again has no button to hang from until its rooms are read anew
  if (cube.startsWith("apt:") && !cubeLoaded(cube)) return false;
  return state.cubesLoaded !== "one" || (cardOpen(cube) && !state.data[cube]?.old);
}

/** closeHouse closes the panel of the Cube, or every Cube's; what it holds is forgotten, unless a Send of it is under way. */
export function closeHouse(cube?: string, shownOnly?: boolean): void {
  for (const s of cube ? [cube] : shownViews().filter((c) => !shownOnly || panelShown(c))) {
    const house = houseOf(s);
    house.open = false;
    if (!house.sending) forget(house);
  }
}

/**
 * houseOpen says whether a panel is open that something hangs on: one that
 * is seen, or one out of sight that was changed or is being sent.
 */
export function houseOpen(): boolean {
  // a Send under way counts whatever view it was made in
  return [...sends].some((house) => house.open) || shownViews().some((view) => {
    const house = houseOf(view);
    return house.open && (house.changed || (isShown("tiles") && panelShown(view)));
  });
}

/** closeHouseUnsent closes the panels of the views, but one whose Send is under way, as their cards leave the page. */
export function closeHouseUnsent(views: string[]): void {
  for (const view of views) if (!houseOf(view).sending) closeHouse(view);
}

/** dropHouse closes a view's panel and forgets all of it, as the view is no longer the user's. */
export function dropHouse(view: string): void {
  const house = houseOf(view);
  house.open = false;
  forget(house);
  house.result = null;
  anchors.delete(view);
  // a press whose reads are out writes nothing, also where the view is the user's again when they answer
  const press = presses.get(view);
  if (press) press.dropped = true;
  presses.delete(view);
  if (focusNext?.cube === view) focusNext = null;
}

/** dropHouses closes and forgets every view's panel, shown or not: nothing of the user who left is the next one's. */
export function dropHouses(): void {
  forgetHouses();
  anchors.clear();
  presses.clear();
  sends.clear();
  focusNext = null;
}

/** ticked says whether a room is ticked: every room is, until it is unticked. */
function ticked(room: PageRoom): boolean {
  return houseOf(roomView(room)).ticks[roomKey(room)] !== false;
}

/**
 * Asked is what a press of Send asks for, taken as it is pressed: the view
 * of the card (a Cube's serial, or "apt:<uid>") and its name, the rooms
 * ticked that have a thermostat, the mode, the duration, the end (until, ""
 * where none is sent) and the temperature.
 */
type Asked = { cube: string; name: string; rooms: PageRoom[]; mode: string; duration: Duration; until: string; temp: number };

/** askNow is what the panel asks for as it stands. */
function askNow(cube: string): Asked {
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

/** choicesOf is what the user chose in a panel, to tell a change made while it is sent. */
function choicesOf(house: Panel): string {
  return JSON.stringify([house.mode, house.duration, house.temp, house.until, house.ticks]);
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
  const sent = choicesOf(house);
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
  // all of it sent: a click outside closes the panel again; what was chosen while it was sent was not
  if (!failures.length && choicesOf(house) === sent) house.changed = false;
  // the panel shows a run only while it is open: else the failures, or all of it, go to the message line
  if (!house.open || !panelShown(cube)) {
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
 * own read (fetchApartmentRooms), which keeps nothing: an apartment's rooms
 * are held only while it is chosen. A view looked at again while it reads is read
 * once more: its rooms may have changed since the read was asked for.
 */
async function readAnew(view: string): Promise<PageRoom[]> {
  const n = session();
  const apartment = view.startsWith("apt:");
  if (apartment && view !== viewOf()) {
    if (lostView(view)) return []; // the apartment gone: the press is dropped
    const { rooms } = await fetchApartmentRooms(view.slice(4));
    if (!stillSession(n) || lostView(view)) return [];
    if (view === viewOf()) return readAnew(view);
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
 * useCheckedSend is the panel's Send, of every choice: it reads the
 * programmes it goes by (reread) and the rooms of the press's Cube again
 * (readAnew), and sends only where they say what the panel showed at the
 * press (changed), of the same rooms, each result line by the fresh answers.
 * Else nothing is sent, and that is said: a room, a programme or a holiday
 * may have changed elsewhere, and a tab that slept has read nothing since;
 * so where the rooms cannot be read, with why. An end that has passed while
 * the reads were out is refused as at the press (refused). The rooms judged
 * are those drawn as the answers are in, so that a holiday a newer load or a
 * state event brought meanwhile counts (D19-B).
 *
 * Another Cube or apartment chosen meanwhile does not drop the press: it goes
 * to the card it was made on (AP HomePage v1.1, Blocks 1 and 6), while that
 * is still the user's (lostView). What is not sent is said in the panel while
 * it is open and shown, else on the message line with the card's name.
 *
 * The press is dropped where the user changes what it was made for (chosen:
 * the panel open, the mode, the duration, the temperature where the mode
 * takes it (withTemp), the end where the choice has one, and the ticks) while
 * the reads are out, and by a sign-out. For half a second after the choice until the next switch point
 * (label, "" where not chosen) or the rooms whose holiday Send ends
 * (holidays) change by themselves, a press does nothing, as in MORE's boxes
 * (Presets.tsx): it was aimed at what was there before. The first time the
 * choice names a time is what it meant before.
 */
function useCheckedSend(cube: string, chosen: string, label: string, holidays: string, reread: () => Promise<Record<string, Switch>>,
  changed: (at: Record<string, Switch>, rooms: PageRoom[]) => boolean, refused: () => boolean) {
  // a change of what the press was made for drops it; a card that leaves the page does not (presses outlive it)
  const madeFor = useRef(chosen);
  // biome-ignore lint/correctness/useExhaustiveDependencies: chosen is what a press is made for.
  useLayoutEffect(() => {
    if (madeFor.current === chosen) return;
    madeFor.current = chosen;
    const press = presses.get(cube);
    if (press) press.dropped = true;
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
    const asked = askNow(cube);
    const press = { dropped: false };
    presses.set(cube, press);
    const n = session();
    const dropped = () => press.dropped || !stillSession(n);
    const notSent = (result: { text: string; state?: boolean }, line: string) => {
      if (lostView(cube)) return; // nothing names an apartment the user has lost
      const house = houseOf(cube);
      house.result = { ok: false, ...result };
      if (!house.open || !panelShown(cube)) sayElsewhere(t("result.elsewhereCube", { cube: asked.name, text: line }), false);
    };
    houseOf(cube).result = null;
    let at: Record<string, Switch>;
    let read: PageRoom[];
    try {
      [at, read] = await Promise.all([reread(), readAnew(cube)]);
    } catch (e) {
      const error = (e as Error).message;
      if (!dropped()) notSent({ text: error }, t("house.notSent", { error }));
      return;
    }
    if (dropped() || lostView(cube)) return;
    if (refused()) {
      const house = houseOf(cube);
      if (!house.open || !panelShown(cube)) sayElsewhere(t("result.elsewhereCube", { cube: asked.name, text: t("house.notSent", { error: t("house.untilPast") }) }), false);
      return;
    }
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
 * RangeRow is a row of the summary's lowest and highest: the icon and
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
 * Range is the lowest and highest of an open card's summary (D9-A,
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
  // every room with an RT counts, one whose heating is not known among them
  const radiators = roomsOfCube(cube).filter((r) => r.devices.some((d) => d.type.startsWith("radiator_thermostat")));
  const heats = radiators.map((r) => heatOf(r, roomConnected(r) === true)).filter((h) => h !== "unknown");
  const heating = heats.filter((h) => h === "on").length;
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
      <div class="range-row range-heat">
        <Flame heat={heats.length ? (heating ? "on" : "off") : "unknown"} />
        <span>{heats.length ? tn("card.heatingRooms", radiators.length, { heating }) : t("card.heatUnknown")}</span>
      </div>
    </div>
  );
}

/**
 * HouseSummary is an open card's summary of its Cube; nothing where no room
 * has a thermostat. The commands for the whole Cube are in the card's head
 * (Card.tsx, Mode), each opening the Cube's panel (HousePanel).
 */
export function HouseSummary({ cube }: { cube: string }) {
  useLook();
  // the rooms by the list, which it follows, so that the summary comes with the Cube's first read
  const list = roomsOfCube(cube);
  if (!untracked(() => list.some((r) => roomThermostat(r)))) return null;
  return (
    <div class="tile house">
      <Range cube={cube} />
    </div>
  );
}

/**
 * HousePanel is the panel of a Cube's card, a floating box under the control
 * that opened it. What it holds, its ticks and a Send under way are its
 * Cube's (houseOf).
 */
export function HousePanel({ cube }: { cube: string }) {
  useLook();
  const house = houseOf(cube);
  const send = async (fn: () => Promise<unknown>) => {
    if (house.sending) return;
    house.sending = true;
    sends.add(house);
    try {
      await fn();
    } finally {
      house.sending = false;
      sends.delete(house);
      // closed while it was sent, by Cancel or a sign-out: forgotten now (closeHouse)
      if (!house.open) forget(house);
    }
  };
  const anchor = useMemo(() => ({ get current() {
    return placeOf(cube);
  } }), [cube]);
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
  const [seen, reread] = useNextSwitches(read, house.open && panelShown(cube) && read.length > 0, onHoliday.flatMap(holidayEnds));
  const over = (at: Record<string, Switch>) => untilSwitches(ticks.flatMap((r) => at[roomKey(r)] || []));
  const label = over(seen);
  const switching = durationOf(house, mode) === "switch";
  const ended = holidaysEnded(onHoliday, seen);
  const keysOf = (list: Holiday[]) => list.map((h) => h.key).join(" ");
  const holidays = keysOf(ended);
  // changed says whether the panel would say another thing after the reads (at), of the rooms (now) just read
  // (a choice with an end names no holiday)
  const changed = (at: Record<string, Switch>, now: PageRoom[]) => (switching && over(at) !== label) || (ends && keysOf(holidaysEnded(now, at)) !== holidays);
  const dated = mode !== "auto" && durationOf(house, mode) === "until";
  // the user's own choices alone: what the reads bring is judged (useCheckedSend)
  const chosen = [house.open, mode, durationOf(house, mode), withTemp(mode) ? house.temp : "", dated ? house.until : "", JSON.stringify(house.ticks)].join(" ");
  // An end that has passed is sent to no room: the field says why, with the focus.
  const refused = () => {
    if (!dated || !passed(house.until)) return false;
    house.untilRefused = true;
    untilRef.current?.focus();
    return true;
  };
  const sendChecked = useCheckedSend(cube, chosen, switching ? label : "", holidays, reread, changed, refused);
  const durationLabel = (d: Duration) => (d === "switch" ? label : t("house." + d));
  const dom = cube.replace(":", "-"); // an apartment's view has a colon, which an id's selector does not take
  const temp = "house-temp-" + dom;
  const until = "house-until-" + dom;
  useLayoutEffect(() => {
    if (!focusNext || focusNext.cube !== cube || !house.open) return;
    const { what } = focusNext;
    const el = panel.current?.querySelector<HTMLElement>(what === "temp" ? "#" + temp : what === "until" ? "#" + until : 'input[name="house-mode-' + dom + '"]:checked');
    focusNext = null;
    el?.focus();
  });
  const cancel = () => {
    const back = focusBack(cube);
    closeHouse(cube);
    back?.focus();
  };
  const name = t("house.roomsOf", { cube: viewName(cube) });
  return (
    <Float button={anchor} open={house.open && panelShown(cube)} onClose={() => closeHouse(cube)} held={house.sending} stays={house.changed} back={() => focusBack(cube)} keep cls="house-panel" label={name}>
      <form ref={panel} onSubmit={(ev) => {
        ev.preventDefault();
        if (refused()) return;
        void send(sendChecked);
      }}>
        <p class="house-panel-title">{name}</p>
        <div class="panel-row">
          <span class="muted">{t("house.mode")}</span>
          <Segments name={"house-mode-" + dom} options={MODES.map(([m, , key]) => [m, t(key)])} value={mode} set={(m) => {
            choose(cube, m);
            house.changed = true;
          }} />
          <Stepper id={temp} hidden={!withTemp(mode)} disabled={!withTemp(mode)} value={house.temp} set={(v) => {
            house.temp = v;
            house.tempTyped = true;
            house.changed = true;
          }} min={MIN_TEMP} max={MAX_TEMP} step={STEP}>
            <span class="muted">{Number(house.temp) === TEMP_OFF ? t("house.unitOff", { off: t("temp.off") }) : "°C"}</span>
          </Stepper>
        </div>
        <div class={"panel-row" + hid(mode === "auto")}>
          <span class="muted">{t("house.duration")}</span>
          <Segments name={"house-duration-" + dom} options={durationsOf(mode).map((d) => [d, durationLabel(d)])} value={durationOf(house, mode)} set={(d) => {
            house.duration = d as Duration;
            house.changed = true;
          }} />
          <DateTime id={until} inputRef={untilRef} cls={"house-until" + hid(!dated)} step={1800} required={dated} disabled={!dated}
            limit={{ text: t("house.untilPast"), over: dated && house.untilRefused }} value={house.until} set={(v) => {
              house.until = v;
              house.untilTyped = true;
              house.untilRefused = false;
              house.changed = true;
            }} />
        </div>
        <div class="panel-row rooms-row">
          <span class="muted">{t("house.rooms")}</span>
          <Choices look="check" id={"house-rooms-" + dom} label={t("house.rooms")} all={{ all: t("house.allRooms") }}
            options={rooms.map((r) => [roomDom(r), r.name])} chosen={rooms.filter(ticked).map(roomDom)}
            set={(chosen) => {
              house.ticks = { ...house.ticks, ...Object.fromEntries(rooms.map((r) => [roomKey(r), chosen.includes(roomDom(r))])) };
              house.changed = true;
            }} />
        </div>
        <StateLine text={holidayLine(ended)} cls="small warn-text house-holidays" role="status" kept />
        <FormFooter cancel={cancel} submit={t("action.send")} busy={house.sending} off={!any} />
        <ResultLine res={res} cls="tile-result" />
      </form>
    </Float>
  );
}
