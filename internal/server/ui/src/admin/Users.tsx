// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/admin/Users.tsx
 *
 * System settings → Users as a part: the password sign-in's switch with
 * the users it would lock out, the days an API key may stay unused (AP
 * KeyLife, Block 3), a panel per user, built once per user and
 * updated in place, and the form that adds one. A user's panel holds its
 * settings form, kept by its login name (shared/forms.ts) so that what is
 * typed outlives an action in another panel, a reload of the list and
 * the panel's closing, with Reset, Save by its state and the disk in the
 * section's pill where it is unsaved; its sessions and keys; its
 * identities at the providers; badges for what a user has of a second
 * factor (AP SecondFactor v1.14, Block 19); and in the menu ⋯ of its head
 * (AP Dropdowns v1.3, Block 13) what can be done with the user as a whole:
 * Remove (for a guest, Revoke), Reset 2FA…, Prepare 2FA…, Reset password…,
 * for a guest New one-time code… (shown with its links by the invitation
 * card, Invite.tsx) and, for an integration's user, Remove the password, each where the signed-in user
 * may, and each but the code that asks nothing asking first. Reset
 * password… opens the choice of a password, typed twice, a one-time code in
 * its place or, for a holder of users, Key only, which removes the password
 * and takes the user's second factor and a pending one-time code with it,
 * asking first (v1.7, D63-B), in a box under ⋯ (AP Dropdowns v1.4, Block 17;
 * v1.6, D56-D); the settings form has no password. A new password and a key just made are a part's own state
 * alone, never in the forms' store.
 */

import type { Ref, RefObject } from "preact";
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "preact/hooks";
import type { Token, User } from "../api";
import { Adder, showAdder } from "../shared/adder";
import { Badge, FactorBadge, ResultLine } from "../shared/badge";
import { hid } from "../shared/cls";
import { DateTime, Field, FormFooter, NumberField, numberNorm, Select, Switch, TextField, useDraft } from "../shared/field";
import { Dots, keepFold } from "../shared/dots";
import { Float } from "../shared/float";
import { Fold, FoldHead } from "../shared/fold";
import { focusForm, isSaving, useForm } from "../shared/forms";
import { MenuItem } from "../shared/menu";
import { type Asked, Question, busyProps, useAsk, useAskWhat, useBusy, useSetAtOnce, useSetOnceRead } from "../shared/question";
import { fmtShortTime, isoOf, localOf } from "../shared/time";
import { Email } from "../shared/email";
import { type Changes, Identities } from "../shared/identities";
import { Tokens } from "../shared/tokens";
import { useAffected } from "../shared/affected";
import { loadTokens } from "../shared/account";
import { UserNameField, useNameCheck } from "../shared/username";
import { useListWait } from "../shared/password";
import { CreatePassword, useCreatePassword } from "../shared/createpassword";
import { can, firstOwnerOf, isMe, mailWaitsOf, me, ownerOf, own as ownToken } from "../shared/me";
import { askOwner, keptOpen } from "../shared/owner";
import { adding, enabled, emailFormKey, identityFormKey, identityUI, keptOff, keyIdleDays, passwordFormKey, passwordLogin, passwordReveal, reads, resetSettle, said, userFormKey, userNames, userUI, users } from "./store";
import { createUser, type GuestCode, keepOpenOff, mayInvite, newGuestCode, makeCode, mayManage, mayPassword, removeUser, resendEmail, resetSecondFactor, roleOptions, run, saveEmail, saveUser, setKeyIdleDays, setPasswordLogin, setPasswordReveal, setResetSettle, setUserNames, usersAdmin, usersMsg } from "./sendUsers";
import { cardBadges, cardMenu, cardMenuButton, showCard } from "../shared/card";
import { isShown, showView } from "../shared/pages";
import { useLook } from "../shared/look";
import { InviteCard, InviteForm, type Invited } from "./Invite";

/** userName is how a user is shown: its chain (AP StoreRaise v1.2), its display name, else its login name. */
function userName(u: User): string {
  return u.display || u.display_name || u.name;
}

/**
 * openUser shows a user's settings and puts the focus into them, from any
 * page: System settings shown, the user's panel open.
 */
function openUser(name: string): void {
  showUser(name);
  focusForm(userFormKey(name));
}

/** showUser brings a user's panel into sight from any page: System settings shown, the card unfolded, the panel open. */
function showUser(name: string): void {
  if (!isShown("system")) showView("system");
  showCard("sys-users"); // a folded card unfolded, its form in sight
  userUI.of(name).open = true;
}

/**
 * changesOf are the change forms of a user's identities as this list
 * keeps them (store.ts identityUI, by identityFormKey), each brought into
 * sight by its user's panel opened (showUser).
 */
function changesOf(name: string): Changes {
  return {
    key: (id) => identityFormKey(name, id),
    under: userFormKey(name) + ":identity",
    ui: (key) => identityUI.of(key),
    forget: (key) => identityUI.forget(key),
    show: () => showUser(name),
  };
}

/**
 * factorBadges are what a user has of a second factor: 2FA with a factor,
 * OTP with a one-time code that is still good, and the factor's sign in
 * red where it has neither and needs one, or its sign-in asks for a code.
 * An integration's user, and one with keys alone, has none of them.
 */
function factorBadges(u: User) {
  if (u.integration) return [];
  const out = [];
  const until = Date.parse(u.setup_code_expires_at || "");
  const code = until > Date.now();
  if (u.second_factor) out.push(<Badge key="second" kind="ok" text="2FA" title={t("users.has2fa")} />);
  // a guest's badge says the code's end too, for whoever invited it (AP Apartments v1.6, Block 15)
  if (code) out.push(<Badge key="code" kind="warn" text={u.guest_role ? t("users.codeUntil", { time: fmtShortTime(until) }) : "OTP"} title={t("users.hasCode", { time: fmtShortTime(until) })} />);
  if (!u.second_factor && !code && ((u.second_factor_required && (u.has_password || u.has_provider)) || u.setup_code_at_sign_in)) {
    out.push(<FactorBadge key="second-missing" kind="bad" title={t("users.needs2fa")} />);
  }
  return out;
}

