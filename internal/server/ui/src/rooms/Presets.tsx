// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/Presets.tsx
 *
 * Eco and Comfort in a tile's More menu (AP SetpointModes v1.1, Block 5):
 * each an entry with its temperature that opens a box under it
 * (shared/float.tsx), which says how long the temperature is to stay:
 * Permanently (Manu), and one entry Until {time or date} (then Auto). In a
 * holiday that is the holiday's end, with the suitcase, which keeps the
 * holiday; outside one the next switch point of the room's week programme
 * (useNextSwitch), with the clock. A choice closes the menu and sends it
 * (tiles.js sendPreset). An end within the next 24 hours is written as its
 * time of day alone, else with its date (soon), in the House panel too. From
 * a minute before an end by the Cube's clock it has come (come): the holiday
 * counts as over, and the switch point's entry names no time. Until the
 * switch point reads the programme again first, and where the entry would
 * name another time, it follows and nothing is sent. For half a second after the box's entry is
 * another or comes to mean another time, a press in it does nothing, and an
 * entry that goes leaves the focus on Eco or Comfort, so that a second press
 * sends nothing that was not read. The arrow keys move in the box, round at
 * its ends; Escape closes it alone, the focus back on its entry, and a tap
 * outside it or the focus moving out of it closes it too. The House panel's
 * Until {time} takes the next switch points from here too (House.tsx,
 * Block 6).
 */

import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { ProgramWithTag } from "../api";
import { Float } from "../shared/float";
import { Icon } from "../shared/icon";
import { MenuItem } from "../shared/menu";
import { session, stillSession } from "../shared/session";
import { fmtSetpoint } from "../shared/setpoint";

export type PresetName = "eco" | "comfort";

/**
 * Switch is what a read of the room's programme says of its next switch
 * point: next (next_switch) and now, the Cube's clock at the answer
 * (cube_now), both of that clock and "" where unknown, and read, the
 * browser's Date.now() as the answer came, 0 before one; failed where the
 * read failed.
 */
export type Switch = { next: string; now: string; read: number; failed?: boolean };

const UNREAD: Switch = { next: "", now: "", read: 0 };

/** RoomOf is what names a room a programme is read of: its Cube and its number. */
export type RoomOf = Pick<PageRoom, "cubeSerial" | "id">;

/** NONE is what useNextSwitches knows while closed or before its first answers. */
const NONE: { of: string; at: Record<string, Switch> } = { of: "", at: {} };

/** cubeMs is a time of the Cube's clock in milliseconds, for differences: read as UTC, whatever the browser's time zone. */
const cubeMs = (time: string) => Date.parse(time.replace(" ", "T") + "Z");

/**
 * come says whether time, of the Cube's clock, has come as the box counts
 * it: from a minute before it by that clock as s read it, moved on since.
 * That clock runs up to a minute behind the Cube's own, which may have
 * passed it already. False where the clock is unknown.
 */
export function come(time: string, s: Switch): boolean {
  return !!s.now && cubeMs(time) - cubeMs(s.now) - (Date.now() - s.read) <= 60_000;
}

/**
 * useNextSwitches is, of each of the rooms by its roomKey, when its week
 * programme next changes its temperature (GET …/rooms/{id}/program, of the
 * room's own Cube, the tile's, whichever is chosen), while open: read as it
 * opens, or as the rooms change, then every minute, and sooner where what is
 * said of one changes before: as its switch point or one of ends, the
 * holidays' ends ("" passed over), comes, and a second after its switch
 * point. A room has none before the first answers; next and now "" where the
 * server does not know them and where its read fails. Where the rooms asked
 * for are others, all read before, those answers stand until the new ones.
 * The second value reads them now and gives what they say.
 */
