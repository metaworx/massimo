// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/admin/Roles.tsx
 *
 * System settings → Roles and Capabilities for every role as parts: a
 * panel per role, built once per role and updated in place, with its
 * settings form, its display name and a switch per capability, kept by
 * the role's key (shared/forms.ts) so that what is changed outlives an
 * action in another panel, a reload of the roles and the panel's closing,
 * with Reset, Save by its state and the disk in the section's pill; its
 * Disable or Enable and its Remove, which asks first (and Disable, where
 * the role has users), in the menu ⋯ of the panel's head (AP Dropdowns
 * v1.3, Block 10, D25-A); the form
 * that adds a role, both with the switch Guest role, whose turning on asks
 * first where the role has users (AP Apartments v1.6, Block 13); and the
 * switch per capability that disables it for
 * every role but the owner, saved at once and off while its request
 * runs. The owner has every capability and cannot be changed. A role that
 * holds a capability that needs a second factor has the factor's sign in
 * its head, and every such capability has it after its label
 * (AP SecondFactor v1.14, Block 19). Capabilities for every role has a
 * column "needs 2FA" that marks a capability so, saved at once, and a
 * change that makes users need a factor is confirmed with who they are
 * (Block 20, shared/affected.tsx).
 */

import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Capability, Role } from "../api";
import { capLabel, includedHint } from "../model/cap";
import { Adder, showAdder } from "../shared/adder";
import { Badge, FactorBadge, ResultLine } from "../shared/badge";
import { type Choice, Choices } from "../shared/choices";
import { Dots, keepFold } from "../shared/dots";
import { FormFooter, Meanwhile, Switch, TextField, useDraft } from "../shared/field";
import { Fold, Foldable, FoldHead } from "../shared/fold";
import { focusForm, useForm } from "../shared/forms";
import { MenuItem } from "../shared/menu";
import { NameField, useLabels } from "../shared/names";
import { type Asked, Question, busyProps, useAsk, useAskWhat, useBusy, useSetAtOnce } from "../shared/question";
import { createRole, disableRole, loadRoles, removeRole, rolePath, rolesMsg, saveRole, setCapability, setCapabilityFactor } from "./sendRoles";
import { useAffected } from "../shared/affected";
import { ColumnHead, ColumnRow } from "../shared/column";
import { can, me } from "../shared/me";
import { adding, roleFormKey, roleUI, roles, said } from "./store";
import { cardBadges, cardMenu, cardMenuButton, showCard } from "../shared/card";
import { isShown, showView } from "../shared/pages";
import { useLook } from "../shared/look";

/**
 * openRole shows a role's settings and puts the focus into them, from any
 * page, the unsaved dialog's way in among them: System settings shown, the
 * role's panel open and its fold Capabilities, where an unsaved change of
 * the set would be out of sight (AP Dropdowns v1.3, Block 9, D32-A).
 */
function openRole(key: string): void {
  if (!isShown("system")) showView("system");
  showCard("sys-roles"); // a folded card unfolded, its form in sight
  const ui = roleUI.of(key);
  ui.open = true;
  ui.capsOpen = true;
  focusForm(roleFormKey(key));
}

/**
 * capChoices are the capabilities as a choice of switches, each named by
 * its key in its tooltip, one disabled for every role marked, one that a
 * capability of chosen includes held on with why (restart with update or
 * reboot, discover with cubes) and never added to chosen; lock keeps every
 * one as it is (the owner's set). A guest role (guest) cannot hold a
 * capability outside the server's guest set (D59-A, D60-B): its switch
 * shows off and cannot be changed, with why in its tooltip. mail is the
 * owner's alone and no switch for any other role (AP Mail, D13-A).
 */
