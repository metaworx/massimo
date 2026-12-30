// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/model/cube.tsx
 *
 * A Cube as the parts read it beside its fields, for every region that
 * shows Cubes (the Cubes and the header): its address split into host and port, its network sign, its problems
 * as an entry of the shared problem list, with the label that names their
 * kinds, and the keys its settings form and its rooms' forms are kept
 * by (shared/forms.ts), whose unsaved changes the entry lists. Like all of ui/src/model/
 * (docs/ui-internals.md, "How the page is built"), it knows the API's data and no
 * region, holds no state and no part with
 * hooks of its own, and may put shared parts together into a small piece
 * of that data, as the sign is.
 */

import type { Cube } from "../api";
import { unsavedItems } from "../shared/forms";
import { Icon, Sign } from "../shared/icon";
import { Picker, type PickEntry } from "../shared/menu";
import { orderedCubes } from "../shared/order";
import { can } from "../shared/me";
import { entryItems, KindIcons, kindsLabel, problemKinds, type Entry, type Item } from "../shared/problems";
import { deviceEntry, deviceProblems } from "./device";

/**
 * CubeSign is a Cube's network sign in its link's state, named for a
 * screen reader by its link, its mark blinking as the Cube's other signs
 * do (as header.js' cubeSignEl did before): after the Cube's
 * name, the first of its icons, or leading its pill (AP GlobalMenu,
 * D190-A).
 */
export function CubeSign({ c, cls }: { c: Cube; cls?: string }) {
  return <Sign kind="net" state={linkSign(c)} cls={"conn-sign" + (cls ? " " + cls : "")} blink={"cube:" + c.serial} label={linkWord(c)} />;
}

/**
 * CubeIcon is what is before a Cube's name: the cube, in the text's
 * colour, grey in a menu's list, its state its sign's (CubeSign). A blue
 * cube is the sign of the Cubes found and not served.
 */
export function CubeIcon() {
  return <Icon symbol="icon-cube3d" cls="ni cube-icon" />;
}

/**
 * CubeChoice is a choice among the served Cubes by name, in the order of
 * their cards, for what shows one Cube's (value): Cube settings' title row
 * and the setpoint history. Closed it shows the cube and that Cube's name,
 * its tooltip and its name for a screen reader saying its link too; open,
 * each Cube with its name, its sign, its serial and address. Drawn where
 * there are several alone, by a part that follows the page's data.
 */
export function CubeChoice({ cls, value, onPick }: { cls: string; value: string; onPick: (serial: string) => void }) {
  const entries: PickEntry[] = orderedCubes().map((c) => ({
    value: c.serial,
    label: c.name || c.serial,
    sub: [c.name ? c.serial : "", c.address || ""].filter(Boolean).join(" · "),
    icon: <CubeIcon />,
    icons: <CubeIcons c={c} />,
  }));
  const cube = state.cubes.find((c) => c.serial === value);
  const name = cube ? cube.name || cube.serial : t("header.cube");
  const conn = cube ? linkWord(cube) : "";
  return (
    <Picker cls={"cube-pick " + cls} entries={entries} value={value} onPick={onPick}
      shown={{
        icon: <CubeIcon />,
        label: name,
        title: cube ? [name, cube.name ? cube.serial : "", cube.address || "", conn].filter(Boolean).join(" · ") : name,
        aria: cube ? t("header.cubeChoice", { name, state: conn }) : name,
      }} />
  );
}

/**
 * CubeIcons are what follows a Cube's name in the choice's list: its sign,
 * always, then the icons of its problems, its link left out, which its sign
 * shows, and the settings' cog for a role with settings: the Cube to repair
 * is picked here.
 */
function CubeIcons({ c }: { c: Cube }) {
  const entries = [cubeEntry(c, { settings: can("settings") })];
  const skip = ["net"];
  return (
    <>
      <CubeSign c={c} />
      {problemKinds(entries, skip).length > 0 && <KindIcons entries={entries} skip={skip} />}
    </>
  );
}

/**
 * CubeLink is the first row of a Cube's own pill's list: its sign and its
 * link in words, "connected" too, where its entry has no badge of the
 * link (cubeEntry with own).
 */
export function CubeLink({ c }: { c: Cube }) {
  return (
    <div class="problem-entry cube-link">
      <CubeSign c={c} cls="problem-icon" />
      <div class="problem-who">
        <span class="problem-name">{linkWord(c)}</span>
      </div>
    </div>
  );
}

