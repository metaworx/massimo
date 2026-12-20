// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/open.ts
 *
 * Opening a server on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the
 * servers"): a tap on a row opens the server in the app at the address its probe found, a certificate that is not the one
 * trusted asks first (openServer, whose branch for a server with a CA is AP ServerTrust's rule), and the message that says a
 * server does not answer.
 */

import { hasCA, hostOf } from "./addresses";
import { sayUnreachable } from "./fragment";
import { renderServers, shownName } from "./list";
import { loadServers, probeServer } from "./probe";
import { conn, say, serverById } from "./state";
import { askTrust } from "./trust";
import type { Probe, Server } from "./types";

// openServer opens a server in the app at the address its probe found,
// the app asking for the fingerprint first where its rule says so, and
// with opts {signIn: true} at its sign-in card without a prompt
// (docs/app.md, contract version 5), and at hash, My profile's
// `#profile?key=<id>`, with a key marked (contract version 4), or one of the
// six pages of the server's ☰ (`#log`, `#cube`, `#system`, `#maintenance`,
// `#info`, `#me`; AP AppPages v1.4, Block 20); one opening
// at a time, so that a second tap while the prompt shows asks nothing; a
// certificate that is not the one trusted asks first, and a server that
// did not answer is probed again, and said not to answer until a probe
// finds it, or that another server answers there (sayDown; D164-C), which
// opens nothing. A kept login the server refused, or that the phone no
// longer opens, is gone from the list afterwards.
export async function openServer(id: string, opts?: { signIn?: boolean } | null, hash?: string): Promise<void> {
  const s = serverById(id);
  const p: Probe = conn.probes[id] || {};
  if (!s || p.state === "probing") return;
  if (p.state === "lan" || p.state === "remote") {
    if (conn.opening) return;
    const url = p.url! + (hash || "");
    conn.opening = true;
    let unreached = false;
    try {
      if (opts) await conn.bridge!.open(s.id, url, opts);
      else await conn.bridge!.open(s.id, url);
    } catch (e: any) {
      // the app's check of a server with a CA did not reach the address (contract version 11)
      unreached = e.code === "unreached";
      if (!unreached) say(t("connect.openFailed", { name: shownName(s), error: e.message }), { kind: "error" });
      if (s.login) {
        await loadServers();
        renderServers();
      }
    } finally {
      conn.opening = false;
    }
    // as after a page that failed to load: the server is probed again, and said not to answer
    if (unreached) {
      probeServer(serverById(id));
      await sayUnreachable(id);
    }
    return;
  }
  if (p.state === "cert") {
    // a server with a CA, confirmed or learned, gets no certificate question (AP ServerTrust, D39-D): another CA, or a
    // certificate that does not fit it, is an error and nothing else; no sheet, no Trust. The row still shows both
    // certificates as information, and the bridge refuses a trust for it too.
    if (hasCA(s)) {
      say(caNotGoneOn(s, p.url), { kind: "error", server: s.id });
      return;
    }
    const old = p.ca ? s.ca_fingerprint || s.fp : s.fp;
    if (!(await askTrust({ url: p.url, old, fresh: p.ca || p.fingerprint, ca: !!p.ca, from: p.from }))) return;
    try {
      await conn.bridge!.trust(s.id, p.fingerprint!);
    } catch (e: any) {
      if (e.code !== "ca_kept") {
        say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
        return;
      }
      // the app holds a CA of the server that this list did not show yet: the same error, nothing else
      await loadServers();
      renderServers();
      say(caNotGoneOn(serverById(id) || s, p.url), { kind: "error", server: s.id });
      return;
    }
    await loadServers();
    renderServers();
  }
  await probeServer(serverById(id));
  const q: Probe = conn.probes[id] || {};
  if (q.state === "lan" || q.state === "remote" || (q.state === "cert" && p.state !== "cert")) return openServer(id, opts, hash);
  sayDown(s, q);
}

// caNotGoneOn is the error of an address of a server with a CA that shows a certificate the app does not go on with
// (AP ServerTrust, D39-D, D40-A): another CA than the one the user confirmed, or, where the app holds a key nobody
// confirmed, a certificate not proven to be the server's, which a key learned at the public address does not vouch for
// at a LAN address; no question, nothing to trust.
export function caNotGoneOn(s: Server, url: string | undefined): string {
  return t(s.ca_fingerprint ? "connect.caOther" : "connect.caLearned", { address: hostOf(url) });
}

// sayDown says in a message that the server s does not answer at its
// addresses, with the probe q's reason, or that another server answers
// there (AP MobileApp v1.7, D164-C), whose settings say which and take it
// on; the message tied to the server, so that a probe that finds it takes
// it back (say).
export function sayDown(s: Server, q: Probe) {
  const name = shownName(s);
  const text = q.state === "other" ? t("connect.otherAnswers", { name }) : t("connect.unreachable", { name }) + (q.error ? " " + q.error : "");
  say(text, { kind: "error", server: s.id });
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// PERMANENT until connect.js is gone: the tests call or read them by name (D37-A; test_connect.py, test_connect_logic.py).
Object.assign(window, { caNotGoneOn });
// TEMPORARY: the plain rest reads them; each goes once the last section that reads it has moved.
Object.assign(window, { sayDown });
