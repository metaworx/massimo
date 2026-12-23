// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/queue.ts
 *
 * The sheets' queue of the apps' connect page (AP AppPages v2.2, Block 33; carried into a module of its own by Block 34).
 * The three sheets (fp-dialog, move-dialog, link-dialog) are asked one at a time: a sheet asked while one is asked or open
 * waits in this queue, in the order asked, and opens when the open one has closed, whichever way, its ask settling as it
 * always did. Every ask's promise settles. The open sheet shows what waits (paintSheets). The question of a move and that of a
 * public address never queue: askMove and askRemote do not ask while a sheet
 * is asked, open or waiting; the question of plain HTTP (add.ts), which the
 * move sheet asks too, waits its turn like any other. A sheet that cannot be drawn or opened rejects its ask
 * (sheets.tsx, Sheet.fail; Block 34), so that it too settles and the next one opens.
 */

import { syncBack } from "./back";
import { paintWaiting } from "./sheets";
import type { SheetId } from "./types";

interface Waiting {
  id: SheetId;
  show: () => Promise<unknown>;
  resolve: (v: unknown) => void;
  reject: (e: unknown) => void;
}

export const sheets = {
  active: false, // a sheet is asked: from its turn until its promise settled
  id: "" as SheetId | "", // the open sheet's dialog id
  waiting: [] as Waiting[], // in the order asked
  joined: 0, // the asks that had to wait, which the frames pulse for
};

// inSheets asks the sheet id, show being the function that draws it and
// shows it, returning its promise; it is called at the sheet's turn, at once
// where no sheet is asked. An error of show, thrown or its promise rejected,
// as a sheet that cannot be drawn or opened rejects it, reaches the caller of
// inSheets.
export function inSheets<T>(id: SheetId, show: () => Promise<T>): Promise<T> {
  return new Promise<T>((resolve, reject) => {
    sheets.waiting.push({ id, show, resolve: resolve as (v: unknown) => void, reject });
    nextSheet();
    if (sheets.waiting.length) sheets.joined++; // it waits: the frames pulse
    paintSheets();
  });
}

// nextSheet opens the next sheet that waits, where none is asked.
function nextSheet() {
  if (sheets.active || !sheets.waiting.length) return;
  const next = sheets.waiting.shift()!;
  sheets.active = true;
  sheets.id = next.id;
  const done = (settle: (v: unknown) => void, v: unknown) => {
    sheets.active = false;
    sheets.id = "";
    settle(v);
    nextSheet();
    paintSheets();
    syncBack(); // what anyOpen held open while the sheets changed over is told as it is now
  };
  try {
    next.show().then((v) => done(next.resolve, v), (e) => done(next.reject, e));
  } catch (e) {
    done(next.reject, e);
  }
}

// paintSheets shows the open sheet how many wait behind it: the frames and
// the line, none on the others; the frames pulse for each ask that joined the
// queue (sheets.joined), not for a sheet that opens while others wait.
function paintSheets() {
  paintWaiting(sheets.id, sheets.waiting.length, sheets.joined);
}

// The name the tests read by name stays on window (AP AppPages v2.2, Block 34; D37-A): test_connect.py.
Object.assign(window, { sheets });
