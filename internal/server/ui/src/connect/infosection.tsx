// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/infosection.tsx
 *
 * The Info section of a server's settings on the apps' connect page as a part (AP AppPages v2.1, Block 27; fillServer,
 * fillAppLink and fillCert of info.ts drew it by hand): the server's version and id under Server, the link that adds the server
 * to another phone, and the Certificate, each fact list the shared KvList (shared/kv.tsx). The section is the settings panel's
 * (settingspanel.tsx); it follows the data it reads, which are signals (AP AppPages v2.2, Block 35), patched in place. A
 * Certificate that is waiting for a probe keeps what was drawn. What the logic does stays in info.ts: the time in the page's
 * language (fmtWhen), the last probe seen (seenProbe) and the link asked of the server (askAppLink).
 */

import type { VNode } from "preact";
import { useRef } from "preact/hooks";
import { Copy } from "../shared/copy";
import { Fingerprint } from "../shared/fingerprint";
import { type Fact, KvList } from "../shared/kv";
import { hasCA, hostOf } from "./addresses";
import { shownPlain } from "./list";
import { askAppLink, fmtWhen, seenProbe } from "./info";
import { versionNote } from "./probe";
import { keyForm } from "./trust";
import { can, conn, serverById } from "./state";
import type { InfoFact, Probe, ProbeCert, ProbeStateName, Server } from "./types";

/** fresh is the server as the list holds it; where it is gone the one the panel kept stands. */
const fresh = (s: Server): Server => serverById(s.id) || s;

/** factList is the shared list's facts of Info's rows: the value a text, the fingerprint itself or a text that copies itself. */
export function factList(rows: InfoFact[]): Fact[] {
  return rows.map((r) => [
    r.name,
    r.fingerprint ? <Fingerprint fp={r.value} cls={r.fingerprint.cls} name={r.fingerprint.name} />
      : r.copy ? <Copy text={r.value} cls={"mono " + r.copy.cls} icon /> : r.value,
    r.mono,
    r.cls,
  ]);
}

/** Facts is a list of facts in an element of its own, as infoFacts of info.ts draws it. */
function Facts({ rows }: { rows: InfoFact[] }) {
  return (
    <div>
      <KvList facts={factList(rows)} />
    </div>
  );
}

/**
 * ServerFacts is the Server of a server's open settings (AP MobileApp v1.7, D163-A): the version the last probe found it at, and
 * its id, the node saved for it (the instance id of /healthz, which the server's Maintenance shows as its node); where it does not
 * answer, the id saved and that the version is unknown until it answers; where
 * another server answers at its addresses (D164-C), a line that says so,
 * the id saved and the id of the one answering, each labelled as the
 * certificate's two fingerprints are, and the version of the one
 * answering. A probe still running keeps what the last one found
 * (seenProbe).
 */
function ServerFacts({ s: kept }: { s: Server }) {
  const s = fresh(kept);
  const p = seenProbe(s);
  const answers = p.state === "lan" || p.state === "remote";
  const other = p.state === "other";
  const plain = shownPlain(s, p); // wherever the row has the badge "http": a phone shows no tooltip
  const note = answers ? versionNote(p) : { old: false, lacks: [] as string[] };
  return serverRows(s, p, answers, other, plain, note);
}

function serverRows(s: Server, p: Probe, answers: boolean, other: boolean, plain: boolean, note: { old: boolean; lacks: string[] }) {
  const none = "—";
  const notPrivate = plain && <p class="server-fact warn-text server-not-private">{t("connect.info.notPrivate")}</p>;
  if (other) {
    return (
      <>
        <p class="server-fact warn-text server-node-other">{t("connect.info.otherAnswers")}</p>
        <Facts rows={[
          { name: t("connect.info.nodeOld"), value: s.node || none, mono: true, cls: "server-node-old" },
          { name: t("connect.info.nodeNew"), value: p.node!, mono: true, cls: "server-node-new" },
          { name: t("connect.info.versionOther"), value: p.version || none, cls: "server-version" },
        ]} />
        {notPrivate}
      </>
    );
  }
  const version = answers ? { value: p.version || none, cls: "server-version" } : { value: t("connect.info.versionUnknown"), cls: "muted server-version" };
  return (
    <>
      <Facts rows={[
        { name: t("connect.info.version"), ...version },
        { name: t("connect.info.node"), value: s.node || none, mono: true, cls: "server-node" },
      ]} />
      {notPrivate}
      {note.old && <p class="server-fact warn-text server-app-old">{t("connect.info.updateApp")}</p>}
      {note.lacks.length > 0 && <p class="server-fact warn-text server-too-old">{t("connect.info.serverTooOld", { features: note.lacks.join(", ") })}</p>}
    </>
  );
}

