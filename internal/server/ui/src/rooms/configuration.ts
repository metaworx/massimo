// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/configuration.ts
 *
 * What a room's configuration keeps and sends (Config.tsx): per room of
 * its Cube, live, the tab shown, the room's configuration and week
 * programme as loaded with the programme's tag, the result line and the
 * write under way, the tab and the Copy tab's choice kept across a close;
 * which of its tabs the room and the user can open;
 * its opening, which loads both, and its closing, which keeps every
 * form's edit (each tab but Copy, a command, a form of its own,
 * shared/forms.ts, by cfgFormKey); a tab's form opened from
 * anywhere with the focus in it; and the writes of its
 * tabs, line for line as config.js sent them: the room's name, its
 * temperatures and radiator settings, a device's name, room, offset and
 * display, a device removed from the Cube, the week programme with its
 * tag, the thermostats' programmes made to match it, and the copy to
 * other rooms. One write runs at a time, so that a double click sends one
 * radio command.
 */

import { signal } from "@preact/signals";
import type { Budget, Device, DeviceResult, ProgramWithTag, RoomConfig } from "../api";
import type { Outcome } from "../shared/action";
import { focusForm, hasChanges, useForm, type Form, type FormName } from "../shared/forms";
import { liveMap } from "../shared/live";
import { byteLength, NAME_BYTES } from "../shared/name";
import type { Labels } from "../shared/names";
import { session, stillSession } from "../shared/session";
import { removeFromCube } from "./send";
import { roomKey, roomRoute, roomScope, roomView, inApartment } from "./route";
import { cfgFormKey, openRoom, roomOf } from "./store";
import { can } from "../shared/me";

/** The common fields of a room's configuration on the Temperatures tab, as GET and PUT /rooms/{id}/config have them, in the order they are sent. */
export const TEMP_FIELDS = ["comfort_temp", "eco_temp", "window_open_temp", "window_open_minutes", "max_setpoint", "min_setpoint"] as const;

/** The radiator thermostats' fields on the Devices tab, in the order they are sent. */
export const VALVE_FIELDS = ["boost_minutes", "boost_valve_pct", "decalc_day", "decalc_hour", "max_valve_pct", "valve_offset_pct"] as const;

/** A field of the room's configuration that the tabs edit. */
export type ConfigField = (typeof TEMP_FIELDS)[number] | (typeof VALVE_FIELDS)[number];

/** The result line under a tab, with reload where the programme changed elsewhere and Load the current programme follows it. */
export type ConfigResult = Outcome & { reload?: boolean };

/**
 * A week programme as the configuration keeps it: the editor's model
 * (MassimoWeekProgram.model) and the tag it was loaded with, which its
 * write sends back; replace where it was loaded again on the user's word
 * (Load the current programme), in place of the one edited; differing are
 * the days on which the room's reporting thermostats have different
 * programmes (differing_days).
 */
export interface Programme {
  model: WeekModel;
  etag: string;
  replace?: boolean;
  differing: string[];
}

/** programmeOf is a programme as GET /rooms/{id}/program gives it, as the configuration keeps it; null gives every day 17 °C, as config.js had it. */
function programmeOf(prog: ProgramWithTag | null, replace?: boolean): Programme {
  return { model: MassimoWeekProgram.model(prog), etag: (prog && prog.etag) || "", replace, differing: prog?.differing_days || [] };
}

/** What a room's configuration keeps, live. */
export interface ConfigState {
  /** The tab shown, room, temps, devices, program or copy, kept across a close. */
  tab: string;
  /** Its loads are under way. */
  loading: boolean;
  /** Why it could not be loaded, "" while it could. */
  error: string;
  /** The room's configuration as loaded, and as the writes since changed it. */
  cfg: RoomConfig | null;
  /** The week programme as loaded, with its tag; null before, and where its read failed (programError). */
  program: Programme | null;
  /** Why the programme could not be read, "" while it could; then it is neither copied nor sent. */
  programError: string;
  /** The result line of the last write. */
  result: ConfigResult | null;
  /** The Copy tab's choice, a command's and no settings form: the rooms chosen by their ids, and which settings, kept across a close. */
  copyRooms: string[];
  copyWhat: string[];
  /** The key of the write under way, null while none runs. */
  sending: string | null;
  /** Counts the loads, so that an answer to an earlier one is dropped. */
  seq: number;
}

/** What each room's configuration keeps, by its Cube and its id. */
const configs = liveMap<ConfigState>(() => ({
  tab: "",
  loading: false,
  error: "",
  cfg: null,
  program: null,
  programError: "",
  result: null,
  copyRooms: [],
  copyWhat: ["temps", "radiator"],
  sending: null,
  seq: 0,
}));

