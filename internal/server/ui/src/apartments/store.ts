// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/apartments/store.ts
 *
 * What System settings → Apartments is drawn from, read and sent (AP
 * Apartments v1.4, Block 4; docs/api-v1.md, "Apartments"): the apartments
 * (GET /api/v1/apartments), which also name the rooms they hold and the
 * zone their stays' local dates are read in (time_zone, with its source and
 * a mismatch hint), so that a holder of apartments without read, who
 * cannot ask the Cubes or the system, sees them; the page does no
 * time-zone arithmetic (AP Apartments v1.4, Block 4, D51-E); the
 * stays of those whose panel is open (…/{id}), and, for a holder of read,
 * the rooms of every Cube with the Cubes' names (GET /api/v1/cubes,
 * …/{sn}/rooms) for the room picker; an apartment added, changed or
 * removed, a room put in or taken out, and a stay added, changed, ended
 * or removed. A change reads the apartments again and says how it went
 * under the section; an answer after a sign-out is dropped
 * (shared/session.ts), and so is one that a later read of its kind was
 * asked after.
 *
 * The guard (AP Apartments, Q5-A): until the access control of Block 12
 * lands, the three stay routes answer 501 scope_not_enforced and write
 * nothing, and no API field says so, so STAYS_ENFORCED, a constant of the
 * page, says it: while it is false every stay part is drawn greyed with
 * its reason and every function that would send one sends nothing.
 * Block 12 turns it to true.
 */

import { signal } from "@preact/signals";
import type { Apartment, ApartmentDetail, Cube, Room, Stay, StayWrite } from "../api";
import { actionRunner, type Outcome } from "../shared/action";
import { forgetForms } from "../shared/forms";
import { live, liveMap } from "../shared/live";
import { can, cubelessOf } from "../shared/me";
import { session, stillSession } from "../shared/session";

/**
 * STAYS_ENFORCED says whether the server enforces an apartment's scope, so
 * that a stay counts: false until Block 12 of AP Apartments removes the
 * server's guard (the stay routes answer 501 scope_not_enforced). The page
 * has no field to ask, the API gives none.
 */
export const STAYS_ENFORCED = false;

/** A Cube with its rooms, as the room picker and the room names read them. */
export interface CubeRooms {
  serial: string;
  /** The Cube's name, its serial where it has none. */
  name: string;
  rooms: Room[];
}

/** What the section shows, as the last loads that went through gave it. */
export const data = live({
  /** The apartments. */
  list: [] as Apartment[],
  /** A load of them went through. */
  loaded: false,
  /** Per uid, an open panel's apartment with its stays. */
  details: {} as Record<string, ApartmentDetail>,
  /** The Cubes with the rooms they could be read for. */
  cubes: [] as CubeRooms[],
});

/** Per uid, its panel open. */
export const panelUI = liveMap(() => ({ open: false }));

/** The new apartment's form, shown or not. */
export const adding = live({ on: false });

/** The outcome the section's message line shows. */
export const said = signal<Outcome | null>(null);

/** The number of the newest read of each kind: an answer is written only where no read of its kind was asked after it. */
const newest = { list: 0, cubes: 0 };

/** The number of the newest read of each apartment with its stays, by uid. */
const newestDetails = new Map<string, number>();

/** formKey is the key of an apartment's settings form (shared/forms.ts). */
export function formKey(uid: string): string {
  return "apartments:" + uid;
}

/** apartmentPath is an apartment's path in the API, rest after it; id is its uid or its key. */
export function apartmentPath(id: string, rest = ""): string {
  return "api/v1/apartments/" + encodeURIComponent(id) + rest;
}

/** stayPath is a stay's path in the API; who is the user's login name or its uid, which reaches a removed user too. */
export function stayPath(a: Apartment, who: string, stay?: string): string {
  return apartmentPath(a.uid, "/users/" + encodeURIComponent(who) + "/stays" + (stay ? "/" + encodeURIComponent(stay) : ""));
}