/**
 * AppLink is the Info section's link that adds the server to
 * another phone (AP ServerTrust, Block 10; contract version 12), there
 * while the app holds a session at a server that answers: a fold, which
 * asks the server for the link and its code as it opens (appLink,
 * GET /api/v1/app-link), and again where it is closed and opened after a
 * failure. A fold of its own for each session and address: the link is
 * asked for that session at that address.
 */
function AppLink({ s: kept }: { s: Server }) {
  const s = fresh(kept);
  const p = seenProbe(s);
  if (!(can("appLink") && s.session && (p.state === "lan" || p.state === "remote"))) return null;
  return <Fold key={JSON.stringify([p.url, s.session])} id={s.id} url={p.url!} />;
}

/** Fold is the link's fold: it asks for the link as it opens, once, until the server has answered (askAppLink). */
function Fold({ id, url }: { id: string; url: string }) {
  const body = useRef<HTMLDivElement>(null);
  const held = useRef(false);
  return (
    <details class="server-app-link-fold" onToggle={async (e) => {
      if (!(e.currentTarget as HTMLDetailsElement).open || held.current) return;
      held.current = true;
      held.current = await askAppLink(body.current!, id, url);
    }}>
      <summary class="connect-sub server-info-head">{t("applink.title")}</summary>
      <div class="server-app-link-body" ref={body} />
    </details>
  );
}

/**
 * Certificate is the Info section's Certificate of a server's open
 * settings (AP MobileApp, D111-A; D163-A, which leaves it as the
 * Certificate section had it), what the certificate's dialog showed, in
 * place (a list of facts): until a probe has answered, that the
 * certificate shows once the server answers; where the certificate changed, the one trusted and
 * the new one; where the server answers over HTTPS, the certificate the
 * probe found at the address in use, its subject, issuer, names, validity
 * and fingerprint, and since when it is trusted: since the user compared
 * its fingerprint (trust), or by the phone, a certificate authority
 * having signed it; where it does not answer, the fingerprint pinned and
 * since when (connect.certPinned), or where none is pinned that the
 * certificate shows once it answers (connect.certWaiting); over plain
 * HTTP, that there is none (connect.certPlain); another server answering
 * at its addresses (D164-C) is none that answers. A probe still running
 * keeps what the last one found.
 */
function Certificate({ s: kept }: { s: Server }) {
  const s = fresh(kept);
  const p = conn.probes[s.id] || {};
  // what was drawn last: a probe still running keeps it
  const last = useRef<VNode | null>(null);
  let st = p.state;
  if (st === undefined || st === "probing") {
    if (last.current) return last.current;
    // the settings open while a probe runs: what the last one found, where it is not lost with it, else waiting
    st = p.was === "offline" || p.was === "other" ? "offline" : "probing";
  }
  last.current = certificate(s, p, st);
  return last.current;
}

function certificate(s: Server, p: Probe, st: ProbeStateName | "probing") {
  const answers = st === "lan" || st === "remote";
  const c = answers ? p.cert : null;
  const plain = (answers && !c) || (!answers && !s.fp && !hasCA(s) && [s.lan, s.remote].filter(Boolean).every((u) => u.startsWith("http:")));
  let kind = c ? "cert" : plain ? "plain" : s.fp ? "pinned" : "waiting";
  if (st === "probing" && kind !== "plain") kind = "waiting"; // plain HTTP alone, nothing pinned: none, whatever the probe finds
  if (st === "cert") kind = "changed";
  return <>{certRows(s, p, c, kind)}</>;
}

