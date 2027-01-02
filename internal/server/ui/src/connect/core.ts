// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/core.ts
 *
 * The server on the phone on the apps' connect page (AP MobileApp v2.0, Block 7; on this structure of AP AppPages v2.1, Block 23):
 * what the card is drawn from (card), the status the app last gave, the value a call is saving, and the card's calls (the mode, the
 * two switches, the maintenance mode's, the add-on's download and setup, the server's first owner, a forgotten password, the
 * deletion of its data, and the way to its page), and
 * who that server is, so that it is offered for adding under no other address (AP MobileApp v2.3; ownNode, ownServer, openOwn). The
 * card is a part, corecard.tsx; its dialogs are parts of coredialogs.tsx.
 */

import { signal } from "@preact/signals";
import { addServer } from "./add";
import { placeCard } from "./cardplace";
import { shownName } from "./list";
import { probed } from "./login";
import { askSheet, moveableLan } from "./move";
import { openServer } from "./open";
import { firstPage, focusLinks, pageNow } from "./pages";
import { keepServer, loadServers, probeServer } from "./probe";
import { inSheets } from "./queue";
import { settingsClosed } from "./settings";
import { signInUnasked } from "./signin";
import { $, can, conn, say, serverById, takeBack } from "./state";
import type { CoreCalls, CoreStatus, OwnerMade, ProbeResult, Server } from "./types";

// CORE_MODES are the modes the core runs in, the app's `mode` (docs/app.md,
// "The server on the phone's status"): off, the app a client only; foreground,
// while the app is open; permanent, always, in the background.
export const CORE_MODES = ["off", "foreground", "permanent"];

/** coreModeOf is the mode a status names, off for a status without one. */
export function coreModeOf(s: CoreStatus | null | undefined): string {
  return s && s.mode && CORE_MODES.includes(s.mode) ? s.mode : "off";
}

/** What the card is drawn from; the card follows each (AP AppPages v2.2, Block 35). */
export const card = {
  /** The status the app last gave (core.status(), a call's answer, the event core), null before it did or where it did not. */
  status: signal<CoreStatus | null>(null),
  /** Why the app did not give it, where its status could not be read. */
  failed: signal(""),
  /** The one value of the card a call is saving, shown meanwhile. */
  own: signal<{ mode?: string; boot?: boolean; lan?: boolean; maintenance?: boolean }>({}),
  /** A change of the card is being sent (coreSet). */
  sending: signal(false),
  /** While the new owner's login is stored (storeLogin): no change of the server is sent and its data is not deleted. */
  storing: signal(false),
  /** Counts the redraws asked for, so that a control the user changed where nothing else did is set back. */
  draws: signal(0),
  /** Where the card is (cardplace.ts): on Add server (or hidden), on the Settings page ("app") or in the tab "Server". */
  place: signal<"add" | "app" | "tab">("add"),
  /** The node of the phone's own server once it has answered who it is (own.node), "" before: the tab "Server" follows it. */
  node: signal(""),
};

// counts the statuses the card was drawn from, so that a reading that was overtaken is dropped (readCore)
let seq = 0;
// "always" is being asked about, or a dialog is open (onCoreMode, forgotPassword)
let asking = false;

// who the phone's own server is, as it answered at its loopback address while the add-on said it runs there: its node, which
// discovery and a link name, and the fingerprint of its CA, which its certificate at any other address shows ("" for none).
// Kept while the page lives, and the node told only while the server runs or starts (ownNode).
const own = { node: "", ca: "" };
// the address of the run that was asked who answers there, "" for none, so that a run is asked once
let askedAt = "";
// the latest question of who answers (whoAnswers)
let answered: Promise<unknown> = Promise.resolve();
// called at the next status that does not say that the server is starting (ownServer)
let settled: (() => void)[] = [];
// the longest an add waits to learn whether what it adds is the phone's own server: the status, a start under way (a restart
// can take half a minute, and one that hangs does not end) and the question of who answers. Then it goes on as though it were
// not, and the start it gave up on is not waited for again (gaveUp).
const OWN_WAIT_MS = 15000;
let gaveUp = false;
// the opening of the phone's own server under way, which a second ask for it shares: the card's button and two questions
// queued would else save it twice (openCore)
let opening: Promise<boolean> | null = null;
// the save of its entry under way, which an opening and an invitation's share (phoneEntry)
let entering: Promise<Server | null> | null = null;

