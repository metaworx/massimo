// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/foundlist.tsx
 *
 * The servers discovery found, and the search's state, on the apps' connect page as a part (AP AppPages v2.1, Block 29; foundRow
 * and renderFound of found.ts drew them by hand, one row cloned from <template id="tpl-found"> each): the list of rows
 * `li.found-server[data-url]`, the line that says how the search goes (#found-state) and the button that searches again
 * (#search-btn). It is drawn by renderFound (addcard.tsx) at each of its moments, in the same task, from what it was given
 * then, no signal of the data (D41 decides whether it follows the data instead), so that it draws as the hand-drawn list drew:
 * a row is taken by its address as the hand-drawn list took it from the DOM's children (see FoundList), and made anew where there was none, new rows at the end in
 * the order found, none moved; a row's name and address are written at each drawing, the state line and the button's busy turn
 * as the plain functions did (plainState, showWhere, setBusy), which the elements are left to. A row's Add adds the server as
 * found when the row was made, as the hand-drawn row's handler did (whileBusy of components.js turns the button).
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { addServer } from "./add";
import { hostOf } from "./addresses";
import { plainState, search } from "./found";
import { showWhere } from "./list";
import type { FoundServer } from "./types";

/** What the list draws: the servers found, how the search goes in words, and whether it runs. */
export interface FoundView {
  rows: FoundServer[];
  state: string;
  searching: boolean;
}

/** FoundRow is one found server's row; what Add adds is what the row was made with. */
function FoundRow({ f }: { f: FoundServer }) {
  const made = useRef(f);
  const where = useRef<HTMLSpanElement>(null);
  // the address is written at each drawing, or left out where it is the name (showWhere)
  useLayoutEffect(() => showWhere(where.current!, hostOf(f.url), f.name));
  return (
    <li class="found-server" data-url={f.url}>
      <span class="found-name">{f.name}</span>
      <span class="found-where mono muted small" ref={where} />
      <button
        type="button"
        class="found-add"
        onClick={(ev) => {
          const add = ev.currentTarget as HTMLElement;
          const m = made.current;
          whileBusy(add, () => addServer([m.url], { name: m.name, node: m.node }));
        }}
      >
        {t("connect.addButton")}
      </button>
    </li>
  );
}

/** A row of the list: an identity of its own, the address it was made for, and the server it last drew. */
interface Row {
  id: number;
  url: string;
  f: FoundServer;
}

/** FoundList is the list, the state line and the button; with no view, the list as the page starts: empty, nothing said, the button at rest. */
export function FoundList({ view }: { view: FoundView | null }) {
  const made = useRef<Row[]>([]);
  const seq = useRef(0);
  const state = useRef<HTMLSpanElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  // The hand-drawn list's algorithm, kept until the owner decides: the rows are taken by address from the DOM's children, the
  // last child of an address standing for it; an entry takes the row of its address out of that map, so a second entry at the same
  // address gets a row of its own; a row that no entry takes and the map does not hold (an earlier row at a doubled address) is
  // left behind, as it was drawn last, for good (so every drawing, a search's two included, leaves one more row behind while two entries share an address, and such a row shows the last name drawn into it while its Add adds the server it was made for); the rows the map still holds when the entries are done are removed.
  const byUrl = new Map<string, Row>();
  for (const r of made.current) byUrl.set(r.url, r);
  const next = [...made.current];
  for (const f of view ? view.rows : []) {
    let r = byUrl.get(f.url);
    byUrl.delete(f.url);
    if (!r) {
      r = { id: ++seq.current, url: f.url, f };
      next.push(r);
    }
    r.f = f;
  }
  made.current = next.filter((r) => !byUrl.has(r.url) || byUrl.get(r.url) !== r);
  useLayoutEffect(() => {
    if (!view) return;
    plainState(state.current!, view.state);
    setBusy(button.current, view.searching);
  });
  return (
    <>
      <ul id="found-list" class="found-servers">
        {made.current.map((r) => (
          <FoundRow key={r.id} f={r.f} />
        ))}
      </ul>
      <p class="found-line">
        <span id="found-state" class="muted small" role="status" ref={state} />{" "}
        <button type="button" id="search-btn" class="small" ref={button} onClick={() => search()}>
          {t("connect.searchAgain")}
        </button>
      </p>
    </>
  );
}
