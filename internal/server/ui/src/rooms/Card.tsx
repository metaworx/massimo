// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/Card.tsx
 *
 * A Cube's card on Home (AP HomePage v1.1, Block 6). Its head, on the
 * shared head row: the button that opens and closes it, with the cube and
 * the name, with a small disk laid on the cube's corner while a form of
 * the Cube or of its rooms is unsaved (AP HomePage v1.2, D20-A); the
 * Cube's sign and the icons of its other problems; the mode in
 * effect, below 900 px a badge with a menu, from 900 px five buttons, each
 * of which opens the Cube's panel (House.tsx) and sends nothing; and ⋯
 * with the last update, Cube settings, while the Cube is not connected
 * Search again, once the Cube has a serial number Week programmes and
 * Room settings at its rooms (AP HouseSettings, Block 9), and, with several Cubes, Move up and Move down
 * (Block 7). Closed, a line per room: flame, measured and set
 * temperature, name. Open: the notice of a Cube not connected, the note of
 * writes pending, the figures of expert mode, the summary of the Cube
 * (HouseSummary), a tile per room and the devices
 * without a room. The open part is drawn from the first opening on and
 * stays, so that what is typed, ticked and open on its tiles is kept.
 * Everything a card does goes to its own Cube. ApartmentCard, the card of an
 * apartment chosen, is built from the same parts for its view.
 */

import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Cube } from "../api";
import { CubeIcon, CubeSign, cubeEntry } from "../model/cube";
import { roomActual, roomActualDevice } from "../model/room";
import { Age, CubeOfAge } from "../shared/badge";
import { hid } from "../shared/cls";
import { Dots } from "../shared/dots";
import { useHandover } from "../shared/handover";
import { APARTMENT_ICON, Icon } from "../shared/icon";
import { useLook } from "../shared/look";
import { can } from "../shared/me";
import { MENU_ENTRIES } from "../shared/menupages";
import { moveCube, orderedCubes } from "../shared/order";
import { Dropdown, MENU_BUTTONS, MenuItem } from "../shared/menu";
import { mayShow, openAddress, showView } from "../shared/pages";
import { KindIcons, problemKinds } from "../shared/problems";
import { fmtSetpoint } from "../shared/setpoint";
import { useTipOn } from "../shared/tip";
import { CardNotice, lastRead } from "./CardNotice";
import { keptOpen, setCardOpen } from "./cards";
import { Flame, heatOf } from "./heat";
import { roomConnected } from "./route";
import { HousePanel, HouseSummary, MODES, openHouse } from "./House";
import { Tile } from "./Tile";
import { Unlisted } from "./Unlisted";

/** The modes a Cube's rooms are in, a boost counted as manual: those of every room with an RT or WT, once each. */
function modesOf(cube: string): string[] {
  const modes: string[] = [];
  for (const room of roomsOfCube(cube)) {
    for (const m of roomModes(room)) if (!modes.includes(m)) modes.push(m);
  }
  return modes;
}

/**
 * Mode is the mode in effect in the card's head: below 900 px a badge,
 * AUTO, MANU or HOLIDAY where every room agrees, else "Mixed", whose menu
 * opens the panel with a choice; from 900 px a button per choice, AUTO,
 * MANU and Holiday filled where in effect and dashed where rooms differ,
 * ECO and COMFORT, which are no mode, never. While the Cube is not
 * connected, badge and buttons show the last mode read, greyed, and say why
 * where pressed. For a user who may not set temperatures, the badge alone,
 * a plain sign.
 */
