// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/link.ts
 *
 * The link that adds a server on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the
 * link that adds a server (contract version 12)"): the question what a link names (askLink), the server of a link added after
 * it, by AP ServerTrust's rules (addLink), and the links an intent carried, asked about one after the other (takeLinks).
 * An invitation's link with a code, or an empty one for a code that comes another way (AP Apartments v1.6, Block 16,
 * D70-A), has no password sheet: after the proof the last question alone is asked. A link with the name alone is a
 * guest's who signs in already, and gets the sheet as any link does, the name filled in. The server, new or saved
 * already, is opened at the link's `#invite=…&user=…` or `#user=…`.
 */

import { hostOf, isPrivateHost, plainHTTP } from "./addresses";
import { saveNew, takes } from "./add";
import { loopbackOf, openOwn } from "./core";
import { savedAt, shownName } from "./list";
import { probed } from "./login";
import { askSheet } from "./move";
import { openServer } from "./open";
import { showPage } from "./pages";
import { inSheets } from "./queue";
import { probeServer } from "./probe";
import { showLink } from "./sheets";
import { conn, say, serverById } from "./state";
import { askSignIn, isBarred } from "./signin";
import type { LinkData, ProbeResult, Server } from "./types";

// askLink shows the server a link names, its name and addresses as the
// link gives them, and resolves true when the user adds it; Back closes it
// as Cancel does (syncBack, closeTop). A link that comes while another sheet
// is asked or open waits its turn (inSheets). With skip, a function that
// finds the link's server saved at its turn, the sheet is not shown, and the
// answer is null; turn is called at the turn, before the sheet is drawn.
export function askLink(link: LinkData, { skip, turn }: { skip?: () => unknown; turn?: () => void } = {}): Promise<boolean | null> {
  return inSheets<boolean | null>("link-dialog", () => {
    if (turn) turn();
    return skip && skip() ? Promise.resolve(null) : linkSheet(link);
  });
}

// linkSheet draws and shows askLink's sheet, at its turn in the queue.
function linkSheet(link: LinkData): Promise<boolean> {
  // a link without addresses fails here, before anything is shown, and the ask with it
  return showLink({ name: link.name || hostOf(link.addresses[0]), addresses: link.addresses.slice(), user: link.user });
}