export function useNextSwitches(rooms: RoomOf[], open: boolean, ends: string[] = []): [Record<string, Switch>, () => Promise<Record<string, Switch>>] {
  const until = ends.filter(Boolean).join("|"); // the ends, for the timer below
  const keys = rooms.map(roomKey);
  const of = open ? keys.join(",") : "";
  const [seen, setSeen] = useState(NONE);
  const current = useRef(of);
  current.current = of;
  // biome-ignore lint/correctness/useExhaustiveDependencies: of stands for the rooms and their Cubes.
  const read = useCallback(() => {
    const n = session();
    const reads = rooms.map((r) =>
      api<ProgramWithTag>("GET", roomPath(r.cubeSerial, r.id) + "/program").then(
        (p): Switch => ({ next: p.next_switch || "", now: p.cube_now || "", read: Date.now() }),
        (): Switch => ({ ...UNREAD, read: Date.now(), failed: true }),
      ),
    );
    return Promise.all(reads).then((all) => {
      const at: Record<string, Switch> = Object.fromEntries(keys.map((key, i) => [key, all[i]]));
      if (of && current.current === of && stillSession(n)) setSeen({ of, at });
      return at;
    });
  }, [of]);
  useLayoutEffect(() => {
    if (of) read();
    else setSeen(NONE);
  }, [of, read]);
  useEffect(() => {
    if (!of || seen.of !== of) return;
    const due = [60_000];
    for (const s of Object.values(seen.at)) {
      if (!s.now) continue;
      const left = (time: string) => cubeMs(time) - cubeMs(s.now) - (Date.now() - s.read);
      // as it comes (come)
      if (s.next) due.push(left(s.next) > 60_000 ? left(s.next) - 60_000 : left(s.next) + 1000);
      if (until) due.push(...until.split("|").map((end) => left(end) - 60_000));
    }
    const timer = setTimeout(read, Math.min(...due.filter((ms) => ms > 0)));
    return () => clearTimeout(timer);
  }, [of, seen, read, until]);
  const stands = !!of && keys.every((key) => key in seen.at); // a key names its Cube: no other Cube's answer stands
  return [stands ? seen.at : NONE.at, read];
}

/** useNextSwitch is useNextSwitches of one room: UNREAD before the first answer. */
export function useNextSwitch(cube: string, roomId: number, open: boolean, end: string): [Switch, () => Promise<Switch>] {
  const room = { cubeSerial: cube, id: roomId };
  const key = roomKey(room);
  const [seen, read] = useNextSwitches([room], open, [end]);
  return [seen[key] || UNREAD, () => read().then((at) => at[key])];
}

/** named is the switch point an entry or a result line can name: "" where it is unknown, and once it has come (come), until a read gives the following one. */
export function named(s: Switch): string {
  return s.next && come(s.next, s) ? "" : s.next;
}

/**
 * soon is the time of day of until, a time of the Cube's clock, where it
 * lies within the next 24 hours by that clock as s read it, moved on since;
 * "" where it lies further on, and where that clock is unknown.
 */
export function soon(until: string, s: Switch): string {
  if (!s.now || cubeMs(until) - cubeMs(s.now) - (Date.now() - s.read) > 86_400_000) return "";
  return until.slice(11);
}

/** untilText is the text of an entry that keeps the temperature until until: its time alone within the next 24 hours (soon), else with its date. */
function untilText(until: string, s: Switch): string {
  const time = soon(until, s);
  return time ? t("room.presetUntilTime", { time }) : t("room.presetUntilDate", { date: fmtUntil(until) });
}

/**
 * untilSwitches is the text of the House panel's choice until the next
 * switch point, over what its rooms' reads say: untilText where they name
 * one time, else from the first to the last, each end written by the rule
 * of the next 24 hours (soon), the words by the first; without a time where
 * no room's is known, and where one that is known has come (named) or a
 * room's read failed, as the others' times alone would not say when that
 * room's ends. A programme that never changes has no switch point, and its
 * room is passed over.
 */
export function untilSwitches(seen: Switch[]): string {
  const known = seen.filter((s) => s.next).sort((a, b) => a.next.localeCompare(b.next));
  if (!known.length || !known.every(named) || seen.some((s) => s.failed)) return t("room.presetUntilSwitch");
  const first = known[0];
  const last = known[known.length - 1];
  if (first.next === last.next) return untilText(first.next, first);
  const time = (soon(first.next, first) || fmtUntil(first.next)) + "–" + (soon(last.next, last) || fmtUntil(last.next));
  return soon(first.next, first) ? t("room.presetUntilTime", { time }) : t("room.presetUntilDate", { date: time });
}

/** holidayStill is the toast's text after a write that kept the holiday to until, the time written as the entries write it. */
function holidayStill(until: string, s: Switch): string {
  const time = soon(until, s);
  return time ? t("room.holidayStillTime", { time }) : t("room.holidayStill", { until: fmtUntil(until) });
}

/** arrows moves between the box's entries with ArrowDown and ArrowUp, round at the ends, and keeps the keys from More's own arrows. */
function arrows(ev: KeyboardEvent) {
  if (ev.key !== "ArrowDown" && ev.key !== "ArrowUp") return;
  ev.preventDefault();
  ev.stopPropagation();
  const items = [...(ev.currentTarget as HTMLElement).querySelectorAll<HTMLButtonElement>("button:not(:disabled)")];
  const i = items.indexOf(document.activeElement as HTMLButtonElement);
  const by = ev.key === "ArrowDown" ? 1 : -1;
  items[(i + by + items.length) % items.length]?.focus();
}

