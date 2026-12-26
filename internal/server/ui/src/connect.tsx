// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect.tsx
 *
 * The entry point of the apps' connect page's bundle, which make ui bundles into ui/connect-parts.js: the page itself
 * (AP AppPages v2.1, Block 23: what was its script connect.js is the typed modules of src/connect/, whose design it keeps, one
 * section a module) and the shared parts the page draws with (AP Dropdowns v1.2, Block 6).
 *
 * The page (connect.html, docs/app.md): the servers the app keeps, sorted by the name shown, each probed at its LAN and
 * its remote address, marked where the app holds a session, and opened in the app by a tap, the app asking for the
 * fingerprint first where a login is kept; the list's ☰ in the header (the app's version, Add server…, Sign out of all,
 * Forget all stored credentials, App settings, Exit); the servers discovery finds and an address typed, probed before
 * they are added, in a card shown while the list is empty or from the ☰; the fingerprint sheet of a self-signed
 * certificate; a server's settings with Open at start, its session, its certificate, its login by fingerprint with
 * Store login, which asks for the password in the page's dialog where the server asks for it first, and the keys and
 * sessions of the phone's left valid there, and the row's sign-in icon that opens its sign-in card; the app's own
 * settings, its appearance; a server's settings or App settings open at the start where a server's ☰ asked for them; a
 * server whose page failed to load said not to answer; Back, which the app sends as an event while the page has told it
 * that something is open, and which closes the layers in turn, the topmost first (syncBack, closeTop of
 * src/connect/back.ts); a pull down in the app, which checks every server again as ↻ does; the server on the phone,
 * in the add-on "Massimo Server", where the app has `core`; what an action came to, as a message at the page's foot. Everything goes through the
 * app's bridge, window.massimo, whose calls answer with promises and whose events arrive as "massimo" events on
 * window; a browser has no bridge and sees a line saying that the page is the app's. connect.html loads i18n.js and
 * components.js, then this bundle, without app.js; the page starts (init of src/connect/start.ts) as the document is
 * read, DOMContentLoaded.
 *
 * A server's settings panel is a part too (src/connect/settingspanel.tsx, Block 27): its head, tabs, Connection, Login and Info, following the data they read (Block 35), into the element settings.ts makes, which MassimoParts.settingsPanel gives the form's handle for.
 *
 * The list of servers is a part too (src/connect/serverlist.tsx, Block 28): its rows, drawn into #server-list by drawList, which renderServers
 * calls as the data changes, the head of each row being MassimoParts.serverHead's.
 *
 * The cards of the page are parts too (src/connect/cards.ts, Block 29): the Add card with the servers found and the Add form
 * (addcard.tsx, foundlist.tsx, addform.tsx), App settings (appcard.tsx) and the server on the phone (corecard.tsx), each
 * drawn into its section of connect.html once at the page's start (mountCards), as the sheets and the list are, and follow the found list,
 * the search and the server's status.
 *
 * The page's four sheets are parts too (src/connect/sheets.tsx, Block 25): the fingerprint sheet, the move sheet, the
 * question of a link and the sign-in that confirms a new server (src/connect/signin.tsx, AP AppPages v2.2, Block 31),
 * drawn into #sheets by mountSheets at the page's start, which askTrust, askLink, askMove and askSignIn ask.
 *
 * What the bundle holds of the parts: the floating box and its confirmation, the link's body as the shared list of facts, and no
 * region of the web page. The modules reach them as window.MassimoParts.confirm and window.MassimoParts.facts (docs/app.md,
 * "A confirmation on the connect page", and the Info bullet of a server's settings, where the link's body is drawn), and the boxes open as
 * MassimoParts.open (their count), closeTop and watch, which Back reads (docs/app.md, "Back"), MassimoParts.takeOn,
 * the form of the take-on of another server, the shared TypedConfirm (AP AppPages v1.1, Block 7; docs/app.md), the
 * list's row of page links as MassimoParts.pageLinks (Block 11), a server's settings panel, its tabs, Connection's form,
 * Login and Info, as MassimoParts.settingsPanel (src/connect/settingspanel.tsx, Blocks 8, 26 and 27), the password's dialog as
 * MassimoParts.askPassword(params, host), the host the page's own (Block 5), the dialog's eye as
 * MassimoParts.reveal(on) (Block 18), and the list's ☰ as MassimoParts.menu (src/connect/listmenu.tsx, Block 6), and a
 * server's row, its head and ⋯, as MassimoParts.serverHead (src/connect/serverhead.tsx, Blocks 12 and 14), and the
 * messages at the page's foot as MassimoParts.toast (shared/toast.ts, AP UiCleanup, Block 4), and the lines of the
 * page's own elements, which showResult of components.js hands to MassimoParts.result and lets go of with
 * MassimoParts.resultOut (shared/result.tsx, Block 5). The page holds what it draws with: the style sheet, the texts of
 * i18n.js and the marks' symbols, mark-warn and mark-x.
 *
 * The names on window (D37-A): the modules call each other by import, and put on window only the names that the UI tests
 * (tools/ui-test/test_connect.py, test_connect_logic.py) and the Android tests (androidTest, conn.*) read by name, each
 * at the end of its module:
 *   state.ts: conn, serverById, back; addresses.ts: parseURL, addressURLs, hostOf, isPrivateHost, plainOutside, plainHTTP,
 *   hasCA, serviceURL; probe.ts: loadServers, keepServer, APP_NEEDS, certOf, versionNote, probeState, probeServer;
 *   move.ts: moveableLan; list.ts: rowBadge, stateBadge, shownName, savedAt, byName, rowMenuState, shownDown, renderMenu,
 *   renderServers; queue.ts: sheets; signout.ts: signOut, signedOutAll (AP AppPages v2.2, Block 34); open.ts: caNotGoneOn; settings.ts: toggleSettings, showSection, keptValues, connectionDiffers;
 *   login.ts: keysLeft, sessionsLeft, hasPending; password.ts: askPassword, storeAsked, stepFailed, refusalSaid;
 *   info.ts: fmtWhen, seenProbe; pages.ts: firstPage, pageNow, showPage; trust.ts: keyForm; add.ts: takes; found.ts:
 *   namedByAddress.
 *
 * A server's sheet that others wait behind says so with frames and a line (shared/sheetwait.tsx, AP AppPages v2.2,
 * Block 33), which the sheets' part draws into each sheet (src/connect/sheets.tsx).
 *
 * The server on the phone (AP MobileApp v2.0, Block 7) has its card (src/connect/corecard.tsx, its state and its calls in
 * core.ts) and its two dialogs, MassimoParts.phoneOwner and MassimoParts.phonePassword (src/connect/coredialogs.tsx): the
 * first owner made in the app (D205-C), and a forgotten password set (D206-C), drawn into #phone-ask.
 */

