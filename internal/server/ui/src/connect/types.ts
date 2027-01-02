// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/types.ts
 *
 * The types of the apps' connect page (AP AppPages v2.1, Block 23): a server
 * as the app keeps it, a probe result of the bridge and what the page keeps
 * of a probe, the link an intent carried, the bridge's calls (docs/app.md,
 * "The calls of the connect page"; the names are Origins.kt's connectCalls),
 * and the model of the page, conn (state.ts). The types are the shapes the
 * script connect.js used all along (which these modules replaced), written down; a field the app leaves out of an
 * older version is optional.
 */

import type { CodeGiven } from "../shared/host";
import type { Kind } from "../shared/question";
import type { Passed, Step } from "../shared/second";
import type { ToastHandle } from "../shared/toast";
import type { ConnectionHandle } from "./connection";
import type { PanelOptions } from "./settingspanel";
import type { ListMenuActions, ListMenuHandle } from "./listmenu";
import type { ServerHeadActions, ServerHeadHandle } from "./serverhead";

/** A key of the phone that is left valid at a server (`unrevoked`). */
export interface LeftKey {
  user: string;
  id: number;
  /** The server refused the key's own revoke, or took its code while the key lived on (D139-A, D145-A). */
  refused?: boolean;
  /** Its revoke code waits to be posted at the next contact (contract version 6). */
  pending?: boolean;
}

/** A session of the phone that is left valid at a server (`unended`). */
export interface LeftSession {
  user: string;
  id: number;
  created_at: string;
  /** Its revoke code waits to be posted at the next contact (contract version 6). */
  pending?: boolean;
}

/** A server as the app keeps it (docs/app.md, "The calls of the connect page": the server's fields). */
export interface Server {
  /** The adapter's, given at the first save: a server the bridge answers has it, what `save` is given (a Partial) has none yet. */
  id: string;
  name: string;
  node: string;
  /** The address on the LAN, a URL ending in /, or "". */
  lan: string;
  /** The address from elsewhere, a URL ending in /, or "". */
  remote: string;
  /** The pinned fingerprint, "" for none. */
  fp: string;
  ca_fingerprint?: string;
  ca_learned?: boolean;
  /** The user whose key the phone keeps for the login by fingerprint, "" for none. */
  login?: string;
  login_key?: number;
  login_bound?: boolean;
  ask?: string;
  push?: boolean;
  start?: boolean;
  /** The user of the session the app holds, null for none or none checked yet. */
  session?: string | null;
  trusted_at?: string;
  unrevoked?: LeftKey[];
  unended?: LeftSession[];
  /** How a tap would open the server, the rule of Opening.of; absent from an app before it. */
  opening?: string;
  /** What the session held may do, as its last check found; absent for none. */
  capabilities?: string[];
  /** A link's CA key to pin with the save of a new server, which linkKey found a match for (contract version 12; save only). */
  link_ca?: string;
  /** The offset in seconds while the server's last check found the phone's time off. */
  clock_off?: number;
}

/** A probe result of the bridge (docs/app.md, "A probe result"). */
export interface ProbeResult {
  /** The URL probed, as given. */
  url?: string;
  moved_to?: string;
  moved_for_good?: boolean;
  ok?: boolean;
  node?: string;
  version?: string;
  key_proof?: boolean;
  password_reveal?: boolean;
  app_min?: number;
  features?: Record<string, number>;
  /** `/healthz`'s maintenance: the server is in maintenance mode. */
  maintenance?: boolean;
  fingerprint?: string;
  self_signed?: boolean;
  subject?: string;
  issuer?: string;
  names?: string[];
  not_before?: string;
  not_after?: string;
  ca?: string;
  ca_names?: string[];
  ca_addresses?: string[];
  ca_excluded?: string[];
  trusted?: boolean;
  error?: string;
}

/** What a probe result tells of the certificate at its address (certOf). */
export interface ProbeCert {
  fingerprint: string;
  self_signed: boolean;
  subject: string;
  issuer: string;
  names: string[];
  not_before: string;
  not_after: string;
  ca: string;
  ca_names: string[];
  ca_excluded: string[];
}

/** The states of a probe: probing while it runs, lan and remote where the server answered, cert, other and offline. */
export type ProbeStateName = "probing" | "lan" | "remote" | "cert" | "other" | "offline";

