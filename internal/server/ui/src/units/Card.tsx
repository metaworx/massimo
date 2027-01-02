// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/units/Card.tsx
 *
 * The heating card (AP HeatSource v1.3, Block 6): a tile after the Cubes'
 * cards, shown while the page holds a unit, with a block per unit: its name,
 * the fields without a group, then each group under its caption. A unit that
 * is unavailable, or whose source has been gone for 15 s, is greyed and says
 * which (D44-A); its last values stay readable. For who may rename, the
 * card's menu ⋯ has "Names" (D46-A, Names.tsx), in place of the units.
 */

import { useRef } from "preact/hooks";
import type { Unit } from "../api";
import { Caption } from "../shared/caption";
import { Dots } from "../shared/dots";
import { GroupTitle } from "../shared/grouptitle";
import { useHandover } from "../shared/handover";
import { useLang } from "../shared/lang";
import { can } from "../shared/me";
import { MenuItem } from "../shared/menu";
import { useOwnId } from "../shared/ownid";
import { fmtShortTime } from "../shared/time";
import { units } from "../shared/units";
import { Action } from "./Action";
import { Field } from "./Field";
import { closeNames, Names, namesOpen } from "./Names";
import { disconnected } from "./stream";

/** UnitsCard is the card of every unit; nothing without one. */
export function UnitsCard() {
  useLang();
  const list = units.value;
  const title = useOwnId("unit-card");
  const dots = useRef<HTMLElement>(null);
  const naming = can("rename") && namesOpen.value;
  if (!list.length) return null;
  return (
    <section class="tile unit-card" aria-labelledby={title}>
      <header class="tile-head">
        <h3 id={title}>{t("heatunit.title")}</h3>
        <Dots label={t("heatunit.menu")} summaryRef={dots}>
          {can("rename") && <MenuItem cls="unit-names-open" label={t("heatunit.names")} onClick={() => (namesOpen.value = true)} />}
        </Dots>
      </header>
      {naming && <Names close={() => {
        closeNames();
        dots.current?.focus();
      }} />}
      {/* hidden, not taken away: what is typed into a field, and a command's line, stay */}
      <div class="unit-list" hidden={naming}>
        {list.map((u) => <UnitBlock key={u.id} u={u} />)}
      </div>
    </section>
  );
}

/** What takes the focus of a unit that goes: a control of the next or the one before. */
const CONTROLS = ":scope :is(input, select, button):not(:disabled)";

/** UnitBlock is one unit: its lines of state, its fields, its groups and its actions. */
function UnitBlock({ u }: { u: Unit }) {
  const block = useRef<HTMLDivElement>(null);
  useHandover(block, { dots: CONTROLS, fallback: () => [document.getElementById("rooms-title")] });
  const off = useOwnId("unit-off");
  const gone = disconnected.value.has(u.id);
  const unavailable = !u.available;
  const greyed = unavailable || gone;
  const groups = u.groups.map((g) => ({ g, fields: u.fields.filter((f) => f.group === g.key) })).filter((x) => x.fields.length);
  const named = new Set(groups.map((x) => x.g.key));
  const field = (f: Unit["fields"][number]) => <Field key={f.key} u={u} f={f} stale={greyed} off={off} />;
  return (
    <div ref={block} class={greyed ? "unit off" : "unit"} data-unit={u.id}>
      <GroupTitle title={<bdi>{u.label}</bdi>} />
      {greyed && (
        <div id={off} class="unit-lines">
          {unavailable && <p class="small unit-unavailable" role="status">{t("heatunit.unavailable", { time: fmtShortTime(Date.parse(u.updated_at)) })}</p>}
          {gone && <p class="small unit-gone" role="status">{t("heatunit.notConnected")}</p>}
        </div>
      )}
      {u.fields.filter((f) => !f.group || !named.has(f.group)).map(field)}
      {groups.map(({ g, fields }) => (
        <div key={g.key} class="unit-group" data-group={g.key}>
          <Caption group title={<bdi>{g.label}</bdi>} />
          {fields.map(field)}
        </div>
      ))}
      {u.actions.filter((a) => a.control).map((a) => <Action key={a.key} u={u} a={a} stale={greyed} off={off} />)}
    </div>
  );
}
