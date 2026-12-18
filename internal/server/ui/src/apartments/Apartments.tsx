// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/apartments/Apartments.tsx
 *
 * System settings → Apartments as parts (AP Apartments v1.4, Block 4,
 * D41-A to D43-A, D51-E), built once per apartment and updated in place: a panel
 * per apartment, its head with its name, its key, its badges (the rooms, a
 * lost room, the stays now and coming) and its menu ⋯, which holds Remove,
 * asking first, a warning, under ⋯; in the body a notice where a room is
 * lost (a room or a Cube that was removed, or left out by a restore: taking
 * the room out is what is left), the settings form (key and name, kept by
 * the apartment's uid, shared/forms.ts, with Reset, Save and the disk in
 * the unsaved dialog; the key, the name and its own time zone, empty for
 * the server's), a warning where the zone in use disagrees with the rules
 * of the apartment's Cube (time_zone_mismatch), the rooms (a row each, read top down: its name, its
 * badge and ⋯, then its Cube, ⋯ holding Take out) with the room picker
 * across every Cube the server reads, a Picker whose groups are the Cubes
 * by their names, and the stays, each user's, a row each with its state and
 * ⋯ (Change dates…, End now or Remove, or Remove from the list for a stay
 * that is over), and the form that adds one: the user, and date and time
 * for its start and its end as local times, which the page sends as typed,
 * with the apartment's zone named beside them, the times starting at 15:00
 * and 11:00; the page does no zone arithmetic (D51-E). While the
 * guard stands (store.ts STAYS_ENFORCED, AP Apartments Q5-A) every stay
 * part is drawn greyed and says why, the notice above them and a tip on the
 * buttons and menu items, and sends nothing. The form that adds an
 * apartment is in the card's ⋯ (Add an apartment…).
 */

import type { RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Apartment, ApartmentRoom, Stay } from "../api";
import { Adder, showAdder } from "../shared/adder";
import { Badge, ResultLine } from "../shared/badge";
import { cardBadges, cardMenu, cardMenuButton, showCard } from "../shared/card";
import { Dots, keepFold } from "../shared/dots";
import { type Draft, Field, FormFooter, halfTyped, TextField, useDraft } from "../shared/field";
import { Fold, FoldHead } from "../shared/fold";
import { focusForm, useForm } from "../shared/forms";
import { ListRow } from "../shared/listrow";
import { useLook } from "../shared/look";
import { can, cubelessOf } from "../shared/me";
import { MenuItem, type PickEntry, Picker } from "../shared/menu";
import { NameField, useLabels } from "../shared/names";
import { isShown, showView } from "../shared/pages";
import { type Asked, busyProps, Question, useAsk, useBusy } from "../shared/question";
import { session, stillSession } from "../shared/session";
import { useTipOn } from "../shared/tip";
import {
  addStay, adding, apartmentPath, changeStay, createApartment, data, endStay, formKey, loadApartments, loadDetails, msg, panelUI, putRoom, removeApartment, said, saveApartment, STAYS_ENFORCED, takeRoomOut,
} from "./store";
import { ZoneList } from "../shared/zones";

/** The times a stay's form starts with, so that a changeover day has two guests (D44-A). */
const DEFAULT_START = "15:00";
const DEFAULT_END = "11:00";

/** The datalists of the zone names, one for the apartments' forms (ids are the document's). */
const ZONES_LIST = "apartment-zone-names";

const trim = (v: string) => v.trim();

/** nameOf is how an apartment is called on the page: its name, its key where it has none. */
function nameOf(a: Apartment): string {
  return a.name || a.key;
}

/** openForm shows an apartment's settings form and puts the focus into it, from any page: System settings shown, the card unfolded, the panel open. */
function openForm(uid: string, key = formKey(uid)): void {
  if (!isShown("system")) showView("system");
  showCard("sys-apartments");
  panelUI.of(uid).open = true;
  focusForm(key);
}

/** stayFormKey is the key of an apartment's stay form (shared/forms.ts), under its settings form's, so that forgetting the apartment forgets it. */
function stayFormKey(uid: string): string {
  return formKey(uid) + ":stay";
}

/** ownZone is the zone the apartment itself names, "" where the server's applies. */
function ownZone(a: Apartment): string {
  return a.time_zone_source === "apartment" ? a.time_zone : "";
}

