// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, the rooms: the room's facts its actions use (the
// others are ui/src/model/room.ts'), the plain names of the
// rooms' drawing, which call their parts (ui/src/rooms/, MassimoParts.rooms),
// a device's state event, the texts of a result, the actions behind a
// tile's controls, which set the tile's live state (roomUI) that the tile
// follows, and what holds for every tile (Escape closes the open panels).
"use strict";

const STEP = 0.5;
const MIN_TEMP = 4.5;
const MAX_TEMP = 30.5;
const DEFAULT_TEMP = 20; // stepper start when the room has no setpoint yet
const SEND_DELAY_MS = 2000;
// AWAIT_MS is how long a setpoint written to a room waits for the room's
// thermostats to show it, as the server's confirmation waits (confirm.go,
// five minutes after the Cube's answer).
const AWAIT_MS = 5 * 60 * 1000;

// --- room facts -------------------------------------------------------

// roomThermostat returns the thermostat whose state stands for the room:
// the one whose setpoint its virtual wall thermostat shows, the first of
// its sources.setpoint (room.vwt, which the virtual wall thermostat's
// state events keep current between two loads of the rooms: what most of
// its thermostats show, else the newest change, else the first of its
// one order, during a boost of those that do not boost;
// RoomMajority.D19-A); else the one the room's entry names
// (room.thermostat, the same at the load); for a server before them, or
// where they name none of its devices, the wall thermostat when there is
// one, else the first radiator thermostat; null for a room without
// thermostats.
function roomThermostat(room) {
  const ofRoom = (rf) => (rf ? room.devices.find((d) => d.rf_address === rf && isThermostat(d)) : null);
  const named = ofRoom(room.vwt && room.vwt.sources && room.vwt.sources.setpoint && room.vwt.sources.setpoint[0]) || ofRoom(room.thermostat);
  if (named) return named;
  const wall = room.devices.find((d) => d.type === "wall_thermostat");
  return wall || room.devices.find(isThermostat) || null;
}

// roomPresets are the room's eco and comfort temperatures, { eco,
// comfort }, by which the tile marks the room's setpoint and More sets
// its presets: the room's entry's (room.eco_temp, room.comfort_temp:
// what most of its thermostats store, else the first of its order's;
// RoomMajority.D19-A), else, for an entry without them, its room
// thermostat's entry's; undefined where neither has them. Each device row
// marks its device's setpoint by its own (D11-A).
function roomPresets(room) {
  if (room.eco_temp !== undefined && room.comfort_temp !== undefined) return { eco: room.eco_temp, comfort: room.comfort_temp };
  const th = roomThermostat(room);
  return th ? { eco: th.eco_temp, comfort: th.comfort_temp } : {};
}

function roomState(room) {
  const th = roomThermostat(room);
  return th && th.state ? th.state : null;
}

// roomModes lists the modes of the room's thermostats, boost counted as
// manual: one entry when they agree, several when a device was set on
// its own (by another client or at the device).
function roomModes(room) {
  const modes = [];
  for (const d of room.devices) {
    if (!isThermostat(d) || !d.state || !d.state.mode) continue;
    const m = d.state.mode === "boost" ? "manual" : d.state.mode;
    if (!modes.includes(m)) modes.push(m);
  }
  return modes;
}

// received is when the server received the current value of a device's
// state field, as the API's time, or undefined.
function received(d, field) {
  return d.received ? d.received[field] : undefined;
}

// A room number is one Cube's: what the page keeps of a room, and every
// write to it, names the Cube too, from the room itself (cubeSerial,
// fetchRooms of app.js), so that a write goes to the Cube of the tile it
// was made on, whichever Cube is chosen by then.

// roomKey is what a room's tile and its state are kept by: its Cube and its
// number; in an apartment's view its uid, where the Cubes' room numbers
// repeat (ui/src/rooms/route.ts roomKey).
function roomKey(room) {
  return MassimoParts.rooms.route.roomKey(room);
}