/**
 * badges are a user's badges in its panel's head: you first, the role, the
 * state, keys only, what it has of a second factor, and an integration's.
 */
function badges(u: User) {
  const out = [];
  if (isMe(u.name)) out.push(<Badge key="you" kind="ok" text={t("users.you")} />);
  out.push(<Badge key="role" kind="mode" text={roleLabel(u.role)} />);
  // a name the setting auth.user_names would refuse today: by its form, the server's word
  if (u.name_refused) out.push(<Badge key="name" kind="warn" text={t("users.nameNoAddress")} />);
  if (u.disabled) out.push(<Badge key="state" kind="bad" text={t("users.state.disabled")} />);
  else if (u.expires_at && Date.parse(u.expires_at) <= Date.now()) out.push(<Badge key="state" kind="bad" text={t("users.state.expired")} />);
  else if (u.expires_at) out.push(<Badge key="state" kind="warn" text={t("users.state.until", { date: fmtShortTime(Date.parse(u.expires_at)) })} />);
  // not one who signs in with a one-time code in place of a password
  if (!u.has_password && !u.has_provider && !(Date.parse(u.setup_code_expires_at || "") > Date.now())) out.push(<Badge key="keys" kind="mode" text={t("users.keysOnly")} />);
  out.push(...factorBadges(u));
  // an integration's user, and the integrations' users that act as this one
  const ig = u.integration;
  if (ig) out.push(<Badge key="ig" kind="mode" text={t(ig.id ? "users.integrationUser" : "users.integrationOwn")} />);
  if (ig?.linked_to) out.push(<Badge key="linked" kind="ok" text={t("users.linkedTo", { name: ig.linked_to })} />);
  if (u.links?.length) out.push(<Badge key="links" kind="mode" text={tn("users.links", u.links.length)} />);
  return out;
}

const trim = (v: string) => v.trim();

/**
 * ResetKeys is what a reset's question says of the user's API keys: they go
 * on working, each named, with the switch that removes them too, off at
 * first (AP SecondFactor v1.14, D99-A). Nothing where there is none, or
 * they cannot be read.
 */
function ResetKeys({ name, remove, set }: { name: string; remove: boolean; set: (v: boolean) => void }) {
  const [keys, setKeys] = useState<Token[]>([]);
  useEffect(() => {
    let left = false;
    loadTokens(name).then(
      (list) => {
        if (!left) setKeys(list.filter((k) => k.kind === "api" && !k.from_settings));
      },
      () => {},
    );
    return () => {
      left = true;
    };
  }, [name]);
  if (!keys.length) return null;
  return (
    <div class="reset-keys">
      <p>{t("users.resetKeys")}</p>
      <ul>{keys.map((k) => <li key={k.id}>{k.label || "#" + k.id}</li>)}</ul>
      <Switch row={false} cls="reset-keys-too" label={t("users.resetKeysToo")} checked={remove} onChange={set} />
    </div>
  );
}

/**
 * UserForm is a user's settings: its display name, and for its manager its
 * role, of those the server says it may give (an integration's user those
 * within its integration's maximum, AP AccessEnds, D3; a stored role or
 * one chosen beyond it kept, with a line under it, D4), whether it is
 * disabled and a guest's end; Reset and Save. It has no password (AP
 * Dropdowns v1.4, Block 17, D41-D): a user's is reset in the menu ⋯ of its
 * head, one's own is changed in My profile. What can be done with the user as
 * a whole is the menu ⋯ of its panel's head (UserMenu), whose questions the
 * panel keeps, as its Save's question, that of those it affects (affected,
 * floating from Save, which submitRef holds, or from ⋯: sent says which); the
 * form's buttons are off (held) while what was asked is sent. The fields that show what is stored keep their
 * drafts by the user's name; Save sends those that differ from the user as
 * the list last gave it. An integration's user gets a line in place of
 * anything to sign in with: it acts through its integration alone (AP
 * LooseEnds, D1); a password it holds from before, whoever may set its
 * password removes with Remove the password, which a holder of
 * integrations, who manages it, may not (AP AccessEnds, D46-A).
 */