// addLink adds the server of a link, after asking (AP ServerTrust, "The
// link and its code"). A link of a node the list has changes nothing of the
// saved server and sends nothing. A link never reaches Add, and it adds
// nothing but where its `ca` is proven (AP AppPages v2.2, Block 31, D55-A):
// at an address that answers with the link's node either a box CA of the
// link's fingerprint signed the certificate shown, or, where the phone
// trusts that one, the key of the address's signed answer is the link's
// (linkKey, which the app keeps for the save). A plain address proves
// nothing and is never saved (D57-A). The server is saved over such
// addresses first, then over the link's others, which the pinned key alone
// can answer at. A link without `ca`, and one not proven, is refused, one
// whose address shows another CA key said so, and one with no address that
// answers said not to answer. It resolves whether the server was added.
// turn, where given, is called as the link's turn comes: at its sheet's turn
// in the queue, or at once where no sheet is asked (takeLinks shows the first
// page then, AP AppPages v2.2, Block 33). A link that waited behind another
// asks again whether its node is in the list now. A link of the phone's own
// server adds nothing from it: it asks to open that server (openOwn), judged
// by the link first and again by what its addresses answer, before any
// password; an invitation asks its own question there and opens the server at its fragment (openOwn).
//
// An invitation is proven the same way. One with a code, empty or not (D70-A:
// the guest has no password yet), is then asked the last question alone, "only
// the link says it is yours", in place of the password sheet; one with the name
// alone asks the sheet, the name filled in, so that a stranger's page is not
// opened to ask for the password. The server saved by the question is opened at
// the invitation's fragment.
// A saved server is opened at it at its own address, after a question of
// its own, never without a tap: not where it is reached without encryption
// alone, and not where the link names another CA key than the one the app
// holds, confirmed (here) or learned (the app's open). It resolves whether
// the server was added or opened.
export async function addLink(link: LinkData, turn?: () => void): Promise<boolean> {
  const refused = (key: string, address?: string) => {
    say(t(key, address ? { address: hostOf(address) } : undefined), { kind: "error" });
    return false;
  };
  if (link.error) {
    if (turn) turn();
    return refused(link.error === "newer" ? "connect.link.newer" : "connect.link.none");
  }
  const invited = !!link.user;
  const followed = !!turn; // takeLinks alone gives a turn
  const invitation = invited ? { user: link.user!, forget: () => forget(link), open: (s: Server) => openInvited(link, s) } : undefined;
  const opened = await openOwn([link], { turn, followed, invitation });
  if (opened !== null) return opened;
  const known = () => conn.servers.find((s) => s.node === link.node);
  // a saved server changes nothing: an invitation opens it, any other link says that it is there
  const saved = async () => {
    const s = known()!;
    if (!invited) {
      say(t("connect.knownNotChanged", { name: shownName(s), address: savedAt(s) }), { kind: "error" });
      return false;
    }
    const no = (key: string) => {
      forget(link);
      say(t(key, { name: shownName(s) }), { kind: "error" });
      return false;
    };
    // a code made by a server with another key is not sent to this one; a learned key the app compares itself (open)
    if (link.ca && s.ca_fingerprint && link.ca !== s.ca_fingerprint) return no("connect.invite.caOther");
    // nor over plain HTTP, where neither the address nor the session is proven (docs/app.md, "Over plain HTTP")
    if ([s.lan, s.remote].filter(Boolean).every(plainHTTP)) return no("connect.invite.plain");
    const what = { text: t("connect.invite.open", { name: shownName(s), user: link.user! }), yes: t("connect.invite.yes"), no: t("action.cancel") };
    if ((await inSheets("move-dialog", () => askSheet(what))) !== "yes") {
      forget(link);
      return false;
    }
    return openInvited(link, s);
  };
  if (known()) {
    if (turn) turn();
    return saved();
  }
  if (!link.ca) {
    if (turn) turn();
    return refused("connect.link.unshown");
  }
  const asked = await askLink(link, { skip: known, turn });
  if (asked === null) return saved();
  if (!asked) return false;
  // the sheet that was open before this one may have added the same server, its save still on its way as this one opened
  if (known()) return saved();
  let results: ProbeResult[];
  try {
    results = (await conn.bridge!.probe(link.addresses, "")) || [];
  } catch (e) {
    return refused("connect.noAnswer", link.addresses[0]);
  }
  // again, now that the addresses were asked: the phone's own server may have started while the question was open
  const own = await openOwn([link, ...results], { followed, invitation });
  if (own !== null) return own;
  const proven = await provenAt(link, results);
  if (!proven.at.length) {
    if (proven.other) return refused("connect.link.caOther", proven.other);
    return proven.answered ? refused("connect.link.unshown") : refused("connect.noAnswer", link.addresses[0]);
  }
  const urls = { lan: "", remote: "" };
  // the proven addresses first, then the link's others, plain ones left out
  for (const u of [...proven.at, ...link.addresses.filter((a) => !plainHTTP(a))]) {
    const where = isPrivateHost(new URL(u).hostname) ? "lan" : "remote";
    urls[where] = urls[where] || u;
  }
  // the password confirms it over the proven address; "I sign in another way" pins it as the link says, after its sentence.
  // An invitation with a code has no password yet (D70-A): the sentence alone, but not for a link whose server is barred
  const newcomer = invited && link.invite !== undefined;
  let another = "";
  if (!newcomer) {
    const got = await askSignIn({ url: proven.at[0]!, node: link.node!, ca: link.ca, name: link.name || "", addresses: link.addresses, link: true, user: link.user });
    if (typeof got !== "object") return got === true;
    another = got.another;
  } else if (isBarred({ node: link.node!, ca: link.ca })) return refused("connect.link.unshown");
  const said = newcomer ? t("connect.invite.linkOnly") : (another ? another + " " : "") + t("connect.signin.linkOnly");
  const only = { text: said, yes: t("connect.link.add"), no: t("action.cancel") };
  if ((await inSheets("move-dialog", () => askSheet(only))) !== "yes") {
    forget(link);
    return false;
  }
  // another link of the server may have been judged while this question waited
  if (isBarred({ node: link.node!, ca: link.ca })) return refused("connect.link.unshown");
  // a box CA is pinned with the certificate it signed; else the key linkKey proved goes with the save
  const added = await saveNew({ name: link.name, url: proven.at[0]!, node: link.node, fp: proven.fp, linkCa: proven.fp ? "" : link.ca, keep: true, urls });
  if (!added || !invited) return added;
  const s = known();
  // saved and opened: the server counts as added whether or not it opened
  if (s) await openInvited(link, s);
  return added;
}