function certRows(s: Server, p: Probe, c: ProbeCert | null | undefined, kind: string) {
  if (kind === "changed") {
    // the server shows another certificate than the one trusted: both, the trusted one first
    const row = (name: string, fp: string, cls: string) => ({ name, value: fp, fingerprint: { cls: cls + (keyForm(fp) ? " ca-key" : ""), name: t(cls === "cert-fp-old" ? "connect.fpCopyOld" : "connect.fpCopyNew") } });
    const old = p.ca ? s.ca_fingerprint || s.fp : s.fp;
    return (
      <>
        <p class="server-fact warn-text server-cert-changed">{t("connect.fpChangedTitle")}</p>
        <Facts rows={[...(old ? [row(t("connect.fpOld"), old, "cert-fp-old")] : []), row(t(p.ca ? "connect.fpCA" : "connect.fpNew"), p.ca || p.fingerprint || "", "cert-fp-new")]} />
      </>
    );
  }
  if (kind === "plain") return <p class="muted server-fact server-cert-none">{t("connect.certPlain")}</p>;
  if (kind === "waiting") return <p class="muted server-fact server-cert-none">{t("connect.certWaiting")}</p>;
  const sinceTrusted = () => (s.trusted_at ? t("connect.cert.trustedSince", { when: fmtWhen(s.trusted_at) }) : t("connect.cert.trustedPinned"));
  const fingerprint = (fp: string) => ({ name: t("connect.cert.fingerprint"), value: fp, fingerprint: { cls: "cert-fp", name: t("copy.what", { what: t("connect.cert.fingerprint") }) } });
  // the CA the app pins, else the one the probe saw
  const ca = s.ca_fingerprint || (c && c.ca) || "";
  const caRows: InfoFact[] = ca ? [{ name: t("connect.cert.ca"), value: ca, fingerprint: { cls: "cert-ca ca-key", name: t("connect.fpCopyCA") } }] : [];
  if (kind === "pinned") {
    // the server does not answer: the fingerprint pinned, and since when
    return (
      <div class="server-cert">
        <p class="muted small server-cert-pinned">{t("connect.certPinned")}</p>
        <Facts rows={[...caRows, fingerprint(s.fp), { name: t("connect.cert.trusted"), value: sinceTrusted(), cls: "cert-trusted" }]} />
      </div>
    );
  }
  const none = "—";
  const pinned = (s.fp && s.fp.toUpperCase() === c!.fingerprint.toUpperCase()) || (!!s.ca_fingerprint && c!.ca === s.ca_fingerprint);
  if (c!.ca && c!.ca === ca) {
    if (c!.ca_names.length) caRows.push({ name: t("connect.cert.caNames"), value: c!.ca_names.join(", "), mono: true, cls: "cert-ca-names" });
    if (c!.ca_excluded.length) caRows.push({ name: t("connect.cert.caExcluded"), value: c!.ca_excluded.join(", "), mono: true, cls: "cert-ca-excluded" });
  }
  return (
    <div class="server-cert">
      <p class="cert-address cert-of-probe muted small mono">{hostOf(p.url)}</p>
      <Facts rows={[
        { name: t("connect.cert.subject"), value: c!.subject || none, mono: true, cls: "cert-subject" },
        { name: t("connect.cert.issuer"), value: c!.self_signed ? t("connect.cert.selfSigned") : c!.issuer || none, mono: true, cls: "cert-issuer" },
        { name: t("connect.cert.names"), value: c!.names.length ? c!.names.join(", ") : none, mono: true, cls: "cert-names" },
        { name: t("connect.cert.from"), value: c!.not_before ? fmtWhen(c!.not_before) : none, cls: "cert-from" },
        { name: t("connect.cert.until"), value: c!.not_after ? fmtWhen(c!.not_after) : none, cls: "cert-until" },
        fingerprint(c!.fingerprint),
        ...caRows,
        { name: t("connect.cert.trusted"), value: pinned ? sinceTrusted() : t("connect.cert.trustedSystem"), cls: "cert-trusted" },
      ]} />
    </div>
  );
}

/**
 * InfoSection is the section (AP MobileApp v1.7, D163-A): the server, then its certificate, each under a heading of its own, and
 * the link that adds the server to another phone. hidden is whether another section is shown; the headings are worded as
 * the panel was built (words).
 */
export function InfoSection({ s, id, label, hidden, words }: { s: Server; id: string; label: string; hidden: boolean; words: { server: string; certificate: string } }) {
  return (
    <div class={"server-section server-info" + (hidden ? " hidden" : "")} id={id} data-section="info" role="tabpanel" aria-labelledby={label}>
      <h4 class="caption server-info-head">{words.server}</h4>
      <div class="server-node-facts"><ServerFacts s={s} /></div>
      <h4 class="caption server-info-head">{words.certificate}</h4>
      <div class="server-certificate"><Certificate s={s} /></div>
      <div class="server-app-link"><AppLink s={s} /></div>
    </div>
  );
}
