// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/cubes/Panel.tsx
 *
 * A Cube's panel, in System settings → Cubes and on Cube settings: its
 * head (its network sign, name, serial, host and radio budget, its problem
 * list, its menu ⋯ with its actions, where its settings come from), its own
 * badges as its top line, the notices of its link, of an address found
 * elsewhere, of its memory slots, of its clock and of its time-zone rules,
 * then its facts, its
 * settings and, where an action of ⋯ shows its part, that. Built
 * once per Cube and place and updated in place, so that an open problem
 * list, a focused button and what is typed stay when data comes in.
 */

import type { TargetedMouseEvent } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import type { Cube, FoundCube } from "../api";
import { CubeIcon, CubeLink, CubeSign, cubeEntry, hostPort, problemsLabelOf } from "../model/cube";
import { Badge, Notice } from "../shared/badge";
import { zoneDifference } from "../model/zone";
import { durationLabel } from "../shared/duration";
import { Fold } from "../shared/fold";
import { useFocusReturn } from "../shared/handover";
import { Island } from "../shared/island";
import { Problems } from "../shared/problems";
import { can } from "../shared/me";
import { Question, useAsk, useBusy, busyProps } from "../shared/question";
import { type CubeAsk, CubeMenu, Work, useCubeAsk } from "./Actions";
import { Facts } from "./Facts";
import { Form } from "./Form";
import { ResetWindow } from "./ResetWindow";
import { correctRules, saveCube } from "./send";
import { cubeUI, panelLoads } from "./store";
import { useLook } from "../shared/look";

/** proxyFailing counts a Cube's proxy listeners that do not listen. */
function proxyFailing(c: Cube): number {
  return (c.proxy_failing || []).length;
}

/**
 * TopLine is the open panel's first line, the Cube's own badges: its
 * link where it is not connected, a proxy that does not listen, a
 * settings file that differs, a fixed address it is found elsewhere
 * than, its memory slots held, its clock off, where its settings come
 * from.
 */
function TopLine({ c }: { c: Cube }) {
  const st = linkSign(c);
  const failing = proxyFailing(c);
  const differs = (c.file_differs || []).length;
  const full = c.slots_low?.level === "error";
  return (
    <div class="cube-top-line">
      {st !== "ok" && <Badge key="link" kind={st === "bad" ? "bad" : "warn"} text={linkWord(c)} />}
      {failing > 0 && <Badge key="proxy" kind="warn" text={tn("proxy.badge.failing", failing)} />}
      {differs > 0 && <Badge key="file" kind="warn" text={tn("cubes.differsCount", differs)} />}
      {c.found_elsewhere && <Badge key="elsewhere" kind="warn" text={t("cubes.elsewhereBadge")} />}
      {c.slots_low && <Badge key="slots" kind={full ? "bad" : "warn"} text={t(full ? "cubes.slotsBadge" : "cubes.slotsLowBadge")} />}
      {c.clock_off && <Badge key="clock" kind="warn" text={t("cubes.clockBadge")} />}
      {c.source && <Badge key="source" kind="mode" text={t("cubes.source." + c.source)} />}
    </div>
  );
}

/**
 * OtherNetwork is the notice that the Cube's address lies outside this
 * machine's networks, with the cube network line that copies: plain
 * (home.js otherNetworkEls), filled into an element the part leaves to
 * it, again only where the language, the Cube or the address changed.
 */
export function OtherNetwork({ c, address }: { c: Cube | FoundCube; address: string }) {
  return <Island tag="p" cls="notice other-network" keys={[c.serial, address]} fill={(el) => el.replaceChildren(...otherNetworkEls(c, address))} />;
}

/** LinkState says above the facts why the Cube is not connected, where the server knows, and since when. */
function LinkState({ c }: { c: Cube }) {
  const text = linkText(c);
  const away = c.other_network && !c.connected ? hostPort(c.address).host : "";
  return (
    <div class="cube-link-state">
      {text && <Notice text={text} since={c.link?.since} />}
      {away && <OtherNetwork c={c} address={away} />}
    </div>
  );
}

/**
 * AddressState says that discovery finds a Cube with a fixed address at
 * another one, since when, and where the Cube has the form (not -addr or
 * -sn) offers to take the found address or to follow discovery.
 */
