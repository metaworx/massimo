// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/Config.tsx
 *
 * A room's configuration in its tile, under the cog: its tabs, and the
 * tab shown with its Send and the result line of the last write. Room,
 * the name; Temperatures, the room's six temperatures; Devices, the
 * radiator settings and a form per device (ConfigDevices.tsx); Week
 * programme, the editor <massimo-week-program> (week-program.js), which
 * stays the element it is in a place the part leaves to it, its resets
 * beside Cancel and Send; Copy, this room's stored settings to other
 * rooms. Built once per room and updated in place, with the focus in it
 * or not, so that what is typed, a click and the focus stay when data
 * comes in; a field that shows stored data keeps a draft with its
 * "changed meanwhile" notice. Each tab but Copy is a settings form of its own
 * (useConfigForm), which keeps its edit when the tab or the
 * configuration closes, and whose Save says its state, with Reset beside
 * it and Cancel, which resets and closes; the week programme keeps its own
 * resets. The Copy tab is a command, as the House panel is, and no
 * settings form. While its Cube's run or restore goes, the settings' Sends
 * are aria-disabled and say why (ui/src/shared/runlock.tsx). A tab the room cannot use, as it has no RT or WT, or no
 * device at all, is greyed and says why (configuration.ts tabOff); the
 * configuration shows the first tab that can be used, and where none can,
 * the reason in the tabs' place. A tab such a room keeps for changes not
 * saved sends none of them: its Send is off, Reset and Cancel work. What
 * it keeps and sends is configuration.ts.
 */

import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { RunChange } from "../shared/runcost";
import { useLock } from "../shared/runlock";
import { isLive, review, runOf, show } from "../shared/runs";
import { RADIATOR_ONLY } from "../shared/runselection";
import type { Draft } from "../shared/field";
import { ResultLine, StateLine } from "../shared/badge";
import { Choices } from "../shared/choices";
import { FormFooter, numberNorm, useDraft } from "../shared/field";
import { IconButton } from "../shared/icon";
import { Island } from "../shared/island";
import { NAME_BYTES } from "../shared/name";
import { NameField, useLabels } from "../shared/names";
import { busyProps } from "../shared/question";
import { Tabs } from "../shared/tabs";
import { ConfigDevices, NumberRows, type NumberRow } from "./ConfigDevices";
import { unsetReason } from "./facts";
import { roomRoute, lockCube, roomIdPart } from "./route";
import {
  cancelOf,
  changedFields,
  closeConfig,
  configOf,
  configWrite,
  matchProgram,
  reloadProgram,
  sending,
  sendProgram,
  sendRoomConfig,
  sendLabels,
  sendRoomName,
  shownTab,
  sourceName,
  stored,
  tabHidden,
  tabOff,
  TEMP_FIELDS,
  VALVE_FIELDS,
  useConfigForm,
  type ConfigField,
  type ConfigState,
  type Programme,
} from "./configuration";
import { untracked } from "@preact/signals";
import { useLook } from "../shared/look";

/** The configuration's tabs, by their keys, with the classes a capability hides them by. */
const TABS: { key: string; cls?: string }[] = [{ key: "room", cls: "needs-rename" }, { key: "temps" }, { key: "devices" }, { key: "program" }, { key: "copy" }];

const trim = (v: string) => v.trim();

