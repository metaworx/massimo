// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/info.ts
 *
 * What a server's Info section on the apps' connect page asks of the logic (AP AppPages v2.1, Block 23; moved whole from
 * connect.js's section "the password asked again (AP MobileApp, D162-A)"): a time in the page's language (fmtWhen), what the last
 * probe found (seenProbe), the facts' list (infoFacts) and the link that adds the server to another phone, asked of the server
 * (askAppLink, AP ServerTrust's Block 10, contract version 12). The section is a part since Block 27 (infosection.tsx), which
 * draws the Server, the link's fold and the Certificate (fillServer, fillAppLink and fillCert drew them).
 */

import { conn } from "./state";
import type { AppLinkAnswer, InfoFact, Probe, Server } from "./types";

// fmtWhen is a time the app gives (RFC 3339) as a day and the time of
// day in the page's language. Anything else stays as it is.
export function fmtWhen(iso: string | undefined): string {
  const d = new Date(iso!);
  return isNaN(d as unknown as number) ? String(iso || "") : new Intl.DateTimeFormat(i18n.lang, { dateStyle: "medium", timeStyle: "short" }).format(d);
}

// seenProbe is what the last probe that has finished found of the server
// s, kept while a newer one runs (probeServer); another server's answer
// whose node s has taken on since (takeOn) is its own, until the next
// probe says.
export function seenProbe(s: Server): Probe {
  const p = conn.probes[s.id] || {};
  const q = (p.state === "probing" ? p.last : p) || {};
  if (q.state === "other" && q.node === s.node) return Object.assign({}, q, { state: q.url === s.lan ? "lan" : "remote" });
  return q;
}

// infoFacts returns the shared list of facts (ui/src/connect.tsx, facts) that
// draws Info's rows: each a name and a value, its class on the value, the
// value monospaced with mono, or with fingerprint the certificate's
// fingerprint, which copies itself.
export function infoFacts(rows: InfoFact[]): HTMLElement {
  const host = document.createElement("div");
  window.MassimoParts.facts(host, rows);
  return host;
}

// askAppLink writes into body the server id's link and its code, asked at
// url, and reports whether the server answered. Both are the server's: the
// link a text, never followed from here, the code shown only where it is a
// PNG's data URL.
export async function askAppLink(body: HTMLElement, id: string, url: string): Promise<boolean> {
  const line = (text: string, cls: string) => body.replaceChildren(textEl("p", text, "server-fact " + cls));
  line(t("applink.loading"), "muted");
  let v: AppLinkAnswer | null;
  try {
    v = await conn.bridge!.appLink!(id, url);
  } catch (e: any) {
    line(t("applink.failed", { error: e.message }), "warn-text");
    return false;
  }
  // none without a session, which ended since the fold was drawn
  if (!v) {
    line(t("applink.signIn"), "muted");
    return false;
  }
  if (v.unsupported) {
    line(t("applink.unsupported"), "muted");
    return true;
  }
  if (!v.link) {
    line(t("applink.none"), "muted");
    return true;
  }
  const code = elem("img", "app-link-qr");
  code.alt = t("applink.qrAlt");
  if (String(v.qr).startsWith("data:image/png;base64,")) code.src = v.qr!;
  body.replaceChildren(textEl("p", t("applink.intro"), "server-fact"), code,
    infoFacts([{ name: t("applink.link"), value: v.link, copy: { cls: "app-link-text" } }]));
  return true;
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): test_connect_logic.py.
Object.assign(window, { fmtWhen, seenProbe });
