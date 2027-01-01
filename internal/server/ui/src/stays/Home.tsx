// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/stays/Home.tsx
 *
 * What Rooms says to a user bounded by a stay or by its maker when it is in
 * no apartment (AP Apartments v1.4, Block 9, part 9f), in #stay-home: with
 * several apartments current and none chosen, a button for each; with none
 * current, that it has no current stay, when the next one starts in the
 * apartment's local time where it has one coming, and a way to the stays
 * where it has any, or that it has no apartment yet where it has none. Nothing
 * for a user in an apartment or one that is not bounded.
 */

import { useLang } from "../shared/lang";
import { can, me, scopeOf } from "../shared/me";
import { showView } from "../shared/pages";
import { fmtLocal } from "../shared/time";
import { coming, stays } from "./store";
import { nameOf } from "./Stays";

/** Home is the notice's content, nothing where the user is in an apartment or not bounded. */
export function Home() {
  useLang();
  const own = scopeOf();
  if (!own || state.apt) return null;
  if (own.length > 1) {
    if (!can("read")) return null;
    return (
      <div id="stay-choice" class="notice home-notice" role="status">
        <p class="home-notice-title">{t("stays.choose")}</p>
        <div class="stay-choice-buttons">
          {own.map((a) => (
            <button type="button" key={a.uid} class="stay-choice-button" data-uid={a.uid} onClick={() => selectApartment(a.uid, a.name || a.key)}>{a.name || a.key}</button>
          ))}
        </div>
      </div>
    );
  }
  if (own.length === 1) return null; // the one apartment the page lands in (settleApartment)
  const held = !!me.value?.has_stays;
  const next = coming(stays.value)[0];
  return (
    <div id="stay-none" class="notice home-notice" role="status">
      <p class="home-notice-title">{t(held ? "stays.noCurrent" : "stays.noneYet")}</p>
      {next && next.starts_local && (
        <p class="home-notice-detail small">{t("stays.next", { apartment: nameOf(next), start: fmtLocal(next.starts_local), zone: next.time_zone })}</p>
      )}
      {held && <button type="button" id="stay-show" onClick={() => showView("me", "push", "stays")}>{t("stays.show")}</button>}
    </div>
  );
}