"use strict";

import { signal } from "@preact/signals";
import { render } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Outcome } from "./shared/action";
import { ResultLine } from "./shared/badge";
import "./connect/add";
import "./connect/addcard";
import "./connect/addform";
import "./connect/addresses";
import "./connect/app";
import "./connect/appcard";
import "./connect/back";
import "./connect/cards";
import "./connect/core";
import "./connect/corecard";
import "./connect/coredialogs";
import "./connect/fragment";
import "./connect/found";
import "./connect/foundlist";
import "./connect/info";
import "./connect/link";
import "./connect/list";
import "./connect/listmenu";
import "./connect/login";
import "./connect/move";
import "./connect/open";
import "./connect/pages";
import "./connect/password";
import "./connect/probe";
import "./connect/remove";
import "./connect/sheets";
import "./connect/serverhead";
import "./connect/serverlist";
import "./connect/settingspanel";
import "./connect/settings";
import "./connect/signin";
import "./connect/signout";
import "./connect/state";
import "./connect/trust";
import { factList } from "./connect/infosection";
import { init } from "./connect/start";
import type { Confirmation, InfoFact, LinksHandle, TakeOnArgs } from "./connect/types";
import { KvList } from "./shared/kv";
import { live } from "./shared/live";
import { type PageLink, PageLinks } from "./shared/pagelinks";
import { reveal } from "./shared/password";
import { askPassword } from "./shared/passwordask";
import { closeTopPopup, openPopups, watchPopups } from "./shared/popup";
import { Question, useAsk, useBusy } from "./shared/question";
import { parts, register } from "./shared/region";
import { resultIn, resultOut } from "./shared/result";
import { toastParts } from "./shared/toast";
import { mountToasts } from "./shared/toasts";
import { mountTooltip } from "./shared/tooltip";
import { TypedConfirm } from "./shared/typedconfirm";

/**
 * Asking is the question of one ask, from its first drawing until it is answered; gone then takes it off the page.
 * item is the item of from's menu that has the focus as it is asked, null for none.
 */
function Asking({ from, item, q, gone }: { from: HTMLElement; item: Element | null; q: Confirmation; gone: () => void }) {
  const [held] = useState(() => live({ asking: true }));
  const ask = useAsk<HTMLElement>(held);
  const went = useRef(false);
  ask.ref.current = from;
  ask.from.current = item; // the box may take the focus from there, as from its button
  const over = !ask.asking && !ask.sending.busy;
  // after useAsk's effect, which has given the focus back by then
  // biome-ignore lint/correctness/useExhaustiveDependencies: told once, as the question ends
  useLayoutEffect(() => {
    if (!over) return;
    if (!went.current) q.onNo?.();
    queueMicrotask(gone);
  }, [over]);
  if (!ask.asking) return null;
  return (
    <Question ask={ask} kind={q.kind} text={q.text} yes={q.yes} no={q.no} focusNo={q.focusNo} onYes={async () => {
      went.current = true;
      try {
        await q.onYes();
      } finally {
        ask.done();
      }
    }} />
  );
}

/** Each element's box, while it has one. */
const boxes = new WeakMap<Element, Element>();