/** configOf is what the room's configuration keeps, by its key (roomKey), in an apartment's view under its Cube too (roomScope). */
export function configOf(room: PageRoom): ConfigState {
  return configs.of(inApartment(room) ? roomScope(room) + ":" + roomKey(room) : roomKey(room));
}

/** The tabs an apartment's view leaves out: the apartment has routes for the configuration's temperatures and the week programme alone (docs/api-v1.md, "The apartment's view"). */
const APARTMENT_OFF = ["room", "devices", "copy"];

/** tabHidden says whether a room's configuration has no such tab at all: the room of an apartment's view has the Temperatures and the Week programme. */
export function tabHidden(room: PageRoom, tab: string): boolean {
  return inApartment(room) && APARTMENT_OFF.includes(tab);
}

/** The configuration's tabs in their order, each with the names of its settings forms (cfgFormKey), those under one included; Copy, a command, has none. */
const TAB_FORMS: Record<string, string[]> = { room: ["room"], temps: ["temps"], devices: ["valves", "device"], program: ["program"], copy: [] };

/**
 * tabOff says whether the room cannot use a tab (AP Dropdowns v1.0, Block
 * 1, D1-A, D2-A): in a room without an RT or WT, Temperatures, Week
 * programme and Copy, and in a room without any device Devices too, which
 * can add none; never Room, a rename, and never a tab that holds changes
 * not saved, so that they can be reset (its Send off meanwhile).
 */
export function tabOff(room: PageRoom, tab: string): boolean {
  if (tab === "room" || roomThermostat(room) || (tab === "devices" && room.devices.length > 0)) return false;
  const serial = roomScope(room);
  return !TAB_FORMS[tab].some((form) => hasChanges(cfgFormKey(serial, room.id, form)));
}

/**
 * shownTab is the tab a configuration shows that is on tab: tab where the
 * room can use it and the user may open it, else the first that can be,
 * "" where none can (a room without any device, for a role that may not
 * rename). The Room tab is a rename, which the role may not do.
 */
export function shownTab(room: PageRoom, tab: string): string {
  const open = (k: string) => k in TAB_FORMS && !tabHidden(room, k) && (k !== "room" || can("rename")) && !tabOff(room, k);
  return open(tab) ? tab : Object.keys(TAB_FORMS).find(open) || "";
}

/**
 * openConfig opens the room's configuration on tab, else on the tab it
 * was on when it closed where it can still be used, else on the first
 * that can (shownTab),
 * the device list closed (one of the two at a time) and the tile's menus
 * (el) closed, and loads the room's configuration and its week programme.
 */
export async function openConfig(room: PageRoom, el: HTMLElement | null, tab?: string): Promise<void> {
  closeMenu(el);
  const ui = roomUI(room);
  ui.open = false;
  const cs = configOf(room);
  cs.tab = tab || shownTab(room, cs.tab);
  cs.loading = true;
  cs.error = "";
  cs.programError = "";
  cs.result = null;
  cs.sending = null;
  const seq = ++cs.seq;
  const n = session();
  ui.config = true;
  try {
    let programError = "";
    const [cfg, prog] = await Promise.all([
      api<RoomConfig>("GET", roomRoute(room) + "/config"),
      api<ProgramWithTag>("GET", roomRoute(room) + "/program").catch((e: Error & { code?: string }) => {
        // a room with no thermostat has no programme: every day 17 °C as before; any other failure, a 404 of an unplaced thermostat too, is no programme at all
        if (e.code !== "room_no_thermostat") programError = e.message;
        return null;
      }),
    ]);
    if (seq !== cs.seq || !stillSession(n)) return; // a later opening's, or an answer after a sign-out
    cs.cfg = cfg;
    cs.programError = programError;
    if (programError) cs.copyWhat = cs.copyWhat.filter((w) => w !== "program"); // a choice kept from before: the Copy tab's error line says why it is gone
    cs.program = programError ? null : programmeOf(prog); // its tag sent back with the write (docs/api-v1.md, "The programme's tag")
  } catch (e) {
    if (seq !== cs.seq || !stillSession(n)) return;
    cs.error = (e as Error).message;
  } finally {
    if (seq === cs.seq) cs.loading = false;
  }
}

/** closeConfig closes the room's configuration; what is typed in its tabs stays, each in its form. */
export function closeConfig(room: PageRoom): void {
  roomUI(room).config = false;
}

/**
 * openForm shows a form of a room's configuration and puts the focus into
 * it, from any page (openRoom): the configuration opened on tab, or shown
 * on it where it is open, its week programme then loaded again for the
 * programme's tab, and the focus put into the form of key (focusForm)
 * once it is drawn.
 */
