// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/admin/Invite.tsx
 *
 * The maker's side of an invitation (AP Apartments v1.6, Block 15): the form
 * of Invite a guest… in System settings → Users (POST /api/v1/invitations),
 * and the card that shows what was made, which New one-time code… shows too.
 * The one-time code, and the links and the QR code that hold it, are in the
 * card's own state alone, for as long as it shows them: never in the page's
 * address, its storage, a log line or a request. A mail link holds the link
 * the maker chooses to send, which the card says holds the code.
 */

import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Apartment, InvitationCreate, InvitationLinks, InvitationMade, User } from "../api";
import { ResultLine } from "../shared/badge";
import { Copy } from "../shared/copy";
import { DateTime, Field, halfTyped, Select, Switch, TextField } from "../shared/field";
import { useLook } from "../shared/look";
import { me, scopeOf } from "../shared/me";
import { isPrivateHost } from "../shared/private";
import { busyProps, useBusy } from "../shared/question";
import { session, stillSession } from "../shared/session";
import { NewCode } from "../shared/setupcode";
import { DEFAULT_END, DEFAULT_START, nowIn, stampOf, When } from "../shared/stamp";
import { fmtShortTime, isoOf } from "../shared/time";
import { UserNameField, useNameCheck, userNamesRefusal } from "../shared/username";
import { invite } from "./sendUsers";

/** What the card shows: an invitation's answer, or a guest's new code's. */
export interface Invited {
  state: InvitationMade["state"] | "newcode";
  /** The one-time code, absent for a guest that signs in already. */
  code?: string;
  until?: string;
  links: InvitationLinks;
  user: User;
  /** One of its stays is over. */
  past: boolean;
}

/** The text of what was done, by the state. */
const STATE_TEXT: Record<Invited["state"], string> = { made: "invite.made", renewed: "invite.renewed", existing: "invite.existing", newcode: "invite.newCode" };

/** The code's lives offered, in seconds: the server takes an hour to 30 days, and ends a code with its account. */
const DAY = 86400;
const WEEK = 7 * DAY;
const MONTH = 30 * DAY;

/** privateAddress says whether the address of the invitation's link is on the home network. */
function privateAddress(url: string | undefined): boolean {
  if (!url) return false;
  try {
    return isPrivateHost(new URL(url).hostname);
  } catch {
    return false;
  }
}

/** mailOf is a mail to nobody yet that holds the link. */
function mailOf(link: string): string {
  return "mailto:?subject=" + encodeURIComponent(t("invite.mailSubject")) + "&body=" + encodeURIComponent(link);
}

/** LinkRow is one link of an invitation, with its copy and its mail. */
function LinkRow({ kind, label, link }: { kind: "app" | "web"; label: string; link: string }) {
  return (
    <div class="invite-link" data-kind={kind}>
      <span class="invite-link-name">{label}</span>
      <Copy text={link} label={label} icon cls="mono small invite-url" />
      <a class="invite-mail" href={mailOf(link)}>{t("invite.mail")}</a>
    </div>
  );
}

/**
 * InviteCard says what became of the user name, warns of what would keep the
 * guest out, and shows the links with their QR code. Link without the code
 * shows the links that hold the name alone and the code beside them, with its
 * own Copy; the QR code, which holds the code, goes then. Without a link it
 * shows name and code alone. The code's end is said wherever there is a code.
 * done closes it, and the code with it.
 */
export function InviteCard({ name, got, done }: { name: string; got: Invited; done: () => void }) {
  useLook();
  const [bare, setBare] = useState(false);
  const top = useRef<HTMLParagraphElement>(null);
  useLayoutEffect(() => {
    top.current?.focus();
  }, []);
  const l = got.links;
  const existing = got.state === "existing"; // no code, the bare links alone
  const without = existing || bare;
  const app = without ? l.link_bare : l.link;
  const web = without ? l.direct_bare : l.direct;
  const canBare = !!got.code && !!(l.link || l.direct) && !!(l.link_bare || l.direct_bare);
  const showCode = !!got.code && (bare || (!l.link && !l.direct));
  const qr = bare ? undefined : l.qr;
  const ended = !!got.user.expires_at && Date.parse(got.user.expires_at) <= Date.now();
  const warnings = [
    got.user.disabled && "invite.disabled",
    ended && "invite.ended",
    got.past && "invite.pastStay",
    privateAddress(l.direct_bare) && "invite.private",
    l.direct_own_ca && "invite.ownCa",
  ].filter((k): k is string => !!k);
  return (
    <div class="invite-card" data-state={got.state}>
      <p ref={top} tabIndex={-1} class="invite-state">{t(STATE_TEXT[got.state], { name })}</p>
      {warnings.map((k) => <p key={k} class="notice small invite-warning" data-warning={k.slice(k.indexOf(".") + 1)} role="note">{t(k, { name })}</p>)}
      {canBare && <Switch cls="invite-bare" label={t("invite.bare")} checked={bare} onChange={setBare} />}
      {qr && <img class="app-link-qr invite-qr" src={qr} alt={t("invite.qrAlt")} />}
      {app && <LinkRow kind="app" label={t("invite.appLink")} link={app} />}
      {web && <LinkRow kind="web" label={t("invite.webLink")} link={web} />}
      {got.code && (app || web) && (
        <p class="muted small invite-hint">{t(bare ? "invite.codeApart" : "invite.withCode", { name })}</p>
      )}
      {got.code && got.until && !showCode && <p class="muted small invite-until">{t("code.until", { date: fmtShortTime(Date.parse(got.until)) })}</p>}
      {showCode ? (
        <NewCode code={got.code!} until={got.until} text={t("invite.codeText", { name })} done={done} quiet />
      ) : (
        <div class="actions">
          <span class="actions-right">
            <button type="button" class="primary invite-done" onClick={done}>{t("invite.done")}</button>
          </span>
        </div>
      )}
    </div>
  );
}