/** cubeName is a Cube as the page names it: its name where the Cubes were read, else its serial. */
function cubeName(serial: string): string {
  return data.cubes.find((c) => c.serial === serial)?.name || serial;
}

/** ZoneMismatch is the warning that the zone in use disagrees with the rules of the apartment's Cube, naming the Cube and its rule names. */
function ZoneMismatch({ a }: { a: Apartment }) {
  useLook();
  const m = a.time_zone_mismatch;
  if (!m) return null;
  return <p class="notice small apartment-zone-mismatch" role="note">{t("apartments.zoneMismatch", { zone: a.time_zone, cube: cubeName(m.cube), rules: m.rules })}</p>;
}

/**
 * ApartmentForm is an apartment's key, name and own time zone (empty for
 * the server's, whose name the field shows), with Reset and Save, off
 * while all are as stored; the key is sent in lower case. A change of the
 * key is the apartment's new address: its stays and rooms stay with it.
 */
function ApartmentForm({ a }: { a: Apartment }) {
  useLook();
  const form = useForm({ key: formKey(a.uid), name: { key: "apartments.formName", args: { name: nameOf(a) } }, open: () => openForm(a.uid) });
  const key = useDraft(a.key, trim, form.place("key"));
  const name = useDraft(a.stored_name ?? a.name ?? "", trim, form.place("name"));
  const zone = useDraft(ownZone(a), trim, form.place("time_zone"));
  const body: { key?: string; name?: string; time_zone?: string } = {};
  if (key.changed) body.key = key.value.trim().toLowerCase();
  if (name.changed) body.name = name.value.trim();
  if (zone.changed) body.time_zone = zone.value.trim();
  const labels = useLabels(form, { path: apartmentPath(a.uid), cap: "apartments", reload: () => loadApartments() });
  const sends = Object.keys(body).length > 0;
  const changed = sends || labels.changed;
  form.track(changed, [key, name, zone, labels.taker]);
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (!changed) {
      msg(t("users.unchanged"), true);
      return;
    }
    if (labels.invalid) return;
    // the apartment's own fields first, then the changed translations of its name
    form.save(async () => {
      if (sends && !(await saveApartment(a, body))) return false;
      const r = await labels.save();
      if (r?.text) msg(r.text, r.ok);
      return r ? r.ok : true;
    });
  };
  return (
    <form {...form.props} class="apartment-form" onSubmit={submit}>
      <TextField label={t("apartments.key")} id={"apartment-key-" + a.uid} name="key" inputCls="mono" maxLength={32} required hint={t("apartments.keyHint")} draft={key} />
      <NameField labels={labels} label={t("apartments.name")} id={"apartment-name-" + a.uid} name="name" maxLength={100} draft={name} />
      <TextField label={t("apartments.zone")} id={"apartment-zone-" + a.uid} name="time_zone" inputCls="mono" maxLength={64} list={ZONES_LIST} placeholder={a.time_zone}
        hint={t(a.time_zone_source === "apartment" ? "apartments.zoneOwn" : "apartments.zoneServer", { zone: a.time_zone })} draft={zone} />
      <FormFooter submit={t("action.save")} look={form.look} reset={form.reset} off={!changed || labels.invalid} />
    </form>
  );
}

/**
 * RoomRow is a room of the apartment, a row read top down: its name, with
 * a badge where it is lost, and ⋯ at the end of that line, then its Cube,
 * or, for a lost room, what is left to do. ⋯ holds Take out.
 */
function RoomRow({ a, r }: { a: Apartment; r: ApartmentRoom }) {
  useLook();
  const send = useBusy();
  const name = r.lost ? t("apartments.roomLostName") : r.name || t("apartments.roomUnnamed", { id: String(r.room_id ?? "") });
  return (
    <ListRow as="li" cls="apartment-room" rootProps={{ "data-uid": r.room_uid, "data-lost": r.lost ? "true" : undefined }} title={name} titleCls="apartment-room-name"
      badges={r.lost ? <Badge kind="warn" text={t("apartments.roomLost")} /> : undefined}
      sub={r.lost ? t("apartments.roomLostSub") : data.cubes.find((c) => c.serial === r.cube)?.name || r.cube || ""} subCls="muted small" label={r.lost ? t("apartments.roomLostMenuLabel") : t("apartments.roomMenuLabel", { room: name })} busy={send.busy}
      items={<MenuItem cls="take-room-out" label={t("apartments.roomTakeOut")} disabled={send.busy} onClick={() => void send.run(() => takeRoomOut(a, r.room_uid, r.lost ? null : name))} />} />
  );
}

