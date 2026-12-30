// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/notify/send.ts
 *
 * What the notifications' card reads and sends, line for line as
 * notify.js did: the user's rules (every preference, notify's among
 * them, which is a 404 until set), its subscriptions and this browser's,
 * read as the personal page is shown; a rule changed sent a second
 * after the last change, the kinds changed alone
 * (PATCH …/me/preferences/notify), held by the
 * sign-in as login.js holdPushes holds it, and sent at once by Sign out
 * under the user's token (UiParts D205); this browser turned on (the
 * service worker, the permission, the subscription with the server's
 * key, POST …/me/push), off, and a device removed. An answer after a
 * sign-out is dropped (shared/session.ts).
 */

import type { PushSubscription } from "../api";
import { session, stillSession } from "../shared/session";
import { defaults, notify, rulesOf, type Rules, say } from "./store";
import { can, me } from "../shared/me";

/** How long a change waits for the next before it goes to the server, as My settings' do. */
const SAVE_DELAY = 1000;

/** The save of the rules, waiting, and the session it was asked for in. */
let timer: ReturnType<typeof setTimeout> | null = null;

/**
 * The kinds changed in this tab that wait to be sent, those of the saves
 * under way, whether a save came due meanwhile, and the saves ended, so
 * that a read one of them overtook is made again. A save sends the marked
 * kinds' rules alone (PATCH), so that it does not put back what another
 * browser or tab saved.
 */
const changed = new Set<string>();
const sending: Set<string>[] = [];
let due = false;
let answers = 0;

/** marked are the kinds changed here that the server has not answered yet. */
const marked = () => new Set([...sending.flatMap((kinds) => [...kinds]), ...changed]);

/** takeRules takes the server's rules, doc, as the page's, but for each kind marked here, which stays. */
function takeRules(doc: unknown): void {
  const theirs = rulesOf(doc);
  if (notify.rules) for (const kind of marked()) theirs[kind] = notify.rules[kind];
  notify.rules = theirs;
}

/**
 * send sends the marked kinds' rules, with request, and takes the answer;
 * false where nothing was marked or the session is no longer the one that
 * asked. A save that fails keeps its marks for the next, but for a 401; so
 * is an empty answer a failure.
 */
async function send(request: typeof api): Promise<boolean> {
  const n = session();
  const kinds = marked();
  const rules = notify.rules;
  if (!rules || !kinds.size) return false;
  changed.clear();
  sending.push(kinds);
  let stored: { value: unknown } | null = null;
  let failed: (Error & { status?: number }) | null = null;
  try {
    stored = await request<{ value: unknown }>("PATCH", "api/v1/me/preferences/notify", Object.fromEntries([...kinds].map((kind) => [kind, rules[kind]])));
    if (!stored) failed = new Error(t("api.noAnswer"));
  } catch (e) {
    failed = e as Error;
  }
  const i = sending.indexOf(kinds); // gone where the user left meanwhile (dropSave)
  if (i >= 0) sending.splice(i, 1);
  answers++;
  if (!stillSession(n)) return false;
  if (failed && failed.status !== 401) for (const kind of kinds) changed.add(kind);
  if (due && !sending.length) saveRules(); // came due while this one was under way
  if (failed) throw failed;
  if (stored?.value) {
    takeRules(stored.value);
    notify.ver++;
  }
  return true;
}

/** unavailable says why the signed-in user has no notifications, "" where it has: they are a user's, with the capability preferences. */
export function unavailable(): string {
  const m = me.value;
  if (!m || m.mode === "open" || m.mode === "none") return t("notify.noUsers");
  if (m.mode !== "users" || !m.user) return t("notify.serverKey");
  if (!can("preferences")) return t("notify.noCapability");
  return "";
}

/** unsupported says why this browser cannot be told, "" where it can. */
export function unsupported(): string {
  if (!window.isSecureContext) return t("notify.insecure");
  if (!("serviceWorker" in navigator) || !("PushManager" in window) || !("Notification" in window)) return t("notify.unsupported");
  if (Notification.permission === "denied") return t("notify.denied");
  return "";
}

/** browserSubscription is this browser's push subscription, null for none. */
async function browserSubscription(): Promise<globalThis.PushSubscription | null> {
  const reg = await workerRegistration();
  if (!reg || !reg.pushManager) return null;
  try {
    return await reg.pushManager.getSubscription();
  } catch {
    return null;
  }
}

/** keyBytes reads a base64url key, as pushManager.subscribe takes it. */
function keyBytes(b64: string): Uint8Array {
  const s = atob(b64.replace(/-/g, "+").replace(/_/g, "/") + "===".slice((b64.length + 3) % 4));
  return Uint8Array.from(s, (c) => c.charCodeAt(0));
}

/** sameKey says whether a subscription's key is the server's. */
function sameKey(buf: ArrayBuffer | null | undefined, bytes: Uint8Array): boolean {
  if (!buf) return false;
  const a = new Uint8Array(buf);
  return a.length === bytes.length && a.every((v, i) => v === bytes[i]);
}

/** thisBrowser is the user's subscription of this browser, null for none. */
export function thisBrowser(): PushSubscription | null {
  return notify.endpoint ? notify.subs.find((s) => s.endpoint === notify.endpoint) || null : null;
}

/**
 * loadNotify reads the user's rules and subscriptions and this browser's
 * subscription, as the page is shown. Where a change of the rules waits
 * to be sent, the rules shown are kept: they are what it sends.
 */
