// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/units/Names.tsx
 *
 * The owner's names of the heating units (AP HeatSource v1.3, Block 6,
 * D46-A), opened from the card's menu in place of the units, for who may
 * rename: per unit a fold with the unit, its groups, its fields (their
 * options in a fold of their own) and its actions, each with the name shown
 * and Edit. Edit reads the item's labels and gives its name and its
 * translations (shared/names.tsx). An action's parameters and their options
 * keep the source's labels (D27-A), and so does an option whose field and
 * value read as another's.
 */

import { useEffect, useRef, useState } from "preact/hooks";
import { signal } from "@preact/signals";
import type { Unit, UnitField } from "../api";
import type { Outcome } from "../shared/action";
import { ResultLine } from "../shared/badge";
import { focusForm, forgetForms, useForm } from "../shared/forms";
import { FormFooter, type Limit } from "../shared/field";
import { Foldable } from "../shared/fold";
import { byteLength, LABEL_BYTES } from "../shared/name";
import { NameField, useLabels } from "../shared/names";
import { isShown, showView } from "../shared/pages";
import { units } from "../shared/units";

/** Whether the names are shown in place of the units. */
export const namesOpen = signal(false);
/** The folds open, by unit or unit and field, and the rows edited, by unit and item. */
const folds = signal<ReadonlySet<string>>(new Set());
const edits = signal<ReadonlySet<string>>(new Set());

function put(of: typeof folds, key: string, on: boolean): void {
  if (of.value.has(key) === on) return;
  const next = new Set(of.value);
  if (on) next.add(key);
  else next.delete(key);
  of.value = next;
}

/** The units a name's form was drawn for: its draft outlives the card, not the unit. */
const named = new Set<string>();

/** forgetNames forgets the drafts of the units not listed. */
export function forgetNames(listed: ReadonlySet<string>): void {
  for (const id of named) {
    if (listed.has(id)) continue;
    named.delete(id);
    forgetForms("heatunit:" + id);
  }
}

/** closeNames shows the units again, every fold and row closed. */
export function closeNames(): void {
  namesOpen.value = false;
  folds.value = new Set();
  edits.value = new Set();
}