/** RoomTab is the room's name, at most NAME_BYTES bytes, with its Send. */
function RoomTab({ room, cs }: { room: PageRoom; cs: ConfigState }) {
  useLook();
  const form = useConfigForm(room, "room", "room", { key: "cfg.form.room", args: { room: room.name } });
  // the name the Cube holds, not the label the page shows (AP Apartments v1.4, Block 5)
  const stored = room.stored_name ?? room.name;
  const name = useDraft(stored, trim, form.place<string>("name"));
  const labels = useLabels(form, { path: roomRoute(room), cap: "rename", reload: loadRooms });
  const renamed = name.value.trim() !== stored;
  const changed = renamed || labels.changed;
  form.track(changed, [name, labels.taker]);
  const s = sending(cs, "room");
  const lock = useLock(lockCube(room));
  // a restore holds the Cube's name, its translations are the store's alone; a settings run leaves both free
  const held = lock.restore && renamed ? lock.press : undefined;
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (cs.sending || !changed || labels.invalid || held) return;
    // the name first, then the changed translations
    form.save(() => configWrite(cs, "room", async () => (!renamed || (await sendRoomName(room, cs, name.value))) && (await sendLabels(cs, labels, renamed))));
  };
  return (
    <form {...form.props} class="cfg-form" onSubmit={submit}>
      <NameField labels={labels} label={t("cfg.roomName")} id={"cfg-" + roomIdPart(room) + "-name"} name="name" help="roomName" maxLength={NAME_BYTES} required hint={t("cfg.nameHint", { n: NAME_BYTES })} draft={name} />
      <FormFooter cancel={cancelOf(form, room)} reset={form.reset} look={form.look} submit={t("action.send")} busy={s.busy} off={!changed || s.other || labels.invalid} locked={held} />
      {lock.hint}
    </form>
  );
}

/** The Temperatures tab's fields, in their order. */
function tempRows(): NumberRow[] {
  return [
    { f: "comfort_temp", label: "cfg.comfort", help: "comfort", min: MIN_TEMP, max: MAX_TEMP, step: STEP },
    { f: "eco_temp", label: "cfg.eco", help: "eco", min: MIN_TEMP, max: MAX_TEMP, step: STEP },
    { f: "window_open_temp", label: "cfg.windowTemp", help: "windowTemp", min: MIN_TEMP, max: MAX_TEMP, step: STEP },
    { f: "window_open_minutes", label: "cfg.windowMinutes", help: "windowMinutes", min: 0, max: 60, step: 5, unit: "unit.minutes" },
    { f: "max_setpoint", label: "cfg.maxTemp", help: "maxTemp", min: MIN_TEMP, max: MAX_TEMP, step: STEP },
    { f: "min_setpoint", label: "cfg.minTemp", help: "minTemp", min: MIN_TEMP, max: MAX_TEMP, step: STEP },
  ];
}

/**
 * TempsTab is the room's temperatures, each a draft against the
 * configuration as loaded, where its values come from, and its Send,
 * which writes the fields that differ, off in a room that cannot be set.
 */
function TempsTab({ room, cs }: { room: PageRoom; cs: ConfigState }) {
  useLook();
  void cs.cfg;
  const form = useConfigForm(room, "temps", "temps", { key: "cfg.form.temps", args: { room: room.name } });
  const rows = tempRows();
  const drafts: Partial<Record<ConfigField, Draft<string>>> = {};
  // one draft per field, in the same order at every drawing
  drafts.comfort_temp = useDraft(stored(cs, "comfort_temp"), numberNorm, form.place("comfort_temp"));
  drafts.eco_temp = useDraft(stored(cs, "eco_temp"), numberNorm, form.place("eco_temp"));
  drafts.window_open_temp = useDraft(stored(cs, "window_open_temp"), numberNorm, form.place("window_open_temp"));
  drafts.window_open_minutes = useDraft(stored(cs, "window_open_minutes"), numberNorm, form.place("window_open_minutes"));
  drafts.max_setpoint = useDraft(stored(cs, "max_setpoint"), numberNorm, form.place("max_setpoint"));
  drafts.min_setpoint = useDraft(stored(cs, "min_setpoint"), numberNorm, form.place("min_setpoint"));
  const body = changedFields(cs, TEMP_FIELDS, drafts);
  const changed = Object.keys(body).length > 0;
  form.track(changed, Object.values(drafts));
  const s = sending(cs, "temps");
  const src = cs.cfg?.source;
  const lock = useLock(lockCube(room));
  const unset = !!unsetReason(room); // the tab kept for its changes alone (tabOff)
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (cs.sending || !changed || unset) return;
    form.save(() => configWrite(cs, "temps", () => sendRoomConfig(room, cs, body, t("cfg.tab.temps"))));
  };
  return (
    <form {...form.props} class="cfg-form" onSubmit={submit}>
      <NumberRows room={room} rows={rows} drafts={drafts} />
      <p class="muted small">{src ? t("cfg.valuesFrom", { device: sourceName(cs.cfg, src) }) : t("cfg.noThermostat")}</p>
      <FormFooter cancel={cancelOf(form, room)} reset={form.reset} look={form.look} submit={t("action.send")} busy={s.busy} off={!changed || s.other || unset} locked={lock.locked ? lock.press : undefined} />
      {lock.hint}
    </form>
  );
}

