// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/stays/index.tsx
 *
 * The stays of a user bounded by a stay or by its maker as parts (AP
 * Apartments v1.4, Block 9, part 9f): what Rooms says where the user is in no
 * apartment, drawn once into #stay-home, and 👤 → My stays into
 * #stays-sec, both updated in place. The stays are read for a user that holds
 * some each time who is in is read (app.js followScope calls
 * MassimoParts.stays.follow) and each time the personal page is shown.
 */

import { onView } from "../shared/pages";
import { mounter, register } from "../shared/region";
import { Home } from "./Home";
import { StaysCard } from "./Stays";
import { forgetStays, loadStays } from "./store";

const mountHome = mounter("stay-home", () => <Home />);
mountHome();
const mountCard = mounter("stays-sec", () => <StaysCard />);
mountCard();

onView("me", () => void loadStays());

/** The functions the plain code calls, MassimoParts.stays. */
const parts = register("stays", {
  /** follow reads the user's stays where who is in holds some, and forgets them where it does not (app.js followScope, at each read of who is in). */
  follow(): void {
    void loadStays();
  },
});

/** MassimoParts.stays, as index.ts declares it. */
export type StaysPart = typeof parts;

/** signedOut forgets the stays of the user who was signed in (MassimoParts.signedOut, index.ts). */
export const signedOut = forgetStays;
