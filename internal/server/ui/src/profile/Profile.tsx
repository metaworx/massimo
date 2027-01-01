// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/profile/Profile.tsx
 *
 * My profile as a part, drawn once into its card and updated in place,
 * for a user signed in: the display name, a settings form kept by its
 * key (shared/forms.ts) with Reset, Save by its state and the disk in the
 * card's pill where it is unsaved; Change password, or Set a password
 * for a user with keys only, its fields the form's own state alone, never
 * a draft; the second factor (Factor.tsx), above it a notice where the role requires one and there is none; the own sessions and keys (shared/tokens.tsx), the API key the
 * page's address names marked and brought into view; and the own linked
 * accounts (shared/identities.tsx), each with its menu ⋯, and Link per
 * enabled provider that has no account yet under them, a link come back
 * shown before it is stored. An ⓘ explains each group's buttons, at the
 * right end of its title's row. Change password and the
 * second factor are folds of one kind (Foldable, shared/fold.tsx).
 * Another user signed in draws all of it from nothing.
 */

import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { User } from "../api";
import { Badge, Notice, ResultLine } from "../shared/badge";
import { hid } from "../shared/cls";
import { FormFooter, Switch, TextField, useDraft } from "../shared/field";
import { Foldable } from "../shared/fold";
import { focusForm, useForm } from "../shared/forms";
import { useHelp } from "../shared/help";
import { Email } from "../shared/email";
import { Identities } from "../shared/identities";
import { useLang } from "../shared/lang";
import { NewPassword, newPasswordProblem, PasswordField, useListWait } from "../shared/password";
import { can, factorMissing, limitedOf, me, needsCurrent, profileOf, mailWaitsOf } from "../shared/me";
import { BusyButton } from "../shared/question";
import { fmtDate, fmtWhen } from "../shared/time";
import { Tokens } from "../shared/tokens";
import { Factor, useProviderNames } from "./Factor";
import { cancelLink, changePassword, confirmLink, passwordMsg, profileMsg, resendEmail, run, saveEmail, saveName, startLink } from "./send";
import { type Confirm, EMAIL_FORM, firstDrawn, KEY_FORMS, NAME_FORM, PASSWORD_FORM, profile, said } from "./store";
import { keepInView, showCard } from "../shared/card";
import { isShown, showView } from "../shared/pages";

/** openForm shows a form of My profile and puts the focus into it, from any page: the personal page shown, its card unfolded. */
function openForm(key: string): void {
  if (!isShown("me")) showView("me");
  showCard("profile"); // a folded card unfolded, its form in sight
  if (key === PASSWORD_FORM) profile.passwordOpen = true;
  if (key === EMAIL_FORM) profile.emailOpen = true;
  focusForm(key);
}

/** How My profile keeps the change forms of one's own keys: under KEY_FORMS, each brought into sight by the personal page shown and its card unfolded. */
const keyForms = {
  under: KEY_FORMS,
  show: () => {
    if (!isShown("me")) showView("me");
    showCard("profile");
  },
};

/**
 * keysDrawn is told of every read of the own keys drawn, with the row
 * marked (store.ts markKey): the first since the mark was set brings it
 * into the middle of the window, and keeps it there while the page
 * settles, in place of its card (shared/card.ts keepInView).
 */
function keysDrawn(row: HTMLElement | null): void {
  if (!firstDrawn() || !row) return;
  row.scrollIntoView({ block: "center" });
  keepInView(row, 2000, "center");
}

/** NameForm is the display name, the name the personal page and the users list show, with Reset and Save, off while it is the one stored. */
function NameForm({ u }: { u: User }) {
  useLang();
  const form = useForm({ key: NAME_FORM, name: { key: "users.displayName" }, open: () => openForm(NAME_FORM) });
  const display = useDraft(u.display_name || "", (v) => v.trim(), form.place("display_name"));
  form.track(display.changed, [display]);
  const help = useHelp("profileName", t("users.displayName"));
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (!display.changed) return;
    form.save(() => saveName(u.name, display.value.trim()));
  };
  return (
    <form {...form.props} class="profile-form" onSubmit={submit}>
      <TextField label={t("users.displayName")} id="profile-display-name" name="display_name" maxLength={64} draft={display} />
      <FormFooter submit={t("action.save")} look={form.look} reset={form.reset} off={!display.changed} after={help.button} />
      {help.text}
    </form>
  );
}

/**
 * closePassword closes Change password once the change is taken and puts
 * the focus on its title, unless the user went to something else while it
 * was under way.
 */