// tileAt is where a write of a room's tile says how it went
// (showTileResult): the view and the room, with both names as they are
// now, at the tap. An apartment's room has no Cube serial: it is said with
// the apartment's name.
function tileAt(room) {
  const view = MassimoParts.rooms.route.roomView(room);
  return { view, cube: room.cube ? "" : room.cubeSerial, key: roomKey(room), id: room.id, name: room.name, cubeName: viewName(view) };
}

// viewName is what an outcome names a view by: the Cube's name, or the
// name of that apartment, whichever is chosen by then; its uid where
// neither the choice nor its list has the name.
function viewName(view) {
  if (!view.startsWith("apt:")) return cubeName(view);
  const uid = view.slice(4);
  return (state.apt && state.apt.uid === uid && state.apt.name) || MassimoParts.header.apartmentName(uid) || uid;
}

// cubeName is the Cube's name, its serial number where it has none.
function cubeName(serial) {
  const cube = state.cubes.find((c) => c.serial === serial);
  return (cube && cube.name) || serial;
}

// cubeShown says whether the view's card is shown and open, its tiles on the page.
function cubeShown(view) {
  return MassimoParts.rooms.cardOpen(view);
}

// roomUI is what the room's tile keeps, made the first time it is asked
// for: a live object (ui/src/rooms/store.ts newUI), whose properties the
// plain actions set as before and the tile follows. open is its device
// list, pending and timer a stepper value waiting to be sent, vacation
// and confirm the holiday form and the deletion's question, config the
// configuration open (ui/src/rooms/Config.tsx, which keeps the rest),
// sending the write running (tileWrite), result the result line
// (showTileResult), awaiting and awaitTimer a setpoint
// written to the room that its thermostats do not all show yet
// (awaitMembers), at where a value waiting says how it went (tileAt) and
// room the room it was chosen on (dropPendingSetpoints).
function roomUI(room) {
  const key = roomKey(room);
  if (!state.ui[key]) state.ui[key] = MassimoParts.rooms.ui();
  return state.ui[key];
}

// closeTiles closes what is open on the tiles of the view's rooms, as an apartment is left (leaveApartment of app.js); a value waiting with
// its timer, a write running and a wait for the thermostats are kept, under their room.
function closeTiles(view) {
  for (const room of roomsOfCube(view)) {
    const ui = state.ui[roomKey(room)];
    if (ui) Object.assign(ui, { open: false, vacation: false, confirm: false, config: false, hold: false, result: null });
  }
}

function clampTemp(v) {
  return Math.min(MAX_TEMP, Math.max(MIN_TEMP, Math.round(v * 2) / 2));
}

// fmtUntil is a holiday's end, the Cube's wall-clock "YYYY-MM-DD HH:MM",
// as day, month and time in the page's language ("24.12., 18:00"), with
// the year where it is not this one; another text as it is.
function fmtUntil(text) {
  const m = /^(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2})$/.exec(text || "");
  if (!m) return text || "?";
  const [y, mo, d, hh, mm] = m.slice(1).map(Number);
  const opts = { day: "2-digit", month: "2-digit", hour: "2-digit", minute: "2-digit", hourCycle: "h23" };
  if (y !== new Date().getFullYear()) opts.year = "numeric";
  return new Intl.DateTimeFormat(i18n.lang, opts).format(new Date(y, mo - 1, d, hh, mm));
}

// renderRooms draws the cards as the page has them now: every tile
// and every row of the devices without a room follows in place
// (MassimoParts.rooms.render), a tile's configuration with it.
function renderRooms() {
  for (const view of shownViews()) { // app.js
    for (const r of roomsOfCube(view)) settleAwaiting(r, false);
  }
  MassimoParts.rooms.render();
}


// updateDevice applies a state event to the room or the unlisted list of
// its view (a Cube's serial, or "apt:<uid>"; the one shown where none is
// named), where that was read; part, in an apartment's view, is the keyed
// part of the event's Cube, which the room it is of is found by too (the
// Cubes' radio addresses and room numbers are theirs alone), and which the
// device keeps for its route. A room's fields are signals
// (ui/src/shared/data.ts), so that its tile follows in place, its
// configuration with it, with the focus in it or not; the list is written
// whole, and its row follows, the form under it as it is.
function updateDevice(d, view = viewOf(), part) {
  duringRead(view, () => updateDevice(d, view, part)); // app.js
  applyDevice(d, view, part);
}

