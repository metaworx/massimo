// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/log/Log.tsx
 *
 * The log's page (AP UiParts, Block 11, in place of log.js' initLog and
 * the markup of partials/log-view.html): its head with the title, the text filter, the choices
 * of Cubes, kind, source or device, level, who and how far back, Clear
 * and one button, Mark shown as seen or Show all alerts (AP OpenAlerts,
 * D5-A, D6-A); the lines, newest first; and Older events. Under Open
 * alerts the range choice is hidden (D3-A), and so is Older but where older
 * open alerts follow, which it then reads; and under this
 * Cube, while it leaves open alerts out, the Cubes choice is amber and,
 * where it has none to show, the lines give way to "Check all Cubes for
 * more alerts" with its button (D4-A). Drawn
 * once into its section and updated in place: a new line adds its
 * element and builds no other, and draws its block alone (blocks.ts);
 * each line's element is kept while it is the same event, and the
 * scroll moves as log.js moved it (store.ts). While the address asks for
 * the setpoint changes, their view stands in the log's place (Setpoints.tsx).
 */

import type { VNode } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { Select, TextField } from "../shared/field";
import { blocks } from "./blocks";
import { loadOlderAlerts, logAlerts } from "./alerts";
import { clearOff, cubeOptions, cubeValue, cubesHidden, cubesMore, deviceOptions, deviceValue, kindOptions, levelOptions, rangeOptions, userOptions, usersHidden } from "./choices";
import { LOG_COUNT_RANGE, LOG_LEVEL_CHOICES, LOG_OPEN, LOG_RANGES } from "./kinds";
import { Line } from "./Line";
import type { LogLine } from "./lines";
import { Setpoints } from "./Setpoints";
import { logState } from "./state";
import {
  chooseCubes, clearLogFilter, drawn, filterTyped, headButton, loadOlder, logChoicesChanged, markFocus, markShownLogSeen, scrolled, setBox, showAllAlerts,
  view,
} from "./store";
import { useLook } from "../shared/look";

/** The element of each line, made once: the list's drawing hands Preact the same element again, which it leaves as it is. */
const made = new WeakMap<LogLine, VNode>();

/** lineEl is a line's element, by its key (store.ts keyLines). */
function lineEl(line: LogLine): VNode {
  let el = made.get(line);
  if (!el) {
    el = <Line key={line.key} line={line} />;
    made.set(line, el);
  }
  return el;
}

/** Block is a block of lines (blocks.ts): its lines' elements, standing in the box itself. */
function Block({ lines }: { lines: LogLine[] }) {
  return <>{lines.map(lineEl)}</>;
}

/** blockEl makes a block's element. */
function blockEl(id: number, lines: LogLine[]): VNode {
  return <Block key={"b" + id} lines={lines} />;
}

/** CheckAll stands for the lines under Open alerts where this Cube has none to show and leaves others out: its text, and the button that sets All Cubes (D4-A). */
function CheckAll() {
  useLook();
  return (
    <div class="log-check-all">
      <p>{t("log.checkAllCubes")}</p>
      <button type="button" onClick={() => chooseCubes("all")}>
        {t("log.showAllCubes")}
      </button>
    </div>
  );
}

/** Pending says, under Open alerts, that the server is working them out, after an update or a restore: the page asks again as it polls (AP AlertsStored, D7-A). */
function Pending() {
  useLook();
  if (logState.level !== LOG_OPEN || !logAlerts.pending) return null;
  return (
    <p id="log-pending" class="log-check-all" role="status">
      {t("log.alertsPending")}
    </p>
  );
}

/** Lines are the lines drawn, newest first, in blocks, in the box whose scroll the store moves; under Open alerts with none of this Cube's, CheckAll. */
function Lines() {
  const ref = useRef<HTMLDivElement>(null);
  const lines = view.value;
  const checkAll = lines.length === 0 && cubesMore() > 0;
  useLayoutEffect(() => {
    setBox(ref.current);
    return () => setBox(null);
  }, []);
  // after every drawing of the lines: the scroll steps their change queued
  useLayoutEffect(() => {
    drawn();
  });
  return (
    <div id="log-lines" class="log-lines" ref={ref} onScroll={(ev) => scrolled(ev.currentTarget.scrollTop)}>
      {blocks(lines, logState.lines, blockEl)}
      {checkAll && <CheckAll />}
    </div>
  );
}

