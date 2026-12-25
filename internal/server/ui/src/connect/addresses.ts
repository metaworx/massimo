// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/addresses.ts
 *
 * The apps' connect page's addresses (AP AppPages v2.1, Block 23; moved whole
 * from connect.js's section "addresses"): a server's address made of a URL,
 * the URLs an address typed is probed at, the host to show, and AP
 * ServerTrust's rules of which addresses are plain (plainOutside, plainHTTP,
 * hasCA), moved as they were.
 */

import { DEFAULT_PORT } from "./state";
import type { Server } from "./types";

// parseURL makes a server's address of a URL: http or https, a host, no
// user, no query, ending in /; null for anything else.
export function parseURL(s: string): string | null {
  let u: URL;
  try {
    u = new URL(s);
  } catch (e) {
    return null;
  }
  if ((u.protocol !== "https:" && u.protocol !== "http:") || !u.hostname || u.username || u.password) return null;
  u.search = "";
  u.hash = "";
  if (!u.pathname.endsWith("/")) u.pathname += "/";
  return u.href;
}

// addressURLs are the URLs an address typed is probed at, in the order
// in which the first answer wins (docs/app.md, "How the page uses it"):
// a URL as it is, host:port by HTTPS and then HTTP, a host alone at the
// usual ports and then at serve's.
export function addressURLs(text: string): string[] {
  const s = text.trim();
  if (/^[a-z][a-z0-9+.-]*:\/\//i.test(s)) {
    const u = parseURL(s);
    return u ? [u] : [];
  }
  const m = /^(\[[0-9a-f:.]+\]|[^\s/:?#[\]@]+)(?::(\d{1,5}))?(\/[^\s?#]*)?$/i.exec(s);
  if (!m) return [];
  const at = (scheme: string, port?: string | number) => parseURL(scheme + "://" + m[1] + (port ? ":" + port : "") + (m[3] || "/"));
  const urls = m[2] ? [at("https", m[2]), at("http", m[2])] : [at("https"), at("http"), at("https", DEFAULT_PORT), at("http", DEFAULT_PORT)];
  return [...new Set(urls.filter(Boolean))] as string[];
}

// hostOf is the host and port of an address, for the page to show.
export function hostOf(url: string | undefined): string {
  try {
    return new URL(url!).host;
  } catch (e) {
    return AUTHORITY.exec(url || "")?.[2] ?? (url || "");
  }
}

// AUTHORITY cuts an address that cannot be parsed to its scheme and authority: what follows may be a server's words.
const AUTHORITY = /^(.*?:\/\/)([^/?#]*)/;

// originOf is an address without its path: what a redirect's target names of
// itself before it is confirmed is the server's words.
export function originOf(url: string): string {
  try {
    return new URL(url).origin;
  } catch (e) {
    return AUTHORITY.exec(url)?.[0] ?? url;
  }
}

// movedLine is the sentence that names a redirect's two addresses, "" where none led here and where both are one address,
// only the path changed.
export function movedLine(from: string | undefined, to: string): string {
  if (!from || originOf(from) === originOf(to)) return "";
  return t("connect.fpMoved", { from: originOf(from), address: originOf(to) });
}

// isPrivateHost reports whether a host is on the home network: the
// private IPv4 ranges (RFC 1918), loopback, link-local, IPv6 unique
// local and link-local addresses, a .local name or a name without a dot.
export function isPrivateHost(host: string): boolean {
  const h = String(host).toLowerCase().replace(/^\[|\]$/g, "");
  if (h === "localhost" || h.endsWith(".local") || (!h.includes(".") && !h.includes(":"))) return true;
  const v4 = /^(\d+)\.(\d+)\.\d+\.\d+$/.exec(h);
  if (v4) {
    const a = Number(v4[1]);
    const b = Number(v4[2]);
    return a === 10 || a === 127 || (a === 172 && b >= 16 && b <= 31) || (a === 192 && b === 168) || (a === 169 && b === 254);
  }
  if (h.includes(":")) return h === "::1" || /^f[cd]/.test(h) || /^fe[89ab]/.test(h);
  return false;
}

// plainOutside reports a plain-HTTP address outside the home network,
// where anyone on the way reads the sign-in and can change the page.
export function plainOutside(url: string): boolean {
  try {
    const u = new URL(url);
    return u.protocol === "http:" && !isPrivateHost(u.hostname);
  } catch (e) {
    return false;
  }
}

// plainHTTP reports an address of plain HTTP, the home network's included,
// where the app makes no key and sends none (AP ServerTrust, D26-A, D27-A:
// Kotlin Origins.keyAllowed); an address it cannot read counts as one.
export function plainHTTP(url: string | undefined): boolean {
  try {
    return new URL(url!).protocol !== "https:";
  } catch (e) {
    return true;
  }
}

// hasCA reports a server that has shown a CA, the app holding its key,
// confirmed or learned (AP ServerTrust): never reached over plain HTTP.
export function hasCA(s: Server | null | undefined): boolean {
  return !!(s && (s.ca_fingerprint || s.ca_learned));
}

// serviceURL is the address of a server discovery found.
export function serviceURL(svc: { host?: string; tls?: boolean; port?: number | string }): string | null {
  const host = String(svc.host || "");
  return parseURL((svc.tls ? "https" : "http") + "://" + (host.includes(":") ? "[" + host + "]" : host) + ":" + Number(svc.port) + "/");
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): test_connect_logic.py.
Object.assign(window, { parseURL, addressURLs, hostOf, originOf, isPrivateHost, plainOutside, plainHTTP, hasCA, serviceURL });