/**
 * RoomAdder is the room picker: a Picker whose groups are the Cubes the
 * server reads, by their names, with the rooms that are not in the
 * apartment yet; a room chosen is put in at once, the list off meanwhile.
 * Reading the Cubes needs the capability read: without it the picker is
 * greyed and a tip says why. Where there is none to add, it says so, and
 * whether that is for want of a Cube that can be read or because every
 * room is in already.
 */
function RoomAdder({ a }: { a: Apartment }) {
  useLook();
  const send = useBusy();
  const read = can("read");
  const tip = useTipOn(read ? "" : t("apartments.roomNeedsRead"));
  if (cubelessOf()) return null; // the picker's rooms are the Cubes', which the page reads none of for this user
  if (!read) {
    return (
      <div class="apartment-room-add apartment-room-add-grey">
        <button type="button" class="apartment-room-add-sum" {...tip.greyed}>{t("apartments.roomAdd")}</button>
        {tip.box}
      </div>
    );
  }
  const held = new Set(a.rooms.map((r) => r.room_uid));
  const entries: PickEntry[] = [];
  const names = new Map<string, string>();
  for (const c of data.cubes) {
    const free = c.rooms.filter((r) => r.room_uid && !held.has(r.room_uid));
    if (!free.length) continue;
    entries.push({ group: c.name });
    for (const r of free) {
      const uid = r.room_uid as string;
      names.set(uid, r.name || t("apartments.roomUnnamed", { id: String(r.id) }));
      entries.push({ value: uid, label: names.get(uid) as string, disabled: send.busy });
    }
  }
  if (!entries.length) return <p class="muted small apartment-room-none-to-add">{t(data.cubes.length ? "apartments.roomNoMore" : "apartments.roomNoCube")}</p>;
  return (
    <div class={"apartment-room-add" + (send.busy ? " busy" : "")}>
      <Picker id={"apartment-room-add-" + a.uid} cls="apartment-room-picker" summaryCls="apartment-room-picker-sum" entries={entries} value=""
        onPick={(uid) => void send.run(() => putRoom(a, uid, names.get(uid) || uid))} shown={{ label: t("apartments.roomAdd"), aria: t("apartments.roomAddLabel", { name: nameOf(a) }) }} />
    </div>
  );
}

/** RoomsBlock is the apartment's rooms, those lost last (the server's order), and the room picker. */
function RoomsBlock({ a }: { a: Apartment }) {
  useLook();
  return (
    <>
      <h4>{t("apartments.roomsTitle")}</h4>
      {!a.rooms.length && <p class="muted small apartment-rooms-none">{t("apartments.roomsNone")}</p>}
      {a.rooms.length > 0 && <ul class="apartment-rooms">{a.rooms.map((r) => <RoomRow key={r.room_uid} a={a} r={r} />)}</ul>}
      <RoomAdder a={a} />
    </>
  );
}

/** showLocal is a stay's local date-time as the server keeps it, "2026-12-24T15:00" as "2026-12-24 15:00"; no zone arithmetic. */
function showLocal(local: string | undefined): string {
  return local ? local.replace("T", " ") : "";
}

/** rangeOf says a stay's local dates: both, a start only, an end only, or always. */
function rangeOf(s: Stay): string {
  const from = showLocal(s.starts_local);
  const to = showLocal(s.ends_local);
  if (from && to) return t("apartments.stayRange", { from, to });
  if (from) return t("apartments.stayFromOnly", { from });
  if (to) return t("apartments.stayToOnly", { to });
  return t("apartments.stayAlways");
}

/** The badge kind of a stay's state. */
const STATE_KIND: Record<Stay["state"], string> = { current: "ok", coming: "fill-info", past: "mode" };

