// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/log/index.tsx
 *
 * The log as a part (AP UiParts, Block 11): its page drawn once into its
 * section (#logview) at app.js' init and updated in place; its address
 * of its own handed to the pages' store (ownAddress), which reads it at a
 * reload, a link, back and forward and tells the log when it is shown;
 * the log's open alerts handed to ☰ (alerts.ts). The plain code calls
 * MassimoParts.log (app.js' stream, poll, loads and language), and the
 * UI tests read its state and its alerts there.
 */

import { effect, untracked } from "@preact/signals";
import { minuteNow } from "../shared/clock";
import { me, cubelessOf } from "../shared/me";
import { ownAddress } from "../shared/pages";
import { mounter, register } from "../shared/region";
import { logRangeStart, upperFirst } from "./text";
import { forgetBlocks } from "./blocks";
import { forgetLogAlerts, logAlerts, loadLogAlerts, renderLogSign } from "./alerts";
import { logHash, readLogHash } from "./address";
import { LOG_KINDS } from "./kinds";
import type { LogEvent, LogLine } from "./lines";
import { Log } from "./Log";
import { logState } from "./state";
import { completeEntries, foldSetpoints, readSetpoints, setpointRow, setpointSource, setpointText, setpointUntil } from "../shared/setpoints";
import { leaveSetpoints } from "./setpointsStore";
import {
  apartmentEvent, apartmentResumed, appendLogEvent, fillLogSelects, focusHead, forgetLog, loadLog, logChoicesChanged, logApartmentChosen, logApartmentGone, logCubeChanged, logCubesPolled, logLineMatches, logLoadUsers, logOfChoices,
  logPollSet, logWhoChanged, pollLog, pruneLogRange, renderLog, serverEvent,
} from "./store";

export { serverEvent } from "./store";

/** signedOut forgets the log of the user who was signed in, but its choices, which are its address (MassimoParts.signedOut, index.ts; UiParts D209). */
export function signedOut(): void {
  forgetLog();
  forgetBlocks();
  forgetLogAlerts();
}

const mount = mounter("logview", () => <Log />);

// Each minute of the page the lines a time range no longer holds go.
effect(() => {
  if (minuteNow.value) untracked(() => pruneLogRange());
});

// Who is in, followed while the log is shown: a log opened before who is
// in was known gets its who choice once it is, and another user's
// sign-in reads the choice for them (logWhoChanged).
effect(() => {
  if (me.value) {
    untracked(() => {
      logWhoChanged(); // nobody known: nothing to read for
      logPollSet(); // the poll follows who is in: a user bounded polls /log, as under All Cubes (AP Apartments v1.5, Block 10, part 10a)
    });
  }
});

// The log's address of its own: read from an address of the log, written
// for it (a device the Cube does not have goes before the address takes
// it), told whether the log is shown, then that it was opened.
ownAddress("log", {
  read: readLogHash,
  write: () => {
    fillLogSelects();
    return logHash();
  },
  shown: (on) => {
    logState.open = on;
    if (!on) leaveSetpoints(); // the log opens plain again
    logPollSet();
  },
  opened: () => {
    loadLog();
    logLoadUsers();
  },
});

/** The functions the plain code calls, MassimoParts.log; the UI tests read state, alerts, matches, ofChoices, rangeStart, upperFirst and setpoints. */
const log = register("log", {
  /** state is what the log keeps (log/state.ts). */
  state: logState,
  /** alerts are the log's open alerts, each with whether it is seen (log/alerts.ts; the UI tests). */
  alerts: logAlerts,
  /** kinds are the kinds of event the server sends (app.js connectEvents). */
  kinds: LOG_KINDS,
  /** mount draws the log's page into its section (app.js init). */
  mount(): void {
    mount();
  },
  /** focusHead gives the log's title the focus in the drawing that follows (the first owner's toast's Show, signin/Owner.tsx). */
  focusHead,
  /** event adds a live event of the stream (app.js connectEvents). */
  event(ev: LogEvent): void {
    appendLogEvent(ev);
  },
  /** apartmentEvent and apartmentResumed follow the apartment's stream (app.js connectAptEvents). */
  apartmentEvent,
  apartmentResumed,
  render: renderLog,
  load: loadLog,
  poll: pollLog,
  prune: pruneLogRange,
  cubesPolled: logCubesPolled,
  cubeChanged: logCubeChanged,
  apartmentChosen: logApartmentChosen,
  /** apartmentGone forgets the lines and the open alerts read, as a user limited to apartments has lost one (app.js forgetLost), and reads them anew. */
  apartmentGone(): void {
    forgetLogAlerts(); // an answer that the alerts are being worked out would keep those read before
    logApartmentGone();
    void loadLogAlerts();
  },
  /** cubeKnown loads the log shown before the page knew a Cube (app.js loadCubes): nothing of its choices is reset. Nothing for a user limited to apartments. */
  cubeKnown(): void {
    if (!cubelessOf() && logState.open) void loadLog();
  },
  /** streamOpened reads on where a Cube's stream opened with nothing to say what was written before (app.js connectEvents); nothing for a user limited to apartments. */
  streamOpened(): void {
    if (!cubelessOf()) serverEvent({ kind: "resync" });
  },
  selects: fillLogSelects,
  choicesChanged: logChoicesChanged,
  loadAlerts: loadLogAlerts,
  sign: renderLogSign,
  matches: (line: LogLine) => logLineMatches(line),
  ofChoices: (line: LogLine) => logOfChoices(line),
  rangeStart: logRangeStart,
  upperFirst,
  /** The setpoint changes' rows, entries and words (shared/setpoints.ts; the UI tests). */
  setpoints: { row: setpointRow, fold: foldSetpoints, complete: completeEntries, text: setpointText, source: setpointSource, until: setpointUntil, read: readSetpoints },
});

/** MassimoParts.log, as index.ts declares it. */
export type LogPart = typeof log;