/**
 * confirm asks whether to go on, in a floating box under from, an element
 * of the page that stays where it is: Cancel, and the button that goes on,
 * which gets the focus unless the user has gone elsewhere than from
 * meanwhile. An element whose question is open or whose answer is still
 * being sent is not asked again. A menu's question is asked from the menu's
 * button, its summary, as its items are hidden once one is chosen; the
 * focus may still be on the item.
 */
function confirm(from: HTMLElement, q: Confirmation): void {
  if (boxes.get(from)?.isConnected) return;
  const host = document.createElement("div");
  host.style.display = "contents"; // takes no place in a row of buttons, nor a gap
  const menu = from.closest("details.menu");
  const item = menu?.contains(document.activeElement) ? document.activeElement : null;
  // beside its element, so that a box asked in a modal dialog is in it; not in a menu, which hides what it holds once closed
  (menu || from).after(host);
  boxes.set(from, host);
  const gone = () => {
    render(null, host);
    host.remove();
    if (boxes.get(from) === host) boxes.delete(from);
  };
  render(<Asking from={from} item={item} q={q} gone={gone} />, host);
}

/** TakeOn is the take-on's form: a TypedConfirm, with what the take-on keeps of its own, what is typed and what the app said. */
function TakeOn({ n, node, onTake }: TakeOnArgs) {
  const [typed, setTyped] = useState("");
  const [said, setSaid] = useState<Outcome | null>(null);
  const send = useBusy();
  const matches = (v: string) => !!node && v.trim() === node;
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (send.busy || !matches(typed)) return;
    send.run(async () => {
      try {
        await onTake(node, () => {
          setTyped("");
          setSaid(null);
        });
      } catch (e) {
        setSaid({ text: t("connect.takeOn.failed", { error: (e as Error).message }), ok: false });
      }
    });
  };
  // no copyLabel: the copy is named after the id itself ("Copy …"), so that its name holds the text it shows
  return (
    <form class="keep-open server-take-on" noValidate onSubmit={submit}>
      <TypedConfirm name="server-take-on" ids={{ warning: `server-take-on-warning-${n}`, hint: `server-take-on-hint-${n}`, field: `server-take-on-field-${n}` }}
        warning={t("connect.takeOn.warning")} text={t("connect.takeOn.text")} shown={node}
        enter={t("connect.takeOn.enter")} differs={t("connect.takeOn.differs")} confirm={t("connect.takeOn.confirm")}
        value={typed} setValue={setTyped} matches={matches} busy={send.busy}
        msg={<ResultLine cls="small cubes-msg server-msg server-take-on-msg" role="alert" res={said} />} />
    </form>
  );
}

/**
 * takeOn draws the take-on's form in host, or, with null, takes it away; drawn again with another id it keeps what
 * is typed, as the page keeps the form while the same server answers.
 */
function takeOn(host: HTMLElement, p: TakeOnArgs | null): void {
  render(p && <TakeOn {...p} />, host);
}

/** The list's pages, in the row's order (AP AppPages v1.1, Block 11): Servers, Add server and the app's Settings. */
const LIST_PAGES: PageLink[] = [
  { view: "servers", icon: "icon-servers", key: "connect.servers" },
  { view: "add", icon: "icon-plus", key: "connect.pageAdd" },
  { view: "app", icon: "icon-cog", key: "connect.pageApp" },
];

/**
 * mountPageLinks draws the list's row of page links into box, and returns
 * the handle that says which page is shown; a click on another page is
 * told to onPick with its view ("servers", "add" or "app").
 */
function mountPageLinks(box: HTMLElement, onPick: (view: string) => void): LinksHandle {
  const state = signal({ current: "", settings: false });
  const Row = () => {
    const { current, settings } = state.value;
    // the names are measured again at each show, the language being the page's own at its start and the plain code's to change
    return <PageLinks pages={settings ? LIST_PAGES : LIST_PAGES.filter((p) => p.view !== "app")} current={current} onPick={onPick} watch={[state.value]} label="connect.pages" />;
  };
  render(<Row />, box);
  return { show: (current, settings) => { state.value = { current, settings }; } };
}

/** facts draws the link's body (askAppLink of info.ts) into the element host of the page, a list of KvList as the Info part's (infosection.tsx), again in place at each call. */
function facts(host: HTMLElement, rows: InfoFact[]): void {
  render(<KvList facts={factList(rows)} />, host);
}

register("confirm", confirm);
register("takeOn", takeOn);
register("facts", facts);
register("askPassword", askPassword);
// whether the password dialog offers its eye, which the page sets at each opening from the probe's answer (password.ts askPassword; AP AppPages v1.4, Block 18)
register("reveal", (on: boolean) => {
  if (reveal.peek() !== on) reveal.value = on;
});
register("pageLinks", mountPageLinks);
register("open", openPopups);
register("closeTop", closeTopPopup);
register("watch", watchPopups);
register("toast", toastParts);
register("result", resultIn);
register("resultOut", resultOut);
(window as unknown as { MassimoParts: typeof parts }).MassimoParts = parts;
mountToasts();
mountTooltip();
toastsReady(); // the calls made before the parts ran (components.js)
// the page starts as the document is read, as the script that this bundle replaced did, once everything above has run
document.addEventListener("DOMContentLoaded", init);
