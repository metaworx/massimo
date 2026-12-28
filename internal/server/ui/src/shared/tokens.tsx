// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/tokens.tsx
 *
 * A user's sessions and API keys, wherever they are drawn: in a user's
 * panel of System settings → Users and in My profile. Each is a row read
 * top down (AP Dropdowns v1.2, Block 5): its kind and its id, with its menu
 * ⋯ at the right end; its label; the key a session was made from, the key a
 * key was made by (made_by, AP KeyLife, D5-A) and the rest said of it; and,
 * last, when and from where it was last used. In ⋯, Revoke, which asks first
 * (AP Dropdowns v1.0, N1) and whose message names the keys that went with
 * it; of one's own user the
 * token the page is signed in with says "this device" and the key that
 * session was made of "its key", and Revoke's question says of either
 * that it signs out; in the app the
 * key the phone keeps for the server (its status' key_id, shared/app.ts)
 * says "this device's key", in place of "its key" where both hold,
 * however the session was made (AP MobileApp, D65-A, D66-A); New API key,
 * a fold of its own at the top of the group, closed, under the title (AP
 * Dropdowns v1.3, Block 9): the purpose of a new key with Create key and
 * the other fields inside it, the fold closing again once a key is made;
 * and the key just made, shown once, in a box above the fold and outside
 * it, so that closing the fold never hides the only copy: a Copy of
 * it with its icon, keyed by the key, copied by a click, Enter or Space on
 * it or by the icon, both named Copy the key and not by the key, so that
 * neither a screen reader nor the tooltip says it again (AP KeyLife,
 * D1-A). The list
 * is read when its place opens and again at every change of the caller's
 * counter while it is open, in the app once the app has revoked what the
 * last sign-in revokes (D67-A); the key just made is shown at once and
 * by the read that follows its making, where one does, and gone at the
 * next, kept in this part's own state alone. An API key the caller names is marked, its row tinted,
 * and the caller is told of every read drawn, with that row, to bring it
 * into view (My profile's key of its address). The key that is the
 * settings file's MASSIMO_API_TOKEN (from_settings in the list) says so
 * and has no ⋯, as the server refuses its Revoke: it is changed or removed
 * in the file (AP MobileApp v1.4, D86-A). Under the idle limit
 * (AP KeyLife, Block 3) a key's line says when it ends unless used, that
 * it is kept while unused, or, ended, Ended and since when it was unused;
 * for a caller who may keep a key from the limit (keeps: who manages the
 * user, D7-A) Create key has the switch Keep while unused, and a key's
 * ⋯ Change…, a small form with that switch, Save and Cancel, in a box
 * that floats from ⋯, on none of an integration's keys nor the settings
 * file's key. The form is a settings form (forms.ts): a tap outside, Escape
 * or a change of page closes it and keeps what was typed, until Cancel or
 * a save (AP Dropdowns v1.0, D7-C). A key's end date (Block 4) is on its line, "ends …",
 * or, past it, Ended and when it ended; Create key has the field Ends,
 * empty for none, and for a caller who may move a key's end date (ends:
 * the key's user or who manages it, D4-A) a key's ⋯ has Change… with
 * that field and No end, on an integration's key too, the switch there
 * for who keeps alone, and never on the settings file's key; a date
 * half typed in Ends, which reads as
 * empty, makes no key and changes no end, the message line saying why.
 * New secret (Block 5), for the same callers, in a live API key's ⋯,
 * asks first, then gives the key a new secret, shown once in the box of
 * the key just made under "The new secret of key …"; never on an
 * integration's key, the settings file's, the key the page is signed in
 * with, nor the key its session was made from or, in the app, the key
 * the phone keeps, whose kept login the old secret would fail (AP
 * KeyLife, Block 5). For a caller who does not manage the user (manages),
 * Change… offers no No end on a key with an end date and no date after
 * it, and New secret is not offered on a key kept while unused (D10-A).
 * A change of a key, its own included, asks for the password where the
 * server asks (AP KeyLife v1.3, Block 9, D39-A): the page's dialog
 * (shared/passwordask.tsx), which api() opens, so that Keep while unused
 * and Change… are offered on every key as they are on a session's page.
 * The server decides; a refusal is said in the message line.
 * A key the phone made bound to itself says "bound to its phone", and one
 * whose request was refused says when and from where, last (AP MobileApp
 * v1.7, Block 22); it has no New secret (D156-C). A key may be held to addresses (AP KeyLife v1.3, D25-A, D44-A): Create
 * key's field Only from, addresses or ranges separated by commas or
 * spaces, empty for anywhere; a key's line "only from …"; and Change…'s
 * field Only from, emptied for anywhere, for the callers that move its
 * end date. Where Only from is filled, the switch Manages other users
 * without the password (Block 12, D26-A, D45-A), its line in the warn
 * tone, in Create key and Change…; a switched key's badge manages users.
 * Moved from System settings' users (AP UiParts, Block 13), its texts
 * the users.… keys both places use.
 */

import { Fragment, type RefObject, type VNode } from "preact";
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Token, User } from "../api";
import { addressList, createKey, loadTokens, rekeyToken, revokeOwn, revokeToken, setTokenLife, type Run, type TokenLife } from "./account";
import { app, appKeyId, signInRevoked } from "./app";
import { Age, Badge, StateLine } from "./badge";
import { hid } from "./cls";
import { Copy } from "./copy";
import { Dots } from "./dots";
import { DateTime, type Draft, Field, FormFooter, Switch, TextField, useDraft } from "./field";
import { Float } from "./float";
import { Foldable } from "./fold";
import { focusForm, forgetForms, isSaving, useForm } from "./forms";
import { GroupTitle } from "./grouptitle";
import { useHelp } from "./help";
import { joinParts, useLang } from "./lang";
import { liveMap } from "./live";
import { isMe, own } from "./me";
import { MenuItem } from "./menu";
import { BusyButton, Question, useAsk } from "./question";
import { session, stillSession } from "./session";
import { fmtWhen, isoOf, localOf } from "./time";

/**
 * keyLife is what a row says of an API key's life (AP KeyLife, Blocks 3 and
 * 4): ended, the badge Ended with since when it was unused (idle) or when its
 * end came (expired); else when its end date comes, where it has one, and
 * kept while unused, or when it ends unless used where the idle limit
 * holds it and that comes before its end date; nothing for a session, nor
 * for the settings file's key, whose own words say where it comes from.
 */
function keyLife(tk: Token): VNode[] {
  if (tk.kind !== "api" || tk.from_settings) return [];
  if (tk.ended) {
    const text = tk.ended === "idle" ? t("users.endedIdle", { date: fmtWhen(tk.last_used_at || tk.created_at) })
      : t("users.endedExpired", { date: tk.expires_at ? fmtWhen(tk.expires_at) : "?" });
    return [
      <Fragment key="ended">
        <Badge kind="bad" text={t("users.ended")} />{" "}
        <span class="muted small token-life">{text}</span>
      </Fragment>,
    ];
  }
  const out: VNode[] = [];
  if (tk.expires_at) out.push(<span key="end" class="muted small token-end">{t("users.keyEnds", { date: fmtWhen(tk.expires_at) })}</span>);
  const first = !tk.expires_at || (!!tk.idle_ends_at && Date.parse(tk.idle_ends_at) < Date.parse(tk.expires_at));
  if (tk.idle_exempt) out.push(<span key="idle" class="muted small token-life">{t("users.idleKept")}</span>);
  else if (tk.idle_ends_at && first) out.push(<span key="idle" class="muted small token-life">{t("users.idleEnds", { date: fmtWhen(tk.idle_ends_at) })}</span>);
  return out;
}

/**
 * onlyFrom is what a row says of the addresses an API key is held to (AP
 * KeyLife v1.3, D44-A), with the badge manages users where its switch is on
 * (D45-A); nothing for a key let in from anywhere.
 */
function onlyFrom(tk: Token): VNode[] {
  if (tk.kind !== "api" || !tk.allowed_from?.length) return [];
  return [
    <Fragment key="from">
      <span class="muted small token-from-line">{t("users.keyOnlyFrom", { list: tk.allowed_from.join(", ") })}</span>
      {tk.manages_users && <> <span class="token-manages"><Badge kind="warn" text={t("users.keyManagesBadge")} /></span></>}
    </Fragment>,
  ];
}

/**
 * boundLine is what a row says of an API key's binding to the phone that made
 * it (AP MobileApp v1.7, Block 22; D147-E): "bound to its phone", and where a
 * request of the key or of a session made from it was refused (without the
 * phone's signature, or from an address outside its list) when and from
 * which address, last (D150-F); nothing for a key not bound that was never
 * refused, and for a session.
 */
function boundLine(tk: Token): VNode[] {
  if (tk.kind !== "api") return [];
  const out: VNode[] = [];
  if (tk.bound) out.push(<span key="bound" class="muted small token-bound">{t("users.keyBound")}</span>);
  if (tk.refused_at) {
    out.push(<span key="refused" class="small token-refused warn-text">{t("users.keyRefused", { date: fmtWhen(tk.refused_at), from: tk.refused_from || "?" })}</span>);
  }
  return out;
}

/**
 * ManagesSwitch is the switch Manages other users without the password
 * of a key held to addresses (AP KeyLife v1.3, Block 12, D26-A, D45-A),
 * its line in the warn tone under it.
 */
function ManagesSwitch({ id, cls, checked, onChange, draft }: {
  id?: string;
  cls: string;
  checked?: boolean;
  onChange?: (on: boolean) => void;
  draft?: Draft<boolean>;
}) {
  return (
    <Switch id={id} name="manages_users" cls={cls} rowCls={cls + "-row"} label={t("users.keyManages")} checked={checked} onChange={onChange} draft={draft}>
      <p class="small field-hint warn-text">{t("users.keyManagesHint")}</p>
    </Switch>
  );
}

/** sameList is how two fields of addresses compare: their entries in order, whatever separates them. */
const sameList = (v: string) => addressList(v).join(",");

/**
 * halfTyped says whether a date field holds a date half typed: its value
 * is then "", as an empty field's, and only the browser's badInput tells
 * the two apart (AP KeyLife, Block 4), so that a part typed is never sent
 * as no end date.
 */
function halfTyped(input: HTMLInputElement | null): boolean {
  return !!input && input.validity.badInput;
}

/**
 * The change forms of a user's keys, as the caller keeps them: the key
 * all of them are under (forms.ts), and how one is brought into sight from
 * anywhere (its page shown, its card unfolded, its panel open).
 */
export interface KeyForms {
  under: string;
  show(): void;
}

/** Per change form's key, whether its box is open. */
const changeBoxes = liveMap(() => ({ changing: false }));

/**
 * KeyChange is Change… of an API key's life (AP KeyLife, Blocks 3 and
 * 4), in a box that floats from its button, a settings form kept by
 * formKey (forms.ts): where keeps, the switch Keep while unused, its
 * draft against the key's idle_exempt; where ends, the field Ends, its
 * draft against the key's end date, empty for none, and No end, which
 * empties it, where the caller manages the user or the key has no end
 * date, the field else taking no date after the key's end (D10-A), and
 * the addresses it is held to; Save, off until one is changed, which
 * sends what changed by PUT …/tokens/{id} (setTokenLife) and closes the
 * box once it is taken; Cancel, which takes the stored values again and
 * closes it. Whatever else closes the box (a tap outside, Escape, a
 * change of page) keeps what was typed (AP Dropdowns v1.0, D7-C); while
 * a save is sent nothing but a sign-out closes it. button is the row's ⋯,
 * open whether the box shows, onClose closes it, done closes it giving the
 * focus back to ⋯; the box's first control on takes the focus as it
 * opens. show opens it from anywhere, as the unsaved changes name it. id
 * is the end field's, and the start of the switch's line's. A date half
 * typed reads as empty, as one emptied by No end does, but is no choice of
 * none: the form checks it itself (halfTyped, the browser's check off),
 * and Save then sends nothing, says so through say and puts the focus
 * back in the field.
 */
function KeyChange({ u, tk, run, button, open, onClose, done, show, formKey, stored, keeps, ends, manages, id, say }: {
  u: User;
  tk: Token;
  run: Run;
  button: RefObject<HTMLElement | null>;
  open: boolean;
  onClose: () => void;
  done: () => void;
  show: () => void;
  formKey: string;
  stored: (now: Token) => void;
  keeps: boolean;
  ends: boolean;
  manages: boolean;
  id: string;
  say: (text: string, ok: boolean) => void;
}) {
  useLang();
  const label = tk.label || t("users.kind." + tk.kind);
  const form = useForm({ key: formKey, name: { key: "users.keyFormName", args: { name: u.display || u.display_name || u.name, label } }, open: show });
  const keep = useDraft(!!tk.idle_exempt, undefined, form.place("idle_exempt"));
  const end = useDraft(localOf(tk.expires_at), undefined, form.place("expires_at"));
  const from = useDraft((tk.allowed_from || []).join(", "), sameList, form.place("allowed_from"));
  const manage = useDraft(!!tk.manages_users, undefined, form.place("manages_users"));
  const endRef = useRef<HTMLInputElement>(null);
  const changed = (keeps && keep.changed) || (ends && (end.changed || from.changed || manage.changed));
  form.track(changed, [keep, end, from, manage]);
  const saving = form.look === "saving";
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (saving) return;
    if (ends && halfTyped(endRef.current)) {
      say(t("users.keyEndBad"), false);
      endRef.current?.focus();
      return;
    }
    if (!changed) return;
    const life: TokenLife = {};
    if (keeps && keep.changed) life.idle_exempt = keep.value;
    if (ends && end.changed) life.expires_at = isoOf(end.value);
    if (ends && from.changed) life.allowed_from = addressList(from.value);
    if (ends && manage.changed) life.manages_users = manage.value;
    form.save(() => setTokenLife(run, u.name, tk, life, stored).then((ok) => {
      if (ok) done();
      return ok;
    }));
  };
  // No end empties the field whole, a part typed there included, which the draft alone would leave
  const noEnd = () => {
    if (endRef.current) endRef.current.value = "";
    end.set("");
  };
  const cancel = () => {
    if (endRef.current) endRef.current.value = ""; // a part typed there goes too: the drawing puts the stored end back
    form.reset();
    done();
  };
  // who does not manage the user sets or shortens an end alone: no No end, no date after the key's end (D10-A)
  const loosens = manages || !tk.expires_at;
  return (
    <Float button={button} open={open} onClose={onClose} held={saving} keep focus="input:not([disabled])" cls="token-change-box" label={t("users.changeKeyLabel", { label })}>
      <form {...form.props} class="token-change" noValidate onSubmit={submit}>
        {keeps && (
          <Switch label={t("users.keepUnused")} name="idle_exempt" draft={keep} cls="token-keep" />
        )}
        {ends && (
          <Field label={t("users.keyEndsField")} id={id} cls="token-end-field">
            <span class="inline field-control">
              <DateTime id={id} cls="token-end-input" step={60} max={loosens ? undefined : localOf(tk.expires_at)} value={end.value} set={end.set} inputRef={endRef} />
              {loosens && <button type="button" class="token-no-end" onClick={noEnd}>{t("users.keyNoEnd")}</button>}
            </span>
          </Field>
        )}
        {ends && (
          <TextField label={t("users.onlyFrom")} id={id + "-addresses"} cls="token-from-field" inputCls="token-from-input" name="allowed_from" maxLength={2000}
            hint={t("users.onlyFromHint")} draft={from} />
        )}
        {ends && (addressList(from.value).length > 0 || manage.value) && <ManagesSwitch cls="token-manages-switch" draft={manage} />}
        <FormFooter submit={t("action.save")} look={form.look} off={!changed} held={saving} cancel={cancel} />
      </form>
    </Float>
  );
}

