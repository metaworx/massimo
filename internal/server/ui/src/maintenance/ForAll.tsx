// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/maintenance/ForAll.tsx
 *
 * Maintenance → Maintenance, an owner's part "For all users" (AP
 * IncidentTools v1.3, Block 7, D10-A, D12-A; docs/ui.md): end all
 * sessions and remove all passwords, each sparing who presses, and confirm
 * all addresses again (Block 9, D13-A), which spares nobody. It is there
 * for an owner's own sign-in, the maintenance session among them, not for
 * a key and not on a server without users. Nothing is read until a row is
 * used: the counts are read then and stand in the question, and the server
 * asks for the password. Remove all passwords takes the new password of
 * who presses first, and who of the others may reset theirs by mail
 * afterwards (Block 13, D11-A): the usual cut-off, a date or none; the
 * question says how many accounts that admits. The other owners' one-time
 * codes it answers are shown
 * until "I have kept them" or a sign-out, and live in this page alone,
 * never in its storage.
 */

import { signal } from "@preact/signals";
import { useRef, useState } from "preact/hooks";
import type { Invalidated, InvalidationPlan } from "../api";
import { ResultLine } from "../shared/badge";
import { Copy } from "../shared/copy";
import { me, ownerOf } from "../shared/me";
import { NewPassword, newPasswordProblem, useListWait } from "../shared/password";
import { busyProps, Question, useAsk } from "../shared/question";
import { session, stillSession } from "../shared/session";
import { fmtDate, fmtShortTime } from "../shared/time";

/** The other owners' one-time codes just answered, none for no list. */
const codes = signal<Invalidated["owners"]>([]);

/** forgetForAll forgets the codes, at a sign-out. */
export function forgetForAll(): void {
  codes.value = [];
}

type Said = { text: string; ok: boolean } | null;

/** planOf reads what a step would end, with the choice of it in query. */
function planOf(step: InvalidationPlan["step"], query: string): Promise<InvalidationPlan> {
  return api<InvalidationPlan>("GET", "api/v1/auth/invalidation?step=" + step + query);
}

/** Who may reset a password by mail after all were removed: the usual cut-off, a date or none. */
type Reset = { kind: "usual" | "before" | "off"; date: string };

/** resetFields are the choice as the request's fields. */
function resetFields(reset: Reset): { addresses_before?: string; no_reset_by_mail?: boolean } {
  if (reset.kind === "before") return { addresses_before: reset.date };
  return reset.kind === "off" ? { no_reset_by_mail: true } : {};
}

/** resetQuery is the choice as the plan's parameters. */
function resetQuery(reset: Reset): string {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(resetFields(reset))) q.set(k, String(v));
  return q.size ? "&" + q.toString() : "";
}

/** resetAsked is what the question says of the choice and of who it admits. */
function resetAsked(reset: Reset, plan: InvalidationPlan): string {
  const choice = reset.kind === "before" ? t("forAll.resetBefore") + " " + reset.date
    : t(reset.kind === "off" ? "forAll.resetOff" : "forAll.resetUsual");
  return t("forAll.resetAsk", { choice, admitted: plan.reset_admitted ?? 0 }) + (plan.reset_on ? "" : " " + t("forAll.resetNotOn"));
}

/** setBackSaid is how many addresses the step sets back to be confirmed again, and since when. */
function setBackSaid(got: { addresses_set_back?: number; addresses_set_back_from?: string }): string {
  return t("forAll.setBack", { date: fmtDate(got.addresses_set_back_from ?? ""), count: got.addresses_set_back ?? 0 });
}

/**
 * useStep is one row's question: open reads the plan and asks with it, run
 * sends the step and says how it went. The row's button is off meanwhile.
 */
function useStep(step: InvalidationPlan["step"], query = "") {
  const asking = useAsk<HTMLButtonElement>();
  const [plan, setPlan] = useState<InvalidationPlan | null>(null);
  const [said, setSaid] = useState<Said>(null);
  const [reading, setReading] = useState(false);
  const fail = (e: unknown) => setSaid({ text: (e as Error).message, ok: false });
  const open = async () => {
    const n = session();
    setSaid(null);
    setReading(true);
    try {
      const read = await planOf(step, query);
      if (!stillSession(n)) return;
      setPlan(read);
      asking.ask();
    } catch (e) {
      if (stillSession(n)) fail(e);
    } finally {
      setReading(false);
    }
  };
  const run = async (send: () => Promise<Invalidated>, done: (got: Invalidated) => string) => {
    const n = session();
    try {
      const got = await send();
      if (!stillSession(n)) return false;
      setSaid({ text: done(got), ok: true });
      asking.done();
      return true;
    } catch (e) {
      if (!stillSession(n)) return false;
      fail(e);
      asking.done();
      return false;
    }
  };
  return { asking, plan, said, setSaid, busy: reading || asking.sending.busy, open, run };
}