/**
 * kept is the programme the tab edits, kept in its form's place: the one
 * loaded, once nothing of the kept one differs from what it was loaded as,
 * or where the user loaded it again (replace); otherwise the edits stay,
 * with the tag they were loaded with, which a write then names.
 */
function kept(slot: { base: Programme | null; value: Programme | null; stored: Programme | null }, loaded: Programme | null): Programme | null {
  const edited = slot.value;
  if (loaded && edited !== loaded && (!edited || (slot.stored !== loaded && loaded.replace) || MassimoWeekProgram.dirtyDays(edited.model).length === 0)) {
    slot.value = loaded;
    slot.base = loaded;
  }
  slot.stored = loaded;
  return slot.value;
}

/**
 * ProgramTab is the week programme: the editor <massimo-week-program>
 * on the programme kept (kept), made once in an element the part leaves
 * to it and given the model again where another replaced it, its two
 * resets beside Cancel and Send; Send is on while a day differs from the
 * programme loaded, and from a key typed in the editor until its change
 * says whether it does, never in a room that cannot be set. Its form's
 * Cancel puts every day back as loaded.
 * Where the programme loaded names days on which the room's thermostats
 * differ, a notice above the editor offers Make them match (matchProgram),
 * off while the editor holds edits, while a write runs and in a room that
 * cannot be set.
 */
function ProgramTab({ room, cs }: { room: PageRoom; cs: ConfigState }) {
  useLook();
  const form = useConfigForm(room, "program", "program", { key: "cfg.form.program", args: { room: room.name } });
  const [typed, setTyped] = useState(false);
  const [, redraw] = useState(0);
  const editor = useRef<MassimoWeekProgram | null>(null);
  const at = form.place<Programme | null>("program");
  const prog = kept(at.slot(cs.program), cs.program);
  const p = prog?.model || null;
  const storedOn = sourceName(cs.cfg, p?.source);
  const dirty = p ? MassimoWeekProgram.dirtyDays(p).length > 0 : false;
  const changed = dirty || typed;
  form.track(changed, [{
    take() {
      if (!p) return;
      p.days = MassimoWeekProgram.copyDays(p.orig);
      p.copyTo = new Set();
      MassimoWeekProgram.selectDay(p, p.day);
      editor.current?.render(); // the days put back, no longer marked changed
    },
  }]);
  const s = sending(cs, "program");
  const lock = useLock(lockCube(room));
  const unset = !!unsetReason(room); // the tab kept for its changes alone (tabOff)
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (cs.sending || !prog || !changed || unset) return;
    form.save(() => configWrite(cs, "program", () => sendProgram(room, cs, prog)).then((ok) => {
      editor.current?.render(); // the days taken are no longer marked changed
      redraw((n) => n + 1);
      return ok;
    }));
  };
  return (
    <form {...form.props} class="cfg-form" onSubmit={submit} onInput={() => {
      setTyped(true);
      at.changed(); // the user's edit: the form's minute starts again, an unsaved form is changed again
    }} onChange={() => {
      // a change in the editor: what differs is known again
      setTyped(false);
      at.changed();
    }}>
      {cs.programError && <StateLine text={t("prog.cannotLoad", { error: cs.programError })} ok={false} cls="tile-result" />}
      {prog && !!cs.program?.differing.length && (
        <div class="prog-differs">
          <p class="small">{t("prog.differs")}</p>
          <button type="button" {...busyProps("prog-match", sending(cs, "match").busy)} disabled={changed || !!cs.sending || unset} aria-disabled={lock.locked ? "true" : undefined} onClick={(ev) => {
            if (lock.locked) return lock.press(ev.currentTarget);
            void configWrite(cs, "match", () => matchProgram(room, cs, prog)).then(() => editor.current?.render());
          }}>{t("prog.match")}</button>
          {changed && <p class="muted small">{t("prog.matchEdited")}</p>}
        </div>
      )}
      {p && <Island cls="prog-slot" keys={[p, storedOn]} fill={(el) => {
        let ed = editor.current;
        if (!ed) {
          ed = document.createElement("massimo-week-program") as MassimoWeekProgram;
          ed.kit = weekKit();
          editor.current = ed;
        }
        ed.model = p;
        ed.storedOn = storedOn;
        if (ed.parentElement !== el) el.replaceChildren(ed); // connected, it draws itself
        else ed.render();
      }} />}
      <FormFooter cancel={cancelOf(form, room)} look={form.look} submit={t("action.send")} busy={s.busy} off={!changed || s.other || unset} locked={lock.locked ? lock.press : undefined}
        extra={p && <Island tag="span" cls="prog-resets" keys={[p]} fill={(el) => el.replaceChildren(...(editor.current?.resetControls() || []))} />} />
      {lock.hint}
    </form>
  );
}

