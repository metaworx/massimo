// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/log/store.ts
 *
 * What the log is drawn from, read and kept (AP UiParts, Block 11; line
 * for line from log.js): one Cube's events from GET …/log, or
 * every Cube's from GET /api/v1/log under All Cubes, newest first, a page
 * at a time with Older at the bottom back through the server's log, the
 * live events of the stream coming in at the top (under All Cubes those a
 * poll brings), with a text filter and the choices of Cubes, kind,
 * device, level, who and how far back (the range). Under Open alerts
 * (the level LOG_OPEN, AP OpenAlerts, Block 3) the lines are the open
 * alerts' (alerts.ts), every Cube's and the server's, through the other
 * choices, under one Cube that Cube's alone (D11-A); no range, no
 * Older, no live line: they follow the alerts' answers.
 *
 * The lines are logState.lines; view is the lines drawn, newest first,
 * followed in place: a new line is put on top and the oldest taken out,
 * the whole list worked out again only where log.js drew it again
 * (renderLog). Each line keeps a key while it is the same event
 * (keyLines), so that its element is kept through a load. The scroll of
 * the lines' box is moved at the moments log.js moved it, once the part
 * has drawn (afterDraw). An answer of an older load, choice or Cube is
 * dropped by logState.gen, and one of the session before by its number
 * (shared/session.ts).
 */

import { computed, signal } from "@preact/signals";
import { can, me, stillCube } from "../shared/me";
import { setAddress } from "../shared/pages";
import { session, stillSession } from "../shared/session";
import { apartmentsLeft } from "../shared/roomlog";
import { cubePath } from "../shared/path";
import { LOG_COUNT, LOG_COUNT_RANGE, LOG_LEVELS, LOG_MAX_LINES, LOG_OPEN, LOG_PAGE, LOG_POLL_MS, LOG_POLL_PAGES } from "./kinds";
import { errorLine, type LogEvent, type LogLine, logLine } from "./lines";
import { type CubeRooms, type LogUser, logAll, logState } from "./state";
import { logDeviceName, logDeviceSerial, logKind, logLineCube, logRangeStart, logRoomsOf, logText } from "./text";
import { logHash } from "./address";
import { keepLevelsOf, logAlerts, markLogSeen, onAlertLines, readLogAlerts, settleLogAlert } from "./alerts";
import { cubesHidden, cubesKey, settleChoices } from "./choices";
import { forgetSetpoints, leaveSetpoints, liveSetpoint, loadSetpoints, resyncSetpoints, roomsForSetpoints, setpointsCubeChanged, setpointsOffered } from "./setpointsStore";

/** view is the lines drawn, newest first: those of logState.lines that match the filter and the choices. */
export const view = signal<LogLine[]>([]);

/** The lines' box, which the part hands over as it draws it; null before. */
let box: HTMLElement | null = null;

/** What is done to the box's scroll once the part has drawn the change that queued it. */
const steps: (() => void)[] = [];

/** setBox takes the lines' box from the part (Log.tsx). */
export function setBox(el: HTMLElement | null): void {
  box = el;
}

/** A place in the box: a line's element and how far below the box's top it stands. */
interface Place {
  el: Element | null;
  top: number;
}

/** anchor is where the line the user reads stood before the first new line on top since the last drawing, null for none: lines that come together move the view once. */
let anchor: Place | null = null;

/** drawn runs the scroll steps queued for the drawing just done (Log.tsx, in its layout effect). */
export function drawn(): void {
  anchor = null;
  for (const step of steps.splice(0)) step();
}

/**
 * placeOf is the first line in the box's view and how far below the box's
 * top it stands, among all but the last cut lines (those that are about
 * to go, at the bottom): where the view shows only those, the last line
 * that stays; no element for an empty box.
 */
function placeOf(b: HTMLElement, cut: number): Place {
  const top = b.getBoundingClientRect().top;
  const els = b.children;
  const stays = Math.max(0, els.length - cut);
  for (let i = 0; i < stays; i++) {
    const r = els[i].getBoundingClientRect();
    if (r.bottom > top) return { el: els[i], top: r.top - top };
  }
  const last = stays ? els[stays - 1] : null;
  return last ? { el: last, top: last.getBoundingClientRect().top - top } : { el: null, top: 0 };
}

/** afterDraw queues a step for the box once view's change is drawn; nothing without a box. */
function afterDraw(step: (b: HTMLElement) => void): void {
  const b = box;
  if (b) steps.push(() => step(b));
}

/** scrolled follows the user's scroll of the lines: the view sticks to the newest while at the top. */
export function scrolled(top: number): void {
  logState.stick = top <= 8;
}

/** logAtLevel reports whether a line is at the level chosen or above, any under Open alerts; a line of before the levels counts as info. */
function logAtLevel(line: LogLine): boolean {
  if (logState.level === LOG_OPEN) return true;
  return LOG_LEVELS.indexOf(line.level || "info") >= LOG_LEVELS.indexOf(logState.level);
}

/**
 * logOfCube reports whether a line is of the Cubes chosen, under Open
 * alerts, whose lines are every Cube's and the server's: under one Cube
 * that Cube's alone (D11-A), but where the Cubes choice is left out, with
 * one Cube, every one, the server's with the Cube's. Elsewhere the server
 * answers for the Cubes chosen.
 */