export function openForm(view: string, key: string, tab: string, form: string): void {
  openRoom(view, key, (room) => {
    if (roomUI(room).config) {
      const cs = configOf(room);
      cs.tab = tab;
      if (tab === "program") void loadProgram(room, cs);
    } else void openConfig(room, null, tab);
    focusForm(form);
  });
}

/**
 * useConfigForm is a form of the room's configuration (useForm) by its
 * key, cfgFormKey of form, on tab, named name in a problem list's item,
 * whose click opens it from anywhere (openForm), in the view the room was
 * drawn in, taken when it is drawn: the Cube, or the apartment, is chosen
 * again where another is shown by then.
 */
export function useConfigForm(room: PageRoom, form: string, tab: string, name: FormName): Form {
  const view = roomView(room);
  const key = cfgFormKey(roomScope(room), room.id, form);
  return useForm({ key, name, open: () => openForm(view, roomKey(room), tab, key) });
}

/** cancelOf is a form's Cancel: its changes reset, the configuration closed. */
export function cancelOf(form: Form, room: PageRoom): () => void {
  return () => {
    form.reset();
    closeConfig(room);
  };
}

/** saving runs fn, a form's write, as the form's save (useForm), and resolves to whether it was taken, for a question that waits for it. */
export function saving(form: Form, fn: () => Promise<boolean>): Promise<boolean> {
  let done = Promise.resolve(false);
  form.save(() => (done = fn()));
  return done;
}

/**
 * say sets the result line under the tab; state marks what is no result, a
 * write under way or a state of the tab, whose line has no × and no time;
 * reload that Load the current programme follows it.
 */
function say(cs: ConfigState, text: string, ok: boolean, { reload, state }: { reload?: boolean; state?: boolean } = {}): void {
  cs.result = { text, ok, reload, state };
}

/**
 * configWrite runs fn, a write of the configuration, as key: every Send
 * of the configuration is off meanwhile, key's turning, and a write asked
 * for while one runs sends nothing and resolves to false.
 */
export async function configWrite(cs: ConfigState, key: string, fn: () => Promise<boolean>): Promise<boolean> {
  if (cs.sending) return false;
  cs.sending = key;
  try {
    return await fn();
  } finally {
    cs.sending = null;
  }
}

/** stored is a field of the room's configuration as loaded, as a number field's text. */
export function stored(cs: ConfigState, f: ConfigField): string {
  const v = cs.cfg ? cs.cfg[f] : undefined;
  return v === undefined || v === null ? "" : String(v);
}

/**
 * changedFields is the body of a room config write: the fields whose
 * draft differs from the configuration as loaded, in the order of
 * fields; an emptied field is left out, the day of descaling sent as its
 * word, the others as numbers.
 */
export function changedFields(cs: ConfigState, fields: readonly ConfigField[], drafts: Partial<Record<ConfigField, { value: string }>>): Record<string, unknown> {
  const body: Record<string, unknown> = {};
  for (const f of fields) {
    const d = drafts[f];
    if (!d || d.value.trim() === "") continue;
    const was = cs.cfg ? cs.cfg[f] : undefined;
    if (f === "decalc_day") {
      if (d.value !== String(was)) body[f] = d.value;
    } else if (Number(d.value) !== Number(was)) {
      body[f] = Number(d.value);
    }
  }
  return body;
}

/** The state of a tab's Send while the configuration writes: busy where key's write runs, off where another's does. */
export function sending(cs: ConfigState, key: string): { busy: boolean; other: boolean } {
  return { busy: cs.sending === key, other: !!cs.sending && cs.sending !== key };
}

/** sourceName is the name of the thermostat a room's values come from, by its radio address, else the address. */
export function sourceName(cfg: RoomConfig | null, src: string | undefined): string {
  if (!src) return "";
  const dev = (cfg?.devices || []).find((d) => d.rf_address === src);
  return dev && dev.name ? dev.name : src;
}

/** A write's answer as far as the configuration reads it: whether every device took it, per device how, the radio's budget, and for the programme its new tag. */
interface Answer {
  ok?: boolean;
  discarded?: boolean;
  /** A move answered "new" that went through without starting its life (device_life_not_started) */
  life_error?: { code?: string; error?: string; params?: Record<string, unknown> };
  confirmation?: string;
  etag?: string;
  devices?: DeviceResult[];
  budget?: Partial<Budget>;
}

