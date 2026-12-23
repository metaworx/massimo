// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/remove.ts
 *
 * Removing a server on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the password
 * asked again (AP MobileApp, D162-A)"): the question asked in the shared box from the row's ⋯ (askRemove), and the removal
 * with what it says of the keys and sessions left (removeServer).
 */

import { hostOf } from "./addresses";
import { failed } from "./failures";
import { renderServers } from "./list";
import { keysLeft, MAX_KEY_ID, sessionsLeft } from "./login";
import { loadServers, probeServer } from "./probe";
import { settingsClosed } from "./settings";
import type { ServerHeadHandle } from "./serverhead";
import { conn, say, serverById, takeBack } from "./state";
import type { RemoveAnswer } from "./types";

// askRemove asks, in the shared box, a warning, floating from the row's ⋯
// (AP AppPages v1.2, Block 12, D23-A), whether to remove a server, and
// removes it (removeServer) on Yes, the ⋯ turning meanwhile. The question
// says what Remove does: the server leaves the list, and where it answers
// the app is signed out there, the kept login's key revoked first where
// one is kept; it warns of a key or a session left.
export function askRemove(id: string, menu: ServerHeadHandle) {
  const s = serverById(id);
  if (!s) return;
  const left = keysLeft(s).filter((k) => k.refused !== true);
  const refused = keysLeft(s).filter((k) => k.refused === true);
  const unended = sessionsLeft(s);
  let question = s.login ? t("connect.removeQuestionLogin", { name: s.name }) : t("connect.removeQuestion", { name: s.name });
  if (left.length) question += " " + tn("connect.removeKeysLeft", left.length, { ids: left.map((k) => k.id).join(", ") });
  if (refused.length) question += " " + tn("connect.removeKeysRefused", refused.length, { ids: refused.map((k) => k.id).join(", "), name: s.name }); // D142-A
  if (unended.length) question += " " + tn("connect.removeSessionsLeft", unended.length, { ids: unended.map((x) => x.id).join(", ") });
  window.MassimoParts.confirm(menu.button()!, { kind: "warning", text: question, yes: t("connect.remove"), onYes: () => menu.run(() => removeServer(id)) });
}

// removeServer forgets a server, its certificate, its session and its
// kept login, the login forgotten first as Forget login does, else the session
// signed out, at the address the probe chose (remove, contract version 5),
// and says so in the toast: the login's key revoked, the ids of the phone's
// keys and sessions still valid there, whether their revoke codes end them
// the next time the app reaches the server (`pending`, contract version 6),
// and a key listed at the server alone, to revoke under My profile. An
// error is said in a toast naming the server, the list read again for what
// the app did before it. The row's ⋯ hands the focus on as the row goes (serverhead.tsx).
async function removeServer(id: string) {
  const s = serverById(id);
  const p = conn.probes[id] || {};
  const url = p.state === "lan" || p.state === "remote" ? p.send : "";
  let res: RemoveAnswer;
  try {
    res = await conn.bridge!.remove(id, url!);
  } catch (e: any) {
    failed(null, s, "remove", null, "connect.removeFailedOf", e.message); // no line: the ⋯'s toast names the server
    await loadServers();
    renderServers();
    probeServer(serverById(id)); // the server stays, perhaps gone since the last probe (D108-A)
    return;
  }
  conn.servers = conn.servers.filter((x) => x.id !== id);
  const { [id]: _gone, ...rest } = conn.probes;
  conn.probes = rest;
  takeBack(id); // what said it does not answer goes with it
  if (conn.open === id) settingsClosed(); // another server's settings may be open: the ⋯ removes any
  renderServers();
  const name = s ? s.name || hostOf(s.lan || s.remote) : "";
  const ids = (list: unknown) => (Array.isArray(list) ? list.filter((k) => Number.isInteger(k) && k > 0 && k <= MAX_KEY_ID) : []);
  const keys = ids(res && res.keys);
  const refused = ids(res && res.refused); // the keys the server refused (D139-A, D142-A)
  const unended = ids(res && res.sessions);
  let text = res && res.revoked === true ? t("connect.removedRevoked", { name }) : t("connect.removed", { name });
  if (keys.length) text += " " + tn("connect.removedKeys", keys.length, { ids: keys.join(", ") });
  if (refused.length) text += " " + tn("connect.removedKeysRefused", refused.length, { ids: refused.join(", "), name }); // D142-A
  if (unended.length) text += " " + tn("connect.removedSessions", unended.length, { ids: unended.join(", ") });
  if (res && res.pending === true) text += " " + t("connect.removedPending");
  if (res && res.local === true) text += " " + t("connect.removedKeyListed");
  if (res && res.refusedUnknown === true) text += " " + t("connect.removedKeyRefusedUnknown", { name }); // D142-A
  // a key or a session refused or listed there is the user's to act on; where the app ends what is left later by itself
  // (pending, whose keys and sessions the answer lists too), the message only says so
  const listed = refused.length || (res && (res.local === true || res.refusedUnknown === true));
  const waits = !listed && res && res.pending === true;
  say(text, { kind: waits ? "info" : listed || keys.length || unended.length ? "warning" : "success" });
}