/**
 * copyChanges are the plan's changes of the Copy tab: for each room chosen
 * the stored settings of this room that are asked for, what they lack left
 * out, as is what a room without a radiator thermostat does not take.
 */
function copyChanges(cs: ConfigState, rooms: PageRoom[], what: string[]): RunChange[] {
  const cfg = cs.cfg;
  if (!cfg) return [];
  const fields = [...(what.includes("temps") ? TEMP_FIELDS : []), ...(what.includes("radiator") ? VALVE_FIELDS : [])];
  const days = what.includes("program") && cs.program ? MassimoWeekProgram.copyDays(cs.program.model.orig) : null;
  return rooms.flatMap((r) => {
    const radiator = r.devices.some((d) => isThermostat(d) && d.type !== "wall_thermostat");
    const set: Record<string, unknown> = {};
    for (const f of fields) {
      if (cfg[f] !== undefined && cfg[f] !== null && (radiator || !RADIATOR_ONLY.has(f))) set[f] = cfg[f];
    }
    if (days) set.program = days;
    return Object.keys(set).length ? [{ room_id: r.id, set }] : [];
  });
}

/**
 * CopyTab copies this room's stored settings to other rooms of its Cube, a
 * command and no settings form, as the House panel is: the rooms with a
 * thermostat to choose, with All rooms and None, and which of the
 * settings, kept in the configuration's state while it is open and across
 * a close. Its button, on while a room and a setting are chosen, opens the
 * review of what would be sent (ui/src/house/), from which a run of the
 * server sends it; a run started clears the rooms chosen, the settings as
 * the user set them.
 */
function CopyTab({ room, cs }: { room: PageRoom; cs: ConfigState }) {
  useLook();
  // the other rooms by the list, which it follows; their devices' states draw nothing here
  const list = roomsOfCube(room.cubeSerial);
  const others = untracked(() => list.filter((r) => r.id !== room.id && roomThermostat(r)));
  const chosenRooms = others.filter((r) => cs.copyRooms.map(Number).includes(r.id));
  const what = cs.copyWhat;
  const changes = copyChanges(cs, chosenRooms, what);
  const lock = useLock(lockCube(room));
  // the Cube's run of settings, going or over, whose progress or result, Retry and Undo open from here
  const run = runOf(room.cubeSerial);
  const held = !!run?.id && run.kind !== "restore";
  const result = useRef<HTMLButtonElement>(null);
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (cs.sending || lock.locked || !changes.length) return;
    cs.result = null;
    review({
      items: [{ serial: room.cubeSerial, request: { changes } }],
      sent: () => {
        cs.copyRooms = [];
      },
      back: () => result.current?.focus(),
    });
  };
  return (
    <form class="cfg-form" onSubmit={submit}>
      <p class="muted small">{t("copy.intro")}</p>
      {cs.programError && <StateLine text={t("prog.cannotLoad", { error: cs.programError })} ok={false} cls="tile-result" />}
      {cs.cfg && !cs.cfg.source && <p class="muted small">{t("copy.noSource")}</p>}
      <Choices title={t("copy.rooms")} label={t("copy.roomsAria")} options={others.map((r) => [String(r.id), r.name])} chosen={chosenRooms.map((r) => String(r.id))}
        set={(chosen) => {
          cs.copyRooms = chosen;
        }} all={{ all: t("copy.allRooms"), none: t("copy.none") }} empty={t("copy.noOther")} />
      <Choices title={t("copy.settings")} label={t("copy.settingsAria")} chosen={what} set={(chosen) => {
        cs.copyWhat = chosen;
      }} options={[["temps", t("copy.temps")], ["program", t("copy.program"), !cs.program], ["radiator", t("copy.radiator")]]} />
      <FormFooter cancel={() => closeConfig(room)} submit={t("copy.review")} off={!changes.length || !cs.cfg?.source} locked={lock.locked ? lock.press : undefined} />
      {!!chosenRooms.length && !!what.length && !changes.length && cs.cfg?.source && !(what.includes("program") && !cs.program) && <p class="muted small copy-nothing">{t("copy.nothingApplies")}</p>}
      {lock.hint}
      {held && (
        <button ref={result} type="button" class="copy-result" onClick={(ev) => {
          const button = ev.currentTarget;
          show([room.cubeSerial], () => button.focus());
        }}>{t(isLive(run) ? "house.showProgress" : "house.tray.result")}</button>
      )}
    </form>
  );
}

