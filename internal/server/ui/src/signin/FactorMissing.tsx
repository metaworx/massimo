// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/FactorMissing.tsx
 *
 * The warning of the second factor, at the top of every page
 * (#factor-missing-slot; AP SecondFactor v1.14, Blocks 12 and 18): while
 * the session has capabilities off until it is given, with Enter code, and
 * while the person needs a factor and has none, with Set it up. Both open
 * the unlock dialog (Unlock.tsx). It has no Hide, and goes once there is
 * nothing to warn of. Hidden in its place otherwise.
 */

import { hid } from "../shared/cls";
import { useLang } from "../shared/lang";
import { factorWarningOf, warningAction } from "../shared/me";

/** FactorMissing is the warning. */
export function FactorMissing() {
  useLang();
  const what = factorWarningOf();
  return (
    <div id="factor-missing" class={"notice factor-missing" + hid(!what)} role="region" aria-labelledby="factor-missing-text">
      {what && (
        <>
          <p id="factor-missing-text">{t(what === "unlock" ? "factor.limited" : "factor.missing")}</p>
          <button type="button" id="factor-missing-setup" onClick={warningAction}>{t(what === "unlock" ? "factor.enterCode" : "factor.setUpNow")}</button>
        </>
      )}
    </div>
  );
}
