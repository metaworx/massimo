// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/identities.tsx
 *
 * A user's identities at the sign-in providers, wherever they are drawn:
 * in a user's panel of System settings → Users, the manager's, and in My
 * profile, one's own linked accounts. Each with its provider, its e-mail
 * or user id there, whether it is bound or waits for its first sign-in,
 * what the provider said of it and when, and, at the right end of its
 * first line, its menu ⋯ (AP Dropdowns v1.3, Block 11) with Remove, which
 * asks first (AP Dropdowns v1.0, N4); where the caller gives its forms
 * (Changes), Change… of the e-mail or user id while no sign-in used it, a
 * settings form kept by the identity (forms.ts) in a box that floats from
 * ⋯; where the caller gives a link (My profile's), Link {name} again for
 * a bound identity at an enabled provider; where it asks for it, Assign,
 * by an e-mail or by the user id at a provider; and what the caller draws
 * after the list (My profile's Link buttons). The list is read when its
 * place opens and again at every change of the caller's counter while it
 * is open. Moved from System settings' users (AP UiParts, Block 13), its
 * texts the users.… keys both places use. It reads no global of the web
 * page: whether a link may start here is the caller's (link).
 */

import type { ComponentChildren, RefObject } from "preact";
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Identity, LoginProvider, User } from "../api";
import { addIdentity, changeIdentity, loadIdentities, removeIdentity, type Run } from "./account";
import { Age, StateLine } from "./badge";
import { hid } from "./cls";
import { Dots } from "./dots";
import { FormFooter, Meanwhile, Select, Switch, TextField, useDraft } from "./field";
import { Float } from "./float";
import { focusForm, forgetForms, hasChanges, isSaving, useForm } from "./forms";
import { GroupTitle } from "./grouptitle";
import { useHelp } from "./help";
import { useLang } from "./lang";
import { MenuItem } from "./menu";
import { BusyButton, Question, useAsk, useBusy } from "./question";
import { cardHead, useHandover } from "./handover";
import { session, stillSession } from "./session";

/**
 * The change forms of a user's identities, as the caller keeps them: the
 * key of an identity's form (forms.ts), the key all of the user's are
 * under, what is kept per form (its form shown), forgetting that, and
 * how the form is brought into sight from anywhere (its page shown, its
 * card unfolded, its panel open).
 */
export interface Changes {
  key(id: number): string;
  under: string;
  ui(key: string): { changing: boolean };
  forget(key: string): void;
  show(key: string): void;
}

/** Details is what the provider said of the account at its last sign-in or link: its name and user name, its groups, and when. */
function Details({ i }: { i: Identity }) {
  const parts: string[] = [];
  if (i.name) parts.push(i.name);
  if (i.username && i.username !== i.name) parts.push(i.username);
  if (i.email && i.subject && i.subject !== i.username) parts.push(t("users.identityUserID", { id: i.subject }));
  if (i.groups?.length) parts.push(t("users.identityGroups", { groups: i.groups.join(", ") }));
  return (
    <span class="muted small identity-details">
      {parts.length > 0 && parts.join(" · ") + " · "}
      {i.last_used_at ? <>{t("users.identityLastUsed") + " "}<Age at={i.last_used_at} plain /></> : t("users.neverUsed")}
    </span>
  );
}

/**
 * Change is the form that changes an identity's e-mail, or its user id
 * where it has no e-mail, while no sign-in used it, in a box that floats
 * from the row's ⋯ (button; open while it shows): its draft kept by the
 * identity, Save by its state, Cancel back to the value stored and the box
 * closed, which gives the focus back to ⋯ (done). Whatever else closes
 * the box (onClose: a tap outside, Escape, a change of page) keeps what was
 * typed (AP Dropdowns v1.0, D7-C); while a save is sent nothing but a
 * sign-out closes it.
 */
function Change({ u, i, name, run, say, changes, button, label, open, onClose, done }: {
  label: string;
  u: User;
  i: Identity;
  name: string;
  run: Run;
  say: (text: string, ok: boolean) => void;
  changes: Changes;
  button: RefObject<HTMLElement | null>;
  open: boolean;
  onClose: () => void;
  done: () => void;
}) {
  useLang();
  const bySubject = !i.email;
  const key = changes.key(i.id);
  const form = useForm({
    key,
    name: { key: "users.identityFormName", args: { name, account: i.email || i.subject } },
    open: () => {
      changes.show(key);
      changes.ui(key).changing = true;
      focusForm(key);
    },
  });
  const account = useDraft(bySubject ? i.subject : i.email, (v) => v.trim(), form.place("account"));
  form.track(account.changed, [account]);
  const saving = form.look === "saving";
  const submit = (ev: Event) => {
    ev.preventDefault();
    const value = account.value.trim();
    if (!value) {
      say(t(bySubject ? "users.identitySubjectNeeded" : "users.identityEmailNeeded"), false);
      return;
    }
    // taken, the box closes
    form.save(() => changeIdentity(run, u.name, i, bySubject, value).then((ok) => {
      if (ok) done();
      return ok;
    }));
  };
  return (
    <Float button={button} open={open} onClose={onClose} held={saving} keep focus="input" cls="identity-change-box" label={label}>
      <form {...form.props} class="identity-change" onSubmit={submit}>
        <input type="text" name="account" class="field-control" autocomplete="off" spellcheck={false}
          aria-label={t(bySubject ? "users.identitySubject" : "users.identityEmail")} value={account.value} onInput={(ev) => account.set(ev.currentTarget.value)} />
        <FormFooter submit={t("action.save")} look={form.look} off={!account.changed} held={saving} cancel={() => {
          form.reset();
          done();
        }} />
      </form>
      <Meanwhile draft={account} />
    </Float>
  );
}

/**
 * Row is one of a user's identities (AP Dropdowns v1.3, Block 11): its
 * provider, its account and its state, with its menu ⋯ at the right end of
 * that line (Dots), and what the provider said of it. ⋯ holds, each where
 * offered: Change…, where the caller gives its forms, for one no sign-in
 * used yet, its form in a box that floats from ⋯ and closes by Cancel, a tap
 * outside or Escape; Link {name} again, where the caller gives link, the
 * identity is bound and its provider is enabled (providers), which turns ⋯
 * while the page goes to the provider; and Remove, last, which asks first,
 * under ⋯. While Change's save is sent, Remove is off and Change leaves its
 * box open. Cancel and a save give the focus back to ⋯; a row that goes
 * gives it to the next row's ⋯, else to the section's title (title).
 */
function Row({ u, i, name, providers, run, say, changes, link, title }: {
  u: User;
  i: Identity;
  name: string;
  providers: LoginProvider[];
  run: Run;
  say: (text: string, ok: boolean) => void;
  changes?: Changes;
  link?: (provider: string) => Promise<unknown>;
  title: RefObject<HTMLElement | null>;
}) {
  const key = changes ? changes.key(i.id) : "";
  const ui = changes ? changes.ui(key) : null;
  const li = useRef<HTMLLIElement>(null);
  const dots = useRef<HTMLElement | null>(null);
  const back = useRef(false);
  const remove = useAsk<HTMLElement>();
  // whether the address that stands on the account goes with it: on each time the question opens
  const [address, setAddress] = useState(true);
  const relink = useBusy();
  // the row's ⋯, which Change's box and Remove's question float from and give the focus back to
  const dotsAre = useCallback((el: HTMLElement | null) => {
    dots.current = remove.ref.current = el;
  }, [remove.ref]);
  useHandover(li, { fallback: () => [title.current] });
  const known = providers.find((p) => p.key === i.provider);
  const provider = known ? known.name : i.provider;
  const account = i.email || t("users.identityUserID", { id: i.subject });
  const changeable = !!ui && !i.last_used_at;
  const changing = changeable && !!ui?.changing;
  const saving = changeable && isSaving(key);
  const relinks = !!link && i.bound && !!known;
  const changeLabel = t("users.identityChangeLabel", { email: account, provider });
  // Cancel and a save give the focus back to ⋯
  useLayoutEffect(() => {
    if (!changing && back.current) {
      back.current = false;
      dots.current?.focus();
    }
  }, [changing]);
  return (
    <li ref={li} data-id={String(i.id)}>
      <div class="identity-head">
        <span class="identity-what">
          <span class="flag mode identity-provider">{provider}</span>
          <span class="identity-email">{account}</span>
          <span class="muted small identity-state">{t(i.bound ? "users.identityBound" : "users.identityWaiting")}</span>
        </span>
        <span class="identity-buttons">
          {/* before ⋯ in the page, so that ⋯'s list, on the same layer, lies over the box, which stays while it saves */}
          {changeable && changes && ui && (
            <Change u={u} i={i} name={name} run={run} say={say} changes={changes} button={dots} label={changeLabel} open={changing} onClose={() => { ui.changing = false; }}
              done={() => {
                back.current = true;
                ui.changing = false;
              }} />
          )}
          <Dots cls="identity-menu" summaryRef={dotsAre} label={t("users.identityMenuLabel", { email: account, provider })}
            busy={remove.sending.busy || saving || relink.busy}>
            {changeable && ui && (
              <MenuItem cls="change-identity" aria={changeLabel} label={t("users.identityChange")} disabled={remove.sending.busy}
                onClick={() => { ui.changing = true; }} />
            )}
            {relinks && link && (
              <MenuItem cls="link-again" data={{ provider: i.provider }} label={t("profile.linkAgain", { name: provider })} busy={relink.busy}
                disabled={remove.sending.busy || saving} onClick={() => void relink.run(() => link(i.provider))} />
            )}
            <MenuItem cls="remove-identity" aria={t("users.identityRemoveLabel", { email: account, provider })} label={t("users.identityRemove")}
              disabled={remove.sending.busy || saving} onClick={() => {
                setAddress(true);
                remove.ask();
              }} />
          </Dots>
          {remove.asking && (
            <Question ask={remove} kind="warning" text={t("users.identityRemoveAsk", { email: account, provider })} yes={t("users.identityRemove")}
              onYes={async () => {
                await removeIdentity(run, u.name, i, address);
                remove.done();
              }}>
              {!!i.addresses?.length && (
                <Switch name="remove_address" label={t("users.identityRemoveAddress", { address: i.addresses.join(", ") })} checked={address} disabled={remove.sending.busy} onChange={setAddress} />
              )}
              {!!i.addresses?.length && (
                <p class="small kept-address-waits">{t("users.keptAddressWaits")}</p>
              )}
            </Question>
          )}
        </span>
      </div>
      <Details i={i} />
    </li>
  );
}

/**
 * Assign is the choice of a provider, by e-mail or by the user id there,
 * and the account, with Assign; what is typed is the part's own.
 */
function Assign({ u, providers, run, say }: { u: User; providers: LoginProvider[]; run: Run; say: (text: string, ok: boolean) => void }) {
  const [chosen, setChosen] = useState("");
  const [kind, setKind] = useState("email");
  const [account, setAccount] = useState("");
  const provider = providers.some((p) => p.key === chosen) ? chosen : providers[0]?.key || "";
  const bySubject = kind === "subject";
  const id = (what: string) => "user-identity-" + what + "-" + u.name;
  return (
    <>
      <Select label={t("users.identityProvider")} id={id("provider")} name="provider" wide options={providers.map((p) => [p.key, p.name])} value={provider} onChange={setChosen} />
      <Select label={t("users.identityKind")} id={id("kind")} name="kind" wide options={[["email", t("users.identityByEmail")], ["subject", t("users.identityBySubject")]]}
        value={kind} onChange={setKind} />
      <TextField label={t(bySubject ? "users.identitySubject" : "users.identityEmail")} id={id("account")} name="account" type={bySubject ? "text" : "email"}
        value={account} set={setAccount} />
      <div class="actions">
        <span class="actions-right">
          <BusyButton cls="add-identity" label={t("users.identityAdd")} run={async () => {
            const value = account.trim();
            if (!value) {
              say(t(bySubject ? "users.identitySubjectNeeded" : "users.identityEmailNeeded"), false);
              return;
            }
            if (await addIdentity(run, u.name, provider, bySubject, value)) setAccount("");
          }} />
        </span>
      </div>
    </>
  );
}

/**
 * Identities is the box of a user's identities, hidden where off; open
 * says that its place is shown, reads, the caller's counter of changes,
 * asks for the list again by its change; providers are the enabled ones,
 * by whose names the rows name theirs; run and say are the caller's
 * runner and message line. title and none are the texts of its heading
 * and of an empty list, end what stands at the right end of the heading's
 * row (a ⋯, an ⓘ; AP Dropdowns v1.3, Block 8), cls a class beside
 * user-identities-box; help, where given, is the key of the group's help:
 * its button stands at the right end of the title's row, always, in place
 * of end, and its explanation under the title (My profile's; AP Dropdowns
 * v1.3, Block 11, which an end alone cannot give, as the text is not in
 * the heading's row); changes gives the rows Change… (the manager's), link
 * Link {name} again (My profile's, which starts the link at a provider;
 * none in the app), assign adds Assign under the list, after draws what
 * follows the list once it is read, and quiet draws nothing while the list
 * read is empty and the caller offers nothing after it (offer: My
 * profile's Link buttons, none in the app, where the rows are still named
 * from every provider). With changes, the forms of identities a read no
 * longer gives, or that a sign-in made unchangeable, are forgotten with
 * what they hold, and so are all of them where the box goes off; closed,
 * the box reads only where one of them holds a draft.
 */
export function Identities({ u, off, open, reads, providers, run, say, title, end, none, cls, help, changes, link, assign, after, quiet, offer }: {
  u: User;
  off: boolean;
  open: boolean;
  reads: number;
  providers: LoginProvider[];
  run: Run;
  say: (text: string, ok: boolean) => void;
  title: string;
  end?: ComponentChildren;
  none: string;
  cls?: string;
  help?: string;
  changes?: Changes;
  link?: (provider: string) => Promise<unknown>;
  assign?: boolean;
  after?: (list: Identity[]) => ComponentChildren;
  quiet?: boolean;
  offer?: boolean;
}) {
  useLang();
  const helps = useHelp(help || "", title);
  const heading = useRef<HTMLHeadingElement>(null);
  const home = useRef<HTMLElement | null>(null);
  const [list, setList] = useState<Identity[] | null>(null);
  const [error, setError] = useState("");
  const shown = useRef<Identity[]>([]);
  // read when its place opens and at every change of the caller's counter while it is open
  // biome-ignore lint/correctness/useExhaustiveDependencies: reads is the caller's change counter, which asks for the read again by its change alone; changes is the caller's, the same for the box's life.
  useEffect(() => {
    if (off) {
      if (!changes) return;
      // the box off (no provider enabled any more): what its change forms held goes, as their identities may be gone
      forgetForms(changes.under);
      for (const was of shown.current) changes.forget(changes.key(was.id));
      shown.current = [];
      return;
    }
    // closed, it reads again only where one of its change forms holds a draft, so that a gone identity's form is forgotten
    if (!open && !(changes && hasChanges(changes.under))) return;
    let stale = false;
    const n = session();
    loadIdentities(u.name).then((l) => {
      if (stale || !stillSession(n)) return;
      if (changes) {
        for (const was of shown.current) {
          if (l.some((x) => x.id === was.id && !x.last_used_at)) continue;
          const key = changes.key(was.id);
          forgetForms(key);
          changes.forget(key);
        }
      }
      shown.current = l;
      setList(l);
      setError("");
    }, (e: Error) => {
      if (stale || !stillSession(n)) return;
      setList(null);
      setError(e.message);
    });
    return () => {
      stale = true;
    };
  }, [open, off, reads, u.name]);
  const bare = quiet && !error && (!list || (!list.length && !offer));
  // where a row's focus goes as the row leaves: the title, or, where the box draws nothing at all once its list is empty (the title is
  // removed after the rows' cleanups, so it is still in the page as they run), the card's head, which stays
  home.current = bare ? cardHead(heading.current) : heading.current;
  if (bare) return null;
  const name = u.display || u.display_name || u.name;
  return (
    <div class={"user-identities-box" + (cls ? " " + cls : "") + hid(off)}>
      <GroupTitle title={title} end={help ? helps.button : end} titleRef={heading} />
      {help && helps.text}
      <ul class="user-identities">
        {error && <StateLine as="li" text={error} ok={false} cls="muted small" />}
        {list && !list.length && <li class="muted small">{none}</li>}
        {(list || []).map((i) => <Row key={i.id} u={u} i={i} name={name} providers={providers} run={run} say={say} changes={changes} link={link} title={home} />)}
      </ul>
      {assign && !off && <Assign u={u} providers={providers} run={run} say={say} />}
      {list && after && after(list)}
    </div>
  );
}
