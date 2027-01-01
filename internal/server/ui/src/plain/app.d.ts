// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/plain/app.d.ts
 *
 * The globals of the plain script ui/app.js that the parts call: the
 * page's state, the API and a refusal's text, the reread of who is in, the reload, the loads and
 * the poll, the Cube seen last, the ages of values and the times, a Cube's
 * link and clock, a device's path, detail and name, a temperature, the
 * app's bridge, the explanations shown.
 */

import type { Cube, Device, DeviceDetail, FoundCube, Me, Room } from "../api";
import type { ReadingSpeed } from "../shared/time";

declare global {
  /** A room as the page keeps it: its virtual wall thermostat taken out of its devices (app.js splitVirtual), its Cube's serial added (fetchRooms). */
  type PageRoom = Room & {
    vwt: Device | null;
    /** "" on the rooms of an apartment's view, which name no Cube by its serial. */
    cubeSerial: string;
    /** The keyed part of the room's Cube, set on the rooms of an apartment's view alone (GET /api/v1/apartments/{id}/rooms). */
    cube?: string;
    /** The uid of the apartment the room was read through, set with cube (app.js stampCube): its requests go through that apartment, not the one chosen now. */
    apt?: string;
  };
  /** What the page read of a Cube: its rooms, as the last load gave them and the state events since changed them, its devices in no room, whether it was read, and whether what is held may be behind. */
  interface CubeData {
    rooms: PageRoom[];
    unlisted: Device[];
    loaded: boolean;
    stale: boolean;
    /** Whether what is held is from before the Cube was last followed, under "one": shown by no card until read. */
    old: boolean;
    /** Why the last read failed, "" once one works. */
    failed: string;
  }
  /** Makes a Cube's or an apartment's record; shared/data.ts gives the one whose fields are signals. */
  let makeCubeData: () => CubeData;
  // In these names a Cube's serial may be a view's key: an apartment's is "apt:<uid>" (viewOf).
  /** The view's rooms, none before it is read. */
  function roomsOfCube(view: string | null): PageRoom[];
  /** The Cube's devices without a room or unlisted. */
  function unlistedOfCube(view: string | null): Device[];
  /** Whether the view's rooms have been read. */
  function cubeLoaded(view: string): boolean;
  /** The serials of the Cubes the page reads and follows. */
  function pageCubes(): string[];
  /** The views whose cards the page shows: the apartment chosen alone, else every Cube's. */
  function shownViews(): string[];
  /** Whether the Cube's data is current: read, with nothing lost since, and followed by the open stream; never an apartment's. */
  function cubeFresh(view: string): boolean;
  /** Reads who is in again, where a route refused what the page thought it may read (app.js). */
  function rereadScope(): Promise<unknown>;
  /** Reads the Cube whose card was opened under "one" and moves the stream to it, choosing it (app.js). */
  function followCube(serial: string): void;
  /** Takes a changed page.cubes_loaded while the page is open (app.js). */
  function takeCubesLoaded(value: "all" | "one"): void;
  /** The Cube's room of the id, undefined where it has none; not for an apartment's, whose Cubes repeat numbers. */
  function roomOfCube(serial: string, id: number): PageRoom | undefined;
  /** Keeps a read of a view. */
  function setCubeData(view: string, rooms: PageRoom[], unlisted: Device[]): void;
  /** What the page loaded, as far as a part reads it (app.js state); the fields shared/data.ts adopts are signals underneath, written whole. */
  const state: {
    /** The Cubes the server serves, as the last load of GET /api/v1/cubes gave them. */
    cubes: Cube[];
    /** The Cubes and proxies found on the network and not served. */
    found: FoundCube[];
    /** The Cube seen last. */
    serial: string | null;
    /** The apartment chosen in the header instead of a Cube, null while a Cube is: its uid, and its name as the picker's list gave it ("" until it has). state.serial stays the last Cube. */
    apt: { uid: string; name: string } | null;
    /** What the page read of each view, by its key: a Cube's serial, or "apt:<uid>" for an apartment's. A part reads it by roomsOfCube and its neighbours. */
    data: Record<string, CubeData | undefined>;
    /** A device's detail by its path (devicePath), fetched on demand (deviceDetail); forgotten after a write that changes one (forgetDetails). */
    details: Record<string, DeviceDetail | undefined>;
    /** What each room's tile keeps, by the room's key: its Cube and its number, in an apartment's view its uid (rooms.js roomKey). */
    ui: Record<string, RoomUI>;
    /** The page's token is a session the maintenance key opened. */
    maint: boolean;
    /** The last poll got no answer from the server. */
    serverDown: boolean;
    cannotSign: string;
    /** Where the box is at home, "" for none or not read (header.js loadHomeAddress). */
    homeAddress: string;
    /** The server runs another version than the page was loaded with. */
    newVersion: boolean;
    /** When the server last answered a request of the page (Date.now()), 0 before. */
    repliedAt: number;
    /** The Cubes' event stream is open: the server reports the Cube seen last's changes as they come (also while an apartment is shown). */
    eventsOpen: boolean;
    /** The one Cube the open stream follows, null for every Cube. */
    eventsCube: string | null;
    /** The apartment's event stream is open, beside the Cubes': the server reports the changes of the apartment's rooms. */
    aptEventsOpen: boolean;
    /** The server's page.cubes_loaded in effect, "one": one card open at a time, its Cube alone read and followed. */
    cubesLoaded: "all" | "one";
    /** Who the page is signed in as (GET /api/v1/me), null before it is read and after a sign-out. */
    me: Me | null;
    /** The person's settings in effect, as far as a part reads them: this device's where it keeps one, else the user's. */
    settings: { poll: number; expert: boolean; clock: string; lang: string; theme: string; scheme: string; blink: string; iconWindow: string; iconRadio: string; iconFactor: string; toastStay: boolean; readingSpeed: ReadingSpeed; toastShown: number; order: string[] };
    /** Each Cube's daylight-saving rules by its serial, false where it has none, none while they are not known, from the Cube's detail (app.js loadTimeZone). */
    tz: Record<string, unknown>;
    /** The settings kept for this device alone, by key, as last stored (app.js storeDeviceOverrides). */
    device: Record<string, unknown>;
  };
  /** The text key of each setting's name, for its "only on this device" switch. */
  const SETTING_LABELS: Record<string, string>;
  /** A setting's value where v is one, else undefined (a poll's text taken as its number). */
  function validSetting(key: string, v: unknown): any;
  /** Changes a setting: on this device alone where it is kept so, else the user's, which goes to the server too. */
  function setSetting(key: string, v: unknown): void;
  /** Whether a setting is kept for this device alone. */
  function deviceOnly(key: string): boolean;
  /** Keeps a setting for this device alone with the value in effect, or stops: the user's value applies again. */
  function setDeviceOnly(key: string, on: boolean): void;
  /** Applies the settings in effect to the page: expert mode, the appearance, the header, the poll's pace where it runs. */
  function applySettings(repoll?: boolean): void;
  /** Starts the page's poll again at the poll setting's pace. */
  function startPolling(): void;
  /** Starts the page's poll again at the poll setting's pace where it runs; a poll that does not run stays stopped. */
  function restartPolling(): void;
  /** Loads the language of a setting (auto: the browser's) and makes it the page's. */
  function changeLanguage(setting: string): Promise<void>;
  /** Draws every text of the page again after a change of language. */
  function applyLanguage(): void;
  /** An instant as the browser's time of day, "20:51:03", its date before it when it is not today's. */
  function fmtTimeOfDay(d: Date): string;
  /** An API time as a Date, null for none (a zero time). */
  function timeOf(iso: string | undefined): Date | null;
  /** The element of the page with the id. */
  function $(id: string): HTMLElement | null;
  /** A value kept in this browser (localStorage), null where there is none or the storage is blocked. */
  function readStored(key: string): string | null;
  /** Keeps a value in this browser, null to forget it; where the storage is blocked it lives for this page only. */
  function store(key: string, value: string | null): void;
  /** The Massimo app's bridge on the page it opened (docs/app.md), null in a browser; connect, from version 2, shows the app's servers. */
  function appBridge(): { connect?: () => Promise<null>; codeTaken?: (code: string) => Promise<null>; codeWasTaken?: (code: string) => Promise<boolean> } | null;
  /** A request to the API, without the page's token where auth is false (/healthz, always open); the answer's JSON, or an error whose message says the refusal in the page's language (refusalText), its status, data, code and params on it. */
  function apiRequest<T = unknown>(method: string, path: string, body?: unknown, opts?: { auth?: boolean; token?: string }): Promise<T>;
  /** Takes the maintenance key's session and loads the page with it; false where the browser cannot keep it. */
  function enterMaintenance(token: string): boolean;
  /** Drops the maintenance session and loads the page anew. */
  function leaveMaintenance(): void;
  /** Keeps the maintenance card back while the page switches the mode on and shows the key. */
  function holdMaintenance(): void;
  /** Shows the maintenance card where it waited behind holdMaintenance. */
  function releaseMaintenance(): void;
  /** Opens the streams anew: the Cubes', and the apartment's where one is chosen. */
  function connectEvents(): Promise<void>;
  /** Opens the event stream where none that the page follows is open or on its way. */
  function followStream(): void;
  /** Closes the page's event stream; connectEvents opens it again. */
  function closeEvents(): void;
  /** A request to the API with the page's token, headers added to its own; the answer's JSON, or an error as apiRequest throws it. */
  function api<T = unknown>(method: string, path: string, body?: unknown, headers?: Record<string, string>): Promise<T>;
  /** Loads the Cubes, the rooms and the log's alerts again. */
  function refresh(): Promise<boolean>;
  /** Loads the Cubes' list into state.cubes and state.found and draws what shows them. */
  function loadCubes(): Promise<boolean>;
  /** Loads a view's rooms and, a Cube's, its devices in no room, the chosen one's without a key, and draws those of the one chosen; one load of a view at a time, one more waiting behind it for every call meanwhile. */
  function loadRooms(view?: string | null): Promise<boolean>;
  /** Keeps an event of a Cube that comes while its rooms are being read, to be applied again once the answer is kept. */
  function duringRead(serial: string | null, apply: () => void): void;
  /** Loads every Cube's rooms again, that of the Cube seen last as the promise, the others in turn after it. */
  function loadAllRooms(): Promise<boolean>;
  /** Asks the server for the current state now, the rooms too with rooms. */
  function poll(rooms?: boolean): Promise<void>;
  /** What the page shows the rooms of: "apt:<uid>" where an apartment is chosen, else the Cube's serial. */
  function viewOf(): string;
  /** Chooses the apartment the page shows, by its uid (name as the picker's list gave it), and loads its rooms. */
  function selectApartment(uid: string, name: string): void;
  /** Gives the apartment chosen the name the apartments' list has now, kept for a reload (app.js setApartmentName). */
  function setApartmentName(name: string): void;
  /** Notes the Cube a person looks at, the Cube seen last: what Cube settings shows, and under "one" the Cube read and followed. */
  function seeCube(serial: string): void;
  function chooseCube(serial: string): void;
  /** The Cube whose card is worked in is the one seen last, under "all", nothing read for it. */
  function markSeen(serial: string): void;
  /** Leaves the apartment shown for the Cubes' cards; the Cube seen last stays, and without an apartment nothing happens. */
  function showCubes(): void;
  /** Whether an entry of GET /api/v1/cubes is a Cube the server serves. */
  function isConfigured(c: Cube | FoundCube): boolean;
  /** A number with its unit, short, in the page's language ("8 sec"). */
  function fmtUnit(n: number, unit: string): string;
  /** An instant as date and time. */
  function fmtInstant(date: Date, timeZone?: string): string;
  /** An API time as a Date, null for none (a zero time). */
  function timeOf(iso?: string): Date | null;
  /** How old a value received at ms is, in the page's language ("3 min"); since marks one already there when the server first heard from the Cube. */
  function fmtAge(ms: number, since: boolean): string;
  /** When the server first heard from the Cube, in milliseconds; NaN before. */
  function observedSince(serial: string): number;
  /** How long after observedSince a value counts as already there. */
  const SINCE_MS: number;
  /** How the server stands with a Cube: connected, held, stale, busy, rebooting or offline. */
  function linkState(c: Cube): string;
  /** Why a Cube is not connected, in a sentence, where the server knows more; "" otherwise. */
  function linkText(c: Cube): string;
  /** A Cube's clock as the page shows it, and its tooltip. */
  function clockText(c: Cube): { text: string; title: string };
  /** A device's name, else its serial, else its radio address. */
  function deviceName(d: Device): string;
  /** Whether a device is a radiator or a wall thermostat. */
  function isThermostat(d: Device): boolean;
  /** The API path of a room of the Cube cube. */
  function roomPath(cube: string, id: number): string;
  /** The API path of a device of the Cube cube. */
  function devicePath(cube: string, d: Device): string;
  /** A device's detail (GET …/devices/{rf}), from state.details where it is there, else from the read of it under way or a new one. */
  function deviceDetail(cube: string, d: Device): Promise<DeviceDetail>;
  /** Follows a write that changes a device's detail: forgets every detail kept, or that at path (devicePath) alone, and in either case leaves no read under way to be taken or kept. */
  function forgetDetails(path?: string): void;
  /** A temperature with one decimal and its unit, " °C" unless given; "–" when unknown. */
  function fmtTemp(v: number | undefined | null, unit?: string): string;
  /** The keys of the settings' explanations shown (helpParts), the plain help buttons' and the parts'. */
  const helpOpen: Set<string>;
  /** A Date as a datetime-local input's value, the browser's time. */
  function localDateTimeValue(d: Date): string;
  /** A request to the API as the answer itself, for a file or a body of another type; an error with the server's message where it fails. */
  function apiRaw(method: string, path: string, body?: unknown, contentType?: string): Promise<Response>;
  /**
   * The page's text of a refusal of the server that is no thrown error, one kept with a result (AP ErrorCodes): its code's text in the
   * page's language where English has one, a room and a device by their names where serial is the Cube seen last's; else its English
   * error; else fallback. A thrown error of api() says it in its message already.
   */
  function refusalText(obj: { error?: string; code?: string; params?: Record<string, unknown> } | null | undefined, serial?: string, fallback?: string): string;
  /** The default end of a temporary setting, tomorrow at six, as a datetime-local value. */
  function tomorrowMorning(): string;
  /** The page's message line, a result line (showResult of components.js): a text, ok or a failure, or a state (a read that failed), which a read that works takes back. It returns what takes this text back, and only while the line still says it (showResult). */
  function showMessage(text: string, ok: boolean, state?: boolean): () => void;
  /** A Cube's rooms, their virtual wall thermostats apart, and its devices without a room or unlisted. */
  function fetchRooms(serial: string): Promise<{ rooms: PageRoom[]; unlisted: Device[] }>;
  /** The apartment's rooms as its view reads them, each with the apartment it was read through. */
  function fetchApartmentRooms(uid: string): Promise<{ rooms: PageRoom[]; unlisted: Device[] }>;
  /** Whether the view (a Cube's serial, or "apt:<uid>") is not who is in's to see: nothing names it then. */
  function lostView(view: string): boolean;
  /** Whether who is in is limited to apartments, for whom no Cube route is read. */
  function cubeless(): boolean;
}

export {};
