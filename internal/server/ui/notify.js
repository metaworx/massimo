// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, 👤 → Notifications (docs/ui.md, "Notifications"),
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
// serial, each taken back once its Cube is back.
const notifyOffline = new Map();

// notifySeen are the notifications shown lately: key → when.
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
// name, as the header gives it, where the text names no Cube, the user has
// several and the page shows another. The page's message alone: a push keeps
// notifytext.js's title.
function notifyTitle(n, title) {
  if (!NOTIFY_UNNAMED.has(n.kind) || state.cubes.length < 2 || n.cube === state.serial) return title;
  const cube = state.cubes.find((c) => c.serial === n.cube);
  return cube ? title + " · " + (cube.name || cube.serial) : title;
}

// notifySubject is the key of a notification's message, naming what it is
// about, so that a newer notice of it takes the card's place; undefined for
// an event of its own, which gets its own card.
function notifySubject(n) {
  const v = n.values || {};
  switch (n.kind) {
    case "update":
      return n.kind;
    case "cube_offline":
    case "cube_online":
    case "cube_found":
      return [n.kind, n.cube].join("|");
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
function notifyToast(n) {
  if (!n || !n.kind) return;
  const now = Date.now();
  for (const [k, at] of notifySeen) if (now - at > NOTIFY_SEEN_MS) notifySeen.delete(k);
  const key = [n.kind, n.cube, n.device, n.time].join("|");
  if (notifySeen.has(key)) return;
  notifySeen.set(key, now);
  const subject = notifySubject(n);
  const shown = notifyShown.get(subject);
  if (shown && shown.toast.state !== "gone" && Date.parse(n.time) < Date.parse(shown.time)) return;
  const { title, body } = notifyText(n, t, fmtNum);
  if (n.kind === "cube_online") cubeBack(n.cube);
  const offline = n.kind === "cube_offline" && !!n.cube;
  const stays = offline ? { timeout: 0 } : {};
  const toast = showToast(body, { title: notifyTitle(n, title), kind: notifyKind(n), key: subject, ...stays }); // components.js
  if (subject) {
    notifyShown.set(subject, { toast, time: n.time });
    toast.done.then(() => {
      if (notifyShown.get(subject)?.toast === toast) notifyShown.delete(subject);
    });
  }
  if (!offline) return;
  notifyOffline.set(n.cube, toast);
  // forgotten with its message, however that goes: its ×, a sign-out's clearToasts
  toast.done.then(() => {
    if (notifyOffline.get(n.cube) === toast) notifyOffline.delete(n.cube);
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
