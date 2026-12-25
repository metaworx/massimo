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
 * hours is written as its time of day alone, else with its date (soon). From
 * a minute before the switch point the entry names no time (named). Until
 * {time} reads the programme again first, and where the entry would name
 * another time, it follows and nothing is sent. For half a second after the
 * box's entries move or come to mean another time, a press in it does
 * nothing, and an entry that goes leaves the focus on Eco or Comfort, so
 * that a second press sends nothing that was not read. The arrow keys move
 * in the box, round at its ends; Escape closes it alone, the focus back on
 * its entry, and a tap outside it or the focus moving out of it closes it
 * too.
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

/** cubeMs is a time of the Cube's clock in milliseconds, for differences: read as UTC, whatever the browser's time zone. */
const cubeMs = (time: string) => Date.parse(time.replace(" ", "T") + "Z");

/** passed says whether until, a time of the Cube's clock, has passed: by that clock as s read it, moved on since; false where it is unknown. */
export function passed(until: string, s: Switch): boolean {
  return !!s.now && cubeMs(until) <= cubeMs(s.now) + Date.now() - s.read;
}

/**
 * useNextSwitch is when the room's week programme next changes its
 * temperature (GET …/rooms/{id}/program), while open: read as it opens,
 * then every minute, and sooner where the time comes within a minute (the
 * entry then names none, named) or passes (a second after it).
 * UNREAD before the first answer; next and now "" where the server does not
 * know them and where the read fails. The second value reads it now and
 * gives what it says.
 */
export function useNextSwitch(roomId: number, open: boolean): [Switch, () => Promise<Switch>] {
  const [seen, setSeen] = useState(UNREAD);
  const isOpen = useRef(open);
  isOpen.current = open;
  const read = useCallback(() => {
    const n = session();
    return api<ProgramWithTag>("GET", base() + "/rooms/" + roomId + "/program")
      .then(
        (p) => ({ next: p.next_switch || "", now: p.cube_now || "", read: Date.now() }),
        () => ({ ...UNREAD, read: Date.now() }),
      )
      .then((s) => {
        if (isOpen.current && stillSession(n)) setSeen(s);
        return s;
      });
  }, [roomId]);
  useLayoutEffect(() => {
    if (open) read();
    else setSeen(UNREAD);
  }, [open, read]);
  useEffect(() => {
    if (!open || !seen.read) return;
    const left = seen.next ? cubeMs(seen.next) - cubeMs(seen.now) : 0;
    const timer = setTimeout(read, left >= 60_000 ? Math.min(left - 59_999, 60_000) : left > 0 ? left + 1000 : 60_000);
    return () => clearTimeout(timer);
  }, [open, seen, read]);
  return [seen, read];
}

/**
 * named is the switch point the entry can name: "" where it is unknown, and
 * from a minute before it by the Cube's clock as s read it, moved on since.
 * That clock runs up to a minute behind the Cube's own, which may have
 * passed the point already; a read gives the following one.
 */
function named(s: Switch): string {
  if (s.now && cubeMs(s.next) - cubeMs(s.now) - (Date.now() - s.read) < 60_000) return "";
  return s.next;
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
  // entry still says the time it did, which may have come since, and the
  // holiday does not end then now.
  const chooseAuto = () => {
    if (!shown) return choose("auto"); // the entry names no time
    if (asking.current) return;
    const mine = {};
    asking.current = mine;
    const n = session();
    reread().then((s) => {
      if (asking.current !== mine) return;
      asking.current = null;
      if (named(s) === shown && s.next !== latest.current.holiday && !latest.current.off && stillSession(n)) choose("auto");
    });
  };
  const together = !!holiday && seen.next === holiday; // the holiday's entry alone then: the mode stays as set
  // For half a second after the box's entries moved or came to mean another
  // time, a press in it does nothing: it was aimed at what was there before.
  // The first time the switch point's entry names is what it meant before.
  const until = together ? null : shown; // what that entry says, null where it is gone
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
          {!together && (
            <MenuItem cls="preset-auto" icon={<Icon symbol="icon-clock" cls="ni" />} label={shown ? untilText(shown, seen) : t("room.presetUntilSwitch")}
              disabled={off} keepOpen onClick={press(chooseAuto)} />
          )}
          {holiday && (
            <MenuItem cls="preset-holiday" icon={<Icon symbol="icon-suitcase" cls="ni" />} label={untilText(holiday, seen)} disabled={off} keepOpen
              onClick={press(() => (passed(holiday, seen) ? void reread() : choose("vacation", holiday)))} />
          )}
        </Float>
      </div>
    </>
  );
}
