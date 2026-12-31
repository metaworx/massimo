// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/Settings.tsx
 *
 * The page Room settings (#roomsettings; AP HouseSettings, Block 7): a card per
 * setting over the rooms of the Cubes shown, one open at a time, its head
 * with a badge per value in use and its body with each Cube, room and
 * device; the week programme, a page of its own, is a link. What is chosen
 * collects in the selection the page Week programmes shares and goes by the
 * foot's Review. The values are the server's (overview.ts); nothing is read
 * while the page is not shown.
 */

import { useEffect } from "preact/hooks";
import { useLook } from "../shared/look";
import { Icon } from "../shared/icon";
import { page } from "../shared/pages";
import { inOrder } from "../shared/order";
import { useOwnId } from "../shared/ownid";
import { barred, type Choice, choices, gone, isSending } from "../shared/runselection";
import { BudgetStrip } from "./budget";
import { type Card, Entry, HeadBadge } from "./badges";
import { cubesShown, FilterBar } from "./filterbar";
import { oneCube } from "../shared/runs";
import { overviewOf, Reader, SETTINGS_VIEW, VIEW } from "./overview";
import { chosen, type Dev, differs, dropped, holds, idOf, inUse, listed, next, now, nowValues, roomsRead, sending, type Setting, SETTINGS, type SettingsRoom } from "./values";
import { Tray } from "./tray";
import { addressOf, folds, narrow, openCard, settingsFilter, useCubeAddress, setByHand, valueFilters } from "./view";

/** A Cube as the page shows it. */
interface CubeRead {
  serial: string;
  loaded: boolean;
  error: string;
  rooms: SettingsRoom[];
}

/** RoomLine is a room's line: its badge, and its devices where unfolded; a room of one thermostat has one badge. */
function RoomLine({ card, room }: { card: Card; room: SettingsRoom }) {
  useLook();
  const s = card.setting;
  const devs = room.devices.filter((d) => holds(d, s));
  if (!devs.length) return null;
  const id = "e|" + s.id + "|" + room.key;
  if (devs.length === 1) {
    return (
      <li class="sd-room" data-cube={room.serial} data-room={room.id}>
        <Entry card={card} e={{ kind: "device", id, name: room.name, devs, single: true }} />
      </li>
    );
  }
  const fold = s.id + "|" + room.key;
  // unfolded where their values differ, one of them is unknown or one is chosen, as long as nobody folded it
  const open = folds.value[fold] ?? (listed(devs, s, next).length > 1 || listed(devs, s, now).length > 1 || devs.some((d) => chosen(d, s) || dropped(d, s) || sending(d, s)));
  return (
    <li class={"sd-room" + (open ? " is-open" : "")} data-cube={room.serial} data-room={room.id}>
      <Entry card={card} e={{ kind: "room", id, name: room.name, devs }} />
      <button type="button" class="sd-unfold" aria-expanded={open} aria-label={t("roomsettings.devicesOf", { room: room.name })} onClick={() => {
        folds.value = { ...folds.peek(), [fold]: !open };
      }}><Icon symbol="icon-chevron" cls="fold-i" /></button>
      {open && (
        <ul class="sd-devices">
          {devs.map((d) => (
            <li key={d.rf} data-rf={d.rf}>
              <Entry card={card} e={{ kind: "device", id: id + "|" + d.rf, name: d.name, devs: [d], room: devs, odd: differs(d, devs, s) }} />
            </li>
          ))}
        </ul>
      )}
    </li>
  );
}

/** CubeBlock is a Cube's part of an open card. */
function CubeBlock({ card, cube }: { card: Card; cube: CubeRead }) {
  useLook();
  const devs = card.devs.filter((d) => d.serial === cube.serial);
  if (!devs.length) return null;
  return (
    <div class="sd-cube-block" data-cube={cube.serial}>
      <Entry card={card} e={{ kind: "cube", id: "e|" + card.setting.id + "|" + cube.serial, name: cubeName(cube.serial), devs }} />
      <ul class="sd-rooms">{cube.rooms.map((r) => <RoomLine key={r.key} card={card} room={r} />)}</ul>
    </div>
  );
}

/** cubeNames names the Cubes of choices, in the order Cubes are listed. */
const cubeNames = (list: Choice[]) => inOrder([...new Set(list.map((c) => c.serial))]).map(cubeName).join(", ");

/** choicesOf are the choices of a setting, of any Cube. */
const choicesOf = (s: Setting): Choice[] => choices.value.filter((c) => s.fields.includes(c.field));

/** Pill counts what is chosen of a setting, choices of devices that left their room and those that cannot be sent aside: not sent yet, being sent, and hidden by the filter. */
function Pill({ setting, shown }: { setting: Setting; shown: string[] }) {
  useLook();
  const left = [...new Set(choicesOf(setting).map((c) => c.serial))].flatMap(gone);
  const all = choicesOf(setting).filter((c) => !left.includes(c) && (isSending(c) || !barred(c)));
  if (!all.length) return null;
  const devices = (list: Choice[]) => new Set(list.map((c) => c.serial + " " + c.rf)).size;
  const going = all.filter(isSending);
  const unsent = all.filter((c) => !isSending(c));
  const hidden = all.filter((c) => !shown.includes(c.serial));
  const words = [
    unsent.length ? tn("roomsettings.devicesUnsent", devices(unsent)) : "",
    going.length ? tn("roomsettings.devicesSending", devices(going)) : "",
    !hidden.length ? ""
      : oneCube.value ? tn("roomsettings.devicesElsewhere", devices(hidden), { cubes: cubeNames(hidden) })
      : tn("roomsettings.devicesHidden", devices(hidden)),
  ].filter(Boolean).join(" · ");
  return <span class="sd-pill small"><Icon symbol="icon-clock" cls="ni" />{words}</span>;
}

/** SettingCard is a setting's card: its head, and where open its Cubes. */
function SettingCard({ card, cubes, all, shown, cube }: { card: Card; cubes: CubeRead[]; all: Dev[]; shown: string[]; cube: string }) {
  useLook();
  const s = card.setting;
  const open = openCard.value === s.id;
  const body = useOwnId("sd-body");
  // under "one" no filter is set, yet what is chosen may be another Cube's
  const hidden = (oneCube.value || !!cube) && choicesOf(s).some((c) => !shown.includes(c.serial));
  const walls = all.filter((d) => d.wall && !holds(d, s)).length;
  const unknown = card.devs.filter((d) => next(d, s) === undefined).length;
  return (
    <section class={"tile sd-card" + (open ? "" : " folded")} data-card={s.id}>
      <div class="tile-head section-head">
        <h3><button type="button" class="section-fold" aria-expanded={open} aria-controls={open ? body : undefined} onClick={() => {
          openCard.value = open ? "" : s.id;
        }}><Icon symbol="icon-chevron" cls="fold-i" />{t(s.name)}</button></h3>
        <div class="sd-values" role="group" aria-label={t("roomsettings.valuesOf", { setting: t(s.name) })}>
          {inUse(card.devs, s).map((v) => <HeadBadge key={idOf(v)} card={card} value={v} />)}
          {!!unknown && <span class="muted small">{tn("roomsettings.devicesUnknown", unknown)}</span>}
        </div>
        <Pill setting={s} shown={shown} />
      </div>
      {open && (
        <div class="sd-body" id={body}>
          {s.perDevice && <p class="muted small sd-note">{t("roomsettings.offsetNote")}</p>}
          {!!walls && <p class="muted small sd-note">{tn("roomsettings.wallsLeftOut", walls)}</p>}
          {s.id === "display_actual" && <p class="muted small sd-note">{t("roomsettings.displayNote")}</p>}
          {!card.devs.length && hidden && (
            <p class="muted">
              {oneCube.value ? t("roomsettings.onlyElsewhere", { cubes: cubeNames(choicesOf(s).filter((c) => !shown.includes(c.serial))) }) : t("roomsettings.onlyHidden")}
            </p>
          )}
          {cubes.map((c) => <CubeBlock key={c.serial} card={card} cube={c} />)}
        </div>
      )}
    </section>
  );
}

/** Page is the page while it is shown. */
function Page() {
  useLook();
  const f = settingsFilter.value;
  const shown = cubesShown(f);
  const cubes: CubeRead[] = shown.map((serial) => {
    const { data, error, awaited } = overviewOf(serial);
    return { serial, loaded: !!data, error, rooms: data ? roomsRead(serial, data, awaited) : [] };
  });
  const devices = cubes.flatMap((c) => c.rooms.flatMap((r) => r.devices));
  const unread = cubes.filter((c) => !c.loaded).map((c) => c.serial);
  useCubeAddress(SETTINGS_VIEW, settingsFilter);

  const narrowed = f.differing || cubes.length < state.cubes.filter((c) => c.serial).length;
  const cards: Card[] = SETTINGS.map((setting) => ({ setting, devs: devices.filter((d) => holds(d, setting)), cubes: cubes.length, narrowed, unread }));
  const visible = cards.filter((c) => {
    const picked = choicesOf(c.setting).length > 0;
    if (!c.devs.length && !picked) return false;
    return !f.differing || nowValues(c.devs, c.setting).length > 1 || picked;
  });
  // a filter for a value nothing shows any more is dropped
  const stale = cards.filter((c) => {
    const v = valueFilters.value[c.setting.id];
    return v !== undefined && !!c.devs.length && !inUse(c.devs, c.setting).some((x) => idOf(x) === v);
  }).map((c) => c.setting.id);
  useEffect(() => {
    const gone = Object.keys(valueFilters.peek()).filter((id) => stale.includes(id));
    if (gone.length) valueFilters.value = Object.fromEntries(Object.entries(valueFilters.peek()).filter(([id]) => !gone.includes(id)));
  });

  const rooms = cubes.reduce((n, c) => n + c.rooms.length, 0);
  const mixed = cards.filter((c) => nowValues(c.devs, c.setting).length > 1).length;
  const loaded = cubes.some((c) => c.loaded);
  const hides = (c: Choice) => !shown.includes(c.serial);
  const heading = () => document.querySelector<HTMLElement>("#roomsettings h2");
  // other Cubes' cards are drawn anew: no menu opened over one Cube's rooms acts on another's
  const of = [...shown].sort().join(); // the Cubes, not their order: another tab may bring another

  return (
    <>
      {shown.map((s) => <Reader key={s} serial={s} />)}
      <div class="week-title">
        <h2 tabIndex={-1}>{t("roomsettings.title")}</h2>
        {loaded && (
          <p class="muted small sd-summary">
            {[tn("programmes.rooms", rooms), tn("house.devices", devices.length), tn("roomsettings.mixedSettings", mixed), unread.length ? t("roomsettings.notRead", { cubes: unread.map(cubeName).join(", ") }) : ""]
              .filter(Boolean).join(" · ")}
          </p>
        )}
      </div>
      <FilterBar filter={f} only={t("house.onlyDiffering")} set={(v) => setByHand(settingsFilter, v)} />
      <BudgetStrip shown={shown} narrow={narrow.value} />
      {cubes.map((c) => (
        <p key={c.serial} class="sd-unread small" data-cube={c.serial}>
          {c.error && <span class="week-error" role="alert">{cubeName(c.serial)}: {c.error}</span>}
          {!c.loaded && !c.error && <span class="muted" role="status">{cubeName(c.serial)}: {t("house.loading")}</span>}
        </p>
      ))}
      <a class="tile sd-card sd-week" href={addressOf(VIEW, settingsFilter)}>
        <span>{t("programmes.title")}</span>
        <Icon symbol="icon-chevron" cls="ni" />
      </a>
      {visible.map((c) => <SettingCard key={of + "|" + c.setting.id} card={c} cubes={cubes} all={devices} shown={shown} cube={f.cube} />)}
      {loaded && !visible.length && <p class="muted">{t(f.differing && devices.length ? "roomsettings.noDifference" : "programmes.empty")}</p>}
      <Tray narrow={narrow.value} hides={hides} back={() => heading()?.focus()} />
    </>
  );
}

/** Settings is the page, drawn while it is shown. */
export function Settings() {
  useLook();
  return page.value === SETTINGS_VIEW ? <Page /> : null;
}
