// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/units/commands.ts
 *
 * The commands this page sent to heating units and how each went (AP
 * HeatSource v1.3, Block 6, D43-A): kept per field and action, in this page's
 * memory alone, so that a reload and another page show none. A command is
 * asked about (GET /api/v1/commands/{id}) until it has ended. A field whose
 * command was taken keeps showing the value sent until its unit reports
 * another value than at the press, or for HOLD_MS: the source's confirmation
 * and its report are two requests, in either order, and a source may round.
 */

import { signal } from "@preact/signals";
import type { Command, Unit, UnitAccepted } from "../api";
import type { Outcome } from "../shared/action";
import { session, stillSession } from "../shared/session";
import { units } from "../shared/units";

/** How long a value taken is shown while the unit does not report it. */
const HOLD_MS = 5000;
/** How long after a command was taken a read that keeps failing gives up. */
const GIVE_UP_MS = 90000;

/** One command of a field or an action. */
export interface Cmd {
  /** Which command it is: a later one of the same item replaces it. */
  seq: number;
  phase: "waiting" | "done" | "failed";
  /** A field's value as sent, and as reported when it was sent. */
  value?: unknown;
  before?: unknown;
  /** The value sent is shown in place of the reported one. */
  hold: boolean;
  /** The line of how it ended, once it has. */
  result: Outcome | null;
}

/** The commands by cmdKey. */
export const commands = signal<ReadonlyMap<string, Cmd>>(new Map());

let numbered = 0;

/** cmdKey names a unit's field ("field:<key>") or action ("action:<key>"). */
export function cmdKey(unit: string, item: string): string {
  return unit + "/" + item;
}

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

function write(key: string, c: Cmd): void {
  commands.value = new Map(commands.value).set(key, c);
}

/** forgetCommands forgets every command, or those of one unit. */
export function forgetCommands(unit?: string): void {
  if (!commands.value.size) return;
  commands.value = unit === undefined ? new Map() : new Map([...commands.value].filter(([k]) => !k.startsWith(unit + "/")));
}

/** settleHolds takes the reported value for every field that reports another than at its command's press. */
export function settleHolds(list: Unit[]): void {
  for (const [key, c] of commands.value) {
    if (!c.hold) continue;
    const slash = key.indexOf("/");
    const u = list.find((x) => x.id === key.slice(0, slash));
    const field = key.slice(slash + "/field:".length);
    if (u && !same(u.values[field], c.before)) write(key, { ...c, hold: false });
  }
}

/** refusedText is the words of a command that did not succeed, by its result. */
function refusedText(c: Command): string {
  const r = (c.result || {}) as { code?: string; error?: string; params?: Record<string, unknown> };
  const text = refusalText(r, "", r.error || t("heatunit.unknownResult"));
  // the source's own words; without any, the server puts its English sentence there, which is not said twice
  return r.code === "unit_refused" && r.error && r.error !== I18N.en["err.unit_refused"] ? text + ": " + r.error : text;
}

/**
 * sendCommand sends a field's or an action's command by send and follows it;
 * it resolves once the server has answered the send. sent is a field's value
 * and the one reported at the press.
 */
export async function sendCommand(unit: string, item: string, send: () => Promise<UnitAccepted>, sent?: { value: unknown; before: unknown }): Promise<void> {
  const key = cmdKey(unit, item);
  const n = session();
  const seq = ++numbered;
  write(key, { seq, phase: "waiting", value: sent?.value, before: sent?.before, hold: false, result: null });
  const live = () => stillSession(n) && commands.value.get(key)?.seq === seq;
  const end = (ok: boolean, text: string) => {
    const c = commands.value.get(key) as Cmd;
    const u = units.value.find((x) => x.id === unit);
    const hold = ok && !!sent && !!u && same(u.values[item.slice("field:".length)], sent.before);
    write(key, { ...c, phase: ok ? "done" : "failed", hold, result: { text, ok } });
    if (hold) {
      setTimeout(() => {
        const now = commands.value.get(key);
        if (now?.seq === seq && now.hold) write(key, { ...now, hold: false });
      }, HOLD_MS);
    }
  };
  let id: string;
  try {
    id = (await send()).id;
  } catch (e) {
    if (live()) end(false, (e as Error).message);
    return;
  }
  if (live()) void follow(id, live, end);
}

/** follow asks about a command until it has ended, every second for five, then every three. */
async function follow(id: string, live: () => boolean, end: (ok: boolean, text: string) => void): Promise<void> {
  const taken = Date.now();
  let failing = 0;
  for (;;) {
    const pace = Date.now() - taken < 5000 ? 1000 : 3000;
    await new Promise((done) => setTimeout(done, failing ? Math.min(pace * 2 ** failing, 15000) : pace));
    if (!live()) return;
    let c: Command;
    try {
      c = await api<Command>("GET", "api/v1/commands/" + encodeURIComponent(id));
    } catch (e) {
      if (!live()) return;
      const status = (e as { status?: number }).status ?? 0;
      if (status >= 400 && status < 500 && status !== 401 && status !== 429) return end(false, (e as Error).message);
      if (Date.now() - taken > GIVE_UP_MS) return end(false, t("heatunit.unknownResult"));
      failing++;
      continue;
    }
    if (!live()) return;
    failing = 0;
    if (c.state === "queued" || c.state === "sent") continue;
    return c.state === "acknowledged" ? end(true, t("heatunit.done")) : end(false, refusedText(c));
  }
}
