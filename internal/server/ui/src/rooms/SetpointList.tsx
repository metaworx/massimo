// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/SetpointList.tsx
 *
 * "Setpoint changes" in a room's or an RT's or WT's menu ⋯ (AP
 * SetpointHistory v1.3, Block 7): an item that opens a box under it
 * (shared/float.tsx) with the last three changes, and every one of the last
 * hour, and "More …", which opens the log's view of the room or device. The
 * list is read from the log at each opening, a page at a time, until those
 * entries are complete or the log ends (shared/setpoints.ts); it does not
 * follow the stream while open. The box closes with its menu, by Escape
 * alone, and where the focus or a click leaves it.
 */

import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { Float } from "../shared/float";
import { Icon } from "../shared/icon";
import { useLook } from "../shared/look";
import { MenuItem } from "../shared/menu";
import { setAddress, showAddress } from "../shared/pages";
import { session, stillSession } from "../shared/session";
import { completeEntries, FOLD_WINDOW_MS, foldSetpoints, readSetpoints, type SetpointEntry, type SetpointEvent, type SetpointPages } from "../shared/setpoints";
import { deviceSeen, SetpointLine } from "../shared/setpointline";

/** The changes the list shows at least, the time whose changes it shows all of, and the rows one read asks for. */
const LAST = 3;
const HOUR = 60 * 60 * 1000;
const PAGE = 100;

/** complete are the entries of what was read that no older row can join, the one with the newest row first. */
function complete(p: SetpointPages): SetpointEntry[] {
  return completeEntries(foldSetpoints(p.rows, () => ""), p.rows[0]?.time, p.ended);
}

/**
 * readList reads the list's entries, the newest change first: query names
 * the room or device; stale says that nobody waits any more (null then).
 */
async function readList(query: string, stale: () => boolean): Promise<SetpointEntry[] | null> {
  const since = Date.now() - HOUR;
  const url = base() + "/log?setpoints=all&limit=" + PAGE + "&" + query;
  const pages = await readSetpoints({ rows: [], before: undefined, ended: false },
    async (before) => (await api<SetpointEvent[]>("GET", url + (before ? "&before=" + before : ""))) || [], PAGE,
    // three, and every row of the last hour: an entry that began in it is complete once a row older by the fold window is read
    (p) => complete(p).length >= LAST && (p.rows[0]?.time ?? since) < since - FOLD_WINDOW_MS, stale);
  if (!pages) return null;
  return complete(pages).filter((e, i) => i < LAST || e.first.time >= since).sort((a, b) => b.first.time - a.first.time);
}

/** found is the header Cube's device of the radio address, as the page knows it. */
function found(rf: string) {
  return state.rooms.flatMap((r) => r.devices).find((d) => d.rf_address === rf) || state.unlisted.find((d) => d.rf_address === rf);
}

/** List is the box's content, drawn anew at each opening: it reads as it is drawn, and again at Try again. */
function List({ query, onRead }: { query: string; onRead: () => void }) {
  useLook();
  const [read, setRead] = useState<{ entries?: SetpointEntry[]; error?: string }>({});
  const [tries, setTries] = useState(0);
  // biome-ignore lint/correctness/useExhaustiveDependencies: tries is not read, but listed so that Try again reads again; onRead only counts.
  useLayoutEffect(() => {
    let gone = false;
    const n = session();
    const stale = () => gone || !stillSession(n);
    setRead({});
    readList(query, stale).then((entries) => {
      if (!entries || stale()) return;
      setRead({ entries });
      onRead();
    }, (e: Error) => {
      if (stale()) return;
      setRead({ error: e.message });
      onRead();
    });
    return () => {
      gone = true;
    };
  }, [query, tries]);
  const { entries, error } = read;
  return (
    <div class="sp-list" aria-busy={entries || error !== undefined ? "false" : "true"}>
      {!entries && error === undefined && <p class="sp-none muted">{t("setpoints.loading")}</p>}
      {error !== undefined && (
        <>
          <p class="sp-failed" role="alert">{t("log.cannotLoad", { error })}</p>
          <MenuItem cls="sp-retry" label={t("setpoints.retry")} keepOpen onClick={() => {
            // this button goes with the failure: the focus on the box's other one
            document.activeElement?.closest(".sp-box")?.querySelector<HTMLElement>(".sp-more")?.focus();
            setTries(tries + 1);
          }} />
        </>
      )}
      {entries && !entries.length && <p class="sp-none muted">{t("setpoints.none")}</p>}
      {entries?.map((e) => <SetpointLine key={e.key} entry={e} device={deviceSeen(e.first, found(e.first.rf))} menu />)}
    </div>
  );
}

/** arrows moves between the box's buttons with ArrowDown and ArrowUp, round at the ends, and keeps the keys from the menu's own arrows; the box's text scrolls by them. */
function arrows(ev: KeyboardEvent) {
  if (ev.key !== "ArrowDown" && ev.key !== "ArrowUp") return;
  ev.stopPropagation();
  const items = [...(ev.currentTarget as HTMLElement).querySelectorAll<HTMLButtonElement>("button")];
  const i = items.indexOf(document.activeElement as HTMLButtonElement);
  if (i < 0) return;
  ev.preventDefault();
  items[(i + (ev.key === "ArrowDown" ? 1 : -1) + items.length) % items.length].focus();
}

/** openView opens the log's view of the room or device, the focus on its title, as a link of the page would. */
function openView(query: string) {
  setAddress("#log?setpoints=all&" + query);
  showAddress();
  window.MassimoParts.log.focusHead(); // another region's title, through its part
}

/**
 * SetpointsItem is the menu's item "Setpoint changes" with its box: of the
 * room with the uid room, else of the device with the S/N or radio address
 * device; name is what the box is named after.
 */
export function SetpointsItem({ room, device, name }: { room?: string; device?: string; name: string }) {
  const [open, setOpen] = useState(false);
  const [reads, setReads] = useState(0); // the reads ended: the box has grown
  const button = useRef<HTMLButtonElement>(null);
  // the box goes with its menu, also one that another item closed
  useLayoutEffect(() => {
    const menu = button.current?.closest("details");
    const closed = () => {
      if (!menu?.open) setOpen(false);
    };
    menu?.addEventListener("toggle", closed);
    return () => menu?.removeEventListener("toggle", closed);
  }, []);
  const query = room ? "room=" + encodeURIComponent(room) : "device=" + encodeURIComponent(device || "");
  const id = "setpoints-" + (room || device);
  return (
    <>
      <MenuItem cls="menu-setpoints" buttonRef={button} box={{ id, open }} label={t("setpoints.title")} keepOpen
        after={<Icon symbol="icon-chevron-down" cls="ni preset-caret" />} onClick={() => setOpen(!open)} />
      <div onKeyDown={arrows}>
        <Float button={button} id={id} cls="sp-box" align="left" open={open} onClose={() => setOpen(false)} focus=".sp-more" leave scrolls grown={reads}
          label={t("setpoints.titleOf", { name })} foot={<MenuItem cls="sp-more" label={t("setpoints.more")} onClick={() => openView(query)} />}>
          <List query={query} onRead={() => setReads((n) => n + 1)} />
        </Float>
      </div>
    </>
  );
}