// applyDevice puts the device's entry into what the page holds of its view.
function applyDevice(d, view, part) {
  // an apartment's rooms repeat numbers: without the Cube's part no event is applied to them
  if (!cubeLoaded(view) || (view.startsWith("apt:") && !part)) return;
  const of = (r) => !part || r.cube === part;
  if (d.virtual) {
    const r = roomsOfCube(view).find((x) => x.id === d.room_id && of(x));
    if (r) r.vwt = part ? { ...d, cube: part, apt: r.apt } : d;
    return;
  }
  for (const r of roomsOfCube(view)) {
    if (!of(r)) continue;
    const i = r.devices.findIndex((x) => x.rf_address === d.rf_address);
    if (i >= 0) {
      // in an apartment's view the event's device keeps the uid its route is by, which the rooms' read gave it
      r.devices = r.devices.map((x, k) => (k === i ? (part ? { ...d, cube: part, apt: r.apt, uid: d.uid || x.uid } : d) : x));
      r.ready = r.devices.every((x) => x.reported);
      r.stale = r.devices.some((x) => x.stale);
      settleAwaiting(r, true);
      return;
    }
  }
  const list = unlistedOfCube(view);
  const j = list.findIndex((x) => x.rf_address === d.rf_address);
  if (j >= 0) cubeData(view).unlisted = list.map((x, k) => (k === j ? d : x));
}

// updateBattery applies a battery event, a device's level that changed
// (docs/api-v1.md, "GET /api/v1/cubes/{sn}/events"), as when new batteries were marked: the
// device takes the event's level, its other values as the page has them,
// so that its row's badge follows before the next device list. A device
// without a state has no level.
function updateBattery(ev, view = viewOf(), part) {
  duringRead(view, () => updateBattery(ev, view, part));
  const level = ev.summary && ev.summary.level;
  if (!ev.device || !level || (view && view.startsWith("apt:") && !part)) return;
  const all = roomsOfCube(view).filter((r) => !part || r.cube === part).flatMap((r) => r.devices).concat(unlistedOfCube(view));
  const d = all.find((x) => x.rf_address === ev.device);
  // not updateDevice: a read under way gets the event again (above), not this copy of the device as held before it
  if (d && d.state && d.battery !== level) applyDevice({ ...d, battery: level }, view, part);
}

// --- results ----------------------------------------------------------

function resultText(label, res) {
  if (res && res.discarded) return t("result.discarded", { label });
  let text = t("result.ok", { label });
  if (res && res.budget) text = t("result.budget", { text, duty: res.budget.duty_cycle_pct, slots: res.budget.free_memory_slots });
  return text;
}

// errorText is a write's failure on a tile or a card: its label and the
// error's message, which says the refusal in the page's language
// (refusalText, app.js); and where the server named the room's members
// without state but gave no code, which would name them itself, the
// members with what to do.
function errorText(label, e) {
  let text = t("result.error", { label, error: e.message });
  if (e.data && e.data.no_state && !e.code) {
    text += " " + t("result.noState", { devices: e.data.no_state.join(", ") });
  }
  return text;
}

// modeName is a device mode as a word, typeName a device type.
function modeName(mode) {
  const key = "mode.name." + mode;
  const s = t(key);
  return s === key ? mode : s;
}

// --- writes not confirmed ---------------------------------------------

function typeName(type) {
  const key = "type." + type;
  const s = t(key);
  return s === key ? type.replace(/_/g, " ") : s;
}