function UserForm({ u, off, affected, sent, submitRef, held }: {
  u: User;
  off: boolean;
  affected: ReturnType<typeof useAffected>;
  sent: { current: Sender };
  submitRef: Ref<HTMLButtonElement>;
  held: boolean;
}) {
  useLook();
  const manage = mayManage(u);
  const self = isMe(u.name);
  const form = useForm({ key: userFormKey(u.name), name: { key: "users.formName", args: { name: userName(u) } }, open: () => openUser(u.name) });
  const display = useDraft(u.display_name || "", trim, form.place("display_name"));
  const role = useDraft(u.role, undefined, form.place("role"));
  const disabled = useDraft(!!u.disabled, undefined, form.place("disabled"));
  const expires = useDraft(localOf(u.expires_at), undefined, form.place("expires"));
  const body: Record<string, unknown> = {};
  if ((manage || self) && display.changed) body.display_name = display.value.trim();
  if (manage) {
    if (role.changed) body.role = role.value;
    if (disabled.changed) body.disabled = disabled.value;
    if (expires.changed) body.expires_at = isoOf(expires.value);
  }
  const changed = Object.keys(body).length > 0;
  form.track(changed, [display, role, disabled, expires]);
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (form.look === "saving") return; // a second submit while the save runs
    if (!changed) {
      usersMsg(t("users.unchanged"), true);
      return;
    }
    said.users = null; // the line, of an earlier attempt, cleared, so that it does not contradict what comes now
    sent.current = "save";
    form.save(() => saveUser(u, { ...body }, "", null, affected.send));
  };
  const id = (field: string) => "user-" + u.name + "-" + field;
  const admin = "admin-only" + hid(!manage);
  const ofIntegration = !!u.integration;
  // a role beyond the maximum of the user's integration, offered all the same (AP AccessEnds, D4): the stored one as the server says (may.beyond), since
  // may.roles leaves out a role within it the caller does not outrank too (D47-A); one chosen and not saved where the list read again offers it no more
  const beyond = ofIntegration && !!u.may && (role.value === u.role ? !!u.may.beyond : !(u.may.roles || []).includes(role.value));
  return (
    <form {...form.props} class={"user-form" + hid(off)} onSubmit={submit}>
      <TextField label={t("users.displayName")} id={id("display_name")} name="display_name" maxLength={64} draft={display} cls={hid(!manage && !self).trim() || undefined} />
      <Select label={t("users.role")} id={id("role")} name="role" wide cls={admin} options={roleOptions(u.role, u, role.value)} draft={role} show={(k) => roleLabel(k)}
        hint={beyond ? t("users.roleAboveMax") : undefined} hintId={id("role-hint")} />
      {manage && role.value === "owner" && u.role !== "owner" && mailWaitsOf() && <p class="small mail-waits">{t("users.mailWaits")}</p>}
      <Switch name="disabled" label={t("users.disabled")} rowCls={admin} draft={disabled} />
      <Field label={t("users.expires")} id={id("expires")} wide cls={admin} hint={t("users.expiresHint")} draft={expires}
        show={(v) => (v ? fmtShortTime(Date.parse(v)) : t("users.noEnd"))}>
        <DateTime id={id("expires")} cls="field-control" step={60} value={expires.value} set={expires.set} />
      </Field>
      {ofIntegration && <p class="muted small user-no-sign-in">{t("users.integrationNoSignIn")}</p>}
      <FormFooter submit={t("action.save")} submitRef={submitRef} look={form.look} reset={form.reset} off={!changed} held={held} />
    </form>
  );
}

/**
 * Which question a user's menu ⋯ asks, and what sent the change that asks
 * about those it affects (useAffected): the form's Save, or what ⋯ sent
 * (Remove the password, a password reset in its box), which the question
 * floats from.
 */
type Which = "remove" | "reset" | "code" | "newcode" | "unset";
type Sender = "save" | "menu";

/**
 * actionsOf are the items of a user's menu ⋯ the signed-in user may use on
 * it, each by the condition its button had in the form (AP Dropdowns v1.3,
 * Block 13): Remove, unless the user is an integration's own or its system
 * user, which the integration's own removal keeps, or is not to be managed;
 * Reset 2FA…, for a user with a factor, whom a session that may set the
 * user's password may reset (AP SecondFactor v1.20, Block 31), never one's
 * own; Prepare 2FA…, the one-time code that sets a factor
 * up, for another user, who has a password, a good code, a sign-in that asks
 * for one or the need of a factor, and no factor yet; Reset password… (AP
 * Dropdowns v1.4, Block 17), for another user whose password the signed-in
 * user may set, from a session, never one's own (My profile has that) nor an
 * integration's; keyOnly, whether its box offers Key only (D56-D): the user
 * has a password, the signed-in user holds users and manages the user (the
 * rank rule, which the server checks too); Remove the password, for an
 * integration's user that holds one. A code is for another user and a
 * signed-in person's to make, no key's. New one-time code… (AP Apartments
 * v1.6, D39-A) is a guest's, whoever may set its password: it takes the
 * password's place, so a guest with neither a password nor an account at a
 * provider has it instead of Prepare 2FA…, whose code would be the same. A guest's Remove is named Revoke while its
 * invitation was never used: no sign-in yet, and a good one-time code.
 */
function actionsOf(u: User) {
  const manage = mayManage(u);
  const self = isMe(u.name);
  const ofIntegration = !!u.integration;
  const session = ownToken.value?.kind === "session";
  const others = !self && !ofIntegration && session;
  const goodCode = Date.parse(u.setup_code_expires_at || "") > Date.now();
  const own = ofIntegration && (!u.integration?.id || u.integration.id === "system");
  // an invitation never used: a guest that has not signed in and holds a one-time code
  const revoke = u.guest_role && !ofIntegration && !u.last_login_at && goodCode;
  const newCode = others && u.guest_role && mayPassword(u);
  return {
    goodCode,
    newCode,
    revoke,
    remove: manage && !own,
    reset: !!u.second_factor && mayPassword(u) && !self && session,
    code: others && mayPassword(u) && !u.second_factor && !(newCode && !u.has_password && !u.has_provider) && (!!u.has_password || goodCode || !!u.setup_code_at_sign_in || !!u.second_factor_required),
    password: others && mayPassword(u),
    keyOnly: others && manage && can("users") && !!u.has_password,
    unset: ofIntegration && mayPassword(u) && !!u.has_password,
  };
}

/**
 * UserMenu is a user's ⋯ in its head (AP Dropdowns v1.3, Block 13, the
 * pattern of a role's): the items actionsOf says, each asking where its
 * button did, the panel opened first since the question's text sits in its
 * body; where there is none, no ⋯. Reset password… asks nothing: it opens
 * the box of ResetPassword (resets), which is the question (AP Dropdowns
 * v1.4, Block 17). Prepare 2FA… asks only where a good one-time code exists,
 * which the new one replaces; else it is sent at once and turns ⋯ (turn).
 * Every item is off while a question's Yes, a code or a reset is sent.
 */
