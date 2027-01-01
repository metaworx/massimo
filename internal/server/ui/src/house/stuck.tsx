// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/stuck.tsx
 *
 * A Cube that sends nothing on of what it takes (AP HouseSettings, D22-A):
 * what that means, in the review and in a run that waits for it, with
 * Reboot the Cube, which asks first, for a role that may.
 */

import { useState } from "preact/hooks";
import { Notice, StateLine } from "../shared/badge";
import { useLook } from "../shared/look";
import { can } from "../shared/me";
import { cubePath } from "../shared/path";
import { Question, useAsk } from "../shared/question";
import { rebootQuestion } from "../shared/reboot";

/** Stuck says text of the Cube, whose held slots, where known, the reboot's question names at least. */
export function Stuck({ serial, text, held = 0 }: { serial: string; text: string; held?: number }) {
  useLook();
  const ask = useAsk<HTMLButtonElement>();
  const [said, setSaid] = useState<{ text: string; ok: boolean } | null>(null);
  const c = state.cubes.find((x) => x.serial === serial);
  // the list may be older than the plan
  const pending = Math.max(c?.pending_radiograms || 0, held);
  return (
    <div class="house-stuck">
      <Notice text={text} />
      {!can("cubes.reboot") ? <p class="muted small">{t("house.stuck.who")}</p> : c && !said?.ok && (
        <button ref={ask.ref} type="button" class="house-reboot" disabled={ask.sending.busy} onClick={ask.ask}>{t("cubes.reboot")}</button>
      )}
      {ask.asking && c && (
        <Question ask={ask} kind="warning" text={rebootQuestion({ ...c, pending_radiograms: pending })} yes={t("cubes.reboot")} onYes={async () => {
          try {
            await api("POST", cubePath(serial) + "/reboot", { pending });
            setSaid({ text: t("cubes.rebooted", { serial }), ok: true });
          } catch (e) {
            setSaid({ text: (e as Error).message, ok: false });
            void loadCubes().catch(() => {}); // the count it refused for
          }
          ask.done();
        }} />
      )}
      {said && <StateLine text={said.text} ok={said.ok} cls="small" role="status" />}
    </div>
  );
}
