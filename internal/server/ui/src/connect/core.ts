// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/core.ts
 *
 * The server on the phone on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the server
 * on the phone (Block 7 of AP MobileApp)"): its card, where the app has it built in, its state and its Start and Stop
 * (coreDo, initCore; the card is a part, corecard.tsx, Block 29).
 */

import { renderCore } from "./corecard";
import { $, conn } from "./state";
import type { CoreCalls, CoreStatus } from "./types";

// coreCalls is the server on the phone's calls where the app has it built in, else null.
export function coreCalls(): CoreCalls | null {
  const core = conn.bridge && conn.bridge.core;
  return core && typeof core.status === "function" ? core : null;
}

export async function coreDo(btn: HTMLElement, fn: () => Promise<CoreStatus | undefined>) {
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
  const core = coreCalls();
  if (!core) return;
  $("core-card").classList.remove("hidden");
  try {
    renderCore(await core.status());
  } catch (e: any) {
    renderCore({ running: false, error: e.message });
  }
}