/** deviceResults are the lines of a room config write's answer: whether every device took it, then per device. */
function deviceResults(label: string, res: Answer | null, cube: string): string {
  const lines = [t(res && res.ok ? "result.ok" : "cfg.notAll", { label })];
  for (const d of (res && res.devices) || []) {
    const name = deviceName(d as Device);
    if (d.ok) lines.push(t("cfg.devOk", { name }));
    else if (d.discarded) lines.push(t("cfg.devDiscarded", { name }));
    else lines.push(t("cfg.devFailed", { name, error: refusalText(d, cube, t("cfg.failed")) }));
  }
  if (res && res.budget) lines.push(t("cfg.budgetLine", { duty: res.budget.duty_cycle_pct ?? "", slots: res.budget.free_memory_slots ?? "" }));
  return lines.join("\n");
}

/**
 * sendLabels writes the changed rows of a name field's translations after
 * the name (shared/names.tsx), saying how it went in the result line, under
 * what the write before it said where after is true; it resolves to
 * whether all are written, also where none changed.
 */
export async function sendLabels(cs: ConfigState, labels: Labels, after = false): Promise<boolean> {
  const r = await labels.save();
  if (!r) return true;
  if (r.text) {
    const was = after ? cs.result : null;
    say(cs, [was?.text, r.text].filter(Boolean).join("\n"), r.ok && was?.ok !== false);
  }
  return r.ok;
}

/**
 * sendRoomName renames the room (PUT /rooms/{id}) and loads the rooms
 * again; it resolves to whether the name was taken, also where it is the
 * room's already.
 */
export async function sendRoomName(room: PageRoom, cs: ConfigState, typed: string): Promise<boolean> {
  const name = typed.trim();
  if (!name) {
    say(cs, t("cfg.nameRequired"), false);
    return false;
  }
  if (byteLength(name) > NAME_BYTES) {
    say(cs, t("cfg.nameTooLong", { n: NAME_BYTES }), false);
    return false;
  }
  if (name === (room.stored_name ?? room.name)) {
    say(cs, t("cfg.nameUnchanged"), true);
    return true;
  }
  say(cs, t("cfg.renaming"), true, { state: true });
  const n = session();
  try {
    await api("PUT", roomPath(room.cubeSerial, room.id), { name });
    if (!stillSession(n)) return false; // an answer after a sign-out says nothing
    say(cs, t("cfg.renamed", { name }), true);
    await loadRooms(room.cubeSerial).catch(() => {}); // renamed all the same, whether or not the Cube's read works
    return true;
  } catch (e) {
    if (!stillSession(n)) return false;
    say(cs, t("cfg.renameFailed", { error: (e as Error).message }), false);
    return false;
  }
}

/**
 * sendRoomConfig writes body, the fields that differ from the room's
 * configuration as loaded (PUT /rooms/{id}/config), which then counts
 * them as loaded where every device took them; label names it in the
 * result line. It resolves to whether every device took it: one that was
 * discarded or failed in part is a failed save, and the configuration
 * keeps what it had, since the answer does not say what each device
 * stores.
 */
export async function sendRoomConfig(room: PageRoom, cs: ConfigState, body: Record<string, unknown>, label: string): Promise<boolean> {
  if (Object.keys(body).length === 0) {
    say(cs, t("cfg.nothingChanged", { label }), true);
    return true;
  }
  say(cs, t("result.waiting", { label }), true, { state: true });
  const n = session();
  let ok = false;
  try {
    const res = await api<Answer | null>("PUT", roomRoute(room) + "/config", body);
    if (!stillSession(n)) return false; // an answer after a sign-out says nothing
    ok = !!(res && res.ok);
    say(cs, deviceResults(label, res, room.cubeSerial), ok);
    if (ok && cs.cfg) cs.cfg = { ...cs.cfg, ...body };
    forgetDetails();
  } catch (e) {
    if (!stillSession(n)) return false;
    say(cs, errorText(label, e as Error), false);
  }
  loadCubes().catch(() => {});
  return ok;
}

/** What a device's Send writes: meta, the name and the room (room_name for a new one, in place of room_id), through PUT /devices/{rf}; cfg, the offset and the display, through its config. */
export interface DeviceChanges {
  meta: { name?: string; room_id?: number; room_name?: string; copy?: boolean; life?: "new" };
  cfg: { temp_offset?: number; display_actual?: boolean };
}

/**
 * sendDevice writes what changed on a device of the room (changes), its
 * config first, then its name and its room; a move to another room is
 * asked first (moveConfirmed), and where the role may not configure it
 * moves without the room's settings. It resolves to whether all of it was
 * taken; a config the Cube discarded is not counted as stored. After a
 * change of the name or the room the rooms load again.
 */
