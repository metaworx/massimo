// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/KeptChanges.tsx
 *
 * The notice of the changes not saved, at the top of every page
 * (#kept-changes-slot; AP SteadyTests v2.5, Block 18, D98-C), as the
 * failed sign-ins' is (FailedSignIns.tsx): while there are changes from
 * before the sign-in that it did not send, a line for each, the setting,
 * the colour scheme or the notification rule as the page names it, with
 * its value, and why: superseded, changed meanwhile, or dropped, more
 * than 12 hours old; one Hide for them all. Hidden in its place while
 * there are none. What it is drawn from is kept.ts.
 */

import { hid } from "../shared/cls";
import { useLang } from "../shared/lang";
import { cubelessOf } from "../shared/me";
import { mainMenuButton } from "../shared/menu";
import { forgetKept, type KeptChange, shownKept } from "./kept";

/** CHOICES name each setting's values that are a choice, by key, as My settings' choices name them. */
const CHOICES: Record<string, Record<string, string>> = {
  clock: { browser: "settings.clockBrowser", cube: "settings.clockCube" },
  theme: { system: "appearance.modeSystem", light: "appearance.modeLight", dark: "appearance.modeDark" },
  blink: { system: "appearance.blinkSystem", on: "appearance.blinkOn", first: "appearance.blinkFirst", off: "appearance.blinkOff" },
  iconWindow: { sash: "appearance.iconWindowSash", paned: "appearance.iconWindowPaned" },
  iconRadio: { wifi: "appearance.iconRadioWifi", tower: "appearance.iconRadioTower" },
  iconFactor: { keys: "appearance.iconFactorKeys", shield: "appearance.iconFactorShield", phone: "appearance.iconFactorPhone" },
  readingSpeed: { fast: "settings.readingSpeed.fast", medium: "settings.readingSpeed.medium", slow: "settings.readingSpeed.slow" },
};

/** settingText is a setting's value as My settings shows it. */
function settingText(key: string, v: unknown): string {
  const s = String(v);
  switch (key) {
    case "poll":
      return s + " " + t("settings.seconds");
    case "expert":
    case "toastStay":
      return t(v ? "kept.on" : "kept.off");
    case "toastShown":
      return t("settings.toastShownPct", { pct: s });
    case "lang":
      return s === "auto" ? t("lang.auto") : LANGUAGE_NAMES[s] || s;
    case "order":
      return (v as string[]).map((serial) => state.cubes.find((c) => c.serial === serial)?.name || serial).join(", ");
    case "scheme":
      if (s.startsWith(CUSTOM_PREFIX)) return s.slice(CUSTOM_PREFIX.length);
      return BUILTIN_SCHEMES[s] ? t("appearance.scheme." + s) : s;
  }
  const choice = CHOICES[key]?.[s];
  return choice ? t(choice) : s;
}

/** ruleText is a rule as Notifications shows it: on or off, and its delay or threshold where it is on. */
function ruleText(v: unknown): string {
  const r = (v || {}) as { on?: boolean; after_min?: number; below_c?: number };
  if (!r.on) return t("kept.off");
  if (typeof r.after_min === "number") return t("kept.on") + ", " + t("notify.after") + " " + r.after_min + "\u00a0" + t("notify.minutes");
  if (typeof r.below_c === "number") return t("kept.on") + ", " + t("notify.below") + " " + r.below_c + "\u00a0°C";
  return t("kept.on");
}

/** line is a change's line: what it was, its value, and why it was not saved. */
function line(c: KeptChange): string {
  const why = t("kept." + c.why);
  switch (c.what) {
    case "setting":
      return t("kept.line", { what: t(SETTING_LABELS[c.name] || c.name), value: settingText(c.name, c.value), why });
    case "scheme":
      return t("kept.line", { what: t(c.gone ? "kept.schemeGone" : "kept.scheme"), value: c.name, why });
    default:
      return t("kept.line", { what: t("notify." + c.name + ".label"), value: ruleText(c.value), why });
  }
}

/** KeptChanges is the notice. */
export function KeptChanges() {
  useLang();
  // the order of the cards names Cubes: not to a user limited to apartments
  const list = shownKept.value.filter((c) => !(c.what === "setting" && c.name === "order" && cubelessOf()));
  return (
    <div id="kept-changes" class={"notice kept-changes" + hid(!list.length)} role="region" aria-labelledby="kept-changes-title">
      {list.length > 0 && (
        <>
          <strong id="kept-changes-title">{t("kept.title")}</strong>
          <ul class="kept-changes-list">
            {list.map((c) => <li key={c.what + ":" + c.name} data-what={c.what} data-name={c.name} data-why={c.why}>{line(c)}</li>)}
          </ul>
          <div class="kept-changes-actions">
            <button type="button" id="kept-changes-hide" aria-label={t("kept.hideLabel")} onClick={() => {
              forgetKept();
              // the notice gone, the focus to ☰'s button rather than to nothing, in the handler of the user's action
              mainMenuButton.current?.focus();
            }}>{t("kept.hide")}</button>
          </div>
        </>
      )}
    </div>
  );
}
