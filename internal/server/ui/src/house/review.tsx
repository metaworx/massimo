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
import { cubePath } from "../shared/path";
import { busyProps } from "../shared/question";
import { session, stillSession } from "../shared/session";
import { BudgetLine } from "./budget";
import { planRun } from "./cost";
import { lockWords } from "./lock";
import { closeView, lockOf, type ReviewItem, send, show, type View, view } from "./store";
import { fieldName, valueText } from "./words";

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

/** The names of a room and of its devices. */
function namesOf(serial: string, overview: ConfigOverview, id: number) {
  const room = overview.rooms.find((r) => r.id === id);
  const device = (rf: string) => room?.devices.find((d) => d.rf_address === rf);
  return { room, device, name: roomOfCube(serial, id)?.name || room?.name || String(id), deviceName: (rf: string) => device(rf)?.name || rf };
}

/** roomValue is a room's value of a field, undefined where the read has none. */
function roomValue(value: Record<string, unknown> | undefined, field: string): unknown {
  if (field.startsWith("program.")) return (value?.program as Record<string, unknown> | undefined)?.[field.slice("program.".length)];
  return value?.[field];
}

/** losses are the lines of the devices whose own value, another than their room's, a write to the room replaces. */
function losses(serial: string, plan: ConfigPlan, overview: ConfigOverview): { key: string; device: string; what: string }[] {
  return plan.rooms.flatMap((r) => {
    const n = namesOf(serial, overview, r.room_id);
    return r.devices.flatMap((d) => {
      const own = d.changes.filter((c) => {
        const room = roomValue(n.room?.value as Record<string, unknown> | undefined, c.field);
        return room !== undefined && c.old !== null && JSON.stringify(c.old) !== JSON.stringify(room);
      });
      if (!own.length) return [];
      return [{ key: d.rf_address, device: n.deviceName(d.rf_address), what: own.map((c) => fieldName(c.field) + " " + valueText(c.field, c.old)).join("; ") }];
    });
  });
}

/** Changes are a room's changes, the same change of several devices once. */
function Changes({ devices, deviceName }: { devices: ConfigPlan["rooms"][number]["devices"]; deviceName: (rf: string) => string }) {
  const lines = new Map<string, { field: string; old: unknown; new: unknown; who: string[] }>();
  for (const d of devices) {
    for (const c of d.changes) {
      const key = JSON.stringify([c.field, c.old, c.new]);
      const line = lines.get(key) || { ...c, who: [] };
      line.who.push(deviceName(d.rf_address));
      lines.set(key, line);
    }
  }
  return (
    <ul class="house-changes small">
      {[...lines].map(([key, l]) => (
        <li key={key}>
          <span class="muted">{l.who.join(", ")}: </span>
          {fieldName(l.field)}: {valueText(l.field, l.old)} → <strong>{valueText(l.field, l.new)}</strong>
        </li>
      ))}
    </ul>
  );
}

/** CubePart is the review of one Cube. */
function CubePart({ serial, r }: { serial: string; r: Read | undefined }) {
  const name = cubeName(serial);
  const locked = lockOf(serial);
  const body = () => {
    if (r?.sent) return <p class="small" role="status">{t("house.review.started")}</p>;
    if (!r) return <p class="muted small">{t("house.loading")}</p>;
    const { plan, overview } = r;
    if (!plan || !overview) return <StateLine text={r.error} ok={false} cls="small" role="alert" />;
    const total = plan.duty_cycle_pct + plan.cost_pct;
    const wakeups = plan.rooms.reduce((n, x) => n + x.wakeups, 0);
    const radiograms = plan.rooms.reduce((n, x) => n + x.radiograms, 0);
    const silent: { key: string; device: OverviewDevice }[] = plan.rooms.flatMap((x) => (namesOf(serial, overview, x.room_id).room?.devices || [])
      .filter((d) => d.silent).map((d) => ({ key: d.rf_address, device: d })));
    const equal = new Map<string, string[]>();
    for (const e of plan.equal) {
      const d = overview.rooms.flatMap((x) => x.devices).find((x) => x.rf_address === e.rf_address);
      equal.set(e.field, [...(equal.get(e.field) || []), d?.name || e.rf_address]);
    }
    return (
      <>
        {r.replanned && <Notice role="alert" text={t("house.review.replanned")} />}
        {r.error && <StateLine text={r.error} ok={false} cls="small" role="alert" />}
        <BudgetLine name={name} used={plan.duty_cycle_pct} added={plan.cost_pct} ceiling={plan.ceiling_pct} />
        {losses(serial, plan, overview).map((l) => <Notice key={l.key} cls="house-loses" text={t("house.review.loses", { device: l.device, what: l.what })} />)}
        {plan.rooms.map((x) => {
          const n = namesOf(serial, overview, x.room_id);
          return (
            <div key={x.room_id} class="house-room">
              <p class="house-room-name">{n.name}</p>
              <Changes devices={x.devices} deviceName={n.deviceName} />
            </div>
          );
        })}
        {!!equal.size && (
          <p class="muted small house-equal">{t("house.review.equal", { list: [...equal].map(([f, who]) => fieldName(f) + " (" + who.join(", ") + ")").join("; ") })}</p>
        )}
        {silent.map((s) => (
          <Notice key={s.key} cls="house-silent" text={t(s.device.out_of_date ? "house.review.outOfDate" : "house.review.silent", { device: s.device.name || s.key })} />
        ))}
        <p class="small house-cost">{t("house.review.cost", { wakeups: tn("house.wakeups", wakeups), radiograms: tn("house.radiograms", radiograms), cost: plan.cost_pct, now: plan.duty_cycle_pct })}</p>
        <p class="muted small">{t("house.review.ceiling", { n: plan.ceiling_pct })}</p>
        {total > plan.ceiling_pct && <Notice cls="house-waits" text={t("house.review.waits", { total, n: plan.ceiling_pct })} />}
        <p class="muted small house-backup">{t(plan.backup ? "house.review.backup" : "house.review.noBackup", { cost: plan.cost_pct })}</p>
      </>
    );
  };
  return (
    <section class="house-cube" aria-label={name}>
      <h4>{name}</h4>
      {locked && !r?.sent && <Notice cls="house-held" text={lockWords(serial)} />}
      {body()}
    </section>
  );
}

/** Review is the dialog's content for v. */
export function Review({ v }: { v: Extract<View, { kind: "review" }> }) {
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
        if (stillSession(n)) setRead((all) => ({ ...all, [item.serial]: r }));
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
        left = true;
        const next = (e as Error & { code?: string }).code === "config_plan_changed"
          ? { ...(await readCube(item)), replanned: true }
          : { ...read[item.serial], error: (e as Error).message };
        if (!stillSession(n)) return;
        setRead((all) => ({ ...all, [item.serial]: next }));
      }
    }
    setBusy(false);
    // closed meanwhile, it stays closed: the run goes on, and its end is said
    if (!left && started.length && view.peek() === v) show(...started);
  };
  return (
    <div class="house-review">
      {v.items.map((i) => <CubePart key={i.serial} serial={i.serial} r={read[i.serial]} />)}
      <div class="actions">
        <button ref={cancel} type="button" class="house-cancel" onClick={closeView}>{t("action.cancel")}</button>
        <button type="button" {...busyProps("house-send primary", busy, !ready.length)} onClick={() => void sendAll()}>{t("house.review.send")}</button>
      </div>
    </div>
  );
}
