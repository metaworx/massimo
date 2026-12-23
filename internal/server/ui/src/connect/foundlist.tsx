// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/foundlist.tsx
 *
 * The servers discovery found, and the search's state, on the apps' connect page as a part (AP AppPages v2.1, Block 29; foundRow
 * and renderFound of found.ts drew them by hand, one row cloned from <template id="tpl-found"> each): the list of rows
 * `li.found-server[data-url]`, the line that says how the search goes (#found-state) and the button that searches again
 * (#search-btn). The Add card (addcard.tsx) draws it from the found list and the search's state, which are signals (AP
 * AppPages v2.2, Block 35). A row is kept by its address, which the list
 * holds one entry of (found.ts, AP AppPages v2.2, Block 32, D43-A), made anew where there was none, new rows at the end in the
 * order found, none moved; a row's name and address are written at each drawing, the state line and the button's busy turn as
 * the plain functions did (plainState, showWhere, setBusy), which the elements are left to. A row's Add adds the entry the list
 * holds for the row's address at the tap, with the name and the node last heard (whileBusy of components.js turns the button).
 * A row is two columns (AP AppPages v2.2, Block 31, D58-A): the text, which is the name with the badge beside it and the
 * address on a line of its own below, with the classes of a list row's head (listrow.tsx), and the Add button.
 * A server announced without TLS has the badge "http", and its Add takes no plain answer (add.ts; AP AppPages v2.2, Block 31,
 * D57-A).
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { addServer } from "./add";
import { Badge } from "../shared/badge";
import { hostOf, plainHTTP } from "./addresses";
import { plainState, search } from "./found";
import { showWhere } from "./list";
import { conn } from "./state";
import type { FoundServer } from "./types";

/** What the list draws: the servers found, how the search goes in words, and whether it runs. */
export interface FoundView {
  rows: FoundServer[];
  state: string;
  searching: boolean;
}

/** FoundRow is one found server's row. */
function FoundRow({ f }: { f: FoundServer }) {
  const where = useRef<HTMLSpanElement>(null);
  // the address is written at each drawing, or left out where it is the name (showWhere)
  useLayoutEffect(() => showWhere(where.current!, hostOf(f.url), f.name));
  return (
    <li class="found-server" data-url={f.url}>
      <span class="list-row-text">
        <span class="list-row-who">
          <span class="found-name list-row-title">{f.name}</span>
          {plainHTTP(f.url) && (
            <Badge kind="warn" text="http" title={t("connect.info.notPrivate")}>
              <span class="visually-hidden"> {t("connect.info.notPrivate")}</span>
            </Badge>
          )}
        </span>
        <span class="found-where list-row-sub mono muted small" ref={where} />
      </span>
      <button
        type="button"
        class="found-add"
        onClick={(ev) => {
          const add = ev.currentTarget as HTMLElement;
          // the entry the list holds for the row's address at the tap (AP AppPages v2.2, Block 32, D43-A)
          whileBusy(add, () => {
            const now = conn.found.find((x) => x.url === f.url);
            return now ? addServer([now.url], { name: now.name, node: now.node }) : Promise.resolve(false);
          });
        }}
      >
        {t("connect.addButton")}
      </button>
    </li>
  );
}

/** FoundList is the list, the state line and the button. */
export function FoundList({ view }: { view: FoundView }) {
  // the addresses of the rows, in the order they were first drawn, as the hand-drawn list's children were
  const made = useRef<string[]>([]);
  const state = useRef<HTMLSpanElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const rows = new Map(view.rows.map((f) => [f.url, f]));
  made.current = [...made.current.filter((url) => rows.has(url)), ...[...rows.keys()].filter((url) => !made.current.includes(url))];
  useLayoutEffect(() => {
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