// showTileResult says how an action went on the room's tile (at, tileAt;
// roomUI's result, MassimoParts.rooms.result), or on the page's message
// line when the tile is gone; waiting marks what is under way, "waiting",
// which is no result yet. For a view whose card is not shown or closed no
// tile is written: the outcome is said with the Cube (an apartment's room:
// the apartment) and the room (sayElsewhere; a device in no room has no
// room's name), and the tile no longer says that the write is waiting;
// what is under way is not said there.
function showTileResult(at, text, ok, waiting) {
  if (lostView(at.view)) return; // app.js: it would name what the user has lost
  if (MassimoParts.rooms.result(at, text, ok, waiting)) return;
  if (cubeShown(at.view)) {
    showMessage(named(at, text), ok, waiting);
    return;
  }
  if (waiting) return;
  const ui = state.ui[at.key];
  if (ui) ui.result = null;
  const key = at.name ? "result.elsewhere" : "result.elsewhereCube";
  sayElsewhere(t(key, { cube: at.cubeName, room: at.name, text }), ok);
}

// named is what the page's message line says of a room or device of the
// Cube of at: with the Cube's name where the page has several, since the
// line stands above every card. An apartment shown has its card alone.
function named(at, text) {
  return state.cubes.length > 1 && !at.view.startsWith("apt:") ? t("result.elsewhereCube", { cube: at.cubeName, text }) : text;
}

// --- outcomes for a Cube not shown ------------------------------------

// They are said on the page's message line, a line each: the failures,
// the latest ELSEWHERE_FAILURES, stay until another message takes the
// line; a success goes by its time and takes no failure away; below them
// read, the text of a read that failed (refresh, app.js), until a read
// works. shown is the text the line was last given here: a line that says
// something else, or is hidden (its ×, its time), is no longer theirs.
const ELSEWHERE_FAILURES = 5;
const elsewhere = { failures: [], success: "", read: "", timer: null, shown: "" };

// sayElsewhere adds an outcome, a line that names the Cube.
function sayElsewhere(line, ok) {
  if (!elsewhereOnLine()) forgetElsewhere();
  if (ok) {
    elsewhere.success = line;
    stopSuccessClock(); // a new success has its whole time
    elsewhere.shown = ""; // and is a new line, the same words said twice too
  } else {
    elsewhere.failures = [...elsewhere.failures, line].slice(-ELSEWHERE_FAILURES);
  }
  drawElsewhere();
}

function stopSuccessClock() {
  clearTimeout(elsewhere.timer);
  elsewhere.timer = null;
}

function elsewhereOnLine() {
  const el = $("message");
  return !!elsewhere.shown && !el.classList.contains("hidden") && el.textContent === elsewhere.shown;
}

// drawElsewhere writes the line only where its text differs. A success has
// one clock: alone, that of its line (showResult), which stands while the
// line is not seen or is under the pointer; beside what stays, this one. A
// failed read alone is a state, as refresh says it for the Cube seen last.
function drawElsewhere() {
  const { failures, success, read } = elsewhere;
  if (!success || (!failures.length && !read)) stopSuccessClock();
  else if (!elsewhere.timer) {
    elsewhere.timer = setTimeout(() => {
      elsewhere.timer = null;
      elsewhere.success = "";
      keepElsewhere();
    }, RESULT_FADE_MS);
  }
  const text = [...failures, success, read].filter(Boolean).join("\n");
  if (elsewhereOnLine() && text === elsewhere.shown) return;
  elsewhere.shown = text;
  showMessage(text, !failures.length && !read, !failures.length && !!read);
}

// keepElsewhere draws them again where the line is theirs and says
// whether it is: a read does not hide them (refresh, app.js).
function keepElsewhere() {
  if (!elsewhereOnLine()) return false;
  drawElsewhere();
  return true;
}

// sayCannotLoad says a read that failed, below the outcomes there are.
function sayCannotLoad(text) {
  if (!elsewhereOnLine()) forgetElsewhere();
  elsewhere.read = text;
  drawElsewhere();
}

// readWorks takes the failed read's text back: a read went through.
function readWorks() {
  if (!elsewhere.read) return;
  const ours = elsewhereOnLine();
  elsewhere.read = "";
  if (ours) keepElsewhere();
}

// forgetElsewhere drops them, and takes their line back: they name the
// Cubes and rooms of the user who is gone (clearCubeData, app.js).
function forgetElsewhere() {
  if (elsewhereOnLine()) showMessage("");
  stopSuccessClock();
  Object.assign(elsewhere, { failures: [], success: "", read: "", shown: "" });
}