function logOfCube(line: LogLine): boolean {
  if (logState.level !== LOG_OPEN || logAll() || cubesHidden()) return true;
  return !!line.cubeSerial && line.cubeSerial.toUpperCase() === (state.serial || "").toUpperCase();
}

/** logOfChoices reports whether a line is of the source and the user chosen. */
export function logOfChoices(line: LogLine): boolean {
  return (!logState.source || line.source === logState.source) && (!logState.user || (!!line.by && line.by.name === logState.user) || line.realName === logState.user);
}

/**
 * logOfDevice reports whether a line is of the device chosen, named by
 * its S/N or its radio address; a line stored before events carried the
 * S/N is the chosen device's by its radio address on the line's Cube.
 */
function logOfDevice(line: LogLine, key: string): boolean {
  if (!key || line.serial === key || line.device === key) return true;
  const rs = logRoomsOf(line.cubeSerial);
  if (!rs) return false;
  for (const r of rs.rooms) if (r.devices.some((d) => d.serial === key && d.rf_address === line.device)) return true;
  return rs.unlisted.some((d) => d.serial === key && d.rf_address === line.device);
}

/** logInQuery reports whether a line is of the kind and the device chosen, as the server answers them. */
function logInQuery(line: LogLine): boolean {
  return (!logState.kind || line.kind === logState.kind) && logOfDevice(line, logState.device) && logAtLevel(line) && logOfChoices(line);
}

/** logLineMatches reports whether a line is drawn: of the choices, and with the text filter in its words; with anyCube, of every choice but the Cubes. */
export function logLineMatches(line: LogLine, anyCube = false): boolean {
  if (line.kind === "error") return true; // the page's own line: the log could not load
  if (!anyCube && !logOfCube(line)) return false;
  if (logState.kind && line.kind !== logState.kind) return false;
  if (!logOfDevice(line, logState.device) || !logAtLevel(line) || !logOfChoices(line)) return false;
  const f = logState.filter.trim().toLowerCase();
  if (!f) return true;
  const hay = [fmtTimeOfDay(line.time), line.kind, logKind(line.kind), logLineCube(line), line.device, logDeviceSerial(line), logDeviceName(line), logText(line)]
    .join(" ")
    .toLowerCase();
  return hay.includes(f);
}

/** sameEvent reports whether a line is the same event as a live one, which has no id (loadLog, a read on): by sameKey. */
function sameEvent(a: LogLine, b: LogLine): boolean {
  return sameKey(a) === sameKey(b);
}

/** idKey is a line's key by its event's id, with its Cube under All Cubes: ids of two Cubes' memories can be equal. */
function idKey(line: LogLine): string {
  return line.cubeSerial + ":" + line.id;
}

/**
 * sameKey names a line by what makes a live line, which has no id, the
 * same event as a line of a page loaded after it, as loadLog decides it
 * (logSameLine cannot: one has an id, the other none): its time as the
 * server sent it, its kind and its device.
 */
function sameKey(line: LogLine): string {
  return "same:" + line.at + "\u0000" + line.kind + "\u0000" + line.device;
}

/**
 * keyLines gives each line that comes in its key: the one a line it
 * replaces (before) had for the same event, by its id, or for one that
 * came live, without an id, by sameEvent, so that the element of an
 * event once drawn is kept; else its id's. A key the lines kept beside
 * them hold (kept) is not given again, nor one twice: a second line of
 * the same key gets a count after it.
 */
function keyLines(lines: LogLine[], before: LogLine[], kept: LogLine[]): void {
  const was = new Map<string, string>();
  for (const l of before) {
    if (!l.key) continue;
    was.set(l.id ? idKey(l) : sameKey(l), l.key);
  }
  const used = new Set<string>();
  for (const l of kept) if (l.key) used.add(l.key);
  for (const l of lines) {
    if (l.key && !used.has(l.key)) {
      used.add(l.key);
      continue;
    }
    const own = l.id ? idKey(l) : sameKey(l);
    let k = (l.id ? was.get(own) : undefined) || was.get(sameKey(l)) || own;
    for (let n = 2; used.has(k); n++) k = own + "#" + n;
    used.add(k);
    l.key = k;
  }
}

/**
 * draw works view out again from the lines, newest first, and keeps the
 * newest in view where the view sticks to it (renderLog); under Open
 * alerts it counts the lines the Cubes choice alone leaves out
 * (logState.openMore).
 */
function draw(): void {
  const out: LogLine[] = [];
  const open = logState.level === LOG_OPEN;
  let more = 0;
  for (let i = logState.lines.length - 1; i >= 0; i--) {
    const line = logState.lines[i];
    if (logLineMatches(line)) out.push(line);
    else if (open && logLineMatches(line, true)) more++;
  }
  view.value = out;
  logState.openMore = more;
  keepLevelsOf(logState.lines);
  const stick = logState.stick;
  afterDraw((b) => {
    if (stick) b.scrollTop = 0;
  });
}

/** renderLog works the lines shown out again, as the filter matches them now: the rooms came, the language changed; each line follows its data and the language itself. */
export function renderLog(): void {
  roomsForSetpoints();
  draw();
}

/** logCursor is where the next older page starts: the oldest line's id, else its time as the server sent it (a live line of the stream). */
function logCursor(): string | null {
  const first = logState.lines[0];
  if (!first) return null;
  return first.id ? String(first.id) : first.at || null;
}

/** logURL is where a page of the log comes from: every Cube's under All Cubes, else the one chosen Cube's. */
function logURL(): string {
  return logAll() ? "api/v1/log" : cubePath(state.serial || "") + "/log";
}