function closePassword(): void {
  profile.passwordOpen = false;
  const title = document.getElementById("me-password-title");
  const at = document.activeElement;
  if (title && (!at || at === document.body || title.closest("details")?.contains(at))) title.focus();
}

/**
 * PasswordForm is Change password, for a user with a password, with the
 * current one, or Set a password for a user with keys only, without it
 * and with a line saying what a password adds; the new one twice. What is
 * typed is this part's own and goes with it, kept by no key; the form's
 * marks know only that a new password is typed (UnsavedMarks D28), the
 * current one alone, as a password manager fills it in, being none. The
 * new one is held to the rule, which its line says while it is typed; a
 * Save it refuses sends nothing, says so in that line alone and puts the
 * focus in it (AP PasswordRules, Block 2); the dice beside it suggests
 * one and fills both fields (Block 4). A Save where the two differ says
 * so under the repetition alone and puts the focus in it (AP MobileApp,
 * D118-A); a repetition left empty, which no line under it says, the
 * form's line says, as it says a current password left empty where it is
 * needed (needsCurrent), the focus in that field. The summary says when the
 * password was last set, a badge with the date and, as its tooltip, the
 * time, none where the server holds no date (AP UiCleanup, Block 2). A
 * switch, on at every opening, ends the user's other sessions and API keys
 * with the change (D70-A; Set a password has it too, for a session taken
 * over of a user with no password). A
 * change taken closes the section, its fields empty, with the focus on its
 * title and a toast (send.ts; UiCleanup.D67-A).
 */
function PasswordForm({ who }: { who: User }) {
  useLang();
  const hasPw = who.has_password;
  const title = hasPw ? "me.changePassword" : "me.setPassword";
  const form = useForm({ key: PASSWORD_FORM, name: { key: title }, open: () => openForm(PASSWORD_FORM) });
  const [current, setCurrent] = useState("");
  const [password, setPassword] = useState("");
  const [again, setAgain] = useState("");
  // ticked at every opening: a password changed is, as a rule, one that others may know (D70-A)
  const [endOthers, setEndOthers] = useState(true);
  const currentRef = useRef<HTMLInputElement>(null);
  const newRef = useRef<HTMLInputElement>(null);
  const againRef = useRef<HTMLInputElement>(null);
  const [refused, setRefused] = useState(0);
  const listWait = useListWait();
  // the new password's two fields alone: a current one a password manager fills in is no change
  const changed = password !== "" || again !== "";
  const forget = { take: () => { setCurrent(""); setPassword(""); setAgain(""); setEndOthers(true); } };
  form.track(changed, [forget]);
  const typed = (set: (v: string) => void) => (v: string) => {
    set(v);
    form.place("password").changed();
  };
  const help = useHelp("profilePassword", t("me.changePassword"));
  const changedAt = who.password_changed_at;
  const summary = changedAt
    ? <>{t(title)}<Badge kind="mode" text={t("me.passwordChangedOn", { date: fmtDate(changedAt) })} title={fmtWhen(changedAt)} /></>
    : t(title);
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (form.look === "saving") return;
    // what the form refuses of what is typed, said before it waits for the list of common passwords
    const refuses = () => {
      // the form's line, of an earlier attempt, cleared, so that nothing contradicts the new password's line once the
      // password can be set, nor the question about the list
      said.password = null;
      if (hasPw && !current && needsCurrent(who)) {
        passwordMsg(t("users.currentPasswordNeeded"), false);
        currentRef.current?.focus();
        return true;
      }
      const problem = newPasswordProblem(password, again, [who.name, who.display_name || ""]);
      if (!problem) return false;
      // the rule's refusal is said by the new password's line alone, the focus in it, in the submit's handler
      if (problem.rule) {
        setRefused((r) => r + 1);
        newRef.current?.focus();
      } else if (problem.again) {
        // the two differing: said by the repetition's line alone, the focus in it (AP MobileApp, D118-A)
        againRef.current?.focus();
      } else passwordMsg(problem.text, false);
      return true;
    };
    if (listWait.stops(ev, () => newRef.current?.value || "", refuses)) return;
    form.save(() => changePassword(who, current, password, endOthers).then((ok) => {
      if (ok) closePassword();
      return ok;
    }));
  };
  return (
    <Foldable id="me-password" open={profile.passwordOpen} onToggle={(o) => { profile.passwordOpen = o; if (!o) setEndOthers(true); }} summary={summary} summaryProps={{ id: "me-password-title" }}>
      <p id="me-password-hint" class={"muted small" + hid(hasPw)}>{t("me.setPasswordHint")}</p>
      {!hasPw && who.role === "owner" && mailWaitsOf() && <p class="small first-password-waits">{t("users.firstPasswordMail")}</p>}
      <form {...form.props} id="me-password-form" onSubmit={submit}>
        <PasswordField label={t("users.currentPassword")} id="me-current" name="current_password" autocomplete="current-password"
          cls={"me-current-field" + hid(!hasPw)} reset={profile.passwordOpen} value={current} set={typed(setCurrent)} inputRef={currentRef} />
        <NewPassword ids={["me-new", "me-again"]} names={["password", "again"]} label={t("users.password")} reset={profile.passwordOpen}
          value={password} set={typed(setPassword)} again={again} setAgain={typed(setAgain)} inputRef={newRef} againRef={againRef} context={() => [who.name, who.display_name || ""]}
          refused={refused} suggest />
        {listWait.question}
        <Switch id="me-end-others" name="end_others" label={t("me.endOthers")} checked={endOthers} onChange={setEndOthers} />
        <p class="muted small">{t("me.endOthersHint")}</p>
        <FormFooter submit={t("action.save")} look={form.look} reset={form.reset} after={help.button} />
        <ResultLine id="me-password-msg" cls="small cubes-msg" role="status" res={said.password} />
        {help.text}
      </form>
    </Foldable>
  );
}

