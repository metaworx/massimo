// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/header/Choice.tsx
 *
 * The Cube choice in the header, a menu of the page (the shared Picker):
 * the Cubes in the order of their cards (shared/order.ts),
 * closed, the cube in the chosen Cube's link's colour and its name;
 * open, each Cube with the cube, its name, its sign and the icons of its
 * problems after it, its serial and address, then for a holder of apartments
 * a group of the apartments, each with the house and its name (choosing
 * one shows its rooms in place of a Cube's; AP Apartments v1.4, Block 7c),
 * then those found on the LAN and not served, then
 * the entry that searches the LAN for new ones, and in the app "Select
 * server", which shows the app's servers. Built once and updated in
 * place, so that an open choice stays open, with the focus where it was,
 * and shows what a poll brings.
 */

import type { Cube } from "../api";
import { CubeIcon, CubeSign, chosenCube, cubeEntry } from "../model/cube";
import { Picker, type PickEntry } from "../shared/menu";
import { KindIcons, problemKinds } from "../shared/problems";
import { type Listed, listed, loadApartments } from "./store";
import { discoverCubes, discovery } from "../shared/discover";
import { APARTMENT_ICON, Icon } from "../shared/icon";
import { can, cubelessOf, scopeOf } from "../shared/me";
import { useLook } from "../shared/look";
import { orderedCubes } from "../shared/order";

/** DISCOVER is the value of the entry that searches the LAN. */
const DISCOVER = "__discover";

/** SERVERS is the value of the app's entry "Select server" (docs/app.md, contract version 2). */
const SERVERS = "__servers";

/** connectOf is the app's way back to its servers, null in a browser or an app without it. */
function connectOf(): (() => Promise<null>) | null {
  const b = appBridge();
  const go = b?.connect;
  return b && typeof go === "function" ? () => go.call(b) : null;
}

/**
 * entryOf is a served Cube's entry: the cube, its name (its serial without
 * one), after it its sign, always, then the icons of its problems, its
 * link left out, which its sign shows, and the settings' cog for a role
 * with settings; under it its serial and address.
 */
function entryOf(c: Cube): PickEntry {
  const entries = [cubeEntry(c, { settings: can("settings") })];
  const skip = ["net"];
  return {
    value: c.serial,
    label: c.name || c.serial,
    sub: [c.name ? c.serial : "", c.address || ""].filter(Boolean).join(" · "),
    icon: <CubeIcon />,
    icons: (
      <>
        <CubeSign c={c} />
        {problemKinds(entries, skip).length > 0 && <KindIcons entries={entries} skip={skip} />}
      </>
    ),
  };
}

/** The values of the apartments' entries begin with this, so that no Cube's serial is taken for one. */
const APT = "apt:";

/** aptEntry is an apartment's entry: the house, its name (its key without one), its key under it where it has a name. */
function aptEntry(a: Listed): PickEntry {
  return { value: APT + a.uid, label: a.name || a.key, sub: a.name ? a.key : "", icon: <Icon symbol={APARTMENT_ICON} cls="ni cube-icon" /> };
}

/** pick acts on a choice: the search, the app's servers, a found Cube's way to System settings, an apartment, or the Cube chosen. */
function pick(v: string): void {
  if (v.startsWith(APT)) {
    const a = listed().find((x) => APT + x.uid === v);
    selectApartment(v.slice(APT.length), a ? a.name || a.key : "");
    window.MassimoParts.rooms.showCard(v);
  } else if (v === DISCOVER) discoverCubes();
  else if (v === SERVERS) connectOf()?.().catch(() => {});
  else if (v.startsWith("found:")) showFound();
  else {
    selectCube(v);
    window.MassimoParts.rooms.showCard(v); // the header's choice alone brings a card into view
  }
}

/**
 * Choice is the Cube choice: the served Cubes; those found on the LAN and
 * not served, which open System settings → Cubes for a role with cubes
 * and are information for others; for a role with discover, the search;
 * in the app, "Select server".
 * Closed it shows the cube in the chosen Cube's link's colour, green,
 * amber or red, and its name; folded to a button (fold.ts) the cube
 * alone. Its tooltip names the chosen Cube, its serial, address and
 * link, which its name for a screen reader says too (AP GlobalMenu,
 * D200-A, D201-A).
 */
export function Choice() {
  useLook();
  const entries: PickEntry[] = orderedCubes().map(entryOf); // in the order of the cards
  // a holder of apartments and read (the routes need both), or a user bounded by a stay or its maker, with its own apartments from me.scope
  const own = listed();
  if ((can("apartments") || scopeOf()) && can("read") && own.length) {
    entries.push({ group: t("header.apartments") });
    entries.push(...own.map(aptEntry));
  }
  if (state.found.length) {
    entries.push({ group: t("discover.group") });
    for (const c of state.found) entries.push({ value: "found:" + c.serial, label: c.serial, sub: c.address || "", disabled: !can("cubes") });
  }
  if (can("discover") && !cubelessOf()) {
    entries.push({ separator: true });
    entries.push({ value: DISCOVER, label: t(discovery.running ? "discover.searching" : "discover.search"), disabled: discovery.running });
  }
  if (connectOf()) {
    entries.push({ separator: true });
    entries.push({ value: SERVERS, label: t("app.selectServer") });
  }
  if (!entries.length && !state.apt) return null; // nothing to choose from (a user bounded with no current stay): no empty choice
  const cube = chosenCube();
  const apt = state.apt;
  const name = cube ? cube.name || cube.serial : t("header.cube");
  const conn = cube ? linkWord(cube) : "";
  const aptName = apt ? apt.name || apt.uid : "";
  return (
    <Picker id="cube-menu" cls="cube-menu" summaryId="cube-choice" summaryCls="cube-choice" entries={entries} value={apt ? APT + apt.uid : state.serial || ""} onPick={pick}
      onOpen={() => void loadApartments().catch(() => {})}
      shown={apt ? {
        icon: <Icon symbol={APARTMENT_ICON} cls="ni cube-icon" />,
        label: aptName,
        title: aptName,
        aria: t("header.apartmentChoice", { name: aptName }),
      } : {
        icon: <CubeIcon state={cube ? linkSign(cube) : undefined} />,
        label: name,
        title: cube ? [name, cube.name ? cube.serial : "", cube.address || "", conn].filter(Boolean).join(" · ") : name,
        aria: cube ? t("header.cubeChoice", { name, state: conn }) : name,
      }} />
  );
}
