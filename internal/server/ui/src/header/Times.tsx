// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/header/Times.tsx
 *
 * The reads' times, from the header's one clock (clock.ts): in the pile's
 * list under Refresh now, two columns, when the server last replied (when
 * a Cube was read is in its card's ⋯), how long ago with its time of day
 * as its tooltip, and the current time, the times right-aligned.
 */

import { clockOf, fmtAgo, now, repliedAt } from "./clock";
import { useLook } from "../shared/look";

/**
 * ListTimes are Refresh now's second line, two rows of a label and its
 * time; they move on with the header's clock while the list is open
 * (open), and stand still while it is closed, so that a closed list is
 * not drawn again each second.
 */
export function ListTimes({ open }: { open: boolean }) {
  useLook();
  // the clock read, and so followed, only while the list is open
  const at = open ? now.value : now.peek();
  const server = repliedAt();
  return (
    <span class="read-times">
      <span>{t("header.serverReplied")}</span>
      <span title={clockOf(server)}>{fmtAgo(server, at)}</span>
      <span>{t("header.timeNow")}</span>
      <span>{clockOf(at)}</span>
    </span>
  );
}