/**
 * LinkConfirm is a link come back, at the top of the linked accounts,
 * before it is stored: the account at the provider, the link it
 * replaces, Link, which stores it, and Cancel, which drops it; the focus
 * on its title as it comes.
 */
function LinkConfirm({ u, c }: { u: User; c: Confirm }) {
  useLang();
  const title = useRef<HTMLParagraphElement>(null);
  // in the drawing's own turn, as the plain box took it
  useLayoutEffect(() => {
    title.current?.focus();
  }, []);
  const p = c.p;
  const rows: [string, string | undefined][] = [
    ["profile.confirm.email", p.email], ["profile.confirm.name", p.name], ["profile.confirm.username", p.username],
    ["profile.confirm.subject", p.subject], ["profile.confirm.groups", (p.groups || []).join(", ")],
  ];
  const replaces = (p.replaces || []).map((i) => i.email || i.username || i.subject).join(", ");
  const addresses = [...new Set((p.replaces || []).flatMap((i) => i.addresses || []))].join(", ");
  const [address, setAddress] = useState(true);
  return (
    <div class="link-confirm notice" role="group">
      <p ref={title} class="link-confirm-title" tabIndex={-1}>{t("profile.confirm.title", { name: p.provider_name || "" })}</p>
      <dl class="link-confirm-details">
        {rows.filter(([, v]) => v).map(([k, v]) => [<dt key={k + ":t"}>{t(k)}</dt>, <dd key={k + ":d"}>{v}</dd>])}
      </dl>
      <p class={"link-confirm-replaces small" + hid(!replaces)}>{replaces ? t("profile.confirm.replaces", { accounts: replaces }) : ""}</p>
      {addresses && <Switch name="remove_address" label={t("users.identityRemoveAddress", { address: addresses })} checked={address} onChange={setAddress} />}
      {addresses && <p class="small kept-address-waits">{t("users.keptAddressWaits")}</p>}
      <div class="actions">
        <span class="actions-right">
          <BusyButton cls="cancel-link" label={t("action.cancel")} run={() => cancelLink(u.name, c)} />
          <BusyButton cls="primary confirm-link" label={t("profile.confirm.link")} run={() => confirmLink(u.name, c, addresses ? address : undefined)} />
        </span>
      </div>
    </div>
  );
}

/**
 * LinkButtons are Link {name} per enabled provider that has no linked
 * account yet, under the list (AP Dropdowns v1.3, Block 11); Link {name}
 * again, for one that has, is in the account's ⋯ (shared/identities.tsx),
 * and the group's ⓘ is in the title's row. Nothing where every provider
 * is linked, and in the app, whose WebView the providers refuse.
 */
function LinkButtons({ u, list }: { u: User; list: { provider: string; bound: boolean }[] }) {
  const providers = appBridge() ? [] : profile.providers.filter((p) => !list.some((i) => i.provider === p.key && i.bound));
  if (!providers.length) return null;
  return (
    <div class="profile-link-buttons">
      {providers.map((p) => <BusyButton key={p.key} label={t("profile.link", { name: p.name })} data={{ provider: p.key }} run={() => startLink(u.name, p.key)} />)}
    </div>
  );
}

/**
 * keepsOwn says whether who is in may keep its own API keys from the idle
 * limit, as the server's mayManage finds for its own user (AP KeyLife,
 * D7-A): with users, or with guests where its own role is a guest role, the rank
 * rule always letting a role act on itself; a user who manages nobody
 * keeps the limit on its keys.
 */