/**
 * hostPort splits a Cube's address, host:port or [v6]:port, into the host
 * and the port; an address without a port is its host.
 */
export function hostPort(addr?: string): { host: string; port: string } {
  const a = addr || "";
  const m = /^\[([^\]]+)\]:(\d+)$/.exec(a) || /^([^:]+):(\d+)$/.exec(a);
  return m ? { host: m[1], port: m[2] } : { host: a, port: "" };
}

/** cubeFormKey is the key a Cube's settings form is kept by (useForm), by its serial. */
export function cubeFormKey(serial: string): string {
  return "cube:" + serial;
}

/**
 * roomFormKey is the key a room's forms are kept under (useForm), by its
 * Cube's serial and the room's id, each form of the room a key under it
 * ("<key>:vwt"); without an id, the beginning of the keys of every room of
 * the Cube, whose unsaved forms the Cube's entry lists and which are
 * forgotten with the Cube.
 */
export function roomFormKey(serial: string, id?: number): string {
  return "rooms:" + serial + (id === undefined ? "" : ":" + id);
}

/**
 * cubeSettingItems are a Cube's settings that need a look, as items: a
 * proxy listener that does not listen, a settings file that differs, a
 * fixed address the Cube is found elsewhere than (found_elsewhere); who
 * names the Cube in the text, "" for its own panel.
 */
export function cubeSettingItems(c: Cube, who: string): Item[] {
  const items: Item[] = [];
  const text = (key: string, args: Record<string, string>) => (who ? t("problem." + key, { cube: who, ...args }) : t("problem." + key + "Own", args));
  for (const f of c.proxy_failing || []) items.push({ kind: "cog", icon: "icon-cog", sign: "cog", tone: "warn", text: text("proxy", { addr: f.addr }) });
  if ((c.file_differs || []).length) items.push({ kind: "cog", icon: "icon-cog", sign: "cog", tone: "warn", text: text("file", {}) });
  if (c.found_elsewhere) items.push({ kind: "cog", icon: "icon-cog", sign: "cog", tone: "warn", text: text("address", { addr: c.found_elsewhere.address }) });
  return items;
}

/**
 * cubeEntry is a Cube's problems as an entry of the problem list: the
 * Cube as the heading, the cube before its name and its network sign
 * after it (green where only its devices fail), its link's badge where it
 * is not connected; with settings its settings' warnings (for one who
 * may change them); with own (its panel's pill, whose list says the link
 * in its first row, CubeLink) no sign and no badge of the link; the
 * unsaved changes of its settings form and of its
 * rooms' forms, each the disk that opens the form, its text naming it,
 * and its devices with a problem under it, "Room › Device", with their
 * badges; a window open briefly is a state, not a problem, listed with
 * windows alone (the home page's cards, whose head shows the Cube's open
 * windows as a tile's head does).
 */
export function cubeEntry(c: Cube, { settings, own, windows }: { settings?: boolean; own?: boolean; windows?: boolean } = {}): Entry {
  const st = linkSign(c);
  const items: Item[] = st === "ok" || own ? [] : [{ kind: "net", icon: "icon-net", sign: "net", tone: st === "bad" ? "bad" : "warn", text: linkWord(c) }];
  if (settings) items.push(...cubeSettingItems(c, ""));
  items.push(...unsavedItems(cubeFormKey(c.serial)), ...unsavedItems(roomFormKey(c.serial)));
  const subs = (c.problems || []).map((d) =>
    deviceEntry(d, deviceProblems(d, true).filter((it) => windows || it.tone !== "fill-open"), [d.room, deviceName(d)].filter(Boolean).join(" › ")));
  return { cube: c.serial, icon: "icon-cube3d", tail: own ? undefined : <CubeSign c={c} />, title: c.name || c.serial, sub: c.name ? c.serial : "", items, subs };
}

/** The kinds of problems a Cube's label names, in the order it names them; factor, the person's own, in the header's pile alone. */
const KINDS = ["factor", "net", "radio", "battery", "clock", "window", "cog", "unsaved"];

/**
 * problemsLabelOf names the kinds of problems among entries, for a screen
 * reader and the tooltip (kindsLabel), "nothing wrong" where there is
 * none, and the Cubes found where an entry is the found ones' (info).
 */
export function problemsLabelOf(entries: Entry[]): string {
  const head = kindsLabel(entries.flatMap(entryItems), KINDS) || t("problem.none");
  const found = entries.some((e) => e.info) && state.found.length ? tn("found.pill", state.found.length) : "";
  return [head, found].filter(Boolean).join(" · ");
}
