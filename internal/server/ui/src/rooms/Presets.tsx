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
 * (then Auto), which keeps the holiday. A choice closes the menu and sends
 * it (tiles.js sendPreset). The arrow keys move in the box, round at its
 * ends; Escape closes it alone, the focus back on its entry, and a tap
 * outside it or the focus moving out of it closes it too.
 */

import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { ProgramWithTag } from "../api";
import { Float } from "../shared/float";
import { Icon } from "../shared/icon";
import { MenuItem } from "../shared/menu";
import { session, stillSession } from "../shared/session";
import { fmtSetpoint } from "../shared/setpoint";

export type PresetName = "eco" | "comfort";

/**
 * useNextSwitch is when the room's week programme next changes its
 * temperature (next_switch of GET …/rooms/{id}/program), "YYYY-MM-DD HH:MM"
 * of the Cube's clock, while open: read as it opens, and again a minute
 * after that time passed by the browser's clock, the Cube's running up to
 * 59 s behind. "" until it is read, where the server does not know it, and
 * where the read fails.
 */
export function useNextSwitch(roomId: number, open: boolean): string {
  const [next, setNext] = useState("");
  const [again, setAgain] = useState(0);
  // biome-ignore lint/correctness/useExhaustiveDependencies: again is not read, but listed so that the programme is read anew once its time passed.
  useLayoutEffect(() => {
    if (!open) {
      setNext("");
      return;
    }
    let live = true;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const n = session();
    api<ProgramWithTag>("GET", base() + "/rooms/" + roomId + "/program").then((p) => {
      if (!live || !stillSession(n)) return;
      const at = p.next_switch || "";
      setNext(at);
      const wait = Date.parse(at.replace(" ", "T")) + 60_000 - Date.now();
      if (wait > 0) timer = setTimeout(() => setAgain((a) => a + 1), Math.min(wait, 2 ** 31 - 1));
    }, () => {
      if (live) setNext("");
    });
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [roomId, open, again]);
  return next;
}

/** untilSwitch is the text of the entry until the next switch point: its time, with the day where that is not today; without one where it is unknown. */
function untilSwitch(next: string): string {
  if (!next) return t("room.presetUntilSwitch");
  if (next.slice(0, 10) === localDateTimeValue(new Date()).slice(0, 10)) return t("room.presetUntilTime", { time: next.slice(11) });
  return t("room.presetUntilDate", { date: fmtUntil(next) });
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
 * temp as read, undefined before) with its box, open while open says: next
 * is the next switch point (useNextSwitch), holiday the holiday's end,
 * "" outside one (holidayEnd), off keeps its buttons off while a write of
 * the tile runs, tile is the tile, whose menus a choice closes.
 */
export function Preset({ room, which, temp, next, holiday, off, open, toggle, close, tile }: {
  room: PageRoom;
  which: PresetName;
  temp: number | undefined;
  next: string;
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
  const choose = (mode: "manual" | "auto" | "vacation", until?: string) => {
    close();
    closeMenu(tile());
    sendPreset(room, which, mode, until);
    tile()?.querySelector<HTMLElement>(".more-sum")?.focus(); // the menu closed: the focus back on More
  };
  return (
    <>
      <MenuItem cls={"menu-" + which} buttonRef={button} box={{ id, open }} label={name} subCls="more-temp" sub={temp === undefined ? "" : fmtSetpoint(temp)}
        after={<Icon symbol="icon-chevron-down" cls="ni preset-caret" />} disabled={off} keepOpen onClick={toggle} />
      <div onKeyDown={arrows}>
        <Float button={button} id={id} cls="preset-box" align="left" open={open} onClose={close} focus="button:not(:disabled)" leave label={name}>
          <MenuItem cls="preset-manual" label={t("room.presetPermanent")} disabled={off} onClick={() => choose("manual")} />
          <MenuItem cls="preset-auto" label={untilSwitch(next)} disabled={off} onClick={() => choose("auto")} />
          {holiday && <MenuItem cls="preset-holiday" label={t("room.presetUntilDate", { date: fmtUntil(holiday) })} disabled={off} onClick={() => choose("vacation", holiday)} />}
        </Float>
      </div>
    </>
  );
}
