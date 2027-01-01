// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/apartments/index.tsx
 *
 * System settings → Apartments as a part (AP Apartments v1.4, Block 4),
 * drawn once into its card's body and updated in place, read each time
 * System settings is shown and after each of its changes; no plain script
 * calls it. The card is shown to a holder of the capability apartments
 * (the owner's by default, and any role's that is given it; no role is
 * seeded with it; docs/api-v1.md, "Apartments"): the markup's class needs-apartments hides it from anyone
 * else, and nothing is read for them.
 */

import { onView } from "../shared/pages";
import { can } from "../shared/me";
import { mounter } from "../shared/region";
import { session } from "../shared/session";
import { ApartmentsCard } from "./Apartments";
import { forgetApartments, msg, refresh, said } from "./store";

const mount = mounter("sys-apartments-body", () => <ApartmentsCard />);

/** signedOut forgets what the section kept of the user who was signed in (MassimoParts.signedOut, index.ts). */
export const signedOut = forgetApartments;

// System settings shown: the apartments (with the rooms' names and the zone each reads its stays in) and, for a holder of read, the Cubes' rooms read and drawn
onView("system", () => {
  said.value = null;
  if (!can("apartments")) return;
  mount();
  const n = session();
  refresh().catch((e: Error) => {
    if (n === session()) msg(t("apartments.loadFailed", { error: e.message }), false);
  });
});