function Mode({ cube, connected }: { cube: string; connected: boolean }) {
  const badge = useRef<HTMLElement>(null);
  const why = connected ? "" : t("card.offline");
  const tip = useTipOn(why);
  const greyed = why ? tip.greyed : undefined;
  const modes = modesOf(cube);
  // where no RT or WT has reported a mode, the control stays for the commands, and names none
  if (!modes.length && !(can("setpoint") && roomsOfCube(cube).some((r) => roomThermostat(r)))) return null;
  const one = modes.length === 1 ? modes[0] : "";
  const textOf = (mode: string) => t(MODES.find(([m]) => m === mode)?.[2] || "mode.auto");
  const word = one ? textOf(one) : modes.length ? t("card.mixed") : t("house.mode");
  const label = modes.length ? t("card.mode", { mode: word }) : word;
  const cls = "mode-badge" + (one ? " in-effect" : modes.length ? " mixed" : "");
  if (!can("setpoint")) return <span class={"mode-sign " + cls} title={t("card.mode", { mode: word })}>{word}</span>;
  const state = (m: string) => (one === m ? "in-effect" : !one && modes.includes(m) ? "mixed" : "");
  return (
    <>
      <Dropdown cls="mode-menu" summaryCls={cls} summaryRef={badge} label={label} arrows={MENU_BUTTONS} focusBack greyed={greyed}
        summary={<><span>{word}</span><Icon symbol="icon-chevron-down" cls="ni caret" /></>}>
        {MODES.map(([m, btn, key]) => (
          <MenuItem key={m} cls={"choice-" + btn.replace("house-", "")} label={m === "vacation" ? t(key) + "…" : t(key)} current={one === m}
            icon={m === "vacation" ? <Icon symbol="icon-suitcase" cls="ni" /> : undefined} onClick={() => badge.current && openHouse(cube, m, badge.current)} />
        ))}
      </Dropdown>
      <span class="mode-buttons" role="group" aria-label={t("house.mode")}>
        {MODES.map(([m, btn, key]) => (
          <button key={m} type="button" class={"mode-btn " + btn.replace("house-", "mode-") + " " + state(m)} aria-haspopup="dialog"
            aria-label={state(m) ? t(one === m ? "card.modeInEffect" : "card.modeSomeRooms", { mode: t(key) }) : undefined}
            {...(greyed || { onClick: (ev: MouseEvent) => openHouse(cube, m, ev.currentTarget as HTMLElement) })}>
            {t(key)}
          </button>
        ))}
      </span>
      {tip.box}
    </>
  );
}

/** Lines is a closed card's line per room: flame, measured and set temperature, name. */
function Lines({ cube, connected }: { cube: string; connected: boolean }) {
  return (
    <ul class="cube-lines">
      {roomsOfCube(cube).map((room) => {
        const actual = roomActual(room);
        const src = roomActualDevice(room);
        const s = roomState(room);
        return (
          <li key={roomKey(room)} data-id={String(room.id)}>
            <h4 class="line-name">{room.name}</h4>
            <Flame heat={heatOf(room, connected)} />
            <span class={"line-is" + (src?.stale ? " stale" : "")} title={t("room.measured")}>
              <Icon symbol="icon-is" cls="ti" />
              <span class="visually-hidden">{t("room.measured")} </span>
              {fmtTemp(actual, "°")}
            </span>
            <span class="line-set" title={t("room.setTemp")}>
              <Icon symbol="icon-set" cls="ti" />
              <span class="visually-hidden">{t("room.setTemp")} </span>
              {fmtSetpoint(s?.setpoint, "°")}
            </span>
          </li>
        );
      })}
    </ul>
  );
}

/** Figures are the Cube's radio budget, for an expert (header.js budgetFacts). */
function Figures({ c }: { c: Cube }) {
  const f = budgetFacts(c);
  const facts: [string, string][] = [["budget.duty", f.duty], ["budget.slots", f.slots], ["budget.pending", f.pending]];
  if ((c.queued || 0) > 0) facts.push(["budget.queued", f.queued]);
  return (
    <p class="card-figures expert-only">
      {facts.map(([key, value]) => (
        <span key={key} class="stat"><span>{t(key)}</span> <span>{value}</span></span>
      ))}
    </p>
  );
}

/** Pending is the note of writes the Cube has not yet acknowledged. */
function Pending({ n }: { n: number }) {
  if (!n) return null;
  return <p class="notice card-pending">{state.settings.expert ? tn("header.pendingExpert", n) : t("header.pending", { n })}</p>;
}

/** onBrowserClock is a time of the server's clock on the browser's, as the header's ages count. */
function onBrowserClock(at: string | undefined): string | undefined {
  const ms = Date.parse(at || "");
  return isNaN(ms) ? undefined : new Date(ms - serverSkew).toISOString();
}

/** move moves the card one place up or down, and brings its head into sight where the move took it out of it. */
function move(cube: string, by: -1 | 1): void {
  moveCube(cube, by);
  requestAnimationFrame(() => document.querySelector('.cube-card[data-cube="' + cube + '"] > header')?.scrollIntoView({ block: "nearest" }));
}

