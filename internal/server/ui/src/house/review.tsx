// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/review.tsx
 *
 * The review before a run (AP HouseSettings, D2-A), per Cube: its budget
 * and the cost, each device that loses its own value to a write to its
 * room, the changes old → new, what is left out as equal, silent and
 * out-of-date devices, the backup and the undo's cost, and that past the
 * ceiling the run waits. All of it is the server's plan and its reading of
 * the rooms (GET …/config). Send starts one run per Cube; a plan that
 * changed meanwhile is made and shown again. A Cube being sent to is left
 * out and said so.
 */

import { useEffect, useRef, useState } from "preact/hooks";
import type { ConfigOverview, ConfigPlan, OverviewDevice } from "../api";
import { Notice, StateLine } from "../shared/badge";
import { useLook } from "../shared/look";
import { cubePath } from "../shared/path";
import { busyProps } from "../shared/question";
import { session } from "../shared/session";
import { stillCube } from "../shared/me";
import { BudgetLine } from "./budget";
import { Changes } from "./changes";
import { Stuck } from "./stuck";
import { CEILING, planRun, usedPct } from "../shared/runcost";
import { lockWords } from "../shared/runlock";
import { type Choice, discard, gone } from "../shared/runselection";
import { closeView, lockOf, type ReviewItem, send, show, type View, view } from "../shared/runs";
import { fieldName, fieldNames, valueText } from "./words";

/** What the review read of a Cube. */
interface Read {
  plan?: ConfigPlan;
  overview?: ConfigOverview;
  /** Why it cannot be planned or was not sent. */
  error?: string;
  /** The plan was made again, another than the one sent. */
  replanned?: boolean;
  /** Its run was started. */
  sent?: boolean;
}

/** readCube reads the Cube's rooms and plans the request. */
async function readCube(item: ReviewItem): Promise<Read> {
  try {
    const [overview, plan] = await Promise.all([api<ConfigOverview>("GET", cubePath(item.serial) + "/config"), planRun(item.serial, item.request)]);
    return { overview, plan };
  } catch (e) {
    return { error: (e as Error).message };
  }
}

/** shownName is a device's name as its tile has it, in the reader's language; else stored, else its address. */
function shownName(serial: string, rf: string, stored?: string): string {
  const known = roomsOfCube(serial).flatMap((r) => r.devices).find((d) => d.rf_address === rf);
  return known ? deviceName(known) : stored || rf;
}

/** The names of a room and of its devices. */
function namesOf(serial: string, overview: ConfigOverview, id: number) {
  const room = overview.rooms.find((r) => r.id === id);
  const device = (rf: string) => room?.devices.find((d) => d.rf_address === rf);
  return { room, device, name: roomOfCube(serial, id)?.name || room?.name || String(id), deviceName: (rf: string) => shownName(serial, rf, device(rf)?.name) };
}

/** roomValue is a room's value of a field, undefined where the read has none. */
function roomValue(value: Record<string, unknown> | undefined, field: string): unknown {
  if (field.startsWith("program.")) return (value?.program as Record<string, unknown> | undefined)?.[field.slice("program.".length)];
  return value?.[field];
}

/** losses are the lines of the devices whose own value, another than their room's, a write nobody chose for them replaces. */
function losses(serial: string, plan: ConfigPlan, overview: ConfigOverview, chosen?: Set<string>): { key: string; device: string; what: string }[] {
  return plan.rooms.flatMap((r) => {
    const n = namesOf(serial, overview, r.room_id);
    return r.devices.flatMap((d) => {
      const own = d.changes.filter((c) => {
        const room = roomValue(n.room?.value as Record<string, unknown> | undefined, c.field);
        return !chosen?.has(d.rf_address + " " + c.field) && room !== undefined && c.old !== null && JSON.stringify(c.old) !== JSON.stringify(room);
      });
      if (!own.length) return [];
      // a week programme's days by their names alone: the changes below say what they are
      const days = own.filter((c) => c.field.startsWith("program.")).map((c) => c.field);
      const what = own.filter((c) => !c.field.startsWith("program.")).map((c) => fieldName(c.field) + " " + valueText(c.field, c.old));
      if (days.length) what.push(fieldNames(days));
      return [{ key: d.rf_address, device: n.deviceName(d.rf_address), what: what.join("; ") }];
    });
  });
}