/** base64url is an option's value as its item's path segment spells it. */
function base64url(value: string): string {
  return btoa(String.fromCharCode(...new TextEncoder().encode(value))).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

/** Names is the editor; close gives the units back. */
export function Names({ close }: { close: () => void }) {
  const first = useRef<HTMLButtonElement>(null);
  // opened from the menu: Close takes the focus; opened from an unsaved name's item, its field has it already
  useEffect(() => {
    if (!first.current?.closest(".unit-names")?.contains(document.activeElement)) first.current?.focus();
  }, []);
  return (
    <div class="unit-names" role="group" aria-label={t("heatunit.names")} onKeyDown={(ev) => {
      if (ev.key !== "Escape" || ev.defaultPrevented) return;
      ev.preventDefault();
      close();
    }}>
      {units.value.map((u) => <UnitNames key={u.id} u={u} />)}
      <div class="form-footer">
        <button type="button" class="unit-names-close" ref={first} onClick={close}>{t("action.close")}</button>
      </div>
    </div>
  );
}

function UnitNames({ u }: { u: Unit }) {
  const shared = new Map<string, number>();
  for (const f of u.fields) for (const o of f.options || []) shared.set(f.key + ":" + o.value, (shared.get(f.key + ":" + o.value) ?? 0) + 1);
  const row = (item: string, kind: string, label: string) => <Row key={item} u={u} item={item} kind={kind} label={label} />;
  const field = (f: UnitField) => {
    const key = u.id + "/" + f.key;
    const options = (f.options || []).filter((o) => shared.get(f.key + ":" + o.value) === 1);
    return (
      <div key={f.key} class="unit-names-field">
        {row("field:" + f.key, t("heatunit.nameField"), f.label)}
        {options.length > 0 && (
          <Foldable cls="unit-names-options" open={folds.value.has(key)} onToggle={(on) => put(folds, key, on)} summary={<bdi>{t("heatunit.nameOptions", { name: f.label })}</bdi>}>
            {folds.value.has(key) && options.map((o) => row("option:" + f.key + ":" + base64url(o.value), t("heatunit.nameOption"), o.label))}
          </Foldable>
        )}
      </div>
    );
  };
  return (
    <Foldable cls="unit-names-unit" data={{ unit: u.id }} open={folds.value.has(u.id)} onToggle={(on) => put(folds, u.id, on)} summary={<bdi>{u.label}</bdi>}>
      {folds.value.has(u.id) && (
        <>
          {row("", t("heatunit.nameUnit"), u.label)}
          {u.groups.map((g) => row("group:" + g.key, t("heatunit.nameGroup"), g.label))}
          {u.fields.map(field)}
          {u.actions.map((a) => row("action:" + a.key, t("heatunit.nameAction"), a.label))}
        </>
      )}
    </Foldable>
  );
}

/** Row is a thing with a name: what it is, the name shown and Edit, or its editor. */
function Row({ u, item, kind, label }: { u: Unit; item: string; kind: string; label: string }) {
  const key = u.id + "/" + item;
  const button = useRef<HTMLButtonElement>(null);
  const editing = edits.value.has(key);
  return (
    <div class="unit-names-row" data-item={item}>
      <div class="unit-names-head">
        <span class="muted small">{kind}</span>
        <bdi class="unit-names-label">{label}</bdi>
        <button type="button" ref={button} aria-expanded={editing} aria-label={t("heatunit.nameEdit", { name: label })} onClick={() => put(edits, key, !editing)}>
          {t("heatunit.edit")}
        </button>
      </div>
      {editing && <Editor u={u} item={item} label={label} close={() => {
        put(edits, key, false);
        button.current?.focus();
      }} />}
    </div>
  );
}

function Editor({ u, item, label, close }: { u: Unit; item: string; label: string; close: () => void }) {
  const path = "api/v1/units/" + encodeURIComponent(u.id) + (item ? "/items/" + item : "");
  const key = "heatunit:" + u.id + ":" + item;
  named.add(u.id);
  const form = useForm({
    key,
    name: { key: "heatunit.namesForm", args: { name: label } },
    // from any page and from an apartment: Rooms, the Cubes, the names and the row, the focus in its field
    open: () => {
      if (!isShown("tiles")) showView("tiles");
      showCubes();
      namesOpen.value = true;
      put(folds, u.id, true);
      if (item.startsWith("option:")) put(folds, u.id + "/" + item.slice("option:".length, item.lastIndexOf(":")), true);
      put(edits, u.id + "/" + item, true);
      focusForm(key);
    },
  });
  const [said, setSaid] = useState<Outcome | null>(null);
  const labels = useLabels(form, { path, cap: "rename", base: true });
  form.track(labels.changed, [labels.taker]);
  const name = labels.baseDraft.value.trim();
  const limit: Limit | undefined = byteLength(name) > LABEL_BYTES ? { text: t("names.rowLong", { n: LABEL_BYTES }), over: true, cls: "name-limit" } : undefined;
  // with no label at all, what is shown is the source's name
  const source = labels.stored && Object.keys(labels.stored).length === 0 ? label : t("heatunit.nameSource");
  return (
    <form {...form.props} class="unit-names-form" onSubmit={(ev) => {
      ev.preventDefault();
      if (!labels.changed || labels.invalid) return;
      form.save(async () => {
        const r = await labels.save();
        setSaid(r?.text ? { text: r.text, ok: r.ok } : null);
        return r ? r.ok : true;
      });
    }}>
      {labels.error && <p class="small warn-text" role="status">{t("names.readFailed", { error: labels.error })}</p>}
      <NameField labels={labels} label={t("heatunit.nameBase")} id={"unit-name-" + u.id + "-" + item} placeholder={source} disabled={!labels.stored} limit={limit} draft={labels.baseDraft} />
      <ResultLine cls="small" role="status" res={said} kept />
      <FormFooter submit={t("action.save")} look={form.look} reset={form.reset} off={!labels.changed || labels.invalid} cancelLabel={t("action.close")} cancel={() => {
        form.reset();
        close();
      }} />
    </form>
  );
}