function AddressState({ c }: { c: Cube }) {
  const f = c.found_elsewhere;
  const use = useBusy();
  const follow = useBusy();
  const editable = !!f && !!c.source && c.source !== "flag";
  return (
    <div class="cube-address-state">
      {f && <Notice text={t("cubes.elsewhere", { found: f.address, configured: f.configured })} since={f.since} />}
      {f && editable && (
        <div class="cube-elsewhere-fix needs-cubes">
          <button type="button" {...busyProps("use-found", use.busy)} onClick={() => use.run(() => saveCube(c.serial, { address: f.address }))}>
            {t("cubes.useFound")}
          </button>
          <button type="button" {...busyProps("follow-found", follow.busy)} onClick={() => follow.run(() => saveCube(c.serial, { follow_discovery: true }))}>
            {t("cubes.followFound")}
          </button>
        </div>
      )}
    </div>
  );
}

/**
 * SlotsState says that few of the Cube's memory slots stayed free, or
 * none, since when, and that Reboot the Cube, in the menu ⋯ of the panel's
 * head, drops what they hold.
 */
function SlotsState({ c }: { c: Cube }) {
  const f = c.slots_low;
  const full = f?.level === "error";
  return (
    <div class="cube-slots-state">
      {f && <Notice text={t(full ? "cubes.slotsFull" : "cubes.slotsLow", { slots: f.free_slots })} since={full ? f.full_since : f.since} />}
    </div>
  );
}

/**
 * ClockState says that the Cube's clock was more than 5 minutes off the
 * server's at its greeting, by about how much and which way, what each
 * said, and since when, and that Set the clocks, in the menu ⋯ of the
 * panel's head, sets it (AP ClockWakeup v1.1, Block 3): the H line has
 * minutes only, so the difference is said in whole minutes.
 */
function ClockState({ c }: { c: Cube }) {
  const f = c.clock_off;
  const by = f ? durationLabel(Math.max(1, Math.round(Math.abs(f.offset_s) / 60)) * 60) : "";
  return (
    <div class="cube-clock-state">
      {f && <Notice text={t(f.offset_s > 0 ? "cubes.clockAhead" : "cubes.clockBehind", { by, cube: f.cube_time, server: f.server_time.slice(0, 16) })}
        since={f.since} />}
    </div>
  );
}

/**
 * ZoneState says that the Cube's own time-zone rules differ from the
 * server's zone (time_zone_mismatch), by how much and when, and offers
 * Correct the rules to a role with cubes where Massimo knows
 * a Cube's rules for the zone; the button asks first (AP Apartments v1.6, D75-A). The
 * notice goes once the Cubes are read after the read-back.
 */
function ZoneState({ c }: { c: Cube }) {
  const f = c.time_zone_mismatch;
  const ask = useAsk<HTMLButtonElement>();
  const offered = !!f?.correctable && can("cubes");
  // the button gone takes its question with it, so that it does not come back by itself
  // biome-ignore lint/correctness/useExhaustiveDependencies: only the button's going is the trigger; done() only takes the question back.
  useLayoutEffect(() => {
    if (!offered && ask.asking) ask.done(false);
  }, [offered]);
  // and the focus that was on the button, or in its question, goes to the panel's head
  const area = useRef<HTMLDivElement>(null);
  const fix = useRef<HTMLDivElement>(null);
  const head = useRef<HTMLElement | null>(null);
  useLayoutEffect(() => {
    head.current = area.current?.closest("details")?.querySelector<HTMLElement>(":scope > summary") || null;
  });
  useFocusReturn(offered, fix, head);
  const text = f ? [zoneDifference("cube", f, f.time_zone), f.correctable ? "" : t("cubes.zoneUnfit", { zone: f.time_zone })].filter(Boolean).join(" ") : "";
  return (
    <div ref={area} class="cube-zone-state">
      {f && <Notice text={text} />}
      <div ref={fix} class="cube-zone-fix needs-cubes">
      {f && offered && (
        <>
          <button type="button" ref={ask.ref} {...busyProps("correct-rules", ask.sending.busy)} onClick={ask.ask}>{t("cubes.rulesCorrect")}</button>
          {ask.asking && (
            <Question ask={ask} text={t("cubes.rulesConfirm", { serial: c.serial, zone: f.time_zone })} yes={t("cubes.rulesCorrect")} onYes={async () => {
              await correctRules(c.serial);
              ask.done();
            }} />
          )}
        </>
      )}
      </div>
    </div>
  );
}

/** keepPanel keeps a click in the head's problem list from folding the panel; one on the list's summary opens the list. */
function keepPanel(ev: TargetedMouseEvent<HTMLDetailsElement>) {
  if (!(ev.target as Element).closest("summary.problems-sum")) ev.preventDefault();
}