/**
 * StayRow is a stay, a row read top down: the user's name and the stay's
 * state, with ⋯ at the end of that line, then its local dates. ⋯ holds, by the stay's state, Change dates… and End now (a current
 * one), Change dates… and Remove (a coming one: it is deleted), Remove from
 * the list (a past one: a purge); the question each of the last three asks
 * is a warning under ⋯. While the guard stands every item is greyed and
 * sends nothing.
 */
function StayRow({ a, s, edit }: { a: Apartment; s: Stay; edit: (s: Stay) => void }) {
  useLook();
  const ask = useAsk<HTMLElement>();
  const reason = STAYS_ENFORCED ? "" : t("apartments.staysGuard");
  const tip = useTipOn(reason);
  const grey = reason ? tip.greyed : undefined;
  const user = s.user || t("apartments.userLost");
  const past = s.state === "past";
  const confirm = s.state === "current" ? "apartments.stayEndConfirm" : past ? "apartments.stayPurgeConfirm" : "apartments.stayRemoveConfirm";
  const yes = s.state === "current" ? "apartments.stayEnd" : past ? "apartments.stayPurge" : "apartments.stayRemove";
  return (
    <ListRow as="li" cls={"apartment-stay stay-" + s.state} rootProps={{ "data-id": s.id }} title={user} titleCls="apartment-stay-user"
      badges={<Badge kind={STATE_KIND[s.state]} text={t("apartments.state." + s.state)} />} sub={rangeOf(s)} subCls="muted small apartment-stay-dates"
      label={t("apartments.stayMenuLabel", { user })} menuRef={ask.ref} busy={ask.sending.busy}
      items={(
        <>
          {!past && <MenuItem cls="change-stay" label={t("apartments.stayChange")} greyed={grey} onClick={() => edit(s)} />}
          {s.state === "current" && <MenuItem cls="end-stay" label={t("apartments.stayEnd")} greyed={grey} disabled={ask.sending.busy} onClick={ask.ask} />}
          {s.state === "coming" && <MenuItem cls="remove-stay" label={t("apartments.stayRemove")} greyed={grey} disabled={ask.sending.busy} onClick={ask.ask} />}
          {past && <MenuItem cls="purge-stay" label={t("apartments.stayPurge")} greyed={grey} disabled={ask.sending.busy} onClick={ask.ask} />}
        </>
      )}>
      {tip.box}
      {ask.asking && (
        <Question ask={ask} kind="warning" text={t(confirm, { user })} yes={t(yes)} onYes={async () => {
          if (!(await endStay(a, s, past))) ask.done();
        }} />
      )}
    </ListRow>
  );
}

/** What the stay form's fields hold: the user, and the dates and times as typed. */
interface StayFields {
  user: string;
  startDate: string;
  startTime: string;
  endDate: string;
  endTime: string;
}

/** splitLocal is a local date-time "2026-12-24T15:00" as its date and its time, empty for none. */
function splitLocal(local: string | undefined): { date: string; time: string } {
  const [date = "", time = ""] = (local || "").split("T");
  return { date, time };
}

/** storedStay is what the stay form starts from: nothing typed and the times at their defaults, 15:00 and 11:00 (D44-A), or the stay it changes, as its local times. */
function storedStay(editing: Stay | null): StayFields {
  if (!editing) return { user: "", startDate: "", startTime: DEFAULT_START, endDate: "", endTime: DEFAULT_END };
  const from = splitLocal(editing.starts_local);
  const to = splitLocal(editing.ends_local);
  return { user: editing.user || "", startDate: from.date, startTime: from.time || DEFAULT_START, endDate: to.date, endTime: to.time || DEFAULT_END };
}

/**
 * StayForm adds a stay, or, after Change dates… of a row, changes one
 * (editing): a settings form kept by stayFormKey (shared/forms.ts), so
 * that what is typed outlives the panel and the unsaved dialog lists it.
 * The user's login name, and date and time of the start and of the end as
 * local times, sent as typed ("2026-12-24T15:00"), the apartment's zone
 * named under them (the server reads them in it); a date left empty is no
 * start or no end, but a date or a time half typed, or a date whose time
 * is cleared, is a mistake said at the field and never sent as none. Every
 * field is off and the button greyed with its reason while the guard
 * stands; its submit sends nothing then.
 */
