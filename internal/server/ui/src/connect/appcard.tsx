// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/appcard.tsx
 *
 * The app's own settings on the apps' connect page as a part (AP AppPages v2.1, Block 29; the markup of connect.html's
 * #app-card): the appearance's field, its hint and the line under it where a refusal is said. It is drawn once into the
 * card's section, which stays in the skeleton with its `hidden` class (showPage, renderPages), and never again: the select is
 * the page's for as long as it lives, off until initApp has read the app's settings, turned busy and set by the logic
 * (app.ts: whileBusy, initApp), which reaches it through appEls, as it did by the ids that no longer stand in connect.html.
 * It wires what initMenu wired: a change of the select saves the appearance (saveAppearance).
 */

import { mounter } from "../shared/region";
import { saveAppearance } from "./app";

/** The card's elements the logic works on, once drawn. */
export interface AppEls {
  select: HTMLSelectElement;
  msg: HTMLElement;
}

const els: Partial<AppEls> = {};

/** appEls gives the card's elements; the page has drawn the card by the time anything asks. */
export function appEls(): AppEls {
  return els as AppEls;
}

const setSelect = (el: HTMLSelectElement | null) => {
  els.select = el!;
};
const setMsg = (el: HTMLElement | null) => {
  els.msg = el!;
};

/** leaveApp takes back the line under the appearance once the page is left (showPage), as showPage did by hand. */
export function leaveApp() {
  showResult(els.msg!, "", false);
}

// keepValue gives an option its value as an attribute, as the markup had it: the part sets the property, which Preact leaves
// off an option whose text is its value (the select's own value is the same either way).
const keepValue = (el: HTMLOptionElement | null) => {
  if (el) el.setAttribute("value", el.value);
};

function AppCard() {
  return (
    <div class="section-body">
      <div class="field wide">
        <label for="app-appearance">{t("appearance.title")}</label>
        <select id="app-appearance" class="field-control" disabled ref={setSelect} onChange={() => saveAppearance()}>
          <option value="system" ref={keepValue}>{t("appearance.modeSystem")}</option>
          <option value="light" ref={keepValue}>{t("appearance.modeLight")}</option>
          <option value="dark" ref={keepValue}>{t("appearance.modeDark")}</option>
        </select>
        <p class="muted small field-hint">{t("connect.appearanceHint")}</p>
      </div>
      <p id="app-msg" class="small cubes-msg hidden" role="status" ref={setMsg} />
    </div>
  );
}

export const mountApp = mounter("app-card", () => <AppCard />);