/** Invitation is what openOwn does with an invitation's link (link.ts): whom it is for, how the code is dropped, and the opening at its fragment. */
export interface Invitation {
  user: string;
  forget: () => void;
  open: (s: Server) => Promise<boolean>;
}

/** coreCalls is the server on the phone's calls where the app has it, else null. */
export function coreCalls(): CoreCalls | null {
  const core = conn.bridge && conn.bridge.core;
  return core && typeof core.status === "function" ? core : null;
}

/**
 * showCore takes a status the app gave (a call's answer, a `core` event) and the card draws it. st null is a status the app did
 * not give (why: the words), which leaves the card's controls off, since the app's state is not known.
 */
export function showCore(st: CoreStatus | null | undefined, why = "") {
  const got = st && typeof st === "object" ? st : null;
  card.status.value = got;
  card.failed.value = got ? "" : why;
  seq++;
  askOwn(got);
  placeCard();
}

// askOwn asks the loopback address at which the add-on says its server runs who answers there, once for each run
// (whoAnswers). Only the loopback is asked, where the core listens.
function askOwn(st: CoreStatus | null) {
  const url = st?.running === true && st.url && new URL(st.url).hostname === "127.0.0.1" ? st.url : "";
  if (url !== askedAt) {
    askedAt = url;
    if (url) answered = whoAnswers(url);
  }
  if (st?.starting === true) return;
  gaveUp = false;
  settled.splice(0).forEach((done) => done());
}

// whoAnswers probes the server's address, for its node and its CA, which the app pins by the add-on's key and which sends
// nothing the app holds, and takes that node off the list of the servers found. Where the node or the CA did not come, it is asked again, at the next
// status or the next add; a CA known of the same node stays.
async function whoAnswers(url: string) {
  let results: ProbeResult[] = [];
  try {
    results = (await conn.bridge!.probe([url], "")) || [];
  } catch (e) {
    // no answer
  }
  const node = results.find((r) => r.ok && r.node)?.node;
  if (!node) {
    askedAt = "";
    return;
  }
  const ca = results.find((r) => r.ca)?.ca || "";
  if (!ca) askedAt = "";
  own.ca = ca || (node === own.node ? own.ca : "");
  own.node = node;
  card.node.value = node;
  conn.found = conn.found.filter((f) => f.node !== node);
}

// atPhone says whether url is the server on the phone's address at the phone itself: the loopback, at the add-on's port.
function atPhone(url: string): boolean {
  try {
    const u = new URL(url);
    return (u.protocol === "http:" || u.protocol === "https:") && ["127.0.0.1", "localhost", "[::1]"].includes(u.hostname) && u.port === "8099";
  } catch (e) {
    return false;
  }
}

/**
 * isOwnServer says whether s is the entry of the server on the phone (D215-A), whose settings have the tab "Server": one kept
 * at the loopback at the add-on's port, or with the node that the server answered with, unless the CA held of it is another
 * than the phone's (otherBox). Without `core` there is none.
 */
export function isOwnServer(s: Server): boolean {
  if (!coreCalls()) return false;
  const node = card.node.value;
  if (atPhone(s.lan) || atPhone(s.remote)) return true;
  return !!node && s.node === node && !(own.ca && s.ca_fingerprint && s.ca_fingerprint !== own.ca);
}

/**
 * ownNode is the node of the phone's own server while the status says that it runs or starts, else "": one that does not is
 * not announced, and another device may have its node now (a backup restored there).
 */