/** What the page keeps of a server's probe, conn.probes by server id (probeState, probeServer). */
export interface Probe {
  state?: ProbeStateName;
  /** The state of the last probe, kept while one runs (shownDown). */
  was?: ProbeStateName;
  /** All of the last probe, kept while one runs (seenProbe). */
  last?: Probe;
  /** What a tap opens. */
  url?: string;
  /** Where the calls go that take what the app holds there: the same address. */
  send?: string;
  cert?: ProbeCert | null;
  bind?: boolean;
  version?: string;
  reveal?: boolean;
  appMin?: number;
  features?: Record<string, number>;
  /** The server that answered is in maintenance mode, so that no sign-in is offered. */
  maintenance?: boolean;
  /** For the state cert: the certificate's fingerprint, and the CA's. */
  fingerprint?: string;
  ca?: string;
  /** For the state cert: the address a redirect started at, "" for none. */
  from?: string;
  /** For the state other: the node that answers there. */
  node?: string;
  error?: string;
}

/**
 * A link that adds a server (readLink, followLink, takeLink): its data, or an error ("newer", "bad", "empty") with none of
 * it, which addLink answers before it reads the addresses; null for none. An invitation (contract version 14) has the
 * guest's login name, user, and invite: the one-time code; "" where the code comes another way; absent for a guest who
 * signs in already. A link that is none has neither.
 */
export interface LinkData {
  error?: string;
  node?: string;
  ca?: string;
  name?: string;
  addresses: string[];
  invite?: string;
  user?: string;
}

/** What readLink, followLink and takeLink answer: the link, or null for none. */
export type Link = LinkData | null;

/** The app's settings. */
export interface AppSettings {
  appearance: string;
}

/**
 * The answer of a call whose shape the section that uses it has not typed (AP AppPages v2.1, Block 23): the fields are what
 * docs/app.md names.
 */
export type Answer = Record<string, any>;

/** The answer of proofStart: the server's second message of the OPAQUE login, its key stretching and its login's id. */
export interface ProofStart {
  ke2: string;
  ksf?: string;
  login: string;
  /** The server still takes the password sign-in of the old kind. */
  v1?: boolean;
}

/** The answer of signOut: whether the server ended the session, else whether its revoke code does (`pending`). */
export interface SignOutAnswer {
  ended?: boolean;
  pending?: boolean;
}

/** The answer of forget: whether the server revoked the key, else why not. */
export interface ForgetAnswer {
  revoked?: boolean;
  refused?: boolean;
  pending?: boolean;
  left?: boolean;
}

/** The answer of forgetAll: the ids of the servers by what came of each one's key. */
export interface ForgetAllAnswer {
  revoked?: string[];
  left?: string[];
  local?: string[];
  refused?: string[];
}

/** The answer of remove: what came of the keys and sessions left at the server. */
export interface RemoveAnswer {
  revoked?: boolean;
  keys?: number[];
  refused?: number[];
  sessions?: number[];
  pending?: boolean;
  local?: boolean;
  refusedUnknown?: boolean;
}

/** The answer of appLink: the link that adds the server to another phone and its code as a PNG's data URL. */
export interface AppLinkAnswer {
  link?: string;
  qr?: string;
  unsupported?: boolean;
}

/** The status of the server on the phone (docs/app.md, "The server on the phone's status"). */
export interface CoreStatus {
  /** "off", "foreground" or "permanent". */
  mode?: string;
  /** Other devices may connect. */
  lan?: boolean;
  /** Starts when the phone starts, in the mode "permanent". */
  boot?: boolean;
  running?: boolean;
  starting?: boolean;
  /** The URL the page opens it at, at the loopback address. */
  url?: string;
  /** host:port. */
  address?: string;
  version?: string;
  /** Where it stopped by itself. */
  error?: string;
  notifications?: boolean;
  battery?: boolean;
  /** The add-on app: "ok", "absent", "untrusted", "update_addon", "update_app" or "unreachable". */
  addon?: string;
  /** "permanent" is chosen and the add-on does not run in the background yet. */
  needs_setup?: boolean;
  owner?: boolean;
  /** The server on the phone is in maintenance mode; absent from an add-on that has no switch for it. */
  maintenance?: boolean;
  /** There is data of the server to delete (deleteData); absent from an add-on without that call. */
  deletable?: boolean;
}

/** The server on the phone's calls, `massimo.core`, absent where the app has none (docs/app.md, "The bridge, window.massimo"). */
export interface CoreCalls {
  status(): Promise<CoreStatus>;
  setMode(mode: string): Promise<CoreStatus>;
  setLan(on: boolean): Promise<CoreStatus>;
  setBoot(on: boolean): Promise<CoreStatus>;
  setMaintenance(on: boolean): Promise<{ on: boolean; since?: string }>;
  /** Deletes the phone server's data, the server off; the app forgets its entry of it. */
  deleteData(): Promise<CoreStatus>;
  install(): Promise<null>;
  setup(): Promise<null>;
  users(): Promise<string[]>;
  createOwner(name: string, password: string): Promise<{ refused?: string }>;
  setPassword(name: string, password: string, secondFactorOff: boolean): Promise<{ refused?: string; code?: string; code_expires_at?: string }>;
}

