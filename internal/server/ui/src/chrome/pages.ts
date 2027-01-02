// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/chrome/pages.ts
 *
 * The pages of the main area as the page's skeleton has them (AP UiParts,
 * Block 14; VIEW_SECTION, VIEW_HASH, CARD_HASH and MENU_VIEWS of pages.js
 * before), handed to the pages' store (shared/pages.ts definePages) as the
 * chrome starts: each page's view, its address, the elements it shows, and
 * who may open it (System settings with one of its capabilities,
 * Maintenance with one of those or backup, update, restart, reboot,
 * settings, backup.server or backup.retry,
 * Software update being for all of them, the Cube's settings with cubes or with
 * pair, its pairing alone, System info with read; neither of these two for a
 * user the page reads no Cube route for, cubelessOf); the personal page's
 * cards with addresses of their own (those of the pages they were), My
 * profile for a user alone (profileOf of shared/me.ts), My stays for a user
 * that holds stays, Week programmes and Room settings with configure; and the pages of
 * ☰ in its order, each with its entry's id, its icon, the key of its
 * name, the class that hides it from a role that may not open it
 * (login.js applyCaps, style.css), and the beginnings of the keys of the
 * settings forms its page holds, whose unsaved state its entry shows
 * (shared/forms.ts). The entries of ☰ and who may open each are the shared
 * list of shared/menupages.ts, which the apps' ⋯ reads too.
 */

import { me, profileOf } from "../shared/me";
import { MENU_ENTRIES, type MenuPage } from "../shared/menupages";
import type { CardAddress, PageView } from "../shared/pages";

/** The page of ☰ with this view: its address and who may open it, which the shared list has (shared/menupages.ts). */
function menu(view: string): { hash: string; may: () => boolean } {
  const p = MENU_ENTRIES.find((e) => e.view === view);
  if (!p) throw new Error("no page of ☰ " + view);
  return { hash: p.hash, may: () => p.may(me.value) };
}

/** The pages, Rooms first: what each shows, hidden while another is. */
export const PAGE_VIEWS: PageView[] = [
  { view: "tiles", hash: "", shows: ["home-notice", "rooms-bar", "stay-home", "rooms", "units-slot"], hide: "view-hidden" },
  { view: "log", hash: menu("log").hash, shows: ["logview"] },
  { view: "me", hash: menu("me").hash, shows: ["me"] },
  { view: "system", ...menu("system"), shows: ["system"] },
  { view: "maint", ...menu("maint"), shows: ["maint-page"] },
  { view: "info", ...menu("info"), shows: ["info-page"] },
  { view: "cube", ...menu("cube"), shows: ["cube-page"] },
  { view: "programmes", ...menu("programmes"), shows: ["programmes"] },
  { view: "roomsettings", ...menu("roomsettings"), shows: ["roomsettings"] },
];

/** The personal page's cards with addresses of their own. */
export const CARD_ADDRESSES: CardAddress[] = [
  { hash: "#profile", card: "profile", view: "me", may: () => profileOf(me.peek()) },
  { hash: "#stays", card: "stays", view: "me", may: () => !!me.peek()?.has_stays },
  { hash: "#prefs", card: "prefs", view: "me" },
  { hash: "#notify", card: "notify", view: "me" },
];

/** The pages of ☰, in its order: the log, Week programmes, Room settings, the settings pages, Personal settings (shared/menupages.ts, which the apps' ⋯ reads too). */
export const MENU_PAGES: MenuPage[] = MENU_ENTRIES;

/** The pages of ☰ by group, in its order, a rule between the groups. */
export const MENU_GROUPS: MenuPage[][] = [...new Set(MENU_PAGES.map((p) => p.group))].map((g) => MENU_PAGES.filter((p) => p.group === g));

/** The settings pages, in ☰'s order, which each settings page's row lists. */
export const SETTINGS_PAGES: MenuPage[] = MENU_PAGES.filter((p) => p.group === "settings");
