// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/cubes/Actions.tsx
 *
 * A Cube's actions in one menu ⋯ in its panel's head, right of its problem
 * pill, the head's right-most item, at its top right whatever wraps, the pill
 * dropping to a line of its own under the name where it does not fit beside
 * it (AP Dropdowns v1.3, Block 12, D28-B; D28-A had it left of the pill; v1.4,
 * Block 15, D39-E), each item shown where the role holds what it
 * needs: Pair a device, Set the clocks, Refresh the Cube, Search again (while
 * the Cube is not connected; AP HomePage v1.0, Block 4), Repair…, a
 * separator, Reboot the Cube and Remove. Pair a device and Repair… open the
 * panel and show their part in its body (Work): the pairing with its run, and
 * the shared RepairBox. Set the clocks, Reboot and Remove ask first, in a box
 * that floats from ⋯, drawn in the head beside it, since a closed panel draws
 * no body (the shared Question). Refresh the Cube asks nothing (AP
 * RefreshBatteries, D10-B). Reboot's question names the radiograms pending as
 * the Cube says now (D126); Set the clocks' the points of the duty cycle its
 * devices cost (AP ClockWakeup v1.1, D13-A), next to the room left (v1.2,
 * ClockWakeup.D16-A).
 */

import type { RefObject } from "preact";
import { useRef } from "preact/hooks";
import type { Cube } from "../api";
import { hid } from "../shared/cls";
import { Dots, keepFold } from "../shared/dots";
import { useFocusReturn } from "../shared/handover";
import { can } from "../shared/me";
import { MenuItem } from "../shared/menu";
import { cubePath } from "../shared/path";
import { type AskWhat, Question, useAskWhat, useBusy } from "../shared/question";
import { RepairBox, repairOpen, repairScope, toggleRepair } from "../shared/repair";
import { flowOf, openPairing } from "./flow";
import { Pairing } from "./Pairing";
import { rebootCube, refreshCube, removeCube, searchCube, setClocks } from "./send";
import { cubeUI, openPanel } from "./store";
import { fmtShortTime } from "../shared/time";
import { useLook } from "../shared/look";

/** Which question the Cube's ⋯ asks. */
type Which = "clocks" | "reboot" | "remove";

/**
 * CubeAsk is the state of the Cube's ⋯ questions (useAskWhat), which the panel
 * keeps and its head and its body share: one ask, whose ref is ⋯'s button,
 * which the question floats from and the focus goes back to, and which of the
 * three it is.
 */
export type CubeAsk = AskWhat<Which>;

/** useCubeAsk is the Cube's ⋯ questions' state; Remove's is the one it holds before another is asked. */
export function useCubeAsk(): CubeAsk {
  return useAskWhat<Which>("remove");
}

/**
 * clockQuestion is Set the clocks' question: that the Cube and its devices
 * take the server's time and what the Cube's sending it to its devices costs
 * of the duty cycle, 1 point per device that answers and 3 per silent one
 * (ClockWakeup.D19-D), both counts named, next to the room the duty cycle
 * leaves before radio commands wait, and, where the estimate uses
 * that up, that other radio commands then wait until it falls again: the
 * queue does not wait for room for the estimate, so the person decides (v1.2,
 * ClockWakeup.D16-A).
 */
function clockQuestion(c: Cube): string {
  const n = c.devices || 0;
  const estimate = c.clock_estimate_pct;
  const room = c.clock_room_pct;
  const answering = c.clock_devices_answering;
  const silent = c.clock_devices_silent;
  const counts = `${tn("cubes.clockAnswering", answering)}, ${tn("cubes.clockSilent", silent)}.`;
  const parts = [tn("cubes.clockConfirm", n, { serial: c.serial, estimate }), counts, t("cubes.clockRoom", { room })];
  if (estimate > 0 && estimate >= room) parts.push(t("cubes.clockUsesUp"));
  return parts.join(" ");
}

/**
 * rebootQuestion is Reboot's question: what a restart costs, the Cube gone
 * for a minute and its rooms refusing commands for a while, the radiograms
 * pending now and as of when, and for a Cube busy with another client that
 * the client may take it back.
 */
function rebootQuestion(c: Cube): string {
  const n = c.pending_radiograms || 0;
  const parts = [t("cubes.rebootConfirm", { serial: c.serial })];
  if (n > 0) {
    const at = Date.parse(c.budget?.updated_at || "");
    parts.push(tn("cubes.rebootPending", n, { time: isNaN(at) ? "–" : fmtShortTime(at) }));
  }
  if (linkState(c) === "busy") parts.push(t("cubes.rebootBusy"));
  return parts.join(" ");
}

/**
 * Asks is the Cube's question while it asks, drawn in the panel's head beside
 * ⋯ and floating from it: in an element of its own that keeps a click in it
 * from folding the panel (keepFold; the head is the summary), which takes no
 * place in the head's grid. Set the clocks and Reboot send what they named, on
 * Yes, and the question is taken back once it is answered; Remove drops the
 * panel's open state and, once the Cube is no longer served, leaves the focus
 * to the panel's own way out (Fold's leaveTo).
 */