export async function sendDevice(room: PageRoom, cs: ConfigState, d: Device, changes: DeviceChanges): Promise<boolean> {
  const label = deviceName(d);
  const { meta, cfg } = changes;
  if (meta.name !== undefined && byteLength(meta.name) > NAME_BYTES) {
    say(cs, t("cfg.devNameTooLong", { name: label, n: NAME_BYTES }), false);
    return false;
  }
  if (meta.room_id !== undefined && !can("configure")) meta.copy = false; // the copy of the room's settings needs configure
  if (Object.keys(meta).length === 0 && Object.keys(cfg).length === 0) {
    say(cs, t("cfg.nothingChanged", { label }), true);
    return true;
  }
  say(cs, t("result.waiting", { label }), true, { state: true });
  const n = session();
  const lines: string[] = [];
  let ok = true;
  try {
    if (Object.keys(cfg).length) {
      const res = await api<Answer | null>("PUT", devicePath(room.cubeSerial, d) + "/config", cfg);
      if (!stillSession(n)) return false; // an answer after a sign-out: nothing written of it, and no second request
      lines.push(resultText(t("cfg.devSettings", { name: label }), res));
      if (res && res.discarded) ok = false;
      else if (cs.cfg) {
        const devices = (cs.cfg.devices || []).map((x) => (x.rf_address === d.rf_address ? { ...x, ...cfg } : x));
        cs.cfg = { ...cs.cfg, devices };
      }
      forgetDetails();
    }
    if (Object.keys(meta).length) {
      const res = await api<Answer | null>("PUT", devicePath(room.cubeSerial, d), meta);
      const done = meta.room_name !== undefined ? t("cfg.devMovedNew", { name: label, room: meta.room_name })
        : t(meta.room_id !== undefined ? "cfg.devMoved" : "cfg.devRenamed", { name: label });
      lines.push(res && res.budget ? t("cfg.dutySuffix", { text: done, duty: res.budget.duty_cycle_pct ?? "" }) : done);
      if (res && res.confirmation === "pending") lines.push(t("result.structurePending"));
      if (res?.life_error) {
        // the move went through, its new life was not started: its text says why, and the form offers it again, without a second move
        lines.push(refusalText(res.life_error, room.cubeSerial));
        // only where the store did not take it can a second try do what the first did not: the other reasons (it stayed, its life ended or waits for an answer) are settled by what is there
        if ((res.life_error.params as { reason?: string } | undefined)?.reason === "store") {
          // the life it has now, which a new life or an end of it makes another: the offer goes with it
          const life = (await deviceDetail(room.cubeSerial, d).catch(() => undefined))?.life?.uuid || "";
          // a sign-out meanwhile takes the offer with it: it is not carried into the next session
          if (stillSession(n)) lifeRetry.value = { ...lifeRetry.value, [lifeKey(room.cubeSerial, d)]: { session: n, life } };
          lines.push(t("life.retryHint", { device: label, room: roomOfCube(room.cubeSerial, meta.room_id ?? 0)?.name || String(meta.room_id) }));
        }
        ok = false;
      }
    }
  } catch (e) {
    lines.push(errorText(label, e as Error));
    ok = false;
  }
  if (!stillSession(n)) return false; // an answer after a sign-out says nothing and reloads nothing
  say(cs, lines.join("\n"), ok);
  if (Object.keys(meta).length) {
    // a failed reload is no failed save: sent again, a new room's name would make a second room
    await loadRooms(room.cubeSerial).catch(() => {});
    if (!stillSession(n)) return false;
    const again = roomOf(roomView(room), roomKey(room));
    if (again && roomUI(again).config) cs.tab = "devices";
  }
  loadCubes().catch(() => {});
  return ok;
}

/** lifeKey is the key of a device's wish for a new life, by its Cube, the one its room is on whichever is chosen by then, and its radio address. */
function lifeKey(cube: string, d: Device): string {
  return cube + "|" + d.rf_address;
}

/**
 * lifeRetry holds the devices whose move answered "new" went through
 * without starting the new life (life_error), by lifeKey, with the
 * session it was in and the uuid of the life that moved: the Devices tab
 * then offers to start it (AP Apartments v1.4, Block 3, S2), once, until
 * it has been started, the device has another life or none (a new life
 * started by another, a replacement, a removal: lifeChanged), or the user
 * has signed out.
 */
export const lifeRetry = signal<Record<string, { session: number; life: string }>>({});

/** lifeAsked says whether a device's tab offers to start its new life: not once its life, as the page knows it, is another than the one that moved. */
export function lifeAsked(cube: string, d: Device): boolean {
  const e = lifeRetry.value[lifeKey(cube, d)];
  if (e === undefined || !stillSession(e.session)) return false;
  const known = state.details[devicePath(cube, d)];
  return !known || (!!known.life && (!e.life || known.life.uuid === e.life));
}

