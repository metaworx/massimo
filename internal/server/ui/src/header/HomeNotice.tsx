// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/header/HomeNotice.tsx
 *
 * The home notice on Home, in #home-notice: why the page shows nothing
 * where no Cube is configured, and for a role with cubes the way to System
 * settings → Cubes. A Cube not connected says so inside its card
 * (rooms/CardNotice.tsx). Its element is the page's, shown and hidden by
 * home.js renderHomeNotice; the part draws inside.
 */

import { showView } from "../shared/pages";
import { can } from "../shared/me";
import { useLook } from "../shared/look";

/** HomeNotice is the notice's content, nothing once a Cube is configured: a Cube not connected says so in its own card. */
export function HomeNotice() {
  useLook();
  if (state.cubes.length) return null;
  return (
    <>
      <p class="home-notice-title">{t("home.noCube")}</p>
      <p class="home-notice-detail small">{t(can("cubes") ? "home.noCubeAdd" : "home.noCubeAsk")}</p>
      <button type="button" id="home-notice-cubes" class="needs-cubes" onClick={() => showView("system")}>{t("home.toCubes")}</button>
    </>
  );
}
