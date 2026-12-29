// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/put.tsx
 *
 * The form that puts a device that is in no room into one (the capability
 * structure), as a part: wherever such a device is shown, a device that
 * joined while the Cube pairs, or one of the devices without a room. Its
 * name (with rename), offered by default for the room chosen until one is
 * typed (D200-A), one too long for the Cube marked on its field and not
 * sent (D201); the room, one of the rooms given or a new one by its name
 * (RoomChoice), offered at once where there is no room, nothing to choose
 * and a line saying so, while the rooms are not read; and for a
 * thermostat put into a room that is, the switch that copies the room's
 * state and settings (with configure, which the copy needs as well), on by
 * default; then PUT …/devices/{rf} and its
 * outcome: the state the device took, or that the Cube did not take it
 * and whether it went to the room instead, and what of the settings was
 * copied, or why none (AP RoomMajority, Block 2).
 * What is typed, the request under way and the outcome are kept by the
 * caller (newPut), so that they outlive the form's being drawn again or
 * in another place.
 */

import { useEffect, useLayoutEffect, useRef } from "preact/hooks";
import type { Device, Room } from "../api";
import type { Outcome } from "./action";
import { ResultLine } from "./badge";
import { FormFooter, Switch, TextField } from "./field";
import { useLang } from "./lang";
import { live } from "./live";
import { byteLength, defaultDeviceName, NAME_BYTES } from "./name";
import { cubePath } from "./path";
import { NEW_ROOM, RoomChoice, type RoomChosen, roomChosen, roomValid } from "./roomchoice";
import { session, stillSession } from "./session";
import { fmtSetpoint } from "./setpoint";
import { can } from "./me";

/** What a form that puts a device into a room keeps: the name typed, the room and the copy chosen, its request under way, its outcome, and done once the device is in its room. */
export interface Put {
  /** The name typed; the one offered while typed is false. */
  name: string;
  typed: boolean;
  /** The room chosen, its id or NEW_ROOM; undefined for the first of the rooms. */
  room: string | undefined;
  /** The name typed for a new room. */
  newName: string;
  copy: boolean;
  busy: boolean;
  result: Outcome | null;
  done: boolean;
}

/** newPut is a form's state before anything is typed, live, for the caller to keep. */
export function newPut(): Put {
  return live<Put>({ name: "", typed: false, room: undefined, newName: "", copy: true, busy: false, result: null, done: false });
}

/** The device as the form reads it: its type, radio address and serial, a device of a Cube's list or one that joined. */
type Joined = { type: Device["type"]; rf_address: string; serial?: string; name?: string };

/** The state a copy gave the device, as PUT …/devices/{rf} names it: its mode, its setpoint (none for auto on the programme), a holiday's end. */
type CopiedState = { mode?: string; setpoint?: number; until?: string };

/** What a copy of the room's state and settings sent, as PUT …/devices/{rf} answers it; state_from "default" where the room had no state to give. */
type Copied = { state?: CopiedState; state_from?: string; days?: number; config_skipped?: string; mode_not_set?: boolean; room_mode?: boolean };

/** The answer of PUT …/devices/{rf}, as far as the form reads it: what of the room's state and settings was copied, the radio budget, a confirmation pending. */
type Answer = { copied?: Copied; budget?: { duty_cycle_pct?: number; free_memory_slots?: number }; confirmation?: string };

/** stateText words the state a copy's 0x40 carried: auto on the programme, auto with a setpoint until the next switch point, manual, a holiday. */
function stateText(s: CopiedState): string {
  const temp = s.setpoint === undefined ? "" : fmtSetpoint(s.setpoint);
  switch (s.mode) {
    case "manual":
      return t("put.stateManual", { temp });
    case "vacation":
      return t("put.stateVacation", { temp, until: fmtUntil(s.until) });
  }
  return s.setpoint === undefined ? t("put.stateAuto") : t("put.stateAutoTemp", { temp });
}

/** copiedText says what a copy did: the state the device took, the room's or, where the room had none, auto on the programme, or that the Cube did not take it and whether it went to the whole room instead (room_mode); then what of the settings was copied, or why none (config_skipped). */
function copiedText(c: Copied): string {
  const state = stateText(c.state || {});
  let mode = t("put.state", { state });
  if (c.state_from === "default") mode = c.mode_not_set ? t("put.modeNotSetDefault") : t("put.stateDefault");
  else if (c.mode_not_set) mode = c.room_mode ? t("put.roomMode", { state }) : t("put.modeNotSet", { state });
  let config = programmeText(c.days ?? 0);
  if (c.config_skipped === "no_valid_state") config = t("put.configSkipped.no_valid_state");
  else if (c.config_skipped) config = t("put.configSkipped.no_other_thermostat");
  return mode + " " + config;
}

/** programmeText says what a copy sent of the room's week programme, days being the days that differed from the device's own and were sent (CopyCommands): none where the device's already was the room's, so many with the rest already matching, or the whole of it. */
function programmeText(days: number): string {
  if (days <= 0) return t("put.copiedNone");
  if (days >= 7) return t("put.copiedAll");
  return tn("put.copiedDays", days);
}

/** offered is the name the form offers in room: the room's name, the device type's word in the page's language and the lowest free number (defaultDeviceName). */
function offered(dev: Joined, room: Pick<Room, "name" | "devices"> | undefined): string {
  if (!room) return "";
  return defaultDeviceName(room.name, typeName(dev.type), (room.devices || []).map((d) => d.name || ""));
}

