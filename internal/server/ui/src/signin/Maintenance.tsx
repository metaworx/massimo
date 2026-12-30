// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/Maintenance.tsx
 *
 * The maintenance mode on the page (AP IncidentTools v1.0, Block 3;
 * app.js, "the maintenance mode"): the one card that takes the sign-in's
 * place while the server's mode shuts the page, with the field for the
 * maintenance key, which it leaves out where the mode has none (the
 * server on a phone), and, for a session that key opened, the banner that
 * says the server is in maintenance mode, with the switch that ends it.
 */

import { signal } from "@preact/signals";
import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import { toServers } from "../shared/app";
import { ResultLine } from "../shared/badge";
import { BrandName } from "../shared/brand";
import { hid } from "../shared/cls";
import { useLang } from "../shared/lang";
import { enterWithKey } from "../shared/maintkey";
import { busyProps, Question, useAsk, useBusy } from "../shared/question";
import { splitVersion, version } from "../shared/server";
import { Menu } from "./Card";

/** What the page shows of the mode: the card in the sign-in's place, the banner of a session the key opened, or nothing. */
export type Maint = "" | "card" | "session";

export const maint = signal<Maint>("");

/**
 * MaintenanceCard is the card: what the mode is, the maintenance key's field, and in the app Cancel back to the servers.
 * Where /healthz says maintenance_key false, there is no key to enter: the card says where the mode ends, and the field
 * and its button are left out.
 */
export function MaintenanceCard() {
  useLang();
  const [said, setSaid] = useState("");
  const [keyless, setKeyless] = useState(false);
  const keyRef = useRef<HTMLInputElement>(null);
  const sending = useBusy();
  const v = version.value;
  // none on a touch screen, where it would bring the soft keyboard up by itself (as the sign-in card's)
  useLayoutEffect(() => {
    if (!matchMedia("(pointer: coarse)").matches) keyRef.current?.focus();
  }, []);
  useEffect(() => {
    // out of reach: the card stays as it is, with the field
    apiRequest<{ maintenance_key?: boolean }>("GET", "healthz", undefined, { auth: false })
      .then((h) => setKeyless(h.maintenance_key === false), () => {});
  }, []);
  const submit = (ev: Event) => {
    ev.preventDefault();
    const key = (keyRef.current?.value || "").trim();
    if (!key) return;
    sending.run(async () => {
      setSaid("");
      try {
        if (!(await enterWithKey(key))) setSaid(t("maintMode.noStorage"));
      } catch (e) {
        const err = e as Error & { status?: number };
        setSaid(err.message);
        if (err.status === 401 && keyRef.current) keyRef.current.value = "";
        keyRef.current?.focus();
      }
    });
  };
  return (
    <>
      <BrandName />
      <h3 id="login-title" class="login-title">{t("maintMode.title")}</h3>
      <div id="login-row" class="login-row">
        <Menu />
      </div>
      <form id="maintenance-form" onSubmit={submit}>
        <p class="muted">{t(keyless ? "maintMode.textApp" : "maintMode.text")}</p>
        <label class={hid(keyless).trim()}><span>{t("maintMode.key")}</span> <input ref={keyRef} type="password" id="maintenance-key" name="maintenance-key" autocomplete="off" /></label>
        <ResultLine id="maintenance-error" cls="small" role="alert" res={said ? { text: said, ok: false } : null} />
        <div class="actions">
          <button type="button" id="maintenance-cancel" class={"form-cancel" + hid(!appConnect())} onClick={toServers}>{t("action.cancel")}</button>
          <button type="submit" {...busyProps("primary" + hid(keyless), sending.busy)}>{t("maintMode.enter")}</button>
        </div>
      </form>
      <p id="login-version" class="login-version mono small muted">{v ? splitVersion(v).short : ""}</p>
    </>
  );
}

/** MaintenanceBanner is the warning of a session the maintenance key opened, hidden in its place without one. */
export function MaintenanceBanner() {
  useLang();
  const asking = useAsk<HTMLButtonElement>();
  const [said, setSaid] = useState("");
  const on = maint.value === "session";
  return (
    <div id="maintenance-banner" class={"open-banner" + hid(!on)} role="note">
      <strong>{t("maintMode.bannerTitle")}</strong> <span>{t("maintMode.bannerText")}</span>
      <span class="open-banner-actions">
        <button ref={asking.ref} type="button" id="maintenance-off" disabled={asking.sending.busy} onClick={asking.ask}>{t("maintMode.off")}</button>
        {asking.asking && (
          <Question ask={asking} kind="warning" text={t("maintMode.offAsk")} yes={t("maintMode.off")}
            onYes={async () => {
              setSaid("");
              try {
                await api("POST", "api/v1/maintenance/off");
                leaveMaintenance();
              } catch (e) {
                setSaid((e as Error).message);
                asking.done();
              }
            }} />
        )}
      </span>
      <ResultLine id="maintenance-off-error" cls="small" role="alert" res={said ? { text: said, ok: false } : null} />
    </div>
  );
}
