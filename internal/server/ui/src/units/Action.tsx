// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/units/Action.tsx
 *
 * One action of a heating unit (AP HeatSource v1.3, Block 6): a button, with
 * a small form under it where it takes parameters, each required, and a
 * question before sending where the description asks for one. The
 * parameters and their options carry the source's labels (D27-A). Drawn only
 * where who is in may run it.
 */

import { useEffect, useRef, useState } from "preact/hooks";
import type { Unit, UnitAction, UnitValue } from "../api";
import { StateLine } from "../shared/badge";
import { DateField, FormFooter, halfTyped, type Limit, NumberField, Select, Switch, TextField } from "../shared/field";
import { useOwnId } from "../shared/ownid";
import { busyProps, Question, useAsk } from "../shared/question";
import { Result } from "../shared/result";
import { cmdKey, commands, sendCommand } from "./commands";
import { NO_VALUE, refusal, toValue } from "./value";

/** Action is an action's button and, where it has parameters, its form; nothing for who may not run it. */
export function Action({ u, a, stale, off }: { u: Unit; a: UnitAction; stale: boolean; off?: string }) {
  const item = "action:" + a.key;
  const cmd = commands.value.get(cmdKey(u.id, item));
  const waiting = cmd?.phase === "waiting";
  const [open, setOpen] = useState(false);
  const [entered, setEntered] = useState<Record<string, string>>({});
  const button = useRef<HTMLButtonElement>(null);
  const ask = useAsk<HTMLButtonElement>();
  const id = useOwnId("unit-action");
  const params = a.params;
  const complete = params.every((p) => p.type === "bool" || refusal(p, entered[p.key] ?? "", false) === "");
  const close = () => {
    setOpen(false);
    setEntered({});
  };
  // what was typed goes once the command is done: one refused is sent again from the form as it was
  // biome-ignore lint/correctness/useExhaustiveDependencies: once as a command ends.
  useEffect(() => {
    if (cmd?.phase === "done") setEntered({});
  }, [cmd?.seq, cmd?.phase]);
  const send = async () => {
    const given = Object.fromEntries(params.map((p) => [p.key, p.type === "bool" ? entered[p.key] === "true" : toValue(p.type, entered[p.key] ?? "")]));
    setOpen(false);
    await sendCommand(u.id, item, () => api("POST", "api/v1/units/" + encodeURIComponent(u.id) + "/actions/" + encodeURIComponent(a.key), { params: given }));
  };
  const press = () => {
    if (params.length) setOpen(!open);
    else if (a.confirm) ask.ask();
    else void send();
  };
  return (
    <div class="unit-action" data-action={a.key}>
      <button type="button" ref={(el) => {
        button.current = el;
        if (!params.length) ask.ref.current = el;
      }} {...busyProps("", waiting, stale)} aria-expanded={params.length ? open : undefined} aria-controls={params.length && open ? id : undefined}
        aria-describedby={stale ? off : undefined} onClick={press}>
        <bdi>{a.label}</bdi>
      </button>
      {open && (
        <form id={id} class="unit-params" noValidate onSubmit={(ev) => {
          ev.preventDefault();
          if (!complete || stale || waiting) return;
          if (a.confirm) ask.ask();
          else void send();
        }}>
          {params.map((p) => <Param key={p.key} p={p} id={id + "-" + p.key} disabled={stale} text={entered[p.key] ?? ""} set={(v) => setEntered((now) => ({ ...now, [p.key]: v }))} />)}
          <FormFooter submit={t("action.send")} off={!complete || stale} busy={waiting} submitRef={ask.ref} cancel={() => {
            close();
            button.current?.focus();
          }} />
        </form>
      )}
      {ask.asking && (
        <Question ask={ask} text={t("heatunit.confirm", { name: a.label })} yes={t("heatunit.run")} off={stale} onYes={async () => {
          ask.done(!params.length);
          if (params.length) button.current?.focus();
          await send();
        }} />
      )}
      <StateLine cls="small unit-waiting muted" role="status" kept text={waiting ? t("heatunit.waiting") : ""} />
      <Result res={cmd?.result} x cls="small unit-result" role="status" />
    </div>
  );
}

/** Param is a parameter's control, by its type. */
function Param({ p, id, text, set, disabled }: { p: UnitValue; id: string; text: string; set: (v: string) => void; disabled: boolean }) {
  const input = useRef<HTMLInputElement>(null);
  const why = p.type === "bool" ? "" : refusal(p, text, (p.type === "number" || p.type === "date") && halfTyped(input.current));
  const limit: Limit | undefined = why === null ? undefined : { text: why, over: why !== "" };
  if (p.type === "bool") return <Switch id={id} label={p.label} checked={text === "true"} onChange={(on) => set(String(on))} disabled={disabled} />;
  if (p.type === "enum") {
    const options = (p.options || []).map((o) => [o.value, o.label] as [string, string]);
    return <Select label={p.label} id={id} value={text} onChange={set} disabled={disabled} options={text === "" ? [["", NO_VALUE, true], ...options] : options} />;
  }
  if (p.type === "number") {
    return <NumberField label={p.label} id={id} unit={p.unit} value={text} set={set} limit={limit} inputRef={input} inputMode="decimal" min={p.min} max={p.max} step={p.step} disabled={disabled} />;
  }
  if (p.type === "date") return <DateField label={p.label} id={id} value={text} set={set} limit={limit} inputRef={input} disabled={disabled} />;
  return <TextField label={p.label} id={id} unit={p.unit} value={text} set={set} limit={limit} disabled={disabled} />;
}