/** The pages of every Cube's rooms, which a card's ⋯ opens at its own Cube's. */
const ROOM_PAGES = MENU_ENTRIES.filter((p) => p.view === "programmes" || p.view === "roomsettings");

/**
 * CardMenu is ⋯: when the Cube was last read, which everyone may see, what
 * can be done with this Cube, and, with several, Move up and Move down, the
 * first card without the one and the last without the other.
 */
function CardMenu({ c, name }: { c: Cube; name: string }) {
  const settings = can("cubes") || can("pair");
  const search = !c.connected && can("discover");
  const cards = orderedCubes();
  const at = cards.findIndex((x) => x.serial === c.serial);
  return (
    <Dots cls="card-dots" label={t("card.menu", { name })} onOpen={() => markSeen(c.serial)}>
      <p class="card-updated muted small">{t("header.cubeRead")} <Age at={onBrowserClock(c.updated)} plain /></p>
      {settings && (
        <MenuItem cls="card-settings" label={t("nav.cubeTitle")} onClick={() => {
          seeCube(c.serial); // Cube settings shows this one
          showView("cube");
        }} />
      )}
      {search && <MenuItem cls="card-search" label={t("cubes.searchAgain")} onClick={() => void window.MassimoParts.cubes.search(c.serial)} />}
      {!!c.serial && ROOM_PAGES.filter((p) => mayShow(p.view)).map((p) => (
        // by the address, as a link followed: the page reads which Cube it shows from it
        <MenuItem key={p.view} cls={"card-" + p.view} label={t(p.key)} onClick={() => openAddress(p.hash + "?cube=" + encodeURIComponent(c.serial))} />
      ))}
      {at > 0 && <MenuItem cls="card-up" label={t("order.up")} onClick={() => move(c.serial, -1)} />}
      {at >= 0 && at < cards.length - 1 && <MenuItem cls="card-down" label={t("order.down")} onClick={() => move(c.serial, 1)} />}
    </Dots>
  );
}

/** How long a Cube's rooms may be on the way before its card says they are not read: longer than a read takes. */
const READ_LATE_MS = 2000;

/** Unread is the card's line while the Cube's rooms are missing or old, or their last read failed. */
function Unread({ cube }: { cube: string }) {
  const failed = state.data[cube]?.failed;
  const missing = !cubeLoaded(cube) || !!state.data[cube]?.old;
  const [late, setLate] = useState(false);
  useEffect(() => {
    setLate(false);
    if (!missing) return;
    const timer = setTimeout(() => setLate(true), READ_LATE_MS);
    return () => clearTimeout(timer);
  }, [missing]);
  if (failed) return <p class="card-unread">{t("msg.cannotLoad", { error: failed })}</p>;
  return missing && late ? <p class="card-unread muted">{t("card.notRead")}</p> : null;
}