/**
 * Head is what the panel's summary shows: the cube, the Cube's name,
 * serial with its host and radio budget at the left, wrapping, and the
 * problem list at the right end of the same head row (head-row, style.css),
 * under ⋯ where it does not fit beside them, as a device row's badges are
 * (AP HomePage v1.0, Block 2, D15-A); then its menu ⋯, with the
 * Cube's actions (CubeMenu; AP Dropdowns v1.3, Block 12), top right whatever
 * wraps, ⋯ the right-most item of the head, as a room tile's is (D28-B); the
 * list comes before ⋯ in the markup, which is the order of the Tab key too;
 * the problem list led by the Cube's sign, which stands for the green check
 * where nothing else is wrong, its list the link in words first (CubeLink);
 * where its settings come from on a line of its own.
 */
function Head({ c, page, editable, a }: { c: Cube; page: boolean; editable: boolean; a: CubeAsk }) {
  useLook(); // it reads the Cubes and the unsaved forms' signal, and a part that reads signals is drawn again only for them or new properties
  const { host } = hostPort(c.address);
  const f = budgetFacts(c);
  const entries = [cubeEntry(c, { settings: true, own: true })];
  // its link first; nothing else wrong said only where the link is fine too
  const rest = problemsLabelOf(entries);
  const label = linkSign(c) === "ok" || rest !== t("problem.none") ? [linkWord(c), rest].join(" · ") : linkWord(c);
  return (
    <>
      <span class="cube-head-who head-row">
        <CubeIcon />
        {c.name && <span class="panel-name">{c.name}</span>}
        <span class="mono">{host ? c.serial + " · " + host : c.serial}</span>
        <span class="cube-head-stats muted small">
          {[t("budget.duty") + " " + f.duty, t("budget.slots") + " " + f.slots, t("budget.pending") + " " + f.pending].join(" · ")}
        </span>
        <span class="cube-pill head-end">
          <Problems entries={entries} label={label} always lead={<CubeSign c={c} />}
            head={<CubeLink c={c} />} onClick={keepPanel} />
        </span>
      </span>
      <CubeMenu c={c} page={page} editable={editable} a={a} />
      {c.source && (
        <span class="panel-badges">
          <Badge kind="mode" text={t("cubes.source." + c.source)} />
        </span>
      )}
    </>
  );
}

/**
 * keepOpen keeps a click on Cube settings' head from folding the panel; one on
 * its problem list opens the list, and one on its menu ⋯ opens the menu: the
 * menu keeps the clicks in its box from folding the panel itself (keepFold).
 */
function keepOpen(ev: TargetedMouseEvent<HTMLElement>) {
  if (!(ev.target as Element).closest(".cube-pill, .dots")) ev.preventDefault();
}

/**
 * Panel is one configured Cube, a Fold. In System settings' list it opens
 * and closes with a click on its head, which loads what it shows; on Cube
 * settings (page) it is open and stays open, its head out of the tab
 * order, and a click on its head folds nothing. It keeps the state of the
 * questions of its ⋯ (useCubeAsk), which its head draws, and gives the focus
 * a way out where a Remove answered Yes takes the panel away (Fold's leaveTo):
 * in the list the next Cube's ⋯, else the one before's, else the card's
 * title; on Cube settings the title row's Cube choice, else its sections menu.
 */
export function Panel({ c, page }: { c: Cube; page: boolean }) {
  useLook();
  const ui = cubeUI.of(c.serial);
  const a = useCubeAsk();
  const toggle = (open: boolean) => {
    if (page) return;
    ui.open = open;
    if (open) panelLoads(c.serial);
  };
  const editable = !!c.source && c.source !== "flag";
  return (
    <Fold cls="panel cube-panel" data={{ serial: c.serial }} open={page || ui.open} onToggle={toggle} summary={<Head c={c} page={page} editable={editable} a={a} />}
      leaveTo={() => (page ? [state.cubes.length > 1 ? document.querySelector<HTMLElement>("[data-bar=cube] .page-cube > summary") : null,
        document.querySelector<HTMLElement>("[data-bar=cube] .sec-menu > summary")]
        : [document.querySelector<HTMLElement>("#sys-cubes-h .section-fold")])}
      summaryProps={page ? { tabIndex: -1, onClick: keepOpen } : undefined}>
      <TopLine c={c} />
      <LinkState c={c} />
      <AddressState c={c} />
      <SlotsState c={c} />
      <ClockState c={c} />
      <ZoneState c={c} />
      <div class="cube-cols">
        <Facts c={c} />
        {editable ? <Form c={c} /> : <p class="muted small needs-cubes">{t("cubes.flagNote")}</p>}
        <Work c={c} menu={a.ask.ref} />
      </div>
      <ResetWindow serial={c.serial} shown={page || ui.open} />
    </Fold>
  );
}