/**
 * logQuery is the query of a page: the size (LOG_COUNT for the count,
 * else LOG_PAGE), the start of a time range, or the line's id given (a
 * poll's, after which the page reads forward: LOG_PAGE whatever the
 * range, and no time), the kind and the device chosen, and where it
 * starts.
 */
function logQuery(before?: string | null, after?: number): string {
  let q = "?limit=" + (logState.range === LOG_COUNT_RANGE && !after ? LOG_COUNT : LOG_PAGE);
  const start = logRangeStart(logState.range);
  if (after) q += "&after=" + after;
  else if (start) q += "&since=" + encodeURIComponent(start.toISOString());
  if (logState.kind) q += "&kind=" + encodeURIComponent(logState.kind);
  if (logState.source) q += "&source=" + logState.source;
  if (logState.device) q += "&device=" + encodeURIComponent(logState.device);
  if (logState.level !== "info") q += "&level=" + logState.level;
  if (logState.user) q += "&user=" + encodeURIComponent(logState.user);
  if (before) q += "&before=" + encodeURIComponent(before);
  return q;
}

/**
 * appendLogEvent adds a live event of the stream; under All Cubes the
 * polls bring every Cube's (D9-A), and under Open alerts the alerts'
 * answers bring their lines.
 */
export function appendLogEvent(ev: LogEvent): void {
  if (!state.apt) liveSetpoint(ev); // an apartment's view takes its own stream's (apartmentEvent)
  if (logAll() || logState.level === LOG_OPEN) return;
  const line = logLine(ev);
  line.seq = ++logState.liveSeq;
  line.key = "live:" + line.seq;
  if (heldAlready(line)) return;
  addLogLines([line]);
}

/** apartmentEvent takes a live event of the apartment's stream, which the view of setpoint changes alone follows: the log has no line of it. */
export function apartmentEvent(ev: LogEvent): void {
  if (state.apt) liveSetpoint(ev);
}

/** apartmentResumed reads the view of setpoint changes on after the apartment's stream could not resume, or was lost and came back. */
export function apartmentResumed(): void {
  if (state.apt && logState.open && logState.setpoints) void resyncSetpoints();
}

/**
 * isOf reports whether a line read is a live line's event: by the id where
 * the stream gave one; else by sameEvent, a line read standing for one live
 * line (heard), so that a second event alike is a line of its own.
 */
function isOf(read: LogLine, live: LogLine): boolean {
  if (live.id) return read.id === live.id && read.cubeSerial === live.cubeSerial;
  return !read.heard && sameEvent(read, live);
}

/** heldAlready reports whether a read brought a live line's event before the stream did (isOf), and notes it. */
function heldAlready(line: LogLine): boolean {
  const read = logState.lines.find((l) => l.id && isOf(l, line));
  if (read) read.heard = true;
  return !!read;
}

/**
 * addLogLines puts new lines on top, oldest first, but a read's line below
 * the live lines of a later time, which came while it was read; the view is updated
 * in place when it is open, the lines on top, once for the lines that
 * come together, and a view scrolled down keeps the line it shows first
 * where it is. The oldest lines go, at the bottom: with the count, those
 * past the newest LOG_COUNT of the kind and the device chosen; else those
 * past the room: after Older, the room holds the pages fetched and
 * LOG_MAX_LINES more, so that a live event does not take back a page
 * just fetched.
 */
function addLogLines(batch: LogLine[]): void {
  if (!batch.length) return;
  let between = false; // a line went below one held
  for (const l of batch) {
    let at = logState.lines.length;
    while (l.id && !l.seq && at > 0 && logState.lines[at - 1].seq && logState.lines[at - 1].time > l.time) at--;
    if (at < logState.lines.length) between = true;
    logState.lines.splice(at, 0, l);
  }
  let cut = 0;
  if (logState.range === LOG_COUNT_RANGE) {
    for (let i = logState.lines.length - 1, n = 0; i >= 0; i--) {
      if (logInQuery(logState.lines[i]) && ++n > LOG_COUNT) {
        cut = i + 1;
        break;
      }
    }
  } else {
    const room = Math.max(logState.room, LOG_MAX_LINES);
    if (logState.lines.length > room) cut = logState.lines.length - room;
  }
  let gone: LogLine[] = [];
  if (cut) {
    gone = logState.lines.splice(0, cut);
    logState.cursor = logCursor(); // Older goes on from the oldest line kept
    logState.more = logState.range !== LOG_COUNT_RANGE;
    keepLevelsOf(logState.lines);
  }
  if (!logState.open) return;
  const out = new Set(gone);
  const fresh: LogLine[] = [];
  for (let i = batch.length - 1; i >= 0; i--) if (!out.has(batch[i]) && logLineMatches(batch[i])) fresh.push(batch[i]);
  const kept = gone.length ? view.value.filter((l) => !out.has(l)) : view.value; // the view drops them too
  if (!fresh.length && kept === view.value) return;
  if (fresh.length && box && !anchor) {
    // where the line read first stands now, before anything of the box changes
    const place = (anchor = logState.stick ? { el: null, top: 0 } : placeOf(box, view.value.length - kept.length));
    afterDraw((b) => {
      if (logState.stick) b.scrollTop = 0;
      else if (place.el && place.el.isConnected) b.scrollTop += place.el.getBoundingClientRect().top - b.getBoundingClientRect().top - place.top;
    });
  }
  if (between) view.value = logState.lines.filter((l) => logLineMatches(l)).reverse();
  else view.value = fresh.length ? fresh.concat(kept) : kept;
}

