// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/corecard.tsx
 *
 * The server on the phone on the apps' connect page as a part (AP AppPages v2.1, Block 29; the markup of connect.html's
 * #core-card and renderCore of core.ts): its title, its text, the line that says what state it is in, and Stop and Start. The
 * card's section stays in the skeleton, hidden until initCore shows it where the app has the server built in; the part is drawn
 * into it at the page's start (mountCards, cards.ts) and by renderCore, which is called where it was, in the same task, with the
 * status then. The state line and the two buttons are set as renderCore set them (plainState, setOff, which a button busy with
 * its request keeps until it has answered); the elements stay, a busy button too. A click on Start or Stop runs coreDo (core.ts).
 */

import { render } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { mounter } from "../shared/region";
import { hostOf } from "./addresses";
import { coreCalls, coreDo } from "./core";
import { plainState } from "./found";
import { $ } from "./state";
import type { CoreStatus } from "./types";

/** CoreCard is the card's content; with no status, as the page starts: nothing said, both buttons at rest. */
function CoreCard({ st }: { st: CoreStatus | null }) {
  const status = useRef<HTMLParagraphElement>(null);
  const stop = useRef<HTMLButtonElement>(null);
  const start = useRef<HTMLButtonElement>(null);
  useLayoutEffect(() => {
    if (!st) return;
    let text = t("connect.coreStopped");
    if (st.running) text = t("connect.coreRunning", { address: hostOf(st.address || "") });
    else if (st.error) text = t("connect.coreError", { error: st.error });
    plainState(status.current!, text);
    setOff(start.current, !!st.running);
    setOff(stop.current, !st.running);
  });
  return (
    <>
      <header class="tile-head">
        <h3 id="core-h">{t("connect.core")}</h3>
      </header>
      <div class="section-body">
        <p class="muted small">{t("connect.coreText")}</p>
        <p id="core-status" role="status" ref={status} />
        <div class="actions">
          <span class="actions-right">
            <button type="button" id="core-stop" ref={stop} onClick={(ev) => {
              const core = coreCalls();
              if (core) coreDo(ev.currentTarget as HTMLElement, () => core.stop());
            }}>
              {t("connect.coreStop")}
            </button>
            <button type="button" id="core-start" class="primary" ref={start} onClick={(ev) => {
              const core = coreCalls();
              if (core) coreDo(ev.currentTarget as HTMLElement, () => core.start());
            }}>
              {t("connect.coreStart")}
            </button>
          </span>
        </div>
      </div>
    </>
  );
}

export const mountCore = mounter("core-card", () => <CoreCard st={null} />);

/** renderCore says what state the server on the phone is in and turns Start and Stop on and off, now. */
export function renderCore(st: CoreStatus | undefined) {
  render(<CoreCard st={st || {}} />, $("core-card"));
}