function Asks({ c, a }: { c: Cube; a: CubeAsk }) {
  const { ask, what } = a;
  if (!ask.asking) return null;
  const n = c.pending_radiograms || 0;
  return (
    <span class="cube-asks" onClick={keepFold}>
      {what === "clocks" && (
        <Question ask={ask} text={clockQuestion(c)} yes={t("cubes.setClocks")} onYes={async () => {
          await setClocks(c.serial);
          ask.done();
        }} />
      )}
      {what === "reboot" && (
        <Question ask={ask} kind="warning" text={rebootQuestion(c)} yes={t("cubes.reboot")} onYes={async () => {
          await rebootCube(c.serial, n);
          ask.done();
        }} />
      )}
      {what === "remove" && (
        <Question ask={ask} kind="warning" text={t("cubes.removeConfirm", { serial: c.serial })} yes={t("cubes.remove")} onYes={async () => {
          cubeUI.of(c.serial).open = false;
          await removeCube(c.serial);
          ask.done(); // taken or refused: Cubes not read again leave the panel
        }} />
      )}
    </span>
  );
}

/**
 * CubeMenu is the Cube's ⋯ in its panel's head, and the questions its items
 * ask. Each item is drawn where the role holds the capability of the button it
 * replaces, in the markup (can), so that no ⋯ shows empty (Dots draws none
 * without an item), and Remove only for a Cube whose settings can be changed
 * here (editable); the separator stands between the two groups where both
 * hold an item. State shows on the items: Pair a device is off while its form
 * or a run shows, Refresh turns (⋯ too) until the answer, Repair… is marked
 * current while its box is open and toggles it (toggleRepair),
 * but for a box that is open in a panel the list has folded, which it
 * shows, and every item is off while a question's Yes is sent. Pair a device
 * and Repair… open the panel in System settings' list first, for their part
 * is in its body; page says the panel is Cube settings', open already.
 */
export function CubeMenu({ c, page, editable, a }: { c: Cube; page: boolean; editable: boolean; a: CubeAsk }) {
  useLook();
  const f = flowOf(c.serial);
  const scope = repairScope(c.serial, "cube");
  const repairing = repairOpen(scope);
  const refresh = useBusy();
  const search = useBusy();
  const off = a.ask.sending.busy;
  const searchable = search.busy || (!c.connected && can("discover")); // shown to the end of its own search
  const first = can("pair") || can("cubes") || can("restart") || searchable || can("repair");
  const second = can("cubes.reboot") || (editable && can("cubes"));
  return (
    <>
      <Dots cls="cube-dots" summaryCls="cube-dots-sum" summaryRef={a.ask.ref} busy={off || refresh.busy || search.busy} onClick={keepFold}
        label={t("cubes.menuLabel", { name: c.name || c.serial })}>
        {can("pair") && (
          <MenuItem cls="pair-open" label={t("pairing.open")} disabled={off || f.form || f.active} onClick={() => {
            if (!page) openPanel(c.serial);
            openPairing(c.serial);
          }} />
        )}
        {can("cubes") && <MenuItem cls="cube-clock-btn" label={t("cubes.setClocks")} disabled={off} onClick={() => a.asks("clocks")} />}
        {can("restart") && (
          <MenuItem cls="cube-refresh-btn" label={t("cubes.refresh")} disabled={off} busy={refresh.busy} onClick={() => {
            void refresh.run(() => refreshCube(c.serial));
          }} />
        )}
        {searchable && (
          <MenuItem cls="cube-search-btn" label={t("cubes.searchAgain")} disabled={off} busy={search.busy} onClick={() => {
            void search.run(() => searchCube(c.serial));
          }} />
        )}
        {can("repair") && (
          <MenuItem cls="repair-open" label={t("repair.open")} aria={t("repair.openLabel", { what: c.name || c.serial })} current={repairing} disabled={off}
            onClick={() => {
              // a box open in a panel that is folded is shown, not closed unseen
              const folded = !page && !cubeUI.of(c.serial).open;
              if (folded) openPanel(c.serial);
              if (!(folded && repairing)) toggleRepair(scope, "cube", cubePath(c.serial));
            }} />
        )}
        {first && second && <hr class="menu-sep" />}
        {can("cubes.reboot") && <MenuItem cls="cube-reboot-btn" label={t("cubes.reboot")} disabled={off} onClick={() => a.asks("reboot")} />}
        {editable && can("cubes") && <MenuItem cls="remove-cube" label={t("cubes.remove")} disabled={off} onClick={() => a.asks("remove")} />}
      </Dots>
      <Asks c={c} a={a} />
    </>
  );
}

/**
 * Work is the area of the panel's body that holds what the Cube's ⋯ opens:
 * the pairing, with its time, its run and the devices that joined, and the
 * shared RepairBox of the Cube's repairs. It is drawn only while one of them
 * shows something, as a role that holds its capability sees it, so that no
 * empty row stays under the facts and the form; made once, it is hidden and
 * shown in place. Where the repairs box closes with the focus last put in it,
 * its Close pressed, and the page's body has it now, ⋯ takes the focus the box
 * takes with it (useFocusReturn).
 */
export function Work({ c, menu }: { c: Cube; menu: RefObject<HTMLElement | null> }) {
  useLook();
  const f = flowOf(c.serial);
  const scope = repairScope(c.serial, "cube");
  const repairing = repairOpen(scope);
  const area = useRef<HTMLDivElement>(null);
  // the box closed, and the focus that was in it is on the page: ⋯ takes it
  useFocusReturn(repairing, area, menu);
  const shown = (can("pair") && (f.form || f.active || !!f.msg || f.paired.length > 0)) || (can("repair") && repairing);
  return (
    <div class={"cube-work" + hid(!shown)}>
      <Pairing serial={c.serial} menu={menu} />
      <div ref={area} class="cube-repair-area needs-repair">
        <RepairBox scope={scope} />
      </div>
    </div>
  );
}
