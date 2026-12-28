// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/discover.ts
 *
 * The search for Cubes on the LAN, which the header's Cube choice and
 * System settings → Cubes both start.
 */

import type { Discovery } from "../api";
import { live } from "./live";
import { can } from "./me";
import { session, stillSession } from "./session";

/** The search, while it runs. */
export const discovery = live({ running: false });

/**
 * discoverCubes asks the server to search the LAN for Cubes (about two
 * seconds), what started it saying so meanwhile, then reloads the
 * list and says what it found in a message at the page's foot (showToast
 * of components.js): Cubes found with Show, which opens them in System
 * settings for a role with cubes, as their entries in the list do, a
 * question, which stays until answered or closed; a failed search an
 * error. A list that cannot be read after the search leaves it gone well:
 * what was found is said, then why (as shared/action.ts says it), with
 * Show where the list as it stood holds one of those found.
 */
export async function discoverCubes(): Promise<void> {
  if (discovery.running) return;
  discovery.running = true;
  const sn = session();
  try {
    const res = await api<Discovery | null>("POST", "api/v1/cubes/discover");
    if (!stillSession(sn)) return; // an answer after a sign-out reloads nothing and says nothing
    let unread = "";
    try {
      await loadCubes();
    } catch (e) {
      unread = " " + t("msg.cannotLoad", { error: (e as Error).message });
    }
    if (!stillSession(sn)) return;
    const found = ((res && res.found) || []).filter((c) => !isConfigured(c));
    const n = found.length;
    // Show opens the list's found Cubes: none of these in it, nothing to show
    const listed = found.some((c) => state.found.some((f) => f.serial === c.serial));
    const show = listed && can("cubes") ? { label: t("discover.show"), run: showFound } : null;
    let said = n ? tn("discover.found", n) : t("discover.none");
    if (unread) said = said.replace(/\.?$/, ".") + unread; // "found" ends without a stop
    showToast(said, { kind: "info", buttons: show ? [show] : [] });
  } catch (e) {
    if (!stillSession(sn)) return;
    showToast(t("discover.failed", { error: (e as Error).message }), { kind: "error" });
  } finally {
    discovery.running = false;
  }
}
