// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/cubes/Actions.tsx
 *
 * A Cube's actions in one row at the bottom of its panel: Pair a device,
 * with its progress under the row (Pairing.tsx), and Repair… with its
 * box (the shared RepairBox) under the row; Set the clocks; Refresh the
 * Cube, which asks nothing (AP RefreshBatteries, D10-B), beside Reboot the
 * Cube; and Remove. Set the clocks, Reboot and Remove ask first, in a box
 * under their button (the shared Question). Reboot's question names the
 * radiograms pending as the Cube says now (D126); Set the clocks' the points
 * of the duty cycle its devices cost (AP ClockWakeup v1.1, D13-A), next to
 * the room left (v1.2, D16-A).
 */

import type { Cube } from "../api";
import { cubePath } from "../shared/path";
import { BusyButton, Question, useAsk } from "../shared/question";
import { RepairBox, RepairButton, repairScope } from "../shared/repair";
import { Pairing } from "./Pairing";
import { rebootCube, refreshCube, removeCube, setClocks } from "./send";
import { cubeUI } from "./store";
import { fmtShortTime } from "../shared/time";

/**
 * Repair is the Cube's Repair… and the box of its repairs (the shared
 * RepairBox), which opens under the whole row of actions, the row staying as
 * it is (style.css .cube-repair-area).
 */
function Repair({ c }: { c: Cube }) {
  const scope = repairScope(c.serial, "cube");
  return (
    <div class="cube-repair-area needs-repair">
      <div class="actions cube-repair needs-repair">
        <RepairButton scope={scope} kind="cube" path={cubePath(c.serial)} label={c.name || c.serial} />
      </div>
      <RepairBox scope={scope} />
    </div>
  );
}

/**
 * Refresh is the Cube's Refresh, for a role with restart: the Cube read
 * again at once by a new connection, as the periodic refresh does, with
 * nothing sent by radio, so it asks nothing; it turns until the answer,
 * which the Cubes' message line says, as Reboot's.
 */
function Refresh({ serial }: { serial: string }) {
  return (
    <div class="actions cube-refresh needs-restart">
      <BusyButton cls="cube-refresh-btn" label={t("cubes.refresh")} run={() => refreshCube(serial)} />
    </div>
  );
}

/**
 * SetClocks is the Cube's Set the clocks, for a role with cubes (AP
 * ClockWakeup v1.1, D2-A), before Refresh, which stays beside Reboot
 * (AP RefreshBatteries, D10-B): a wrong Cube clock shifts
 * every programme of the Cube. It asks first, saying
 * that the Cube and its devices take the server's time and what the
 * Cube's sending it to its devices costs of the duty cycle, about 8
 * points per device (D13-A), next to the room the duty cycle leaves
 * before radio commands wait, and, where the estimate uses that up, that
 * other radio commands then wait until it falls again: the queue does
 * not wait for room for the estimate, so the person decides (v1.2,
 * D16-A); Yes sends it.
 */
function SetClocks({ c }: { c: Cube }) {
  const ask = useAsk<HTMLButtonElement>();
  const question = () => {
    const n = c.devices || 0;
    const estimate = c.clock_estimate_pct;
    const room = c.clock_room_pct;
    const parts = [tn("cubes.clockConfirm", n, { serial: c.serial, estimate, room })];
    if (estimate > 0 && estimate >= room) parts.push(t("cubes.clockUsesUp"));
    return parts.join(" ");
  };
  return (
    <div class="actions cube-clock needs-cubes">
      <button ref={ask.ref} type="button" class="cube-clock-btn" onClick={ask.ask}>{t("cubes.setClocks")}</button>
      {ask.asking && (
        <Question ask={ask} text={question()} yes={t("cubes.setClocks")} onYes={async () => {
          await setClocks(c.serial);
          ask.done();
        }} />
      )}
    </div>
  );
}

/**
 * Reboot is the Cube's Reboot, for a role with cubes.reboot: it asks first,
 * naming what a restart costs, the Cube gone for a minute and its rooms
 * refusing commands for a while, the radiograms pending now and as of when,
 * and for a Cube busy with another client that the client may take it back;
 * Yes sends the count it names.
 */
function Reboot({ c }: { c: Cube }) {
  const ask = useAsk<HTMLButtonElement>();
  const n = c.pending_radiograms || 0;
  const question = () => {
    const parts = [t("cubes.rebootConfirm", { serial: c.serial })];
    if (n > 0) {
      const at = Date.parse(c.budget?.updated_at || "");
      parts.push(tn("cubes.rebootPending", n, { time: isNaN(at) ? "–" : fmtShortTime(at) }));
    }
    if (linkState(c) === "busy") parts.push(t("cubes.rebootBusy"));
    return parts.join(" ");
  };
  return (
    <div class="actions cube-reboot needs-cubes-reboot">
      <button ref={ask.ref} type="button" class="cube-reboot-btn" onClick={ask.ask}>{t("cubes.reboot")}</button>
      {ask.asking && (
        <Question ask={ask} kind="warning" text={question()} yes={t("cubes.reboot")} onYes={async () => {
          await rebootCube(c.serial, n);
          ask.done();
        }} />
      )}
    </div>
  );
}

/** Remove stops serving the Cube, asking first. */
function Remove({ serial }: { serial: string }) {
  const ask = useAsk<HTMLButtonElement>();
  return (
    <div class="cube-remove needs-cubes">
      <button ref={ask.ref} type="button" class="remove-cube" onClick={ask.ask}>{t("cubes.remove")}</button>
      {ask.asking && (
        <Question ask={ask} kind="warning" text={t("cubes.removeConfirm", { serial })} yes={t("cubes.remove")} onYes={async () => {
          cubeUI.of(serial).open = false;
          if (!(await removeCube(serial))) ask.done();
        }} />
      )}
    </div>
  );
}

/** Actions is the row of a Cube's actions; Remove only for a Cube whose settings can be changed here. */
export function Actions({ c, editable }: { c: Cube; editable: boolean }) {
  return (
    <div class="cube-actions">
      <Pairing serial={c.serial} />
      <SetClocks c={c} />
      <Refresh serial={c.serial} />
      <Reboot c={c} />
      <Repair c={c} />
      {editable && <Remove serial={c.serial} />}
    </div>
  );
}
