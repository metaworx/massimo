// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/mode.tsx
 *
 * The choice of the mode, light, dark or as the system, as one drawing
 * for its two places: My settings' Appearance card and the sign-in
 * card's ☰ (AP UiParts, Block 14), a sliding switch (slide.tsx). It shows
 * the mode in effect, state.settings.theme of app.js, a signal
 * (shared/data.ts), and a choice goes to chooseMode of theme.js, which
 * applies and keeps it.
 */

import { useLang } from "./lang";
import { SlideChoice } from "./slide";

/** ModeChoice is the mode's row: id its switch's, label the row's, help the setting's help where the place has one, wide the switch on a line of its own. */
export function ModeChoice({ id, label, help, wide }: { id: string; label: string; help?: string; wide?: boolean }) {
  useLang();
  return (
    <SlideChoice label={label} id={id} help={help} wide={wide} value={state.settings.theme} onChange={chooseMode}
      options={[["light", t("appearance.modeLightShort")], ["dark", t("appearance.modeDarkShort")], ["system", t("appearance.modeSystemShort")]]} />
  );
}