function UserMenu({ u, ask, asks, turn, resets, busy }: {
  u: User;
  ask: Asked;
  asks: (which: Which) => void;
  turn: () => void;
  resets: () => void;
  busy: boolean;
}) {
  useLook();
  const ui = userUI.of(u.name);
  const a = actionsOf(u);
  const asking = (which: Which) => () => {
    ui.open = true;
    asks(which);
  };
  return (
    <Dots cls="user-menu" summaryCls="user-menu-sum" summaryRef={ask.ref} busy={busy} onClick={keepFold} label={t("users.userMenuLabel", { name: userName(u) })}>
      {a.password && <MenuItem cls="reset-password" label={t("users.resetPasswordItem")} disabled={busy} onClick={resets} />}
      {a.code && <MenuItem cls="make-code" label={t("users.makeCodeItem")} disabled={busy} onClick={a.goodCode ? asking("code") : turn} />}
      {a.newCode && <MenuItem cls="new-code-item" label={t("users.newCodeItem")} disabled={busy} onClick={asking("newcode")} />}
      {a.reset && <MenuItem cls="reset-second" label={t("users.resetSecondItem")} disabled={busy} onClick={asking("reset")} />}
      {a.unset && <MenuItem cls="remove-password" label={t("users.removePassword")} disabled={busy} onClick={asking("unset")} />}
      {a.remove && <MenuItem cls="remove-user" label={t(a.revoke ? "users.revoke" : "users.remove")} disabled={busy} onClick={asking("remove")} />}
    </Dots>
  );
}

/**
 * keyOnlyText is Key only's question (AP Dropdowns v1.7, D63-B): what the
 * user has and loses, the password, the second factor and a one-time code
 * still good where there is one, and that the sessions end and the API keys
 * stay. The server decides what is taken.
 */
function keyOnlyText(u: User): string {
  const who = { name: userName(u) };
  const code = Date.parse(u.setup_code_expires_at || "") > Date.now();
  if (u.second_factor) return code ? t("users.keyOnlyConfirmBoth", who) : t("users.keyOnlyConfirmFactor", who);
  return code ? t("users.keyOnlyConfirmCode", who) : t("users.keyOnlyConfirm", who);
}

/**
 * removeText is the question of Revoke and of Remove…; a guest's says how to
 * end the access alone, to who has the apartments' cards that do it.
 */
function removeText(u: User): string {
  const text = t(actionsOf(u).revoke ? "users.revokeConfirm" : "users.removeConfirm", { name: u.name });
  return u.guest_role && !u.integration && can("apartments") ? text + " " + t("users.keepGuest") : text;
}

/**
 * ResetPassword is Reset password… of a user (AP Dropdowns v1.4, Block 17,
 * D44-A): the choice of how the user signs in from now on, a password typed
 * twice, a one-time code in its place or, for a holder of users of a user who
 * has a password (actionsOf keyOnly), Key only (CreatePassword, D52-C, D56-D),
 * in a box that floats from the user's ⋯ (button; open while it shows), with
 * Cancel and Save, a settings form of its own (forms.ts, passwordFormKey) as a
 * key's Change… is: the focus in the first field that shows as it opens, the
 * password's or the choice's (a choice kept with Escape hides the password),
 * Cancel and a Save taken close it and give the focus back to ⋯ (done), and
 * what else closes it (onClose: a tap outside, Escape, a change of page) keeps
 * what was typed (D7-C), in this part's own state alone, never in the forms'
 * store, until Cancel, a save or a sign-out. It starts at the password, whose
 * Save is off until the pair is acceptable (the rule, and the two alike); the
 * one-time code is Save's to send at once, the box being the question (D53-A):
 * the password stops working, the user's sessions end, and the code is shown
 * once. Key only removes the password, which the server takes with the user's
 * second factor and a pending one-time code in one step (PUT …/users/{name}
 * with an empty password), as an integration's user's Remove the password
 * sends it, the user's sessions ended and its API keys kept, and so Save asks
 * first (AP Dropdowns v1.7, D63-B): a warning that floats from Save and names
 * what the user has and loses (keyOnlyText), whose Yes alone sends it, always
 * as Key only, and which goes where the choice or the box does. A password is
 * registered by OPAQUE in the browser and sent by PUT …/users/{name}, which
 * asks the signed-in user's own password in the page's dialog where the server
 * says so (it holds for 5 minutes once entered), and a removal never. While a
 * save is sent nothing but a sign-out closes the box.
 */
function ResetPassword({ u, button, open, onClose, done, taken, affected, sent }: {
  u: User;
  button: RefObject<HTMLElement | null>;
  open: boolean;
  onClose: () => void;
  done: () => void;
  /** The server took the reset: what it replaces is gone. */
  taken: () => void;
  affected: ReturnType<typeof useAffected>;
  sent: { current: Sender };
}) {
  useLook();
  const key = passwordFormKey(u.name);
  const form = useForm({
    key,
    name: { key: "users.passwordFormName", args: { name: userName(u) } },
    open: () => {
      showUser(u.name);
      userUI.of(u.name).resetting = true;
      focusForm(key);
    },
  });
  const pw = useCreatePassword({ code: true, keys: actionsOf(u).keyOnly, first: "password" });
  const listWait = useListWait();
  const words = () => [u.name, u.display_name || ""];
  form.track(pw.changed, [{ take: pw.clear }]);
  const saving = form.look === "saving";
  const id = "user-" + u.name;
  // the focus goes in as the box opens, once it is placed (Float): to the first field that shows, the password
  // where Password is chosen, else the choice, never to the password hidden by a choice kept with Escape
  // biome-ignore lint/correctness/useExhaustiveDependencies: as it opens, not again where the choice changes
  useLayoutEffect(() => {
    if (open) (pw.how === "password" ? pw.passRef.current : document.getElementById(id + "-how"))?.focus();
  }, [open]);
  // the code and Key only take no typing; a password only once the pair is acceptable
  const ready = !pw.problem(words());
  // Key only's question (D63-B), from Save; taken back where the box is closed or another choice is made
  const keys = useAsk<HTMLButtonElement>();
  useLayoutEffect(() => {
    if (keys.asking && (!open || !pw.keysOnly)) keys.done(false);
  });
  // what Save or the question's Yes sends, through the form's save, the box closed where it is taken; resolved once it is
  // answered, and at once where the form, saving already, sends nothing
  const send = (request: () => Promise<boolean>) => new Promise<void>((answered) => {
    let asked = false;
    form.save(() => {
      asked = true;
      sent.current = "menu";
      return request().then((ok) => {
        if (ok) {
          taken();
          done();
        }
        return ok;
      }).finally(answered);
    });
    if (!asked) answered();
  });
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (saving || !ready) return;
    if (listWait.stops(ev, () => (pw.how === "password" ? pw.passRef.current?.value || "" : ""), () => pw.refuses(words(), (text) => usersMsg(text, false)))) return;
    if (pw.keysOnly) keys.ask();
    // the code at once; a password registered by OPAQUE
    else void send(() => (pw.oneTime ? makeCode(u, true) : saveUser(u, {}, pw.typed, null, affected.send)));
  };
  return (
    <Float button={button} open={open} onClose={onClose} held={saving} keep cls="reset-password-box" labelledBy={id + "-reset-title"}>
      <form {...form.props} class="reset-password" noValidate onSubmit={submit}>
        <p id={id + "-reset-title"} class="reset-password-title">{t("users.resetPasswordTitle", { name: userName(u) })}</p>
        <CreatePassword state={pw} id={id} variant="reset" name={userName(u)} hasPassword={!!u.has_password} provider={!!u.has_provider} context={words} reset={open} />
        {u.role === "owner" && !pw.keysOnly && mailWaitsOf() && <p class="small mail-waits">{t("users.mailWaits")}</p>}
        {listWait.question}
        <FormFooter submit={t("action.save")} submitRef={keys.ref} look={form.look} off={!ready} held={saving} cancel={() => {
          form.reset();
          done();
        }} />
        {keys.asking && pw.keysOnly && (
          // its Yes sends an empty password, as an integration's user's Remove the password does; no password is asked
          <Question ask={keys} kind="warning" cls="key-only-ask" text={keyOnlyText(u)} yes={t("users.removePassword")} onYes={async () => {
            await send(() => saveUser(u, { password: "" }, "", null, affected.send));
            keys.done();
          }} />
        )}
      </form>
    </Float>
  );
}

