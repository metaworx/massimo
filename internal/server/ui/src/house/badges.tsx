// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/badges.tsx
 *
 * The badges of the page Room settings (AP HouseSettings, Block 7): a value's
 * badge in a card's head, with Filter and Set all in its menu, and the entry
 * of a Cube, a room or a device, with Reset, Set others like this, the
 * values in use and another value. A choice only adds to the selection;
 * what the filter or the lock leaves out is left as it is. What a badge
 * says is in its words, never in its colour alone.
 */

import type { ComponentChildren } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { ruleOf } from "../shared/configrules";
import { Icon } from "../shared/icon";
import { MenuItem } from "../shared/menu";
import { lockOf } from "../shared/runs";
import { useLook } from "../shared/look";
import { MenuBox, type Opened } from "./menubox";
import {
  apply, chosen, crossing, type Dev, dropped, free, idOf, inUse, listed, marks, mayChoose, next, nextValues, now, rangeText, reset, same, sending,
  type Setting, single, text, type Value,
} from "./values";
import { valueFilters } from "./view";

/** What a card's badges share: its setting, its devices shown, and whether more than one Cube is shown. */
export interface Card {
  setting: Setting;
  devs: Dev[];
  cubes: number;
  /** A filter of a Cube or of differences is on. */
  narrowed: boolean;
  /** The Cubes shown whose values are not read: no action reaches them. */
  unread: string[];
}

/** holder is the Cube that holds an action: one being sent to, where each device it would change is of such a Cube; else "". */
const holder = (change: Dev[]) => (change.length && change.every((d) => !!lockOf(d.serial)) ? change[0].serial : "");

/** pool are the devices an action changes: those of the free Cubes, unless only others would change. */
function pool(devs: Dev[], differs: (d: Dev) => boolean): Dev[] {
  const open = free(devs);
  return open.some(differs) || !devs.some(differs) ? open : devs;
}

const names = (serials: string[]) => [...new Set(serials)].map(cubeName).join(", ");

/** unreadWords names the Cubes not read, "" where all are. */
const unreadWords = (card: Card) => (card.unread.length ? t("roomsettings.notRead", { cubes: names(card.unread) }) : "");

/** words says how many devices have v now, and once sent where that differs; a Cube not read is named. */
function words(card: Card, v: Value): string {
  const nowN = card.devs.filter((d) => same(now(d, card.setting), v)).length;
  const then = card.devs.filter((d) => same(next(d, card.setting), v)).length;
  const have = tn("house.devices", nowN);
  return joined([then === nowN ? have : t("roomsettings.nowThen", { now: have, then: tn("house.devices", then) }), unreadWords(card)]) || "";
}

/** flags are what is amiss with the devices that have v, each kind with how many. */
function flags(card: Card, v: Value): string[] {
  const have = card.devs.filter((d) => same(now(d, card.setting), v));
  return (["onItsWay", "unconfirmed", "outOfDate", "notReread"] as const).flatMap((m) => {
    const n = have.filter((d) => marks(d, card.setting).includes(m)).length;
    return n ? [t("roomsettings.markCount", { devices: tn("house.devices", n), mark: t("programmes.mark." + m) })] : [];
  });
}

/** leftOut names the Cubes an action leaves out: those being sent to that hold it, else those passed over. */
function leftOut(devs: Dev[], change: Dev[], taken: Dev[]): string {
  if (holder(change)) return t("roomsettings.heldBy", { cubes: names(change.map((d) => d.serial)) });
  const out = devs.filter((d) => !taken.includes(d)).map((d) => d.serial);
  return out.length ? t("roomsettings.leftOut", { cubes: names(out) }) : "";
}

const joined = (parts: string[]) => parts.filter(Boolean).join(" · ") || undefined;

