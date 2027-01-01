// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/maintenance/FactoryReset.tsx
 *
 * Maintenance's row of a Cube's factory reset, for a role with
 * factory.reset (AP ProxyLimits, Block 3): the Cube, then a confirmation
 * that names it, says what is lost and that a backup comes first, and
 * asks for its serial to be typed (TypedConfirm). The reset is said to be
 * accepted only where the server answers so, which it does only where the
 * Cube answered it.
 */

import { useRef, useState } from "preact/hooks";
import type { Outcome } from "../shared/action";
import { ResultLine, StateLine } from "../shared/badge";
import { Select } from "../shared/field";
import { useLook } from "../shared/look";
import { can, cubelessOf } from "../shared/me";
import { cubePath } from "../shared/path";
import { useBusy } from "../shared/question";
import { session, stillSession } from "../shared/session";
import { TypedConfirm } from "../shared/typedconfirm";

/** FactoryReset is the row: the Cube chosen, the button, and the confirmation under it. */
export function FactoryReset() {
  useLook();
  // a Cube's own: not for a user limited to apartments; the row chooses its Cube itself, whatever Home shows
  const may = can("factory.reset") && !cubelessOf();
  const cubes = state.cubes;
  const [chosen, setChosen] = useState("");
  const [asked, setAsked] = useState("");
  const [typed, setTyped] = useState("");
  const [said, setSaid] = useState<Outcome | null>(null);
  const use = useBusy();
  const button = useRef<HTMLButtonElement>(null);
  if (!may) return null;
  const cube = cubes.find((c) => c.serial === chosen) || cubes[0];
  const target = cubes.find((c) => c.serial === asked);
  const named = (c: { serial: string; name?: string }) => (c.name ? c.name + " (" + c.serial + ")" : c.serial);
  const matches = (v: string) => !!target && v.trim() === target.serial;
  const close = () => {
    setAsked("");
    setTyped("");
  };
  const send = async (serial: string, name: string) => {
    const n = session();
    try {
      await api("POST", cubePath(serial) + "/factory-reset", {});
      if (stillSession(n)) setSaid({ text: t("maint.factoryReset.accepted", { cube: name }), ok: true });
    } catch (e) {
      if (stillSession(n)) setSaid({ text: t("maint.factoryReset.failed", { cube: name, error: (e as Error).message }), ok: false });
    }
    if (stillSession(n)) close();
  };
  return (
    <div class="action-row factory-reset needs-factory-reset">
      <div>
        <p class="action-title">{t("maint.factoryReset.title")}</p>
        <p class="muted small">{t("maint.factoryReset.text")}</p>
        {cube && (
          <Select label={t("maint.factoryReset.cube")} id="factory-reset-cube" value={cube.serial} disabled={!!target}
            options={cubes.map((c): [string, string] => [c.serial, named(c)])} onChange={(v) => {
              setChosen(v);
              setSaid(null);
            }} />
        )}
        {cube && !cube.connected && <StateLine text={t("maint.factoryReset.notConnected")} cls="muted small" kept />}
        {target && (
          <form class="factory-reset-confirm" noValidate onSubmit={(ev) => {
            ev.preventDefault();
            if (matches(typed) && !use.busy) use.run(() => send(target.serial, named(target)));
          }}>
            <TypedConfirm name="factory-reset" warning={t("maint.factoryReset.warning", { cube: named(target) })} text={t("maint.factoryReset.backup")}
              shown={target.serial} enter={t("maint.factoryReset.enter")} differs={t("maint.factoryReset.differs")} confirm={t("maint.factoryReset.confirm")}
              value={typed} setValue={setTyped} matches={matches} busy={use.busy}
              before={<button type="button" class="factory-reset-cancel" disabled={use.busy} onClick={() => {
                close();
                button.current?.focus();
              }}>{t("action.cancel")}</button>} />
          </form>
        )}
        <ResultLine id="factory-reset-msg" cls="small cubes-msg" role="status" res={said} />
      </div>
      <div class="actions">
        <button ref={button} type="button" id="factory-reset-btn" disabled={!cube || !cube.connected || !!target} onClick={() => {
          setSaid(null);
          setTyped("");
          setAsked(cube?.serial || "");
        }}>{t("maint.factoryReset.button")}</button>
      </div>
    </div>
  );
}