/**
 * UserPanel is a user's panel: its head with the name it is shown by, the
 * login name apart (none for an integration's user, which never signs
 * in), the badges and its menu ⋯ (UserMenu); the integrations' users that
 * act as it; its form, or for a user that outranks the signed-in one why it
 * cannot be changed; its sessions and keys, the manager's and the user's own;
 * its identities, the manager's, where a provider is enabled. An integration's
 * user is offered no new key and no identity to assign or change: what it holds
 * is listed, to be revoked or removed. What the menu asks, the panel keeps, one
 * question at a time (useAskWhat), and what is chosen while one is shown
 * replaces it: a question's Yes acts on the user it named, and Reset 2FA…'s
 * switch of the user's API keys is the panel's state, which its item sets back
 * as it asks. Reset password… is the box of ResetPassword, in the panel's body
 * as the questions are, under ⋯; the panel opens as it is chosen. A user that Yes
 * removes leaves the focus on the next panel's ⋯, else the one before's, else on
 * the card's ⋯, which holds Add a user, or on the card's title where the card
 * has none (Fold, leaveTo).
 */
function UserPanel({ u }: { u: User }) {
  useLook();
  const ui = userUI.of(u.name);
  const manage = mayManage(u);
  const self = isMe(u.name);
  const locked = !manage && !self && !mayPassword(u);
  // the same functions for the panel's life, so that the identities' box reads by its own dependencies alone
  const changes = useMemo(() => changesOf(u.name), [u.name]);
  const links = (u.links || []).map((l) => l.display || l.name || (l.id || "").slice(0, 8)).join(", ");
  const { ask, what, asks } = useAskWhat<Which>("remove");
  const [removeKeys, setRemoveKeys] = useState(false);
  // a guest's new code with its links: in this panel's state alone, for as long as its card shows it
  const [given, setGiven] = useState<Invited | null>(null);
  // a one-time code that asks nothing: its request, which turns ⋯
  const sending = useBusy();
  const save = useRef<HTMLButtonElement>(null);
  const sent = useRef<Sender>("save");
  const affected = useAffected(() => (sent.current === "save" ? save.current : ask.ref.current));
  // while what the menu asked is being sent, or the password's box, the form's buttons and the menu's items are off
  const resetting = isSaving(passwordFormKey(u.name));
  const asked = ask.sending.busy || sending.busy || resetting;
  // a code that stands for the password is replaced by one that does too
  const newCode = () => {
    setGiven(null); // the code its card shows is replaced
    return makeCode(u, !u.has_password && actionsOf(u).goodCode);
  };
  // Reset password…'s box closed by Cancel or a save: the focus back on ⋯
  const back = useRef(false);
  useLayoutEffect(() => {
    if (!ui.resetting && back.current) {
      back.current = false;
      ask.ref.current?.focus();
    }
  }, [ui.resetting, ask.ref]);
  return (
    <Fold cls="panel user-panel" open={ui.open} onToggle={(o) => {
      ui.open = o;
      if (!o) ui.resetting = false; // the box, which keeps what was typed, is for a panel that is open
    }} data={{ name: u.name }}
      leaveTo={() => [cardMenuButton("sys-users"), document.querySelector<HTMLElement>("#sys-users-h .section-fold")]}
      summary={<FoldHead name={userName(u)} mono={u.integration ? "" : u.name} badges={badges(u)}
        menu={<UserMenu u={u} ask={ask} busy={asked} turn={() => void sending.run(newCode)} resets={() => {
          ui.open = true;
          ui.resetting = true;
        }} asks={(which) => {
          if (which === "reset") setRemoveKeys(false);
          asks(which);
        }} />} />}>
      {links && <p class="muted small user-integration-links">{t("users.linksList", { users: links })}</p>}
      <UserForm u={u} off={!manage && !self} affected={affected} sent={sent} submitRef={save} held={asked} />
      {actionsOf(u).password && (
        <ResetPassword u={u} button={ask.ref} open={ui.resetting} onClose={() => { ui.resetting = false; }} done={() => {
          back.current = true;
          ui.resetting = false;
        }} taken={() => setGiven(null)} affected={affected} sent={sent} />
      )}
      {u.may?.email && (
        <Email u={u} id={"user-email-" + u.name} own={self} open={ui.emailOpen} onToggle={(o) => { ui.emailOpen = o; }} formKey={emailFormKey(u.name)}
          formName={{ key: "email.formName", args: { name: userName(u) } }} show={() => {
            showUser(u.name);
            ui.emailOpen = true;
            focusForm(emailFormKey(u.name));
          }} save={(address, current, drop) => saveEmail(u, address, current, drop)} resend={() => resendEmail(u)} say={usersMsg} />
      )}
      {affected.question}
      {ask.asking && what === "remove" && (
        <Question ask={ask} kind="warning" text={removeText(u)} yes={t(actionsOf(u).revoke ? "users.revoke" : "users.remove")} onYes={async () => {
          await removeUser(u);
          ask.done(); // taken or refused: a reload that failed leaves the row
        }} />
      )}
      {ask.asking && what === "reset" && (
        <Question ask={ask} kind="warning" text={t("users.resetSecondConfirm", { name: u.name })} yes={t("users.resetSecond")} onYes={async () => {
          const taken = await resetSecondFactor(u, removeKeys);
          ask.done(!taken); // taken, the item is gone with the factor
        }}>
          <ResetKeys name={u.name} remove={removeKeys} set={setRemoveKeys} />
        </Question>
      )}
      {ask.asking && what === "code" && (
        <Question ask={ask} kind="warning" text={t("users.replaceCodeConfirm", { name: u.name })} yes={t("users.makeCode")} onYes={async () => {
          await newCode();
          ask.done();
        }} />
      )}
      {ask.asking && what === "newcode" && (
        <Question ask={ask} kind="warning" text={t("users.newCodeConfirm", { name: userName(u) })} yes={t("users.newCode")} onYes={async () => {
          await newGuestCode(u, (got: GuestCode) => setGiven({ state: "newcode", code: got.setup_code, until: got.setup_code_expires_at, links: got, user: u, past: false }));
          ask.done();
        }} />
      )}
      {given && <InviteCard key={given.code} name={u.name} got={given} done={() => {
        setGiven(null);
        ask.ref.current?.focus();
      }} />}
      {ask.asking && what === "unset" && (
        <Question ask={ask} kind="warning" text={t("users.removePasswordConfirm", { name: userName(u) })} yes={t("users.removePassword")} onYes={async () => {
          sent.current = "menu";
          await saveUser(u, { password: "" }, "", null, affected.send);
          ask.done(); // taken, the item is gone with the password
        }} />
      )}
      <Tokens u={u} off={!manage && !self} open={ui.open} reads={reads.value} run={run} say={usersMsg} labelId={"user-key-label-" + u.name}
        forms={{ under: userFormKey(u.name) + ":key", show: () => showUser(u.name) }} keyOpen={ui.keyOpen} onKeyOpen={(o) => { ui.keyOpen = o; }} listOnly={!!u.integration} keeps={manage && !u.integration} ends={manage || (self && !u.integration)} manages={manage} />
      <Identities u={u} off={!manage || !enabled.value.length} open={ui.open} reads={reads.value} providers={enabled.value} run={run} say={usersMsg}
        title={t("users.identities")} none={t("users.identitiesNone")} changes={u.integration ? undefined : changes} assign={!u.integration} />
      {locked && <p class="muted small">{t(u.role === "owner" ? "users.ownerOnly" : "users.outranked")}</p>}
    </Fold>
  );
}