export function ownNode(): string {
  const st = card.status.peek();
  return st?.running === true || st?.starting === true ? own.node : "";
}

/**
 * loopbackOf is the address of the server on the phone where s has it and that server runs, else "": what is sent there never
 * leaves the phone, so an invitation is opened at it before any address of the network.
 */
export function loopbackOf(s: Server): string {
  const st = card.status.peek();
  if (st?.running !== true || !st.url || new URL(st.url).hostname !== "127.0.0.1") return "";
  return s.lan === st.url || s.remote === st.url ? st.url : "";
}

/**
 * ownServer is the phone's own server where it runs now and has answered who it is, else null: what says, before a server is
 * added, whether it is this one. It reads the status anew (a link can be followed as the app comes back to the front, ahead of
 * the event that says that the server starts again, while the add-on says starting as soon as it knows that the app is in
 * front), waits for a start under way and asks who answers, OWN_WAIT_MS at most in all.
 */
export async function ownServer(): Promise<typeof own | null> {
  if (!coreCalls()) return null;
  let over = false;
  let timer = 0;
  const limit = new Promise<null>((done) => {
    timer = window.setTimeout(() => {
      over = true;
      gaveUp = card.status.peek()?.starting === true;
      done(null);
    }, OWN_WAIT_MS);
  });
  const ask = async () => {
    // a change of the card on its way draws its own answer, which a reading would drop (readCore)
    if (!card.sending.peek()) await readCore(false);
    while (!over && !gaveUp && card.status.peek()?.starting === true) await new Promise<void>((done) => settled.push(done));
    askOwn(card.status.peek()); // again where it did not answer, or not with its CA
    await answered;
    return card.status.peek()?.running === true && own.node ? own : null;
  };
  try {
    return await Promise.race([ask(), limit]);
  } finally {
    clearTimeout(timer);
  }
}

// signed is work, for a followed link, which has no button that shows that the page is busy with it: where it takes more than
// a moment, a message says that the link is being checked, until it is done.
async function signed<T>(work: Promise<T>): Promise<T> {
  let toast: ReturnType<typeof showToast> | undefined;
  const timer = window.setTimeout(() => {
    toast = showToast(t("connect.link.checking"), { kind: "info", timeout: 0 });
  }, 500);
  try {
    return await work;
  } finally {
    clearTimeout(timer);
    toast?.cancel();
  }
}

/**
 * openOwn is what becomes of a server to add that turns out to be the phone's own, by the node or the CA that one of shows
 * names: it is never added at another address (AP MobileApp v2.3). Null, and the add goes on, where it is not, and where the
 * server does not run; where shows name CAs and none is the phone's, it is another server, whatever node it gives. Else the
 * user is told why and asked to open it as the list has it, "This phone" where it has not (openCore), and the answer says
 * whether it was opened; false with a message and no question where the list's entry of its node is another server's
 * (otherBox). turn is told as the question's or that message's turn comes; followed says that the add is of a link another app
 * sent, whose wait a message shows (signed).
 *
 * An invitation is asked about as a saved server's is, naming whom it is for, and the server, saved first where the list has
 * it not (phoneEntry), is opened at the invitation's fragment, at the loopback where the entry has it (loopbackOf), else as
 * any server's is, refused over plain HTTP (docs/app.md, "Over plain HTTP"). The code is forgotten on every way but the
 * opening, which forgets it itself.
 */
