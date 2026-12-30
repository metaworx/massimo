// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/maintenance/Switch.tsx
 *
 * Maintenance → Maintenance, the owner's switch for the maintenance mode
 * (AP IncidentTools v1.1, Block 10; docs/use/web-maintenance.md): the row is there where
 * GET /api/v1/me says maintenance_switch. It asks first, the server asks
 * for the password, and the answer's maintenance key takes the row's
 * place, shown once, with its copy and the button that enters with it.
 * The key lives in this page alone, never in its storage; while it is on
 * the screen app.js holds the maintenance card back (holdMaintenance), and
 * a sign-out forgets it. Where the mode is ended on the box meanwhile, the
 * page loads itself anew, and the dead key is gone with it.
 */

import { signal } from "@preact/signals";
import { useEffect, useState } from "preact/hooks";
import { ResultLine } from "../shared/badge";
import { Copy } from "../shared/copy";
import { enterWithKey } from "../shared/maintkey";
import { me } from "../shared/me";
import { BusyButton, Question, useAsk } from "../shared/question";
import { session, stillSession } from "../shared/session";

/** The maintenance key just answered, "" for none. */
const key = signal("");

/** forgetSwitch forgets the key, at a sign-out. */
export function forgetSwitch(): void {
  if (!key.value) return;
  key.value = "";
  releaseMaintenance();
}

/** ENDED_POLL_MS is how often /healthz is asked, while the key is shown, whether the mode still holds. */
const ENDED_POLL_MS = 5000;

/** MaintenanceKey is the key, shown once, with its copy and the way in. */
function MaintenanceKey() {
  const [said, setSaid] = useState("");
  useEffect(() => {
    const timer = setInterval(async () => {
      try {
        const h = await apiRequest<{ maintenance?: boolean }>("GET", "healthz", undefined, { auth: false });
        if (!h.maintenance) location.reload();
      } catch {
        // out of reach: asked again
      }
    }, ENDED_POLL_MS);
    return () => clearInterval(timer);
  }, []);
  return (
    <div class="action-row maint-switch">
      <div>
        <p class="action-title">{t("maintMode.switchTitle")}</p>
        <p class="small">{t("maintMode.keyShown")}</p>
        <p><Copy text={key.value} name={t("maintMode.keyCopy")} icon cls="mono user-key maint-key" /></p>
        <ResultLine id="maint-enter-msg" cls="small" role="alert" res={said ? { text: said, ok: false } : null} />
      </div>
      <div class="actions">
        <BusyButton id="maint-enter" cls="primary" label={t("maintMode.enterWith")} run={async () => {
          setSaid("");
          try {
            if (!(await enterWithKey(key.value))) setSaid(t("maintMode.noStorage"));
          } catch (e) {
            setSaid((e as Error).message);
          }
        }} />
      </div>
    </div>
  );
}

/** SwitchOn is the row that switches the mode on, with the tick box that keeps the Cube proxies open. */
function SwitchOn() {
  const asking = useAsk<HTMLButtonElement>();
  const [keep, setKeep] = useState(false);
  const [said, setSaid] = useState("");
  const on = async () => {
    const n = session();
    setSaid("");
    // before the request: the server shuts the page out before its answer is read
    holdMaintenance();
    try {
      const answer = await api<{ key: string }>("POST", "api/v1/maintenance/on", { keep_proxies: keep });
      if (!stillSession(n)) {
        releaseMaintenance();
        return;
      }
      asking.done(false);
      key.value = answer.key;
    } catch (e) {
      releaseMaintenance();
      if (!stillSession(n)) return;
      setSaid((e as Error).message);
      asking.done();
    }
  };
  return (
    <div class="action-row maint-switch">
      <div>
        <p class="action-title">{t("maintMode.switchTitle")}</p>
        <p class="muted small">{t("maintMode.switchText")}</p>
        <ResultLine id="maint-switch-msg" cls="small cubes-msg" role="status" res={said ? { text: said, ok: false } : null} />
      </div>
      <div class="actions">
        <label class="small"><input type="checkbox" id="maint-keep-proxies" checked={keep} disabled={asking.sending.busy}
          onChange={(ev) => setKeep(ev.currentTarget.checked)} /> {t("maintMode.keepProxies")}</label>
        <button ref={asking.ref} type="button" id="maint-switch-on" disabled={asking.sending.busy} onClick={asking.ask}>{t("maintMode.on")}</button>
        {asking.asking && <Question ask={asking} kind="warning" text={t(keep ? "maintMode.onAskKept" : "maintMode.onAsk")} yes={t("maintMode.on")} onYes={on} />}
      </div>
    </div>
  );
}

/** MaintenanceSwitch is the switch's row, or the key it answered, or nothing for who may not use it. */
export function MaintenanceSwitch() {
  if (key.value) return <MaintenanceKey />;
  return me.value?.maintenance_switch ? <SwitchOn /> : null;
}
