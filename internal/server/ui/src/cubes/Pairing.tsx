// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/cubes/Pairing.tsx
 *
 * A Cube's pairing in its panel (AP UiParts, Block 9), for a role with
 * pair: the time and Start, which Pair a device in the Cube's ⋯ shows (AP
 * Dropdowns v1.3, Block 12); while pairing runs, the countdown and Stop; the
 * last outcome; and each device that joined, its type and serial with the
 * form that puts it into a room (the shared PutForm), or how that went,
 * and the two questions of a device whose life the store knows (the shared
 * LifePrompts, AP Apartments v1.4, Block 3): "This device was here before"
 * and "Does this device replace one?".
 * Built once per Cube and updated in place from its flow (flow.ts): the
 * countdown changes its text, a pairing event or a device that joins adds
 * what is new, and nothing the user holds is made again.
 */

import type { RefObject } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import type { Device, NewDevice } from "../api";
import { ResultLine, StateLine } from "../shared/badge";
import { hid } from "../shared/cls";
import { DeviceIds } from "../shared/device";
import { FormFooter, NumberField } from "../shared/field";
import { useFocusTrail } from "../shared/handover";
import { LifePrompts } from "../shared/lives";
import { PutForm } from "../shared/put";
import { busyProps } from "../shared/question";
import { cubeRooms, flowOf, loadCubeRooms, secondsOk, startPairing, stopPairing } from "./flow";
import { useLook } from "../shared/look";

/**
 * Joined is a device that joined: its type, serial and radio address,
 * and the form that puts it into one of the Cube's rooms, or how that
 * went once it is in its room.
 */
function Joined({ serial, d }: { serial: string; d: NewDevice }) {
  useLook();
  const put = flowOf(serial).puts[d.rf_address];
  const held = cubeLoaded(serial);
  const rooms = held ? roomsOfCube(serial) : cubeRooms.value[serial]; // undefined until a read of them succeeded
  // The rooms are read again; where the page holds the Cube's, its tiles and devices without a room too.
  const reload = () => (held || pageCubes().includes(serial) ? loadRooms(serial) : loadCubeRooms(serial));
  return (
    <div class="pair-device" data-rf={d.rf_address}>
      <div class="pair-device-head">
        <span class="pair-device-type">{typeName(d.type)}</span>
        <DeviceIds serial={d.serial} rf={d.rf_address} />
      </div>
      {!put ? null : put.done ? <ResultLine res={put.result} cls="small pair-result" role="status" />
        : <PutForm id={"pair-" + serial + "-" + d.rf_address} serial={serial} dev={d} rooms={rooms} put={put} reload={reload} />}
      {put && <LifePrompts serial={serial} dev={d as Device} placed={put.done} />}
    </div>
  );
}

/**
 * Pairing is a Cube's pairing, in the panel's .cube-pairing, in the area of
 * the panel's body that holds what the Cube's ⋯ opens (Work): Pair a device
 * shows the time with Start, and the time takes the focus (the flow's focus).
 * The time takes 1 to 255 s, the longest a Cube keeps (cube.MaxInclusion); one
 * it refuses is marked as it is typed, and Start then goes back to the field
 * instead. No button of the pairing is left to give the focus back to where
 * the form or the run ends, so menu, the Cube's ⋯, takes it: after Cancel,
 * after Stop, and after a run that ends, by itself or by Stop, where the
 * focus was last put in the run (useFocusTrail) and is on the page's body now:
 * a user who clicked elsewhere meanwhile keeps the focus there.
 */
export function Pairing({ serial, menu }: { serial: string; menu: RefObject<HTMLElement | null> }) {
  useLook();
  const f = flowOf(serial);
  const secs = useRef<HTMLInputElement>(null);
  const run = useRef<HTMLDivElement>(null);
  const had = useFocusTrail(run);
  const was = useRef(f.active);
  const { form, focus, active } = f;
  // Pair a device asked for the time: the focus goes into it in the drawing that shows it
  useLayoutEffect(() => {
    if (!form || !focus) return;
    f.focus = false;
    secs.current?.focus();
  }, [form, focus, f]);
  // the run ended, by Stop or by itself, with the focus last in it, which its part takes with it: ⋯ takes it, unless the user went elsewhere
  useLayoutEffect(() => {
    const ended = was.current && !active;
    was.current = active;
    if (!ended || !had.current) return;
    const at = document.activeElement;
    if (!at || at === document.body || run.current?.contains(at)) menu.current?.focus();
  }, [active, menu, had]);
  const ok = secondsOk(f.seconds);
  const left = f.left;
  return (
    <div class="cube-pairing needs-pair">
      <form class={"pairing-form" + hid(!f.form || f.active)} noValidate onSubmit={(ev) => {
        ev.preventDefault();
        if (!ok) {
          secs.current?.focus();
          return;
        }
        startPairing(serial);
      }}>
        <NumberField label={t("pairing.seconds")} id={"pair-seconds-" + serial} name="seconds" min={1} max={255} step={1} unit={t("settings.seconds")}
          value={f.seconds} set={(v) => {
            f.seconds = v;
          }} inputRef={secs} limit={{ text: t("pairing.secondsRange"), over: !ok, cls: "pairing-range" }} />
        <p class="muted small pairing-how">{t("pairing.how")}</p>
        <FormFooter submit={t("pairing.start")} busy={f.sending === "start"} cancel={() => {
          f.form = false;
          menu.current?.focus();
        }} />
      </form>
      <div ref={run} class={"pairing-running" + hid(!f.active)}>
        <StateLine text={f.active ? (left > 0 ? t("pairing.left", { seconds: left }) : t("pairing.ending")) : ""} cls="pairing-countdown" role="status" kept />
        <div class="actions">
          <span class="actions-right">
            <button type="button" {...busyProps("pair-stop", f.sending === "stop")} onClick={() => stopPairing(serial)}>{t("pairing.stop")}</button>
          </span>
        </div>
      </div>
      <ResultLine res={f.msg} cls="small pairing-msg" role="status" />
      <div class="pairing-devices">
        {f.paired.map((d) => <Joined key={d.rf_address} serial={serial} d={d} />)}
      </div>
    </div>
  );
}
