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
 * follow the stream while open. Escape closes the box alone, and a click or
 * the focus that leaves it closes it too.
 */

import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { boxArrows } from "../shared/boxarrows";
import { Float } from "../shared/float";
import { Icon } from "../shared/icon";
import { useLook } from "../shared/look";
import { MenuItem } from "../shared/menu";
import { setAddress, showAddress } from "../shared/pages";
import { cubePath } from "../shared/path";
import { completeEntries, FOLD_WINDOW_MS, foldSetpoints, readSetpoints, type SetpointEntry, type SetpointEvent, type SetpointPages } from "../shared/setpoints";
import { devicePartner, deviceSeen, SetpointLine } from "../shared/setpointline";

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
 * the room or device of the Cube cube; stale says that nobody waits any more (null then).
 */
async function readList(cube: string, query: string, stale: () => boolean): Promise<SetpointEntry[] | null> {
  const since = Date.now() - HOUR;
  const url = cubePath(cube) + "/log?setpoints=all&limit=" + PAGE + "&" + query;
  const pages = await readSetpoints({ rows: [], before: undefined, ended: false },
    async (before) => (await api<SetpointEvent[]>("GET", url + (before ? "&before=" + before : ""))) || [], PAGE,
    // three, and every row of the last hour: an entry that began in it is complete once a row older by the fold window is read
    (p) => complete(p).length >= LAST && (p.rows[0]?.time ?? since) < since - FOLD_WINDOW_MS, stale);
  if (!pages) return null;
  return complete(pages).filter((e, i) => i < LAST || e.first.time >= since).sort((a, b) => b.first.time - a.first.time);
}

/** found is the Cube cube's device of the radio address, as the page knows it while it shows that Cube's rooms. */
function found(cube: string, rf: string) {
  if (state.roomsOf !== cube) return undefined;
  return state.rooms.flatMap((r) => r.devices).find((d) => d.rf_address === rf) || state.unlisted.find((d) => d.rf_address === rf);
}

/** List is the box's content, drawn anew at each opening: it reads as it is drawn, and again at Try again. */
function List({ cube, query, grew }: { cube: string; query: string; grew: () => void }) {
  useLook();
  const [read, setRead] = useState<{ entries?: SetpointEntry[]; error?: string }>({});
  const [tries, setTries] = useState(0);
  // biome-ignore lint/correctness/useExhaustiveDependencies: tries is not read, but listed so that Try again reads again; grew only counts.
  useLayoutEffect(() => {
    let gone = false; // the box closed, at a sign-out too: no further page is read
    setRead({});
    readList(cube, query, () => gone).then((entries) => {
      if (!entries || gone) return;
      setRead({ entries });
      grew();
    }, (e: Error) => {
      if (gone) return;
      setRead({ error: e.message });
      grew();
    });
    return () => {
      gone = true;
    };
  }, [cube, query, tries]);
  const { entries, error } = read;
  return (
    <div class="sp-list" aria-live="polite" aria-busy={entries || error !== undefined ? "false" : "true"} onClick={(ev) => showHelp(ev, grew)}>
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
      {entries?.map((e) => <SetpointLine key={e.key} entry={e} device={deviceSeen(e.first, found(cube, e.first.rf))}
        partner={devicePartner(found(cube, e.first.partner))} menu />)}
    </div>
  );
}

/**
 * showHelp brings the help of "At the device", which opens in its line, into
 * sight: the box is placed for its new height (grew), and its text scrolled
 * to the help's end, or to its start where the help is higher than the text.
 */
function showHelp(ev: Event, grew: () => void) {
  const help = (ev.target as Element).closest(".sp-help");
  if (!help) return;
  // a frame for the help to be drawn, one for the box to be placed again
  requestAnimationFrame(() => {
    grew();
    requestAnimationFrame(() => {
      const text = help.nextElementSibling;
      const body = help.closest(".float-body");
      if (!body || !text?.getClientRects().length) return;
      const r = text.getBoundingClientRect();
      const b = body.getBoundingClientRect();
      const down = Math.min(r.bottom - b.bottom, r.top - b.top);
      if (down > 0) body.scrollTop += Math.ceil(down);
    });
  });
}

/** openView opens the log's view of the room or device, the focus on its title, as a link of the page would. */
function openView(cube: string, query: string) {
  if (state.serial !== cube) selectCube(cube); // the view is the header's Cube's
  setAddress("#log?setpoints=all&" + query);
  showAddress();
  window.MassimoParts.log.focusHead(); // another region's title, through its part
}

/**
 * SetpointsItem is the menu's item "Setpoint changes" with its box: of the
 * room with the uid room, else of the device with the S/N or radio address
 * device; name is what the box is named after.
 */
export function SetpointsItem({ cube, room, device, name }: { cube: string; room?: string; device?: string; name: string }) {
  const [open, setOpen] = useState(false);
  const [reads, setReads] = useState(0); // raised as the box's content has grown
  const button = useRef<HTMLButtonElement>(null);
  // Enter held on the item would press More … as its key repeats, the box just opened
  useLayoutEffect(() => {
    const menu = button.current?.closest("details");
    const once = (ev: KeyboardEvent) => {
      if (ev.key === "Enter" && ev.repeat && (ev.target as Element).closest(".menu-setpoints, .sp-box")) ev.preventDefault();
    };
    menu?.addEventListener("keydown", once);
    return () => menu?.removeEventListener("keydown", once);
  }, []);
  const query = room ? "room=" + encodeURIComponent(room) : "device=" + encodeURIComponent(device || "");
  const id = "setpoints-" + (room || device);
  return (
    <>
      <MenuItem cls="menu-setpoints" buttonRef={button} box={{ id, open }} label={t("setpoints.title")} keepOpen
        after={<Icon symbol="icon-chevron-down" cls="ni preset-caret" />} onClick={() => setOpen(!open)} />
      <div onKeyDown={boxArrows}>
        <Float button={button} id={id} cls="sp-box" align="left" open={open} onClose={() => setOpen(false)} focus=".sp-more" leave scrolls grown={reads}
          label={t("setpoints.titleOf", { name })} foot={<MenuItem cls="sp-more" label={t("setpoints.more")} onClick={() => openView(cube, query)} />}>
          <List cube={cube} query={query} grew={() => setReads((n) => n + 1)} />
        </Float>
      </div>
    </>
  );
}