/** An apartment the form offers: its uid, its name and the zone its dates are read in. */
interface Offered {
  uid: string;
  key: string;
  name: string;
  zone: string;
}

/** What a chosen apartment's fields hold; on undefined is chosen where it is the only one. */
interface Row {
  on?: boolean;
  startDate: string;
  startTime: string;
  endDate: string;
  endTime: string;
}

const EMPTY_ROW: Row = { startDate: "", startTime: DEFAULT_START, endDate: "", endTime: DEFAULT_END };

/** Where a refusal is said: at a field, at an apartment's row (its uid), or above the buttons. */
interface Refusal {
  at: "name" | "display" | "expires" | "life" | "role" | "apartments" | "form" | { row: string };
  text: string;
}

/**
 * useApartments is what the maker may invite into: a scoped maker's own
 * current apartments (me.scope), else every apartment (GET
 * /api/v1/apartments); null until read, failed says why it could not be.
 */
function useApartments(): { list: Offered[] | null; failed: string } {
  const own = scopeOf();
  const [all, setAll] = useState<Offered[] | null>(null);
  const [failed, setFailed] = useState("");
  const scoped = own !== null;
  useEffect(() => {
    if (scoped) return;
    const n = session();
    api<Apartment[] | null>("GET", "api/v1/apartments").then(
      (list) => {
        if (stillSession(n)) setAll((list || []).map((a) => ({ uid: a.uid, key: a.key, name: a.name || a.key, zone: a.time_zone })));
      },
      (e: Error) => {
        if (stillSession(n)) setFailed(e.message);
      },
    );
  }, [scoped]);
  if (own) return { list: own.map((a) => ({ uid: a.uid, key: a.key, name: a.name || a.key, zone: a.time_zone })), failed: "" };
  return { list: all, failed };
}

/**
 * InviteForm asks who to invite and where to, then shows the card of what was
 * made (InviteCard). A name that exists is the server's to judge: a guest
 * that never signed in gets a new code, one that signs in the stays alone, so
 * the name is checked against the rule alone, never the names in use. A
 * refusal is said at the field or the apartment it is about, read by its
 * code.
 */
