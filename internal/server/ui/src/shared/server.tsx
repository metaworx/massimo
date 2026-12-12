// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/server.tsx
 *
 * The server's version as a signal, as /healthz gave it when the page
 * loaded (header.js checkVersion hands it to MassimoParts.chrome.version),
 * and the first row of a ☰ that shows a version: Massimo's mark and the
 * short version, copying itself, with its copy icon, in every ☰ (the web
 * page's, the sign-in card's, the app list's; AP AppPages v1.1, Block 6);
 * the sign-in card's foot reads it too. A copy closes ☰, the focus back on
 * its summary, and says so at the window's foot (AP MobileApp, D115-D; a
 * bubble above the row would go with ☰). splitVersion is the short
 * version's.
 */

import { signal } from "@preact/signals";
import { Brand } from "./brand";
import { Copy } from "./copy";
import { useLang } from "./lang";

/** The server's whole version, as /healthz gave it when the page loaded; "" until then. */
export const version = signal("");

/** closeMenu closes the menu that holds el, the focus back on its summary: a ☰'s version row, once its copy has started. */
function closeMenu(el: HTMLElement): void {
  const menu = el.closest("details");
  if (!menu) return;
  menu.open = false;
  menu.querySelector<HTMLElement>(":scope > summary")?.focus();
}

/** splitVersion separates "massimo v0.1.0-alpha.4-3-gfb15396 (go1.26.8, linux/amd64)" into the short version and the rest. */
export function splitVersion(v: string): { short: string; rest: string } {
  const m = /^(?:massimo\s+)?(\S+)\s*(.*)$/.exec(v || "");
  if (!m) return { short: v || "", rest: "" };
  return { short: m[1], rest: m[2].replace(/^\((.*)\)$/, "$1") };
}

/**
 * VersionRow is a ☰'s first row: Massimo's mark and the short version in the element of id, which copies the whole
 * version, its copy icon after it; a copy closes ☰. It shows the server's version (the signal), its copy named
 * "server version"; with value another version, the app's on the connect page's list, and then named gives the name
 * of its copy, which the row completes ("Copy …"). With no version it shows no text and copies nothing.
 */
export function VersionRow({ id, value, named }: { id: string; value?: string; named?: (v: string) => string }) {
  useLang();
  const v = value === undefined ? version.value : value;
  const short = v ? splitVersion(v).short : "";
  const name = named ? t("copy.what", { what: named(v) }) : t("header.versionTitle", { version: v }) + " · " + t("copy.hint");
  return (
    <p class="menu-version">
      <span class="menu-brand" data-brand aria-hidden="true"><Brand /></span>
      {v ? <Copy id={id} cls="mono small" text={short} value={v} name={name} icon foot after={closeMenu} />
        : <span id={id} class="mono small">{short}</span>}
    </p>
  );
}