// --- actions ----------------------------------------------------------

function stepSetpoint(room, delta) {
  const ui = roomUI(room);
  const s = roomState(room);
  const from = ui.pending !== null ? ui.pending : (s && s.setpoint !== undefined ? s.setpoint : DEFAULT_TEMP);
  ui.pending = clampTemp(from + delta);
  ui.at = tileAt(room);
  ui.room = room;
  if (ui.timer) clearTimeout(ui.timer);
  ui.timer = setTimeout(() => flushSetpoint(room), SEND_DELAY_MS);
}

// shownModes are the modes the room's thermostats show, each once, a
// boost as itself.
function shownModes(room) {
  return [...new Set(room.devices.filter((d) => isThermostat(d) && d.state && d.state.mode).map((d) => d.state.mode))];
}

// modeBeforeBoost is the mode a write of the tile takes in a boost, which
// it ends: auto where any boosting thermostat of the room was in auto
// before it (mode_before_boost), else manual: where all were in manual or
// on holiday, or the server saw none's boost begin (D16-C). All in the
// boost are asked, not the room thermostat alone, as a boost can change
// which one that is.
function modeBeforeBoost(room) {
  const auto = room.devices.some((d) => isThermostat(d) && d.state && d.state.mode === "boost" && d.mode_before_boost === "auto");
  return auto ? "auto" : "manual";
}

// writeState is what a write of the tile keeps of the room, its mode and
// a holiday's until: those of the tile's latest write the Cube took,
// while its thermostats do not all show it yet (awaitMembers), as a
// device's mode lags its setpoint; else the room thermostat's. A wait no
// longer names them once every thermostat shows one mode that is neither
// the one waited for nor one from before that write: another was set
// since. In a boost the mode is the one from before it (modeBeforeBoost).
function writeState(room) {
  const want = roomUI(room).awaiting;
  if (want) {
    const modes = shownModes(room);
    if (!(modes.length === 1 && modes[0] !== want.mode && !want.was.includes(modes[0]))) return want;
  }
  const s = roomState(room) || {};
  return s.mode === "boost" ? { mode: modeBeforeBoost(room) } : s;
}

// stepperBody is the setpoint body of temp, the stepper's value or one
// chosen in SET's list: in Auto, until the next switch point, where the
// room is in Auto (writeState), else in Manual, which also ends a holiday.
function stepperBody(room, temp) {
  return { mode: writeState(room).mode === "auto" ? "auto" : "manual", temp };
}

// stepperLabel names the write of a stepperBody.
function stepperLabel(body) {
  const temp = fmtSetpoint(body.temp);
  return body.mode === "auto" ? t("label.presetAuto", { label: temp }) : t("label.manual", { temp });
}

// chooseSetpoint sends temp, a temperature chosen from SET's list or
// typed into its field (ui/src/rooms/SetValue.tsx), at once, as Save
// sends the stepper's value: shown with Save turning until the answer.
// Where the room holds temp already it sends nothing, sparing the radio's
// duty cycle, and says so (false): no write of the tile runs or waits
// for the thermostats, every thermostat of the room with a state shows
// the mode it would be sent in (stepperBody) at temp, and no write of a
// mode or a setpoint is open on them or the room, pending or unconfirmed
// after its deadline (confirmation); a stepped value waiting is dropped
// then. A room on holiday or boosting, whose thermostats differ, or with
// such a write open, is sent temp.
function chooseSetpoint(room, temp) {
  const ui = roomUI(room);
  const open = (c) => !!c && c.fields.some((f) => f === "mode" || f === "setpoint");
  const ths = room.devices.filter((d) => isThermostat(d) && d.state);
  const { mode } = stepperBody(room, temp);
  const held = (d) => d.state.mode === mode && d.state.setpoint === temp && !open(d.confirmation);
  if (!ui.sending && !ui.awaiting && !open(room.confirmation) && ths.length && ths.every(held)) {
    cancelSetpoint(room);
    return false;
  }
  ui.pending = temp;
  ui.at = tileAt(room);
  ui.room = room;
  flushSetpoint(room);
  return true;
}