function StayForm({ a, editing, done }: { a: Apartment; editing: Stay | null; done: () => void }) {
  useLook();
  const was = storedStay(editing);
  const form = useForm({ key: stayFormKey(a.uid), name: { key: "apartments.stayFormName", args: { name: nameOf(a) } }, open: () => openForm(a.uid, stayFormKey(a.uid)) });
  const user = useDraft(was.user, trim, form.place("user"));
  const startDate = useDraft(was.startDate, undefined, form.place("startDate"));
  const startTime = useDraft(was.startTime, undefined, form.place("startTime"));
  const endDate = useDraft(was.endDate, undefined, form.place("endDate"));
  const endTime = useDraft(was.endTime, undefined, form.place("endTime"));
  const drafts = [user, startDate, startTime, endDate, endTime];
  form.track(drafts.some((d) => d.changed), drafts);
  // Change dates… of another row, or none: the fields start from that stay, what was typed before gone
  // biome-ignore lint/correctness/useExhaustiveDependencies: only the stay changed is the trigger; take() reads the stored values of the latest drawing.
  useLayoutEffect(() => {
    for (const d of drafts) d.take();
  }, [editing?.id]);
  const reason = STAYS_ENFORCED ? "" : t("apartments.staysGuard");
  const tip = useTipOn(reason);
  const off = !!reason;
  const saving = form.look === "saving";
  const startDateRef = useRef<HTMLInputElement>(null);
  const startTimeRef = useRef<HTMLInputElement>(null);
  const endDateRef = useRef<HTMLInputElement>(null);
  const endTimeRef = useRef<HTMLInputElement>(null);
  /** localOf is the local date-time of a date and a time as typed, null for no date, undefined (said at the field) for a mistake. */
  const localOf = (what: string, date: string, time: string, dateRef: RefObject<HTMLInputElement | null>, timeRef: RefObject<HTMLInputElement | null>): string | null | undefined => {
    const bad = halfTyped(dateRef.current) || (date !== "" && (time === "" || halfTyped(timeRef.current)));
    const local = !bad && date ? date + "T" + time : null;
    if (bad || (date && local === null)) {
      msg(t("apartments.stayDateBad", { what }), false);
      (halfTyped(dateRef.current) || !date ? dateRef : timeRef).current?.focus();
      return undefined;
    }
    return local;
  };
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (off || saving || (!user.value.trim() && !editing)) return;
    const starts = localOf(t("apartments.stayFrom"), startDate.value, startTime.value, startDateRef, startTimeRef);
    if (starts === undefined) return;
    const ends = localOf(t("apartments.stayTo"), endDate.value, endTime.value, endDateRef, endTimeRef);
    if (ends === undefined) return;
    const body = { starts_local: starts, ends_local: ends };
    form.save(async () => {
      const ok = editing ? await changeStay(a, editing, body) : await addStay(a, user.value.trim(), body);
      if (ok && editing) done();
      return ok;
    });
  };
  const when = (what: string, id: string, date: Draft<string>, time: Draft<string>, dateRef: RefObject<HTMLInputElement | null>, timeRef: RefObject<HTMLInputElement | null>) => (
    <Field label={what} id={id + "-date"} wide>
      <span class="inline stay-when">
        <input ref={dateRef} type="date" id={id + "-date"} name={id + "-date"} value={date.value} disabled={off} aria-label={t("apartments.stayDate", { what })} onInput={(ev) => date.set(ev.currentTarget.value)} />
        <input ref={timeRef} type="time" id={id + "-time"} name={id + "-time"} value={time.value} disabled={off} aria-label={t("apartments.stayTime", { what })} onInput={(ev) => time.set(ev.currentTarget.value)} />
      </span>
    </Field>
  );
  return (
    <form {...form.props} class={"apartment-stay-form" + (off ? " stay-guarded" : "")} noValidate onSubmit={submit}>
      {editing && <p class="small stay-editing">{t("apartments.stayEditing", { user: editing.user || "" })}</p>}
      <TextField label={t("apartments.stayUser")} id={"stay-user-" + a.uid} name="stay-user" maxLength={254} hint={t("apartments.stayUserHint")} disabled={off || !!editing}
        value={user.value} set={user.set} />
      {when(t("apartments.stayFrom"), "stay-from-" + a.uid, startDate, startTime, startDateRef, startTimeRef)}
      {when(t("apartments.stayTo"), "stay-to-" + a.uid, endDate, endTime, endDateRef, endTimeRef)}
      <p class="muted small stay-zone">{t("apartments.stayWhenHint")} <span class="stay-zone-name">{t("apartments.stayZone", { zone: a.time_zone })}</span></p>
      <div class="actions">
        <span class="actions-right">
          {editing && <button type="button" class="form-cancel" onClick={() => { form.reset(); done(); }}>{t("action.cancel")}</button>}
          <button type="submit" {...busyProps("primary add-stay", saving)} {...(off ? tip.greyed : {})}>{t(editing ? "apartments.staySave" : "apartments.stayAdd")}</button>
        </span>
      </div>
      {tip.box}
    </form>
  );
}

