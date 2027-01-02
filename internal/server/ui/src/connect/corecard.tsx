// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/corecard.tsx
 *
 * The server on the phone on the apps' connect page as a part (AP AppPages v2.1, Block 29; its card of AP MobileApp v2.0,
 * Block 7): its title and what it means for the Cube, the state of the server with the way to its page or to the add-on, the
 * setup that Always still needs, the three modes, each mode's switches and hints, the maintenance mode's switch, and the
 * server's owner. The card's section
 * stays in the skeleton, hidden until initCore shows it where the app has `core`; the part is drawn into it at the page's start
 * (mountCards, cards.ts) and follows what core.ts keeps (card): the status, the value a call is saving, the redraws asked. The
 * state line is set as the plain functions set it (plainState). The elements stay, hidden by the class "hidden" rather than
 * left out; on the two buttons of the state line, which whileBusy turns, that class is set on the element itself, as a part's
 * own class would take the busy class away.
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { Caption } from "../shared/caption";
import { hid } from "../shared/cls";
import { Switch } from "../shared/field";
import { mounter } from "../shared/region";
import { hostOf } from "./addresses";
import { CORE_MODES, card, coreModeOf, coreOpenOnPhone, coreSet, deleteData, forgotPassword, makeOwnerAsked, onCoreMaintenance, onCoreMode, openCore } from "./core";
import { plainState } from "./found";
import type { CoreStatus } from "./types";

// CORE_ADDON is what the card says in place of the state where the add-on app
// that runs the server, "Massimo Server", is not fine (the status's `addon`,
// docs/app.md, "The server on the phone's status"), and whether it offers the
// add-on's download (core.install()). "ok", like a status without the field,
// is none of these.
const CORE_ADDON: Record<string, { text: string; get?: boolean }> = {
  absent: { text: "connect.coreAbsent", get: true },
  untrusted: { text: "connect.coreUntrusted" },
  update_addon: { text: "connect.coreUpdateAddon", get: true },
  update_app: { text: "connect.coreUpdateApp" },
  unreachable: { text: "connect.coreUnreachable" },
};

// the modes' labels and the hints under them
const MODE_TEXTS: Record<string, { label: string; hint?: string }> = {
  off: { label: "connect.coreModeOff" },
  foreground: { label: "connect.coreModeApp", hint: "connect.coreModeAppHint" },
  permanent: { label: "connect.coreModeAlways", hint: "connect.coreModeAlwaysHint" },
};

/**
 * coreText is what the state line says: nothing before the first status, why it was not read, or the server's state, with
 * "in maintenance" after it while the mode is on.
 */
function coreText(st: CoreStatus | null, why: string, addon: { text: string } | undefined): string {
  const state = coreState(st, why, addon);
  return st && !addon && st.maintenance === true ? t("connect.coreInMaintenance", { state }) : state;
}

/** coreState is the state line without the maintenance mode. */
function coreState(st: CoreStatus | null, why: string, addon: { text: string } | undefined): string {
  if (!st) return why ? t("connect.coreUnread", { error: why }) : "";
  if (addon) return t(addon.text);
  if (st.starting === true) return t("connect.coreStarting");
  if (st.running === true) return t("connect.coreRunning", { address: hostOf(st.url || st.address || "") });
  if (st.error) return t("connect.coreError", { error: st.error });
  return t("connect.coreStopped");
}