/** Whether the lines are the open alerts' (openLines), which another level's load does not keep. */
let alertLinesHeld = false;

/**
 * loadLog replaces the lines with the Cube's newest events of the kind
 * and the device chosen; Older waits for it. An answer that comes after
 * a Clear, another choice, a Cube switch or a sign-out is dropped. The
 * live events that came while it waited follow the page, but for one the
 * page holds already: the server may have stored it before it answered.
 * Under Open alerts it asks for the open alerts instead (loadOpenAlerts);
 * their lines go at once where another level's load begins.
 */
export async function loadLog(): Promise<void> {
  if (logState.setpoints && !setpointsOffered()) fallBack(); // an address of the view opened with no rooms to show
  if (logState.setpoints) return loadSetpoints();
  if (!state.serial && !logAll()) return; // no Cube to follow, but the log of every Cube a Cube-less user reads (logAll)
  logLoadCubeRooms();
  if (logState.level === LOG_OPEN) return loadOpenAlerts();
  if (alertLinesHeld) {
    alertLinesHeld = false;
    logState.lines = [];
    draw();
  }
  const gen = ++logState.gen;
  const n = session();
  const since = logState.liveSeq;
  logState.loading = true;
  let evs: LogEvent[] | null = null;
  let failed: Error | null = null;
  try {
    evs = (await api<LogEvent[]>("GET", logURL() + logQuery())) || [];
  } catch (e) {
    failed = e as Error;
  }
  if (gen !== logState.gen) return;
  logState.loading = false;
  if (!stillSession(n)) return;
  const before = logState.lines;
  const live = before.filter((l) => (l.seq || 0) > since);
  let lines: LogLine[];
  if (failed || !evs) {
    lines = [errorLine(t("log.cannotLoad", { error: failed ? failed.message : "" }))];
    lines[0].key = "error:" + gen;
    logState.cursor = null;
    logState.more = false;
  } else {
    lines = evs.map(logLine);
  }
  // the live lines that came while it waited, but those the page holds already
  const page = lines;
  const kept = live.filter((l) => {
    const held = page.find((x) => isOf(x, l)); // one line for one event
    if (held) held.heard = true;
    return !held;
  });
  if (!failed && evs) {
    keyLines(lines, before, kept);
    logState.lines = lines;
    logState.cursor = logCursor();
    logState.more = logState.range !== LOG_COUNT_RANGE && evs.length >= LOG_PAGE;
  }
  lines = lines.concat(kept);
  logState.lines = lines;
  logState.room = LOG_MAX_LINES;
  logState.stick = true;
  draw();
  flowEnded();
}

/**
 * loadOpenAlerts draws the log's open alerts, under Open alerts: the
 * alerts asked for with their lines (readLogAlerts), which come in place
 * of the log's lines (openLines); another level's lines go at once, the
 * alerts' lines held are drawn through the choices meanwhile. A
 * question that fails says so in the log; an answer that comes after
 * another choice, Clear, a Cube switch or a sign-out is dropped.
 */
async function loadOpenAlerts(): Promise<void> {
  const gen = ++logState.gen;
  const n = session();
  logState.cursor = null;
  logState.more = false;
  if (!alertLinesHeld) logState.lines = [];
  draw(); // the alerts' lines held through the new choices, until the answer
  logState.loading = true;
  const failed = await readLogAlerts(true);
  if (gen !== logState.gen) return;
  logState.loading = false;
  if (!stillSession(n)) return;
  if (failed) {
    const line = errorLine(t("log.cannotLoad", { error: failed.message }));
    line.key = "error:" + gen;
    logState.lines = [line];
    alertLinesHeld = false;
  }
  logState.room = LOG_MAX_LINES;
  logState.stick = true;
  draw();
}

/**
 * openLines takes the open alerts' lines, oldest first, from an answer
 * that has them (alerts.ts, onAlertLines), in place of the log's while
 * it shows Open alerts: every poll's, and after a settle; each line
 * keeps its key, and so its element, while it is the same event.
 */
function openLines(lines: LogLine[]): void {
  if (logState.level !== LOG_OPEN) return;
  keyLines(lines, logState.lines, []);
  logState.lines = lines;
  alertLinesHeld = true;
  if (logState.open) draw();
}

onAlertLines(openLines);

/**
 * loadOlder puts the page before the oldest line under the lines, the
 * view staying where it was; an answer that comes after a Clear, another
 * choice, a Cube switch or a sign-out is dropped. Where the log the lines
 * came from is gone (logGone), it loads the log again instead.
 */
