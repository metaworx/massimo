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
 * else, and nothing is read for them. The apartments are read again too
 * where a Cube's time_zone_mismatch changes while System settings is shown,
 * so that their warning follows a correction (AP Apartments v1.6, D75-A).
 */

import { effect, untracked } from "@preact/signals";
import { isShown, onView } from "../shared/pages";
import { can } from "../shared/me";
import { mounter } from "../shared/region";
import { session } from "../shared/session";
import { ApartmentsCard } from "./Apartments";
import { forgetApartments, loadApartments, msg, refresh, said } from "./store";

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

/**
 * zonesKey is what the Cubes' differences from the server's zone say, by
 * which the apartments' warnings are read again: which Cube differs, by how
 * much and until when. The beginning of a difference counts only a day or
 * more ahead: one that holds already begins at each read's "now".
 */
function zonesKey(): string {
  const later = Date.now() + 86400000;
  return JSON.stringify(state.cubes.flatMap((c) => {
    const m = c.time_zone_mismatch;
    return m ? [[c.serial, m.time_zone, m.ahead_s, m.correctable, m.until || "", Date.parse(m.from) > later ? m.from : ""]] : [];
  }));
}

/** The key of the Cubes' differences as last seen; a poll that says the same reads nothing. */
let zones = "[]";

effect(() => {
  const key = zonesKey();
  untracked(() => {
    if (key === zones) return;
    zones = key;
    if (!isShown("system") || !can("apartments")) return; // shown next, the page reads them anew
    const n = session();
    loadApartments().catch((e: Error) => {
      if (n === session()) msg(t("apartments.loadFailed", { error: e.message }), false);
    });
  });
});