/** A choice from a menu: taken, the menu closed; refused, the reason said in it. */
function useChoice(menu: Opened) {
  const [refused, setRefused] = useState("");
  const said = useRef<HTMLParagraphElement>(null);
  // at the menu's end, which a narrow window scrolls: brought into sight, once
  // biome-ignore lint/correctness/useExhaustiveDependencies: as the refusal's words change
  useLayoutEffect(() => {
    said.current?.scrollIntoView({ block: "nearest" });
  }, [refused]);
  return {
    refused,
    take(why: string) {
      setRefused(why);
      if (!why) menu.done();
    },
    say: refused ? <p ref={said} class="notice sd-refused" role="alert">{refused}</p> : null,
  };
}

/** Item is a menu item that stays open, held by the Cube named where it would change only Cubes being sent to. */
function Item({ menu, cls, label, sub, current, held, onClick }: { menu: Opened; cls: string; label: string; sub?: string; current?: boolean; held?: string; onClick: () => void }) {
  return <MenuItem cls={cls} label={label} sub={sub} current={current} held={!!held} keepOpen
    icon={current ? <Icon symbol="icon-check" cls="ni" /> : <span class="menu-icon-none" />} onClick={() => (held ? menu.held(held) : onClick())} />;
}

/** HeadMenu is what a value's badge offers: Filter or Show all, and Set all rooms shown to the value. */
function HeadMenu({ menu, card, value }: { menu: Opened; card: Card; value: Value }) {
  useLook();
  const choice = useChoice(menu);
  const s = card.setting;
  const active = valueFilters.value[s.id] === idOf(value);
  const differs = (d: Dev) => !same(next(d, s), value);
  const taken = pool(card.devs, differs);
  const change = taken.filter(differs);
  const rooms = (list: Dev[]) => new Set(list.map((d) => d.serial + "-" + d.room)).size;
  const label = text(s, value);
  return (
    <>
      <p class="menu-group">{words(card, value)}</p>
      {flags(card, value).map((f) => <p key={f} class="small sd-note sd-said">{f}</p>)}
      <Item menu={menu} cls="sd-filter" label={t(active ? "roomsettings.showAll" : "roomsettings.filter")}
        sub={t(active ? "roomsettings.filterOff" : "roomsettings.filterOn", { value: label })} onClick={() => {
          const { [s.id]: _was, ...rest } = valueFilters.peek();
          valueFilters.value = active ? rest : { ...rest, [s.id]: idOf(value) };
          menu.done();
        }} />
      {!s.perDevice && mayChoose(s) && (change.length ? (
        <Item menu={menu} cls="sd-set-all" held={holder(change)}
          label={tn(card.unread.length ? "roomsettings.setRooms" : "roomsettings.setAll", rooms(taken), { value: label })}
          sub={joined([tn("roomsettings.roomsChange", rooms(change)), card.narrowed ? t("roomsettings.onlyShown") : "", leftOut(card.devs, change, taken), unreadWords(card)])}
          onClick={() => choice.take(apply(taken, s, value, () => false))} />
      ) : (
        <p class="muted small sd-note">
          {joined([t(card.unread.length ? "roomsettings.readHave" : card.narrowed ? "roomsettings.allShownHave" : "roomsettings.allHave"), unreadWords(card)])}
        </p>
      ))}
      {choice.say}
    </>
  );
}