function cancelSetpoint(room) {
  dropValue(roomUI(room));
}

// dropValue drops a tile's value waiting to be sent.
function dropValue(ui) {
  if (ui.timer) clearTimeout(ui.timer);
  ui.timer = null;
  ui.pending = null;
}

// dropPendingSetpoints drops every tile's stepped setpoint that still
// waits for its time to be sent, as the sign-in opens (askLogin,
// login.js): sent after it, it would go out under whoever signs in; a
// value of a Cube not shown too. Its tile says it was not sent, as a
// write that met the 401; one already on its way gets its own answer.
function dropPendingSetpoints() {
  for (const [key, ui] of Object.entries(state.ui)) {
    if (!ui.timer || ui.pending === null) continue;
    // the room as drawn now, else as at the tap, where its Cube is not shown
    const room = roomsOfCube(ui.at.view).find((r) => roomKey(r) === key) || ui.room;
    const label = stepperLabel(stepperBody(room, ui.pending));
    dropValue(ui);
    showTileResult(ui.at, t("result.error", { label, error: notSentText() }), false); // app.js
  }
}

// flushSetpoint sends the stepper's value, which stays shown, with Save
// turning, until the answer; a value whose time comes while another
// write of the tile runs waits for that one's answer.
async function flushSetpoint(room) {
  const ui = roomUI(room);
  if (ui.timer) clearTimeout(ui.timer);
  ui.timer = null;
  if (ui.pending === null) return;
  if (ui.sending) {
    ui.timer = setTimeout(() => flushSetpoint(room), SEND_DELAY_MS);
    return;
  }
  const temp = ui.pending;
  await tileWrite(room, "setpoint", async () => {
    const body = stepperBody(room, temp);
    try {
      return await setpointRequest(room, body, stepperLabel(body));
    } finally {
      ui.pending = null;
    }
  });
}

// awaitMembers marks a setpoint the Cube took for the room as waiting
// for the room's thermostats to show it: res is the Cube's answer, body
// what was sent, its mode, the temperature where one was given and a
// holiday's until. The tile does not show its members' setpoints
// meanwhile (Members of ui/src/rooms/Tile.tsx), as a room command reaches
// the devices one by one. Only a write the Cube took replaces a wait: one
// that failed, the Cube discarded or that was never sent leaves an
// earlier wait as it is. A boost, which changes no setpoint the line
// shows, starts none, and one the Cube took ends the earlier wait, so
// that its mode is not the next write's any more (writeState). The wait
// keeps the modes the thermostats may still show from before it (was):
// theirs at the answer and those of a wait it replaces. It ends once
// every thermostat of the room shows it (settleAwaiting), after AWAIT_MS,
// or with the room's next write. A write with a temperature that every
// thermostat shows already ends at once. One without, such as AUTO, and
// one that replaces a wait of another mode, which the thermostats may
// still show before that other one reaches them, records each
// thermostat's setpoint and when the server received it (before), as one
// does that replaces such a wait: it ends at a later state event alone,
// and only once the thermostats show setpoints taken since.
function awaitMembers(room, body, res) {
  if (!res || res.discarded || !body || !body.mode) return;
  const ui = roomUI(room);
  if (ui.awaitTimer) clearTimeout(ui.awaitTimer);
  const prev = ui.awaiting;
  if (body.mode === "boost") {
    ui.awaiting = null;
    ui.awaitTimer = null;
    return;
  }
  const want = { mode: body.mode, was: [...new Set([...shownModes(room), ...(prev ? [prev.mode, ...prev.was] : [])])] };
  if (typeof body.temp === "number") want.setpoint = body.temp;
  if (body.until) want.until = body.until;
  if (want.setpoint === undefined || (prev && (prev.mode !== body.mode || prev.before))) {
    want.before = {};
    for (const d of room.devices) {
      if (isThermostat(d) && d.state) want.before[d.rf_address] = { setpoint: d.state.setpoint, at: received(d, "setpoint") };
    }
  }
  ui.awaiting = want;
  ui.awaitTimer = setTimeout(() => {
    if (ui.awaiting !== want) return;
    ui.awaiting = null;
    ui.awaitTimer = null;
  }, AWAIT_MS);
  if (!want.before) settleAwaiting(room, false);
}

