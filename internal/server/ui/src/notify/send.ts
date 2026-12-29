// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/notify/send.ts
 *
 * What the notifications' card reads and sends, line for line as
 * notify.js did: the user's rules (every preference, notify's among
 * them, which is a 404 until set), its subscriptions and this browser's,
 * read as the personal page is shown; a rule changed sent a second
 * after the last change (PUT …/me/preferences/notify), held by the
 * sign-in as login.js holdPushes holds it, and sent at once by Sign out
 * under the user's token (UiParts D205); this browser turned on (the
 * service worker, the permission, the subscription with the server's
 * key, POST …/me/push), off, and a device removed; and subscribed again
 * by itself where the server's push key is new (renew). An answer after
 * a sign-out is dropped (shared/session.ts).
 */

import type { PushRenewal, PushSubscription } from "../api";
import { session, stillSession } from "../shared/session";
import { defaults, forgetNotify, KINDS, notify, rulesOf, type Rule, type Rules, say } from "./store";
import { can, me } from "../shared/me";

/** How long a change waits for the next before it goes to the server, as My settings' do. */
const SAVE_DELAY = 1000;

/** The save of the rules, waiting, and the session it was asked for in. */
let timer: ReturnType<typeof setTimeout> | null = null;

/**
 * held are the rules that hold: as the server gave them last (loadNotify)
 * or took them (saveRules), null before the first read; madeAt is when
 * each kind's rule was last changed on this page (saveRules with a kind).
 * A change the sign-in holds is judged against them, by its age, and
 * only the changed ones go over the server's (AP SteadyTests v2.5, Block
 * 18).
 */
let held: Rules | null = null;
let madeAt: Record<string, number> = {};

/** Whose the rules shown are (whoIs of login.js), as they were taken (loadNotify, keepRules), so whose a waiting save is; "" for none. */
let whose = "";

/** rulesWhose says whose the rules are, for forgetSession (login.js) to name a save it drops. */
export function rulesWhose(): string {
  return whose;
}

/**
 * dropAnothers drops the rules shown, and a save of them that waits, once
 * another than whose they are is taken as who is in (sendWaiting of
 * login.js), and reads that user's: sent, they would go over those. The
 * card is off until that read has answered.
 */
export function dropAnothers(): void {
  const who = whoIs(me.peek());
  if (!who || !whose || who === whose) return;
  dropSave();
  forgetNotify();
  loadNotify();
}

