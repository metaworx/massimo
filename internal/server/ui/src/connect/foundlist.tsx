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
 * a row is kept by its address as long as the server is found there, and made anew where there was none, new rows at the end in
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

/** FoundList is the list, the state line and the button; with no view, the list as the page starts: empty, nothing said, the button at rest. */
export function FoundList({ view }: { view: FoundView | null }) {
  const made = useRef<string[]>([]);
  const state = useRef<HTMLSpanElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const rows = new Map<string, FoundServer>((view ? view.rows : []).map((f) => [f.url, f]));
  // the rows are drawn in the order they were made in, which a drawing never changes: the hand-drawn list put a new row at the end and moved none
  made.current = made.current.filter((url) => rows.has(url));
  for (const url of rows.keys()) if (!made.current.includes(url)) made.current.push(url);
  useLayoutEffect(() => {
    if (!view) return;
    plainState(state.current!, view.state);
    setBusy(button.current, view.searching);
  });
  return (
    <>
      <ul id="found-list" class="found-servers">
        {made.current.map((url) => (
          <FoundRow key={url} f={rows.get(url)!} />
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