/** Card is one Cube's card, the Cube as the Cubes' list last gave it; hidden while an apartment is shown (away), and as it was after. */
export function Card({ c, away }: { c: Cube; away: boolean }) {
  useLook();
  const cube = c.serial;
  const name = c.name || c.serial;
  const open = keptOpen(cube); // an apartment shown meanwhile leaves it as it is
  // under "one" (page.cubes_loaded) a closed card shows what the Cubes' list says alone, and nothing of the rooms is
  // shown that was read before the Cube was last followed
  const reads = state.cubesLoaded !== "one" || open;
  const current = reads && !state.data[cube]?.old;
  const drawn = useRef(false);
  if (open) drawn.current = true;
  const rooms = roomsOfCube(cube);
  const entries = [cubeEntry(c, { settings: can("settings"), windows: true })];
  // the disk is not among the signs, which would make the head's line longer: it lies on the cube's corner and takes no room
  const unsaved = problemKinds(entries).find((k) => k.kind === "unsaved")?.tone;
  const signsSkip = ["net", "unsaved"];
  const body = "cube-body-" + cube;
  const fold = useRef<HTMLButtonElement>(null);
  const head = useRef<HTMLElement>(null);
  const section = useRef<HTMLElement>(null);
  // a card that goes with the focus in it hands it to the next card's name, else to the page's title
  useHandover(section, { dots: ":scope > header .card-fold", fallback: () => [document.getElementById("rooms-title")] });
  // an item of ⋯ may go while it has the focus (Search again, as the Cube connects): ⋯ takes it
  const inMenu = !!head.current?.querySelector(".card-dots")?.contains(document.activeElement);
  useLayoutEffect(() => {
    const dots = head.current?.querySelector<HTMLElement>(".card-dots");
    if (inMenu && dots && !dots.contains(document.activeElement)) dots.querySelector("summary")?.focus();
  });
  return (
    <CubeOfAge.Provider value={cube}>
      <section ref={section} class={"tile cube-card" + (open ? " open" : "") + (c.connected ? "" : " offline") + (reads ? "" : " bare") + hid(away)} data-cube={cube}
        data-view={cube}>
        <header ref={head} class="tile-head cube-card-head head-row">
          <h3 class="card-title">
            <button ref={fold} type="button" class="card-fold" aria-expanded={open} aria-controls={body} onClick={() => {
              const seen = state.serial === cube;
              setCardOpen(cube, !open);
              // under "one" opening reads the Cube itself (followCube)
              if (!open && seen && state.cubesLoaded !== "one") void loadRooms(cube).catch(() => {});
            }}>
              <Icon symbol="icon-chevron" cls="fold-i" />
              <span class="card-cube">
                <CubeIcon />
                {unsaved && <Icon symbol="icon-disk" cls={"ni sign card-disk tone-" + unsaved} />}
              </span>
              <span class="card-name">{name}</span>
            </button>
          </h3>
          <span class="card-signs">
            <CubeSign c={c} />
            {problemKinds(entries, signsSkip).length > 0 && <KindIcons entries={entries} skip={signsSkip} />}
          </span>
          <div class="head-end needs-read">
            {current && <Mode cube={cube} connected={!!c.connected} />}
          </div>
          <CardMenu c={c} name={name} />
        </header>
        {reads && <Unread cube={cube} />}
        <div id={body} class="cube-body">
          {!open && (
            <>
              {!c.connected && <p class="card-offline small">{lastRead(c)}</p>}
              {current && <Lines cube={cube} connected={!!c.connected} />}
            </>
          )}
          {drawn.current && (
            <div class={"card-open" + hid(!open)}>
              {!c.connected && <CardNotice cube={c} />}
              <Pending n={c.pending_radiograms || 0} />
              <Figures c={c} />
              <div class={"card-current" + hid(!current)}>
                <HouseSummary cube={cube} />
                <div class="tiles card-rooms">{rooms.map((r) => <Tile key={roomKey(r)} room={r} />)}</div>
                <Unlisted cube={cube} />
              </div>
            </div>
          )}
        </div>
        <HousePanel cube={cube} />
      </section>
    </CubeOfAge.Provider>
  );
}

/**
 * ApartmentCard is the card of the apartment chosen (view, "apt:<uid>"), which
 * stands in place of the Cubes' cards (AP Apartments v1.6): the apartment's
 * name, the mode in effect with the commands for the whole apartment, the
 * summary and a tile per room. It is always open, and has nothing of a Cube:
 * no sign, no ⋯, no notice, note, figures or devices without a room. Its
 * modes are greyed only where the page knows that no room's Cube is
 * connected (roomConnected).
 */
export function ApartmentCard({ view }: { view: string }) {
  useLook();
  const name = viewName(view);
  const rooms = roomsOfCube(view);
  return (
    <section class="tile cube-card apt-card open" data-view={view}>
      <header class="tile-head cube-card-head head-row">
        <h3 class="card-title">
          <span class="card-heading">
            <Icon symbol={APARTMENT_ICON} cls="ni cube-icon" />
            <span class="card-name">{name}</span>
          </span>
        </h3>
        <div class="head-end needs-read">
          <Mode cube={view} connected={rooms.some((r) => roomConnected(r) !== false)} />
        </div>
      </header>
      <Unread cube={view} />
      <div class="cube-body">
        <div class="card-open">
          <div class="card-current">
            <HouseSummary cube={view} />
            <div class="tiles card-rooms">{rooms.map((r) => <Tile key={roomKey(r)} room={r} />)}</div>
          </div>
        </div>
      </div>
      <HousePanel cube={view} />
    </section>
  );
}