/**
 * TokenRow is one session or key, read top down (AP Dropdowns v1.2, Block 5):
 * its kind, its id and its tag, with its menu ⋯ at the right end (Dots); its
 * name; what else it says; and when and from where it was last used. labels
 * names a session's key and a key's maker by the list's labels, else by its
 * id; marked tints it (token-marked). Of one's own user, the token the page
 * is signed in with says "this device", the key that session was made of "its
 * key"; in the app the key the phone keeps, of the id deviceKey, says "this
 * device's key" in its place. What else it says: the key a session was made
 * from, the key a key was made by, its life (keyLife), the addresses it is
 * held to (onlyFrom), its binding to a phone (boundLine), and of the
 * settings file's key where it is changed. ⋯ holds Change…, New secret and
 * Revoke, each where offered, and turns while what one of them sent runs;
 * the settings file's key offers none, and so has no ⋯. Revoke asks first,
 * under ⋯ (AP Dropdowns v1.0, N1): of those three that it signs out here, of
 * another that whatever uses it is refused, and, heirs by number where the
 * list holds keys it made (made_by), that those end with it; "this device" is
 * then ended as Sign out ends it. Where keeps or ends, an API key has
 * Change… (KeyChange, its form in a box under ⋯), with the switch where keeps
 * and the end date where ends, but the settings file's key, the key the page
 * is signed in with among them, which the password's ask lets change (AP
 * KeyLife, D39-A); Cancel and a Save taken give the focus back to ⋯. manages
 * goes to the form (KeyChange). Where rekeys, a live API key has New secret
 * (AP KeyLife, Block 5), which asks first under ⋯ (Question) and, at Yes,
 * gives the key a new secret (rekeyToken), handed to rekeyed with the key's
 * id, the focus back on ⋯ once the question goes; never on the settings
 * file's key, the key the page is signed in with, the key its session was
 * made from, nor, in the app, the key the phone keeps, which would hold the
 * old secret; nor, where the caller does not manage the user, on a key kept
 * while unused (D10-A). The question says that the keys made with the key
 * stay, heirs of them by number where the list holds some, and that Revoke
 * ends a key and the keys made with it. While what a question asked is sent,
 * the menu's items are off; while Change…'s save is sent, New secret and
 * Revoke are, and Change… leaves its box open, so that no second box opens
 * beside it and a failed save says so in it. idBase is the start of the ids
 * of its fields; forms is how the caller keeps the change forms; say is the
 * caller's message line, for what Change… refuses itself.
 */