/**
 * Body is the open configuration: its tabs and the close, then the tab
 * shown, or that it loads, or why it could not be loaded with Close; the
 * result line of the last write under the tab, with Load the current
 * programme where the programme changed elsewhere. A tab the room cannot
 * use is greyed and says why; the tab shown gives way to the first that
 * can be used where it no longer can, the result line going with it as at
 * a pick, and where none can, the reason is in the tabs' place.
 */
function Body({ room }: { room: PageRoom }) {
  useLook();
  const cs = configOf(room);
  const tab = shownTab(room, cs.tab);
  const why = unsetReason(room);
  const res = cs.result;
  // kept as the one shown, so that it stays where a device gives the room the other back
  useLayoutEffect(() => {
    if (cs.tab === tab) return;
    cs.tab = tab;
    // the result was the tab's that gave way; not that of a write under way, which took it away (the room's last device removed or moved) and is still to be read
    if (!cs.sending) cs.result = null;
  }, [cs, tab]);
  const close = <IconButton glyph="×" cls="tab close" label={t("cfg.close")} title={t("cfg.closeTitle")} onClick={() => closeConfig(room)} />;
  return (
    <>
      {tab ? (
        <Tabs cls="config-tabs" listCls="config-tablist" label={t("cfg.sections")} current={tab} why={why}
          tabs={TABS.filter((tb) => !tabHidden(room, tb.key)).map((tb) => ({ ...tb, label: t("cfg.tab." + tb.key), off: tabOff(room, tb.key) }))} onPick={(key) => {
            cs.tab = key;
            cs.result = null;
          }}>
          {close}
        </Tabs>
      ) : (
        <div class="config-tabs">
          <p class="muted config-why">{why}</p>
          {close}
        </div>
      )}
      <div class="config-body">
        {cs.loading && <p class="muted">{t("cfg.loading")}</p>}
        {!cs.loading && cs.error && (
          <>
            <StateLine text={t("cfg.cannotLoad", { error: cs.error })} ok={false} cls="tile-result" />
            <button type="button" onClick={() => closeConfig(room)}>{t("action.close")}</button>
          </>
        )}
        {!cs.loading && !cs.error && (
          <>
            {tab === "room" && <RoomTab room={room} cs={cs} />}
            {tab === "temps" && <TempsTab room={room} cs={cs} />}
            {tab === "devices" && <ConfigDevices room={room} cs={cs} />}
            {tab === "program" && <ProgramTab room={room} cs={cs} />}
            {tab === "copy" && <CopyTab room={room} cs={cs} />}
            <ResultLine res={res} cls="tile-result" />
            {res?.reload && <button type="button" class="prog-reload" onClick={() => reloadProgram(room, cs)}>{t("prog.reload")}</button>}
          </>
        )}
      </div>
    </>
  );
}

/** Config is the tile's configuration area: hidden and empty while closed, else its tabs and the tab shown. */
export function Config({ room, ui }: { room: PageRoom; ui: RoomUI }) {
  useLook();
  const open = ui.config;
  return <div class={open ? "config-area" : "config-area hidden"}>{open && <Body room={room} />}</div>;
}