function keepsOwn(u: User): boolean {
  return can("users") || (can("guests") && u.guest_role);
}

/**
 * FactorResetLine is the line that says when the last reset of the user's
 * second factor was and who did it, "2FA reset on <time> by <name>" or by an
 * administrator on the server, for as long as the server lists one
 * (last_factor_reset of /api/v1/me: until the user next sets a factor up).
 * It has no way to close it: the real user sees it also where someone else
 * dismissed the notice at the top of the page (AP SecondFactor v1.20, Block
 * 32, D123-A).
 */
function FactorResetLine() {
  useLang();
  const r = me.value?.last_factor_reset;
  if (!r) return null;
  const time = fmtWhen(r.time);
  return <Notice id="me-factor-reset" cls="small" role="note" text={r.by ? t("profile.factorReset", { time, name: r.by }) : t("profile.factorResetBox", { time })} />;
}

/**
 * Mine is My profile of the user signed in, who: the display name once
 * read, the password, the e-mail address (shared/email.tsx; AP Mail v1.0,
 * Block 6), the second factor where the user has a password, a
 * factor or an account at a provider, or needs one, the sessions and keys
 * with the one marked, the linked accounts. An integration's user, in with a key it holds from
 * before it could have none, gets a line in place of the password, its
 * keys listed to be revoked, no new one and no Link (AP LooseEnds, D1).
 */
function Mine({ who }: { who: User }) {
  useLang();
  const u = profile.user && profile.user.name === who.name ? profile.user : null;
  const c = profile.confirm;
  const ofIntegration = !!who.integration;
  const ownFactor = !!u && !!(u.has_password || u.second_factor || u.second_factor_required || me.value?.setup_without_code);
  // a user of a provider may set a factor up without a password of their own:
  // the accounts are read only where nothing else shows the section
  const linked = useProviderNames(u && !ofIntegration && !ownFactor ? u.name : undefined);
  return (
    <>
      <div id="profile-name">{u && <NameForm u={u} />}</div>
      {ofIntegration ? <p id="me-no-sign-in" class="muted small user-no-sign-in">{t("users.integrationNoSignIn")}</p> : <PasswordForm who={who} />}
      {u && !ofIntegration && !limitedOf() && (
        <Email u={u} id="me-email" own open={profile.emailOpen} onToggle={(o) => { profile.emailOpen = o; }} formKey={EMAIL_FORM} formName={{ key: "email.title" }}
          show={() => openForm(EMAIL_FORM)} save={(address, current, drop) => saveEmail(u, address, current, drop)} resend={() => resendEmail(u)} say={profileMsg} />
      )}
      {u && !ofIntegration && factorMissing(u) && (
        <Notice id="me-factor-required" cls="small" role="note" text={t("factor.required")} />
      )}
      {u && !ofIntegration && (ownFactor || linked) && <Factor u={u} />}
      {u && !ofIntegration && <FactorResetLine />}
      <div id="profile-tokens">
        {u && <Tokens u={u} off={false} open reads={profile.reads} run={run} say={profileMsg} labelId={"profile-key-label-" + u.name} forms={keyForms} keyOpen={profile.keyOpen} onKeyOpen={(o) => { profile.keyOpen = o; }} help="profileTokens"
          marked={profile.marked} drawn={keysDrawn} listOnly={ofIntegration} keeps={!ofIntegration && keepsOwn(u)} ends={!ofIntegration} />}
      </div>
      <div id="profile-identities">
        {u && c && !ofIntegration && <LinkConfirm key={c.code} u={u} c={c} />}
        {u && (
          <Identities u={u} off={false} open reads={profile.reads} providers={profile.providers} run={run} say={profileMsg} title={t("profile.linked")}
            none={t("profile.linkedNone")} cls="profile-identities" help={ofIntegration ? undefined : "profileLinked"} quiet
            offer={!ofIntegration && !appBridge() && profile.providers.length > 0} link={ofIntegration || appBridge() ? undefined : (key) => startLink(u.name, key)}
            after={(list) => (ofIntegration ? null : <LinkButtons u={u} list={list} />)} />
        )}
      </div>
    </>
  );
}

/** ProfileCard is the card's body: My profile of the user signed in, nothing on an open server or with the server's token, and the message line. */
export function ProfileCard() {
  useLang();
  const m = me.value;
  const who = profileOf(m) ? m?.user || null : null;
  return (
    <div class="profile" aria-live="polite">
      {who && <Mine key={who.name} who={who} />}
      <ResultLine id="profile-msg" cls="small cubes-msg" role="status" res={said.profile} />
    </div>
  );
}