/**
 * NewUser is the form that adds a user: its name, checked NAME_CHECK_MS
 * after the last keystroke and when the field is left, and Create sends
 * nothing while it is wrong, spaces alone being wrong too; its display name, role, how it signs in and end.
 * What is typed is the form's own, until it is cancelled or the user is
 * added; the password never leaves it but registered by OPAQUE. How the user
 * signs in is the part shared with Reset password… (CreatePassword; AP
 * Dropdowns v1.4, Block 17): a one-time code, chosen at first, or a password
 * typed twice, held to the rule, its line under it, the dice beside it
 * suggesting one (Block 4); Create sends nothing while the rule refuses the
 * password, the two differ or both are empty, and puts the focus in the field
 * to change. A user with keys only is chosen, not made by leaving the pair
 * empty (Key only, D52-C): its request is that of a user with no password.
 */
function NewUser() {
  useLook();
  const [name, setName] = useState("");
  const [display, setDisplay] = useState("");
  const [chosen, setRole] = useState("");
  // the role chosen while it is offered, else the first default offered: who is in may change the roles offered (roleOptions)
  const offered = roleOptions().map(([k]) => k);
  const fallback = usersAdmin() === "guests" ? me.value?.guest_roles?.[0]?.key || "" : "viewer";
  const role = offered.includes(chosen) ? chosen : offered.includes(fallback) ? fallback : offered[0] || fallback;
  // a one-time code in place of a password is a signed-in person's to give, and chosen at first (D111-B)
  const pw = useCreatePassword({ code: ownToken.value?.kind === "session", keys: true, first: "code" });
  const [expires, setExpires] = useState("");
  const nameRef = useRef<HTMLInputElement>(null);
  const listWait = useListWait();
  const create = useBusy();
  const nc = useNameCheck(() => users.list.map((u) => u.name), true);
  const words = () => [name.trim(), display.trim()];
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (create.busy) return; // a second submit while the creation runs, before the rule is asked
    // what the form refuses of what is typed, said before it waits for the list of common passwords
    const refuses = () => {
      if (!nc.check(name)) {
        nameRef.current?.focus();
        return true;
      }
      // a password the rule refuses, or two that differ, or none: nothing sent, its line saying so, the focus in the field to change
      return pw.refuses(words(), (text) => usersMsg(text, false));
    };
    if (listWait.stops(ev, () => (pw.how === "password" ? pw.passRef.current?.value || "" : ""), refuses)) return;
    const body: Record<string, unknown> & { name: string } = { name: name.trim(), role };
    if (display.trim()) body.display_name = display.trim();
    const end = isoOf(expires);
    if (end) body.expires_at = end;
    create.run(() => createUser(body, pw.typed, pw.oneTime, nc.say)).then((ok) => {
      if (ok) adding.user = false;
    });
  };
  // a holder of guests that outranks no guest role has none to give: said, with no Create
  if (usersAdmin() === "guests" && !offered.length) return (
    <div class="panel user-new">
      <p class="muted user-new-none">{t("users.noGuestRole")}</p>
      <div class="actions">
        <span class="actions-right">
          <button type="button" class="form-cancel" onClick={() => { adding.user = false; }}>{t("action.cancel")}</button>
        </span>
      </div>
    </div>
  );
  return (
    <form class="panel user-new" onSubmit={submit}>
      <UserNameField label={t("users.name")} id="user-new-name" msgId="user-new-name-msg" value={name} set={setName} nc={nc} name="name" autocomplete="off"
        placeholder={t("users.nameHint")} inputRef={nameRef} />
      <TextField label={t("users.displayName")} id="user-new-display_name" name="display_name" maxLength={64} value={display} set={setDisplay} />
      <Select label={t("users.role")} id="user-new-role" name="role" wide options={roleOptions()} value={role} onChange={setRole} />
      <CreatePassword state={pw} id="user-new" variant="new" context={words} />
      {role === "owner" && !pw.keysOnly && mailWaitsOf() && <p class="small mail-waits">{t("users.mailWaits")}</p>}
      <Field label={t("users.expires")} id="user-new-expires" wide>
        <DateTime id="user-new-expires" cls="field-control" step={60} value={expires} set={setExpires} />
      </Field>
      {listWait.question}
      <div class="actions">
        <span class="actions-right">
          <button type="button" class="form-cancel" onClick={() => { adding.user = false; }}>{t("action.cancel")}</button>
          <button type="submit" {...busyProps("primary", create.busy)}>{t("users.create")}</button>
        </span>
      </div>
    </form>
  );
}