/**
 * StaysBlock is the users with their stays: the notice of the guard while it
 * stands, each user's stays (the apartment's read, past ones too, grouped by
 * user in the server's order, by start), and the form. A row's Change dates…
 * fills the form with that stay.
 */
function StaysBlock({ a }: { a: Apartment }) {
  useLook();
  const [editing, setEditing] = useState<Stay | null>(null);
  const stays = data.details[a.uid]?.stays;
  const byUser = new Map<string, Stay[]>();
  for (const s of stays || []) byUser.set(s.user_uid, [...(byUser.get(s.user_uid) || []), s]);
  // the stay being changed may be gone or over after a read: the form then goes back to adding
  const live = editing && stays?.find((s) => s.id === editing.id && s.state !== "past");
  return (
    <>
      <h4>{t("apartments.staysTitle")}</h4>
      {!STAYS_ENFORCED && <p class="notice small apartment-stays-guard" role="note">{t("apartments.staysGuard")}</p>}
      {stays && !stays.length && <p class="muted small apartment-stays-none">{t("apartments.staysNone")}</p>}
      {[...byUser.entries()].map(([uid, list]) => (
        <div key={uid} class="apartment-stay-group" data-user={list[0].user || ""}>
          <h5 class="stay-user-name">{list[0].user || t("apartments.userLost")}</h5>
          <ul class="apartment-stays">{list.map((s) => <StayRow key={s.id} a={a} s={s} edit={setEditing} />)}</ul>
        </div>
      ))}
      <StayForm a={a} editing={live || null} done={() => setEditing(null)} />
    </>
  );
}

/**
 * ApartmentMenu is an apartment's ⋯ in its head (the pattern of a role's):
 * Remove, which opens the panel first, since its question's text sits in the
 * body, and asks, a warning. ⋯ turns while the request is sent.
 */
function ApartmentMenu({ a, ask, show }: { a: Apartment; ask: Asked; show: (open: boolean) => void }) {
  useLook();
  return (
    <Dots cls="apartment-menu" summaryCls="apartment-menu-sum" summaryRef={ask.ref} busy={ask.sending.busy} onClick={keepFold} label={t("apartments.menuLabel", { name: nameOf(a) })}>
      <MenuItem cls="remove-apartment" label={t("apartments.remove")} disabled={ask.sending.busy} onClick={() => {
        if (!panelUI.of(a.uid).open) show(true);
        ask.ask();
      }} />
    </Dots>
  );
}

/**
 * ApartmentPanel is an apartment: its head, with its name, its key and its
 * badges, and ⋯; in its body what the lost rooms say, its form, its rooms
 * and its stays, read when the panel opens.
 */
