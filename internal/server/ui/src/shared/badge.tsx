// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/badge.tsx
 *
 * A badge, a notice, a value's age, an action's result line and a state's
 * line as parts; the plain code still has its own result line, showResult
 * of components.js, which app.js and the connect page's modules call. An age shows how old
 * its value is by the page's minute (minuteNow of shared/clock.ts), which
 * it reads as a signal.
 */

import { type ComponentChildren, createContext } from "preact";
import { useCallback, useState, useContext } from "preact/hooks";
import type { Outcome } from "./action";
import { minuteNow } from "./clock";
import { Mark, Sign } from "./icon";
import { Result } from "./result";
import { fmtShortTime } from "./time";

/**
 * Badge is a small label (.flag) of a kind (ok, warn, bad, mode, fill-…):
 * a warning or a failure led by its mark, so that it reads without its
 * colour; blink names the mark across the page, by default its kind and
 * text; title is its tooltip, null or absent for none; children follow
 * the text (an icon, an age). sign is a badge that is a drawing alone, no
 * text and no mark of its own: the tooltip is then its accessible name
 * too, since nothing else says what it stands for. A badge shows a state
 * and is no control.
 */
export function Badge({ kind, text, blink, title, sign, children }: {
  kind: string;
  text?: string;
  blink?: string;
  title?: string | null;
  sign?: ComponentChildren;
  children?: ComponentChildren;
}) {
  const state = badgeState(kind);
  if (sign) {
    return (
      <span class={"flag flag-sign " + kind} title={title || undefined} role="img" aria-label={title || undefined}>{sign}</span>
    );
  }
  return (
    <span class={"flag " + kind} title={title || undefined}>
      {state && <Mark state={state} blink={blink || (text ? kind + ":" + text : undefined)} />}
      {text}
      {children}
    </span>
  );
}

/**
 * FactorBadge is the second factor's sign as a badge, in the drawing
 * chosen under Appearance: that a role or a capability needs a factor, or,
 * of kind bad, that a user needs one and has none. title says which.
 */
export function FactorBadge({ kind = "mode", title }: { kind?: string; title: string }) {
  return <Badge kind={kind} title={title} sign={<Sign kind="factor" state="" />} />;
}

/**
 * Notice is a lasting warning (.notice) of a state the server keeps
 * trying to leave: since, an API time, adds from when it holds; next,
 * when the server tries again, is its tooltip. id and role are its
 * element's (a line of the page that a screen reader is told of, role
 * status), and hidden keeps it in its place without showing it, for a
 * notice that comes and goes where a test or the page's style finds it.
 */
export function Notice({ text, since, next, cls, id, role, hidden, children }: {
  text?: string;
  since?: string;
  next?: string;
  cls?: string;
  id?: string;
  role?: "status" | "alert" | "note";
  hidden?: boolean;
  children?: ComponentChildren;
}) {
  const from = Date.parse(since || "");
  const at = Date.parse(next || "");
  return (
    <p id={id} class={"notice" + (cls ? " " + cls : "") + (hidden ? " hidden" : "")} role={role}
      title={isNaN(at) ? undefined : t("notice.next", { time: new Date(at).toLocaleTimeString(i18n.lang) })}>
      {text}
      {!isNaN(from) && " "}
      {!isNaN(from) && <span class="notice-since">{t("notice.since", { time: fmtShortTime(from) })}</span>}
      {children}
    </p>
  );
}

/**
 * ResultLine is the line that says how an action went (showResult of
 * components.js), as an actionRunner's set gives it: a Result (result.tsx)
 * whose × and time come from the outcome (AP UiCleanup v1.0, D68-E): a
 * success has a × and the automatic time, an error a × and no end, a state
 * or a hint (state) neither. cls is its class (tile-result, the small
 * result line under a tile's or a form's actions); role status has a screen
 * reader told of each, alert at once (the sign-in's lines); id is its
 * element's, for a field it describes (aria-describedby) or a section's
 * message line the page names. With kept it stays in its place while there
 * is none, empty, so that its status element stays in the accessibility
 * tree and a screen reader is told of the next one (a row that saves at
 * once, useSetRow).
 */