// settleAwaiting ends the wait of a setpoint written to the room
// (awaitMembers) once every thermostat of the room with a state shows
// it: its mode and the temperature sent. A wait with before ends at a
// state event alone (event), once the setpoints agree and they are new
// since the write: at least one differs from its thermostat's before it,
// or every one came later than its before (received); a state event of
// another kind (a valve, a window contact, a configuration) while they
// still show the setpoints from before ends nothing.
function settleAwaiting(room, event) {
  const ui = state.ui[roomKey(room)];
  const want = ui && ui.awaiting;
  if (!want) return;
  const ths = room.devices.filter((d) => isThermostat(d) && d.state);
  if (!ths.every((d) => d.state.mode === want.mode)) return;
  if (want.setpoint !== undefined && !ths.every((d) => d.state.setpoint === want.setpoint)) return;
  if (want.before) {
    if (!event || new Set(ths.map((d) => d.state.setpoint)).size > 1) return;
    const was = (d) => want.before[d.rf_address];
    const changed = ths.some((d) => was(d) && d.state.setpoint !== was(d).setpoint);
    const later = (d) => {
      const at = Date.parse(received(d, "setpoint") || ""), then = Date.parse((was(d) && was(d).at) || "");
      return !isNaN(at) && (isNaN(then) || at > then);
    };
    if (!changed && !ths.every(later)) return;
  }
  if (ui.awaitTimer) clearTimeout(ui.awaitTimer);
  ui.awaitTimer = null;
  ui.awaiting = null;
}

// sendRoomSetpoint sends a mode or a setpoint of the tile as the write
// key (tileWrite).
function sendRoomSetpoint(room, body, label, key) {
  return tileWrite(room, key, () => setpointRequest(room, body, label));
}

async function setpointRequest(room, body, label) {
  const at = tileAt(room);
  showTileResult(at, t("result.waiting", { label }), true, true);
  const n = MassimoParts.session();
  try {
    const res = await api("PUT", MassimoParts.rooms.route.roomRoute(room) + "/setpoint", body);
    if (!MassimoParts.stillSession(n)) return null; // answered after the session ended: no line on the next user's tile
    awaitMembers(room, body, res);
    showTileResult(at, resultText(label, res), !(res && res.discarded));
    return res;
  } catch (e) {
    if (!MassimoParts.stillSession(n)) return null;
    showTileResult(at, errorText(label, e), false);
    return null;
  } finally {
    if (MassimoParts.stillSession(n)) loadCubes().catch(() => {});
  }
}

// setLock locks or unlocks a device (of the Cube cube, or of the apartment it
// was read through); at is where its outcome is said (showTileResult): its
// room's tile (tileAt), or, for a device in no room, the Cube alone.
async function setLock(cube, d, locked, at) {
  const label = t(locked ? "label.lock" : "label.unlock", { name: deviceName(d) });
  const say = (text, ok, waiting) => showTileResult(at, text, ok, waiting);
  say(t("result.waiting", { label }), true, true);
  const n = MassimoParts.session();
  try {
    const res = await api("PUT", MassimoParts.rooms.route.deviceRoute(cube, d) + "/lock", { locked });
    if (!MassimoParts.stillSession(n)) return false; // answered after the session ended
    say(resultText(label, res), !(res && res.discarded));
  } catch (e) {
    if (!MassimoParts.stillSession(n)) return false;
    say(errorText(label, e), false);
  }
  loadCubes().catch(() => {});
  return true;
}

async function lockRoom(room, locked, el) {
  closeMenu(el);
  const at = tileAt(room);
  await tileWrite(room, locked ? "lock" : "unlock", async () => {
    for (const d of room.devices.filter(isThermostat)) {
      if (!(await setLock(at.cube, d, locked, at))) return; // the session ended: the next device is not written
    }
  });
}