export async function loadOlder(): Promise<void> {
  if (logState.loading || !logState.more || logState.cursor === null || (!state.serial && !logAll()) || logState.level === LOG_OPEN) return;
  const gen = logState.gen;
  const n = session();
  logState.loading = true;
  const gone = await logGone();
  if (gen !== logState.gen) return;
  if (!stillSession(n)) {
    logState.loading = false;
    return;
  }
  if (gone) return loadLog();
  let evs: LogEvent[] | null = null;
  let failed: Error | null = null;
  try {
    evs = (await api<LogEvent[]>("GET", logURL() + logQuery(logState.cursor))) || [];
  } catch (e) {
    failed = e as Error;
  }
  if (gen !== logState.gen) return;
  logState.loading = false;
  if (!stillSession(n)) return;
  if (failed || !evs) {
    showMessage(t("log.cannotLoad", { error: failed ? failed.message : "" }), false, true);
  } else {
    const older = evs.map(logLine);
    keyLines(older, [], logState.lines);
    logState.lines = older.concat(logState.lines);
    logState.more = evs.length >= LOG_PAGE;
    if (evs.length) logState.cursor = logCursor();
    logState.room = logState.lines.length + LOG_MAX_LINES;
  }
  const stick = logState.stick;
  logState.stick = false;
  // the view's place as it is now, not as it was when Older asked: a read on may have added lines on top meanwhile
  const top = box ? box.scrollTop : 0;
  draw();
  logState.stick = stick;
  afterDraw((b) => {
    b.scrollTop = top; // the older lines came in below
  });
  flowEnded();
}

/** logSameLine reports whether two lines are one event: by its id, else (a line without one, as the error line) by its time, kind, device and Cube. */
function logSameLine(a: LogLine, b: LogLine): boolean {
  if (a.id || b.id) return a.id === b.id;
  return a.at === b.at && a.kind === b.kind && a.device === b.device && a.cubeSerial === b.cubeSerial;
}

/** logNewestID is the id of the newest line the view holds of the server's log, 0 for none: a live line of the stream has no id. */
function logNewestID(): number {
  let newest = 0;
  for (const l of logState.lines) if (l.id > newest) newest = l.id;
  return newest;
}

/**
 * logGone reports whether the log the lines came from is no longer the
 * server's: the server answers 409 to the newest line's id as after=,
 * a line its log never gave out (AP LogCursor v1.0, D3-A). That is a
 * Cube served for this run that has gained its row in the store, whose
 * log is then the store's, its ids far below those of the lines it kept
 * in memory, so that a page before the oldest line would be the store's
 * newest, shown under the lines as if older; a store restored from an
 * older copy; a server without a store restarted with its clock set
 * back. The prune never makes one, since it keeps the log's newest row
 * (AP LogEdges, D5-A); a line it removed gives no sign (LogCursor's
 * D4-A). A question that fails says nothing is gone.
 */
async function logGone(): Promise<boolean> {
  const newest = logNewestID();
  if (!newest) return false;
  try {
    await api("GET", logURL() + "?limit=1&after=" + newest);
    return false;
  } catch (e) {
    return (e as { status?: number }).status === 409;
  }
}

/**
 * readOn asks for the lines after the newest one by its id (AP LogCubes
 * v1.0, D9-A; AP LogCursor v1.0, D6-A): under All Cubes the poll's,
 * every Cube's; page after page while a page is full, so that each comes
 * once, a burst longer than a page too; a log without a line of the
 * server's asks for its newest page, as loadLog does. A line at or below
 * the cursor is dropped: a server before after= answers its newest page,
 * which may reach back before a time range; so is one a live line of the
 * stream holds already (sameEvent). The lines the log does not hold yet
 * come in on top as live lines do, together, once the pages are in. Past
 * LOG_POLL_PAGES full pages, and at a 409, a line the server's log never
 * gave out (logGone), it loads the log again instead. An answer that
 * comes after a new page, another choice, Clear or a sign-out is
 * dropped; one that fails otherwise leaves the rest to the next read.
 */
async function readOn(all: boolean): Promise<void> {
  const gen = logState.gen;
  const n = session();
  const current = () => gen === logState.gen && logState.open && logAll() === all && stillSession(n);
  const url = logURL();
  let after = logNewestID();
  let reload = false;
  const got: LogLine[] = [];
  const claimed = new Set<LogLine>(); // the live lines a line read stands for, one each
  logState.polling = true;
  try {
    for (let pages = 1; ; pages++) {
      const evs = (await api<LogEvent[]>("GET", url + logQuery(null, after))) || [];
      if (!current()) break;
      for (const ev of evs) {
        const line = logLine(ev);
        if (after ? line.id <= after : logState.lines.some((l) => logSameLine(l, line))) continue;
        const live = logState.lines.find((l) => (l.seq || !l.id) && !claimed.has(l) && isOf(line, l));
        if (live) {
          claimed.add(live);
          continue;
        }
        got.push(line);
      }
      const last = evs.length ? evs[evs.length - 1].id || 0 : 0;
      if (!after || evs.length < LOG_PAGE || last <= after) break;
      if (pages === LOG_POLL_PAGES) {
        reload = true;
        break;
      }
      after = last;
    }
  } catch (e) {
    reload = (e as { status?: number }).status === 409;
  }
  logState.polling = false;
  if (!current()) return;
  if (reload) {
    loadLog();
    return;
  }
  keyLines(got, [], logState.lines);
  addLogLines(got);
  flowEnded();
}

/**
 * pollLog asks, under All Cubes while the log is shown, for the lines
 * after the newest one (readOn); none while a page or a poll is on its
 * way, nor under Open alerts, whose lines the alerts' answers bring.
 */
export async function pollLog(): Promise<void> {
  if (!logState.open || logState.setpoints || !logAll() || logState.level === LOG_OPEN || logState.loading || logState.polling) return;
  return readOn(true);
}

/** logPollSet runs pollLog every LOG_POLL_MS while the log is shown under All Cubes, but for Open alerts, and stops it otherwise. */
export function logPollSet(): void {
  const want = logState.open && logAll() && logState.level !== LOG_OPEN;
  if (want && !logState.pollTimer) logState.pollTimer = setInterval(pollLog, LOG_POLL_MS);
  if (!want && logState.pollTimer) {
    clearInterval(logState.pollTimer);
    logState.pollTimer = null;
  }
}