/** leftDevices are the choices of devices that left their rooms, those of one device together. */
export function leftDevices(left: Choice[]): Choice[][] {
  const out = new Map<string, Choice[]>();
  for (const c of left) {
    const key = c.serial + " " + c.room + " " + c.rf;
    out.set(key, [...(out.get(key) || []), c]);
  }
  return [...out.values()];
}

/** leftWords says that a chosen device, whose choices these are, is in its room no more. */
export function leftWords(of: Choice[]): string {
  const [c] = of;
  const d = [...roomsOfCube(c.serial).flatMap((r) => r.devices), ...unlistedOfCube(c.serial)].find((x) => x.rf_address === c.rf);
  return t("house.left", { device: d ? deviceName(d) : c.rf, room: roomOfCube(c.serial, c.room)?.name || String(c.room), setting: fieldNames(of.map((x) => x.field)) });
}

/** CubePart is the review of one Cube. */
function CubePart({ serial, r, chosen, left }: { serial: string; r: Read | undefined; chosen?: Set<string>; left: Choice[] }) {
  useLook();
  const name = cubeName(serial);
  const locked = lockOf(serial);
  const body = () => {
    if (r?.sent) return <p class="small" role="status">{t("house.review.started")}</p>;
    if (!r) return <p class="muted small">{t("house.loading")}</p>;
    const { plan, overview } = r;
    if (!plan || !overview) return <StateLine text={r.error} ok={false} cls="small" role="alert" />;
    // a budget the Cube never reported is not "0 %"
    const known = usedPct(serial) === undefined ? undefined : plan.duty_cycle_pct;
    const total = (known ?? 0) + plan.cost_pct;
    const wakeups = plan.rooms.reduce((n, x) => n + x.wakeups, 0);
    const radiograms = plan.rooms.reduce((n, x) => n + x.radiograms, 0);
    const silent: { key: string; device: OverviewDevice }[] = plan.rooms.flatMap((x) => (namesOf(serial, overview, x.room_id).room?.devices || [])
      .filter((d) => d.silent).map((d) => ({ key: d.rf_address, device: d })));
    // the settings left out, those of the same devices together: a device's name once for them
    const equal = new Map<string, string[]>();
    for (const e of plan.equal) {
      const d = overview.rooms.flatMap((x) => x.devices).find((x) => x.rf_address === e.rf_address);
      equal.set(e.field, [...(equal.get(e.field) || []), shownName(serial, e.rf_address, d?.name)]);
    }
    const same = new Map<string, string[]>();
    for (const [field, who] of equal) {
      const key = who.join(", ");
      same.set(key, [...(same.get(key) || []), field]);
    }
    return (
      <>
        {r.replanned && <Notice role="alert" text={t("house.review.replanned")} />}
        {r.error && <StateLine text={r.error} ok={false} cls="small" role="alert" />}
        <BudgetLine used={known} added={plan.cost_pct} ceiling={plan.ceiling_pct ?? CEILING} />
        {plan.stuck && <Stuck serial={serial} held={plan.stuck.held_slots} text={t("house.stuck.may", { held: plan.stuck.held_slots ?? 0, max: plan.stuck.max_slots ?? 0 })} />}
        {losses(serial, plan, overview, chosen).map((l) => <Notice key={l.key} cls="house-loses" text={t("house.review.loses", { device: l.device, what: l.what })} />)}
        {plan.rooms.map((x) => {
          const n = namesOf(serial, overview, x.room_id);
          return (
            <div key={x.room_id} class="house-room">
              <h5 class="house-room-name">{n.name}</h5>
              <Changes devices={x.devices} deviceName={n.deviceName} one={(n.room?.devices.length || 0) < 2} />
            </div>
          );
        })}
        {!!equal.size && (
          <p class="muted small house-equal">{t("house.review.equal", { list: [...same].map(([who, fields]) => fieldNames(fields) + " (" + who + ")").join("; ") })}</p>
        )}
        {silent.map((s) => (
          <Notice key={s.key} cls="house-silent" text={t(s.device.out_of_date ? "house.review.outOfDate" : "house.review.silent", { device: shownName(serial, s.key, s.device.name) })} />
        ))}
        <p class="small house-cost">
          {t(known === undefined ? "house.review.costUnknown" : "house.review.cost", { wakeups: tn("house.wakeups", wakeups), radiograms: tn("house.radiograms", radiograms), cost: plan.cost_pct, now: plan.duty_cycle_pct ?? 0 })}
        </p>
        {plan.ceiling_pct !== undefined && <p class="muted small">{t("house.review.ceiling", { n: plan.ceiling_pct })}</p>}
        {plan.ceiling_pct !== undefined && total > plan.ceiling_pct && <Notice cls="house-waits" text={t("house.review.waits", { total, n: plan.ceiling_pct })} />}
        <p class="muted small house-backup">{t(plan.backup ? "house.review.backup" : "house.review.noBackup", { cost: plan.cost_pct })}</p>
      </>
    );
  };
  return (
    <section class="house-cube" aria-label={name}>
      <h4>{name}</h4>
      {locked && !r?.sent && <Notice cls="house-held" text={lockWords(serial)} />}
      {!r?.sent && leftDevices(left).map((of) => (
        <div key={of[0].rf + of[0].room} class="house-left">
          <Notice text={leftWords(of)} />
          <button type="button" class="house-left-remove" onClick={() => of.forEach(discard)}>{t("house.removeChoice")}</button>
        </div>
      ))}
      {body()}
    </section>
  );
}