/**
 * PasswordLogin is the password sign-in's switch, for a holder of
 * settings, saved at once and kept on while its request runs, and the
 * line that counts the users whose password the server still checks: with
 * the switch off they cannot sign in until a password is set for them
 * here; then the switch of the password fields' eye (AP MobileApp,
 * D84-A), on by default, saved so, with the line that says what it does.
 * Both are disabled until their settings are read.
 */
function PasswordLogin() {
  useLook();
  const on = useSetOnceRead(passwordLogin.value, false);
  const eye = useSetOnceRead(passwordReveal.value, true);
  const settle = useSetOnceRead(resetSettle.value, true);
  const names = useSetOnceRead(userNames.value, "any");
  const list = users.list;
  const left = list.filter((u) => u.has_password && u.auth_version === 1).length;
  return (
    <div class="password-login needs-settings">
      <Switch id="password-login" label={t("users.passwordLogin")} checked={on.value} disabled={on.unread} onChange={(v) => on.set(v, setPasswordLogin)} />
      <p id="password-login-hint" class="muted small">{users.loaded ? (left ? tn("users.passwordLoginHint", left) : t("users.passwordLoginNone")) : ""}</p>
      <Switch id="password-reveal" label={t("users.passwordReveal")} checked={eye.value} disabled={eye.unread} onChange={(v) => eye.set(v, setPasswordReveal)} />
      <p id="password-reveal-hint" class="muted small">{t("users.passwordRevealHint")}</p>
      <Switch id="reset-settle" label={t("users.resetSettle")} checked={settle.value} disabled={settle.unread || !ownerOf()} onChange={(v) => settle.set(v, setResetSettle)} />
      <p id="reset-settle-hint" class="muted small">{t("users.resetSettleHint")}</p>
      <Select label={t("users.userNames")} id="user-names" wide value={names.value} disabled={names.unread} hint={t("users.userNamesHint")} hintId="user-names-hint"
        options={[["any", t("users.userNamesAny")], ["email", t("users.userNamesEmail")], ["email_mx", t("users.userNamesEmailMx")]]}
        onChange={(v) => names.set(v, setUserNames)} />
      <KeyIdle />
    </div>
  );
}

/** KEY_IDLE_MAX is the most days the server takes for auth.key_idle_days. */
const KEY_IDLE_MAX = 3650;

/**
 * KeyIdle is the days an API key may stay unused before it ends, the
 * setting auth.key_idle_days (AP KeyLife, Block 3, D2-A), under the
 * password sign-in's switches for a holder of settings: whole days, 0
 * for never, its draft the field's text, saved as the field is left
 * changed (setKeyIdleDays); emptied, it goes back to the value stored,
 * and a value that is no whole number of 0 to 3650 is refused in the
 * field, its limit saying so, and not sent. Its line says that a key
 * unused for longer ends at once, an integration's key always held to
 * it and the settings file's never.
 */
function KeyIdle() {
  useLook();
  const stored = keyIdleDays.value;
  const days = useDraft(stored === null ? "" : String(stored), numberNorm);
  const valid = (s: string) => {
    const n = Number(s);
    return s !== "" && Number.isInteger(n) && n >= 0 && n <= KEY_IDLE_MAX;
  };
  const typed = days.value.trim();
  const commit = (v: string) => {
    const s = v.trim();
    if (s === "") {
      days.take();
      return;
    }
    if (!valid(s) || Number(s) === keyIdleDays.value) return;
    void setKeyIdleDays(Number(s));
  };
  return (
    <NumberField label={t("users.keyIdleDays")} id="key-idle-days" name="key_idle_days" cls="key-idle" unit={t("users.keyIdleUnit")} min={0} max={KEY_IDLE_MAX}
      step={1} inputMode="numeric" hint={t("users.keyIdleHint")} limit={{ text: t("users.keyIdleLimit", { max: KEY_IDLE_MAX }), over: typed !== "" && !valid(typed) }}
      draft={days} onChange={commit} />
  );
}

