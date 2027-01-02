// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/cardplace.ts
 *
 * Where the card of the server on the phone is (AP MobileApp v2.7, Block 28; D215-A): on Add server while the server is not
 * activated, on the Settings page, and in the tab "Server" of the settings of the phone's own server. There is one card,
 * connect.html's #core-card, which is moved between its place in <main> and the tab's host, so that its ids stand once; a
 * closing panel gives it back before it goes (cardHome). placeCard is called where any of what decides it changes: the page
 * shown (renderPages), the server's status (showCore) and the tab's host (settingspanel.tsx).
 */

import { card, coreCalls, coreModeOf } from "./core";
import { pageNow } from "./pages";
import { conn } from "./state";

// the card's element, kept so that it is found again while a panel it was in is off the document
let element: HTMLElement | null = null;
// its place in <main>, as the skeleton has it
let home: { parent: Node; next: Node | null } | null = null;
// the page placeCard last saw, and whether Add server shows the card there; null until the server's status is known
let seen = "";
let onAdd: boolean | null = null;

function theCard(): HTMLElement | null {
  element ||= document.getElementById("core-card");
  if (element && !home) home = { parent: element.parentNode!, next: element.nextSibling };
  return element;
}

/** cardHome puts the card back in its place in <main>, hidden until placeCard says otherwise: what a closing panel does first. */
export function cardHome() {
  const el = theCard();
  if (!el || !home || (el.parentNode === home.parent && el.nextSibling === home.next)) return;
  el.classList.add("hidden");
  home.parent.insertBefore(el, home.next);
}

/**
 * placeCard puts the card where it belongs now and shows or hides it. Whether Add server shows it is judged as that page is
 * shown, by the mode then, so that a mode chosen there does not take the card from under the finger; before the app gave a
 * status, the mode counts as off.
 */
export function placeCard() {
  const el = theCard();
  if (!el || !coreCalls()) return;
  const now = pageNow();
  if (now !== seen) {
    seen = now;
    onAdd = null;
  }
  const status = card.status.peek();
  if (now === "add" && onAdd === null && (status || card.failed.peek())) onAdd = coreModeOf(status) === "off";
  const panel = now === "servers" && conn.open && conn.panel && conn.panel.isConnected ? conn.panel : null;
  const host = panel?.querySelector<HTMLElement>(".server-core-host");
  if (host) {
    if (el.parentNode !== host) host.appendChild(el);
    el.classList.remove("hidden");
    card.place.value = "tab";
    return;
  }
  cardHome();
  el.classList.toggle("hidden", !(now === "app" || (now === "add" && onAdd !== false)));
  card.place.value = now === "app" ? "app" : "add";
}
