// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/cubes/ProxySwitch.tsx
 *
 * The proxy's two switches (AP Apartments v1.4, Block 8): a Cube's own
 * (proxy_enabled), in its panel for a holder of cubes, and the server's
 * (proxy.enabled), on the Cubes card for a holder of settings. Each is
 * saved at once, its line naming the value saved (useSetRow), and turning
 * it off asks first, under the switch, that connected clients, Home
 * Assistant's maxcube and the original software, are cut off and that it
 * can be turned on again; turning it on asks nothing. Where -proxy fixes
 * the proxy (fixed_by, proxy_fixed_by) the switch is disabled and its
 * line names the flag; where the other switch keeps a listener stopped
 * the Cube's panel says so.
 */

import type { Ref } from "preact";
import type { Cube } from "../api";
import { Notice, ResultLine } from "../shared/badge";
import { Switch } from "../shared/field";
import { useLook } from "../shared/look";
import { Question, useSetRow } from "../shared/question";
import { proxyRows, proxySetting, SERVER_PROXY } from "./store";
import { setCubeProxy, setServerProxy } from "./send";

/** The parts of a switch that its two places differ in. */
interface SwitchSpec {
  /** The checkbox's id; its hint's, line's and row's go with it as -text, -msg and -row. */
  id: string;
  /** The key of its row in proxyRows. */
  key: string;
  /** The switch's label and the line under it. */
  label: string;
  hint: string;
  /** Where it is hidden without the capability: the class of its row. */
  needs: string;
  /** The stored value, null until read. */
  stored: boolean | null;
  /** What fixes the proxy for this run, where something does, and whether a listener runs then. */
  fixedBy?: string;
  inEffect?: boolean;
  /** Why a listener is stopped, where the Cube says so. */
  stopped?: string;
  /** The question on turning off. */
  ask: string;
  save: (on: boolean) => Promise<unknown>;
}

/** ProxySwitch is one switch with its hint, what stops it, its question and its line. */
function ProxySwitch({ s }: { s: SwitchSpec }) {
  useLook();
  const row = proxyRows.of(s.key);
  const r = useSetRow<boolean, HTMLInputElement>(s.stored, s.save, {
    blank: true,
    line: { get: () => row.said, set: (v) => { row.said = v; } },
    named: (on) => t(on ? "proxySwitch.on" : "proxySwitch.off"),
    failed: (error) => t("proxySwitch.failed", { error }),
    ask: { held: row, when: (on) => !on, text: () => s.ask, yes: t("proxySwitch.turnOff"), kind: "warning" },
  });
  const text = s.id + "-text";
  return (
    <div ref={r.row as Ref<HTMLDivElement>} id={s.id + "-row"} class={"proxy-switch " + s.needs}>
      <Switch id={s.id} label={s.label} checked={r.value} disabled={r.unread || !!s.fixedBy} describedBy={text} onChange={r.change}
        inputRef={r.ref as Ref<HTMLInputElement>} />
      <p id={text} class="muted small">{s.fixedBy ? t("proxySwitch.fixed", { by: s.fixedBy, value: t(s.inEffect ? "proxySwitch.on" : "proxySwitch.off") }) : s.hint}</p>
      {s.stopped && <Notice text={s.stopped} />}
      {r.question && <Question {...r.question} />}
      <ResultLine id={s.id + "-msg"} cls="small cubes-msg" role="status" res={r.line} kept />
    </div>
  );
}

/** CubeProxySwitch is a Cube's own switch in its panel, for a holder of cubes, with the state of its listener where the switches stop it. */
export function CubeProxySwitch({ c }: { c: Cube }) {
  const stopped = c.proxy_stopped === "server" ? t("proxySwitch.stoppedServer") : c.proxy_stopped === "cube" ? t("proxySwitch.stoppedCube") : "";
  return (
    <ProxySwitch s={{
      id: "cube-" + c.serial + "-proxy-enabled",
      key: c.serial,
      label: t("proxySwitch.cubeLabel"),
      hint: t("proxySwitch.cubeHint"),
      needs: "needs-cubes",
      stored: c.proxy_enabled !== false,
      fixedBy: c.proxy_fixed_by,
      inEffect: (c.proxy_listening || []).length > 0,
      stopped,
      ask: t("proxySwitch.askCube", { name: c.name || c.serial }),
      save: (on) => setCubeProxy(c.serial, on),
    }} />
  );
}

/** ServerProxySwitch is the server's switch (proxy.enabled) on the Cubes card, for a holder of settings; disabled until the setting is read. */
export function ServerProxySwitch() {
  const v = proxySetting.value;
  return (
    <ProxySwitch s={{
      id: "proxy-enabled",
      key: SERVER_PROXY,
      label: t("proxySwitch.serverLabel"),
      hint: t("proxySwitch.serverHint"),
      needs: "needs-settings",
      stored: v ? v.value !== "false" : null,
      fixedBy: v?.fixed_by,
      inEffect: v?.in_effect !== "false",
      ask: t("proxySwitch.askServer"),
      save: setServerProxy,
    }} />
  );
}