function ApartmentPanel({ a }: { a: Apartment }) {
  useLook();
  const ui = panelUI.of(a.uid);
  const ask = useAsk<HTMLElement>();
  // the panel's opening, which a click on its head and Remove in ⋯ both make: its stays are read as it opens
  const show = (o: boolean) => {
    ui.open = o;
    if (!o) return;
    const n = session();
    loadDetails(a.uid).catch((e: Error) => {
      if (stillSession(n)) msg(t("apartments.failed", { name: nameOf(a), error: e.message }), false);
    });
  };
  const badges = [
    <Badge key="rooms" kind="mode" text={tn("apartments.rooms", a.rooms.length)} />,
    a.rooms_lost > 0 && <Badge key="lost" kind="warn" text={tn("apartments.lost", a.rooms_lost)} />,
    a.current_stays > 0 && <Badge key="current" kind="ok" text={tn("apartments.current", a.current_stays)} />,
    a.coming_stays > 0 && <Badge key="coming" kind="mode" text={tn("apartments.coming", a.coming_stays)} />,
  ];
  return (
    <Fold cls="panel apartment-panel" open={ui.open} data={{ key: a.key, uid: a.uid }} onToggle={show}
      leaveTo={() => [cardMenuButton("sys-apartments"), document.querySelector<HTMLElement>("#sys-apartments-h .section-fold")]}
      summary={<FoldHead name={nameOf(a)} mono={a.name ? a.key : undefined} badges={badges} menu={<ApartmentMenu a={a} ask={ask} show={show} />} />}>
      <div class="apartment-body">
        {a.rooms_lost > 0 && <p class="notice small apartment-lost" role="note">{t("apartments.lostNotice")}</p>}
        <ApartmentForm a={a} />
        <ZoneMismatch a={a} />
        <RoomsBlock a={a} />
        <StaysBlock a={a} />
        {ask.asking && (
          <Question ask={ask} kind="warning" text={t("apartments.removeConfirm", { name: nameOf(a) })} yes={t("apartments.remove")} onYes={async () => {
            if (!(await removeApartment(a))) ask.done();
          }} />
        )}
      </div>
    </Fold>
  );
}

/** NewApartment is the form that adds an apartment: its key, its name and, optionally, its own time zone. */
function NewApartment() {
  useLook();
  const [key, setKey] = useState("");
  const [name, setName] = useState("");
  const [zone, setZone] = useState("");
  const create = useBusy();
  const submit = (ev: Event) => {
    ev.preventDefault();
    void create.run(() => createApartment(key.trim().toLowerCase(), name.trim(), zone.trim())).then((ok) => {
      if (ok) adding.on = false;
    });
  };
  return (
    <form class="panel apartment-new" onSubmit={submit}>
      <TextField label={t("apartments.key")} id="apartment-new-key" name="key" inputCls="mono" maxLength={32} required hint={t("apartments.keyHint")} value={key} set={setKey} />
      <TextField label={t("apartments.name")} id="apartment-new-name" name="name" maxLength={100} value={name} set={setName} />
      <TextField label={t("apartments.zone")} id="apartment-new-zone" name="time_zone" inputCls="mono" maxLength={64} list={ZONES_LIST} hint={t("apartments.zoneNew")} value={zone} set={setZone} />
      <div class="actions">
        <span class="actions-right">
          <button type="button" class="form-cancel" onClick={() => { adding.on = false; }}>{t("action.cancel")}</button>
          <button type="submit" {...busyProps("primary", create.busy)}>{t("apartments.create")}</button>
        </span>
      </div>
    </form>
  );
}

/** ApartmentsCard is the section's body: a panel per apartment, the form that adds one, the message line; the card's menu ⋯ holds Add an apartment. */
export function ApartmentsCard() {
  useLook();
  const list = data.list;
  const count = data.loaded ? tn("apartments.badge.count", list.length) : "";
  const add = t("apartments.add");
  // the card's head counts them, in the page's language, once they are read; nothing once forgotten
  useLayoutEffect(() => {
    cardBadges("sys-apartments", count ? [{ text: count, kind: "mode" }] : []);
  }, [count]);
  // its menu ⋯ holds Add an apartment, in the page's language
  useLayoutEffect(() => {
    cardMenu("sys-apartments", [{ id: "apartment-add", label: add, run: () => showAdder("sys-apartments", "apartment-new", adding.on, (v) => { adding.on = v; }) }]);
  }, [add]);
  return (
    <>
      <p class="muted small">{t("apartments.text")}</p>
      <ZoneList id={ZONES_LIST} />
      <div id="apartments-list">
        {data.loaded && !list.length && <p class="muted small apartments-none">{t("apartments.none")}</p>}
        {list.map((a) => <ApartmentPanel key={a.uid} a={a} />)}
      </div>
      <Adder card="sys-apartments" formId="apartment-new" shown={adding.on} set={(v) => { adding.on = v; }}>
        <NewApartment />
      </Adder>
      <ResultLine id="apartments-msg" cls="small cubes-msg" role="status" res={said.value} />
    </>
  );
}