/** loadDetails reads an apartment with its stays, past ones too, for its open panel. */
export async function loadDetails(uid: string): Promise<void> {
  const n = session();
  const read = (newestDetails.get(uid) || 0) + 1;
  newestDetails.set(uid, read);
  const a = await api<ApartmentDetail>("GET", apartmentPath(uid));
  if (!stillSession(n) || read !== newestDetails.get(uid)) return;
  data.details = { ...data.details, [uid]: a };
}

/**
 * loadApartments reads the apartments and the stays of those whose panel is
 * open; an apartment the list no longer gives forgets its form and its
 * panel. A load that fails throws before it and leaves the list as it was.
 */
export async function loadApartments(): Promise<void> {
  if (!can("apartments")) return;
  const n = session();
  const read = ++newest.list;
  const list = (await api<Apartment[]>("GET", "api/v1/apartments")) || [];
  if (!stillSession(n) || read !== newest.list) return;
  const now = new Set(list.map((a) => a.uid));
  for (const a of data.list) {
    if (now.has(a.uid)) continue;
    forgetForms(formKey(a.uid));
    panelUI.forget(a.uid);
    newestDetails.delete(a.uid);
  }
  data.details = Object.fromEntries(Object.entries(data.details).filter(([uid]) => now.has(uid)));
  data.list = list;
  data.loaded = true;
  // the apartment the page shows, renamed here or elsewhere, is named as the list has it (the header's choice, the House tile)
  const chosen = state.apt && list.find((a) => a.uid === state.apt?.uid);
  if (chosen) setApartmentName(chosen.name || chosen.key);
  for (const a of list) if (panelUI.of(a.uid).open) await loadDetails(a.uid);
}

/**
 * loadCubes reads the Cubes and each one's rooms, for the room picker and
 * the rooms' names; a Cube that is only found on the LAN, not added
 * (configured false), has no runtime and no rooms to ask, so it is left
 * out without a read; so is a Cube whose rooms cannot be read now, and a
 * failed read of the Cubes leaves what was shown.
 */
export async function loadCubes(): Promise<void> {
  const n = session();
  const read = ++newest.cubes;
  const cubes = (await api<Cube[]>("GET", "api/v1/cubes")) || [];
  const got = await Promise.all(cubes.filter((c) => c.configured !== false).map(async (c): Promise<CubeRooms | null> => {
    try {
      const rooms = (await api<Room[] | null>("GET", "api/v1/cubes/" + encodeURIComponent(c.serial) + "/rooms")) || [];
      return { serial: c.serial, name: c.name || c.serial, rooms };
    } catch {
      return null;
    }
  }));
  if (!stillSession(n) || read !== newest.cubes) return;
  data.cubes = got.filter((c): c is CubeRooms => !!c);
}

/** refresh reads everything the section shows: the Cubes' rooms only for a holder of read, which the room picker needs and the Cubes' routes ask. */
export async function refresh(): Promise<void> {
  await Promise.all([loadApartments(), can("read") && !cubelessOf() ? loadCubes().catch(() => undefined) : undefined]);
}

const runner = actionRunner({
  set: (res) => {
    said.value = res;
  },
  reload: loadApartments,
  bound: true,
});

/** msg shows text under the section, ok green, else red; no text hides it. */
export const msg = runner.say;

/** run sends a change, reads the apartments again, says ok, or that it failed and why. */
export function run(name: string, fn: () => Promise<unknown>, ok: string): Promise<boolean> {
  return runner.run(fn, ok, (error) => t("apartments.failed", { name, error }));
}

/** keyOk says whether key is one the server takes: 1 to 32 of lower-case letters, digits, _ and -, starting with a letter. */
export function keyOk(key: string): boolean {
  return /^[a-z][a-z0-9_-]{0,31}$/.test(key);
}

