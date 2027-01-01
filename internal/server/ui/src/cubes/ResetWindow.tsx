// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/cubes/ResetWindow.tsx
 *
 * The window in which a client of the LAN proxy may send a Cube's factory
 * reset, in the Cube's panel in expert mode, for a role with
 * factory.reset (AP ProxyLimits, Block 3): the time and Allow, and while
 * the window is open its countdown and Close. The server closes it when
 * the Cube answers a passed reset, which the countdown's read each second
 * shows.
 */

import { useCallback, useEffect, useState } from "preact/hooks";
import { cubeUI } from "./store";
import { ResultLine, StateLine } from "../shared/badge";
import { NumberField } from "../shared/field";
import { useLook } from "../shared/look";
import { can, cubelessOf } from "../shared/me";
import { cubePath } from "../shared/path";
import { busyProps, useBusy } from "../shared/question";
import { session, stillSession } from "../shared/session";

/** The window as the server answers it. */
interface State {
  open: boolean;
  seconds?: number;
  /** A factory reset is on its way to the Cube: Stop allowing is too late for it. */
  sending?: boolean;
}

/** windowOk says whether v is a time the server takes, 1 to 300 s. */
function windowOk(v: string): boolean {
  const n = Number(v);
  return v.trim() !== "" && Number.isInteger(n) && n >= 1 && n <= 300;
}

/** ResetWindow is the row of a Cube's factory reset window; shown says that the panel is open, so that its state is read. */
export function ResetWindow({ serial, shown }: { serial: string; shown: boolean }) {
  useLook();
  // a Cube's own: not for a user limited to apartments, when its state is not read either
  const may = can("factory.reset") && !cubelessOf();
  // the time typed, kept by the Cube's serial
  const ui = cubeUI.of(serial);
  const seconds = ui.window;
  const setSeconds = (v: string) => {
    ui.window = v;
  };
  const [left, setLeft] = useState(0);
  const [failed, setFailed] = useState("");
  const [sending, setSending] = useState(false);
  const use = useBusy();
  const path = cubePath(serial) + "/proxy/reset-window";
  const ask = useCallback(async (method: string, body?: unknown) => {
    const n = session();
    try {
      const res = await api<State>(method, path, body);
      if (!stillSession(n)) return;
      setLeft(res?.open ? res.seconds || 0 : 0);
      setSending(!!res?.sending);
      setFailed("");
    } catch (e) {
      if (stillSession(n)) setFailed((e as Error).message);
    }
  }, [path]);
  useEffect(() => {
    if (may && shown) ask("GET");
  }, [may, shown, ask]);
  const open = left > 0;
  useEffect(() => {
    if (!(open || sending) || !may) return;
    const timer = setInterval(() => ask("GET"), 1000);
    return () => clearInterval(timer);
  }, [open, sending, may, ask]);
  if (!may) return null;
  const ok = windowOk(seconds);
  return (
    <form class="cube-reset expert-only needs-factory-reset" noValidate onSubmit={(ev) => {
      ev.preventDefault();
      if (ok && !open) use.run(() => ask("POST", { seconds: Number(seconds) }));
    }}>
      <p class="muted small">{t("cubes.resetWindow.how")}</p>
      {open ? (
        <div class="cube-reset-open">
          <StateLine text={t("cubes.resetWindow.left", { seconds: left })} cls="cube-reset-countdown" role="status" kept />
          <button type="button" {...busyProps("reset-close", use.busy)} onClick={() => use.run(() => ask("DELETE"))}>{t("cubes.resetWindow.close")}</button>
        </div>
      ) : (
        <div class="cube-reset-start">
          <NumberField label={t("cubes.resetWindow.seconds")} id={"reset-seconds-" + serial} name="seconds" min={1} max={300} step={1}
            unit={t("settings.seconds")} value={seconds} set={setSeconds} limit={{ text: t("cubes.resetWindow.range"), over: !ok, cls: "reset-range" }} />
          <button type="submit" {...busyProps("reset-allow", use.busy)}>{t("cubes.resetWindow.allow")}</button>
        </div>
      )}
      <StateLine text={sending ? t("cubes.resetWindow.sending") : ""} cls="small cube-reset-sending" role="status" kept />
      <ResultLine res={failed ? { text: failed, ok: false } : null} cls="small" role="alert" />
    </form>
  );
}
