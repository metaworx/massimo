// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/addcard.tsx
 *
 * The page of the Add server link as a part (AP AppPages v2.1, Block 29; the markup of connect.html's #add): the servers found
 * on this network with the search's state (foundlist.tsx) and the Add form (addform.tsx), in the body of the card. The card's
 * section stays in the skeleton, its `hidden` class shown and taken away by showPage (renderPages); the part is drawn into it
 * once at the page's start (mountCards, cards.ts) and follows conn's found list and search state, which are signals (AP
 * AppPages v2.2, Block 35).
 */

import { mounter } from "../shared/region";
import { AddForm } from "./addform";
import { FoundList } from "./foundlist";
import { conn } from "./state";

function AddCard() {
  let state = "";
  if (conn.searching) state = t("connect.searching");
  else if (conn.searchError) state = t("connect.searchFailed", { error: conn.searchError });
  else if (!conn.found.length) state = t("connect.foundNone");
  return (
    <div class="section-body">
      <h3 class="connect-sub">{t("connect.found")}</h3>
      <FoundList view={{ rows: conn.found, state, searching: conn.searching }} />
      <AddForm />
    </div>
  );
}

export const mountAdd = mounter("add", () => <AddCard />);