/** createApartment adds an apartment. */
export function createApartment(key: string, name: string, zone = ""): Promise<boolean> {
  if (!keyOk(key)) {
    msg(t("apartments.failed", { name: key, error: t("apartments.keyHint") }), false);
    return Promise.resolve(false);
  }
  return run(key, () => api("POST", "api/v1/apartments", { key, ...(name ? { name } : {}), ...(zone ? { time_zone: zone } : {}) }), t("apartments.created", { name: name || key }));
}

/** saveApartment changes an apartment's key, name or own time zone ("" for none), what is in body. */
export function saveApartment(a: Apartment, body: { key?: string; name?: string; time_zone?: string }): Promise<boolean> {
  if (body.key !== undefined && !keyOk(body.key)) {
    msg(t("apartments.failed", { name: a.name || a.key, error: t("apartments.keyHint") }), false);
    return Promise.resolve(false);
  }
  return run(a.name || a.key, () => api("PUT", apartmentPath(a.uid), body), t("apartments.saved", { name: body.name ?? (a.name || body.key || a.key) }));
}

/** removeApartment removes an apartment. */
export function removeApartment(a: Apartment): Promise<boolean> {
  return run(a.name || a.key, () => api("DELETE", apartmentPath(a.uid)), t("apartments.removed", { name: a.name || a.key }));
}

/** putRoom puts a room into an apartment, label naming it. */
export function putRoom(a: Apartment, uid: string, label: string): Promise<boolean> {
  return run(a.name || a.key, () => api("PUT", apartmentPath(a.uid, "/rooms/" + encodeURIComponent(uid))), t("apartments.roomAdded", { room: label, name: a.name || a.key }));
}

/** takeRoomOut takes a room out of an apartment, label naming it; none for a lost one, which has no name to say. */
export function takeRoomOut(a: Apartment, uid: string, label: string | null): Promise<boolean> {
  const name = a.name || a.key;
  return run(name, () => api("DELETE", apartmentPath(a.uid, "/rooms/" + encodeURIComponent(uid))), label === null ? t("apartments.roomLostRemoved", { name }) : t("apartments.roomRemoved", { room: label, name }));
}

/**
 * The functions that send a stay, each sending nothing and saying it did
 * not while the guard stands (STAYS_ENFORCED): the page greys the parts that
 * call them, and this is the second lock, so that no path reaches the
 * server's 501.
 */
function guarded(): boolean {
  if (STAYS_ENFORCED) return false;
  msg(t("apartments.staysGuard"), false);
  return true;
}

/** addStay adds a stay of user to an apartment. */
export async function addStay(a: Apartment, user: string, body: StayWrite): Promise<boolean> {
  if (guarded()) return false;
  return run(a.name || a.key, () => api("POST", stayPath(a, user), body), t("apartments.stayAdded", { user }));
}

/** changeStay replaces both dates of a stay. */
export async function changeStay(a: Apartment, s: Stay, body: StayWrite): Promise<boolean> {
  if (guarded()) return false;
  return run(a.name || a.key, () => api("PUT", stayPath(a, s.user_uid, s.id), body), t("apartments.stayChanged", { user: s.user || "" }));
}

/** endStay ends a current stay, deletes a coming one, and with purge deletes a past one. */
export async function endStay(a: Apartment, s: Stay, purge = false): Promise<boolean> {
  if (guarded()) return false;
  const ok = s.state === "current" ? t("apartments.stayEnded", { user: s.user || "" }) : t("apartments.stayRemoved", { user: s.user || "" });
  return run(a.name || a.key, () => api("DELETE", stayPath(a, s.user_uid, s.id) + (purge ? "?purge=true" : "")), ok);
}

/** forgetApartments forgets what the section kept of the user who was signed in (MassimoParts.signedOut). */
export function forgetApartments(): void {
  data.list = [];
  data.loaded = false;
  data.details = {};
  data.cubes = [];
  newestDetails.clear();
  panelUI.clear();
  adding.on = false;
  said.value = null;
}