/** What the owner's dialog answers once the owner is made: login is there where the switch asks to store it by fingerprint, held until the server runs. */
export interface OwnerMade {
  login?: { user: string; password: string };
}

/** The app's bridge, window.massimo (docs/app.md). The calls a contract version may lack are optional here, and the page tests for them (can) before it uses them: about,
 * exit and keep (version 7), proofStart and proofFinish (7 on 0.18, 9 on 0.19), takeNode (9), backOpen, proofSecond, secondFactor
 * and oneTimeCode (10), readLink, followLink, takeLink, appLink, and AP ServerTrust's linkKey, remoteOffer and remoteAnswer
 * (12), the names of Origins.kt's connectCalls added after its first. A call the app has always had, settings, session and signOutAll among them, is required, though the page
 * tests for some of them. A call that answers with nothing where the app has none to give (`servers`, `probe`, `settings`,
 * `about`) is typed as possibly null, which the page's fallbacks handle. */
export interface Bridge {
  /** The contract version the app speaks. */
  version?: number;
  /** The app's push, absent where it has none (docs/app.md); the page reads whether it is there. */
  push?: unknown;
  /** The server on the phone, absent where the app cannot have it (within contract version 13). */
  core?: CoreCalls;
  servers(): Promise<Server[] | null>;
  save(server: Partial<Server>): Promise<Server>;
  remove(id: string, url: string): Promise<RemoveAnswer>;
  discover(ms: number): Promise<null>;
  probe(urls: string[], fp: string, id?: string): Promise<ProbeResult[] | null>;
  trust(id: string, fp: string, added?: boolean): Promise<null>;
  open(id: string, url: string, opts?: { signIn?: boolean; ca?: string }): Promise<boolean>;
  forget(id: string, url: string): Promise<ForgetAnswer>;
  forgetAll(): Promise<ForgetAllAnswer>;
  session(id: string, url: string): Promise<string | null>;
  signOut(id: string, url: string): Promise<SignOutAnswer>;
  signOutAll(): Promise<null>;
  settings(): Promise<AppSettings | null>;
  saveSettings(s: AppSettings): Promise<AppSettings>;
  about?(): Promise<{ version?: string; can?: boolean } | null>;
  exit?(): Promise<null>;
  /** Answered once the app is in front, false where it is not in time (contract version 14). */
  front?(): Promise<boolean>;
  keep?(id: string, url: string, proof?: string): Promise<boolean>;
  proofStart?(id: string, url: string, user: string, ke1: string): Promise<ProofStart>;
  proofFinish?(id: string, url: string, login: string, ke3: string): Promise<string | Step>;
  proofSecond?(id: string, url: string, pending: unknown, code: string): Promise<string | Step | Passed>;
  secondFactor?(id: string, url: string): Promise<boolean>;
  oneTimeCode?(id: string, url: string, code: string, factorCode?: string): Promise<CodeGiven>;
  backOpen?(open: boolean): Promise<null>;
  takeNode?(id: string, node: string): Promise<Server>;
  readLink?(text: string): Promise<Link>;
  followLink?(url: string): Promise<Link>;
  takeLink?(): Promise<Link>;
  appLink?(id: string, url: string): Promise<AppLinkAnswer | null>;
  /** Compares a link's CA key with the one the signed answer at url proves; null for an address the app does not ask (AP ServerTrust). */
  linkKey?(url: string, node: string, ca: string): Promise<{ match: boolean } | null>;
  signInStart?(url: string, user: string, ke1: string, node: string, ca: string): Promise<{ handle: string; ke2: string; ksf: string }>;
  signInFinish?(handle: string, ke3: string, name: string, addresses: string[]): Promise<SignInDone>;
  signInDrop?(handle: string): Promise<null>;
  signInSecond?(id: string, url: string, pending: string, code: string): Promise<SignInDone>;
  /** The public address a server's link lists, to offer it (AP ServerTrust v1.4, Block 13, D57-B). */
  remoteOffer?(id: string, url: string): Promise<RemoteOffer | null>;
  /** Saves the address offered as the server's remote with yes, or notes it declined. */
  remoteAnswer?(id: string, address: string, yes: boolean, url: string): Promise<Server | null>;
}