function capChoices(chosen: string[], lock = false, guest = false): Choice[] {
  return roles.caps.filter((c) => lock || c.key !== "mail").map((c) => [c.key, capLabel(c.key), guest && !roles.guestCaps.includes(c.key), {
    title: guest && !roles.guestCaps.includes(c.key) ? c.key + ": " + t("roles.guestCannot") : c.key,
    lock,
    held: lock ? undefined : includedHint(c.key, chosen),
    badge: c.disabled || c.second_factor ? (
      <>
        {c.second_factor && <FactorBadge title={t("roles.needs2fa")} />}
        {c.disabled && <Badge kind="warn" text={t("roles.capOff")} />}
      </>
    ) : undefined,
  }]);
}

/**
 * capCount is how many switches of the grid show on for chosen: the
 * capabilities chosen and those a chosen one includes (restart with update
 * or reboot, discover with cubes; capChoices' held), so that the fold's
 * summary counts what the grid shows, following the draft (AP Dropdowns
 * v1.3, Block 9).
 */
function capCount(chosen: string[], guest = false): number {
  return roles.caps.filter((c) => !(guest && !roles.guestCaps.includes(c.key)) && (chosen.includes(c.key) || includedHint(c.key, chosen))).length;
}

/**
 * GuestRoleLacks says that a role holding guests cannot invite or manage
 * users of the built-in guest role while it lacks a capability that role
 * holds (the server's rank rule, role_beyond_yours; D29-D), naming those,
 * from the roles list's stored set of the guest role; nothing without
 * guests, or where the built-in guest is no guest role.
 */
function GuestRoleLacks({ chosen }: { chosen: string[] }) {
  const g = (roles.list || []).find((r) => r.key === "guest" && r.builtin && r.guest);
  if (!g || !chosen.includes("guests")) return null;
  const lacks = roles.caps.map((c) => c.key).filter((c) => (g.capabilities || []).includes(c) && !chosen.includes(c));
  if (!lacks.length) return null;
  return <p class="muted small role-guest-lacks">{t("roles.guestRoleLacks", { role: roleLabel(g.key, g.name), capabilities: lacks.map(capLabel).join("; ") })}</p>;
}

const trim = (v: string) => v.trim();
const asSet = (l: string[]) => [...l].sort().join(",");

/**
 * What sent the change that asks about those it affects (useAffected): the
 * form's Save, or Disable or Enable in the panel's menu ⋯, which the
 * question floats from.
 */
type Sender = "save" | "menu";

/** Which question the panel's ⋯ asks: Remove's, or Disable's where the role has users. */
type Which = "remove" | "disable";

/**
 * RoleForm is a role's settings: its display name, its set and its guest
 * flag (Guest role; none for the owner and the integration, which carry
 * none), Reset and Save. A guest role shows the capabilities a guest may
 * not hold off, and its Save leaves them out of the set. A Save that turns
 * the flag on for a role with users asks first, naming how many (turnOn,
 * whose button is Save); turning it off the server asks the password for.
 * The owner's, every capability on and nothing to change, says so.
 * Its Save sends through affected (the panel's, with the question that
 * asks about those it affects), sent naming Save as what sent it, and its
 * button is the one that question floats from (submitRef); Save and Reset
 * are off while the panel's Remove or Disable is sent (held). The set is
 * the fold Capabilities, closed, its summary saying how many switches show
 * on (capCount); it opens by itself where the set holds an unsaved
 * change, or a change the stored set made meanwhile, and where the unsaved
 * dialog opens the role (openRole), so that no change of the set is out of
 * sight; a Reset does not close it (AP Dropdowns v1.3, Block 9, D32-A).
 */