/** HeadBadge is a value's badge in a card's head: how many devices have it once sent, and the change. */
export function HeadBadge({ card, value }: { card: Card; value: Value }) {
  useLook();
  const s = card.setting;
  const before = card.devs.filter((d) => same(now(d, s), value)).length;
  const then = card.devs.filter((d) => same(next(d, s), value)).length;
  const active = valueFilters.value[s.id] === idOf(value);
  const delta = then - before;
  const amiss = flags(card, value);
  return (
    <MenuBox id={"h|" + s.id + "|" + idOf(value)} card={s.id}
      cls={"sd-hb" + (active ? " active" : "") + (delta ? " pending" : "")}
      summary={<>
        {active && <><Icon symbol="icon-filter" cls="ni" /><span class="visually-hidden">{t("roomsettings.filtering")} </span></>}
        <span class="sd-hb-value">{text(s, value)}</span>{" "}
        <span class="sd-hb-count">{then}</span>{" "}
        <span class="visually-hidden">{words(card, value)}</span>
        {!!delta && <><span class="sd-old" aria-hidden="true">({delta > 0 ? "+" : "−"}{Math.abs(delta)})</span><Icon symbol="icon-clock" cls="ni" /></>}
        {!!amiss.length && <span class="sd-flag"><Icon symbol="mark-warn" cls="ni" /><span class="visually-hidden">{amiss.join(", ")}</span></span>}
      </>}>
      {(menu) => <HeadMenu menu={menu} card={card} value={value} />}
    </MenuBox>
  );
}

/** An entry: a Cube's, a room's or a device's, with the devices it stands for. */
export interface EntryOf {
  kind: "cube" | "room" | "device";
  id: string;
  name: string;
  devs: Dev[];
  /** A room of one thermostat: its line is the device's. */
  single?: boolean;
  /** Of a thermostat of a room of several. */
  room?: Dev[];
  /** Its value differs from its room's. */
  odd?: boolean;
}

/** iconOf and wordOf say what an entry is. */
const iconOf = (e: EntryOf) => (e.kind === "cube" ? "icon-cube3d" : e.kind === "room" ? "icon-room" : e.devs[0].wall ? "icon-wall" : "icon-radiator");
const wordOf = (e: EntryOf) => (e.kind === "cube" ? t("house.cubeFilter") : e.kind === "room" ? t("programmes.room") : e.devs[0].wall ? "WT" : "RT");

/** match is how an entry stands to the filtered value once sent: all of it, part, none; "" without a filter. */
function match(s: Setting, devs: Dev[]): "" | "full" | "part" | "none" {
  const f = valueFilters.value[s.id];
  if (f === undefined) return "";
  const hit = devs.filter((d) => idOf(next(d, s)) === f).length;
  return !hit ? "none" : hit === devs.length ? "full" : "part";
}

/** EntryContent is what an entry shows: the mark of the filter, its kind, its value once sent or mixed, its name, what it has now where that changes, and what the server says of it. */
function EntryContent({ card, e }: { card: Card; e: EntryOf }) {
  useLook();
  const s = card.setting;
  const value = single(e.devs, s);
  const known = nextValues(e.devs, s).length;
  const unknown = e.devs.some((d) => next(d, s) === undefined);
  // several values, or some known and some not
  const mixed = known > 1 || (known === 1 && unknown);
  const nows = listed(e.devs, s, now);
  const unsent = e.devs.filter((d) => chosen(d, s));
  const going = e.devs.filter((d) => sending(d, s));
  const pending = unsent.length + going.length > 0;
  const m = match(s, e.devs);
  const said = [...new Set(e.devs.flatMap((d) => marks(d, s)))].map((x) => t("programmes.mark." + x));
  if (unknown && mixed) said.push(t("roomsettings.unknown"));
  // a choice whose right is gone, and one that a change from elsewhere put across the other bound
  if (e.devs.some((d) => dropped(d, s))) said.push(t("roomsettings.noLockRight"));
  const across = crossing(unsent, s, (d) => next(d, s), ["roomsettings.aboveMax", "roomsettings.belowMin"]);
  return (
    <>
      {m && m !== "none" && <span class={"sd-match sd-match-" + m} aria-hidden="true">{m === "full" && <Icon symbol="icon-check" cls="ni" />}</span>}
      <Icon symbol={iconOf(e)} cls="ni sd-kind" />
      <span class="visually-hidden">{wordOf(e)} </span>
      <span class="sd-value">{mixed ? t("roomsettings.mixed") : text(s, value)}</span>{" "}
      <span class="sd-name">{e.name}</span>
      {pending && (
        <span class="sd-old">
          {" "}({mixed ? "" : t("roomsettings.now", { value: nows.length > 1 ? t("roomsettings.mixed") : nows[0] }) + ", "}
          {unsent.length ? (e.devs.length > 1 ? tn("roomsettings.devicesUnsent", unsent.length) : t("roomsettings.notSent")) : t("roomsettings.beingSent")})
        </span>
      )}
      {pending && <Icon symbol="icon-clock" cls="ni" />}
      {!!said.length && <span class="sd-said"> {said.join(", ")}</span>}
      {across && <span class="sd-said sd-across"> {across}</span>}
      {e.odd && <span class="sd-odd"> <Icon symbol="mark-warn" cls="ni" />{t("roomsettings.differs")}</span>}
      {m && <span class="visually-hidden">, {t("roomsettings.match." + m)}</span>}
    </>
  );
}