// wakeRoom wakes the room's devices on demand from the tile's menu (AP
// ClockWakeup v1.1, Block 2), for a role with repair: the tile's line
// says that they now listen for about a minute, so that what is sent to
// them next reaches them at once. An answer that the Cube did not take
// the line says so as a discarded write does.
async function wakeRoom(room, el) {
  closeMenu(el);
  await tileWrite(room, "wakeup", async () => {
    const label = t("label.wakeup", { name: room.name });
    const at = tileAt(room);
    showTileResult(at, t("result.waiting", { label }), true, true);
    const n = MassimoParts.session();
    try {
      const res = await api("POST", roomPath(room.cubeSerial, room.id) + "/wakeup");
      if (!MassimoParts.stillSession(n)) return; // answered after the session ended
      const ok = !(res && res.accepted === false);
      let text = ok ? t("result.roomAwake", { name: room.name }) : t("result.discarded", { label });
      if (ok && res && res.budget) text = t("result.budget", { text, duty: res.budget.duty_cycle_pct, slots: res.budget.free_memory_slots });
      showTileResult(at, text, ok);
    } catch (e) {
      if (!MassimoParts.stillSession(n)) return;
      showTileResult(at, errorText(label, e), false);
    }
    loadCubes().catch(() => {});
  });
}

// lockDevice locks or unlocks one device from its row, as a write of
// its room's tile, or with its button busy for a device in no room.
function lockDevice(view, d, locked, btn) {
  // by the radio address, which the Cubes of an apartment may share, with the device's own Cube; never a room by its number there
  const cube = d.cube ? "" : view;
  const room = roomsOfCube(view).find((r) => (!d.cube || r.cube === d.cube) && r.devices.some((x) => x.rf_address === d.rf_address)) || (d.cube ? undefined : roomOfCube(view, d.room_id));
  if (room) {
    const at = tileAt(room);
    return tileWrite(room, "device:" + d.rf_address, () => setLock(cube, d, locked, at));
  }
  const at = { view: cube, cube, key: "", id: null, name: "", cubeName: cubeName(cube) };
  return whileBusy(btn, () => setLock(cube, d, locked, at));
}

async function deleteRoom(room) {
  const n = MassimoParts.session();
  const at = tileAt(room);
  const say = (text, ok) => {
    if (cubeShown(at.view)) showMessage(named(at, text), ok);
    else sayElsewhere(t("result.elsewhereCube", { cube: at.cubeName, text }), ok);
  };
  try {
    await api("DELETE", roomPath(room.cubeSerial, room.id));
    if (!MassimoParts.stillSession(n)) return;
    say(t("room.deleted", { name: room.name }), true);
  } catch (e) {
    if (!MassimoParts.stillSession(n)) return;
    say(t("room.deleteFailed", { name: room.name, error: e.message }), false);
  }
  await loadRooms(room.cubeSerial).catch(() => {}); // what was said stands whether or not the Cube's read works
}

// closePanels closes every inline panel (vacation, House), for the Escape
// key; an Escape that closes a menu or another floating box, a tile's
// question before a deletion among them (ui/src/shared/popup.ts), does not
// come here.
function closePanels() {
  // on another page an Escape closes nothing of Cubes: what was left there stays
  if (!MassimoParts.pages.isShown("tiles")) return;
  if (MassimoParts.rooms.houseOpen()) MassimoParts.rooms.closeHouse(undefined, true);
  // under "one" a closed card is out of sight and keeps what is open on it
  const views = shownViews().filter((s) => !loadsOne() || MassimoParts.rooms.cardOpen(s)); // app.js
  for (const room of views.flatMap(roomsOfCube)) {
    const ui = state.ui[roomKey(room)];
    if (ui && ui.vacation) ui.vacation = false;
  }
}

// --- wiring -----------------------------------------------------------

// initRooms wires what holds for every room tile: Escape closes the
// open panels.
function initRooms() {
  document.addEventListener("keydown", (ev) => {
    if (ev.key !== "Escape") return;
    closePanels();
  });
}