function RoleForm({ r, affected, sent, turnOn, held }: {
  r: Role;
  affected: ReturnType<typeof useAffected>;
  sent: { current: Sender };
  turnOn: ReturnType<typeof useAsk<HTMLButtonElement>>;
  held: boolean;
}) {
  useLook();
  const owner = r.key === "owner";
  const ui = roleUI.of(r.key);
  const form = useForm({ key: roleFormKey(r.key), name: { key: "roles.formName", args: { name: roleLabel(r.key, r.name) } }, open: () => openRole(r.key) });
  const name = useDraft(r.stored_name || "", trim, form.place("name"));
  const set = useDraft(r.capabilities || [], asSet, form.place("capabilities"));
  const flag = useDraft<boolean>(r.guest, undefined, form.place("guest"));
  // the owner and the integration carry no flag, and the store refuses them one
  const flagged = !owner && r.key !== "integration";
  const guest = flagged ? flag.value : r.guest;
  const body: Record<string, unknown> = {};
  if (!owner && name.changed) body.name = name.value.trim();
  if (flagged && flag.changed) body.guest = flag.value;
  // a guest role never sends what it cannot hold (a store from before the rule may still hold it in its rows), or its save would be refused for good; a flag turned on takes them out too
  const kept = guest ? set.value.filter((c) => roles.guestCaps.includes(c)) : set.value;
  if (!owner && (set.changed || (body.guest === true && kept.length !== set.value.length))) body.capabilities = kept;
  // the owner's name is no field to change, and so has no translations
  const labels = useLabels(form, owner ? null : { path: rolePath(r.key), cap: "roles", reload: loadRoles });
  const sends = Object.keys(body).length > 0;
  const changed = sends || labels.changed;
  form.track(changed, [name, set, flag, labels.taker]);
  // the set coming to hold a change, or to differ from what the server now stores, opens its fold, in the drawing's own turn: the changed switches and the notice are never drawn out of sight
  const edited = !owner && (set.changed || flag.changed);
  const behind = !owner && (set.meanwhile || flag.meanwhile);
  useLayoutEffect(() => {
    if (edited || behind) ui.capsOpen = true;
  }, [edited, behind, ui]);
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (owner) return;
    if (!changed) {
      rolesMsg(t("users.unchanged"), true);
      return;
    }
    if (labels.invalid) return;
    // turning the flag on takes the house from the role's users at once: asked first
    if (body.guest === true && r.users) turnOn.ask();
    else send();
  };
  const send = () => {
    sent.current = "save";
    // the role's own fields first, then the changed translations of its name
    form.save(async () => {
      if (sends && !(await saveRole(r, body, affected.send))) return false;
      const res = await labels.save();
      if (res?.text) rolesMsg(res.text, res.ok);
      return res ? res.ok : true;
    });
  };
  return (
    <form {...form.props} class="role-form" onSubmit={submit}>
      <NameField labels={labels} label={t("roles.name")} id={"role-" + r.key + "-name"} name="name" maxLength={64} placeholder={t("roles.nameHint")} disabled={owner} draft={name} />
      {owner && <p class="muted small role-owner-note">{t("roles.ownerNote")}</p>}
      <Foldable cls="role-caps-fold" open={ui.capsOpen} onToggle={(o) => { ui.capsOpen = o; }}
        summary={tn("roles.capsSummary", owner ? roles.caps.length : capCount(set.value, guest))}>
        <div class="role-caps">
          {flagged && <Switch cls="role-guest" label={t("roles.guest")} draft={flag} />}
          <Choices cls="cap-grid" label={t("roles.capabilities")} options={capChoices(set.value, owner, guest)} chosen={owner ? roles.caps.map((c) => c.key) : set.value}
            set={set.set} />
          <Meanwhile draft={set} show={(l) => l.map(capLabel).join(", ")} />
          {guest && <p class="muted small role-guest-note">{t("roles.guestNote")}</p>}
          {!owner && r.key !== "guest" && <GuestRoleLacks chosen={kept} />}
        </div>
      </Foldable>
      <FormFooter submit={owner ? undefined : t("action.save")} submitRef={turnOn.ref} look={form.look} reset={owner ? undefined : form.reset} off={!changed || labels.invalid} held={held} />
      {turnOn.asking && (
        <Question ask={turnOn} kind="warning" text={tn("roles.guestAsk", r.users || 0, { role: roleLabel(r.key, r.name) })} yes={t("roles.makeGuest")} onYes={async () => {
          turnOn.done();
          send();
        }} />
      )}
    </form>
  );
}

