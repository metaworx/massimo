// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/units/Field.tsx
 *
 * One field of a heating unit (AP HeatSource v1.3, Block 6): read-only its
 * label and value; where who is in may set it (control), its control by type
 * with a Save of its own (D45-A), one command for one field. While the
 * command waits the control and Save are off and a line says so, for this
 * page alone (D43-A); how it ended stands under the field. A fault field that
 * is true stands in the warning's style, but only while the unit is
 * available and connected: older, it is plain.
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import type { Unit, UnitField } from "../api";
import { StateLine } from "../shared/badge";
import { DateField, halfTyped, type Limit, Meanwhile, NumberField, numberNorm, Select, Switch, TextField, useDraft } from "../shared/field";
import { Mark } from "../shared/icon";
import { useOwnId } from "../shared/ownid";
import { busyProps } from "../shared/question";
import { Result } from "../shared/result";
import { cmdKey, commands, sendCommand } from "./commands";
import { NO_VALUE, refusal, shownValue, toValue } from "./value";

/** Field is a field's row; stale says that the unit is greyed, described by the element of the id off. */
export function Field({ u, f, stale, off }: { u: Unit; f: UnitField; stale: boolean; off?: string }) {
  return f.writable && f.control ? <Editable u={u} f={f} stale={stale} off={off} /> : <Shown u={u} f={f} stale={stale} />;
}

function Shown({ u, f, stale }: { u: Unit; f: UnitField; stale: boolean }) {
  const v = u.values[f.key];
  const fault = f.role === "fault" && v === true && !stale;
  return (
    <div class="field unit-field" data-field={f.key}>
      <span class="field-label"><bdi>{f.label}</bdi></span>
      <span class={fault ? "unit-value warn-text" : "unit-value"}>
        {fault && <Mark state="warn" />}
        <bdi>{shownValue(f, v)}</bdi>
      </span>
    </div>
  );
}

function Editable({ u, f, stale, off }: { u: Unit; f: UnitField; stale: boolean; off?: string }) {
  const id = useOwnId("unit-field");
  const item = "field:" + f.key;
  const cmd = commands.value.get(cmdKey(u.id, item));
  const waiting = cmd?.phase === "waiting";
  const reported = u.values[f.key];
  // while it waits the draft stands against what was there at the press, so that no report says "changed meanwhile"
  const shown = waiting ? cmd.before : cmd?.hold ? cmd.value : reported;
  const unset = shown === undefined || shown === null;
  const bool = f.type === "bool";
  const stored = bool ? (unset ? false : shown === true) : unset ? "" : String(shown);
  const draft = useDraft<string | boolean>(stored, f.type === "number" ? (v) => numberNorm(v as string) : undefined);
  const typed = useRef(false);
  const input = useRef<HTMLInputElement>(null);
  const text = bool ? "" : String(draft.value);
  const why = bool ? "" : refusal(f, text, (f.type === "number" || f.type === "date") && halfTyped(input.current));
  // a value taken: the draft follows what is shown, a source that rounds included
  // biome-ignore lint/correctness/useExhaustiveDependencies: once as a command ends, with the draft as drawn then.
  useLayoutEffect(() => {
    if (cmd?.phase !== "done") return;
    typed.current = false;
    draft.take();
  }, [cmd?.seq, cmd?.phase]);
  const fresh = unset && (bool || (f.type === "text" && typed.current));
  const ready = why === "" && (draft.changed || fresh);
  const disabled = stale || waiting;
  const limit: Limit | undefined = why === null ? undefined : { text: why, over: why !== "" };
  const common = { id, disabled, describedBy: stale ? off : undefined };
  const set = (v: string | boolean) => {
    typed.current = true;
    draft.set(v);
  };
  const strings = { ...draft, value: text, stored: String(draft.stored), set, take: draft.take };
  const control = () => {
    if (bool) {
      return (
        <>
          <Switch {...common} label={f.label} checked={draft.value === true} onChange={set} />
          <Meanwhile draft={draft} show={(v) => t(v ? "heatunit.on" : "heatunit.off")} />
        </>
      );
    }
    if (f.type === "enum") {
      const options = (f.options || []).map((o) => [o.value, o.label] as [string, string]);
      return (
        <Select {...common} label={f.label} draft={strings} show={(v) => f.options?.find((o) => o.value === v)?.label ?? v}
          options={text === "" ? [["", NO_VALUE, true], ...options] : options} />
      );
    }
    if (f.type === "number") {
      return (
        <NumberField {...common} label={f.label} unit={f.unit} draft={strings} limit={limit} inputRef={input} inputMode="decimal" min={f.min} max={f.max} step={f.step} />
      );
    }
    if (f.type === "date") return <DateField {...common} label={f.label} draft={strings} limit={limit} inputRef={input} />;
    return <TextField {...common} label={f.label} unit={f.unit} draft={strings} limit={limit} />;
  };
  return (
    <form class="unit-field" data-field={f.key} noValidate onSubmit={(ev) => {
      ev.preventDefault();
      if (!ready || disabled) return;
      const value = bool ? draft.value === true : toValue(f.type, text);
      void sendCommand(u.id, item, () => api("POST", "api/v1/units/" + encodeURIComponent(u.id) + "/set", { field: f.key, value }), { value, before: reported });
    }}>
      <div class="unit-control">
        {control()}
        <button type="submit" {...busyProps("primary unit-save", waiting, disabled || !ready)} aria-label={t("heatunit.save", { name: f.label })}>{t("action.save")}</button>
      </div>
      <StateLine cls="small unit-waiting muted" role="status" kept text={waiting ? t("heatunit.waiting") : ""} />
      <Result res={cmd?.result} x cls="small unit-result" role="status" />
    </form>
  );
}
