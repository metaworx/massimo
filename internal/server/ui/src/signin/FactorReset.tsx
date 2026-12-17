// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/FactorReset.tsx
 *
 * The notice that the person's second factor was reset, at the top of
 * every page (#factor-reset-slot; AP SecondFactor v1.8, Block 11; D88-C,
 * D94-C), built as the failed sign-ins' (FailedSignIns.tsx): while a
 * reset stands since the person last set a factor up, a line per reset with
 * its time and who did it, the server's command line where nobody did, and
 * Dismiss, which hides it from this page and settles nothing (AP
 * SecondFactor v1.20, Block 32); under them what to do where the person did
 * not ask for it. A new factor takes them off. Hidden in its place while
 * there are none. What it is drawn from, and what Dismiss does, is failed.ts.
 */

import { useRef } from "preact/hooks";
import { hid } from "../shared/cls";
import { useLang } from "../shared/lang";
import { dismissReset, failed, LISTED, resets } from "./failed";
import { NoticeLine, useNoticeFocus } from "./FailedSignIns";

/** FactorReset is the notice. */
export function FactorReset() {
  useLang();
  const all = resets.value;
  const box = useRef<HTMLDivElement>(null);
  useNoticeFocus(box, failed.resetFocus, () => { failed.resetFocus = null; });
  return (
    <div ref={box} id="factor-reset" class={"notice failed-sign-ins factor-reset" + hid(!all.length)} role="region" aria-labelledby="factor-reset-title">
      {all.length > 0 && (
        <>
          <strong id="factor-reset-title">{t("factorReset.title")}</strong>
          <ul class="failed-sign-ins-list">
            {all.slice(0, LISTED).map((r) => (
              <NoticeLine key={r.id} id={r.id} time={r.time} what={"factor-reset-" + r.id} cls="factor-reset-dismiss" button={t("factorReset.dismiss")}
                onClick={() => dismissReset(r.id)}>
                <span class="factor-reset-by">{r.by ? t("factorReset.by", { name: r.by }) : t("factorReset.box")}</span>
              </NoticeLine>
            ))}
          </ul>
          <p class="factor-reset-hint">{t("factorReset.hint")}</p>
        </>
      )}
    </div>
  );
}
