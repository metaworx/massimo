// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, 👤 → Notifications (docs/use/web-account.md, "Notifications"),
// whose part (ui/src/notify/, MassimoParts.notify) draws the rules, this
// browser's subscription to the server's pushes and the user's devices:
// here the language the
// service worker sw.js shows a notification in; and the message an open
// page shows at its foot for a notification, from its event stream or from
// the service worker. A notification's text is notifytext.js's. Loaded
// after login.js.
"use strict";

// NOTIFY_SEEN_MS is how long a notification shown is not shown again, the
// stream's and the push's copies of one coming apart by a moment.
const NOTIFY_SEEN_MS = 60000;

// NOTIFY_KINDS are the kinds of message of the notifications, by what each
// reports (AP UiCleanup, D92-A, D101-C); NOTIFY_FACTOR_KINDS those of a
// second_factor's event, any other of its events a warning. A kind the page
// does not know is info.
const NOTIFY_KINDS = new Map([
  ["cube_offline", "warning"], ["cube_online", "success"],
  ["window_open", "warning"], ["battery_low", "warning"], ["battery_weak", "warning"], ["frost", "warning"],
  ["device_stale", "warning"], ["device_error", "error"], ["server_backup_failed", "error"],
  ["paired", "success"], ["cube_found", "info"], ["update", "info"],
]);
const NOTIFY_FACTOR_KINDS = new Map([["on", "success"], ["renewed", "success"], ["code", "info"]]);

// NOTIFY_UNNAMED are the kinds whose text names a device and its room, and
// no Cube (notifytext.js).
const NOTIFY_UNNAMED = new Set(["window_open", "frost", "battery_low", "battery_weak", "device_error", "device_stale"]);

// notifyOffline are the "Cube offline" messages shown, by the Cube's
// serial, or for a scoped user, who is given no serial, by the keyed part of
// the Cube of its apartment's stream, each taken back once its Cube is back.
const notifyOffline = new Map();

// notifySeen are the notifications shown lately: key → { at: when, part: the
// part of the stream's copy ("" for a push's, which has none), toast }.
const notifySeen = new Map();

// notifyShown are the messages under a key of notifySubject, while shown:
// key → { toast, time }, the time of the notification the card shows.
const notifyShown = new Map();

async function workerRegistration() {
  if (!("serviceWorker" in navigator)) return null;
  try {
    return (await navigator.serviceWorker.getRegistration()) || null;
  } catch (e) {
    return null;
  }
}

// tellWorkerLanguage tells the service worker the page's language, in
// which it shows a notification; nothing without one.
async function tellWorkerLanguage() {
  const reg = await workerRegistration();
  const w = reg && (reg.active || reg.waiting || reg.installing);
  if (w) w.postMessage({ type: "lang", lang: i18n.lang });
}

// notifyKind is the kind of message of a notification.
function notifyKind(n) {
  if (n.kind === "second_factor") return NOTIFY_FACTOR_KINDS.get(n.values && n.values.event) || "warning";
  return NOTIFY_KINDS.get(n.kind) || "info";
}

// notifyTitle is the title of a notification's message: with its Cube's
// name, where the text names no Cube and the user has several. The page's
// message alone: a push keeps notifytext.js's title.
function notifyTitle(n, title) {
  if (!NOTIFY_UNNAMED.has(n.kind) || state.cubes.length < 2) return title;
  const cube = state.cubes.find((c) => c.serial === n.cube);
  return cube ? title + " · " + (cube.name || cube.serial) : title;
}

// notifySubject is the key of a notification's message, naming what it is
// about, so that a newer notice of it takes the card's place; undefined for
// an event of its own, which gets its own card. cube is the Cube's serial, or
// for a scoped user, whose notifications name no Cube, the part of it on the
// apartment's stream; "" for a push's copy, which has neither, so that a
// Cube's message has no subject there: it could be any Cube's.
function notifySubject(n, cube) {
  const v = n.values || {};
  switch (n.kind) {
    case "update":
      return n.kind;
    case "cube_offline":
    case "cube_online":
    case "cube_found":
      return cube ? [n.kind, cube].join("|") : undefined;
    case "window_open":
    case "frost":
    case "device_error":
    case "device_stale":
    case "paired":
      return [n.kind, n.cube, n.device].join("|");
    case "battery_low":
    case "battery_weak": // low supersedes weak
      return ["battery", n.cube, n.device].join("|");
    case "server_backup_failed": // the text names no backup or target: the cards would look alike
      return n.kind;
    case "second_factor": // each a security event, but for the wrong codes
      return v.event === "wrong_code" ? "second_factor|wrong_code" : undefined;
    default:
      return undefined;
  }
}