/**
 * OpenUsers are an integration's users on an open server (AP AccessEnds,
 * D7): a row each, keyed by its name, with the name it is shown by and
 * its badges, nothing to open or press, since anyone on the local network
 * may change them there; then Open Integrations, the card that manages
 * them. A regular user listed means the server is open no more, which the
 * next read of who is in shows: none is drawn here.
 */
function OpenUsers({ list }: { list: User[] }) {
  return (
    <>
      <ul id="users-open-list" class="users-open-list">
        {list.map((u) => (
          <li key={u.name} class="users-open-user">
            <span class="panel-name">{userName(u)}</span>
            <span class="panel-badges">{badges(u)}</span>
          </li>
        ))}
      </ul>
      <div class="actions">
        <button type="button" id="users-open-integrations" onClick={() => showCard("sys-integrations")}>{t("users.openIntegrations")}</button>
      </div>
    </>
  );
}

/**
 * OpenServer is the section on a server without users (AP FirstOwner, D14,
 * Block 4): once the users are read, or their read failed, a line that
 * says so, which with an integration's users says that they act through it
 * alone (AP AccessEnds, D9), and those users (OpenUsers); Create the
 * owner…, which opens the sign-in card with the first owner's form where
 * the owner can be created from here, the focus back on it when the card
 * is left; and while the server is kept open the switch that undoes it
 * (D5, D32): on; turned off it is saved at once, and its row stays for
 * this showing of the section, off and no longer to be turned, with the
 * line that the page asks for the owner again at its next load, the focus
 * on that line; turning it on is the sign-in card's confirmation alone.
 * Whether it is kept open is shared/owner.ts keptOpen's answer, from who
 * is in, read again after the turning off (D44).
 */
function OpenServer() {
  useLook();
  const m = me.value;
  const listed = users.list.filter((u) => u.integration);
  const kept = keptOpen(m);
  const off = keptOff.showing && !kept; // kept open again from the card meanwhile: the switch is back, on
  const on = useSetAtOnce(kept);
  const lineRef = useRef<HTMLParagraphElement>(null);
  const createRef = useRef<HTMLButtonElement>(null);
  // turned off: the switch can no longer be turned, so the focus goes to the line that says what follows
  useLayoutEffect(() => {
    if (off && document.activeElement && document.activeElement.id === "keep-open-switch") lineRef.current?.focus();
  }, [off]);
  return (
    <div id="users-open" class="users-open">
      {(users.loaded || users.failed) && <p id="users-no-owner" class="muted small">{t(listed.length ? "users.noOwnerWithIntegrations" : "users.noOwner")}</p>}
      {listed.length > 0 && <OpenUsers list={listed} />}
      <div class={"actions" + hid(!firstOwnerOf(m))}>
        <button ref={createRef} type="button" id="users-create-owner" class="primary" onClick={() => askOwner(createRef.current)}>{t("setup.ask")}</button>
      </div>
      {(kept || off) && (
        <div class="users-kept-open needs-settings">
          <Switch id="keep-open-switch" label={t("users.keptOpen")} checked={!off && on.value} disabled={off}
            onChange={(v) => { if (!v) on.set(false, keepOpenOff); }} />
          <p id="keep-open-switch-hint" ref={lineRef} class="muted small" tabIndex={-1}>{t(off ? "users.keptOpenOff" : "users.keptOpenHint")}</p>
        </div>
      )}
    </div>
  );
}

/**
 * UsersCard is the section's body: the password sign-in, the users'
 * panels, the form that adds one where who is in may add a user, with
 * users or guests, not with passwords or integrations alone (AP
 * AccessEnds, D46-A), and the message line; on a server without users
 * its own section instead of the three (OpenServer), and the line. The
 * card's head counts the users, and on a server without users says that
 * it has no owner yet, whatever the users (D8); its menu ⋯ holds Add a user
 * for who may add one (AP Dropdowns v1.4, Block 18), which shows the form.
 */
export function UsersCard() {
  useLook();
  const list = users.list;
  const open = me.value?.mode === "open";
  const head = open ? t("users.noOwnerYet") : users.loaded ? tn("roles.users", list.length) : "";
  // the card's head in the page's language, the count once they are read; nothing once forgotten
  useLayoutEffect(() => {
    cardBadges("sys-users", head ? [{ text: head, kind: open ? "warn" : "mode" }] : []);
  }, [head, open]);
  const mayAdd = !open && usersAdmin() !== "self";
  const add = t("users.add");
  const invites = !open && mayInvite();
  const inviting = t("invite.menu");
  // the card's menu ⋯ holds Add a user where the form is drawn, in the page's language
  useLayoutEffect(() => {
    cardMenu("sys-users", [
      ...(mayAdd ? [{ id: "user-add", label: add, run: () => showAdder("sys-users", "user-new", adding.user, (v) => { adding.user = v; }) }] : []),
      ...(invites ? [{ id: "user-invite", label: inviting, run: () => showAdder("sys-users", "user-invite-form", adding.invite, (v) => { adding.invite = v; }) }] : []),
    ]);
  }, [mayAdd, add, invites, inviting]);
  if (open) {
    return (
      <>
        <OpenServer />
        <ResultLine id="users-msg" cls="small cubes-msg" role="status" res={said.users} />
      </>
    );
  }
  return (
    <>
      <PasswordLogin />
      <div id="users-list">
        {users.loaded && !list.length && <p class="muted small">{t("users.none")}</p>}
        {list.map((u) => <UserPanel key={u.name} u={u} />)}
      </div>
      {mayAdd && (
        <Adder card="sys-users" formId="user-new" shown={adding.user} set={(v) => { adding.user = v; }}>
          <NewUser />
        </Adder>
      )}
      {invites && (
        <Adder card="sys-users" formId="user-invite-form" shown={adding.invite} set={(v) => { adding.invite = v; }}>
          <InviteForm done={() => { adding.invite = false; }} />
        </Adder>
      )}
      <ResultLine id="users-msg" cls="small cubes-msg" role="status" res={said.users} />
    </>
  );
}