function TokenRow({ u, tk, labels, heirs, run, stored, marked, deviceKey, keeps, ends, manages, rekeys, rekeyed, idBase, forms, say }: {
  u: User;
  tk: Token;
  labels: Map<number, string>;
  heirs: number;
  run: Run;
  stored: (now: Token) => void;
  marked: boolean;
  deviceKey: number;
  keeps: boolean;
  ends: boolean;
  manages: boolean;
  rekeys: boolean;
  rekeyed: (key: string, id: number, now?: boolean) => void;
  idBase: string;
  forms: KeyForms;
  say: (text: string, ok: boolean) => void;
}) {
  const formKey = forms.under + ":" + tk.id;
  const box = changeBoxes.of(formKey);
  const ask = useAsk<HTMLElement>();
  const revoke = useAsk<HTMLElement>();
  const dots = useRef<HTMLElement | null>(null);
  // the row's ⋯, which Change…'s box and both questions float from and give the focus back to
  const dotsAre = useCallback((el: HTMLElement | null) => {
    dots.current = ask.ref.current = revoke.ref.current = el;
  }, [ask.ref, revoke.ref]);
  const back = useRef(false);
  const kind = t("users.kind." + tk.kind);
  const name = tk.label || kind;
  const mine = isMe(u.name) ? own.value : null;
  const current = !!mine && mine.id === tk.id;
  const device = tk.kind === "api" && deviceKey > 0 && tk.id === deviceKey;
  const itsKey = !device && !!mine && !!mine.key_id && mine.key_id === tk.id;
  const tag = current ? "users.thisDevice" : device ? "users.thisDeviceKey" : itsKey ? "users.itsKey" : "";
  const cls = [current ? "token-current" : device ? "token-device-key" : itsKey ? "token-its-key" : "", marked ? "token-marked" : ""].filter(Boolean).join(" ") || undefined;
  // the key the page holds: the one it is signed in with, or its session was made from (the phone's key among them)
  const held = current || (!!mine && !!mine.key_id && mine.key_id === tk.id);
  const changeable = (keeps || ends) && tk.kind === "api" && !tk.from_settings;
  // a live key's, but the one this page or the phone holds: its holder would keep the old secret; a kept one, who manages the user's alone
  // a key bound to its phone takes no new secret (D156-C)
  const renewable = rekeys && tk.kind === "api" && !tk.from_settings && !tk.ended && !tk.bound && !held && !device && (manages || !tk.idle_exempt);
  const revocable = !tk.from_settings;
  const asking = renewable && ask.asking;
  const changing = changeable && box.changing;
  const saving = changeable && isSaving(formKey);
  const sending = ask.sending.busy || revoke.sending.busy;
  // what Revoke asks: of this page's own, that it signs out; the keys it made, which end with it, by number
  const here = current || device || itsKey;
  const revokeKey = here ? "users.revokeAskOwn" : tk.kind === "session" ? "users.revokeAskSession" : "users.revokeAsk";
  const revokeText = t(revokeKey, { label: name }) + (heirs ? " " + t("users.revokeAskHeirs", { n: heirs }) : "");
  const closed = () => {
    back.current = true;
    box.changing = false;
  };
  // the box closed by Cancel or a save: the focus back on ⋯
  useLayoutEffect(() => {
    if (!changing && back.current) {
      back.current = false;
      dots.current?.focus();
    }
  }, [changing]);
  const show = () => {
    forms.show();
    changeBoxes.of(formKey).changing = true;
    focusForm(formKey);
  };
  const details = [
    !!tk.key_id && <span key="key" class="muted small token-key">{t("users.fromKey", { label: labels.get(tk.key_id) || "#" + tk.key_id })}</span>,
    !!tk.made_by && <span key="maker" class="muted small token-maker">{t("users.madeBy", { label: labels.get(tk.made_by) || "#" + tk.made_by })}</span>,
    ...keyLife(tk),
    ...onlyFrom(tk),
    ...boundLine(tk),
    !!tk.from_settings && <span key="settings" class="muted small token-settings">{t("users.fromSettings")}</span>,
  ].filter(Boolean);
  return (
    <li data-id={String(tk.id)} class={cls}>
      <div class="token-head">
        <span class="token-what">
          <span class="flag mode token-kind">{kind}</span>
          <span class="muted small token-id">{t("users.tokenId", { id: tk.id })}</span>
          {tag && <Badge kind="ok" text={t(tag)} />}
        </span>
        {/* before ⋯ in the page, so that ⋯'s list, on the same layer, lies over the box, which stays while it saves */}
        {changeable && (
          <KeyChange u={u} tk={tk} run={run} stored={stored} button={dots} open={changing} onClose={() => { box.changing = false; }} done={closed} show={show} formKey={formKey}
            keeps={keeps} ends={ends} manages={manages} id={idBase + "-end-" + tk.id} say={say} />
        )}
        <Dots cls="token-menu" summaryRef={dotsAre} label={t("users.menuLabel", { label: name })} busy={sending || saving}>
          {changeable && (
            <MenuItem cls="change-key" aria={t("users.changeKeyLabel", { label: name })} label={t("users.changeKey")} disabled={sending}
              onClick={() => { box.changing = true; }} />
          )}
          {renewable && (
            <MenuItem cls="new-secret" aria={t("users.newSecretLabel", { label: name })} label={t("users.newSecret")} disabled={sending || saving} onClick={ask.ask} />
          )}
          {revocable && (
            <MenuItem cls="revoke-token" aria={t("users.revokeLabel", { label: name })} label={t("users.revoke")} disabled={sending || saving} onClick={revoke.ask} />
          )}
        </Dots>
        {asking && (
          <Question ask={ask} kind="warning" text={heirs ? t("users.newSecretAskHeirs", { label: name, n: heirs }) : t("users.newSecretAsk", { label: name })} yes={t("users.newSecret")}
            onYes={async () => {
              let secret = "";
              if (await rekeyToken(run, u.name, tk, (key) => { secret = key; rekeyed(key, tk.id); })) rekeyed(secret, tk.id, true); // taken: shown at once
              ask.done();
            }} />
        )}
        {revocable && revoke.asking && (
          <Question ask={revoke} kind="warning" text={revokeText} yes={t("users.revoke")}
            onYes={async () => {
              await (current ? revokeOwn(u.name, tk) : revokeToken(run, u.name, tk));
              revoke.done();
            }} />
        )}
      </div>
      <div class="token-label">{tk.label || ""}</div>
      {details.length > 0 && <div class="muted small token-details">{joinParts(details)}</div>}
      <div class="muted small token-used">
        {tk.last_used_at ? <>{t("users.lastUsed", { from: tk.last_used_from || "?" }) + " "}<Age at={tk.last_used_at} plain /></> : t("users.neverUsed")}
      </div>
    </li>
  );
}

