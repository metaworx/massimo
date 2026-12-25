// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/Presets.tsx
 *
 * Eco and Comfort in a tile's More menu (AP SetpointModes v1.0, Block 5):
 * each an entry with its temperature that opens a box under it
 * (shared/float.tsx), which says how long the temperature is to stay:
 * Permanently (Manu); Until {time} (then Auto), the next switch point of
 * the room's week programme (useNextSwitch); and in a holiday Until {date}
 * (then Auto), which keeps the holiday, offered until its end has passed.
 * The first Until carries the clock, the holiday's the suitcase, and where
 * both would end at the same moment only the holiday's shows. A choice closes
 * the menu and sends it (tiles.js sendPreset). An end within the next 24
 * hours is written as its time of day alone, else with its date (soon).
 * Until {time} reads the programme again first, and where the next switch
 * point is another than the entry says, the entry follows and nothing is
 * sent. The arrow keys move in the box, round at its ends; Escape closes it
 * alone, the focus back on its entry, and a tap outside it or the focus
 * moving out of it closes it too. The House panel's Until {time} takes the
 * next switch points from here too (House.tsx, Block 6).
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
 * browser's Date.now() as the answer came, 0 before one.
 */
export type Switch = { next: string; now: string; read: number };

const UNREAD: Switch = { next: "", now: "", read: 0 };

/** NONE is what useNextSwitches knows while closed or before its first answers. */
const NONE: { of: string; at: Record<number, Switch> } = { of: "", at: {} };

/** cubeMs is a time of the Cube's clock in milliseconds, for differences: read as UTC, whatever the browser's time zone. */
const cubeMs = (time: string) => Date.parse(time.replace(" ", "T") + "Z");

/** passed says whether until, a time of the Cube's clock, has passed: by that clock as s read it, moved on since; false where it is unknown. */
export function passed(until: string, s: Switch): boolean {
  return !!s.now && cubeMs(until) <= cubeMs(s.now) + Date.now() - s.read;
}

/**
 * useNextSwitches is, of each of the rooms by its id, when its week
 * programme next changes its temperature (GET …/rooms/{id}/program), while
 * open: read as it opens, or as the rooms or the Cube change, then every
 * minute, and a second after the earliest of these times where it comes
 * sooner. A room has none before the first answers; next and now "" where
 * the server does not know them and where its read fails. The second value
 * reads them now and gives what they say.
 */