/**
 * RoleMenu is a role's ⋯ in its head (AP Dropdowns v1.3, Block 10, D25-A, the
 * pattern of a server backup's): Disable or Enable, with roles.disable, and
 * Remove, for a role that is not built in and has no user; the owner's has
 * neither, so it has no ⋯, and a role that holds neither item has none. Each
 * item opens the panel first, since the question's text sits in its body, and
 * goes through the panel's question (ask): Remove asks; Disable asks, as a
 * warning, where the role has users, who are refused until it is enabled
 * again, and Enable never; the SecondFactor question of those it makes need a
 * factor (affected) floats from ⋯ too. ⋯ turns while a request sent from it
 * runs.
 */
function RoleMenu({ r, ask, asks, busy, turn }: {
  r: Role;
  ask: Asked;
  asks: (which: Which) => void;
  busy: boolean;
  turn: (disabled: boolean) => void;
}) {
  useLook();
  const ui = roleUI.of(r.key);
  const owner = r.key === "owner";
  const users = r.users || 0;
  const off = busy || ask.sending.busy;
  return (
    <Dots cls="role-menu" summaryCls="role-menu-sum" summaryRef={ask.ref} busy={off} onClick={keepFold} label={t("roles.menuLabel", { name: roleLabel(r.key, r.name) })}>
      {!owner && can("roles.disable") && (
        <MenuItem cls="disable-role" label={t(r.disabled ? "roles.enable" : "roles.disable")} disabled={off} onClick={() => {
          ui.open = true;
          if (r.disabled || !users) turn(!r.disabled);
          else asks("disable");
        }} />
      )}
      {!owner && !r.builtin && !users && (
        <MenuItem cls="remove-role" label={t("roles.remove")} disabled={off} onClick={() => {
          ui.open = true;
          asks("remove");
        }} />
      )}
    </Dots>
  );
}

/**
 * RolePanel is a role's panel: its head with its name, its key, its badges,
 * built in, disabled and how many users have it, and its menu ⋯ (Disable or
 * Enable, Remove); its form, and what the menu asks, which the panel keeps
 * (AP Dropdowns v1.3, Block 10): the question before Remove, and before Disable
 * where the role has users, and SecondFactor's, who would need a factor,
 * with the form's Save, Enable and its 409 dialog as they were. A role that
 * Yes removes leaves the focus on the next panel's ⋯, else the one before's,
 * else on the card's ⋯, which holds Add a role, or on the card's title (Fold,
 * leaveTo). A question's Yes acts on what it asked: Disable's
 * disables the role, whatever the role has become meanwhile, and what the menu
 * chooses while a question is shown replaces it.
 */