export async function loadNotify(): Promise<void> {
  if (unavailable()) return;
  const n = session();
  try {
    let prefs: Record<string, unknown>;
    let subs: PushSubscription[];
    let sub: globalThis.PushSubscription | null;
    let before: number;
    do {
      // read again where a save ended meanwhile: the answer may be of before it
      before = answers;
      [prefs, subs, sub] = await Promise.all([
        api<Record<string, unknown>>("GET", "api/v1/me/preferences"),
        api<PushSubscription[]>("GET", "api/v1/me/push"),
        browserSubscription(),
      ]);
    } while (before !== answers && stillSession(n));
    if (!stillSession(n)) return;
    takeRules((prefs || {}).notify); // what is marked here stays
    notify.loaded = true;
    notify.subs = subs || [];
    notify.endpoint = sub ? sub.endpoint : "";
    notify.ver++;
    say("load", "", true);
  } catch (e) {
    if (stillSession(n)) say("load", t("notify.loadFailed", { error: (e as Error).message }), false);
  }
}

/** The defaults as the card shows them before the rules are read. */
const DEFAULTS = defaults();

/** shown are the rules the card shows: the user's once read, else the defaults. */
export function shown(): Rules {
  return notify.rules || DEFAULTS;
}

/** rules are the rules to change, made from the defaults at the first change before any were read. */
export function rules(): Rules {
  if (!notify.rules) notify.rules = defaults();
  return notify.rules;
}

/** saveRules sends the rules shortly, the next change waiting a second, as My settings do; kind is the one just changed. */
export function saveRules(kind?: string): void {
  if (kind) changed.add(kind);
  due = false;
  if (timer) clearTimeout(timer);
  const n = session();
  timer = setTimeout(async () => {
    timer = null;
    if (!stillSession(n)) return;
    if (sending.length) {
      due = true; // one save at a time: the one under way takes this up as it ends
      return;
    }
    try {
      if (await send(api)) say("save", "", true);
    } catch (e) {
      if (stillSession(n)) say("save", t("notify.saveFailed", { error: saveFailure(e as Error) }), false);
    }
  }, SAVE_DELAY);
}

/** takeSave ends the wait of saveRules and says whether a save waited, for the sign-in to hold it (holdPushes, login.js). */
export function takeSave(): boolean {
  if (!timer && !due) return false;
  if (timer) clearTimeout(timer);
  timer = null;
  due = false;
  return true;
}

/**
 * turnOn subscribes this browser: the service worker, the browser's
 * permission, the subscription with the server's VAPID key, and the
 * server told of it with the label given; then the card is read again.
 */
export async function turnOn(): Promise<void> {
  const n = session();
  try {
    await navigator.serviceWorker.register("sw.js");
    const reg = await navigator.serviceWorker.ready;
    if ((await Notification.requestPermission()) !== "granted") throw new Error(t("notify.notGranted"));
    const { key } = await api<{ key: string }>("GET", "api/v1/push/vapid");
    const bytes = keyBytes(key);
    let sub = await reg.pushManager.getSubscription();
    if (sub && !sameKey(sub.options?.applicationServerKey, bytes)) {
      await sub.unsubscribe(); // made for another key: the server's changed
      sub = null;
    }
    if (!sub) sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: bytes as BufferSource });
    const body = Object.assign(sub.toJSON(), { label: notify.label.trim() });
    await api("POST", "api/v1/me/push", body);
    if (!stillSession(n)) return;
    notify.endpoint = sub.endpoint;
    await tellWorkerLanguage();
    if (!stillSession(n)) return;
    say("device", t("notify.turnedOn"), true);
  } catch (e) {
    if (!stillSession(n)) return;
    say("device", t("notify.turnOnFailed", { error: (e as Error).message }), false);
  }
  await loadNotify();
}

/** turnOff ends this browser's subscription, at the server and in the browser; then the card is read again. */
export async function turnOff(): Promise<void> {
  const n = session();
  try {
    const row = thisBrowser();
    if (row) await api("DELETE", "api/v1/me/push/" + row.id);
    const sub = await browserSubscription();
    if (sub) await sub.unsubscribe();
    if (!stillSession(n)) return;
    notify.endpoint = "";
    say("device", t("notify.turnedOff"), true);
  } catch (e) {
    if (!stillSession(n)) return;
    say("device", t("notify.turnOffFailed", { error: (e as Error).message }), false);
  }
  await loadNotify();
}

/** removeDevice removes one of the user's devices; this browser's own subscription ends with it; then the card is read again. */
export async function removeDevice(s: PushSubscription): Promise<void> {
  const n = session();
  try {
    await api("DELETE", "api/v1/me/push/" + s.id);
    if (s.endpoint === notify.endpoint) {
      const sub = await browserSubscription();
      if (sub) await sub.unsubscribe();
      if (stillSession(n)) notify.endpoint = "";
    }
    if (!stillSession(n)) return;
    say("device", "", true);
  } catch (e) {
    if (!stillSession(n)) return;
    say("device", t("notify.removeFailed", { error: (e as Error).message }), false);
  }
  await loadNotify();
}

/**
 * sendNow sends a save that waits at once, under the user's own token
 * and without asking for a sign-in, as logout sends the waiting ui and
 * schemes (login.js logout; UiParts D205); a
 * refusal changes nothing; nothing waits, nothing is sent.
 */
export async function sendNow(): Promise<void> {
  takeSave();
  await send(apiRequest).catch(() => {});
}

/**
 * dropSave drops a save still waiting at a sign-out, for the page's
 * safety alone: logout has sent it already (sendNow), and for another
 * user signed in after an expired session login.js holdPushes took it
 * and dropped it; sent later, it would go under whoever signs in next.
 */
export function dropSave(): void {
  takeSave();
  changed.clear(); // the marks of the user who left
  sending.length = 0;
}
