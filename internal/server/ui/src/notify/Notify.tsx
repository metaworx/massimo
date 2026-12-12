// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/notify/Notify.tsx
 *
 * 👤 → Notifications as a part, drawn once into its card and updated in
 * place: why the signed-in user has none, or this browser's state with
 * the name of this device and Turn on or Turn off; a row per kind with
 * its switch and its delay or threshold, a kind told only to a holder of
 * a capability offered to them alone (a server backup that failed, to a
 * holder of backup.retry), each saved a second after the
 * last change, a value out of bounds marked on its field with the range
 * before it and not sent until the field holds one inside; the user's
 * devices, each with its menu ⋯ and Remove in it (AP Dropdowns v1.3,
 * Block 11); and the line under the lists. Each rule is saved
 * as it is changed, as notify.js saved it: a rule has no Save, so the
 * card has no marks (UnsavedMarks D6-A).
 */

import type { RefObject } from "preact";
import { useRef, useState } from "preact/hooks";
import type { PushSubscription } from "../api";
import { Badge, Notice, ResultLine } from "../shared/badge";
import { hid } from "../shared/cls";
import { Dots } from "../shared/dots";
import { type Limit, NumberField, Switch, TextField, useDraft } from "../shared/field";
import { GroupTitle } from "../shared/grouptitle";
import { useLang } from "../shared/lang";
import { can, me } from "../shared/me";
import { MenuItem } from "../shared/menu";
import { BusyButton, useBusy } from "../shared/question";
import { useHandover } from "../shared/handover";
import { fmtWhen } from "../shared/time";
import { removeDevice, rules, saveRules, shown, thisBrowser, turnOff, turnOn, unavailable, unsupported } from "./send";
import { AFTER, BELOW, KINDS, NEEDS, notify, said } from "./store";

/**
 * Value is a rule's delay (after_min, whole minutes) or threshold
 * (below_c), as its field is left: within bounds it is taken and saved;
 * out of them the field is marked and the range shown before it, and
 * nothing is saved until it holds one inside, whatever a save meanwhile
 * says. What is typed is a draft of the rule shown, so that a read of the
 * rules leaves it.
 */
function Value({ kind, k, bounds, step, label, unit }: { kind: string; k: "after_min" | "below_c"; bounds: [number, number]; step: number; label: string; unit: string }) {
  void notify.ver;
  const r = shown()[kind];
  const draft = useDraft(String(r[k] ?? ""), (v) => (v.trim() === "" ? "" : Number(v)));
  const [over, setOver] = useState(false);
  const limit: Limit = { text: t("notify.range", { min: bounds[0], max: bounds[1] }), over };
  return (
    <NumberField label={label} id={"notify-" + kind + "-value"} unit={unit} min={bounds[0]} max={bounds[1]} step={step} limit={limit}
      disabled={!r.on || !notify.loaded} value={draft.value} set={draft.set} onChange={(text) => {
        const v = text === "" ? undefined : Number(text);
        const ok = typeof v === "number" && v >= bounds[0] && v <= bounds[1] && (k !== "after_min" || Number.isInteger(v));
        setOver(!ok);
        if (!ok) return;
        rules()[kind][k] = v;
        notify.ver++;
        saveRules(kind);
      }} />
  );
}

/** RuleRow is a kind's row: its switch, with its help, and its delay or threshold, off while the kind is; both off until the rules were read. */
function RuleRow({ kind }: { kind: string }) {
  void notify.ver;
  const r = shown()[kind];
  return (
    <div class="notify-row" data-kind={kind}>
      <Switch label={t("notify." + kind + ".label")} help={"notify." + kind} checked={r.on} disabled={!notify.loaded} onChange={(on) => {
        rules()[kind].on = on;
        notify.ver++;
        saveRules(kind);
      }} />
      {"after_min" in r && <Value kind={kind} k="after_min" bounds={AFTER} step={1} label={t("notify.after")} unit={t("notify.minutes")} />}
      {"below_c" in r && <Value kind={kind} k="below_c" bounds={BELOW} step={0.5} label={t("notify.below")} unit="°C" />}
    </div>
  );
}

