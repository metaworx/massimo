// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/integrations/index.tsx
 *
 * System settings → Integrations as a part (AP UiParts, Block 10), drawn
 * once into its card's body and updated in place, read each time System
 * settings is shown and after each of its changes; no plain script calls
 * it. The readings of an approved integration again stop at a sign-out
 * with the rest it kept.
 */

import { mounter } from "../shared/region";
import { IntegrationsCard } from "./Integrations";
import { session } from "../shared/session";
import { forgetIntegrations, loadRequestsSwitch, msgIn, refresh, said } from "./store";
import { onView } from "../shared/pages";
import { can } from "../shared/me";

const mount = mounter("sys-integrations-body", () => <IntegrationsCard />);

/** signedOut forgets what the section kept of the user who was signed in (MassimoParts.signedOut, index.ts). */
export const signedOut = forgetIntegrations;

// System settings shown: everything the section shows read and drawn, and whether integrations may ask, read
// whether or not the rest was: what could not be read is said on the card's line, the list's own where both could not;
// only the newest showing speaks, and a change's line stays
let showing = 0;
onView("system", () => {
  const mine = ++showing;
  said.value = null;
  if (!can("integrations")) return;
  mount();
  const n = session();
  let listRead = true;
  refresh()
    .catch((e: Error) => {
      listRead = false;
      if (mine === showing) msgIn(n, t("integrations.failed", { name: "", error: e.message }), false);
    })
    .then(loadRequestsSwitch)
    .catch((e: Error) => {
      if (listRead && mine === showing && !said.value) msgIn(n, t("maint.cannotAsk", { error: e.message }), false);
    });
});
