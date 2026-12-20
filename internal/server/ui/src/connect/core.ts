// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/core.ts
 *
 * The server on the phone on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the server
 * on the phone (Block 7 of AP MobileApp)"): its card, where the app has it built in, its state and its Start and Stop
 * (renderCore, coreDo, initCore).
 */

import { hostOf } from "./addresses";
import { plainState } from "./found";
import { $, conn } from "./state";
import type { CoreStatus } from "./types";

export function renderCore(st: CoreStatus | undefined) {
  const s: CoreStatus = st || {};
  let text = t("connect.coreStopped");
  if (s.running) text = t("connect.coreRunning", { address: hostOf(s.address || "") });
  else if (s.error) text = t("connect.coreError", { error: s.error });
  plainState($("core-status"), text);
  setOff($("core-start"), !!s.running);
  setOff($("core-stop"), !s.running);
}

async function coreDo(btn: HTMLElement, fn: () => Promise<CoreStatus | undefined>) {
  try {
    const st = await whileBusy(btn, fn);
    if (st) renderCore(st);
  } catch (e: any) {
    renderCore({ running: false, error: e.message });
  }
}

// initCore shows the card of the server on the phone where the app has
// it built in.
export async function initCore() {
  const core = conn.bridge!.core;
  if (!core || typeof core.status !== "function") return;
  $("core-card").classList.remove("hidden");
  $("core-start").addEventListener("click", (ev) => coreDo(ev.currentTarget as HTMLElement, () => core.start()));
  $("core-stop").addEventListener("click", (ev) => coreDo(ev.currentTarget as HTMLElement, () => core.stop()));
  try {
    renderCore(await core.status());
  } catch (e: any) {
    renderCore({ running: false, error: e.message });
  }
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// TEMPORARY: each goes once the last section that reads it has moved, with connect.js.
Object.assign(window, { renderCore, initCore });