/** levels are the wider sets a single value can be copied to, from an entry. */
function levels(card: Card, e: EntryOf): [string, Dev[]][] {
  const out: [string, Dev[]][] = [];
  const serial = e.devs[0].serial;
  if (e.kind === "device" && !e.single && e.room && e.room.length > 1) out.push(["roomsettings.thisRoom", e.room]);
  if (e.kind !== "cube") out.push(["roomsettings.thisCube", card.devs.filter((d) => d.serial === serial)]);
  if (card.cubes > 1) out.push(["house.allCubes", card.devs]);
  return out;
}

/** Other is another value than those in use: a number, the descaling's day and hour, or the other of two. */
function Other({ menu, card, e, choose }: { menu: Opened; card: Card; e: EntryOf; choose: (v: Value) => void }) {
  useLook();
  const s = card.setting;
  const held = holder(e.devs);
  const first = next(e.devs[0], s);
  const [typed, setTyped] = useState(() => (s.id === "decalc" && first ? String((first as [string, number])[1]) : ""));
  const [day, setDay] = useState(() => (s.id === "decalc" && first ? (first as [string, number])[0] : "saturday"));
  const head = <><hr class="menu-sep" /><p class="menu-group">{t("roomsettings.otherValue")}</p></>;
  if (s.id === "display_actual" || s.id === "locked") {
    const rest = [false, true].filter((v) => !inUse(card.devs, s).some((x) => same(x, v)));
    if (!rest.length) return null;
    return <>{head}{rest.map((v) => <Item key={String(v)} menu={menu} cls="sd-other" label={text(s, v)} held={held} onClick={() => choose(v)} />)}</>;
  }
  const field = s.fields[s.fields.length - 1];
  const rule = ruleOf(field);
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (held) return menu.held(held);
    const n = typed.trim() === "" ? Number.NaN : Number(typed);
    choose(s.id === "decalc" ? [day, n] : n);
  };
  return (
    <>
      {head}
      <form class="sd-number" noValidate onSubmit={submit}>
        {s.id === "decalc" && (
          <select name="day" aria-label={t("house.decalcDay")} value={day} onChange={(ev) => setDay(ev.currentTarget.value)}>
            {MassimoWeekProgram.DAYS.map((d) => <option key={d} value={d}>{t("day." + d)}</option>)}
          </select>
        )}
        <input type="number" name="value" min={rule?.min} max={rule?.max} step={rule?.step} value={typed}
          aria-label={s.id === "decalc" ? t("house.decalcHour") : t("roomsettings.otherFor", { setting: t(s.name), name: e.name })}
          onInput={(ev) => setTyped(ev.currentTarget.value)} />
        <button type="submit" class="sd-set" data-keep-open="" aria-disabled={held ? "true" : undefined}>{t("roomsettings.set")}</button>
        <small class="muted">{rangeText(field)}</small>
      </form>
    </>
  );
}