/** unavailable says why the signed-in user has no notifications, "" where it has: they are a user's, with the capability notifications (AP IntegrationLeftovers, D7-C). */
export function unavailable(): string {
  const m = me.value;
  if (!m || m.mode === "open" || m.mode === "none") return t("notify.noUsers");
  if (m.mode !== "users" || !m.user) return t("notify.serverKey");
  if (!can("notifications")) return t("notify.noCapability");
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
 * to be sent, the rules shown are kept: they are what it sends. An answer
 * that comes while nobody is known is taken, as the rules of who was in
 * when they were asked, so that another's sign-in drops them. One that
 * comes once another is in is dropped, and where none are shown yet they
 * are asked anew, for the card not to stay off.
 */
export async function loadNotify(): Promise<void> {
  if (unavailable()) return;
  const n = session();
  const who = whoIs(me.peek());
  try {
    const [prefs, subs, sub] = await Promise.all([
      api<Record<string, unknown>>("GET", "api/v1/me/preferences"),
      api<PushSubscription[]>("GET", "api/v1/me/push"),
      browserSubscription(),
    ]);
    if (!stillSession(n)) return;
    const now = whoIs(me.peek());
    if (now && now !== who) return notify.loaded ? undefined : loadNotify();
    if (!timer) {
      notify.rules = rulesOf((prefs || {}).notify);
      whose = who;
    }
    held = rulesOf((prefs || {}).notify);
    notify.loaded = true;
    notify.subs = subs || [];
    notify.endpoint = sub ? sub.endpoint : "";
    notify.ver++;
    say("load", "", true);
  } catch (e) {
    if (stillSession(n)) say("load", t("notify.loadFailed", { error: (e as Error).message }), false, true);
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

/**
 * saveRules sends the rules shortly, the next change waiting a second, as
 * My settings do; a kind given is the rule just changed, whose time it
 * notes (madeAt). The rules sent then hold; a 401, which the page says
 * was not sent, takes their change back (takeBackRules).
 */
export function saveRules(kind?: string): void {
  if (kind) madeAt = { ...madeAt, [kind]: Date.now() };
  if (timer) clearTimeout(timer);
  const n = session();
  timer = setTimeout(async () => {
    timer = null;
    if (!stillSession(n)) return;
    if (!userRead()) return saveRules(); // login.js: waits on, and goes once who is in is read
    const sent = rulesOf(notify.rules);
    try {
      await api("PUT", "api/v1/me/preferences/notify", sent);
      if (!stillSession(n)) return;
      held = sent;
      say("save", "", true);
    } catch (e) {
      if (!stillSession(n)) return;
      if ((e as Error & { status?: number }).status === 401) takeBackRules(sent);
      say("save", t("notify.saveFailed", { error: (e as Error).message }), false);
    }
  }, SAVE_DELAY);
}

/**
 * takeBackRules takes back each rule a save sent otherwise than the one
 * that holds, where the card still has it as sent: said not sent, it is
 * not sent later either, by a later save or a sign-in (AP SteadyTests
 * v1.1, D14-A, as login.js takeBack does for the settings).
 */
function takeBackRules(sent: Rules): void {
  if (!held || !notify.rules) return;
  const rules = rulesOf(notify.rules);
  let back = false;
  for (const [kind] of KINDS) {
    if (!sameRule(sent[kind], held[kind]) && sameRule(rules[kind], sent[kind])) {
      rules[kind] = { ...held[kind] };
      back = true;
    }
  }
  if (!back) return;
  notify.rules = rules;
  notify.ver++;
}

/** takeSave ends the wait of saveRules and says whether a save waited, for the sign-in to hold it (holdPushes, login.js). */
export function takeSave(): boolean {
  if (!timer) return false;
  clearTimeout(timer);
  timer = null;
  return true;
}

/** RENEW_KEY keeps, in this browser, the renewal begun (renew), so that one whose new subscription failed is found again once the old one is gone. */
const RENEW_KEY = "massimo.push.renew";

/** begun is the id of the renewal begun in this browser, "" for none. */
function begun(): string {
  try {
    return localStorage.getItem(RENEW_KEY) || "";
  } catch {
    return ""; // the storage blocked
  }
}

/** keepBegun keeps the id of the renewal begun, "" to forget it. */
function keepBegun(id: string): void {
  try {
    if (id) localStorage.setItem(RENEW_KEY, id);
    else localStorage.removeItem(RENEW_KEY);
  } catch {
    // the storage blocked: a failed renewal is not found again
  }
}

/** endpointID is a subscription's id among the renewals: the SHA-256 of its address. */
async function endpointID(endpoint: string): Promise<string> {
  const d = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(endpoint));
  return Array.from(new Uint8Array(d), (b) => b.toString(16).padStart(2, "0")).join("");
}

/**
 * renewal is the renewal of the server's list that is this browser's: by
 * the address of its subscription, else by the one begun here.
 */
async function renewal(list: PushRenewal[], sub: globalThis.PushSubscription | null): Promise<PushRenewal | null> {
  const own = sub ? await endpointID(sub.endpoint) : "";
  return list.find((r) => r.id === own) || list.find((r) => r.id === begun()) || null;
}

/**
 * renew subscribes this browser again by itself where the server's push
 * key is new and this browser had a subscription (GET
 * …/me/push/renewals), with its label, the rules kept by the server
 * (the owner's decision of 2026-12-16, D48-A). It asks the browser for
 * nothing: without a permission granted it does nothing, and a browser
 * that wants a tap for a new subscription leaves it to Turn on, which
 * the card then says (notify.renewFailed).
 */
export async function renew(): Promise<void> {
  if (unavailable() || unsupported() || Notification.permission !== "granted") return;
  const n = session();
  let mine: PushRenewal | null = null;
  try {
    const list = await api<PushRenewal[]>("GET", "api/v1/me/push/renewals");
    if (!list?.length || !stillSession(n)) return;
    const reg = await workerRegistration();
    if (!reg?.pushManager) return;
    let sub = await reg.pushManager.getSubscription();
    mine = await renewal(list, sub);
    if (!mine || !stillSession(n)) return;
    keepBegun(mine.id);
    const { key } = await api<{ key: string }>("GET", "api/v1/push/vapid");
    const bytes = keyBytes(key);
    if (sub && !sameKey(sub.options?.applicationServerKey, bytes)) {
      await sub.unsubscribe();
      sub = null;
    }
    if (!sub) sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: bytes as BufferSource });
    if (!stillSession(n)) return;
    await api("POST", "api/v1/me/push", Object.assign(sub.toJSON(), { label: mine.label, replaces: mine.id }));
    keepBegun("");
    if (!stillSession(n)) return;
    notify.endpoint = sub.endpoint;
    await tellWorkerLanguage();
  } catch {
    if (!mine || !stillSession(n)) return;
    notify.renewFailed = true;
    notify.ver++;
  }
}

