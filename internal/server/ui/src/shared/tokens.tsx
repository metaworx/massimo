// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/tokens.tsx
 *
 * A user's sessions and API keys, wherever they are drawn: in a user's
 * panel of System settings → Users and in My profile. Each with its
 * kind, its id, label, the key a session was made from, the key a key
 * was made by (made_by, AP KeyLife, D5-A), when and from where it was
 * last used, and Revoke, whose message names the keys that went with it;
 * of one's own user the token the
 * page is signed in with says "this device" and the key that session was
 * made of "its key", and Revoke on "this device" signs out; in the app the
 * key the phone keeps for the server (its status' key_id, shared/app.ts)
 * says "this device's key", in place of "its key" where both hold,
 * however the session was made (AP MobileApp, D65-A, D66-A); the label of
 * a new key with Create key, and the key just made, shown once: a Copy of
 * it with its icon, keyed by the key, copied by a click, Enter or Space on
 * it or by the icon, both named Copy the key and not by the key, so that
 * neither a screen reader nor the tooltip says it again (AP KeyLife,
 * D1-A). The list
 * is read when its place opens and again at every change of the caller's
 * counter while it is open, in the app once the app has revoked what the
 * last sign-in revokes (D67-A); the key just made is shown by the read
 * that follows its making and gone at the next, kept in this part's own
 * state alone. An API key the caller names is marked, its row tinted,
 * and the caller is told of every read drawn, with that row, to bring it
 * into view (My profile's key of its address). The key that is the
 * settings file's MASSIMO_API_TOKEN (from_settings in the list) says so
 * in place of Revoke, which the server refuses for it: it is changed or
 * removed in the file (AP MobileApp v1.4, D86-A). Under the idle limit
 * (AP KeyLife, Block 3) a key's line says when it ends unless used, that
 * it is kept while unused, or, ended, Ended and since when it was unused;
 * for a caller who may keep a key from the limit (keeps: who manages the
 * user, D7-A) Create key has the switch Keep while unused, and a key's
 * row Change…, a small form with that switch, Save and Cancel, on none of
 * an integration's keys nor the settings file's key. A key's end date (Block 4) is on its line, "ends …",
 * or, past it, Ended and when it ended; Create key has the field Ends,
 * empty for none, and for a caller who may move a key's end date (ends:
 * the key's user or who manages it, D4-A) a key's row has Change… with
 * that field and No end, on an integration's key too, the switch there
 * for who keeps alone, and never on the settings file's key; a date
 * half typed in Ends, which reads as
 * empty, makes no key and changes no end, the message line saying why.
 * New secret (Block 5), for the same callers, on a live API key's row,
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
 * A key may be held to addresses (AP KeyLife v1.3, D25-A, D44-A): Create
 * key's field Only from, addresses or ranges separated by commas or
 * spaces, empty for anywhere; a key's line "only from …"; and Change…'s
 * field Only from, emptied for anywhere, for the callers that move its
 * end date. Where Only from is filled, the switch Manages other users
 * without the password (Block 12, D26-A, D45-A), its line in the warn
 * tone, in Create key and Change…; a switched key's badge manages users.
 * Moved from System settings' users (AP UiParts, Block 13), its texts
 * the users.… keys both places use.
 */

import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Token, User } from "../api";
import { addressList, createKey, loadTokens, rekeyToken, revokeOwn, revokeToken, setTokenLife, type Run, type TokenLife } from "./account";
import { app, appKeyId, signInRevoked } from "./app";
import { Age, Badge } from "./badge";
import { hid } from "./cls";
import { Copy } from "./copy";
import { DateTime, type Draft, Field, FormFooter, Switch, TextField, useDraft } from "./field";
import { useHelp } from "./help";
import { useLang } from "./lang";
import { isMe, own } from "./me";
import { BusyButton, Question, useAsk, useBusy } from "./question";
import { session, stillSession } from "./session";
import { fmtWhen, isoOf, localOf } from "./time";

/**
 * KeyLife is an API key's line of its life (AP KeyLife, Blocks 3 and 4):
 * ended, the badge Ended with since when it was unused (idle) or when its
 * end came (expired); else when its end date comes, where it has one, and
 * kept while unused, or when it ends unless used where the idle limit
 * holds it and that comes before its end date; nothing for a session, nor
 * for the settings file's key, whose own line says where it comes from.
 */
function KeyLife({ tk }: { tk: Token }) {
  if (tk.kind !== "api" || tk.from_settings) return null;
  if (tk.ended) {
    const text = tk.ended === "idle" ? t("users.endedIdle", { date: fmtWhen(tk.last_used_at || tk.created_at) })
      : t("users.endedExpired", { date: tk.expires_at ? fmtWhen(tk.expires_at) : "?" });
    return (
      <>
        <Badge kind="bad" text={t("users.ended")} />
        <span class="muted small token-life">{text}</span>
      </>
    );
  }
  const end = tk.expires_at ? <span class="muted small token-end">{t("users.keyEnds", { date: fmtWhen(tk.expires_at) })}</span> : null;
  const first = !tk.expires_at || (!!tk.idle_ends_at && Date.parse(tk.idle_ends_at) < Date.parse(tk.expires_at));
  const idle = tk.idle_exempt ? <span class="muted small token-life">{t("users.idleKept")}</span>
    : tk.idle_ends_at && first ? <span class="muted small token-life">{t("users.idleEnds", { date: fmtWhen(tk.idle_ends_at) })}</span>
    : null;
  return end || idle ? <>{end}{idle}</> : null;
}

/**
 * OnlyFrom is an API key's line of the addresses it is held to (AP KeyLife
 * v1.3, D44-A), with the badge manages users where its switch is on
 * (D45-A); nothing for a key let in from anywhere.
 */
function OnlyFrom({ tk }: { tk: Token }) {
  if (tk.kind !== "api" || !tk.allowed_from?.length) return null;
  return (
    <>
      <span class="muted small token-from-line">{t("users.keyOnlyFrom", { list: tk.allowed_from.join(", ") })}</span>
      {tk.manages_users && <span class="token-manages"><Badge kind="warn" text={t("users.keyManagesBadge")} /></span>}
    </>
  );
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
 * KeyChange is Change… of an API key's life (AP KeyLife, Blocks 3 and
 * 4): where keeps, the switch Keep while unused, its draft against the
 * key's idle_exempt; where ends, the
 * field Ends, its draft against the key's end date, empty for none, and
 * No end, which empties it, where the caller manages the user or the key
 * has no end date, the field else taking no date after the key's end
 * (D10-A); Save, off until one is changed, which sends what changed by
 * PUT …/tokens/{id} (setTokenLife) and closes the form once it is taken,
 * and Cancel, which closes it; done closes it, giving the focus back to
 * Change…. The form's first control on takes the focus as it comes, in
 * its layout effect. id is the end field's, and the start of the
 * switch's line's. A date half typed reads as empty, as one emptied by
 * No end does, but is no choice of none: the form checks it itself
 * (halfTyped, the browser's check off), and Save then sends nothing, says
 * so through say and puts the focus back in the field.
 */
function KeyChange({ u, tk, run, done, stored, keeps, ends, manages, id, say }: {
  u: User;
  tk: Token;
  run: Run;
  done: () => void;
  stored: (now: Token) => void;
  keeps: boolean;
  ends: boolean;
  manages: boolean;
  id: string;
  say: (text: string, ok: boolean) => void;
}) {
  useLang();
  const keep = useDraft(!!tk.idle_exempt);
  const end = useDraft(localOf(tk.expires_at));
  const from = useDraft((tk.allowed_from || []).join(", "), sameList);
  const manage = useDraft(!!tk.manages_users);
  const endRef = useRef<HTMLInputElement>(null);
  const busy = useBusy();
  const form = useRef<HTMLFormElement>(null);
  // the form comes where Change… was pressed: the focus on its first control
  useLayoutEffect(() => {
    form.current?.querySelector<HTMLInputElement>("input:not([disabled])")?.focus();
  }, []);
  const changed = (keeps && keep.changed) || (ends && (end.changed || from.changed || manage.changed));
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (busy.busy) return;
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
    busy.run(() => setTokenLife(run, u.name, tk, life, stored)).then((ok) => {
      if (ok) done();
    });
  };
  // No end empties the field whole, a part typed there included, which the draft alone would leave
  const noEnd = () => {
    if (endRef.current) endRef.current.value = "";
    end.set("");
  };
  // who does not manage the user sets or shortens an end alone: no No end, no date after the key's end (D10-A)
  const loosens = manages || !tk.expires_at;
  return (
    <form ref={form} class="token-change" noValidate onSubmit={submit}>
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
      <FormFooter submit={t("action.save")} busy={busy.busy} off={!changed} cancel={done} />
    </form>
  );
}

/**
 * TokenRow is one session or key, with its id and Revoke; labels names a
 * session's key and a key's maker by the list's labels, else by its id;
 * marked tints it (token-marked). Of
 * one's own user, the token the page is signed in with says "this
 * device", the key that session was made of "its key"; in the app the key
 * the phone keeps, of the id deviceKey, says "this device's key" in its
 * place; Revoke on "this device" signs out. The settings file's key has
 * no Revoke, and says where it is changed in its place. A key's line
 * says its life (KeyLife); where keeps or ends, an API key's row has
 * Change… (KeyChange), with the switch where keeps and the end date where
 * ends, but the settings file's key, the key the page is signed in with
 * among them, which the password's ask lets change (AP KeyLife, D39-A);
 * Cancel and a Save taken give the focus back to Change…. manages goes to
 * the form (KeyChange). Where
 * rekeys, a live API key's row has New secret (AP KeyLife, Block 5),
 * which asks in place of the row's buttons (Question) and, at Yes, gives
 * the key a new secret (rekeyToken), handed to rekeyed with the key's
 * id, the focus back on New secret once the question goes; never on the
 * settings file's key, the key the page is signed in with, the key its
 * session was made from, nor, in the app, the key the phone keeps, which
 * would hold the old secret; nor, where the caller does not manage the
 * user, on a key kept while unused (D10-A). The question says that the
 * keys made with the key stay, heirs of them by number where the list
 * holds some (made_by), and that Revoke ends a key and the keys made
 * with it.
 * idBase is the start of the ids of its fields; say is the caller's
 * message line, for what Change… refuses itself.
 */
function TokenRow({ u, tk, labels, heirs, run, stored, marked, deviceKey, keeps, ends, manages, rekeys, rekeyed, idBase, say }: {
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
  say: (text: string, ok: boolean) => void;
}) {
  const [changing, setChanging] = useState(false);
  const ask = useAsk<HTMLButtonElement>();
  const changeRef = useRef<HTMLButtonElement>(null);
  const back = useRef(false);
  const kind = t("users.kind." + tk.kind);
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
  const renewable = rekeys && tk.kind === "api" && !tk.from_settings && !tk.ended && !held && !device && (manages || !tk.idle_exempt);
  const asking = renewable && ask.asking;
  const closed = () => {
    back.current = true;
    setChanging(false);
  };
  // the form closed: the focus back on Change…, in the drawing that shows it again
  useLayoutEffect(() => {
    if (!changing && back.current) {
      back.current = false;
      changeRef.current?.focus();
    }
  }, [changing]);
  return (
    <li data-id={String(tk.id)} class={cls}>
      <span class="flag mode token-kind">{kind}</span>
      <span class="muted small token-id">{t("users.tokenId", { id: tk.id })}</span>
      {tag && <Badge kind="ok" text={t(tag)} />}
      <span class="token-label">{tk.label || ""}</span>
      <span class={"muted small token-key" + hid(!tk.key_id)}>{tk.key_id ? t("users.fromKey", { label: labels.get(tk.key_id) || "#" + tk.key_id }) : ""}</span>
      <span class={"muted small token-maker" + hid(!tk.made_by)}>{tk.made_by ? t("users.madeBy", { label: labels.get(tk.made_by) || "#" + tk.made_by }) : ""}</span>
      <span class="muted small token-used">
        {tk.last_used_at ? <>{t("users.lastUsed", { from: tk.last_used_from || "?" }) + " "}<Age at={tk.last_used_at} plain /></> : t("users.neverUsed")}
      </span>
      <KeyLife tk={tk} />
      <OnlyFrom tk={tk} />
      {tk.from_settings
        ? <span class="muted small token-settings">{t("users.fromSettings")}</span>
        : (
          <span class={"token-buttons" + hid(asking)}>
            {changeable && (
              <button ref={changeRef} type="button" class={"change-key" + hid(changing)} aria-label={t("users.changeKeyLabel", { label: tk.label || kind })}
                onClick={() => setChanging(true)}>
                {t("users.changeKey")}
              </button>
            )}
            {renewable && (
              <button ref={ask.ref} type="button" class={"new-secret" + hid(changing)} aria-label={t("users.newSecretLabel", { label: tk.label || kind })}
                onClick={ask.ask}>
                {t("users.newSecret")}
              </button>
            )}
            <BusyButton cls="revoke-token" label={t("users.revoke")} aria={t("users.revokeLabel", { label: tk.label || kind })}
              run={() => (current ? revokeOwn(u.name, tk) : revokeToken(run, u.name, tk))} />
          </span>
        )}
      {asking && (
        <Question text={heirs ? t("users.newSecretAskHeirs", { label: tk.label || kind, n: heirs }) : t("users.newSecretAsk", { label: tk.label || kind })} yes={t("users.newSecret")} no={t("action.cancel")} onNo={() => ask.done()}
          boxRef={ask.box} onYes={async () => {
            let secret = "";
            if (await rekeyToken(run, u.name, tk, (key) => { secret = key; rekeyed(key, tk.id); })) rekeyed(secret, tk.id, true); // taken: shown at once
            ask.done();
          }} />
      )}
      {changeable && changing && <KeyChange u={u} tk={tk} run={run} stored={stored} keeps={keeps} ends={ends} manages={manages} id={idBase + "-end-" + tk.id} say={say} done={closed} />}
    </li>
  );
}

/** Shown is what the box of the key just made shows: the secret, and the id of the key given it as a new secret, null for a key just made. */
interface Shown {
  key: string;
  id: number | null;
}

/**
 * Tokens is the box of a user's sessions and keys, hidden where off;
 * open says that its place is shown (a user's panel open, My profile
 * read), and reads, the caller's counter of changes, asks for the list
 * again by its change; run sends a change through the caller's runner
 * and say tells its message line why nothing was sent; labelId is the
 * new key's field's id; help, where given, is the key of the group's
 * help, its button after Create key and its explanation at the box's
 * end (My profile's); marked, where given, is the id of the API key
 * whose row is tinted, a session of that id marking nothing; drawn, where
 * given, is told each time the list a read gave is drawn, with the row
 * marked or null (My profile's); listOnly lists them, each with its
 * Revoke, and offers no new key (an integration's user's); keeps says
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
 * by the read that follows, as a key just made is.
 */
export function Tokens({ u, off, open, reads, run, say, labelId, help, marked, drawn, listOnly, keeps = false, ends = false, manages = keeps }: {
  u: User;
  off: boolean;
  open: boolean;
  reads: number;
  run: Run;
  say: (text: string, ok: boolean) => void;
  labelId: string;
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
  // the key just made, or a key's new secret with the key's id (null for a key just made), shown by the read that follows alone
  const [shown, setShown] = useState<Shown | null>(null);
  const made = useRef<Shown | null>(null);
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
  }, [open, off, reads, u.name]);
  // the list a read gave drawn: the caller told, with the row marked, in the drawing's own turn
  // biome-ignore lint/correctness/useExhaustiveDependencies: a read drawn alone is told, by the list it gave; drawn is the caller's, read as it is then.
  useLayoutEffect(() => {
    if (list && drawn) drawn(ul.current?.querySelector<HTMLElement>("li.token-marked") || null);
  }, [list]);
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
    let key = "";
    if (await createKey(run, u.name, l, (k) => { key = k; made.current = k ? { key: k, id: null } : null; }, keeps && keep, isoOf(end), addressList(from), manage)) {
      setLabel("");
      setKeep(false);
      setEnd("");
      setFrom("");
      setManage(false);
      if (!key) return;
      // shown now, for where the caller's reload failed and no read follows; held again for the read that does follow, since a
      // read an earlier key asked for may have taken it from made meanwhile
      made.current = { key, id: null };
      setShown(made.current);
    }
  };
  return (
    <div class={"user-tokens-box" + hid(off)}>
      <span class="muted small">{t("users.tokens")}</span>
      <ul ref={ul} class="user-tokens">
        {error && <li class="muted small bad">{error}</li>}
        {list && !list.length && <li class="muted small">{t("users.tokensNone")}</li>}
        {(list || []).map((tk) => (
          <TokenRow key={tk.id} u={u} tk={tk} labels={labels} heirs={heirs.get(tk.id) || 0} run={run} stored={stored} marked={tk.kind === "api" && tk.id === marked} deviceKey={deviceKey} keeps={keeps && !listOnly}
            ends={ends} manages={manages} rekeys={rekeys} rekeyed={rekeyed} idBase={labelId} say={say} />
        ))}
      </ul>
      {!listOnly && (
        <>
          <div class={"user-key-box" + hid(!shown)}>
            <p class="small user-key-what">{shown && shown.id !== null ? t("users.newSecretShown", { id: shown.id }) : t("users.keyShown")}</p>
            <p><Copy key={shown ? shown.key : ""} text={shown ? shown.key : ""} name={t("users.keyCopy")} icon cls="mono user-key" /></p>
          </div>
          <TextField label={t("users.newKey")} id={labelId} name="label" maxLength={64} placeholder={t("users.keyLabel")} value={label} set={setLabel} />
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
              {help && helps.button}
            </span>
          </div>
          {help && helps.text}
        </>
      )}
    </div>
  );
}