function RolePanel({ r }: { r: Role }) {
  useLook();
  const ui = roleUI.of(r.key);
  // both questions float from ⋯, one at a time, and what is chosen while one is shown replaces it
  const { ask, what, asks } = useAskWhat<Which>("remove");
  const sending = useBusy();
  // the question before the guest flag is turned on floats from the form's Save, as SecondFactor's does from it
  const turnOn = useAsk<HTMLButtonElement>();
  const save = turnOn.ref;
  // what sent the change that asks about those it affects: Save, or Enable in ⋯, which its question floats from
  const sent = useRef<Sender>("save");
  const affected = useAffected(() => (sent.current === "save" ? save.current : ask.ref.current));
  const turn = (disabled: boolean) => {
    sent.current = "menu";
    void sending.run(() => disableRole(r, affected.send, disabled));
  };
  const badges = [];
  if (r.builtin) badges.push(<Badge key="builtin" kind="mode" text={t("roles.builtin")} />);
  if (r.disabled) badges.push(<Badge key="disabled" kind="bad" text={t("roles.disabled")} />);
  if (r.second_factor) badges.push(<FactorBadge key="second" title={t("roles.needs2fa")} />);
  badges.push(<Badge key="users" kind="mode" text={tn("roles.users", r.users || 0)} />);
  return (
    <Fold cls="panel role-panel" open={ui.open} onToggle={(o) => { ui.open = o; }} data={{ key: r.key }} leaveTo={() => [cardMenuButton("sys-roles"), document.querySelector<HTMLElement>("#sys-roles-h .section-fold")]}
      summary={<FoldHead name={roleLabel(r.key, r.name)} mono={r.key} badges={badges} menu={<RoleMenu r={r} ask={ask} asks={asks} busy={sending.busy} turn={turn} />} />}>
      <RoleForm r={r} affected={affected} sent={sent} turnOn={turnOn} held={ask.sending.busy || sending.busy} />
      {affected.question}
      {ask.asking && what === "remove" && (
        <Question ask={ask} kind="warning" text={t("roles.removeConfirm", { role: r.key })} yes={t("roles.remove")} onYes={async () => {
          await removeRole(r);
          ask.done(); // taken or refused: a reload that failed leaves the row
        }} />
      )}
      {ask.asking && what === "disable" && (
        <Question ask={ask} kind="warning" text={t("roles.disableConfirm", { role: r.key })} yes={t("roles.disable")} onYes={async () => {
          sent.current = "menu";
          // what the question asked: the role disabled, whatever it has become meanwhile, not turned the other way
          await disableRole(r, affected.send, true);
          ask.done(); // answered, the role stays listed, and a refusal says so under the roles, as Remove's does
        }} />
      )}
    </Fold>
  );
}

/** NewRole is the form that creates a role: its key, its display name and its set, read alone at first; what is typed is the form's own. */
function NewRole() {
  useLook();
  const [key, setKey] = useState("");
  const [name, setName] = useState("");
  const [set, setSet] = useState(["read"]);
  const [guest, setGuest] = useState(false);
  const create = useBusy();
  const submit = (ev: Event) => {
    ev.preventDefault();
    const body: { key: string; capabilities: string[]; name?: string; guest?: boolean } = { key: key.trim().toLowerCase(), capabilities: guest ? set.filter((c) => roles.guestCaps.includes(c)) : set };
    if (guest) body.guest = true;
    if (name.trim()) body.name = name.trim();
    create.run(() => createRole(body)).then((ok) => {
      if (ok) adding.role = false;
    });
  };
  return (
    <form class="panel role-new" onSubmit={submit}>
      <TextField label={t("roles.key")} id="role-new-key" name="key" inputCls="mono" maxLength={32} required placeholder={t("roles.keyHint")} value={key} set={setKey} />
      <TextField label={t("roles.name")} id="role-new-name" name="name" maxLength={64} value={name} set={setName} />
      <span class="muted small">{t("roles.capabilities")}</span>
      <div class="role-caps">
        <Switch cls="role-guest" label={t("roles.guest")} checked={guest} onChange={setGuest} />
        <Choices cls="cap-grid" label={t("roles.capabilities")} options={capChoices(set, false, guest)} chosen={set} set={setSet} />
        {guest && <p class="muted small role-guest-note">{t("roles.guestNote")}</p>}
        <GuestRoleLacks chosen={guest ? set.filter((c) => roles.guestCaps.includes(c)) : set} />
      </div>
      <div class="actions">
        <span class="actions-right">
          <button type="button" class="form-cancel" onClick={() => { adding.role = false; }}>{t("action.cancel")}</button>
          <button type="submit" {...busyProps("primary", create.busy)}>{t("roles.create")}</button>
        </span>
      </div>
    </form>
  );
}