export async function openOwn(shows: ({ node?: string; ca?: string } | null | undefined)[], { turn, followed, invitation }: { turn?: () => void; followed?: boolean; invitation?: Invitation } = {}): Promise<boolean | null> {
  const asked = () => (followed ? signed(ownServer()) : ownServer());
  const mine = await asked();
  if (!mine || !shows.some((x) => x?.node === mine.node || (!!mine.ca && x?.ca === mine.ca))) return null;
  // another CA than the loopback's is another server's, one restored from the same backup without its key among them
  const cas = shows.map((x) => x?.ca).filter(Boolean);
  if (mine.ca && cas.length && !cas.includes(mine.ca)) return null;
  // the entry that openCore opens: at the loopback, else the one of the server's node at another address (ownEntry)
  const url = card.status.peek()!.url;
  const atLoopback = conn.servers.find((s) => s.lan === url || s.remote === url);
  const other = !atLoopback && otherBox(mine);
  const refuse = () => {
    invitation?.forget();
    return false;
  };
  if (other) {
    if (turn) turn();
    sayOtherBox(other);
    return refuse();
  }
  const saved = atLoopback || conn.servers.find((s) => s.node === mine.node);
  const name = saved ? shownName(saved) : t("connect.coreName");
  const what = invitation
    ? { text: t("connect.invite.open", { name, user: invitation.user }), yes: t("connect.invite.yes"), no: t("action.cancel") }
    : { title: t("connect.ownTitle"), text: t("connect.ownText", { name }), yes: t("connect.ownYes"), no: t("action.cancel") };
  const answer = await inSheets("move-dialog", () => {
    if (turn) turn();
    return askSheet(what);
  });
  if (answer !== "yes") return refuse();
  // the server may have stopped, or be starting anew, while the question was open
  if (!(await asked())) return refuse();
  if (!invitation) return openCore();
  // not openCore, whose one opening under way has no fragment
  const s = await phoneEntry();
  return s ? invitation.open(s) : refuse();
}

// otherBox is the entry with the node the loopback answered with and another CA than it showed: another server with that
// identity, as one whose backup was restored on the phone without its users and key. It is neither moved nor opened as the
// phone's own, and as the app keeps one entry of a node with a CA, the phone's own is not added beside it (AP MobileApp
// v2.4, D211-A).
function otherBox(mine: typeof own | null): Server | undefined {
  if (!mine?.ca) return undefined;
  return conn.servers.find((s) => s.node === mine.node && !!s.ca_fingerprint && s.ca_fingerprint !== mine.ca);
}

// sayOtherBox says that the entry s stands in the way of the phone's own server.
function sayOtherBox(s: Server) {
  say(t("connect.ownOther", { name: shownName(s) }), { kind: "error" });
}

// redraw draws the card again from what it holds, so that a control the user changed shows what stands.
function redraw() {
  card.draws.value = card.draws.peek() + 1;
}

// coreSet sends one change of the card to the app, `field` the mode, boot or
// lan, and draws the status it answers; the control shows the value chosen
// until then, and a change of the card while one is sent is drawn back,
// as a setting saved at once does. The answer is drawn only if no event and
// no reading drew the card since the call was made (seq, as readCore
// holds): the app takes the answer's status when the call runs and posts it
// later, while its own events are posted as the core moves, so an answer
// that left the app before such an event can arrive after it, and the older
// state would stand over the newer; the card then shows the newer one. A call
// that fails says so in a message, the app's words, and the card shows the
// state as it was. It resolves whether the app took it.
export async function coreSet(field: "mode" | "boot" | "lan", value: string | boolean): Promise<boolean> {
  const core = coreCalls();
  if (!core || busy()) {
    redraw();
    return false;
  }
  const at = seq;
  card.sending.value = true;
  card.own.value = { [field]: value };
  let ok = false;
  try {
    let st: CoreStatus;
    if (field === "mode") st = await core.setMode(value as string);
    else if (field === "boot") st = await core.setBoot(value as boolean);
    else st = await core.setLan(value as boolean);
    ok = true;
    card.sending.value = false;
    card.own.value = {};
    if (at === seq) showCore(st && typeof st === "object" ? st : card.status.peek());
  } catch (e: any) {
    card.sending.value = false;
    card.own.value = {};
    say(t("connect.coreFailed", { error: e.message }), { kind: "error" });
  }
  return ok;
}