/** EndSessions is the row that ends every session but this one. */
function EndSessions() {
  const step = useStep("sessions");
  const { asking, plan } = step;
  return (
    <div class="action-row end-sessions">
      <div>
        <p class="action-title">{t("forAll.sessionsTitle")}</p>
        <p class="muted small">{t("forAll.sessionsText")}</p>
        <ResultLine id="end-sessions-msg" cls="small cubes-msg" role="status" res={step.said} />
      </div>
      <div class="actions">
        <button ref={asking.ref} type="button" id="end-sessions" {...busyProps("", step.busy)} onClick={step.open}>{t("forAll.sessionsButton")}</button>
        {asking.asking && plan && (
          <Question ask={asking} kind="warning" text={t("forAll.sessionsAsk", { sessions: plan.sessions, subscriptions: plan.subscriptions })}
            yes={t("forAll.sessionsTitle")}
            onYes={async () => {
              await step.run(() => api<Invalidated>("POST", "api/v1/auth/end-sessions", {}), (got) => t("forAll.sessionsDone", { sessions: got.sessions }));
            }} />
        )}
      </div>
    </div>
  );
}

/** NewOwnPassword is the fields of the new password of who presses, and what sends them. */
function NewOwnPassword({ name, display, step, reset, setReset, close }: {
  name: string; display: string; step: ReturnType<typeof useStep>; reset: Reset; setReset: (r: Reset) => void; close: () => void;
}) {
  const [password, setPassword] = useState("");
  const [again, setAgain] = useState("");
  const [refused, setRefused] = useState(0);
  const newRef = useRef<HTMLInputElement>(null);
  const againRef = useRef<HTMLInputElement>(null);
  const listWait = useListWait();
  const context = () => [name, display];
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (step.busy) return;
    const refuses = () => {
      step.setSaid(null);
      if (reset.kind === "before" && !reset.date) {
        step.setSaid({ text: t("forAll.resetNoDate"), ok: false });
        return true;
      }
      const problem = newPasswordProblem(password, again, context());
      if (!problem) return false;
      if (problem.rule) {
        setRefused((r) => r + 1);
        newRef.current?.focus();
      } else if (problem.again) againRef.current?.focus();
      else step.setSaid({ text: problem.text, ok: false });
      return true;
    };
    if (listWait.stops(ev, () => newRef.current?.value || "", refuses)) return;
    step.open();
  };
  const { asking, plan } = step;
  const send = async () => api<Invalidated>("POST", "api/v1/auth/remove-passwords", { ...await registerPassword(name, password), ...resetFields(reset) });
  const done = (got: Invalidated) => t("forAll.passwordsDone", { passwords: got.passwords, sessions: got.sessions }) + " " +
    t("forAll.resetDone", { admitted: got.reset_admitted ?? 0 }) + " " + setBackSaid(got);
  const choice = (kind: Reset["kind"], label: string) => (
    <label>
      <input type="radio" name="for-all-reset" value={kind} checked={reset.kind === kind} disabled={asking.asking || step.busy}
        onChange={() => setReset({ ...reset, kind })} /> <span>{label}</span>
    </label>
  );
  return (
    <>
      <form id="remove-passwords-form" onSubmit={submit} novalidate>
        <p class="small">{t("forAll.newPasswordHint")}</p>
        <input type="text" name="username" autocomplete="username" class="hidden" value={name} readOnly tabIndex={-1} />
        <NewPassword ids={["for-all-new", "for-all-again"]} names={["password", "again"]} label={t("users.password")}
          value={password} set={setPassword} again={again} setAgain={setAgain} inputRef={newRef} againRef={againRef} context={context}
          refused={refused} suggest />
        {listWait.question}
        <p class="small" id="for-all-reset-title">{t("forAll.resetTitle")}</p>
        <div class="checks for-all-reset" role="radiogroup" aria-labelledby="for-all-reset-title">
          {choice("usual", t("forAll.resetUsual"))}
          {choice("before", t("forAll.resetBefore"))}
          <input type="date" id="for-all-reset-date" aria-label={t("forAll.resetDate")} value={reset.date} disabled={asking.asking || step.busy}
            onInput={(ev) => setReset({ kind: "before", date: ev.currentTarget.value })} />
          {choice("off", t("forAll.resetOff"))}
        </div>
        <div class="actions">
          <button ref={asking.ref} type="submit" id="remove-passwords-go" {...busyProps("primary", step.busy)}>{t("forAll.passwordsTitle")}</button>
          <button type="button" id="remove-passwords-cancel" disabled={step.busy} onClick={close}>{t("action.cancel")}</button>
        </div>
      </form>
      {asking.asking && plan && (
        <Question ask={asking} kind="warning" yes={t("forAll.passwordsTitle")}
          text={t("forAll.passwordsAsk", { sessions: plan.sessions, passwords: plan.passwords, codes: plan.codes }) + " " +
            t("forAll.ways", { users: plan.ways.users, provider: plan.ways.provider, code: plan.ways.code, box: plan.ways.box }) + " " +
            resetAsked(reset, plan) + " " + setBackSaid(plan)}
          onYes={async () => {
            if (!(await step.run(send, done))) return;
            close();
            loadMe();
          }} />
      )}
    </>
  );
}

