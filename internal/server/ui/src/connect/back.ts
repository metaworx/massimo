// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/back.ts
 *
 * The apps' connect page's Back (AP AppPages v2.1, Block 23; moved whole from connect.js's section "Back"): what the page tells
 * the app is open (panelShown, boxes, anyOpen, syncBack) and what Back closes, the topmost layer first (onBack, closeTop,
 * initBack).
 */

import { firstPage, focusLinks, pageNow, showPage } from "./pages";
import { closeSettingsAsked } from "./settings";
import { $, back, can, conn } from "./state";

// panelShown notes that a server's settings panel ("settings") was opened,
// or closed, and tells the app what is open (syncBack).
export function panelShown(name: string, on: boolean) {
  conn.panels = conn.panels.filter((x) => x !== name);
  if (on) conn.panels.push(name);
  syncBack();
}

// boxes is the number of floating boxes open (MassimoParts.open of
// src/shared/popup.ts): a question that floats from a button, a dialog of
// the shared parts; 0 where the bundle is not loaded.
function boxes(): number {
  const parts = window.MassimoParts;
  return parts && typeof parts.open === "function" ? parts.open() : 0;
}

// anyOpen reports whether anything is open that Back closes: a box (the ☰
// is one), a dialog (the fingerprint sheet, the move sheet; the password's is
// a box of the shared parts), a panel, the settings' question among them, a
// page other than the first.
function anyOpen(): boolean {
  return boxes() > 0 || $<HTMLDialogElement>("fp-dialog").open || $<HTMLDialogElement>("move-dialog").open || $<HTMLDialogElement>("link-dialog").open || pageNow() !== firstPage() || conn.panels.length > 0;
}

// syncBack tells the app, through backOpen (contract version 10), whether
// anything is open, ahead of the Back that would reach it: the app's back
// callback is on while it is, and leaves the app while it is not. Told when
// the state changes alone, and once at the first call; a call that failed
// is told again at the next change.
export function syncBack() {
  if (!can("backOpen")) return;
  const open = anyOpen();
  if (open === back.told) return;
  back.told = open;
  conn.bridge!.backOpen(open).catch(() => {
    if (back.told === open) back.told = null;
  });
}

// onBack takes the app's event back, its Back with the page's state open:
// the top layer closes (closeTop), and the page tells its state again, as
// a layer that stays (a box held, the settings asking) leaves it open.
export function onBack() {
  closeTop();
  syncBack();
}

// closeTop closes what Back closes, the topmost first: the fingerprint
// sheet, as its Cancel does (askTrust resolves false) and the move sheet as
// its Not now does; then a floating box, among them the password's dialog
// and the ☰, as Escape closes it (MassimoParts.closeTop; askPassword
// resolves null), the focus going back to the button where it was in the box
// or on the button, a held one staying, before the panel under it (D3-A,
// D13-A); else a page other than the first, which Back shows the first page
// instead (Servers once a server is
// saved); else a server's settings, with changes asking first, the focus
// where its own close puts it.
export function closeTop() {
  for (const id of ["fp-dialog", "move-dialog", "link-dialog"]) {
    if ($<HTMLDialogElement>(id).open) {
      $<HTMLDialogElement>(id).close();
      return;
    }
  }
  if (boxes() > 0) {
    window.MassimoParts.closeTop();
    return;
  }
  if (pageNow() !== firstPage()) {
    showPage(null);
    focusLinks();
    return;
  }
  if (!conn.panels.includes("settings")) return;
  if (!conn.open) panelShown("settings", false); // gone by other means: nothing to close
  else closeSettingsAsked();
}

// initBack wires Back: the floating boxes' (MassimoParts.watch), the ☰
// among them, opening and closing tell the app what is open.
export function initBack() {
  const parts = window.MassimoParts;
  if (parts && typeof parts.watch === "function") parts.watch(syncBack);
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// TEMPORARY: each goes once the last section that reads it has moved, with connect.js.
Object.assign(window, { syncBack, onBack, initBack });