/**
 * Shown is what the box of the key just made shows: the secret, and the id
 * of the key given it as a new secret, null for a key just made; focus,
 * where Create key made it, that the box's Copy takes the focus once the
 * key is drawn, the button that had it gone with the closed fold (AP
 * Dropdowns v1.3, Block 9): it belongs to the key, so that a new secret
 * made after a read that failed never takes it.
 */
interface Shown {
  key: string;
  id: number | null;
  focus?: boolean;
}

/**
 * Tokens is the box of a user's sessions and keys, hidden where off;
 * open says that its place is shown (a user's panel open, My profile
 * read), and reads, the caller's counter of changes, asks for the list
 * again by its change; run sends a change through the caller's runner
 * and say tells its message line why nothing was sent; labelId is the
 * new key's field's id; help, where given, is the key of the group's
 * help, its button at the right end of the title's row and its
 * explanation under the title (My profile's; AP Dropdowns v1.3, Block 8),
 * none for listOnly, whose buttons it explains are not offered;
 * keyOpen says that the fold New API key is open and onKeyOpen is told of
 * every change of it, the user's own and Create key's closing it: the
 * caller keeps the state, live, one for each user and place, so that it
 * outlives this part's being drawn again and goes at a sign-out (AP
 * Dropdowns v1.3, Block 9); marked, where given, is the id of the API key
 * whose row is tinted, a session of that id marking nothing; drawn, where
 * given, is told each time the list a read gave is drawn, with the row
 * marked or null (My profile's); listOnly lists them, each with its
 * ⋯, and offers no new key (an integration's user's); keeps says
 * that the caller may keep the user's keys from the idle limit, who
 * manages the user (AP KeyLife, D7-A): Create key's switch Keep while
 * unused, the part's own state until a key is made, and each key's
 * Change…; ends says that the caller may move the user's keys' end
 * dates, the user itself or who manages it (Block 4, D4-A): each key's
 * Change…, an integration's key's too; manages, keeps where not given,
 * that the caller manages the user, whose end dates it may move later or
 * remove and whose kept keys it may give a new secret (D10-A). Create key's field Ends, empty for
 * none, is the part's own state until a key is made. The same callers
 * give a key a new secret, an integration's key none (Block 5): it is
 * shown in the box of the key just made, under "The new secret of key …",
 * at once and by the read that follows, as a key just made is. forms is
 * how the caller keeps the keys' change forms; those of keys a read no longer
 * lists are forgotten with what they hold.
 */