// openInvited opens the saved server s at the invitation's fragment, at the
// address its probe finds, a probe under way waited for; openServer says
// where it does not open it. The app is given the link's CA key to compare
// with the one it holds, confirmed or learned. The code is taken out of the
// link, so that the page keeps it no longer than the opening, and it is
// stored and said nowhere. It resolves whether the server was opened.
async function openInvited(link: LinkData, s: Server): Promise<boolean> {
  // in the form it came: no invite, an empty one or the code
  const invite = link.invite === undefined ? "" : "invite=" + encodeURIComponent(link.invite) + "&";
  const hash = "#" + invite + "user=" + encodeURIComponent(link.user!);
  const ca = link.ca || "";
  forget(link);
  showPage(null);
  await probed(s.id);
  if (conn.probes[s.id]?.state === "probing") await probeServer(serverById(s.id));
  const now = serverById(s.id);
  return openServer(s.id, ca ? { ca } : null, hash, now ? loopbackOf(now) : "");
}

// forget takes an invitation out of its link.
function forget(link: LinkData) {
  delete link.invite;
  delete link.user;
}

// provenAt is where the link's `ca` is proven among the addresses probed (at,
// in their order, each the address a redirect that moved for good leads to),
// with the fingerprint of the certificate the box CA signed (fp) where one
// did; other is an address that shows another CA key, answered says that any
// address answered.
async function provenAt(link: LinkData, results: ProbeResult[]): Promise<{ at: string[]; fp: string; other: string; answered: boolean }> {
  const found = { at: [] as string[], fp: "", other: "", answered: false };
  for (const r of results) {
    if (!r || !(r.ok || (r.trusted === false && r.fingerprint))) continue;
    found.answered = true;
    let answer = r;
    if (!r.ok) {
      if (r.ca && r.ca !== link.ca) found.other = found.other || r.url!;
      if (r.ca !== link.ca) continue;
      [answer] = (await conn.bridge!.probe([r.url!], r.fingerprint!).catch(() => [])) || [];
    }
    if (!answer || !answer.ok || answer.node !== link.node || (answer.moved_to && !takes(answer))) continue;
    const url = takes(answer) ? answer.moved_to! : answer.url || r.url!;
    if (plainHTTP(url)) continue;
    if (r.ok) {
      // the phone trusts the certificate: the link's `ca` is compared with the key the address proves
      const key = conn.bridge!.linkKey ? await conn.bridge!.linkKey(url, link.node!, link.ca!).catch(() => null) : null;
      if (key && !key.match) found.other = found.other || url;
      if (!key || !key.match) continue;
    } else {
      found.fp = found.fp || r.fingerprint!;
    }
    found.at.push(url);
  }
  return found;
}

// takeLinks asks about the link an intent carried, and about those that
// arrive meanwhile, one after the other. One whose event comes while the
// app's answer that none waits is still on its way is asked for again.
export async function takeLinks() {
  if (!conn.bridge!.takeLink) return;
  conn.linkWaits = true;
  if (conn.linking) return; // the loop under way sees linkWaits
  conn.linking = true;
  try {
    while (conn.linkWaits) {
      conn.linkWaits = false;
      const link = await conn.bridge!.takeLink();
      if (!link) continue;
      await addLink(link, () => showPage(null));
      conn.linkWaits = true; // the app keeps one link: another may have come
    }
  } catch (e: any) {
    say(t("connect.saveFailed", { error: e.message }), { kind: "error" });
  } finally {
    conn.linking = false;
  }
}
