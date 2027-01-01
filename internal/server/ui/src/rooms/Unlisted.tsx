// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/Unlisted.tsx
 *
 * The devices without a room, at the end of Rooms: a device just paired,
 * or one the original software paired through the proxy and never put
 * into a room, each its device's row (DeviceRow) with Put into a room… and
 * Remove from the Cube (capability structure) among the items of its menu ⋯
 * (AP Dropdowns v1.3, Block 13). The form that puts it into a room is
 * the shared PutForm, as the pairing has it, over the Cube seen last's rooms;
 * Remove from the Cube asks first, under ⋯ (Question). Built once
 * per device and updated in place, so that the form keeps what is typed and
 * the focus when data comes in.
 */

import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Device } from "../api";
import { actionRunner } from "../shared/action";
import { hid } from "../shared/cls";
import { can } from "../shared/me";
import { MenuItem } from "../shared/menu";
import { newPut, PutForm } from "../shared/put";
import { Question, useAsk } from "../shared/question";
import { session, stillSession } from "../shared/session";
import { DeviceRow } from "./Devices";
import { useLook } from "../shared/look";
import { removeFromCube } from "./send";

/**
 * said says under the devices without a room how the last action went,
 * the device's row being gone after it, or on the page's message line
 * when the section went with its last device. It only
 * says, never runs: the removal's answer and the put form's after a
 * sign-out are dropped where they come (below, and shared/put.tsx).
 */
const runners = new Map<string, ReturnType<typeof actionRunner>>();

function said(cube: string) {
  let runner = runners.get(cube);
  if (!runner) {
    const section = () => document.querySelector<HTMLElement>('.cube-card[data-cube="' + cube + '"] .unlisted');
    runner = actionRunner({
      where: () => {
        const el = section();
        return !el || el.classList.contains("hidden") || el.closest(".cube-card.hidden") ? $("message") : el.querySelector<HTMLElement>(".unlisted-msg");
      },
    });
    runners.set(cube, runner);
  }
  return runner;
}

/** forgetRunner forgets the Cube's runner, as the Cube is no longer the user's. */
export function forgetRunner(cube: string): void {
  runners.delete(cube);
}

/**
 * sayOf says how an action on a device of the Cube cube went: by said, or,
 * where that Cube is not the one shown, on the page's message line with its
 * name, as it was when the row was drawn.
 */
function sayOf(cube: string): (text: string, ok: boolean) => void {
  const name = cubeName(cube);
  return (text, ok) => {
    if (cubeShown(cube)) said(cube).say(text, ok);
    else sayElsewhere(t("result.elsewhereCube", { cube: name, text }), ok);
  };
}

/**
 * Put is the form that puts the device into a room (the shared PutForm)
 * over the Cube seen last's rooms, the focus in its first field when it
 * opens; what is typed is kept while it is open. Its outcome is said
 * under the devices without a room, the row being gone after it, and so
 * is a refusal where the device went into its room all the same (a copy
 * that stopped).
 */
function Put({ cube, d, done, cancel }: { cube: string; d: Device; done: () => void; cancel: () => void }) {
  const [put] = useState(newPut);
  const say = sayOf(cube);
  return (
    <PutForm id={"pair-" + cube + "-" + d.rf_address} serial={cube} dev={d} rooms={roomsOfCube(cube)} put={put} reload={() => loadRooms(cube)}
      focus onCancel={cancel}
      onDone={() => {
        done();
        if (put.result) say(put.result.text, true);
      }}
      onFail={() => {
        // the form says its refusal where it is still seen
        if ((!cubeShown(cube) || !unlistedOfCube(cube).some((x) => x.rf_address === d.rf_address)) && put.result) say(put.result.text, false);
      }} />
  );
}

/**
 * UnlistedRow is a device without a room: its row with Put into a room… and
 * Remove from the Cube in the menu ⋯ while the form that puts it into a room
 * is not open, and that form under it; Remove asks first, under ⋯, the menu's
 * items off while it removes. Cancel puts the focus back on ⋯, which opened
 * the form or the question.
 */
function UnlistedRow({ cube, d }: { cube: string; d: Device }) {
  const [form, setForm] = useState(false);
  const ask = useAsk<HTMLElement>();
  const back = useRef(false);
  // Cancel puts the focus back on ⋯ in the drawing that shows the menu again
  useLayoutEffect(() => {
    if (form || !back.current) return;
    back.current = false;
    ask.ref.current?.focus();
  }, [form, ask.ref]);
  const label = deviceName(d);
  const say = sayOf(cube);
  const items = !form && can("structure") && (
    <>
      <MenuItem cls="put-open" label={t("pairing.putOpen")} aria={t("pairing.putOpenLabel", { device: label })} disabled={ask.sending.busy}
        onClick={() => setForm(true)} />
      <MenuItem cls="remove-device" label={t("device.remove")} aria={t("device.removeLabel", { device: label })} disabled={ask.sending.busy} onClick={ask.ask} />
    </>
  );
  return (
    <DeviceRow cube={cube} d={d} items={items} menuRef={ask.ref} busy={ask.sending.busy}>
      {!form && ask.asking && (
        <Question ask={ask} kind="warning" text={t("device.removeConfirm", { device: label })} yes={t("device.remove")} onYes={async () => {
          const n = session();
          const res = await removeFromCube(cube, d);
          ask.done(false);
          if (res && stillSession(n)) say(res.text, res.ok); // an answer after a sign-out says nothing
        }} />
      )}
      {form && <Put cube={cube} d={d} done={() => setForm(false)} cancel={() => {
        back.current = true;
        setForm(false);
      }} />}
    </DeviceRow>
  );
}

/**
 * Unlisted is a card's devices without a room, shown only where there are
 * some; its message line stays in the page with it.
 */
export function Unlisted({ cube }: { cube: string }) {
  useLook(); // one of them reported: the Cube's list, a signal (shared/data.ts)
  const list = unlistedOfCube(cube);
  return (
    <section class={"tile unlisted" + hid(!list.length)}>
      <header class="tile-head">
        <h4>{t("unlisted.title")}</h4>
      </header>
      <div class="devices unlisted-devices">{list.map((d) => <UnlistedRow key={cube + ":" + d.rf_address} cube={cube} d={d} />)}</div>
      <p class="small unlisted-msg hidden" role="status" />
    </section>
  );
}