export function Tokens({ u, off, open, reads, run, say, labelId, forms, keyOpen, onKeyOpen, help, marked, drawn, listOnly, keeps = false, ends = false, manages = keeps }: {
  u: User;
  off: boolean;
  open: boolean;
  reads: number;
  run: Run;
  say: (text: string, ok: boolean) => void;
  labelId: string;
  forms: KeyForms;
  keyOpen: boolean;
  onKeyOpen: (open: boolean) => void;
  help?: string;
  marked?: number | null;
  drawn?: (row: HTMLElement | null) => void;
  listOnly?: boolean;
  keeps?: boolean;
  ends?: boolean;
  manages?: boolean;
}) {
  useLang();
  const deviceKey = appKeyId(app.value); // the key the phone keeps for this server, in the app
  const helps = useHelp(help || "", t("users.tokens"));
  const [list, setList] = useState<Token[] | null>(null);
  const [error, setError] = useState("");
  // the key just made, or a key's new secret with the key's id (null for a key just made), shown at once and by the read that follows where one does
  const [shown, setShown] = useState<Shown | null>(null);
  const made = useRef<Shown | null>(null);
  const keyBox = useRef<HTMLDivElement>(null); // the box of the key just made
  const listed = useRef<number[]>([]); // the ids the last read gave
  const [label, setLabel] = useState("");
  const [keep, setKeep] = useState(false);
  const [end, setEnd] = useState("");
  const [from, setFrom] = useState("");
  const [manage, setManage] = useState(false);
  const endRef = useRef<HTMLInputElement>(null);
  const ul = useRef<HTMLUListElement>(null);
  // read when its place opens and at every change of the caller's counter while it is open; the key just made is shown by make, and by the read
  // that follows where one does, and goes at the read after
  // biome-ignore lint/correctness/useExhaustiveDependencies: reads is the caller's change counter, which asks for the read again by its change alone.
  useEffect(() => {
    if (!open || off) return;
    let stale = false;
    const n = session();
    // in the app, once the last sign-in's revoke of the keys and sessions left is done: none of those is listed (D67-A)
    signInRevoked().then(() => (stale || !stillSession(n) ? null : loadTokens(u.name))).then((l) => {
      if (l === null) return;
      if (stale || !stillSession(n)) return;
      // the change forms of keys that are gone go, with what was typed in them
      for (const id of listed.current) {
        if (l.some((tk) => tk.id === id)) continue;
        forgetForms(forms.under + ":" + id);
        changeBoxes.forget(forms.under + ":" + id);
      }
      listed.current = l.map((tk) => tk.id);
      setList(l);
      setError("");
      setShown(made.current);
      made.current = null;
    }, (e: Error) => {
      if (stale || !stillSession(n)) return;
      setList(null);
      setError(e.message);
    });
    return () => {
      stale = true;
    };
  }, [open, off, reads, u.name, forms.under]);
  // the list a read gave drawn: the caller told, with the row marked, in the drawing's own turn
  // biome-ignore lint/correctness/useExhaustiveDependencies: a read drawn alone is told, by the list it gave; drawn is the caller's, read as it is then.
  useLayoutEffect(() => {
    if (list && drawn) drawn(ul.current?.querySelector<HTMLElement>("li.token-marked") || null);
  }, [list]);
  // the key just made drawn: its Copy has the focus, where Create key made it
  useLayoutEffect(() => {
    if (shown?.focus) keyBox.current?.querySelector<HTMLElement>(".user-key")?.focus();
  }, [shown]);
  const labels = new Map((list || []).map((tk) => [tk.id, tk.label || t("users.kind." + tk.kind)]));
  const rekeys = ends && !listOnly;
  // the keys each key made, as the list holds them (made_by): New secret's question names how many stay
  const heirs = new Map<number, number>();
  for (const tk of list || []) if (tk.made_by) heirs.set(tk.made_by, (heirs.get(tk.made_by) || 0) + 1);
  // now: the request is done and said, whether or not the read that follows it went well; the secret, kept nowhere else, is shown at once and held
  // again for the read that does follow, as a key just made is (make)
  const rekeyed = (key: string, id: number, now = false) => {
    made.current = key ? { key, id } : null;
    if (now && made.current) setShown(made.current);
  };
  // a key as a change of its life answered it, put into the list before the read that follows; who gave its new secret is the list's alone to say
  const stored = (now: Token) => setList((l) => l && l.map((x) => (x.id === now.id ? { ...now, secret_by: x.secret_by, secret_from: x.secret_from } : x)));
  const make = async () => {
    const l = label.trim();
    if (!l) {
      say(t("users.keyLabelNeeded"), false);
      return;
    }
    // a date half typed reads as empty: it makes no key, rather than one without an end date
    if (halfTyped(endRef.current)) {
      say(t("users.keyEndBad"), false);
      endRef.current?.focus();
      return;
    }
    let fresh = null as Shown | null;
    const ok = await createKey(run, u.name, l, (key) => {
      made.current = fresh = key ? { key, id: null, focus: true } : null;
    }, keeps && keep, isoOf(end), addressList(from), manage);
    if (ok) {
      setLabel("");
      setKeep(false);
      setEnd("");
      setFrom("");
      setManage(false);
      onKeyOpen(false); // the fold closes again, the key shown above it; a refusal leaves it open with what was typed
      if (!fresh) return;
      // shown now, for where the caller's reload failed and no read follows; held again for the read that does follow, since a
      // read an earlier key asked for may have taken it from made meanwhile
      made.current = fresh;
      setShown(fresh);
    }
  };
  return (
    <div class={"user-tokens-box" + hid(off)}>
      <GroupTitle title={t("users.tokens")} end={help && !listOnly && helps.button} />
      {help && !listOnly && helps.text}
      {!listOnly && (
        <>
          <div ref={keyBox} class={"user-key-box" + hid(!shown)}>
            <p class="small user-key-what">{shown && shown.id !== null ? t("users.newSecretShown", { id: shown.id }) : t("users.keyShown")}</p>
            <p><Copy key={shown ? shown.key : ""} text={shown ? shown.key : ""} name={t("users.keyCopy")} icon cls="mono user-key" /></p>
          </div>
          <Foldable cls="key-new" open={keyOpen} onToggle={onKeyOpen} summary={t("users.newKey")}>
            <div class="key-new-fields">
              <TextField label={t("users.keyPurpose")} id={labelId} name="label" maxLength={64} placeholder={t("users.keyLabel")} value={label} set={setLabel} />
              {keeps && (
                <Switch label={t("users.keepUnused")} id={labelId + "-keep"} name="idle_exempt" cls="key-keep" checked={keep} onChange={setKeep} />
              )}
              <Field label={t("users.keyEndsField")} id={labelId + "-end"} cls="key-end" hint={t("users.keyEndsHint")} hintId={labelId + "-end-hint"}>
                <DateTime id={labelId + "-end"} cls="field-control" step={60} value={end} set={setEnd} inputRef={endRef} />
              </Field>
              <TextField label={t("users.onlyFrom")} id={labelId + "-addresses"} cls="key-addresses" name="allowed_from" maxLength={2000} hint={t("users.onlyFromHint")}
                value={from} set={setFrom} />
              {addressList(from).length > 0 && <ManagesSwitch id={labelId + "-manages"} cls="key-manages" checked={manage} onChange={setManage} />}
              <div class="actions">
                <span class="actions-right">
                  <BusyButton cls="create-key" label={t("users.createKey")} run={make} />
                </span>
              </div>
            </div>
          </Foldable>
        </>
      )}
      <ul ref={ul} class="user-tokens">
        {error && <StateLine as="li" text={error} ok={false} cls="muted small" />}
        {list && !list.length && <li class="muted small">{t("users.tokensNone")}</li>}
        {(list || []).map((tk) => (
          <TokenRow key={tk.id} u={u} tk={tk} labels={labels} heirs={heirs.get(tk.id) || 0} run={run} stored={stored} marked={tk.kind === "api" && tk.id === marked} deviceKey={deviceKey} keeps={keeps && !listOnly}
            ends={ends} manages={manages} rekeys={rekeys} rekeyed={rekeyed} idBase={labelId} forms={forms} say={say} />
        ))}
      </ul>
    </div>
  );
}
