// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/pages.ts
 *
 * The apps' connect page's page links (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the page links:
 * Servers, Add server and Settings"): the pages of the list (firstPage, pageNow), the row of page links that shows the one
 * chosen (renderPages, initPages, focusLinks) and the choice of a page (showPage).
 */

import { syncBack } from "./back";
import { search } from "./found";
import { $, APP_HASH, can, conn } from "./state";

// PAGE_VIEWS are the list's pages, in the row's order (src/connect.tsx):
// the Servers card's list, the Add card, and App settings, whose link the
// app has where it keeps settings.
const PAGE_VIEWS = ["servers", "add", "app"];

// firstPage is the page the list opens at, and Back returns to: Servers
// once a server is saved, Add server while none is.
export function firstPage(): string {
  return conn.servers.length > 0 ? "servers" : "add";
}

// pageNow is the page shown: the one chosen, else the first; App settings
// only where the app has them.
export function pageNow(): string {
  const p = conn.page;
  if (p === "app" && !can("settings")) return firstPage();
  return PAGE_VIEWS.includes(p!) ? p! : firstPage();
}

// renderPages shows the page chosen: the Servers card's list and its ↻
// for Servers, the Add card, or App settings, the row of page links with
// the one shown marked; and tells the app what is open (syncBack).
export function renderPages() {
  const now = pageNow();
  $("servers-body").classList.toggle("hidden", now !== "servers");
  $("probe-btn").classList.toggle("hidden", now !== "servers");
  $("add").classList.toggle("hidden", now !== "add");
  $("app-card").classList.toggle("hidden", now !== "app");
  if (conn.links) conn.links.show(now, can("settings"));
  syncBack();
}

// initPages draws the row of page links into the Servers card's head,
// where the bundle has it; a link chosen shows its page (showPage).
export function initPages() {
  const parts = window.MassimoParts;
  if (!parts || typeof parts.pageLinks !== "function") return;
  conn.links = parts.pageLinks($("page-links"), showPage);
}

// focusLinks gives the focus to the link of the page shown (found by its
// view, the row being drawn again a moment later), where a page
// closed or a server removed leaves it nowhere.
export function focusLinks() {
  const link = document.querySelector<HTMLElement>(`#page-links .page-link[data-view="${pageNow()}"]`);
  if (link) link.focus();
}

// showPage shows a page: a link chosen, Back, a server added; null is the
// first page. The Add page starts discovery, as it opens from a link; App
// settings are noted in the page's address, which the app loads again once
// it took another appearance (initApp), and the note goes with them. A page
// other than the first counts as open for Back (anyOpen); no page takes the
// focus, which stays on the link chosen.
export function showPage(view: string | null) {
  const was = pageNow();
  conn.page = view && view !== firstPage() ? view : null;
  const now = pageNow();
  if (now === was) {
    renderPages();
    return;
  }
  if (was === "add") showResult($("add-msg"), "", false);
  if (was === "app") {
    showResult($("app-msg"), "", false);
    history.replaceState(history.state, "", location.pathname + location.search);
  }
  if (now === "app") history.replaceState(history.state, "", location.pathname + location.search + APP_HASH);
  renderPages();
  if (now === "add") search();
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// TEMPORARY: each goes once the last section that reads it has moved, with connect.js.
Object.assign(window, { initPages });
// PERMANENT: the tests call these by their names (D37-A; test_connect.py, test_connect_logic.py); the plain rest reads them too.
Object.assign(window, { firstPage, pageNow, showPage });