/** sameRule says whether two rules are the same: the switch, the delay and the threshold. */
function sameRule(a: Rule | undefined, b: Rule | undefined): boolean {
  return !!a && !!b && a.on === b.on && a.after_min === b.after_min && a.below_c === b.below_c;
}

/** A rule's change: the rule it replaced, its own, and when it was made. */
export interface RuleChange {
  from: Rule;
  to: Rule;
  at: number;
}

/**
 * ruleChanges are the rules changed against those that hold, by kind,
 * each as the rule it replaced, its own and when it was made, for
 * login.js to judge at the same user's next sign-in and to keep as the
 * page is left (markOf, keepHeld; AP SteadyTests v2.3, Block 11; v2.5,
 * Block 18): rulesOf's fields alone, nothing else; none where the rules
 * that hold are not known.
 */
export function ruleChanges(): Record<string, RuleChange> {
  const out: Record<string, RuleChange> = {};
  if (!notify.rules || !held) return out;
  const now = rulesOf(notify.rules);
  for (const [kind] of KINDS) {
    if (!sameRule(now[kind], held[kind])) out[kind] = { from: { ...held[kind] }, to: { ...now[kind] }, at: madeAt[kind] || Date.now() };
  }
  return out;
}

/** canKeep says whether the signed-in user has notifications, whose changes a sign-in may send (login.js loadPreferences). */
export function canKeep(): boolean {
  return !unavailable();
}

/**
 * keepRules takes, at the same user's sign-in, the server's rules (its
 * notify preference, read by login.js loadPreferences) as those that
 * hold, with the changes the sign-in judged may go over them, by kind,
 * each kind's rule and the time it was made (AP SteadyTests v2.5, Block
 * 18), and sends them a second from now where there are any; the card
 * shows them. The other kinds stay as the server has them.
 */
export function keepRules(doc: unknown, changes: Record<string, unknown>, times: Record<string, number>): void {
  if (unavailable()) return;
  held = rulesOf(doc);
  const rules = rulesOf({ ...held, ...changes });
  notify.rules = rules;
  madeAt = { ...madeAt, ...times };
  notify.ver++;
  whose = whoIs(me.peek());
  if (Object.keys(changes).length) saveRules();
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
    const body = Object.assign(sub.toJSON(), { label: notify.label.trim(), replaces: begun() });
    await api("POST", "api/v1/me/push", body);
    keepBegun("");
    if (!stillSession(n)) return;
    notify.renewFailed = false;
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
  if (!userRead() || !takeSave()) return; // one not taken is said not saved (forgetSession, login.js)
  await apiRequest("PUT", "api/v1/me/preferences/notify", notify.rules).catch(() => {});
}

/**
 * dropSave drops a save still waiting at a sign-out, for the page's
 * safety alone: logout has sent it already (sendNow), and for another
 * user signed in after an expired session login.js holdPushes took it
 * and dropped it; sent later, it would go under whoever signs in next.
 * The rules that held and the times of the changes go with it.
 */
export function dropSave(): void {
  takeSave();
  held = null;
  madeAt = {};
  whose = ""; // the rules are forgotten with it (forgetNotify): nobody's, so that the next sign-in's takeMe reads none needlessly (dropAnothers)
}