// sendMaintenance sends the maintenance mode's switch and reads the status
// again, the switch showing the value chosen until then. A call that fails
// says so in a message, and the switch shows the state as it is read.
async function sendMaintenance(on: boolean) {
  const core = coreCalls();
  if (!core || busy()) {
    redraw();
    return;
  }
  card.sending.value = true;
  card.own.value = { maintenance: on };
  try {
    await core.setMaintenance(on);
  } catch (e: any) {
    say(t("connect.coreFailed", { error: e.message }), { kind: "error" });
  }
  await readCore(false);
  card.sending.value = false;
  card.own.value = {};
  redraw();
}

/**
 * onCoreMaintenance takes the maintenance mode's switch (AP IncidentTools v1.2, Block 12): on asks once, in the shared
 * floating box, since it shuts everybody out, and leaves the switch off at any other answer; off is sent at once.
 */
export function onCoreMaintenance(input: HTMLInputElement) {
  const on = input.checked;
  if (busy() || asking) {
    redraw();
    return;
  }
  if (!on) {
    sendMaintenance(false);
    return;
  }
  asking = true;
  card.own.value = { maintenance: true };
  redraw();
  window.MassimoParts.confirm(input, {
    text: t("connect.coreMaintenanceQuestion"),
    yes: t("maintMode.on"),
    onYes: async () => {
      asking = false;
      await sendMaintenance(true);
    },
    onNo: () => {
      asking = false;
      card.own.value = {};
      redraw();
    },
  });
}

// makeOwner opens the dialog that makes the phone's server's first owner
// (MassimoParts.phoneOwner, coredialogs.tsx; D205-C), the mode chosen
// shown meanwhile, and reads the status again; it resolves what was made,
// null for nothing. The dialog offers to store the login by fingerprint
// where the phone has a strong biometric and the app can sign in unasked.
async function makeOwner(mode: string): Promise<OwnerMade | null> {
  const core = coreCalls();
  if (!core) return null;
  asking = true;
  if (mode) card.own.value = { mode };
  redraw();
  let made: OwnerMade | null = null;
  try {
    const keep = conn.can && can("keep") && can("signInStart") && can("signInFinish");
    made = await window.MassimoParts.phoneOwner($("phone-ask"), core, keep);
  } finally {
    asking = false;
    card.own.value = {};
    redraw();
    await readCore(false);
  }
  return made;
}

// busy says whether a call of the card is under way, or the new owner's login is being stored.
const busy = () => card.sending.peek() || card.storing.peek();

// storeLogin stores the new owner's login by fingerprint once the server
// runs (AP MobileApp v2.7, Block 27): it adds "This phone" by the sign-in
// that saves a server pinned and keeps the login, the fingerprint prompt the
// one thing asked. The password is in login alone, which ends with the call.
// Where the mode was not taken (taken), the server does not run, a step
// fails or the prompt is not passed, one line says where it can be stored.
async function storeLogin(login: OwnerMade["login"], taken: boolean) {
  if (!login) return;
  // Add server stays the page while the first server is saved, so that the card stays under the user (D215-A)
  const stay = conn.page === null && pageNow() === "add";
  if (stay) conn.page = "add";
  card.storing.value = true;
  try {
    if (await keepOwnerLogin(login, taken)) return;
  } finally {
    card.storing.value = false;
    // the first page is still Add server where nothing was saved: the page is the first one again
    if (stay && conn.page === "add" && firstPage() === "add") conn.page = null;
  }
  say(t("connect.phoneLoginLater"));
}

// FRONT_SHOWN_MS is how long the page waits to be visible once the app says it is in front.
const FRONT_SHOWN_MS = 10_000;

// inFront waits until the app is in front and the page visible: under Always Massimo Server's setup and Android's dialogs
// lie over the app, which shows no fingerprint prompt then. False where that does not come in time.
async function inFront(): Promise<boolean> {
  if (can("front")) {
    try {
      if ((await conn.bridge!.front!()) === false) return false;
    } catch (e) {
      return false;
    }
  }
  if (document.visibilityState !== "visible") {
    await new Promise<void>((resolve) => {
      const done = () => {
        if (document.visibilityState !== "visible") return;
        clearTimeout(timer);
        document.removeEventListener("visibilitychange", done);
        resolve();
      };
      const timer = setTimeout(() => {
        document.removeEventListener("visibilitychange", done);
        resolve();
      }, FRONT_SHOWN_MS);
      document.addEventListener("visibilitychange", done);
    });
  }
  return document.visibilityState === "visible";
}

