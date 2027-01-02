// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/chrome/index.tsx
 *
 * The page's chrome (AP UiParts, Block 14), a region of its own, drawn
 * once into its places as parts.js loads: the header's page buttons with
 * ☰ (Menu.tsx), into the header's nav; each page's row kept at the top
 * (Bar.tsx), into its [data-bar] place; the section cards' badges and
 * pills, their folds wired (Cards.tsx, shared/card.ts); the header kept
 * at the top and compacted as the page scrolls, and back to top
 * (scroll.ts, ToTop.tsx). The pages it shows are the store of
 * shared/pages.ts, which it first hands the page's pages (pages.ts). The
 * log tells its unseen and open alerts and their tone through
 * MassimoParts.chrome.log (the log's part, log/alerts.ts renderLogSign), header.js the server's version and
 * whether the password fields offer their eye. No region may import another: it knows
 * the forms through shared/forms.ts alone.
 */

import { render } from "preact";
import { showCard, wireCards } from "../shared/card";
import { definePages } from "../shared/pages";
import { register } from "../shared/region";
import { appMin } from "../shared/app";
import { drawBars } from "./Bar";
import { drawCards } from "./Cards";
import { Nav } from "./Menu";
import { CARD_ADDRESSES, PAGE_VIEWS } from "./pages";
import { stickyHeader } from "./scroll";
import { commonOn, reveal } from "../shared/password";
import { version } from "../shared/server";
import { logSign } from "./store";
import { ToTop } from "./ToTop";

// the pages handed to their store first; drawn once into the places the
// page has for them; the cards' folds wired; the header kept at the top
definePages(PAGE_VIEWS, CARD_ADDRESSES);
const nav = document.getElementById("nav");
if (nav) render(<Nav />, nav);
wireCards();
drawCards();
drawBars(); // after the cards: System info's badges are its row's
stickyHeader();
const toTopSlot = document.getElementById("to-top-slot");
if (toTopSlot) render(<ToTop />, toTopSlot);

/** The functions the plain code calls, MassimoParts.chrome. */
const chrome = register("chrome", {
  /**
   * log takes the log's open alerts: how many are unseen, how many open,
   * the worst open one's tone, and whether older ones follow those
   * counted ("1000+", AP AlertsStored, D4-A), for ☰'s mark, count and name and its
   * Log entry (log/alerts.ts renderLogSign; AP OpenAlerts, D9-A).
   */
  log(unseen: number, open: number, tone: "" | "warn" | "bad", more = false): void {
    const was = logSign.peek();
    if (was.unseen !== unseen || was.open !== open || was.tone !== tone || was.more !== more) logSign.value = { unseen, open, tone, more };
  },
  /** version takes the server's whole version, ☰'s first row (header.js checkVersion). */
  version(v: string): void {
    version.value = v;
  },
  /** reveal takes whether the password fields offer their eye, /healthz's password_reveal, before anyone signs in (header.js checkVersion; AP MobileApp, D84-A). */
  reveal(on: boolean): void {
    if (reveal.peek() !== on) reveal.value = on;
  },
  /**
   * appMin takes /healthz's app_contract.min, the lowest app contract number the page works with, 0 for none, at each look
   * (header.js checkVersion), so that a server restarted with a higher one shows its notice at the next poll (header/AppOld.tsx,
   * signin/Card.tsx; AP AppPages v1.4, Block 22, D30-F).
   */
  appMin(min: number): void {
    if (appMin.peek() !== min) appMin.value = min;
  },
  /** commonPasswords takes whether a common password is to be refused, /healthz's common_passwords, before anyone signs in (header.js checkVersion). */
  commonPasswords(on: boolean): void {
    if (commonOn.peek() !== on) commonOn.value = on;
  },
  /** showCard brings the card of the id into view, opened, the focus on its heading (components.js showCard). */
  showCard(id: string, instant?: boolean): void {
    showCard(id, instant);
  },
});

/** MassimoParts.chrome, as index.ts declares it. */
export type ChromePart = typeof chrome;