// notifyToast shows a notification at the foot of the page, once: the
// stream's copy and the push's of one show one message. One card for each
// subject (notifySubject), the newest notice winning: an older one that
// arrives late is dropped while a newer one is shown. A "Cube offline"
// stays until its Cube is back (cubeBack); "Cube back" takes it away.
// part is the keyed part of the Cube on an apartment's stream, whose copy of
// a scoped user's notification names no Cube (AP Apartments v1.5, Block 11,
// D63-B): the Cube's offline message then stays under the part, and the
// part's "Cube back" takes it away. A push's copy has no part: coming first it
// shows an ordinary message, which the stream's copy, when it comes, takes the
// place of with the staying one; coming after, it shows nothing again.
function notifyToast(n, part) {
  if (!n || !n.kind) return;
  const now = Date.now();
  for (const [k, e] of notifySeen) if (now - e.at > NOTIFY_SEEN_MS) notifySeen.delete(k);
  const key = [n.kind, n.cube, n.device, n.time].join("|");
  const id = n.cube || (part ? "part|" + part : ""); // a part is no serial: a read of the Cubes (cubesBack) leaves it
  const seen = notifySeen.get(key);
  if (seen) {
    const upgrade = !!part && !n.cube && !seen.part && (n.kind === "cube_offline" || n.kind === "cube_online");
    if (!upgrade) return;
    seen.part = part;
    if (n.kind === "cube_online") {
      cubeBack(id); // the push's copy came first and took nothing back
      return;
    }
    if (seen.toast) seen.toast.cancel(); // the ordinary message, replaced by the staying one below
  } else {
    notifySeen.set(key, { at: now, part: part || "", toast: null });
  }
  const subject = notifySubject(n, id);
  const shown = notifyShown.get(subject);
  if (shown && shown.toast.state !== "gone" && Date.parse(n.time) < Date.parse(shown.time)) return;
  const { title, body } = notifyText(n, t, fmtNum);
  if (n.kind === "cube_online") cubeBack(id);
  const offline = n.kind === "cube_offline" && !!id;
  const stays = offline ? { timeout: 0 } : {};
  const toast = showToast(body, { title: notifyTitle(n, title), kind: notifyKind(n), key: subject, ...stays }); // components.js
  notifySeen.get(key).toast = toast;
  if (subject) {
    notifyShown.set(subject, { toast, time: n.time });
    toast.done.then(() => {
      if (notifyShown.get(subject)?.toast === toast) notifyShown.delete(subject);
    });
  }
  if (!offline) return;
  notifyOffline.set(id, toast);
  // forgotten with its message, however that goes: its ×, a sign-out's clearToasts
  toast.done.then(() => {
    if (notifyOffline.get(id) === toast) notifyOffline.delete(id);
  });
}

// cubeBack takes back the "Cube offline" of the Cube serial.
function cubeBack(serial) {
  const toast = notifyOffline.get(serial);
  if (!toast) return;
  notifyOffline.delete(serial);
  toast.cancel();
}

// cubesBack takes back the "Cube offline" of each Cube that a read of the
// Cubes, one that succeeded (app.js loadCubes), lists connected among those
// the server serves, or no longer lists among them: the "Cube back"
// notification can be switched off, one sent while the page had no stream
// may be lost, and a Cube removed sends none.
function cubesBack(served) {
  for (const serial of [...notifyOffline.keys()]) {
    if (serial.startsWith("part|")) continue; // a scoped user's, by the part of its apartment's Cube
    const cube = served.find((c) => c.serial === serial);
    if (!cube || cube.connected) cubeBack(serial);
  }
}

function initNotify() {
  // a push while this page is in front: the service worker hands it over
  if ("serviceWorker" in navigator) {
    navigator.serviceWorker.addEventListener("message", (ev) => {
      const d = ev.data || {};
      if (d.type === "notification") notifyToast(d.notification);
    });
  }
  tellWorkerLanguage();
}