export function InviteForm({ done }: { done: () => void }) {
  useLook();
  const roles = me.value?.guest_roles || [];
  const { list, failed } = useApartments();
  const [name, setName] = useState("");
  const [display, setDisplay] = useState("");
  const [chosenRole, setRole] = useState("guest");
  const role = roles.some((r) => r.key === chosenRole) ? chosenRole : roles[0]?.key || "";
  const [life, setLife] = useState(String(WEEK));
  const [ends, setEnds] = useState("");
  const [rows, setRows] = useState<Record<string, Row>>({});
  const [refused, setRefused] = useState<Refusal | null>(null);
  const [made, setMade] = useState<{ name: string; got: Invited } | null>(null);
  const create = useBusy();
  const nameRef = useRef<HTMLInputElement>(null);
  const nc = useNameCheck(() => [], true);
  const cancel = (
    <button type="button" class="form-cancel" disabled={create.busy} onClick={done}>{t("action.cancel")}</button>
  );
  if (made) return <div class="panel user-invited"><InviteCard name={made.name} got={made.got} done={done} /></div>;
  if (!roles.length) return (
    <div class="panel user-invite">
      <p class="muted invite-none">{t("users.noGuestRole")}</p>
      <div class="actions"><span class="actions-right">{cancel}</span></div>
    </div>
  );
  const rowOf = (a: Offered): Row => rows[a.uid] || EMPTY_ROW;
  const isOn = (a: Offered) => rowOf(a).on ?? list?.length === 1;
  const change = (a: Offered, part: Partial<Row>) => {
    setRows((was) => ({ ...was, [a.uid]: { ...(was[a.uid] || EMPTY_ROW), ...part } }));
    setRefused(null);
  };
  const end = Date.parse(isoOf(ends) || "");
  // "until the account ends" is a life of 30 days, which the server cuts at the account's end: offered only where that is within them
  const untilEnd = end > Date.now() && end - Date.now() <= MONTH * 1000;
  const lives: [string, string][] = [[String(DAY), t("invite.day")], [String(WEEK), t("invite.week")], [String(MONTH), t("invite.month")]];
  if (untilEnd) lives.push(["end", t("invite.untilEnd")]);
  const chosenLife = lives.some(([v]) => v === life) ? life : String(WEEK);

  /** say puts a refusal where it belongs and the focus there. */
  const say = (at: Refusal["at"], text: string) => {
    setRefused({ at, text });
    const fields = { display: "invite-display_name", expires: "invite-expires", life: "invite-life", role: "invite-role" } as const;
    // a refusal at no field of its own puts the focus on the first one it is about
    if (typeof at === "object") document.getElementById("invite-from-" + at.row + "-date")?.focus();
    else if (at === "apartments") document.querySelector<HTMLInputElement>(".invite-apartment-on input")?.focus();
    else if (at === "name" || at === "form") nameRef.current?.focus();
    else document.getElementById(fields[at])?.focus();
  };

  /** refuse reads the server's refusal by its code; chosen are the apartments as sent. */
  const refuse = (e: Error & { code?: string; params?: Record<string, unknown> | null }, chosen: Offered[]) => {
    const code = e.code || "";
    const rowAt = (i: number) => (chosen[i] ? { row: chosen[i].uid } : "form");
    if (userNamesRefusal(e) || code === "user_name_bad" || code === "user_exists" || code === "invitation_not_guest" || code === "integration_user_unscoped") {
      say("name", e.message); // a line of its own: the field's check, at its leaving, would take the server's words away
    } else if (code === "user_display_name_long") say("display", e.message);
    else if (code === "code_life_bad") say("life", e.message);
    else if (code === "invitation_role_not_guest" || code.startsWith("role_") || code.startsWith("capability_required_to_")) say("role", e.message);
    else if (code === "stay_local_bad") {
      const m = /^apartments\[(\d+)\]/.exec(String(e.params?.field || ""));
      say(rowAt(m ? Number(m[1]) : -1), e.message);
    } else if (code === "stay_overlap" || code === "apartment_unknown") {
      const ref = e.params?.apartment;
      const a = chosen.find((c) => c.key === ref || c.uid === ref);
      say(a ? { row: a.uid } : "form", e.message);
    } else if (code === "stay_outside_yours") say(chosen.length === 1 ? { row: chosen[0].uid } : "apartments", e.message);
    else {
      // a stay the store refuses has no code, and names its entry in its words
      const m = /apartments\[(\d+)\]:?\s*/.exec(e.message);
      if (m) say(rowAt(Number(m[1])), e.message.replace(m[0], ""));
      else say("form", e.message);
    }
  };

  const submit = (ev: Event) => {
    ev.preventDefault();
    if (create.busy) return;
    setRefused(null);
    if (!nc.check(name) || !name.trim()) {
      if (!name) nc.say(t("users.nameBad"));
      nameRef.current?.focus();
      return;
    }
    // a date half typed reads as empty: it makes no guest, rather than one without an end
    if (halfTyped(document.getElementById("invite-expires") as HTMLInputElement | null)) {
      say("expires", t("users.endBad"));
      return;
    }
    const chosen = (list || []).filter(isOn);
    if (!chosen.length) {
      say("apartments", t("invite.chooseApartment"));
      return;
    }
    const apartments: InvitationCreate["apartments"] = [];
    for (const a of chosen) {
      const r = rowOf(a);
      const el = (id: string) => document.getElementById(id) as HTMLInputElement | null;
      const entry: InvitationCreate["apartments"][number] = { key: a.uid };
      for (const [key, field, date, time, label] of [["starts_local", "invite-from-", r.startDate, r.startTime, "apartments.stayFrom"], ["ends_local", "invite-to-", r.endDate, r.endTime, "apartments.stayTo"]] as const) {
        const id = field + a.uid;
        const got = stampOf(date, time, el(id + "-date"), el(id + "-time"));
        if ("bad" in got) {
          setRefused({ at: { row: a.uid }, text: t("apartments.stayDateBad", { what: t(label) }) });
          got.bad?.focus();
          return;
        }
        entry[key] = got.local;
      }
      // what the store refuses with no code, said at the row before it is sent
      const wrong = entry.starts_local && entry.ends_local && entry.starts_local >= entry.ends_local ? "invite.endBeforeStart"
        : entry.ends_local && entry.ends_local <= nowIn(a.zone) ? "invite.endPast" : "";
      if (wrong) {
        say({ row: a.uid }, t(wrong));
        return;
      }
      apartments.push(entry);
    }
    const body: InvitationCreate = { name: name.trim(), role, life: chosenLife === "end" ? MONTH : Number(chosenLife), apartments };
    if (display.trim()) body.display_name = display.trim();
    const until = isoOf(ends);
    if (until) body.expires_at = until;
    const n = session();
    void create.run(async () => {
      try {
        const got = await invite(body);
        if (!stillSession(n)) return;
        setMade({
          name: got.user.name,
          got: { state: got.state, code: got.setup_code, until: got.setup_code_expires_at, links: got, user: got.user, past: got.stays.some((s) => s.state === "past") },
        });
      } catch (e) {
        if (stillSession(n)) refuse(e as Error, chosen);
      }
    });
  };

  const line = (at: Refusal["at"], id: string) => {
    const mine = refused && (typeof at === "object" ? typeof refused.at === "object" && refused.at.row === at.row : refused.at === at);
    return <ResultLine id={id} cls="small cubes-msg invite-refused" role="alert" res={mine ? { text: refused!.text, ok: false, state: true } : null} />;
  };
  const browserZone = Intl.DateTimeFormat().resolvedOptions().timeZone || "";
  return (
    <form class="panel user-invite" noValidate onSubmit={submit}>
      <p class="invite-title">{t("invite.title")}</p>
      <UserNameField label={t("users.name")} id="invite-name" msgId="invite-name-msg" value={name} set={(v) => {
        setName(v);
        setRefused(null);
      }} nc={nc} name="name" autocomplete="off"
        placeholder={t("users.nameHint")} inputRef={nameRef} />
      {line("name", "invite-refused-name")}
      <p class="muted small invite-hint">{t("invite.nameHint")}</p>
      <TextField label={t("users.displayName")} id="invite-display_name" name="display_name" maxLength={64} value={display} set={setDisplay} />
      {line("display", "invite-display-msg")}
      <Select label={t("users.role")} id="invite-role" name="role" wide options={roles.map((r): [string, string] => [r.key, roleLabel(r.key, r.name)])} value={role} onChange={setRole} />
      {line("role", "invite-role-msg")}
      <Field label={t("users.expires")} id="invite-expires" wide hint={t("users.expiresHint")}>
        <DateTime id="invite-expires" cls="field-control" step={60} value={ends} set={(v) => {
          setEnds(v);
          setRefused(null);
        }} />
      </Field>
      {line("expires", "invite-expires-msg")}
      <Select label={t("invite.life")} id="invite-life" name="life" wide options={lives} value={chosenLife} onChange={setLife} />
      {line("life", "invite-life-msg")}
      <h4>{t("invite.apartments")}</h4>
      {failed && <p class="notice small invite-failed" role="status">{t("apartments.loadFailed", { error: failed })}</p>}
      {list && !list.length && <p class="muted small invite-no-apartment">{t(scopeOf() ? "invite.noOwnApartment" : "invite.noApartment")}</p>}
      {(list || []).map((a) => {
        const r = rowOf(a);
        const on = isOn(a);
        return (
          <div class="invite-apartment" key={a.uid} data-key={a.key}>
            <Switch cls="invite-apartment-on" label={a.name} checked={on} onChange={(v) => change(a, { on: v })} />
            {on && (
              <div class="invite-dates" role="group" aria-label={a.name}>
                <When what={t("apartments.stayFrom")} id={"invite-from-" + a.uid} date={r.startDate} time={r.startTime}
                  setDate={(v) => change(a, { startDate: v })} setTime={(v) => change(a, { startTime: v })} />
                <When what={t("apartments.stayTo")} id={"invite-to-" + a.uid} date={r.endDate} time={r.endTime}
                  setDate={(v) => change(a, { endDate: v })} setTime={(v) => change(a, { endTime: v })} />
                {a.zone !== browserZone && <p class="muted small stay-zone">{t("apartments.stayZone", { zone: a.zone })}</p>}
              </div>
            )}
            {line({ row: a.uid }, "invite-row-" + a.uid)}
          </div>
        );
      })}
      {!!list?.length && <p class="muted small invite-hint">{t("apartments.stayWhenHint")}</p>}
      {line("apartments", "invite-apartments-msg")}
      {line("form", "invite-msg")}
      <div class="actions">
        <span class="actions-right">
          {cancel}
          <button type="submit" {...busyProps("primary invite-create", create.busy, !list?.length)}>{t("invite.create")}</button>
        </span>
      </div>
    </form>
  );
}
