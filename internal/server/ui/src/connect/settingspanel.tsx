// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/settingspanel.tsx
 *
 * A server's settings panel on the apps' connect page as a part (AP AppPages v2.1, Block 27; settingsPanel of settings.ts
 * drew its head and sections by hand): the head with the server's name and its labelled ✕, the row of tabs and Connection's form
 * (connection.tsx), the Login section (loginsection.tsx), Info (infosection.tsx) and, above Connection's form, the take-on of
 * another server that answers at the server's addresses. The page makes the panel's element, with its class, its focus and its
 * label, and gives it to MassimoParts.settingsPanel(host, options), which draws the part into it and gives the handle of
 * Connection's form (conn.form); the handle's destroy takes the whole panel off, which the Login section's line is let go with.
 * The part is drawn at the moments the hand-drawn panel was drawn, those of fillFacts (settings.ts), which counts them in
 * conn.drawn (drawn.ts), and reads servers and probes untracked, the server by its id at the moment, not the object an earlier render had; D41 decides whether it follows the data instead. The head's
 * name, Info and the take-on stay as they were where the server is gone from conn.servers. What Connection's fields take of what
 * is kept is fillFacts' too.
 * Where the hand-drawn code drew an element anew (Info's boxes by their key, Login's section by its key) the part does, and
 * where it kept one it keeps it: the panel's head, tabs, sections and Connection's fields stay as long as the panel does.
 */

import { render } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { register } from "../shared/region";
import { type Core, Connection, type ConnectionHandle, type ConnectionOptions, handleOf, newCore } from "./connection";
import { InfoSection } from "./infosection";
import { useDrawn } from "./drawn";
import { seenProbe } from "./info";
import { shownName } from "./list";
import { LoginSection, type LoginOptions } from "./loginsection";
import { can, conn, serverById } from "./state";

/** What MassimoParts.settingsPanel is given: Connection's options and the id of the server the panel is of. */
export interface PanelOptions extends ConnectionOptions {
  /** The id of the server the panel is of. */
  id: string;
  /** Takes the server on that answers at the server's addresses, with the id typed (takeOn, settings.ts). */
  take: (typed: string, taken: () => void) => Promise<void>;
  /** Closes the panel as Back does, asking where Connection's fields differ (closeSettingsAsked, settings.ts). */
  close: () => void;
}

// sectionSeq numbers the settings' sections and their take-on, for their ids.
let sectionSeq = 0;

/** nextSection gives the next number of a panel's ids, as a panel and its take-on are made. */
export function nextSection(): number {
  return ++sectionSeq;
}

/**
 * TakeOn puts the take-on of another server at the server id's
 * addresses (AP MobileApp v1.7, D164-C) above Connection's form in a
 * server's open settings while the last probe found another server at its
 * addresses and the app can take it on (takeNode, contract version 9), the
 * id of the one answering to copy, and takes it away once none does; a
 * probe still running keeps what the last one found (seenProbe). The form
 * is the shared TypedConfirm of ui/src/shared/typedconfirm.tsx, drawn by
 * connect-parts.js (MassimoParts.takeOn, connect.tsx; AP AppPages v1.1,
 * Block 7), as the sign-in card's confirmation that keeps a server open
 * is: the warning first, what taking it on means, the id of the server
 * answering as a text that copies itself with one tap, a field to enter it
 * into, and Take on, off until the field holds that id, spaces at its ends
 * aside, the line under the field saying where it differs; a failure is
 * said under it. A form of its own above Connection's, so that Enter in
 * Connection's fields never takes a server on, and Enter in its field with
 * another id sends nothing; the field is no part of Connection's draft.
 * What is typed stays while the form stays.
 */