/** Older shows whether Older can page further back; the newest LOG_COUNT have no Older, a time range pages back within it. Under Open alerts it stands while older ones follow and reads them (AP AlertsStored, D4-A). */
function Older() {
  useLook();
  if (logState.level === LOG_OPEN) {
    return (
      <div class={"log-older" + (logAlerts.more ? "" : " hidden")}>
        <button type="button" id="log-older" class="subtle" disabled={logState.loading} onClick={() => loadOlderAlerts()}>
          {t("log.olderAlerts")}
        </button>
      </div>
    );
  }
  const can = logState.more && logState.cursor !== null;
  return (
    <div class={"log-older" + (logState.range === LOG_COUNT_RANGE ? " hidden" : "")}>
      <button type="button" id="log-older" class="subtle" disabled={!can || logState.loading} onClick={() => loadOlder()}>
        {t(can ? "log.older" : "log.noOlder")}
      </button>
    </div>
  );
}

/** Head is the log's head: the title, the filter, the choices, Clear, and Mark shown as seen or Show all alerts (headButton). */
function Head() {
  useLook();
  const open = logState.level === LOG_OPEN;
  const button = headButton.value;
  const searchRef = useRef<HTMLInputElement>(null);
  const titleRef = useRef<HTMLHeadingElement>(null);
  const toSearch = markFocus.value === "search";
  const toTitle = markFocus.value === "head";
  // the focus handed on from the last Mark seen or Settle, in the drawing's own turn
  useLayoutEffect(() => {
    if (!toSearch) return;
    if (searchRef.current) searchRef.current.focus();
    markFocus.value = null; // taken, field or not
  }, [toSearch]);
  // the focus asked for the title from another page (focusHead), in the drawing that shows it
  useLayoutEffect(() => {
    if (!toTitle) return;
    if (titleRef.current) titleRef.current.focus();
    markFocus.value = null;
  }, [toTitle]);
  return (
    <header class="tile-head">
      <h2 ref={titleRef} tabIndex={-1}>{t("log.title")}</h2>
      <TextField row={false} id="log-filter" type="search" aria={t("log.filterAria")} placeholder={t("log.filter")} value={logState.filter} set={filterTyped} inputRef={searchRef} />
      <Select row={false} id="log-cubes" aria={t("log.cubesAria")} selectCls={cubesHidden() ? "hidden" : cubesMore() ? "log-cubes-more" : undefined} options={cubeOptions()}
        value={cubeValue()} onChange={chooseCubes} />
      <Select row={false} id="log-kind" aria={t("log.kindAria")} options={kindOptions()} value={logState.kind}
        onChange={(v) => {
          logState.kind = v;
          logChoicesChanged();
        }} />
      <Select row={false} id="log-device" aria={t("log.deviceAria")} options={deviceOptions()} value={deviceValue()}
        onChange={(v) => {
          logState.source = v.startsWith("src:") ? v.slice(4) : "";
          logState.device = v.startsWith("src:") ? "" : v;
          logChoicesChanged();
        }} />
      <Select row={false} id="log-level" aria={t("log.levelAria")} options={levelOptions()} value={logState.level}
        onChange={(v) => {
          logState.level = LOG_LEVEL_CHOICES.includes(v) ? v : "info";
          logChoicesChanged();
        }} />
      <Select row={false} id="log-user" aria={t("log.userAria")} selectCls={usersHidden() ? "hidden" : undefined} options={userOptions()} value={logState.user}
        onChange={(v) => {
          logState.user = v;
          logChoicesChanged();
        }} />
      <Select row={false} id="log-range" aria={t("log.rangeAria")} selectCls={open ? "hidden" : undefined} options={rangeOptions()} value={logState.range}
        onChange={(v) => {
          logState.range = LOG_RANGES.includes(v) ? v : LOG_COUNT_RANGE;
          logChoicesChanged();
        }} />
      <button type="button" id="log-clear" disabled={clearOff()} onClick={clearLogFilter}>
        {t("log.clear")}
      </button>
      <button type="button" id="log-seen-all" class={button ? undefined : "hidden"} onClick={button === "all" ? showAllAlerts : markShownLogSeen}>
        {button === "all" ? t("log.showAllAlerts") : t("log.markShownSeen")}
      </button>
    </header>
  );
}

/** Log is the log's page, drawn into its section (#logview). */
export function Log() {
  if (logState.setpoints) return <Setpoints />;
  return (
    <>
      <Head />
      <Pending />
      <Lines />
      <Older />
    </>
  );
}