export function useNextSwitches(rooms: number[], open: boolean): [Record<number, Switch>, () => Promise<Record<number, Switch>>] {
  const of = open ? base() + " " + rooms.join(",") : "";
  const [seen, setSeen] = useState(NONE);
  const current = useRef(of);
  current.current = of;
  // biome-ignore lint/correctness/useExhaustiveDependencies: of stands for the rooms and their Cube.
  const read = useCallback(() => {
    const n = session();
    const reads = rooms.map((id) =>
      api<ProgramWithTag>("GET", base() + "/rooms/" + id + "/program").then(
        (p): Switch => ({ next: p.next_switch || "", now: p.cube_now || "", read: Date.now() }),
        (): Switch => ({ ...UNREAD, read: Date.now() }),
      ),
    );
    return Promise.all(reads).then((all) => {
      const at: Record<number, Switch> = Object.fromEntries(rooms.map((id, i) => [id, all[i]]));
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
    const left = Math.min(...Object.values(seen.at).map((s) => (s.next ? cubeMs(s.next) - cubeMs(s.now) : 0)).filter((ms) => ms > 0));
    const timer = setTimeout(read, left < 60_000 ? left + 1000 : 60_000);
    return () => clearTimeout(timer);
  }, [of, seen, read]);
  return [seen.of === of ? seen.at : NONE.at, read];
}

/** useNextSwitch is useNextSwitches of one room: UNREAD before the first answer. */
export function useNextSwitch(roomId: number, open: boolean): [Switch, () => Promise<Switch>] {
  const [seen, read] = useNextSwitches([roomId], open);
  return [seen[roomId] || UNREAD, () => read().then((at) => at[roomId])];
}

/**
 * soon is the time of day of until, a time of the Cube's clock, where it
 * lies within the next 24 hours by that clock as s read it, moved on since;
 * "" where it lies further on, and where that clock is unknown.
 */
function soon(until: string, s: Switch): string {
  if (!s.now || cubeMs(until) - cubeMs(s.now) - (Date.now() - s.read) > 86_400_000) return "";
  return until.slice(11);
}

/** untilText is the text of an entry that keeps the temperature until until: its time alone within the next 24 hours (soon), else with its date. */
function untilText(until: string, s: Switch): string {
  const time = soon(until, s);
  return time ? t("room.presetUntilTime", { time }) : t("room.presetUntilDate", { date: fmtUntil(until) });
}

/** holidayStill is the toast's text after a write that kept the holiday to until, the time written as the entries write it. */
function holidayStill(until: string, s: Switch): string {
  const time = soon(until, s);
  return time ? t("room.holidayStillTime", { time }) : t("room.holidayStill", { until: fmtUntil(until) });
}

/** today says whether a switch point, "YYYY-MM-DD HH:MM" of the Cube's clock, is on the browser's today. */
function today(at: string): boolean {
  return at.slice(0, 10) === localDateTimeValue(new Date()).slice(0, 10);
}

/** switchTime is a switch point's time as the page names it: the clock time, with the day where that is not today. */
export function switchTime(at: string): string {
  return today(at) ? at.slice(11) : fmtUntil(at);
}

/**
 * untilSwitch is the text of the choice until the next switch point: its
 * time (switchTime), or, where the rooms it is for differ, from the first
 * to the last; without a time where none is known (first "").
 */
export function untilSwitch(first: string, last = first): string {
  if (!first) return t("room.presetUntilSwitch");
  const time = switchTime(first) + (last === first ? "" : "–" + switchTime(last));
  return today(first) ? t("room.presetUntilTime", { time }) : t("room.presetUntilDate", { date: time });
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
 * holiday's end, "" outside one (holidayEnd) and once it has passed, off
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
  // dropped where the box closes meanwhile.
  const asking = useRef<object | null>(null);
  useLayoutEffect(() => {
    if (!open) asking.current = null;
  }, [open]);
  const choose = (mode: "manual" | "auto" | "vacation", until?: string) => {
    asking.current = null;
    close();
    closeMenu(tile());
    sendPreset(room, which, mode, until, until ? () => holidayStill(until, seen) : undefined);
    tile()?.querySelector<HTMLElement>(".more-sum")?.focus(); // the menu closed: the focus back on More
  };
  // chooseAuto sends the temperature until the switch point only where the
  // programme still names the one the entry says, which may have passed
  // since, and the holiday does not end then now. Its entry and the
  // holiday's keep the menu open for their click: choose closes it.
  const chooseAuto = () => {
    if (!seen.next) return choose("auto"); // the entry names no time
    if (asking.current) return;
    const press = {};
    asking.current = press;
    const n = session();
    reread().then((s) => {
      if (asking.current !== press) return;
      asking.current = null;
      if (s.next === seen.next && s.next !== latest.current.holiday && !latest.current.off && stillSession(n)) choose("auto");
    });
  };
  const together = !!holiday && seen.next === holiday; // the holiday's entry alone then: the mode stays as set
  // A read can take an entry away under the focus, which goes to the box's
  // first entry then.
  const focused = !!document.getElementById(id)?.contains(document.activeElement);
  useLayoutEffect(() => {
    const box = document.getElementById(id);
    if (open && focused && box && !box.contains(document.activeElement)) box.querySelector<HTMLButtonElement>("button:not(:disabled)")?.focus();
  });
  return (
    <>
      <MenuItem cls={"menu-" + which} buttonRef={button} box={{ id, open }} label={name} subCls="more-temp" sub={temp === undefined ? "" : fmtSetpoint(temp)}
        after={<Icon symbol="icon-chevron-down" cls="ni preset-caret" />} disabled={off} keepOpen onClick={toggle} />
      <div onKeyDown={arrows}>
        <Float button={button} id={id} cls="preset-box" align="left" open={open} onClose={close} focus="button:not(:disabled)" leave label={name}>
          <MenuItem cls="preset-manual" blank label={t("room.presetPermanent")} disabled={off} onClick={() => choose("manual")} />
          {!together && (
            <MenuItem cls="preset-auto" icon={<Icon symbol="icon-clock" cls="ni" />} label={seen.next ? untilText(seen.next, seen) : t("room.presetUntilSwitch")}
              disabled={off} keepOpen onClick={chooseAuto} />
          )}
          {holiday && (
            <MenuItem cls="preset-holiday" icon={<Icon symbol="icon-suitcase" cls="ni" />} label={untilText(holiday, seen)} disabled={off} keepOpen
              onClick={() => (passed(holiday, seen) ? void reread() : choose("vacation", holiday))} />
          )}
        </Float>
      </div>
    </>
  );
}
