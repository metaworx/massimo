// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/header/index.tsx
 *
 * The header as parts (AP UiParts, Block 6): the pile, every Cube's
 * problems led by the server's sign (AP GlobalMenu, Blocks 12 and 14); the
 * choice of apartments; the
 * line about the certificate; and the home notice on Rooms, each drawn
 * once into its place in the page and updated in place; and the row's
 * fold where it is short (fold.ts). The plain code
 * calls MassimoParts.header where a plain field the header shows changed
 * (header.js renderServerSign and renderTLS, home.js renderHomeNotice and
 * addFound, a change of language or of the icons, which folds the row
 * anew). The logo, the version and the pages stay plain, in elements the
 * parts leave alone.
 */

import type { CertStatus } from "../api";
import type { ServerEvent } from "../model/event";
import { mounter, register } from "../shared/region";
import { batch } from "@preact/signals";
import { AppOld } from "./AppOld";
import { Choice } from "./Choice";
import { nowAgain } from "./clock";
import { watchFold } from "./fold";
import { HomeNotice } from "./HomeNotice";
import { Pile } from "./Pile";
import { TlsNotice } from "./Tls";
import { cert, forgetApartments, listed, loadApartments, pinned } from "./store";

/** The header's places, each the element of the page with the id, and what is drawn there. */
const mounts = [
  mounter("header-pile", () => <Pile />),
  mounter("header-apartment", () => <Choice />),
  mounter("tls-slot", () => <TlsNotice />),
  mounter("home-notice", () => <HomeNotice />),
  mounter("app-old-slot", () => <AppOld />),
];

/**
 * serverEvent reads the choice's apartments again where one was added, changed or removed, here or elsewhere, and at a resync of the
 * stream (MassimoParts.serverEvent): the choice is drawn only where there is one.
 */
export function serverEvent(ev: ServerEvent): void {
  const action = ev.kind === "change" ? String(ev.summary?.action || "") : "";
  if (ev.kind === "resync" || /^apartment\.(add|update|remove)$/.test(action)) void loadApartments().catch(() => {});
}

/** signedOut forgets the apartments the choice listed (MassimoParts.signedOut, index.ts). */
export const signedOut = forgetApartments;

/** The functions the plain code calls, MassimoParts.header. */
const header = register("header", {
  /** render takes a load of the page's state (every plain render… of the header): the parts follow the data themselves, the server's last answer counted from now. */
  render(): void {
    for (const m of mounts) m();
    // the reads' times from now, not from the clock's last second
    nowAgain();
    // the row folded anew where the pile's icons change its width
    watchFold();
  },
  /** loadApartments reads the apartments the Cube choice lists, for a holder of apartments each time the choice opens and where the page restores an apartment (app.js init); a failed read leaves the list. */
  loadApartments(): Promise<void> {
    return loadApartments();
  },
  /** apartmentName is the name the choice's list has for an apartment (its key without one), "" where the list lacks it (app.js selectApartment). */
  apartmentName(uid: string): string {
    const a = listed().find((x) => x.uid === uid);
    return a ? a.name || a.key : "";
  },
  /** tls takes GET /healthz's tls, null without TLS, and whether the app pinned its fingerprint (renderTLS). */
  tls(tls: CertStatus | null, inApp = false): void {
    for (const m of mounts) m();
    batch(() => {
      cert.value = tls;
      pinned.value = inApp;
    });
  },
});

/** MassimoParts.header, as index.ts declares it. */
export type HeaderPart = typeof header;
