// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/addcard.tsx
 *
 * The page of the Add server link as a part (AP AppPages v2.1, Block 29; the markup of connect.html's #add): the servers found
 * on this network with the search's state (foundlist.tsx) and the Add form (addform.tsx), in the body of the card. The card's
 * section stays in the skeleton, its `hidden` class shown and taken away by showPage (renderPages); the part is drawn into it
 * once at the page's start (mountCards, cards.ts) and by renderFound, which draws the found list as found.ts' hand-drawn one was
 * brought up to date, at the same moments and in the same task.
 */

import { render } from "preact";
import { mounter } from "../shared/region";
import { AddForm } from "./addform";
import { FoundList, type FoundView } from "./foundlist";
import { conn } from "./state";

function AddCard({ view }: { view: FoundView | null }) {
  return (
    <div class="section-body">
      <h3 class="connect-sub">{t("connect.found")}</h3>
      <FoundList view={view} />
      <AddForm />
    </div>
  );
}

/** The first drawing is the card as the page starts: no server found, nothing said. */
export const mountAdd = mounter("add", () => <AddCard view={null} />);

/** renderFound brings the found servers up to date, and says how the search goes, now. */
export function renderFound() {
  let state = "";
  if (conn.searching) state = t("connect.searching");
  else if (conn.searchError) state = t("connect.searchFailed", { error: conn.searchError });
  else if (!conn.found.length) state = t("connect.foundNone");
  render(<AddCard view={{ rows: conn.found, state, searching: conn.searching }} />, document.getElementById("add")!);
}