/** EntryMenu is what an entry offers; without the right to choose, Reset alone. */
function EntryMenu({ menu, card, e }: { menu: Opened; card: Card; e: EntryOf }) {
  useLook();
  const choice = useChoice(menu);
  const s = card.setting;
  const one = single(e.devs, s);
  const own = e.kind === "device" && !e.single;
  const taking = (devs: Dev[], v: Value, ownOf: boolean) => {
    const differs = (d: Dev) => !same(next(d, s), v);
    const taken = pool(devs, differs);
    return choice.take(apply(taken, s, v, () => ownOf));
  };
  const heldFor = (devs: Dev[], v: Value) => holder(devs.filter((d) => !same(next(d, s), v)));
  const picked = e.devs.filter((d) => chosen(d, s) || dropped(d, s));
  const like = one === undefined || s.perDevice ? [] : levels(card, e).flatMap(([key, devs]) => {
    const differs = (d: Dev) => !same(next(d, s), one);
    const change = pool(devs, differs).filter(differs);
    return change.length ? [{ key, devs, change }] : [];
  });
  return (
    <>
      {listed(e.devs, s, next).length > 1 && <p class="muted small sd-note">{t("roomsettings.values", { list: listed(e.devs, s, next).join(", ") })}</p>}
      {!!picked.length && (
        <Item menu={menu} cls="sd-reset" label={t("roomsettings.resetTo", { value: listed(picked, s, now).join(", ") })} sub={t("roomsettings.resetSub")}
          held={holder(picked)} onClick={() => choice.take(reset(picked, s))} />
      )}
      {mayChoose(s) && (
        <>
          {!!like.length && (
            <>
              <p class="menu-group">{t("roomsettings.likeThis")}</p>
              {like.map((l) => (
                <Item key={l.key} menu={menu} cls="sd-like" held={holder(l.change)}
                  label={t(l.key === "house.allCubes" && card.unread.length ? "roomsettings.cubesRead" : l.key)}
                  sub={joined([tn("roomsettings.devicesChange", l.change.length, { value: text(s, one) }), card.narrowed ? t("roomsettings.onlyShown") : "",
                    leftOut(l.devs, l.change, pool(l.devs, (d) => !same(next(d, s), one))), l.key === "roomsettings.thisRoom" || l.key === "roomsettings.thisCube" ? "" : unreadWords(card)])}
                  onClick={() => taking(l.devs, one as Value, false)} />
              ))}
            </>
          )}
          <p class="menu-group">{t("roomsettings.inUse")}</p>
          {inUse(card.devs, s).map((v) => (
            <Item key={idOf(v)} menu={menu} cls="sd-use" label={text(s, v)} sub={words(card, v)} current={same(one, v)}
              held={heldFor(e.devs, v)} onClick={() => (same(one, v) ? menu.done() : taking(e.devs, v, own))} />
          ))}
          <Other menu={menu} card={card} e={e} choose={(v) => taking(e.devs, v, own)} />
        </>
      )}
      {choice.say}
    </>
  );
}

/** Entry is a Cube's, a room's or a device's badge: a button that opens its menu, or, where nothing can be chosen or taken back there, what it says alone. */
export function Entry({ card, e }: { card: Card; e: EntryOf }) {
  useLook();
  const s = card.setting;
  const m = match(s, e.devs);
  const pending = e.devs.some((d) => chosen(d, s) || sending(d, s));
  const cls = "sd-entry sd-" + e.kind + (pending ? " pending" : "") + (m ? " sd-m-" + m : "");
  const content: ComponentChildren = <EntryContent card={card} e={e} />;
  // the offset is each device's own; the key lock needs lock, a choice of it made before can still be taken back
  if ((!mayChoose(s) && !e.devs.some((d) => dropped(d, s))) || (s.perDevice && e.devs.length > 1)) return <span class={cls + " sd-plain"} data-key={e.id}>{content}</span>;
  return (
    <MenuBox id={e.id} card={s.id} cls={cls} summary={content}>
      {(menu) => <EntryMenu menu={menu} card={card} e={e} />}
    </MenuBox>
  );
}
