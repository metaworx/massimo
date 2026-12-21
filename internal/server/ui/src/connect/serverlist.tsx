// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/serverlist.tsx
 *
 * The apps' connect page's list of servers as a part (AP AppPages v2.1, Block 28; serverRow and fillRow of list.ts drew the rows
 * by hand from <template id="tpl-server">): the rows, `li.server-row[data-id]`, each with its head's slot `.server-head`, which
 * MassimoParts.serverHead (serverhead.tsx) draws the name, the address, the badges and the ⋯ into. The part is mounted into the
 * emptied #server-list at the page's start (mountList, asserted as #sheets is) and drawn by drawList, which renderServers
 * (list.ts) calls at each of its moments, the old list's, with what it worked out of servers and probes at that moment; the
 * part reads no signal of the data (D41 decides whether it follows the data instead), so it draws as the hand-drawn list drew:
 * where renderServers was called, in the same task, the same rows by the id, in the order of the names shown.
 * A row is kept by its server's id as long as the server is in the list, and made anew where there was none; a row that went is
 * taken from the page with its head's hand-over made while it still stands (drawList's pre-removal, rowMenus.get(li)?.destroy(); the row's own cleanup is a second destroy, which does nothing). The open
 * settings panel is no child of the part's: the page puts its element in its row's end (settle, list.ts), which the part leaves
 * where it is.
 */

import { render } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { mounter } from "../shared/region";
import type { ServerHeadActions, ServerHeadHandle, ServerHeadState } from "./serverhead";
import { rowMenus } from "./list";
import { $ } from "./state";
import type { Server } from "./types";

/** What the list draws a row from: the server and what its head holds for it now. */
export interface ListRow {
  s: Server;
  state: ServerHeadState;
}

/** What the page's logic gives the part: what a row's head does (menu gives the head's handle), and what is done to a row each time it is drawn. */
export interface ListActs {
  actions: (id: string, menu: () => ServerHeadHandle) => ServerHeadActions;
  settle: (li: HTMLElement, s: Server) => void;
}

function Row({ row, acts }: { row: ListRow; acts: ListActs }) {
  const li = useRef<HTMLLIElement>(null);
  const head = useRef<HTMLDivElement>(null);
  const menu = useRef<ServerHeadHandle | null>(null);
  const id = row.s.id;
  // the head is made with the row; where the row goes, drawList destroys it first, while the row still stands (the focus goes on to the row beside), and this cleanup destroys it a second time, which does nothing
  useLayoutEffect(() => {
    const handle = window.MassimoParts.serverHead(head.current!, acts.actions(id, () => handle));
    menu.current = handle;
    rowMenus.set(li.current!, handle);
    return () => handle.destroy();
  }, [id, acts]);
  // handed what the server holds, and its settings kept under it while they are open, at each drawing
  useLayoutEffect(() => {
    menu.current!.show(row.state);
    acts.settle(li.current!, row.s);
  });
  // a long press on the row's button (not on the ⋯, nor on the settings under the head)
  const press = (ev: MouseEvent) => {
    if (!(ev.target as Element).closest(".server-open")) return;
    ev.preventDefault();
    menu.current!.open();
  };
  return (
    <li class="server-row" data-id={id} ref={li}>
      <div class="server-head" ref={head} onContextMenu={press} />
    </li>
  );
}

/**
 * placeRows puts the rows in the order given, each after the one before it, a row that is in its place not touched, as the
 * hand-drawn list did; a row made now is at the end first, as one made by hand was not yet in the list while the others were placed.
 */
function placeRows(box: HTMLElement, rows: ListRow[], fresh: string[]) {
  const have = new Map<string, Element>([...box.children].map((li) => [(li as HTMLElement).dataset.id!, li]));
  for (const id of fresh) box.appendChild(have.get(id)!);
  let prev: Element | null = null;
  for (const r of rows) {
    const li = have.get(r.s.id)!;
    const at: Element | null = prev ? prev.nextElementSibling : box.firstElementChild;
    if (at !== li) box.insertBefore(li, at);
    prev = li;
  }
}

/**
 * ServerList draws the rows. They are drawn in the order they were made in, which a drawing never changes, so that the part moves
 * none (a move takes the focus from a row's button, which the hand-drawn list's did where it moved a row, and nowhere else);
 * the order of the names is placeRows' (after the drawing), by the hand-drawn list's own steps.
 */
function ServerList({ box, rows, acts }: { box: HTMLElement; rows: ListRow[]; acts: ListActs | null }) {
  const made = useRef<string[]>([]);
  const want = new Map(rows.map((r) => [r.s.id, r]));
  made.current = made.current.filter((id) => want.has(id));
  const fresh = rows.map((r) => r.s.id).filter((id) => !made.current.includes(id));
  made.current.push(...fresh);
  useLayoutEffect(() => {
    if (acts) placeRows(box, rows, fresh);
  });
  return <>{acts && made.current.map((id) => <Row key={id} row={want.get(id)!} acts={acts} />)}</>;
}

/** The first drawing is the list's empty: the rows come with renderServers. */
const mount = mounter("server-list", () => <ServerList box={document.getElementById("server-list")!} rows={[]} acts={null} />);

/** mountList draws the list into the page's #server-list once, at its start, and says whether it could: the element is there and empty. */
export function mountList(): boolean {
  const box = document.getElementById("server-list");
  if (box && box.firstChild) throw new Error("connect.html's #server-list is not empty: the list draws into an empty element");
  return mount();
}

/**
 * drawList draws the rows, in the order given, now. The rows that went are taken first, in the page's order, each with its head's
 * hand-over made while it and the rows beside it still stand, as the hand-drawn loop took them (Preact would unmount them in the
 * order they were made, which hands the focus on from other neighbours where several go at once); the unmount that follows finds
 * the head emptied already and does nothing (the head's second destroy renders null into an empty host); no hand-over runs a
 * second time, the first render(null, host) having unmounted the ServerHead already.
 */
export function drawList(rows: ListRow[], acts: ListActs) {
  const box = $("server-list");
  const kept = new Set(rows.map((r) => r.s.id));
  for (const li of [...box.children] as HTMLElement[]) {
    if (kept.has(li.dataset.id!)) continue;
    rowMenus.get(li)?.destroy();
    li.remove();
  }
  render(<ServerList box={box} rows={rows} acts={acts} />, box);
}