// keepOwnerLogin adds "This phone" by the sign-in that saves a server pinned
// and keeps the login; true where it is kept.
async function keepOwnerLogin(login: NonNullable<OwnerMade["login"]>, taken: boolean): Promise<boolean> {
  const url = (taken && (await ownServer()) && card.status.peek()?.url) || "";
  if (url && (await inFront()) && (await dropStale(url, own.node))) {
    const server = await signInUnasked(url, login.user, login.password, own.node, t("connect.coreName"));
    // the app saves the server before it signs in, so that a sign-in that fails can leave an entry: the list read again
    await loadServers();
    if (server) {
      await probeServer(serverById(server.id));
      if (!(await inFront())) return false;
      try {
        const kept = await conn.bridge!.keep!(server.id, url);
        await loadServers();
        if (kept === true) return true;
      } catch (e) {
        // said by the line below
      }
    }
  }
  return false;
}

// dropStale removes an entry that an earlier server of this phone left at
// url: another node than node, as one from before the add-on's data was
// cleared or the add-on was installed anew. It forgets what was kept of that
// server, so that the new one is not added beside it. False where such an
// entry stays, since it names another address too or could not be removed.
async function dropStale(url: string, node: string): Promise<boolean> {
  await loadServers();
  for (const s of conn.servers.filter((x) => (x.lan === url || x.remote === url) && !!x.node && x.node !== node)) {
    if ([s.lan, s.remote].some((a) => !!a && a !== url)) return false;
    try {
      await conn.bridge!.remove(s.id, "");
    } catch (e) {
      return false;
    }
    await loadServers();
  }
  return true;
}

/**
 * onCoreMode takes a mode chosen with the radio input: the one already held changes nothing, a mode that runs the server needs
 * its owner first (makeOwner), "always" then asks, in the shared floating box, and calls setMode only at Yes (a notification
 * stays, Android is asked for what the mode needs, the Cube accepts one client); another mode is sent at once. Cancel, Escape
 * and a click outside leave the mode as it was.
 */
export async function onCoreMode(input: HTMLInputElement) {
  const mode = input.value;
  if (busy() || asking || mode === coreModeOf(card.status.peek())) {
    redraw();
    return;
  }
  let made: OwnerMade | null = null;
  if (mode !== "off" && !(card.status.peek()?.owner === true)) {
    made = await makeOwner(mode);
    if (!made) {
      focusCoreMode(input);
      return;
    }
  }
  const login = made?.login;
  if (mode !== "permanent") {
    const taken = await coreSet("mode", mode);
    await storeLogin(login, taken);
    return;
  }
  asking = true;
  card.own.value = { mode };
  redraw();
  window.MassimoParts.confirm(input, {
    text: t("connect.coreAlwaysQuestion"),
    yes: t("connect.coreAlwaysYes"),
    onYes: async () => {
      asking = false;
      const taken = await coreSet("mode", mode);
      // not awaited: the box closes now, not after the sign-in
      void storeLogin(login, taken);
    },
    onNo: () => {
      asking = false;
      card.own.value = {};
      redraw();
      focusCoreMode(input);
      void storeLogin(login, false);
    },
  });
}

// focusCoreMode puts the focus on the mode that stands after a choice that was
// not taken, unless the user has gone elsewhere (a click on another control).
function focusCoreMode(from: Element | null) {
  const at = document.activeElement;
  const r = document.getElementById("core-mode-" + coreModeOf(card.status.peek()));
  if (r && (!at || at === document.body || at === from)) r.focus();
}

