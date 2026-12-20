// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/info.ts
 *
 * A server's Info section on the apps' connect page (AP AppPages v2.1, Block 23; moved whole from connect.js's section "the
 * password asked again (AP MobileApp, D162-A)"): a time in the page's language (fmtWhen), what the last probe found
 * (seenProbe), the Server's version and id (fillServer), the facts' list (infoFacts), the link that adds the server to another
 * phone (fillAppLink, askAppLink, AP ServerTrust's Block 10, contract version 12) and the Certificate (fillCert).
 */

import { hasCA, hostOf, plainHTTP } from "./addresses";
import { versionNote } from "./probe";
import { keyForm } from "./trust";
import { can, conn } from "./state";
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

// fillServer writes the Info section's Server of a server's open settings
// (AP MobileApp v1.7, D163-A): the version the last probe found it at, and
// its id, the node saved for it (the instance id of /healthz, which the
// server's Maintenance shows as its node); where it does not answer, the
// id saved and that the version is unknown until it answers; where
// another server answers at its addresses (D164-C), a line that says so,
// the id saved and the id of the one answering, each labelled as the
// certificate's two fingerprints are, and the version of the one
// answering. Drawn again only where it changed; a probe still running
// keeps what the last one found (seenProbe).
export function fillServer(panel: HTMLElement, s: Server) {
  const box = panel.querySelector<HTMLElement>(".server-node-facts");
  if (!box) return;
  const p = seenProbe(s);
  const answers = p.state === "lan" || p.state === "remote";
  const other = p.state === "other";
  const plain = answers && plainHTTP(p.url);
  const note = answers ? versionNote(p) : { old: false, lacks: [] };
  const key = JSON.stringify([answers ? "answers" : other ? "other" : "down", s.node || "", other ? p.node : "", answers || other ? p.version || "" : "", plain, note]);
  if (box.dataset.key === key) return;
  box.dataset.key = key;
  clear(box);
  const none = "—";
  if (other) {
    box.appendChild(textEl("p", t("connect.info.otherAnswers"), "server-fact warn-text server-node-other"));
    box.appendChild(infoFacts([
      { name: t("connect.info.nodeOld"), value: s.node || none, mono: true, cls: "server-node-old" },
      { name: t("connect.info.nodeNew"), value: p.node!, mono: true, cls: "server-node-new" },
      { name: t("connect.info.versionOther"), value: p.version || none, cls: "server-version" },
    ]));
    return;
  }
  const version = answers ? { value: p.version || none, cls: "server-version" } : { value: t("connect.info.versionUnknown"), cls: "muted server-version" };
  box.appendChild(infoFacts([
    { name: t("connect.info.version"), ...version },
    { name: t("connect.info.node"), value: s.node || none, mono: true, cls: "server-node" },
  ]));
  if (plain) box.appendChild(textEl("p", t("connect.info.notPrivate"), "server-fact warn-text server-not-private"));
  if (note.old) box.appendChild(textEl("p", t("connect.info.updateApp"), "server-fact warn-text server-app-old"));
  if (note.lacks.length) box.appendChild(textEl("p", t("connect.info.serverTooOld", { features: note.lacks.join(", ") }), "server-fact warn-text server-too-old"));
}

// infoFacts returns the shared list of facts (ui/src/connect.tsx, facts) that
// draws Info's rows: each a name and a value, its class on the value, the
// value monospaced with mono, or with fingerprint the certificate's
// fingerprint, which copies itself.
function infoFacts(rows: InfoFact[]): HTMLElement {
  const host = document.createElement("div");
  window.MassimoParts.facts(host, rows);
  return host;
}

// fillAppLink writes the Info section's link that adds the server to
// another phone (AP ServerTrust, Block 10; contract version 12), there
// while the app holds a session at a server that answers: a fold, which
// asks the server for the link and its code as it opens (appLink,
// GET /api/v1/app-link), and again where it is closed and opened after a
// failure. Drawn anew only for another session or address.
export function fillAppLink(panel: HTMLElement, s: Server) {
  const box = panel.querySelector<HTMLElement>(".server-app-link");
  if (!box) return;
  const p = seenProbe(s);
  const url = can("appLink") && s.session && (p.state === "lan" || p.state === "remote") ? p.url : "";
  const key = url ? JSON.stringify([url, s.session]) : "";
  if ((box.dataset.key || "") === key) return;
  box.dataset.key = key;
  clear(box);
  if (!url) return;
  const body = elem("div", "server-app-link-body");
  const fold = elem("details", "server-app-link-fold", textEl("summary", t("applink.title"), "connect-sub server-info-head"), body);
  let held = false;
  fold.addEventListener("toggle", async () => {
    if (!fold.open || held) return;
    held = true;
    held = await askAppLink(body, s.id, url);
  });
  box.appendChild(fold);
}

// askAppLink writes into body the server id's link and its code, asked at
// url, and reports whether the server answered. Both are the server's: the
// link a text, never followed from here, the code shown only where it is a
// PNG's data URL.
async function askAppLink(body: HTMLElement, id: string, url: string): Promise<boolean> {
  const line = (text: string, cls: string) => body.replaceChildren(textEl("p", text, "server-fact " + cls));
  line(t("applink.loading"), "muted");
  let v: AppLinkAnswer | null;
  try {
    v = await conn.bridge!.appLink(id, url);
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

// fillCert writes the Info section's Certificate of a server's open
// settings (AP MobileApp, D111-A; D163-A, which leaves it as the
// Certificate section had it), what the certificate's dialog showed, in
// place (a list of facts, infoFacts): until a probe has answered, that the
// certificate shows once the server answers; where the certificate changed, the one trusted and
// the new one; where the server answers over HTTPS, the certificate the
// probe found at the address in use, its subject, issuer, names, validity
// and fingerprint, and since when it is trusted: since the user compared
// its fingerprint (trust), or by the phone, a certificate authority
// having signed it; where it does not answer, the fingerprint pinned and
// since when (connect.certPinned), or where none is pinned that the
// certificate shows once it answers (connect.certWaiting); over plain
// HTTP, that there is none (connect.certPlain); another server answering
// at its addresses (D164-C) is none that answers. Drawn again only where it
// changed; a probe still running keeps what the last one found.
export function fillCert(panel: HTMLElement, s: Server) {
  const box = panel.querySelector<HTMLElement>(".server-certificate");
  if (!box) return;
  const p = conn.probes[s.id] || {};
  let st = p.state;
  if (st === undefined || st === "probing") {
    if (box.dataset.key) return;
    // the settings open while a probe runs: what the last one found, where it is not lost with it, else waiting
    st = p.was === "offline" || p.was === "other" ? "offline" : "probing";
  }
  const answers = st === "lan" || st === "remote";
  const c = answers ? p.cert : null;
  const plain = (answers && !c) || (!answers && !s.fp && !hasCA(s) && [s.lan, s.remote].filter(Boolean).every((u) => u.startsWith("http:")));
  let kind = c ? "cert" : plain ? "plain" : s.fp ? "pinned" : "waiting";
  if (st === "probing" && kind !== "plain") kind = "waiting"; // plain HTTP alone, nothing pinned: none, whatever the probe finds
  if (st === "cert") kind = "changed";
  const key = JSON.stringify([kind, c, answers ? p.url : "", s.fp || "", s.ca_fingerprint || "", s.trusted_at || "", kind === "changed" ? p.ca || p.fingerprint : ""]);
  if (box.dataset.key === key) return;
  box.dataset.key = key;
  clear(box);
  if (kind === "changed") {
    // the server shows another certificate than the one trusted: both, the trusted one first
    const row = (name: string, fp: string, cls: string) => ({ name, value: fp, fingerprint: { cls: cls + (keyForm(fp) ? " ca-key" : ""), name: t(cls === "cert-fp-old" ? "connect.fpCopyOld" : "connect.fpCopyNew") } });
    box.appendChild(textEl("p", t("connect.fpChangedTitle"), "server-fact warn-text server-cert-changed"));
    const old = p.ca ? s.ca_fingerprint || s.fp : s.fp;
    box.appendChild(infoFacts([...(old ? [row(t("connect.fpOld"), old, "cert-fp-old")] : []), row(t(p.ca ? "connect.fpCA" : "connect.fpNew"), p.ca || p.fingerprint || "", "cert-fp-new")]));
    return;
  }
  if (kind === "plain") {
    box.appendChild(textEl("p", t("connect.certPlain"), "muted server-fact server-cert-none"));
    return;
  }
  if (kind === "waiting") {
    box.appendChild(textEl("p", t("connect.certWaiting"), "muted server-fact server-cert-none"));
    return;
  }
  const sinceTrusted = () => (s.trusted_at ? t("connect.cert.trustedSince", { when: fmtWhen(s.trusted_at) }) : t("connect.cert.trustedPinned"));
  const fingerprint = (fp: string) => ({ name: t("connect.cert.fingerprint"), value: fp, fingerprint: { cls: "cert-fp", name: t("copy.what", { what: t("connect.cert.fingerprint") }) } });
  // the CA the app pins, else the one the probe saw
  const ca = s.ca_fingerprint || (c && c.ca) || "";
  const caRows: InfoFact[] = ca ? [{ name: t("connect.cert.ca"), value: ca, fingerprint: { cls: "cert-ca ca-key", name: t("connect.fpCopyCA") } }] : [];
  const facts = elem("div", "server-cert");
  if (kind === "pinned") {
    // the server does not answer: the fingerprint pinned, and since when
    facts.append(textEl("p", t("connect.certPinned"), "muted small server-cert-pinned"),
      infoFacts([...caRows, fingerprint(s.fp), { name: t("connect.cert.trusted"), value: sinceTrusted(), cls: "cert-trusted" }]));
  } else {
    const none = "—";
    const pinned = (s.fp && s.fp.toUpperCase() === c!.fingerprint.toUpperCase()) || (!!s.ca_fingerprint && c!.ca === s.ca_fingerprint);
    if (c!.ca && c!.ca === ca) {
      if (c!.ca_names.length) caRows.push({ name: t("connect.cert.caNames"), value: c!.ca_names.join(", "), mono: true, cls: "cert-ca-names" });
      if (c!.ca_excluded.length) caRows.push({ name: t("connect.cert.caExcluded"), value: c!.ca_excluded.join(", "), mono: true, cls: "cert-ca-excluded" });
    }
    facts.append(textEl("p", hostOf(p.url), "cert-address cert-of-probe muted small mono"), infoFacts([
      { name: t("connect.cert.subject"), value: c!.subject || none, mono: true, cls: "cert-subject" },
      { name: t("connect.cert.issuer"), value: c!.self_signed ? t("connect.cert.selfSigned") : c!.issuer || none, mono: true, cls: "cert-issuer" },
      { name: t("connect.cert.names"), value: c!.names.length ? c!.names.join(", ") : none, mono: true, cls: "cert-names" },
      { name: t("connect.cert.from"), value: c!.not_before ? fmtWhen(c!.not_before) : none, cls: "cert-from" },
      { name: t("connect.cert.until"), value: c!.not_after ? fmtWhen(c!.not_after) : none, cls: "cert-until" },
      fingerprint(c!.fingerprint),
      ...caRows,
      { name: t("connect.cert.trusted"), value: pinned ? sinceTrusted() : t("connect.cert.trustedSystem"), cls: "cert-trusted" },
    ]));
  }
  box.appendChild(facts);
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// PERMANENT until connect.js is gone: the tests call them by name (D37-A; test_connect_logic.py).
Object.assign(window, { fmtWhen, seenProbe });
