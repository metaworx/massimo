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
 * The parts follow the data (AP AppPages v2.2, Block 35): each reads the servers and probes it draws from conn, which are
 * signals, and is drawn again as they are written, patched in place, so that an open question and the focus stay. The head's
 * name, Info and the take-on stay as they were where the server is gone from conn.servers. What Connection's fields take of what
 * is kept is fillFacts' (settings.ts).
 * The panel's head, tabs, sections, Connection's fields and the Login section's message line stay as long as the panel does.
 */

import { render } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { register } from "../shared/region";
import { cardHome, placeCard } from "./cardplace";
import { type Core, Connection, type ConnectionHandle, type ConnectionOptions, handleOf, newCore } from "./connection";
import { isOwnServer } from "./core";
import { InfoSection } from "./infosection";
import { seenProbe } from "./info";
import { shownName } from "./list";
import { LoginSection, type LoginOptions } from "./loginsection";
import { can, conn, serverById } from "./state";
import type { Server } from "./types";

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
function TakeOn({ node, take }: { node: string; take: PanelOptions["take"] }) {
  const host = useRef<HTMLDivElement>(null);
  const [n] = useState(nextSection);
  // told again where another server answers; what is typed stays while the node does
  useLayoutEffect(() => {
    window.MassimoParts.takeOn(host.current!, { n, node, onTake: (typed, taken) => take(typed, taken) });
  }, [n, node, take]);
  useLayoutEffect(() => {
    const el = host.current!;
    return () => window.MassimoParts.takeOn(el, null);
  }, []);
  return <div class="server-take-on-host" data-n={String(n)} ref={host} />;
}

/** CardHost takes the card of the server on the phone while the panel has the tab "Server" (cardplace.ts), and gives it back before it goes. */
function CardHost() {
  useLayoutEffect(() => {
    placeCard();
    return cardHome;
  }, []);
  return <div class="server-core-host" />;
}

/** The section of Login, Info or Server: hidden unless it is the one shown. */
const sectionClass = (cls: string, hidden: boolean) => "server-section " + cls + (hidden ? " hidden" : "");

function SettingsPanel({ c, o, login, line }: { c: Core; o: PanelOptions; login: LoginOptions; line: { current: HTMLElement | null } }) {
  // the panel follows the servers and their probes (AP AppPages v2.2, Block 35): read here, so that a write draws it again; the
  // head, Info and the take-on keep what they had where the server is gone
  const found = serverById(o.id);
  let now: { s: Server; name: string; node: string } | null = null;
  if (found) {
    const p = seenProbe(found);
    now = { s: found, name: shownName(found), node: p.state === "other" && can("takeNode") ? p.node! : "" };
  }
  const held = useRef(now);
  if (now) held.current = now;
  const last = held.current && held.current.s;
  // the words of the head and the headings were set as the panel was built, as the hand-drawn panel's were
  const [words] = useState(() => ({ close: t("action.close"), server: t("connect.info.server"), certificate: t("connect.info.certificate") }));
  const node = held.current ? held.current.node : "";
  // the server on the phone's entry alone has the tab "Server" (D215-A), which appears as it answers who it is
  const server = !!found && isOwnServer(found);
  const shown = c.section.value;
  // a tab that went while shown leaves Connection in its place
  useLayoutEffect(() => {
    if (shown === "server" && !server) c.section.value = "connection";
  }, [shown, server, c]);
  const tabId = (key: string) => `server-tab-${o.n}-${key}`;
  const sectionId = (key: string) => `server-section-${o.n}-${key}`;
  return (
    <>
      <div class="server-panel-head">
        <h3 class="server-panel-title">{held.current ? held.current.name : ""}</h3>
        <button type="button" class="icon-btn card-close server-close" aria-label={words.close} data-tip={words.close} onClick={() => o.close()}>×</button>
      </div>
      <Connection c={c} server={server} before={node ? <TakeOn node={node} take={o.take} /> : null} />
      <div class={sectionClass("server-login", shown !== "login")} id={sectionId("login")} data-section="login" role="tabpanel" aria-labelledby={tabId("login")}>
        <div class="server-facts"><LoginSection o={login} /></div>
        <Line line={line} />
      </div>
      {last && <InfoSection s={last} id={sectionId("info")} label={tabId("info")} hidden={shown !== "info"} words={words} />}
      {server && (
        <div class={sectionClass("server-core", shown !== "server")} id={sectionId("server")} data-section="server" role="tabpanel" aria-labelledby={tabId("server")}>
          <CardHost />
        </div>
      )}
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