/**
 * Preset is More's entry of the room's eco or comfort temperature (which,
 * temp as read, undefined before) with its box, open while open says: seen
 * and reread are the next switch point's (useNextSwitch), holiday the
 * holiday's end, "" outside one (holidayEnd) and once it has come (come), off
 * keeps its buttons off while a write of the tile runs, tile is the tile,
 * whose menus a choice closes.
 */
export function Preset({ room, which, temp, seen, reread, holiday, off, open, toggle, close, tile }: {
  room: PageRoom;
  which: PresetName;
  temp: number | undefined;
  seen: Switch;
  reread: () => Promise<Switch>;
  holiday: string;
  off: boolean;
  open: boolean;
  toggle: () => void;
  close: () => void;
  tile: () => HTMLElement | null;
}) {
  const button = useRef<HTMLButtonElement>(null);
  const id = "preset-" + room.id + "-" + which;
  const name = t("room." + which);
  const latest = useRef({ off, holiday });
  latest.current = { off, holiday };
  // The press of the entry until the switch point whose read is out;
  // dropped where the box closes meanwhile, and where the tile goes.
  const asking = useRef<object | null>(null);
  useLayoutEffect(() => {
    if (!open) return;
    return () => {
      asking.current = null;
    };
  }, [open]);
  const choose = (mode: "manual" | "auto" | "vacation", until?: string) => {
    asking.current = null;
    close();
    closeMenu(tile());
    sendPreset(room, which, mode, until, until ? () => holidayStill(until, seen) : undefined);
    tile()?.querySelector<HTMLElement>(".more-sum")?.focus(); // the menu closed: the focus back on More
  };
  const shown = named(seen); // the time the switch point's entry says
  // chooseAuto sends the temperature until the switch point only where the
  // entry still says the time it did, which may have come since, and no
  // holiday's entry has taken its place.
  const chooseAuto = () => {
    if (!shown) return choose("auto"); // the entry names no time
    if (asking.current) return;
    const mine = {};
    asking.current = mine;
    const n = session();
    reread().then((s) => {
      if (asking.current !== mine) return;
      asking.current = null;
      if (named(s) === shown && !latest.current.holiday && !latest.current.off && stillSession(n)) choose("auto");
    });
  };
  // For half a second after the box's entry is another or comes to mean
  // another time, a press in it does nothing: it was aimed at what was there
  // before. The first time the switch point's entry names is what it meant
  // before.
  const until = holiday ? "" : shown; // the time the switch point's entry says, where it is there
  const quiet = useRef(0);
  const drawn = useRef({ open, until, holiday });
  useLayoutEffect(() => {
    const was = drawn.current;
    drawn.current = { open, until, holiday };
    if (open && was.open && (was.holiday !== holiday || (was.until !== until && !(was.until === "" && until)))) quiet.current = performance.now() + 500;
  });
  const press = (act: () => void) => () => {
    if (performance.now() >= quiet.current) act();
  };
  // A read can take an entry away under the focus, which goes back to Eco or
  // Comfort then, not onto another entry.
  const focused = !!document.getElementById(id)?.contains(document.activeElement);
  useLayoutEffect(() => {
    const box = document.getElementById(id);
    if (open && focused && box && !box.contains(document.activeElement)) button.current?.focus();
  });
  return (
    <>
      <MenuItem cls={"menu-" + which} buttonRef={button} box={{ id, open }} label={name} subCls="more-temp" sub={temp === undefined ? "" : fmtSetpoint(temp)}
        after={<Icon symbol="icon-chevron-down" cls="ni preset-caret" />} disabled={off} keepOpen onClick={toggle} />
      <div onKeyDown={arrows}>
        <Float button={button} id={id} cls="preset-box" align="left" open={open} onClose={close} focus="button:not(:disabled)" leave label={name}>
          <MenuItem cls="preset-manual" blank label={t("room.presetPermanent")} disabled={off} keepOpen onClick={press(() => choose("manual"))} />
          {/* keyed: an entry that takes the other's place is another button, so the focus does not stay on it */}
          {!holiday && (
            <MenuItem key="switch" cls="preset-auto" icon={<Icon symbol="icon-clock" cls="ni" />} label={shown ? untilText(shown, seen) : t("room.presetUntilSwitch")}
              disabled={off} keepOpen onClick={press(chooseAuto)} />
          )}
          {holiday && (
            <MenuItem key="holiday" cls="preset-holiday" icon={<Icon symbol="icon-suitcase" cls="ni" />} label={untilText(holiday, seen)} disabled={off} keepOpen
              onClick={press(() => (come(holiday, seen) ? void reread() : choose("vacation", holiday)))} />
          )}
        </Float>
      </div>
    </>
  );
}