/**
 * PutForm is the form for dev of the Cube serial: id is its fields' id's
 * beginning, rooms the Cube's rooms it offers (undefined while not read), put what it keeps
 * (newPut); reload loads what the request changed, before onDone, once
 * the device is in its room, or onFail, after a refusal; onCancel, where
 * given, is its Cancel, and focus puts the focus into its first field
 * when it comes.
 */
export function PutForm({ id, serial, dev, rooms, put, reload, onDone, onFail, onCancel, focus }: {
  id: string;
  serial: string;
  dev: Joined;
  rooms: Room[] | undefined;
  put: Put;
  reload: () => Promise<unknown>;
  onDone?: () => void;
  onFail?: () => void;
  onCancel?: () => void;
  focus?: boolean;
}) {
  useLang(); // its texts follow the page's language
  const nameRef = useRef<HTMLInputElement>(null);
  const formRef = useRef<HTMLFormElement>(null);
  // the focus in the first field, in the drawing that shows the form
  useLayoutEffect(() => {
    if (focus) formRef.current?.querySelector<HTMLElement>("input, select")?.focus();
  }, [focus]);
  // The room is pinned at the first drawing, the first of the rooms, and
  // again where the one chosen is gone: a reload that brings the rooms in
  // another order does not change it. A new room stays chosen.
  useEffect(() => {
    if (put.room !== NEW_ROOM && rooms?.length && !rooms.some((r) => String(r.id) === put.room)) put.room = String(rooms[0].id);
  }, [rooms, put.room, put]);
  const room = rooms?.find((r) => String(r.id) === put.room) || rooms?.[0];
  // no room to choose: a new one, once the rooms are read
  const choice = put.room === NEW_ROOM || (rooms && !room) ? NEW_ROOM : String(room?.id ?? "");
  const isNew = choice === NEW_ROOM;
  const newName = put.newName.trim();
  const valid = choice !== "" && roomValid(choice, put.newName);
  // the room the name is offered for: a new one once it has a name
  const into = !isNew ? room : newName ? { name: newName, devices: [] } : undefined;
  const name = put.typed ? put.name : offered(dev, into);
  const long = byteLength(name.trim()) > NAME_BYTES;
  const thermostat = isThermostat(dev as Device);
  const submit = async (ev: Event) => {
    ev.preventDefault();
    if (put.busy || !valid) return;
    // Without rename the field is hidden: the server names the device by
    // its default.
    const nm = can("rename") ? name.trim() : "";
    const label = nm || deviceName(dev as Device);
    const body: RoomChosen & { copy?: boolean; name?: string } = roomChosen(choice, put.newName);
    const roomName = isNew ? newName : room?.name || "";
    if (thermostat && !isNew) body.copy = can("configure") && put.copy;
    if (nm) {
      if (long) {
        nameRef.current?.focus(); // its field says why, as the pairing time's does
        return;
      }
      body.name = nm;
    }
    put.busy = true;
    put.result = { text: t("put.putting", { device: label, room: roomName }), ok: true, state: true };
    const n = session();
    let res: Answer | null;
    try {
      res = await api<Answer | null>("PUT", cubePath(serial) + "/devices/" + encodeURIComponent(dev.serial || dev.rf_address), body);
    } catch (err) {
      if (!stillSession(n)) return; // an answer after a sign-out says nothing and reloads nothing
      // A copy that stopped leaves the device in its room: the reload
      // shows where it is, and onFail says the error where it is seen.
      put.busy = false;
      put.result = { text: errorText(label, err as Error), ok: false };
      await reload().catch(() => {});
      if (!stillSession(n)) return; // signed out during the reload: nothing said
      if (onFail) onFail();
      return;
    }
    if (!stillSession(n)) return;
    let text = t("put.done", { device: label, room: roomName });
    if (res?.copied) text += " " + copiedText(res.copied);
    if (res?.budget) text = t("result.budget", { text, duty: res.budget.duty_cycle_pct ?? 0, slots: res.budget.free_memory_slots ?? 0 });
    if (res?.confirmation === "pending") text += " " + t("result.structurePending");
    put.result = { text, ok: true };
    put.done = true;
    put.busy = false;
    await reload().catch(() => {});
    if (!stillSession(n)) return; // signed out during the reload: nothing said
    if (onDone) onDone();
  };
  return (
    <form ref={formRef} class="pair-device-form needs-structure" onSubmit={submit}>
      <TextField label={t("put.name")} id={id + "-name"} name="name" cls="needs-rename" inputRef={nameRef} value={name}
        set={(v) => {
          put.name = v;
          put.typed = true;
        }}
        limit={{ text: t("name.long", { n: NAME_BYTES }), over: long, cls: "pair-name-long" }} />
      <RoomChoice label={t("put.room")} id={id + "-room"} name="room" wide rooms={rooms?.map((r) => [String(r.id), r.name])}
        value={choice} onChange={(v) => {
          put.room = v;
        }} newName={{
          value: put.newName,
          set: (v) => {
            put.newName = v;
            put.room = NEW_ROOM; // typed where there was no room: the choice stays when rooms come
          },
        }} />
      {thermostat && !isNew && (
        <Switch name="copy" label={t("put.copy")} rowCls="pair-copy needs-configure" help="putCopy" checked={put.copy}
          onChange={(on) => {
            put.copy = on;
          }} />
      )}
      <ResultLine res={put.result || (rooms ? null : { text: t("put.roomsUnread"), ok: true, state: true })} cls="small pair-result" role="status" />
      <FormFooter submit={t("put.submit")} busy={put.busy} off={!valid} cancel={onCancel} />
    </form>
  );
}
