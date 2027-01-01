// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, tiles: the actions of a room's tile that stay
// plain (the More menu's presets, a write of the tile, the holiday form,
// the device list, its menus closed). The tile itself is a part
// (ui/src/rooms/Tile.tsx), drawn from the tile's live state (rooms.js
// roomUI) that these set; a finding of the Cube's lines in words and a
// failed radiogram's name are ui/src/model/device.ts' (UiParts D218).
// The rooms' facts and the other actions behind a tile are in rooms.js.
// Uses the state, api and helpers of app.js.
"use strict";

// presetTemps are a room's configured eco and comfort temperatures, {
// eco, comfort }, undefined where it has none: those of the page's data
// (roomPresets: the room's entry's, else its room thermostat's entry's,
// which a load of the rooms after a config event that changed them keeps
// current), its room thermostat's detail's where neither has them (a
// server before them).
async function presetTemps(room) {
  const p = roomPresets(room);
  if (p.eco !== undefined && p.comfort !== undefined) return p;
  if (room.cube) return p; // an apartment's room has no device detail to ask: what its entry gives is all
  const th = roomThermostat(room);
  if (!th) return {};
  const detail = await deviceDetail(room.cubeSerial, th);
  const cfg = detail.thermostat || detail.wall_thermostat || {};
  return { eco: cfg.eco_temp, comfort: cfg.comfort_temp };
}

// holidayEnd is the end of the room's holiday, "YYYY-MM-DD HH:MM", where
// a write of the tile takes the room as on holiday (writeState), else ""
// (also in a boost, which ends a holiday).
function holidayEnd(room) {
  const s = writeState(room);
  return s.mode === "vacation" ? knownEnd(s.until) : "";
}

// knownEnd is until where it is a holiday's end, "YYYY-MM-DD HH:MM", else "".
function knownEnd(until) {
  return /^\d{4}-\d{2}-\d{2} \d{2}:\d{2}$/.test(until || "") ? until : "";
}

// holidayEnds are the ends of the holidays in the room that a write of
// Auto ends: that of each thermostat on holiday, "" where it is unknown,
// none where none is on one; while a write of the tile is waited for
// (writeState), that write's holiday alone.
function holidayEnds(room) {
  const want = writeState(room);
  const on = want === roomUI(room).awaiting ? [want] : room.devices.filter((d) => isThermostat(d) && d.state).map((d) => d.state);
  return on.filter((s) => s.mode === "vacation").map((s) => knownEnd(s.until));
}

// presetLabel names a preset's write by the body it sends, its
// temperature as the devices show it (OFF for 4.5 °C).
function presetLabel(which, body) {
  const temp = fmtSetpoint(body.temp);
  const label = which === "eco" ? t("label.eco", { temp }) : t("label.comfort", { temp });
  if (body.mode === "auto") return t("label.presetAuto", { label });
  if (body.mode === "vacation") return t("label.presetUntil", { label, until: fmtUntil(body.until) });
  return t("label.presetManual", { label });
}

// sendPreset sets the room to its eco or comfort temperature (which,
// presetTemps) as the entry chosen under More's Eco or Comfort says
// (ui/src/rooms/Presets.tsx): in mode "manual" permanently, in "auto"
// until the next switch point of the week programme, or in "vacation"
// until until, the end of the room's holiday, which holiday mode then
// keeps; a toast says so, in the text said gives then, once the Cube took
// that write.
function sendPreset(room, which, mode, until, said) {
  leaveEditing(room);
  const at = tileAt(room);
  return tileWrite(room, which, async () => {
    const what = t(which === "eco" ? "room.eco" : "room.comfort");
    const n = MassimoParts.session();
    let temp;
    try {
      temp = (await presetTemps(room))[which];
    } catch (e) {
      if (!MassimoParts.stillSession(n)) return null;
      showTileResult(at, errorText(what, e), false);
      return null;
    }
    if (!MassimoParts.stillSession(n)) return null; // read after the session ended: no setpoint under the next user's key
    if (temp === undefined) {
      showTileResult(at, t("result.error", { label: what, error: t(which === "eco" ? "house.noEco" : "house.noComfort") }), false);
      return null;
    }
    const body = mode === "vacation" ? { mode, temp, until } : { mode, temp };
    const res = await setpointRequest(room, body, presetLabel(which, body));
    if (res && !res.discarded && mode === "vacation") {
      showToast(said(), { title: room.name, key: "holiday|" + room.id }); // components.js
    }
    return res;
  });
}

// tileWrite runs fn, a write of the room's tile, as key: the tile's
// write buttons are off meanwhile, the one of key turning (the tile
// follows ui.sending), so that a double click sends one radio command;
// a write asked for while one runs sends nothing and returns null. A
// key is a mode (auto, manual, vacation, boost), a preset (eco,
// comfort), the stepper's setpoint, lock, unlock, or device:<rf> for a
// device's Lock.
async function tileWrite(room, key, fn) {
  const ui = roomUI(room);
  if (ui.sending) return null;
  ui.sending = key;
  try {
    return await fn();
  } finally {
    ui.sending = null;
  }
}

// closeMenu closes the open menus of a tile: its ⋯, More and its
// problems.
function closeMenu(el) {
  if (!el) return;
  for (const m of el.querySelectorAll("details.menu[open]")) m.open = false;
}

// leaveEditing closes the tile's vacation panel and drops a pending
// stepper value, for a mode button that takes over.
function leaveEditing(room) {
  const ui = roomUI(room);
  if (ui.timer) clearTimeout(ui.timer);
  ui.timer = null;
  ui.pending = null;
  ui.vacation = false;
}

// openVacation opens the tile's holiday form, which puts the focus on
// its end (Tile.tsx Vacation); el is the tile, whose menus it closes.
function openVacation(room, el) {
  closeMenu(el);
  roomUI(room).vacation = true;
}

function closeVacation(room) {
  roomUI(room).vacation = false;
}

// toggleDevices opens or closes the tile's device list, one of it and
// the configuration open at a time; el is the tile, whose menus it
// closes.
function toggleDevices(room, el) {
  const ui = roomUI(room);
  ui.open = !ui.open;
  if (ui.open) ui.config = false; // one of device list and configuration at a time
  closeMenu(el);
}