/** What signInFinish answers, and signInSecond without the server: the user signed in ("" where the name was not read), the step asked, or a sign-in that failed. */
export interface SignInDone {
  server: Server;
  user?: string;
  step?: Step;
  failed?: boolean;
}

/** The codes of the four calls' refusals (docs/app.md, "The password confirms the server"). */
export type SignInCode = "no_box_ca" | "ca_other" | "cert_dates" | "no_users" | "busy" | "unreached" | "expired" | "check_failed" | "other_server" | "listed" | "save_failed";

/** A public address the app offers for a server (remoteOffer): the address, its host, and the host in its own letters where it has others. */
export interface RemoteOffer {
  address?: string;
  host?: string;
  unicode?: string;
}

/** What one of the three sheets is: the id of its dialog (queue.ts). */
export type SheetId = "fp-dialog" | "move-dialog" | "link-dialog" | "signin-dialog";

/** A failure the settings wrote on a line, for failureGone to take back (failures.ts): the server, the action and what takes the text back. */
export interface LineFailure {
  id: string;
  action: string;
  takeBack: () => void;
}

/** What the fingerprint sheet is asked (askTrust): the address, the old and the new fingerprint, whether the new one is a CA key's, and a redirect's. */
export interface TrustSheet {
  /** The address of the server the sheet is for. */
  url?: string;
  /** The fingerprint trusted until now, "" or none for a first one. */
  old?: string;
  /** The server's now, or its CA key's with ca. */
  fresh?: string;
  /** Fresh is the fingerprint of the key of the box's CA that signed the certificate. */
  ca?: boolean;
  /** The address a redirect led here from. */
  from?: string;
  /** A redirect's target whose certificate the phone trusts, where the question is the address. */
  trusted?: boolean;
}

/** A server discovery found, as the app's found event says it (docs/app.md, "The events"): its address in pieces, its node and its name. */
export interface FoundService {
  host?: string;
  tls?: boolean;
  port?: number | string;
  node?: string;
  name?: string;
}

/** What the page holds of a server that discovery found and is not in the list. */
export interface FoundServer {
  name: string;
  url: string;
  node: string;
}

/** What the page holds of the row of page links it mounted (MassimoParts.pageLinks). */
export interface LinksHandle {
  show: (current: string, settings: boolean) => void;
}

/** The model of the page, conn (state.ts): each field with what it holds. */
export interface Conn {
  /** window.massimo. */
  bridge: Bridge | null;
  /** As the app keeps them. */
  servers: Server[];
  /** By server id; the state probing, lan, remote, cert, other or offline. */
  probes: Record<string, Probe>;
  /** By server id: the latest probe, whose answer alone counts. */
  probeSeq: Record<string, number>;
  /** By node: the URL discovery found it at. */
  seen: Record<string, string>;
  /** The move sheet shows (askMove). */
  moveAsking: boolean;
  /** "<id> <url>": a move answered Not now, not asked again until the page loads again. */
  moveNo: Set<string>;
  /** The ids of the servers whose link was read for a public address this page load (askRemote). */
  remoteTried: Set<string>;
  /** The question of a public address shows or waits (askRemote). */
  remoteAsking: boolean;
  /** By node: the name discovery heard for it, "" for none. */
  heard: Record<string, string>;
  /** The servers discovery found that are not in the list. */
  found: FoundServer[];
  searching: boolean;
  searchError: string;
  /** The page chosen, "servers", "add" or "app"; null for the first page (firstPage), which a server saved or removed moves. */
  page: string | null;
  /** The row of page links (MassimoParts.pageLinks), once drawn. */
  links: LinksHandle | null;
  /** The app's settings, as settings() said. */
  app: AppSettings;
  /** The id of the server whose settings are open. */
  open: string | null;
  /** A server being opened, its prompt perhaps shown (openServer). */
  opening: boolean;
  /** Their form. */
  panel: HTMLElement | null;
  /** Its tabs and Connection's form, which MassimoParts.settingsPanel draws (settingspanel.tsx, connection.tsx). */
  form: ConnectionHandle | null;
  /** The panels open, "settings" for a server's (closeTop). */
  panels: string[];
  /** The phone has a strong biometric enrolled, as about() said (Store login). */
  can: boolean;
  /** The app's version, as about() said (the ☰'s first row), "" for none. */
  version: string;
  /** The list's ☰ (MassimoParts.menu), once drawn. */
  menu: ListMenuHandle | null;
  /** The messages that say a server does not answer, by its id (say), which its probe takes back. */
  toast: Record<string, ToastHandle>;
  /** A link an intent carried is being asked about (takeLinks). */
  linking: boolean;
  /** One may wait with the app since it was last asked (takeLinks). */
  linkWaits: boolean;
  /** The list of servers is read: a link may be checked against it. */
  listed: boolean;
  /** By server id: the running sign-out (signOut). */
  signingOut: Map<string, Promise<void>>;
  /** Sign out of all runs, and waits for those running (signedOutAll). */
  signingOutAll: boolean;
  /** By a settings line: the failure failed wrote there (failures.ts). */
  lineFailures: Map<HTMLElement, LineFailure>;
}

