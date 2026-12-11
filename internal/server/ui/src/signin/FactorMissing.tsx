// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/FactorMissing.tsx
 *
 * The notice that the person has yet to set up the second factor their
 * role requires, at the top of every page (#factor-missing-slot; AP
 * SecondFactor v1.8, Block 12; D92-C), with the button that opens the
 * setup in My profile. It has no Hide, and goes once the factor is on.
 * Hidden in its place otherwise. A sign-in asks for the setup itself;
 * this is for a session that was running when the role began to require
 * it.
 */

import { hid } from "../shared/cls";
import { useLang } from "../shared/lang";
import { FACTOR_SETUP, factorMissingOf } from "../shared/me";

/** FactorMissing is the notice. */
export function FactorMissing() {
  useLang();
  const who = factorMissingOf();
  return (
    <div id="factor-missing" class={"notice factor-missing" + hid(!who)} role="region" aria-labelledby="factor-missing-text">
      {who && (
        <>
          <p id="factor-missing-text">{t("factor.missing")}</p>
          <button type="button" id="factor-missing-setup" onClick={() => { location.hash = FACTOR_SETUP; }}>{t("factor.setUpNow")}</button>
        </>
      )}
    </div>
  );
}