/** CoreCard is the card's content. */
function CoreCard() {
  const st = card.status.value;
  const why = card.failed.value;
  const own = card.own.value;
  const sending = card.sending.value;
  const storing = card.storing.value;
  void card.draws.value; // a redraw asked for
  const place = card.place.value;
  const read = !!st;
  const s: CoreStatus = st || {};
  const addon = s.addon ? CORE_ADDON[s.addon] : undefined;
  const mode = addon ? "off" : coreModeOf(s);
  const shown = own.mode || mode;
  const permanent = mode === "permanent";
  const line = useRef<HTMLParagraphElement>(null);
  const get = useRef<HTMLButtonElement>(null);
  const open = useRef<HTMLButtonElement>(null);
  useLayoutEffect(() => {
    plainState(line.current!, coreText(st, why, addon));
    get.current!.classList.toggle("hidden", !(addon && addon.get));
    open.current!.classList.toggle("hidden", !(s.running === true && s.url));
    document.getElementById("core-card")!.setAttribute("aria-busy", sending || storing ? "true" : "false");
  });
  return (
    <>
      {/* a card's title, but in the tab "Server" a caption under the panel's name, as that panel's other tabs have theirs */}
      {place === "tab" ? (
        <Caption id="core-h" title={t("connect.core")} />
      ) : (
        <header class="tile-head">
          <h3 id="core-h">{t("connect.core")}</h3>
        </header>
      )}
      <div class="section-body">
        <p id="core-notice" class="muted small">{t("connect.coreText")}</p>
        <div class="core-now">
          <p id="core-status" role="status" ref={line} />
          <button type="button" id="core-get" class="hidden" ref={get} onClick={(ev) => whileBusy(ev.currentTarget, () => coreOpenOnPhone("install"))}>
            {t("connect.coreGet")}
          </button>
          <button type="button" id="core-open" class="hidden" ref={open} disabled={storing} onClick={(ev) => whileBusy(ev.currentTarget, openCore)}>
            {t("connect.coreOpen")}
          </button>
        </div>
        <div id="core-setup-row" class={"core-now" + hid(!(permanent && s.needs_setup === true))}>
          <p class="muted small">{t("connect.coreSetupText")}</p>
          <button type="button" id="core-setup" onClick={(ev) => whileBusy(ev.currentTarget, () => coreOpenOnPhone("setup"))}>
            {t("connect.coreSetup")}
          </button>
        </div>
        <div id="core-modes" class={"core-modes" + hid(!!addon)} role="radiogroup" aria-labelledby="core-h">
          {CORE_MODES.map((m) => {
            const text = MODE_TEXTS[m]!;
            return (
              <div class="core-mode" key={m}>
                <input type="radio" id={"core-mode-" + m} name="core-mode" value={m} checked={shown === m} disabled={!read}
                  aria-describedby={text.hint ? "core-mode-" + m + "-hint" : undefined} onChange={(ev) => onCoreMode(ev.currentTarget)} />
                <label for={"core-mode-" + m}>{t(text.label)}</label>
                {text.hint && <p id={"core-mode-" + m + "-hint"} class="muted small core-mode-hint">{t(text.hint)}</p>}
              </div>
            );
          })}
        </div>
        <div id="core-boot-row" class={"field" + hid(!permanent)}>
          <Switch row={false} id="core-boot" label={t("connect.coreBoot")} checked={(own.boot === undefined ? s.boot : own.boot) === true}
            disabled={!read} onChange={(on) => coreSet("boot", on)} />
        </div>
        <p id="core-hint-notify" class={"muted small" + hid(!(permanent && s.notifications === false))}>{t("connect.coreNoNotify")}</p>
        <p id="core-hint-battery" class={"muted small" + hid(!(permanent && s.battery === false))}>{t("connect.coreNoBattery")}</p>
        <div id="core-lan-row" class={"field" + hid(mode === "off")}>
          <Switch row={false} id="core-lan" label={t("connect.coreLan")} describedBy="core-lan-hint" checked={(own.lan === undefined ? s.lan : own.lan) === true}
            disabled={!read} onChange={(on) => coreSet("lan", on)} />
          <p id="core-lan-hint" class="muted small field-hint">{t("connect.coreLanHint")}</p>
        </div>
        {/* the maintenance mode, where the add-on's status says it has one and the server has an owner */}
        <div id="core-maintenance-row" class={"field" + hid(!(!addon && s.owner === true && typeof s.maintenance === "boolean"))}>
          <Switch row={false} id="core-maintenance" label={t("maintMode.title")} describedBy="core-maintenance-hint"
            checked={(own.maintenance === undefined ? s.maintenance : own.maintenance) === true} disabled={!read}
            onChange={() => onCoreMaintenance(document.getElementById("core-maintenance") as HTMLInputElement)} />
          <p id="core-maintenance-hint" class="muted small field-hint">{t("connect.coreMaintenanceHint")}</p>
        </div>
        {/* the server's owner: made before a mode runs (onCoreMode), its password set again where forgotten; the buttons not
            busy with whileBusy, since a button turned off loses the focus, which the dialog gives back to it */}
        <div id="core-noowner-row" class={"core-now" + hid(!(mode !== "off" && s.owner === false))}>
          <p class="muted small">{t("connect.coreNoOwner")}</p>
          <button type="button" id="core-owner" onClick={makeOwnerAsked}>{t("connect.coreMakeOwner")}</button>
        </div>
        <div id="core-forgot-row" class={"core-now" + hid(!(!addon && s.owner === true))}>
          <p class="muted small">{t("connect.coreUnlocked")}</p>
          <button type="button" id="core-forgot" onClick={forgotPassword}>{t("connect.coreForgot")}</button>
        </div>
        {/* the server's data, deleted while it is off (D218-A), on Settings and in the tab "Server", not on Add server */}
        <div id="core-delete-row" class={"core-now" + hid(!(!addon && s.deletable === true && mode === "off" && place !== "add"))}>
          <p class="muted small">{t("connect.coreDeleteText")}</p>
          <button type="button" id="core-delete" class="amber" disabled={storing} onClick={deleteData}>{t("connect.coreDelete")}</button>
        </div>
        <p id="core-loopback" class={"muted small" + hid(mode === "off")}>{t("connect.coreLoopback")}</p>
        <p id="core-lost" class={"muted small" + hid(mode === "off")}>{t("connect.coreLost")}</p>
      </div>
    </>
  );
}

export const mountCore = mounter("core-card", () => <CoreCard />);