/** makeOwnerAsked opens the owner's dialog at Create the owner; the line goes with the owner made, so the focus goes to the mode that stands. */
export async function makeOwnerAsked() {
  if (asking || busy()) return;
  const made = await makeOwner("");
  if (!made) return;
  focusCoreMode(null);
  // the mode that stands runs the server, or nothing does
  await storeLogin(made.login, coreModeOf(card.status.peek()) !== "off");
}

/** forgotPassword opens the dialog that sets a password of the phone's server again (MassimoParts.phonePassword, coredialogs.tsx; D206-C) and says whose it set. */
export async function forgotPassword() {
  const core = coreCalls();
  if (!core || asking || busy()) return;
  asking = true;
  let name: string | null = null;
  try {
    name = await window.MassimoParts.phonePassword($("phone-ask"), core);
  } finally {
    asking = false;
  }
  if (name) say(t("connect.phonePasswordDone", { name }));
  await readCore(false);
}

// forgetOwn drops what was learned of the phone's own server: its data, its identity and its CA among them, is gone.
function forgetOwn() {
  own.node = "";
  own.ca = "";
  askedAt = "";
  card.node.value = "";
}

/**
 * deleteData deletes the server's data after its dialog's Delete (MassimoParts.phoneDelete, D218-A), which the app answers
 * once it forgot its entries of the phone's own server: the list is read again, the settings of a server gone closed and the
 * message said.
 */
export async function deleteData() {
  const core = coreCalls();
  if (!core || asking || busy()) return;
  asking = true;
  let st: CoreStatus | null = null;
  // seq as Delete is pressed, the guard coreSet holds: an event that came after the call was made is newer than its answer
  let at = seq;
  let asked = false;
  const calls = { deleteData: () => ((at = seq), (asked = true), core.deleteData()) };
  try {
    st = await window.MassimoParts.phoneDelete($("phone-ask"), calls);
  } finally {
    asking = false;
  }
  // a deletion that failed may have taken the data out of use, and the app its entries, all the same: the list read anew
  if (!asked) return;
  if (st) forgetOwn();
  const had = conn.servers.map((s) => s.id);
  await loadServers();
  had.filter((id) => !serverById(id)).forEach(takeBack);
  if (conn.open && !serverById(conn.open)) settingsClosed();
  if (!st) return;
  showCore(at === seq ? st : card.status.peek());
  say(t("connect.phoneDeleted"));
  // the button the dialog gave the focus back to is gone with the data: to the card's mode, or the links where no card shows
  const mode = document.getElementById("core-mode-" + coreModeOf(st));
  if (mode && mode.getClientRects().length) mode.focus();
  else focusLinks();
}

/**
 * coreOpenOnPhone runs a call of the card that opens something of the phone's and answers nothing, the status changing by
 * events: "install", the add-on's download page, or "setup", Massimo Server's setup. A call that fails says so in a message,
 * in the app's words.
 */
export async function coreOpenOnPhone(name: "install" | "setup") {
  const core = coreCalls();
  if (!core) return;
  try {
    await core[name]();
  } catch (e: any) {
    say(t("connect.coreFailed", { error: e.message }), { kind: "error" });
  }
}

/**
 * openCore opens the phone's own server in the app: the saved server whose address is the one the core gave, else the entry of
 * that server at another address, brought to the loopback (ownEntry), else the server added at it first, as the Add card adds
 * an address typed, named "This phone", over TLS under the CA the app takes from the add-on, with no question (addServer's own); then opened
 * as a tap in the list opens it. Nothing here the list's own path does not do. It resolves whether the server is in the list
 * and was opened that way; where the list's entry of its node is another server's, it says so (otherBox). One opening runs at
 * a time, which every ask gets; its save is shared with an invitation's (phoneEntry).
 */
export function openCore(): Promise<boolean> {
  if (card.storing.peek()) return Promise.resolve(false);
  opening ||= openPhone().finally(() => {
    opening = null;
  });
  return opening;
}