/** RolesCard is System settings → Roles' body: a panel per role, the form that adds one, the message line; the card's menu ⋯ holds Add a role (AP Dropdowns v1.4, Block 18). */
export function RolesCard() {
  useLook();
  const list = roles.list || [];
  const count = roles.loaded ? tn("roles.badge.count", list.length) : "";
  const add = t("roles.add");
  // the card's head counts them, in the page's language, once they are read; nothing once forgotten
  useLayoutEffect(() => {
    cardBadges("sys-roles", count ? [{ text: count, kind: "mode" }] : []);
  }, [count]);
  // its menu ⋯ holds Add a role, in the page's language
  useLayoutEffect(() => {
    cardMenu("sys-roles", [{ id: "role-add", label: add, run: () => showAdder("sys-roles", "role-new", adding.role, (v) => { adding.role = v; }) }]);
  }, [add]);
  return (
    <>
      <div id="roles-list">{list.map((r) => <RolePanel key={r.key} r={r} />)}</div>
      <Adder card="sys-roles" formId="role-new" shown={adding.role} set={(v) => { adding.role = v; }}>
        <NewRole />
      </Adder>
      <ResultLine id="roles-msg" cls="small cubes-msg" role="status" res={said.roles} />
    </>
  );
}

/**
 * CapRow is one capability for every role: its switch, and in the column
 * the switch that says it needs a second factor, each saved at once
 * (useSetAtOnce) and on its own: the user's position shows while its
 * request runs, a second change of it meanwhile sends nothing, another
 * switch goes on as it is, and refused or called off it shows what is
 * stored again. limited, a session that has given no second factor,
 * changes no mark either way (D107-A).
 */
function CapRow({ c, last, limited }: { c: Capability; last: boolean; limited: boolean }) {
  const on = useSetAtOnce(!c.disabled);
  const needs = useSetAtOnce(c.second_factor);
  const row = useRef<HTMLDivElement>(null);
  const sent = useRef(".cap-on input");
  const affected = useAffected(() => row.current?.querySelector<HTMLElement>(sent.current));
  const label = capLabel(c.key);
  return (
    <div ref={row} class="cap-row" data-key={c.key}>
      <ColumnRow last={last} cell={(
        <Switch row={false} cls="cap-needs" label="" aria={t("roles.needsOf", { cap: label })} title={limited ? t("err.2fa_full_session") : t("roles.needsColumnTitle")}
          disabled={limited} checked={needs.value} onChange={(v) => needs.set(v, (now) => {
            sent.current = ".cap-needs input";
            return setCapabilityFactor(c.key, now, affected.send);
          })} />
      )}>
        <Switch row={false} cls="cap-on" label={label} title={c.key} checked={on.value} badge={c.second_factor ? <FactorBadge title={t("roles.needs2fa")} /> : undefined}
          onChange={(v) => on.set(v, (now) => {
            sent.current = ".cap-on input";
            return setCapability(c.key, now, affected.send);
          })} />
      </ColumnRow>
      {affected.question}
    </div>
  );
}

/**
 * CapsCard is Capabilities for every role: a row per capability (CapRow),
 * its switch on while it is enabled for every role, under the heading of
 * the column "needs 2FA".
 */
export function CapsCard() {
  useLook();
  // mail is the owner's alone: disabling it for every role would change nothing
  const caps = roles.caps.filter((c) => c.key !== "mail");
  const off = caps.filter((c) => c.disabled).length;
  const badge = !roles.loaded ? "" : off ? tn("roles.badge.off", off) : t("roles.badge.allOn");
  const limited = !!me.value?.withheld?.length;
  // the card's head says how many are off, in the page's language, once they are read; nothing once forgotten
  useLayoutEffect(() => {
    cardBadges("sys-caps", badge ? [{ text: badge, kind: off ? "warn" : "ok" }] : []);
  }, [badge, off]);
  return (
    <div id="caps-list" role="group" aria-label={t("roles.capsTitle")}>
      {caps.length > 0 && <ColumnHead label={t("roles.needsColumn")} title={t("roles.needsColumnTitle")} />}
      {caps.map((c, i) => <CapRow key={c.key} c={c} last={i === caps.length - 1} limited={limited} />)}
    </div>
  );
}