/**
 * logLoadCubeRooms loads under All Cubes the rooms and the unlisted list
 * of each Cube the page has none of yet, once (D8-A), and names the lines
 * again once they are there; a Cube that does not answer stays without,
 * its lines named by what they kept. Where an apartment is shown, whose
 * rooms are the page's, the header's Cube (the one the log follows) is
 * loaded in the same way where it is not loaded, which logRoomsOf then
 * gives.
 */
async function logLoadCubeRooms(): Promise<void> {
  if (cubeless()) return; // who is limited to apartments reads no Cube's rooms
  const followed = logState.cubes === "all" ? state.cubes : state.apt ? state.cubes.filter((c) => c.serial === state.serial) : [];
  const todo = followed.filter((c) => !cubeLoaded(c.serial) && !logState.cubeRooms.has(c.serial));
  if (!todo.length) return;
  const n = session();
  await Promise.all(
    todo.map(async (c) => {
      logState.cubeRooms = new Map(logState.cubeRooms).set(c.serial, null); // written whole, a signal (log/state.ts)
      try {
        const rs: CubeRooms = await fetchRooms(c.serial);
        if (stillCube(n)) logState.cubeRooms = new Map(logState.cubeRooms).set(c.serial, rs);
      } catch {
        // its lines keep the names they came with
      }
    }),
  );
  if (!logState.open || !stillSession(n)) return;
  if (fillLogSelects()) logChoicesChanged();
  else renderLog();
}

/** Whom the who choice's users were read for (whoKey), "" before the first read. */
let usersFor = "";

/**
 * whoKey names who is in as far as the who choice goes: the mode, the
 * user by login name and whether the users may be listed; "" for nobody
 * known (before who is in is read, after a sign-out, and between another
 * user's sign-in and its read of who is in).
 */
function whoKey(): string {
  const m = me.peek();
  if (!m) return "";
  return m.mode + ":" + (m.user?.name || "") + ":" + (m.mode === "users" && can("users", m) ? "lists" : "");
}

/**
 * logLoadUsers fills the who choice once per user signed in,
 * for a caller who may list the users; for others, and on a server
 * without users, it stays hidden. While nobody is known it reads and
 * records nothing: the log shown asks again once who is in is known or
 * changes (logWhoChanged), a log opened later as it opens.
 */
export async function logLoadUsers(): Promise<void> {
  const who = whoKey();
  if (!who) return; // nobody known: nothing is read for nobody, nor recorded as read
  if (logState.users !== null && usersFor === who) return;
  usersFor = who; // another user signed in without a sign-out before (a key pasted, the first owner made): asked again
  logState.users = [];
  if (!who.endsWith(":lists")) return;
  const n = session();
  let users: LogUser[];
  try {
    users = (await api<LogUser[]>("GET", "api/v1/users")) || [];
  } catch {
    users = [];
  }
  if (!stillSession(n) || usersFor !== who) return; // a sign-out, or another user in meanwhile, whose own read fills it
  logState.users = users;
  fillLogSelects();
}

/**
 * logWhoChanged follows who is in while the log is shown (index.tsx, at
 * each change of who is in): the who choice is read for the user known
 * now where it was not read for them, so that it is neither missing for
 * a log opened before who is in was known nor kept from another user;
 * for the same user nothing is read again.
 */
export function logWhoChanged(): void {
  if (logState.open) void logLoadUsers();
}

/**
 * logCubesPolled follows the Cubes a poll found while the log is shown,
 * when they changed: the Cubes choice, shown with more than one, and
 * under All Cubes the rooms of a Cube new to the page.
 */
export function logCubesPolled(): void {
  if (!logState.open || cubesKey() === logState.cubesSeen) return;
  if (fillLogSelects()) logChoicesChanged();
  else renderLog();
  logLoadCubeRooms();
}

/**
 * pruneLogRange drops the lines a time range no longer holds, now or at
 * the time given; the age timer of app.js calls it every minute. Every
 * event of the range is then in the view, so Older has nothing more.
 * Open alerts has no range: an open alert stays, however old its line.
 */
export function pruneLogRange(now = new Date()): void {
  if (logState.level === LOG_OPEN) return;
  const start = logRangeStart(logState.range, now);
  if (!start) return;
  const keep = logState.lines.findIndex((l) => l.kind === "error" || l.time >= start);
  const cut = keep === -1 ? logState.lines.length : keep;
  if (!cut) return;
  logState.lines = logState.lines.slice(cut);
  logState.cursor = logCursor();
  logState.more = false;
  if (logState.open) draw();
}

/** fillLogSelects settles the choices against the Cubes and devices there are and draws them again; true where a choice changed so. */
export function fillLogSelects(): boolean {
  const changed = settleChoices();
  return changed;
}

/**
 * logChoicesChanged follows a new range, kind or device: the address in
 * place of the current entry while the log is shown (logHash), and the
 * log loaded again; a page on its way is dropped (loadLog).
 */
export function logChoicesChanged(): void {
  if (logState.open) setAddress(logHash(), "replace");
  logPollSet();
  loadLog();
}

/** filterTyped takes the text filter as typed and draws the lines that match. */
export function filterTyped(text: string): void {
  logState.filter = text;
  draw();
}

