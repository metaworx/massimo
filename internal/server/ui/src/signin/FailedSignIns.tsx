// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/FailedSignIns.tsx
 *
 * The notice of the failed sign-ins on the person's own name, at the top
 * of every page (#failed-sign-ins-slot; AP FailedSignIns v1.0, Block 2;
 * D7-A): while there are attempts to tell of, the newest five, each with
 * its time and address and That was me, which settles it, the older ones
 * counted and listed as those are settled; one Hide for them all; and for
 * whoever has My profile a link that opens its Change password (a user
 * with keys only: Set a password). Hidden in its place while there are
 * none. What it is drawn from, and what its buttons do, is failed.ts.
 * Its line and its focus (NoticeLine, useNoticeFocus) are the notice of a
 * second factor's reset's too (FactorReset.tsx).
 */

import type { ComponentChildren, RefObject } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import type { FailedSignIn } from "../api";
import { hid } from "../shared/cls";
import { useLang } from "../shared/lang";
import { me, profileOf } from "../shared/me";
import { mainMenuButton } from "../shared/menu";
import { busyProps, useBusy } from "../shared/question";
import { fmtWhen } from "../shared/time";
import { attempts, failed, hideAttempts, LISTED, settleAttempt } from "./failed";

/**
 * NoticeLine is a line of a notice of one's own alerts: its time and what
 * happened (children), which describe its button; the button is busy while
 * its request runs. what is the id of the description, cls the button's.
 */
export function NoticeLine({ id, time, what, cls, button, onClick, children }: {
  id: number;
  time: string;
  what: string;
  cls: string;
  button: string;
  onClick: () => Promise<void>;
  children?: ComponentChildren;
}) {
  const sending = useBusy();
  return (
    <li data-id={id}>
      <span id={what} class="failed-sign-in-what">
        <time dateTime={time}>{fmtWhen(time)}</time>
        {children}
      </span>
      <button type="button" {...busyProps(cls, sending.busy)} aria-describedby={what} onClick={() => sending.run(onClick)}>
        {button}
      </button>
    </li>
  );
}

/**
 * useNoticeFocus gives the focus once a line's button has taken its line
 * away, in the drawing that shows the line in its place: to the line of
 * the id wanted, else to ☰'s button, unless the user has put it elsewhere
 * meanwhile. taken says that the wish is done with.
 */
export function useNoticeFocus(box: RefObject<HTMLDivElement | null>, wanted: number | null, taken: () => void): void {
  // biome-ignore lint/correctness/useExhaustiveDependencies: the effect is for each focus asked for; box and taken are the same for a notice's life.
  useLayoutEffect(() => {
    if (wanted === null) return;
    taken();
    const at = document.activeElement;
    if (at && at !== document.body && !box.current?.contains(at)) return;
    const next = wanted ? box.current?.querySelector<HTMLElement>('li[data-id="' + wanted + '"] button') : null;
    (next || mainMenuButton.current)?.focus();
  }, [wanted]);
}

/** Attempt is one failed sign-in's line: its time and the address it came from, and That was me. */
function Attempt({ a }: { a: FailedSignIn }) {
  useLang();
  return (
    <NoticeLine id={a.id} time={a.time} what={"failed-sign-in-" + a.id} cls="failed-sign-in-mine" button={t("signins.mine")} onClick={() => settleAttempt(a.id)}>
      {a.remote && <span class="failed-sign-in-address">{t("signins.from", { address: a.remote })}</span>}
    </NoticeLine>
  );
}

/** FailedSignIns is the notice. */
export function FailedSignIns() {
  useLang();
  const m = me.value;
  const all = attempts.value;
  const older = all.length - LISTED;
  const box = useRef<HTMLDivElement>(null);
  useNoticeFocus(box, failed.focus, () => { failed.focus = null; });
  return (
    <div ref={box} id="failed-sign-ins" class={"notice failed-sign-ins" + hid(!all.length)} role="region" aria-labelledby="failed-sign-ins-title">
      {all.length > 0 && (
        <>
          <strong id="failed-sign-ins-title">{t("signins.title")}</strong>
          <ul class="failed-sign-ins-list">
            {all.slice(0, LISTED).map((a) => <Attempt key={a.id} a={a} />)}
          </ul>
          {older > 0 && <p class="failed-sign-ins-older">{tn("signins.older", older)}</p>}
          <div class="failed-sign-ins-actions">
            <button type="button" id="failed-sign-ins-hide" aria-label={t("signins.hideLabel")} onClick={() => {
              hideAttempts();
              // the notice gone, the focus to ☰'s button rather than to nothing, in the handler of the user's action
              mainMenuButton.current?.focus();
            }}>{t("signins.hide")}</button>
            {profileOf(m) && <a id="failed-sign-ins-password" href="#profile?password">{t(m?.user?.has_password ? "me.changePassword" : "me.setPassword")}</a>}
          </div>
        </>
      )}
    </div>
  );
}