/** RemovePasswords is the row that removes every password but gives who presses a new one, and the other owners' codes it answers. */
function RemovePasswords() {
  const [reset, setReset] = useState<Reset>({ kind: "usual", date: "" });
  const step = useStep("passwords", resetQuery(reset));
  const [open, setOpen] = useState(false);
  const who = me.value?.user;
  // the codes are kept from the answer before the row's form closes
  const run: typeof step.run = (send, done) => step.run(async () => {
    const n = session();
    const got = await send();
    if (stillSession(n)) codes.value = got.owners;
    return got;
  }, done);
  return (
    <div class="action-row remove-passwords">
      <div>
        <p class="action-title">{t("forAll.passwordsTitle")}</p>
        <p class="muted small">{t("forAll.passwordsText")}</p>
        {open && who && <NewOwnPassword name={who.name} display={who.display_name || ""} step={{ ...step, run }} reset={reset} setReset={setReset} close={() => { setOpen(false); setReset({ kind: "usual", date: "" }); }} />}
        <ResultLine id="remove-passwords-msg" cls="small cubes-msg" role="status" res={step.said} />
        <OwnersCodes />
      </div>
      {!open && (
        <div class="actions">
          <button type="button" id="remove-passwords" onClick={() => { step.setSaid(null); setOpen(true); }}>{t("forAll.passwordsButton")}</button>
        </div>
      )}
    </div>
  );
}

/**
 * ConfirmAddresses is the row that has every verified address confirmed
 * again, the presser's own too, so that who is signed in is read after it.
 */
function ConfirmAddresses() {
  const step = useStep("addresses");
  const { asking, plan } = step;
  return (
    <div class="action-row confirm-addresses">
      <div>
        <p class="action-title">{t("forAll.addressesTitle")}</p>
        <p class="muted small">{t("forAll.addressesText")}</p>
        <ResultLine id="confirm-addresses-msg" cls="small cubes-msg" role="status" res={step.said} />
      </div>
      <div class="actions">
        <button ref={asking.ref} type="button" id="confirm-addresses" {...busyProps("", step.busy)} onClick={step.open}>{t("forAll.addressesButton")}</button>
        {asking.asking && plan && (
          <Question ask={asking} kind="warning" text={t("forAll.addressesAsk", { addresses: plan.addresses, waiting: plan.waiting })}
            yes={t("forAll.addressesTitle")}
            onYes={async () => {
              if (await step.run(() => api<Invalidated>("POST", "api/v1/auth/confirm-addresses", {}), (got) => t("forAll.addressesDone", { addresses: got.addresses }))) loadMe();
            }} />
        )}
      </div>
    </div>
  );
}

/** OwnersCodes is the other owners' one-time codes, shown this once, each with its copy. */
function OwnersCodes() {
  const list = codes.value;
  if (!list.length) return null;
  return (
    <div class="new-code owners-codes">
      <p class="new-code-text">{t("forAll.codesText")}</p>
      {state.maint && <p class="small owners-codes-maint">{t("forAll.codesMaint")}</p>}
      <ul>
        {list.map((o) => (
          <li key={o.name}>
            <span class="owners-code-name">{o.name}</span>{" "}
            <Copy text={o.code} name={t("forAll.codeCopy", { name: o.name })} icon cls="mono owners-code" />{" "}
            <span class="muted small">{t("code.until", { date: fmtShortTime(Date.parse(o.expires_at)) })}</span>
          </li>
        ))}
      </ul>
      <div class="actions">
        <button type="button" class="primary owners-codes-kept" onClick={forgetForAll}>{t("code.kept")}</button>
      </div>
    </div>
  );
}

/** ForAll is the part, or nothing for who may not use it. */
export function ForAll() {
  const m = me.value;
  if (m?.mode !== "users" || !ownerOf(m) || m.token?.kind !== "session") return null;
  return (
    <div class="for-all" aria-labelledby="for-all-h" role="group">
      <p class="action-title" id="for-all-h">{t("forAll.title")}</p>
      <EndSessions />
      <RemovePasswords />
      <ConfirmAddresses />
    </div>
  );
}