/** lifeForgotten takes the offer to start the new life of d away. */
function lifeForgotten(cube: string, d: Device): void {
  const left = { ...lifeRetry.value };
  delete left[lifeKey(cube, d)];
  lifeRetry.value = left;
}

/**
 * lifeChanged reads the device's life, where the tab offers its new life,
 * and takes the offer away once the device has no life, or another than
 * the one that moved: a new life started elsewhere, a replacement, a
 * removal and a re-pairing.
 */
export async function lifeChanged(cube: string, d: Device): Promise<void> {
  const e = lifeRetry.value[lifeKey(cube, d)];
  if (e === undefined || !stillSession(e.session)) return;
  const n = session();
  let life: string | undefined;
  try {
    life = (await deviceDetail(cube, d)).life?.uuid;
  } catch {
    return; // not read: what is offered stays
  }
  if (!stillSession(n)) return;
  if (!life || (e.life && life !== e.life)) lifeForgotten(cube, d);
}

/**
 * startNewLife starts the new life of a device that moved: POST
 * …/devices/{rf}/life {"new": true}, which ends its life in the room the
 * failed move left and starts the next in the room it went into, where the
 * server still remembers that move (D49-A); the offer goes once it is
 * taken, and the rooms load again. It resolves to whether it was taken.
 */
export async function startNewLife(room: PageRoom, cs: ConfigState, d: Device): Promise<boolean> {
  const label = deviceName(d);
  say(cs, t("result.waiting", { label }), true, { state: true });
  const n = session();
  try {
    await api("POST", devicePath(room.cubeSerial, d) + "/life", { new: true });
  } catch (e) {
    if (!stillSession(n)) return false;
    const answered = (e as { status?: number; code?: string }).code === "device_life_answered";
    if ((e as { status?: number }).status === 409) {
      // refused as answered: the life changed since, a second try would be refused again, so the offer goes
      lifeForgotten(room.cubeSerial, d);
    }
    forgetDetails();
    // the server no longer knows the move that failed (it restarted, or the device moved since): the way out is said in its own words
    say(cs, answered ? t("life.retryGone", { device: label }) : errorText(label, e as Error), false);
    return false;
  }
  if (!stillSession(n)) return false;
  forgetDetails();
  lifeForgotten(room.cubeSerial, d);
  await loadRooms(roomView(room));
  if (!stillSession(n)) return false;
  say(cs, t("life.started", { device: label }), true);
  const again = roomOf(roomView(room), roomKey(room));
  if (again && roomUI(again).config) cs.tab = "devices";
  return true;
}

/**
 * removeDevice removes a device of the room from the Cube (removeFromCube
 * of rooms/send.ts), which loads the rooms again, and says how it went on
 * the Devices tab, or on the tile where the configuration closed
 * meanwhile.
 */
export async function removeDevice(room: PageRoom, cs: ConfigState, d: Device): Promise<boolean> {
  say(cs, t("device.removing", { device: deviceName(d) }), true, { state: true });
  const n = session();
  const at = tileAt(room);
  const res = await removeFromCube(room.cubeSerial, d);
  if (!res || !stillSession(n)) return false; // an answer after a sign-out says nothing
  const again = roomOf(roomView(room), roomKey(room));
  if (!again || !roomUI(again).config) {
    showTileResult(at, res.text, res.ok);
    return res.ok;
  }
  cs.tab = "devices";
  say(cs, res.text, res.ok);
  return res.ok;
}

/** dayShort is a weekday's short name in the page's language. */
function dayShort(day: string): string {
  return t("dayShort." + day);
}

/**
 * sendProgram writes the days of the programme edited that differ from
 * the one loaded, naming its tag (If-Match); once the Cube took them they
 * count as loaded, the tag is the answer's, and it is the configuration's
 * programme as stored from then on (cs.program). A programme changed
 * elsewhere since it was loaded, or a write still on its way, sends
 * nothing (412): the edits stay, and the result line offers to load it as
 * it is now. It resolves to whether the days were taken.
 */
