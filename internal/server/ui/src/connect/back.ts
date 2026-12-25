// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/back.ts
 *
 * The apps' connect page's Back (AP AppPages v2.1, Block 23; moved whole from connect.js's section "Back"): what the page tells
 * the app is open (panelShown, boxes, anyOpen, syncBack) and what Back closes, the topmost layer first (onBack, closeTop,
 * initBack).
 */

import { untracked } from "@preact/signals";
import { firstPage, focusLinks, pageNow, showPage } from "./pages";
import { sheets } from "./queue";
import { closeSettingsAsked } from "./settings";
import { closeSheet, sheetOpen } from "./sheets";
import { back, can, conn } from "./state";

// panelShown notes that a server's settings panel ("settings") was opened,
// or closed, and tells the app what is open (syncBack).
export function panelShown(name: string, on: boolean) {
  const rest = conn.panels.filter((x) => x !== name);
  conn.panels = on ? [...rest, name] : rest;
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
// is one), a dialog (the fingerprint, move and link sheets; the password's is
// a box of the shared parts), a sheet asked or waiting (the queue, AP
// AppPages v2.2, Block 33: one that closed leaves it open until the next has
// opened, so that Back is never told nothing is open between two sheets), a
// panel, the settings' question among them, a page other than the first.
function anyOpen(): boolean {
  return boxes() > 0 || sheetOpen() || sheets.active || sheets.waiting.length > 0 || pageNow() !== firstPage() || conn.panels.length > 0;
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
  conn.bridge!.backOpen!(open).catch(() => {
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

// closeTop closes what Back closes, the topmost first: the sheet that is
// open (one at a time, AP AppPages v2.2, Block 33), the fingerprint sheet as
// its Cancel does (askTrust resolves false), the move sheet as its Not now
// does, the link's as its Cancel does, the next that waits then opening;
// while one closes and the next is not open yet, Back does nothing more; then
// a floating box, among them the password's dialog
// and the ☰, as Escape closes it (MassimoParts.closeTop; askPassword
// resolves null), the focus going back to the button where it was in the box
// or on the button, a held one staying, before the panel under it (D3-A,
// D13-A); else a page other than the first, which Back shows the first page
// instead (Servers once a server is
// saved); else a server's settings, with changes asking first, the focus
// where its own close puts it.
export function closeTop() {
  if (closeSheet()) return;
  if (sheets.active) return; // the hand-over: a sheet closed, the next not open yet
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
  if (parts && typeof parts.watch === "function") parts.watch(() => untracked(syncBack));
}
