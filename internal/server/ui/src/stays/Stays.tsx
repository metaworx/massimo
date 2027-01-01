// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/stays/Stays.tsx
 *
 * 👤 → My stays as a part (AP Apartments v1.4, Block 9, part 9f), drawn once
 * into its card's body and updated in place: the user's own stays of any
 * date, read-only, each with its apartment's name ("Removed apartment" where
 * the apartment is gone), whether it is current, coming or past, and its
 * dates as local times of the apartment, which its zone says. The card is
 * shown to a user that holds stays (me.has_stays) alone.
 */

import type { MeStay } from "../api";
import { Badge } from "../shared/badge";
import { useLang } from "../shared/lang";
import { fmtLocal } from "../shared/time";
import { failed, ordered, stays } from "./store";

/** whenOf is a stay's dates in words: from and until, whichever it has. */
export function whenOf(s: MeStay): string {
  const from = s.starts_local ? fmtLocal(s.starts_local) : "";
  const to = s.ends_local ? fmtLocal(s.ends_local) : "";
  if (from && to) return t("stays.span", { start: from, end: to });
  if (from) return t("stays.from", { start: from });
  if (to) return t("stays.until", { end: to });
  return t("stays.noDates");
}

/** nameOf is the apartment a stay is in, "Removed apartment" where it is gone. */
export function nameOf(s: MeStay): string {
  return s.apartment ? s.apartment.name || s.apartment.key : t("stays.removed");
}

/** Stay is one stay's row. */
function Stay({ s }: { s: MeStay }) {
  return (
    <li class={"stay-row stay-" + s.state} data-state={s.state} data-stay={s.id}>
      <span class="stay-apartment">{nameOf(s)}</span>
      <Badge kind={s.state === "current" ? "ok" : "mode"} text={t("stays." + s.state)} />
      <span class="stay-when small">{whenOf(s)}</span>
      <span class="stay-zone muted small">{t("stays.zone", { zone: s.time_zone })}</span>
    </li>
  );
}

/** StaysCard is the card's content: its hint, then the stays or why there are none. */
export function StaysCard() {
  useLang();
  const list = stays.value;
  return (
    <>
      <p class="muted small">{t("stays.hint")}</p>
      {failed.value && <p class="notice small stays-failed" role="status">{t("stays.loadFailed", { error: failed.value })}</p>}
      {list && list.length === 0 && <p id="stays-empty" class="muted">{t("stays.empty")}</p>}
      {list && list.length > 0 && <ul id="stays-list" class="stays-list">{ordered(list).map((s) => <Stay key={s.id} s={s} />)}</ul>}
    </>
  );
}
