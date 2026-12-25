// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/failures.ts
 *
 * Where a failure of an action started from a server's settings is said on the apps' connect page (AP AppPages v2.2, Block 32;
 * carried into a module of its own by Block 34): on the settings' line while it can be seen, else in a toast, and taken back
 * once the same thing works. Sign out, Forget login, Store login, Remove and Save all go through it.
 */

import { hostOf } from "./addresses";
import { conn, say, serverById } from "./state";
import type { Server } from "./types";

// failed says the failure of an action started from a server's settings
// (AP AppPages v2.2, Block 32, D46-A, D47-A, D48-A): on the line msg while
// that line can be seen (lineSeen), that is while its panel is the open one,
// its section the one shown and the list the page shown, else (✕ or Back
// closed the panel, other settings opened meanwhile, a switch to another tab
// hid the section, another page hid the list, or the call came from a row's
// ⋯) in a toast that names the server, whose text has the key `ofKey`. The
// line is the panel's own for as long as it is open: no redraw
// replaces it. A null `key` writes the error as it is, a text already worded
// (D48-A).
//
// What it writes on a line is recorded, per line, with the server, the action
// ("signOut", "forget" or "keep") and showResult's takeBack, so that a later
// success of the same action for the same server takes the line back
// (failureGone) while the line still says it (D49-A), and a Sign out that
// works takes a failed Store login's line too, which speaks of a session the
// app no longer holds (D51-A). A failed Save is said
// on Connection's own line (form.say), which the settings take along as they
// close on a Save that works.
export function failed(msg: HTMLElement | null, s: Server | null, action: string, key: string | null, ofKey: string, error: string) {
  if (lineSeen(msg)) {
    const takeBack = showResult(msg!, key ? t(key, { error }) : error, false);
    conn.lineFailures.set(msg!, { id: s ? s.id : "", action, takeBack });
    return;
  }
  const now = (s && serverById(s.id)) || s; // as the list holds it now: a rename saved meanwhile shows
  const name = now ? now.name || hostOf(now.lan || now.remote) : "";
  say(t(ofKey, { name, error }), { kind: "error" });
}

// failureGone takes back the open settings' failure line of any of the
// actions given, which a success has just made untrue: the action that
// worked, and after a Sign out "keep" too, a failed Store login's line
// speaking of a session the app no longer holds (D51-A). It does so for the
// server id (any server where id is not given: Sign out of all, Forget all),
// while the line still says it: a message the line was given since stays, and one
// its × closed is gone already. A line in a section not shown is taken back
// too (AP AppPages v2.2, Block 32, D49-A).
export function failureGone(actions: string[], id?: string) {
  for (const [msg, f] of conn.lineFailures) {
    const gone = !conn.panel || !conn.panel.contains(msg); // a line of settings that are gone
    if (!gone && (!actions.includes(f.action) || (id && f.id !== id))) continue;
    conn.lineFailures.delete(msg);
    if (!gone) f.takeBack();
  }
}

// lineSeen reports whether an element of the open settings, a message line
// or Connection's form, can be seen: its panel is the open one and nothing
// that holds it is hidden, neither its section (another tab shown) nor the
// list around it (another page shown, Add server or Settings, which leaves
// the settings open: renderPages). The element's own `hidden` does not count:
// a line with nothing to say has it.
export function lineSeen(el: Element | null): boolean {
  if (!el || !conn.panel || !conn.panel.contains(el)) return false;
  return !el.parentElement!.closest(".hidden");
}
