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
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import type { FailedSignIn } from "../api";
import { hid } from "../shared/cls";
import { useLang } from "../shared/lang";
import { me, profileOf } from "../shared/me";
import { mainMenuButton } from "../shared/menu";
import { busyProps, useBusy } from "../shared/question";
import { fmtWhen } from "../shared/time";
import { attempts, failed, hideAttempts, LISTED, settleAttempt } from "./failed";

/** Attempt is one failed sign-in's line: its time and the address it came from, which describe its That was me. */
function Attempt({ a }: { a: FailedSignIn }) {
  useLang();
  const sending = useBusy();
  const what = "failed-sign-in-" + a.id;
  return (
    <li data-id={a.id}>
      <span id={what} class="failed-sign-in-what">
        <time dateTime={a.time}>{fmtWhen(a.time)}</time>
        {a.remote && <span class="failed-sign-in-address">{t("signins.from", { address: a.remote })}</span>}
      </span>
      <button type="button" {...busyProps("failed-sign-in-mine", sending.busy)} aria-describedby={what} onClick={() => sending.run(() => settleAttempt(a.id))}>
        {t("signins.mine")}
      </button>
    </li>
  );
}

/** FailedSignIns is the notice. */
export function FailedSignIns() {
  useLang();
  const m = me.value;
  const all = attempts.value;
  const older = all.length - LISTED;
  const box = useRef<HTMLDivElement>(null);
  const wanted = failed.focus;
  // after a That was me took its line away, in the drawing that shows the line in its place: the focus there, else on
  // ☰'s button, unless the user has put it elsewhere meanwhile
  // biome-ignore lint/correctness/useExhaustiveDependencies: wanted is read from the notice's store, which Biome takes for a stable import; the effect is for each focus asked for, so it is listed.
  useLayoutEffect(() => {
    if (wanted === null) return;
    failed.focus = null;
    const at = document.activeElement;
    if (at && at !== document.body && !box.current?.contains(at)) return;
    const next = wanted ? box.current?.querySelector<HTMLElement>('li[data-id="' + wanted + '"] button') : null;
    (next || mainMenuButton.current)?.focus();
  }, [wanted]);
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