export async function sendProgram(room: PageRoom, cs: ConfigState, edited: Programme): Promise<boolean> {
  const W = MassimoWeekProgram;
  const p = edited.model;
  const body: Record<string, { temp: number; until: string }[]> = {};
  for (const day of W.dirtyDays(p)) {
    W.sortPoints(p.days[day]); // a time typed may not have been left yet
    const err = W.validateDay(p.days[day], t);
    if (err) {
      say(cs, t("prog.dayError", { day: dayShort(day), error: err }), false);
      return false;
    }
    body[day] = W.copyPoints(p.days[day]);
  }
  if (Object.keys(body).length === 0) {
    say(cs, t("prog.nothing"), true);
    return true;
  }
  const label = t("prog.label", { days: Object.keys(body).map(dayShort).join(", ") });
  say(cs, t("result.waiting", { label }), true, { state: true });
  const n = session();
  let ok = false;
  try {
    const tag = edited.etag;
    const res = await api<Answer | null>("PUT", roomRoute(room) + "/program", body, tag ? { "If-Match": '"' + tag + '"' } : undefined);
    if (!stillSession(n)) return false; // an answer after a sign-out says nothing
    ok = !(res && res.discarded);
    if (ok) for (const d of Object.keys(body)) p.orig[d] = W.copyPoints(body[d]);
    if (res && res.etag) edited.etag = res.etag;
    if (ok) {
      // the programme sent is the one stored now: the Copy tab copies it,
      // and a programme loaded before it at an opening no longer counts
      edited.replace = undefined;
      cs.program = edited;
    }
    say(cs, resultText(label, res), ok);
    forgetDetails();
    if (ok) await loadDiffering(room, cs);
  } catch (e) {
    if (!stillSession(n)) return false;
    if ((e as { status?: number }).status === 412) {
      // Changed elsewhere since it was loaded, or a write still on its
      // way: nothing was sent; the edits stay until the reload.
      say(cs, t("prog.outdated"), false, { reload: true, state: true });
      return false;
    }
    say(cs, errorText(label, e as Error), false);
  }
  loadCubes().catch(() => {});
  return ok;
}

/** reloadProgram loads the room's programme as it is now, with its tag, in place of the one edited. */
export async function reloadProgram(room: PageRoom, cs: ConfigState): Promise<void> {
  const n = session();
  try {
    const prog = await api<ProgramWithTag>("GET", roomRoute(room) + "/program");
    if (!stillSession(n)) return; // an answer after a sign-out: nothing of it for the next user
    cs.program = programmeOf(prog, true);
    cs.programError = "";
    say(cs, t("prog.reloaded"), true);
  } catch (e) {
    if (!stillSession(n)) return;
    say(cs, (e as Error).message, false, { state: true }); // a load that failed, no result
  }
}

/**
 * loadProgram loads the room's programme again for a configuration open
 * already, in place of the one loaded, the day edited kept; an edit of the
 * old one stays in the editor (Config.tsx kept). It says nothing, and
 * where the read fails what is loaded stays.
 */
async function loadProgram(room: PageRoom, cs: ConfigState): Promise<void> {
  const n = session();
  const seq = cs.seq;
  try {
    const prog = await api<ProgramWithTag>("GET", roomRoute(room) + "/program");
    if (!stillSession(n) || seq !== cs.seq) return; // after a sign-out, or a later opening's
    const next = programmeOf(prog);
    if (cs.program) MassimoWeekProgram.selectDay(next.model, cs.program.model.day);
    cs.program = next;
    cs.programError = "";
  } catch {
    // what is shown stays, and its tag refuses a write it is too old for
  }
}

/**
 * loadDiffering reads the programme again after a write and takes from it
 * only the days on which the thermostats differ: the programme kept stays
 * the one sent, with the write's tag, which the Copy tab copies. It says
 * nothing, and where the read fails what is known stays.
 */
async function loadDiffering(room: PageRoom, cs: ConfigState): Promise<void> {
  const n = session();
  const seq = cs.seq;
  try {
    const prog = await api<ProgramWithTag>("GET", roomRoute(room) + "/program");
    if (!stillSession(n) || seq !== cs.seq || !cs.program) return; // after a sign-out, or a later opening's
    cs.program = { ...cs.program, replace: undefined, differing: prog.differing_days || [] };
  } catch {
    // the notice stays as it was
  }
}

/**
 * matchProgram makes the room's thermostats run the programme shown
 * (Make them match): it writes to the room the days on which they differ
 * (differing), naming the tag of the programme shown (If-Match), and reads
 * what differs then, as a Send does. A programme changed since it was
 * loaded sends nothing (412); the temperatures are no part of it. Where
 * another Cube is shown by the answer, the page's message line says it
 * too (showTileResult). It resolves to whether the days were taken.
 */