/**
 * Device is one of the user's devices: its name, whether it is this
 * browser, with its menu ⋯ at the right end of that line (Dots), when it
 * was added and last told, and the failures since. ⋯ holds Remove, which
 * asks nothing (turning notifications on brings a device back; AP
 * Dropdowns v1.3, D12-A) and turns ⋯ while it runs. The row goes once the
 * devices are read again, the focus going to the next device's ⋯, else to
 * the group's title (title).
 */
function Device({ s, title }: { s: PushSubscription; title: RefObject<HTMLElement | null> }) {
  const row = useRef<HTMLDivElement>(null);
  const removing = useBusy();
  useHandover(row, { fallback: () => [title.current] });
  const name = s.label || t("notify.noLabel");
  const facts = [t("notify.added", { when: s.created_at ? fmtWhen(s.created_at) : "" })];
  if (s.last_ok_at) facts.push(t("notify.lastOk", { when: fmtWhen(s.last_ok_at) }));
  if (s.failures) facts.push(t("notify.failures", { n: s.failures }));
  return (
    <div ref={row} class="notify-device">
      <span class="notify-device-name">
        <span>{name}</span>
        {s.endpoint === notify.endpoint && <> <Badge kind="ok" text={t("notify.thisBrowser")} /></>}
      </span>
      <Dots cls="notify-device-menu" label={t("notify.menuLabel", { name })} busy={removing.busy}>
        <MenuItem cls="remove-device" label={t("notify.remove")} busy={removing.busy} onClick={() => void removing.run(() => removeDevice(s))} />
      </Dots>
      <p class="muted small">{facts.join(" · ")}</p>
    </div>
  );
}

/** ThisDevice is "On this device": whether this browser is told, why it cannot be, its name to be given, and the button that turns it on or off. */
function ThisDevice() {
  void notify.ver;
  const why = unsupported();
  const on = !!thisBrowser();
  return (
    <>
      <GroupTitle title={t("notify.thisDevice")} />
      <p id="notify-device-state" class="small notify-state" role="status">{why || t(on ? "notify.isOn" : "notify.isOff")}</p>
      <div id="notify-label-row" class={hid(!!why || on).trim() || undefined}>
        <TextField label={t("notify.label")} id="notify-label" name="label" help="notify.label" maxLength={100}
          placeholder={t("notify.labelPlaceholder")} value={notify.label} set={(v) => { notify.label = v; }} />
      </div>
      <div class="actions">
        <span class="actions-right">
          <BusyButton id="notify-off" cls={hid(!on).trim()} label={t("notify.turnOff")} run={turnOff} />
          <BusyButton id="notify-on" cls={"primary" + hid(!!why || on)} label={t("notify.turnOn")} run={turnOn} />
        </span>
      </div>
    </>
  );
}

/** NotifyCard is the card's body: why there are none, or this device, the rules, the devices and the line. */
export function NotifyCard() {
  useLang();
  void me.value; // who is in decides whether there are any
  void notify.ver;
  const none = unavailable();
  const devices = useRef<HTMLHeadingElement>(null); // the title of Your devices, which takes the focus where a device goes
  return (
    <>
      <Notice id="notify-none" role="note" hidden={!none} text={none} />
      <div id="notify-body" class={"notify" + hid(!!none)}>
        {!none && <ThisDevice />}
        <GroupTitle title={t("notify.events")} />
        <div id="notify-rules">{!none && KINDS.filter(([kind]) => !NEEDS[kind] || can(NEEDS[kind])).map(([kind]) => <RuleRow key={kind} kind={kind} />)}</div>
        <GroupTitle title={t("notify.devices")} titleRef={devices} />
        <div id="notify-devices">
          {!none && !notify.subs.length && <p class="muted small">{t("notify.noDevices")}</p>}
          {!none && notify.subs.map((s) => <Device key={s.id} s={s} title={devices} />)}
        </div>
        <ResultLine id="notify-msg" cls="small cubes-msg" role="status" res={said.res} />
      </div>
    </>
  );
}