// ownEntry is the entry of the phone's own server kept at another address than the core gives, as one added at its address on
// the network (v0.20.0-alpha.1 allowed that; AP MobileApp v2.4, D211-A): the one with the node that the loopback answered
// with. Its LAN address becomes the loopback where toLoopback allows it, else it stays as it is; it is probed for the opening.
// null where there is none, or another server's (otherBox).
async function ownEntry(mine: typeof own): Promise<Server | null> {
  const url = card.status.peek()?.url;
  const listed = () => (otherBox(mine) ? undefined : conn.servers.find((x) => x.node === mine.node));
  let s = listed();
  if (!s || !url) return null;
  if (!(await toLoopback(s, url))) {
    // the app may have learned the server's CA as it was asked, as for a certificate renewed under it, which the page's record
    // lacks: tried once more with the list as it is now
    await loadServers();
    s = listed();
    if (s) await toLoopback(s, url);
  }
  s = listed();
  if (!s) return null;
  await probeServer(s);
  return s;
}

// toLoopback saves the loopback, the core's url, as s's LAN address, so that it is reached on any network or none, under
// the CA key the app takes from the add-on. False where the rules of a changed LAN address refuse it (moveableLan: the
// same node, the pin held). That takes a while, so what is saved is the entry as the list has it then, and only while its
// node, LAN address and pin are as they were.
async function toLoopback(s: Server, url: string): Promise<boolean> {
  if (s.lan === url) return true;
  if (!(await moveableLan(s, url))) return false;
  const now = serverById(s.id);
  const unchanged = !!now && now.node === s.node && now.lan === s.lan && now.fp === s.fp;
  if (unchanged) keepServer(await conn.bridge!.save(Object.assign({}, now, { lan: url })));
  return true;
}

// openPhone is openCore's one opening.
async function openPhone(): Promise<boolean> {
  const s = await phoneEntry();
  if (!s) return false;
  await probed(s.id);
  await openServer(s.id);
  return true;
}

// phoneEntry is the list's entry of the phone's own server, added where it has none, one at a time; null where it cannot be had.
function phoneEntry(): Promise<Server | null> {
  entering ||= enterPhone().finally(() => {
    entering = null;
  });
  return entering;
}

async function enterPhone(): Promise<Server | null> {
  const url = card.status.peek()?.url;
  if (!url) return null;
  let s: Server | null | undefined = conn.servers.find((x) => x.lan === url || x.remote === url);
  if (!s) {
    const mine = await ownServer();
    try {
      s = mine && (await ownEntry(mine));
    } catch (e: any) {
      say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
      return null;
    }
    const other = !s && otherBox(mine);
    if (other) {
      sayOtherBox(other);
      return null;
    }
  }
  if (!s) {
    if (!(await addServer([url], { name: t("connect.coreName"), own: true }))) return null;
    s = conn.servers.find((x) => x.lan === url || x.remote === url);
  }
  return s || null;
}

// readCore reads the server on the phone's status and draws it, unless the
// card was drawn from a newer one meanwhile (a call's answer, an event): that
// one stands. A read that fails is said in the card where it is the first,
// and else leaves the card as it is, the next event or reading bringing it up
// to date.
async function readCore(first: boolean) {
  const core = coreCalls();
  if (!core) return;
  const at = seq;
  try {
    const st = await core.status();
    if (at === seq) showCore(st);
  } catch (e: any) {
    if (first && at === seq) showCore(null, e.message);
  }
}

/**
 * initCore shows the card of the server on the phone where the app has `core` (it can run the add-on app that runs the server,
 * or has it), with its state as the app gives it, and keeps it to date: the event core, and a reading each time the page is
 * shown again, since the app stops the core while it is out of sight in the mode "while the app is open", and an event sent to
 * a page that is not shown may not reach it.
 */
export async function initCore() {
  if (!coreCalls()) return;
  placeCard();
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "visible" && !card.sending.peek()) readCore(false);
  });
  showCore(null);
  await readCore(true);
}
