// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/header/Choice.tsx
 *
 * The choice of apartments in the header, a menu of the page (the shared
 * Picker), drawn where there is an apartment (AP Apartments v1.4, Block 7c;
 * no Cube is chosen here, AP HomePage, Block 8). For who reads Cubes and
 * holds apartments: "Cubes" first, which shows the Cubes' cards again, then
 * the apartments, each with the house and its name; choosing one shows its
 * rooms in place of the Cubes' cards. For a user limited to apartments its
 * own apartments alone, and nothing where there is nothing else to choose.
 * Closed it shows the house and the apartment's name, or "Apartments" while
 * the Cubes show; folded (fold.ts) the house alone.
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { CubeIcon } from "../model/cube";
import { useHandover } from "../shared/handover";
import { Picker, type PickEntry } from "../shared/menu";
import { APARTMENT_ICON, Icon } from "../shared/icon";
import { can, cubelessOf, scopeOf } from "../shared/me";
import { useLook } from "../shared/look";
import { isShown } from "../shared/pages";
import { type Listed, listed, loadApartments } from "./store";

/** The values of the apartments' entries begin with this. */
const APT = "apt:";

/** CUBES is the value of the entry that leads back to the Cubes' cards. */
const CUBES = "cubes";

/** aptEntry is an apartment's entry: the house, its name (its key without one), its key under it where it has a name. */
function aptEntry(a: Listed): PickEntry {
  return { value: APT + a.uid, label: a.name || a.key, sub: a.name ? a.key : "", icon: <Icon symbol={APARTMENT_ICON} cls="ni cube-icon" /> };
}

/** pick acts on a choice: back to the Cubes' cards, or an apartment. */
function pick(v: string): void {
  if (v === CUBES) {
    showCubes();
    requestAnimationFrame(() => isShown("tiles") && window.scrollTo(0, 0)); // the Cubes' cards from their top, as an apartment's
    return;
  }
  const a = listed().find((x) => APT + x.uid === v);
  selectApartment(v.slice(APT.length), a ? a.name || a.key : "");
  window.MassimoParts.rooms.showCard(v);
}

/** Choice is the choice of apartments. */
export function Choice() {
  useLook();
  const apt = state.apt;
  const limited = cubelessOf();
  // a holder of apartments and read (the routes need both), or a user bounded by a stay or its maker, with its own apartments from me.scope
  if (!(can("apartments") || scopeOf()) || !can("read")) return null;
  const own = listed();
  if (!own.length && !apt) return null; // no apartment: no choice
  if (limited && (own.length === 0 || (own.length === 1 && apt?.uid === own[0].uid))) return null; // nothing else to choose
  const entries: PickEntry[] = own.map(aptEntry);
  if (!limited) entries.unshift({ value: CUBES, label: t("home.title"), icon: <CubeIcon /> });
  const name = apt ? apt.name || apt.uid : t("header.apartments");
  return (
    <Menu entries={entries} value={apt ? APT + apt.uid : CUBES} name={name} aria={apt ? t("header.apartmentChoice", { name }) : name} />
  );
}

/** Menu is the choice as drawn; as it goes with the focus in it, the last apartment gone, the focus moves to Home's title or ⌂. */
function Menu({ entries, value, name, aria }: { entries: PickEntry[]; value: string; name: string; aria: string }) {
  const own = useRef<Element | null>(null);
  useLayoutEffect(() => {
    own.current = document.getElementById("apartment-menu");
  });
  useHandover(own, { fallback: () => [document.getElementById("rooms-title"), document.getElementById("view-tiles")] });
  return (
    <Picker id="apartment-menu" cls="apartment-menu" summaryId="apartment-choice" summaryCls="apartment-choice" entries={entries} value={value} onPick={pick}
      onOpen={() => void loadApartments().catch(() => {})}
      shown={{
        icon: <Icon symbol={APARTMENT_ICON} cls="ni cube-icon" />,
        label: name,
        title: name,
        aria,
      }} />
  );
}