function TakeOn({ node, take, at }: { node: string; take: PanelOptions["take"]; at: number }) {
  const host = useRef<HTMLDivElement>(null);
  const [n] = useState(nextSection);
  // told again at each moment the panel is drawn at (at), as fillTakeOn did, the same call each time (a fresh onTake closes over nothing that changes); what is typed stays while the node does
  // biome-ignore lint/correctness/useExhaustiveDependencies: at is the moment, not a value the call reads
  useLayoutEffect(() => {
    window.MassimoParts.takeOn(host.current!, { n, node, onTake: (typed, taken) => take(typed, taken) });
  }, [at, n, node, take]);
  useLayoutEffect(() => {
    const el = host.current!;
    return () => window.MassimoParts.takeOn(el, null);
  }, []);
  return <div class="server-take-on-host" data-n={String(n)} ref={host} />;
}

/** The section of Login or Info: hidden unless it is the one shown. */
const sectionClass = (cls: string, hidden: boolean) => "server-section " + cls + (hidden ? " hidden" : "");

function SettingsPanel({ c, o, login, line }: { c: Core; o: PanelOptions; login: LoginOptions; line: { current: HTMLElement | null } }) {
  // drawn at the moments the hand-drawn panel was drawn, fillFacts' (conn.drawn: renderServers' path; D41 decides whether the
  // parts follow the data), the data read untracked; the head, Info and the take-on keep what they had where the server is gone
  const at = conn.drawn;
  const now = useDrawn(() => {
    const s = serverById(o.id);
    if (!s) return null;
    const p = seenProbe(s);
    return { s, name: shownName(s), node: p.state === "other" && can("takeNode") ? p.node! : "" };
  });
  const held = useRef(now);
  if (now) held.current = now;
  const last = held.current && held.current.s;
  // the words of the head and the headings were set as the panel was built, as the hand-drawn panel's were
  const [words] = useState(() => ({ close: t("action.close"), server: t("connect.info.server"), certificate: t("connect.info.certificate") }));
  const node = held.current ? held.current.node : "";
  const shown = c.section.value;
  const tabId = (key: string) => `server-tab-${o.n}-${key}`;
  const sectionId = (key: string) => `server-section-${o.n}-${key}`;
  return (
    <>
      <div class="server-panel-head">
        <h3 class="server-panel-title">{held.current ? held.current.name : ""}</h3>
        <button type="button" class="icon-btn card-close server-close" aria-label={words.close} data-tip={words.close} onClick={() => o.close()}>×</button>
      </div>
      <Connection c={c} before={node ? <TakeOn node={node} take={o.take} at={at} /> : null} />
      <div class={sectionClass("server-login", shown !== "login")} id={sectionId("login")} data-section="login" role="tabpanel" aria-labelledby={tabId("login")}>
        <div class="server-facts"><LoginSection o={login} /></div>
        <Line line={line} />
      </div>
      {last && <InfoSection s={last} id={sectionId("info")} label={tabId("info")} hidden={shown !== "info"} words={words} />}
    </>
  );
}

/** Line is the Login section's message line (.server-msg), which showResult of components.js writes, and lets go of with the panel. */
function Line({ line }: { line: { current: HTMLElement | null } }) {
  const el = useRef<HTMLParagraphElement>(null);
  useLayoutEffect(() => {
    line.current = el.current;
    return () => {
      // the detached element holds no part and runs no time (dropResult, components.js)
      if (el.current) {
        dropResult(el.current);
        conn.lineFailures.delete(el.current); // the record would keep the panel alive
      }
      line.current = null;
    };
  }, [line]);
  return <p class="small cubes-msg server-msg hidden" role="status" ref={el} />;
}

/** settingsPanel draws a server's settings panel into host, the panel's element, and gives the handle of its Connection form. */
function settingsPanel(host: HTMLElement, o: PanelOptions): ConnectionHandle {
  const c = newCore(o);
  const line: { current: HTMLElement | null } = { current: null };
  // one object for the Login part's life (its tab's dot is the form's)
  const login: LoginOptions = { id: o.id, msg: () => line.current, left: (on) => { c.dot.value = on; } };
  render(<SettingsPanel c={c} o={o} login={login} line={line} />, host);
  return handleOf(c, () => render(null, host));
}

register("settingsPanel", settingsPanel);
