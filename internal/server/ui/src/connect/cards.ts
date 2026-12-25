// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/cards.ts
 *
 * The cards of the apps' connect page that are parts (AP AppPages v2.1, Block 29): the Add card (#add: the servers found and
 * the Add form), App settings (#app-card) and the server on the phone (#core-card), each drawn into its section of connect.html,
 * which stays in the skeleton with its `hidden` class, once at the page's start, as the sheets and the list are.
 */

import { mountApp } from "./appcard";
import { mountAdd } from "./addcard";
import { mountCore } from "./corecard";
import { $ } from "./state";

/**
 * mountCards draws the three cards into their sections and says whether it could: the elements are there, and empty, since a
 * part draws into an empty element.
 */
export function mountCards(): boolean {
  const boxes = [
    ["add", $("add")],
    ["app-card", $("app-card")],
    ["core-card", $("core-card")],
  ] as const;
  for (const [id, box] of boxes) {
    if (box && box.firstChild) throw new Error(`connect.html's #${id} is not empty: the card draws into an empty element`);
  }
  const added = mountAdd();
  const app = mountApp();
  const core = mountCore();
  return added && app && core;
}
