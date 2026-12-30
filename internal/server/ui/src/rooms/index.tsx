// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/index.tsx
 *
 * The rooms as parts (AP UiParts, Block 7; AP HomePage v1.1, Block 6): in
 * #rooms a card per Cube (Card.tsx), each with its rooms' tiles, its
 * commands for the whole Cube and its devices without a room, built once
 * and updated in place, in the user's order, with Home's row (Row.tsx;
 * Block 7). The plain code calls MassimoParts.rooms (rooms.js
 * renderRooms, showTileResult, roomUI and closePanels, app.js loadRooms
 * and selectCube, header.js somethingOpen, login.js); the tile's actions
 * stay plain and set the tile's live state, which the tile follows. A
 * room's forms are forgotten once a load no longer gives the room, or the
 * virtual thermostat whose settings they hold, and the settings asked to
 * be opened from elsewhere are opened once their Cube's rooms have loaded.
 */


import { roomFormKey } from "../model/cube";
import { useLayoutEffect, useRef } from "preact/hooks";
import { forgetForms } from "../shared/forms";
import { moved, orderedCubes } from "../shared/order";
import { mounter, register } from "../shared/region";
import { Card } from "./Card";
import { askCard, Row } from "./Row";
import { cardOpen, loads, setCardOpen } from "./cards";
import { closeHouse, houseOpen } from "./House";
import { keepInView } from "../shared/card";
import { useLook } from "../shared/look";
import { isShown } from "../shared/pages";
import { cfgFormKey, newUI, takeOpening, vwtFormKey } from "./store";

/**
 * Cards is a card per Cube the server serves, loaded or not (pageCubes), in
 * the user's order (shared/order.ts), and the line that tells a screen
 * reader where a card was moved. A card that changes place is moved, not
 * drawn anew, so that what is typed, ticked and open on it stays; the focus
 * it held, which a browser without moveBefore drops as it moves, is given back.
 */
function Cards() {
  useLook();
  const cubes = orderedCubes();
  const order = cubes.map((c) => c.serial).join(" ");
  const drawn = useRef(order);
  const held = drawn.current !== order ? (document.activeElement as HTMLElement | null) : null;
  useLayoutEffect(() => {
    drawn.current = order;
    if (held && held !== document.body && held.isConnected && document.activeElement !== held) held.focus({ preventScroll: true });
  });
  return (
    <>
      {cubes.map((c) => <Card key={c.serial} c={c} />)}
      <p class="visually-hidden order-moved" role="status">{cubes.length > 1 ? moved.value : ""}</p>
    </>
  );
}

const mounts = [mounter("rooms", () => <Cards />)];

// the title is there before the Cubes are read
mounter("rooms-bar", () => <Row />)();

/** What a load of a Cube's rooms gave of a room: whether it had its virtual wall thermostat, and its devices by their radio addresses. */
interface Loaded {
  vwt: boolean;
  devices: Set<string>;
}

/** Per Cube, the rooms its last load gave, by id. */
const loaded = new Map<string, Map<number, Loaded>>();

/**
 * forgetGone forgets the forms of the rooms the last load of the Cube's
 * rooms no longer gives, the settings of a virtual thermostat it no
 * longer gives, and the form of a device in a room's configuration that
 * the room no longer has: deleted, hidden, moved or removed, by this page
 * or another client. It
 * runs at loaded alone, which loadRooms calls after a load that went
 * through, with the rooms of the Cube it was of; a load that
 * fails throws before it. It forgets only where that Cube is connected
 * with its greeting (connected of the Cubes' list): a Cube the server has
 * not greeted since it started answers no rooms at all, and a draft is not
 * forgotten at a disconnect. A Cube no longer served takes its rooms'
 * forms with it (the Cubes' forgetGone); a sign-out takes every form.
 */
function forgetGone(serial: string): void {
  if (!serial || !state.cubes.find((c) => c.serial === serial)?.connected) return;
  const now = new Map(roomsOfCube(serial).map((r): [number, Loaded] => [r.id, { vwt: !!r.vwt, devices: new Set(r.devices.map((d) => d.rf_address)) }]));
  for (const [id, was] of loaded.get(serial) || []) {
    const is = now.get(id);
    if (!is) {
      forgetForms(roomFormKey(serial, id));
      continue;
    }
    if (was.vwt && !is.vwt) forgetForms(vwtFormKey(serial, id));
    for (const rf of was.devices) if (!is.devices.has(rf)) forgetForms(cfgFormKey(serial, id, "device:" + rf));
  }
  loaded.set(serial, now);
}

/** The functions the plain code calls, MassimoParts.rooms. */
const rooms = register("rooms", {
  /** render takes a drawing of the rooms (renderRooms): every tile follows the rooms itself, in place, its configuration with it. */
  render(): void {
    for (const m of mounts) m();
  },
  /**
   * loaded takes a load of the rooms that went through, before they are
   * drawn (app.js loadRooms): the forms of what it no longer gives are
   * forgotten, and a virtual thermostat's settings asked to be opened
   * before its Cube's rooms were there are opened.
   */
  loaded(serial: string): void {
    forgetGone(serial);
    takeOpening();
  },
  /** forget drops what the row and the cards hold of whoever was signed in (login.js forgetSession): the last move in words and the card asked for. */
  forget(): void {
    moved.value = "";
    askCard("");
  },
  /** cardOpen says whether the Cube's card is open. */
  cardOpen,
  /** loads takes a changed page.cubes_loaded (app.js takeCubesLoaded). */
  loads,
  /**
   * showCard opens a Cube's card and brings it into view (the header's Cube
   * choice, and an entry of Home's row, which gives its head the focus),
   * its entry in the row filled from then on (Row.tsx).
   */
  showCard(serial: string, focus?: boolean): void {
    const opens = !cardOpen(serial);
    setCardOpen(serial, true);
    // an entry of the row chooses no Cube, so it reads what it opens; under
    // "one" opening reads the Cube itself (followCube)
    if (focus && opens && state.cubesLoaded !== "one") void loadRooms(serial).catch(() => {});
    askCard(serial);
    requestAnimationFrame(() => {
      const card = document.querySelector('.cube-card[data-cube="' + serial + '"]');
      if (!card || !isShown("tiles")) return;
      card.scrollIntoView({ block: "start" });
      if (focus) card.querySelector<HTMLElement>(".card-fold")?.focus({ preventScroll: true });
      keepInView(card, 2000);
    });
  },
  /**
   * result shows how an action went on the room's tile (showTileResult),
   * state marking what is under way and not a result yet ("waiting"), whose
   * line has no × and no time; false where the room has no tile, or its
   * Cube's card is closed, which the page's message line then says.
   */
  result(cube: string, id: number, text: string, ok?: boolean, waiting?: boolean): boolean {
    if (!cardOpen(cube)) return false;
    const room = roomOfCube(cube, id);
    if (!room || !document.querySelector('.room[data-cube="' + cube + '"][data-id="' + id + '"]')) return false;
    roomUI(room).result = text ? { text, ok: !!ok, state: waiting } : null;
    return true;
  },
  /** ui makes what a room's tile keeps, live (roomUI). */
  ui: newUI,
  /** houseOpen says whether a card's panel is open (header.js somethingOpen, rooms.js closePanels). */
  houseOpen,
  /** closeHouse closes the cards' panels (rooms.js closePanels for Escape, login.js forgetSession). */
  closeHouse,
});

/** MassimoParts.rooms, as index.ts declares it. */
export type RoomsPart = typeof rooms;