export function ResultLine({ res, cls, role, id, kept }: { res: Outcome | null | undefined; cls: string; role?: "status" | "alert"; id?: string; kept?: boolean }) {
  const result = !!res && !res.state;
  return <Result res={res} x={result} timeout={result && res?.ok ? -1 : 0} cls={cls} role={role} id={id} kept={kept} />;
}

/**
 * StateLine is a line that says a state or a field's hint, no result
 * (AP UiCleanup, Block 7: "Restarting…", a read that failed, the limit before
 * a field): a Result (result.tsx) with neither × nor time, that stands until
 * its text changes, and none while there is none. ok gives it a colour, true
 * green and false red; left out, it is neither, as a fact or a hint is (no ok
 * and no bad in its class). cls, role, id and kept are ResultLine's;
 * children stand beside the text (a button that tries again); as is the
 * line's element where that is not a paragraph (a list's item, a line of
 * text's span).
 */
export function StateLine({ text, ok, cls, role, id, kept, as, children }: {
  text: string | null | undefined;
  ok?: boolean;
  cls?: string;
  role?: "status" | "alert";
  id?: string;
  kept?: boolean;
  as?: "p" | "li" | "span";
  children?: ComponentChildren;
}) {
  const res: Outcome | null = text ? { text, ok: ok ?? true, state: true } : null;
  return <Result res={res} plain={ok === undefined} cls={cls} role={role} id={id} kept={kept} as={as}>{children}</Result>;
}

/**
 * useError is the error line of a form or a dialog, the state a ResultLine
 * draws: the error as the Outcome of an error, a new one at each error set,
 * so that the same words said again are a new line, which a × closed before
 * does not hold shut (result.tsx); set("") takes it away, as a new try does.
 * Draw it with kept where the line stands empty in the place until it is
 * needed. set(text, from) names the control the × gives the focus back to
 * (an element, or a function that finds it when the × is pressed, for a field
 * that is not drawn yet): the field a wrong code was typed in, which is
 * emptied (or a password's, which the user may empty), so that the submit
 * button, the control last used, is off and cannot take it; with none the
 * control last used does.
 */
export function useError(): [Outcome | null, (text: string, from?: Outcome["from"]) => void] {
  const [error, set] = useState<Outcome | null>(null);
  return [error, useCallback((text: string, from?: Outcome["from"]) => set(text ? { text, ok: false, from } : null), [])];
}

/** CubeOfAge is the Cube whose values an Age inside it shows, a card's or a problem entry's; "" for a time of no Cube. */
export const CubeOfAge = createContext("");

/**
 * Age is how old a value is that the server received at at (an API
 * time): the age, the exact time as its tooltip and in expert mode after
 * it; greyed when stale; plain leaves out the "already there" mark, for a
 * time that is no device value. Nothing without a time.
 */
export function Age({ at, stale, plain }: { at?: string; stale?: boolean; plain?: boolean }) {
  const cube = useContext(CubeOfAge);
  void minuteNow.value; // how old it is moves on with the page's minute
  const ms = Date.parse(at || "");
  if (isNaN(ms)) return null;
  const since = ms - observedSince(cube);
  const already = !plain && since >= 0 && since < SINCE_MS;
  return (
    <span class={"age" + (stale ? " stale" : "")} data-at={String(ms)} data-since={already ? "1" : undefined}
      title={t(already ? "age.titleSince" : "age.title", { time: fmtInstant(new Date(ms)) })}>
      <span class="age-text">{fmtAge(ms, already)}</span>
      <span class="age-exact expert-only">{fmtShortTime(ms)}</span>
    </span>
  );
}

/**
 * Since says from when a badge's state holds, "since 16.11., 00:41", an
 * API time, after its text (an item of a problem list); nothing without
 * a time. Notice says its own since in its line.
 */
export function Since({ at }: { at?: string }) {
  const from = Date.parse(at || "");
  if (isNaN(from)) return null;
  return <span class="badge-since">{t("badge.since", { time: fmtShortTime(from) })}</span>;
}