/** Review is the dialog's content for v. */
export function Review({ v }: { v: Extract<View, { kind: "review" }> }) {
  useLook();
  const [read, setRead] = useState<Record<string, Read | undefined>>({});
  const [busy, setBusy] = useState(false);
  const cancel = useRef<HTMLButtonElement>(null);
  // after the dialog is open (a layout effect of its own, above)
  useEffect(() => cancel.current?.focus(), []);
  useEffect(() => {
    setRead({});
    const n = session();
    for (const item of v.items) {
      void readCube(item).then((r) => {
        if (stillCube(n)) setRead((all) => ({ ...all, [item.serial]: r }));
      });
    }
  }, [v]);
  const ready = v.items.filter((i) => read[i.serial]?.plan && !read[i.serial]?.sent && !lockOf(i.serial));
  const sendAll = async () => {
    if (busy || !ready.length) return;
    setBusy(true);
    const n = session();
    const started: string[] = [];
    let left = false;
    for (const item of ready) {
      const plan = read[item.serial]?.plan as ConfigPlan;
      try {
        if (!(await send(item.serial, item.request, plan))) return; // signed out
        started.push(item.serial);
        v.sent?.(item.serial);
        setRead((all) => ({ ...all, [item.serial]: { ...all[item.serial], sent: true } }));
      } catch (e) {
        if (!stillCube(n)) return; // nothing is read again for who is gone or limited meanwhile
        left = true;
        const next = (e as Error & { code?: string }).code === "config_plan_changed"
          ? { ...(await readCube(item)), replanned: true }
          : { ...read[item.serial], error: (e as Error).message };
        if (!stillCube(n)) return;
        setRead((all) => ({ ...all, [item.serial]: next }));
      }
    }
    setBusy(false);
    // closed meanwhile, it stays closed: the run goes on, and its end is said
    if (!left && started.length && view.peek() === v) show(started, v.back);
  };
  return (
    <div class="house-review">
      {v.items.map((i) => <CubePart key={i.serial} serial={i.serial} r={read[i.serial]} chosen={i.chosen} left={v.fromSelection ? gone(i.serial) : []} />)}
      <div class="actions house-foot">
        <button ref={cancel} type="button" class="house-cancel" onClick={closeView}>{t("action.cancel")}</button>
        <button type="button" {...busyProps("house-send primary", busy, !ready.length)} onClick={() => void sendAll()}>{t("house.review.send")}</button>
      </div>
    </div>
  );
}