/**
 * fallBack ends the view of setpoint changes where it is not offered: the
 * log is the plain one again, with its address (AP Apartments v1.6).
 */
function fallBack(): void {
  leaveSetpoints();
  setAddress(logHash(), "replace");
}

/**
 * logApartmentChosen ends the view of setpoint changes as another apartment is
 * chosen, or the one shown is gone, as another Cube does: its room or device is
 * the one before's. It loads the plain log where it is shown.
 */
export function logApartmentChosen(): void {
  apartmentsLeft.value = apartmentsLeft.peek() + 1; // a menu's box of an apartment's list closes
  if (!logState.setpoints) return;
  fallBack();
  if (logState.open) void loadLog();
}

/**
 * logApartmentGone forgets the lines read and the device chosen, as a user
 * limited to apartments has lost one (app.js forgetLost), and reads the log anew
 * where it is shown.
 */
export function logApartmentGone(): void {
  logApartmentChosen();
  forgetLog();
  logState.device = ""; // one of the view gone, by its radio address
  logState.cubeRooms = new Map(); // the rooms read for the log
  if (!logState.open) return;
  fillLogSelects();
  setAddress(logHash(), "replace");
  void loadLog();
}

/**
 * chooseCubes takes the Cubes choice, a Cube's S/N or all for All Cubes,
 * and loads the log again: that Cube's or every Cube's, the devices with
 * it. A Cube chosen is the one seen (chooseCube).
 */
export function chooseCubes(v: string): void {
  logState.cubes = v === "all" ? "all" : "";
  if (v !== "all" && v !== state.serial) {
    chooseCube(v); // another Cube's log, started over and loaded (logCubeChanged)
    logPollSet();
    return;
  }
  fillLogSelects();
  logChoicesChanged();
}

/**
 * showAllAlerts shows every open alert, Show all alerts (D6-A): Open
 * alerts under All Cubes, every kind, source and device, everyone, no
 * text filter; the log loaded again.
 */
export function showAllAlerts(): void {
  logState.level = LOG_OPEN;
  logState.cubes = "all";
  logState.kind = "";
  logState.source = "";
  logState.device = "";
  logState.user = "";
  logState.filter = "";
  fillLogSelects();
  logChoicesChanged();
}

/** showsAllAlerts says whether the log shows every open alert: Open alerts, under All Cubes or with the Cubes choice left out, and no other choice nor text filter. */
function showsAllAlerts(): boolean {
  return logState.level === LOG_OPEN && (logAll() || cubesHidden()) && !logState.kind && !logState.source && !logState.device && !logState.user &&
    !logState.filter.trim();
}

/**
 * headButton is what the log's head's button does: "mark", Mark shown as
 * seen, while an unseen alert is among the lines drawn (D5-A); else
 * "all", Show all alerts, while open alerts exist that the log does not
 * show all of (D6-A); else "", none.
 */
export const headButton = computed((): "mark" | "all" | "" => {
  if (view.value.some((l) => !!l.id && logAlerts.levels.has(l.id))) return "mark";
  return logAlerts.list.length && !showsAllAlerts() ? "all" : "";
});

/** markShownLogSeen marks the unseen alerts among the lines drawn seen, one by one (Mark shown as seen, D5-A): never by the mark all, which would take those not shown. */
export function markShownLogSeen(): void {
  markLogSeen(view.value.filter((l) => !!l.id && logAlerts.levels.has(l.id)).map((l) => l.id));
}

/**
 * clearLogFilter sets the text filter, the Cubes, the kind, the source or
 * device, the level and who back to their defaults and loads the log
 * again.
 */
export function clearLogFilter(): void {
  logState.filter = "";
  logState.cubes = "";
  logState.kind = "";
  logState.device = "";
  logState.source = "";
  logState.user = "";
  logState.level = "info";
  fillLogSelects(); // the devices of the one Cube again
  logChoicesChanged();
}

/**
 * logCubeChanged starts the log over for another Cube: the device chosen
 * back to all, the lines and the paging reset, an answer still on its way
 * dropped, and, when the view is open, the address without the device and
 * the Cube's log loaded. Under All Cubes the log stays as it is, every
 * Cube's, and only names its lines again.
 */
export function logCubeChanged(): void {
  const left = setpointsCubeChanged();
  if (logAll() && !logState.setpoints) {
    if (!logState.open) return;
    if (!left) return renderLog();
    setAddress(logHash(), "replace"); // the view ended: the plain log's address, and its lines
    void loadLog();
    return;
  }
  logState.gen++;
  logState.device = "";
  logState.lines = [];
  alertLinesHeld = false;
  logState.cursor = null;
  logState.more = false;
  logState.loading = false;
  logState.room = LOG_MAX_LINES;
  if (!logState.open) return;
  setAddress(logHash(), "replace");
  draw();
  loadLog();
}

/** toggleLogCommand opens or closes the detail of a command under each of its lines, loading it the first time. */
export async function toggleLogCommand(id: number): Promise<void> {
  const open = new Set(logState.openCommands);
  if (open.has(id)) {
    open.delete(id);
    logState.openCommands = open;
    return;
  }
  open.add(id);
  logState.openCommands = open;
  if (logState.commands.has(id)) return;
  const n = session();
  let detail: Record<string, unknown>;
  try {
    detail = (await api<Record<string, unknown>>("GET", "api/v1/commands/" + id)) || {};
  } catch (e) {
    detail = { error: (e as { status?: number }).status === 404 ? t("log.cmd.missing") : (e as Error).message };
  }
  if (!stillSession(n)) return;
  const commands = new Map(logState.commands);
  commands.set(id, detail);
  logState.commands = commands;
}