declare global {
  interface Window {
    /** The app's bridge, undefined in a browser. */
    massimo?: Bridge;
  }
}

/** What MassimoParts.confirm asks. */
export interface Confirmation {
  /** The question. */
  text: string;
  /** The label of the button that goes on. */
  yes: string;
  /** The label of the other button, Cancel where not given: "Stay" for the unsaved settings' question. */
  no?: string;
  /** Gives the other button the focus as the box opens, in the place of the one that goes on. */
  focusNo?: boolean;
  /** "normal" where not given, "warning" or "error" (Kind of shared/question.tsx). */
  kind?: Kind;
  /** What the button that goes on does: it turns until the promise returned has settled, and the box then goes. */
  onYes: () => unknown;
  /** Told once the box has gone without it: Cancel, Escape, a click outside, another box. */
  onNo?: () => void;
}

/** What MassimoParts.takeOn draws. */
export interface TakeOnArgs {
  /** Numbers the form's ids: one page holds the take-on of more than one server. */
  n: number;
  /** The id of the server answering, which the user types to take it on. */
  node: string;
  /**
   * Takes the server on, called with the id typed once it is the id; where it fails the form says why under the
   * field, with the error's message. taken tells the form that the app has taken it, which empties the field and
   * the line, before the page reads the list again.
   */
  onTake: (node: string, taken: () => void) => Promise<void>;
}

/** A fingerprint a fact shows: it copies itself, its class (cls) on its own element, its copy named name. */
export interface FingerprintFact {
  cls: string;
  name: string;
}

/** What MassimoParts.facts draws, a fact each: the name, the value (a text, the fingerprint itself with fingerprint), whether it is monospaced, a class its value takes. */
export interface InfoFact {
  name: string;
  value: string;
  mono?: boolean;
  cls?: string;
  fingerprint?: FingerprintFact;
  /** A value that copies itself on a tap, its copy named after the value, so that the name holds the text shown. */
  copy?: { cls: string };
}

/**
 * The parts the connect page's modules call on window.MassimoParts, which index.ts types for the web page: the
 * connect page's bundle registers its own beside the shared ones (connect.tsx, register). A part the page's moved code
 * calls is typed here by name as the moved code needs it.
 */
declare module "../index" {
  interface MassimoParts {
    serverHead: (host: HTMLElement, actions: ServerHeadActions) => ServerHeadHandle;
    settingsPanel: (host: HTMLElement, o: PanelOptions) => ConnectionHandle;
    confirm: (from: HTMLElement, q: Confirmation) => void;
    takeOn: (host: HTMLElement, p: TakeOnArgs | null) => void;
    facts: (host: HTMLElement, rows: InfoFact[]) => void;
    /** Whether the password dialog offers its eye, which the page sets at each opening. */
    reveal: (on: boolean) => void;
    /** The list's row of page links, in box, a link chosen told to onPick with its view (connect.tsx). */
    pageLinks: (box: HTMLElement, onPick: (view: string) => void) => LinksHandle;
    /** The number of floating boxes open (shared/popup.ts openPopups), which Back reads. */
    open: () => number;
    /** Calls fn as a floating box opens or closes (shared/popup.ts watchPopups); the call that stops it. */
    watch: (fn: () => void) => () => void;
    /** The list's ☰ (listmenu.tsx), its entries calling the actions given. */
    menu: (host: HTMLElement, act: ListMenuActions) => ListMenuHandle;
    /** The dialog that makes the phone's server's first owner, drawn into host: null where none was made (coredialogs.tsx, D205-C). keep draws its switch that stores the login by fingerprint. */
    phoneOwner: (host: HTMLElement, calls: CoreCalls, keep: boolean) => Promise<OwnerMade | null>;
    /** The dialog that sets a password of the phone's server again, drawn into host: whose it set, null for none (D206-C). */
    phonePassword: (host: HTMLElement, calls: CoreCalls) => Promise<string | null>;
    /** The dialog that deletes the phone server's data, drawn into host: the status after, null where nothing was deleted (D218-A). */
    phoneDelete: (host: HTMLElement, calls: Pick<CoreCalls, "deleteData">) => Promise<CoreStatus | null>;
  }
}
