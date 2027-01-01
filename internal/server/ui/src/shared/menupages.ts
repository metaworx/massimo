// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/menupages.ts
 *
 * The pages of the server's ☰, in its order, each with its address, its
 * entry's id, its icon, the key of its name, the class that hides it from a
 * role that may not open it, the beginnings of the keys of the settings
 * forms its page holds, and who may open it (AP AppPages v1.4, Block 20,
 * F7): one list that the server's ☰ (chrome/pages.ts MENU_PAGES and
 * PAGE_VIEWS) and the apps' connect page's ⋯ (serverhead.tsx) both read, so
 * that they cannot differ. Who may open a page is asked of an answer of
 * GET /api/v1/me by the rules of shared/me.ts (which, with none known,
 * hold for all): the ☰ asks it of the page's own answer, the ⋯ of the
 * capabilities the app's session check kept for the server (menuPagesOf).
 * A Go test (TestMenuPagesMatchTheApp) holds the addresses equal to those
 * the Android app takes (ServerStore.PAGES).
 */

import type { Me } from "../api";
import { can, cubelessOf, settingsPageOf, systemOf } from "./me";

/** A page of ☰. */
export interface MenuPage {
  view: string;
  /** The page's address, as the server opens at it. */
  hash: string;
  id: string;
  icon: string;
  key: string;
  needs: string;
  forms: string[];
  /** Whether the answer of who is in may open it. */
  may: (m: Me | null) => boolean;
  /** Which of ☰'s groups it stands in, a rule between them; a settings page is listed on each settings page's row too. */
  group: "rooms" | "settings" | "own";
}

/** The pages of ☰, in its order: the log with Week programmes and Room settings (the rooms of every Cube), the settings pages, Personal settings. */
export const MENU_ENTRIES: MenuPage[] = [
  { view: "log", hash: "#log", id: "menu-log", icon: "icon-log", key: "nav.logTitle", needs: "", forms: [], may: () => true, group: "rooms" },
  { view: "programmes", hash: "#programmes", id: "menu-programmes", icon: "icon-week", key: "programmes.title", needs: "needs-configure needs-cube-route", forms: [], may: (m) => can("configure", m) && !cubelessOf(m), group: "rooms" },
  { view: "roomsettings", hash: "#roomsettings", id: "menu-roomsettings", icon: "icon-room", key: "roomsettings.title", needs: "needs-configure needs-cube-route", forms: [], may: (m) => can("configure", m) && !cubelessOf(m), group: "rooms" },
  { view: "cube", hash: "#cube", id: "menu-cube", icon: "icon-cube3d", key: "nav.cubeTitle", needs: "needs-cubes-or-pair needs-cube-route", forms: ["cube"], may: (m) => (can("cubes", m) || can("pair", m)) && !cubelessOf(m), group: "settings" },
  { view: "system", hash: "#system", id: "menu-system", icon: "icon-cog", key: "nav.settingsTitle", needs: "needs-system", forms: ["users", "roles", "providers", "integrations", "apartments", "mail"], may: (m) => settingsPageOf(m), group: "settings" },
  { view: "maint", hash: "#maintenance", id: "menu-maint", icon: "icon-tool", key: "nav.maintTitle", needs: "needs-maint", forms: ["serverbackups"], may: (m) => systemOf(m), group: "settings" },
  { view: "info", hash: "#info", id: "menu-info", icon: "icon-info", key: "nav.infoTitle", needs: "needs-read needs-cube-route", forms: [], may: (m) => can("read", m) && !cubelessOf(m), group: "settings" },
  { view: "me", hash: "#me", id: "menu-me", icon: "icon-user", key: "nav.userTitle", needs: "", forms: ["profile", "scheme"], may: () => true, group: "own" },
];

/**
 * menuPagesOf are the pages a session may open, in ☰'s order, from the
 * capabilities the app's check of it found (the connect page's ⋯): none for
 * a session not checked (null), since the page draws no server item for it.
 * A session is held in users mode only, so the answer is built as one.
 */
export function menuPagesOf(capabilities: string[] | null | undefined): MenuPage[] {
  if (!capabilities) return [];
  const m: Me = { mode: "users", capabilities };
  return MENU_ENTRIES.filter((p) => p.may(m));
}