export async function matchProgram(room: PageRoom, cs: ConfigState, shown: Programme): Promise<boolean> {
  const W = MassimoWeekProgram;
  const body: Record<string, { temp: number; until: string }[]> = {};
  for (const day of shown.differing) body[day] = W.copyPoints(shown.model.orig[day]);
  const label = t("prog.label", { days: Object.keys(body).map(dayShort).join(", ") });
  say(cs, t("result.waiting", { label }), true, { state: true });
  const n = session();
  const at = tileAt(room);
  const said = (text: string, ok: boolean, how?: { reload?: boolean; state?: boolean }) => {
    say(cs, text, ok, how);
    if (!cubeShown(at.view)) showTileResult(at, text, ok);
  };
  try {
    const tag = shown.etag;
    const res = await api<Answer | null>("PUT", roomRoute(room) + "/program", body, tag ? { "If-Match": '"' + tag + '"' } : undefined);
    if (!stillSession(n)) return false; // an answer after a sign-out says nothing
    const ok = !(res && res.discarded);
    said(resultText(label, res), ok);
    forgetDetails();
    if (ok && res && res.etag) shown.etag = res.etag;
    if (ok) await loadDiffering(room, cs);
    loadCubes().catch(() => {});
    return ok;
  } catch (e) {
    if (!stillSession(n)) return false;
    if ((e as { status?: number }).status === 412) said(t("prog.outdated"), false, { reload: true, state: true });
    else said(errorText(label, e as Error), false);
    return false;
  }
}

/** What the Copy tab copies: the rooms by their ids, and which of the room's stored settings. */
export interface CopyChoice {
  rooms: number[];
  temps: boolean;
  program: boolean;
  radiator: boolean;
}

/**
 * sendCopy writes the stored settings of room to every room chosen of its
 * Cube, one room after another: the temperatures and the radiator settings in one
 * config write, the week programme as loaded as a second write. It
 * resolves to whether every room took all of it.
 */
export async function sendCopy(room: PageRoom, cs: ConfigState, k: CopyChoice): Promise<boolean> {
  const ids = k.rooms;
  if (ids.length === 0) {
    say(cs, t("copy.noRoom"), false);
    return false;
  }
  const program = k.program && cs.program;
  if (!k.temps && !k.radiator && !program) {
    say(cs, t("copy.noSetting"), false);
    return false;
  }
  const cfg = cs.cfg;
  if (!cfg || !cfg.source) {
    say(cs, t("copy.noSource"), false);
    return false;
  }
  const fields: ConfigField[] = [...(k.temps ? TEMP_FIELDS : []), ...(k.radiator ? VALVE_FIELDS : [])];
  const body: Record<string, unknown> = {};
  for (const f of fields) if (cfg[f] !== undefined && cfg[f] !== null) body[f] = cfg[f];
  const days = program ? MassimoWeekProgram.copyDays(program.model.orig) : null;
  const n = session();
  const lines: string[] = [];
  const failures: string[] = [];
  let allOk = true;
  // the Cube and its rooms' names taken before the first write: another Cube may be shown by the next
  const { cube, cubeName: named } = tileAt(room);
  const names = new Map(roomsOfCube(cube).map((r) => [r.id, r.name]));
  for (const id of ids) {
    if (!stillSession(n)) return false; // signed out meanwhile: the next rooms are not written, nothing is said
    const name = names.get(id) || String(id);
    say(cs, lines.concat([t("copy.sending", { room: name })]).join("\n"), allOk, { state: true });
    const parts: string[] = [];
    let ok = true;
    try {
      if (Object.keys(body).length) {
        const res = await api<Answer | null>("PUT", roomPath(cube, id) + "/config", body);
        if (!stillSession(n)) return false; // an answer after a sign-out: no programme's write after it
        parts.push(t(res && res.ok ? "copy.settingsOk" : "copy.settingsPartial"));
        if (!(res && res.ok)) ok = false;
      }
      if (days) {
        const pr = await api<Answer | null>("PUT", roomPath(cube, id) + "/program", days);
        parts.push(t(pr && pr.discarded ? "copy.programDiscarded" : "copy.programOk"));
        if (pr && pr.discarded) ok = false;
      }
      lines.push(t("copy.roomResult", { room: name, parts: parts.join(", ") }));
    } catch (e) {
      lines.push(t("copy.roomResult", { room: name, parts: parts.concat([(e as Error).message]).join(", ") }));
      ok = false;
    }
    if (!ok) {
      allOk = false;
      failures.push(lines[lines.length - 1]);
    }
  }
  if (!stillSession(n)) return false;
  forgetDetails();
  say(cs, lines.join("\n"), allOk);
  // the tile's result is gone with its Cube: the failures, or all of it, go to the message line
  if (!cubeShown(cube)) {
    const elsewhere = (line: string) => t("result.elsewhereCube", { cube: named, text: line });
    if (allOk) sayElsewhere(lines.map(elsewhere).join("\n"), true);
    else for (const line of failures) sayElsewhere(elsewhere(line), false);
  }
  loadCubes().catch(() => {});
  return allOk;
}