/**
 * Where the focus goes once the drawing is done: a line's Mark seen by its id, a line's Settle by "settle:" and its id,
 * "search" for the search, "head" for the log's title (focusHead); null for nowhere.
 */
export const markFocus = signal<number | `settle:${number}` | "search" | "head" | null>(null);

/** focusHead gives the log's title the focus in the drawing that follows, for a way to the log from another page (MassimoParts.log). */
export function focusHead(): void {
  markFocus.value = "head";
}

/**
 * seen marks a line seen from its own Mark seen, which then goes, and
 * hands the focus on, in the drawing's own turn (Line.tsx, Log.tsx): to
 * the Mark seen of the next problem below it in the view, else of the one
 * above, else, with none left, to the search.
 */
export function seen(id: number): void {
  const lines = view.value;
  const i = lines.findIndex((l) => l.id === id);
  const problem = (l: LogLine) => !!l.id && l.id !== id && !!logAlerts.levels.get(l.id);
  let to: number | "search" = "search";
  for (let j = i + 1; j < lines.length; j++) if (problem(lines[j])) {
    to = lines[j].id;
    break;
  }
  if (to === "search") for (let j = i - 1; j >= 0; j--) if (problem(lines[j])) {
    to = lines[j].id;
    break;
  }
  handFocus(to);
  markLogSeen([id]);
}

/** handFocus hands the focus on to where markFocus names it, taken in the drawing's own turn where that is still there; else it goes, so that no later drawing takes it. */
function handFocus(to: number | `settle:${number}` | "search"): void {
  markFocus.value = to;
  setTimeout(() => {
    if (markFocus.peek() === to) markFocus.value = null;
  }, 0);
}

/**
 * settle settles a line's alert from its Settle (settleLogAlert) and,
 * where its line has no Settle any more, hands the focus on as seen
 * does: to the Settle of the next line below that has one, else of the
 * one above, else to the search. An alert still open after it, refused,
 * keeps the focus on its Settle.
 */
export async function settle(id: number): Promise<void> {
  const n = session();
  const lines = view.value;
  const i = lines.findIndex((l) => l.id === id);
  const order = lines
    .slice(i + 1)
    .concat(lines.slice(0, Math.max(i, 0)).reverse())
    .map((l) => l.id)
    .filter((x) => x && x !== id);
  await settleLogAlert(id);
  if (!stillSession(n)) return;
  const shown = (x: number) => logAlerts.settles.has(x) && view.value.some((l) => l.id === x);
  if (shown(id)) return; // still open: its Settle keeps the focus
  const to = order.find(shown);
  handFocus(to ? `settle:${to}` : "search");
}

/**
 * forgetLog forgets the log of the user who was signed in, at a sign-out
 * and for another user's sign-in after a 401 (MassimoParts.signedOut):
 * the lines and the paging, the text typed in the filter, the users of
 * the who choice, the commands' details and which are open, every Cube's
 * rooms; an answer still on its way is dropped (logState.gen, the
 * session's number). The choices stay: they are the log's address.
 */
export function forgetLog(): void {
  forgetSetpoints();
  logState.gen++;
  logState.lines = [];
  alertLinesHeld = false;
  logState.openMore = 0;
  logState.cursor = null;
  logState.more = false;
  logState.loading = false;
  logState.polling = false;
  logState.room = LOG_MAX_LINES;
  logState.stick = true;
  logState.filter = "";
  logState.users = null;
  logState.openCommands = new Set();
  logState.commands = new Map();
  logState.cubeRooms = new Map();
  logState.cubesSeen = ""; // the Cubes' serials and names the choices were filled for
  markFocus.value = null;
  view.value = [];
}

/** A resync noted while the page's own load, Older or read on was under way: its generation and session. */
let resyncFor: { gen: number; n: number } | null = null;

/**
 * serverEvent follows the stream's events beside its lines: at a resync,
 * a Cube's own log shown reads on from its newest line (readOn), or loads
 * where it holds no stored line (resynced), for the
 * lines the stream missed (UiParts D208), the place and what is open kept;
 * not while the page's own load, Older or read on is under way, but once
 * after it (flowEnded).
 */
export function serverEvent(ev: { kind: string }): void {
  if (ev.kind === "resync" && logState.open && logState.setpoints) {
    void resyncSetpoints();
    return;
  }
  if (ev.kind !== "resync" || !logState.open || logAll() || logState.level === LOG_OPEN) return;
  if (logState.loading || logState.polling) {
    resyncFor = { gen: logState.gen, n: session() };
    return;
  }
  resynced();
}

/** resynced reads on from the newest stored line; where the log holds none (a load that failed, a log that loaded empty), there is no place to read on from: it loads the log. */
function resynced(): void {
  if (logNewestID()) readOn(false);
  else loadLog();
}

/** flowEnded reads on once for a resync that came while the page's own flow ran, in the same generation and session, the Cube's log still shown. */
function flowEnded(): void {
  const r = resyncFor;
  if (!r) return;
  resyncFor = null;
  if (r.gen !== logState.gen || !stillSession(r.n) || !logState.open || logAll() || logState.level === LOG_OPEN || logState.loading || logState.polling) return;
  resynced();
}
