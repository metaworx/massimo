// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/sysinfo/CaCert.tsx
 *
 * System info's fold of the box's certificate authority (AP ServerTrust,
 * Block 9): the CA certificate's fingerprint, its key's, its end and its
 * name limit, for every role with read, and, where the limit was seen
 * applied (D34-C: Windows, macOS, desktop Linux and Safari on a current
 * iOS), what an installed CA can do, how its fingerprint is checked and
 * the certificate to download (GET /ca.crt). Anywhere else, in the app
 * and behind a reverse proxy it says why no download is offered.
 */

import type { SystemInfo } from "../api";
import { Copy } from "../shared/copy";
import { Fold } from "../shared/fold";
import { webHost } from "../shared/host";
import { KvList, type Fact } from "../shared/kv";
import { tParts } from "../shared/lang";
import { TlsCommand } from "../shared/tlscommand";
import { folds } from "./store";

/** IOS_FROM is the oldest iOS whose Safari is offered the installation: the one the limit was seen applied on; iOS 12 ignored it, and nothing between was tried. */
const IOS_FROM = 27;

/** What this browser's system is, as far as the installation goes. */
type CaSystem = "desktop" | "ios" | "android" | "other";

/**
 * caSystem reads it from what the browser says of itself, "other" where it
 * cannot tell that the limit holds: an older iOS, another browser than
 * Safari there, ChromeOS, and a Linux with a touch screen, which an Android
 * tablet asking for desktop pages is, too.
 */
function caSystem(): CaSystem {
  const ua = navigator.userAgent;
  const touch = navigator.maxTouchPoints || 0;
  const platform = (navigator as Navigator & { userAgentData?: { platform?: string } }).userAgentData?.platform;
  if (/Android/.test(ua) || platform === "Android") return "android";
  // an iPad asking for desktop pages names itself a Mac, with a touch screen
  if (/iPhone|iPad|iPod/.test(ua) || (/Macintosh/.test(ua) && touch > 1)) {
    // Safari's version is iOS's, which its system token no longer says
    const safari = /Version\/(\d+)[\d.]* (?:Mobile\/\S+ )?Safari\//.exec(ua);
    return safari && Number(safari[1]) >= IOS_FROM ? "ios" : "other";
  }
  if (/Windows NT|Macintosh/.test(ua)) return "desktop";
  return /X11;[^)]*Linux/.test(ua) && touch <= 1 ? "desktop" : "other";
}

/** Offer is what follows the facts: the warning, the check and the download, or why there is none here. */
function Offer({ download }: { download: boolean }) {
  if (webHost().inApp()) return <p id="ca-app" class="small">{t("sysinfo.caApp")}</p>;
  const system = caSystem();
  if (system === "android") return <p id="ca-android" class="notice small" role="note">{t("sysinfo.caAndroid")}</p>;
  if (system === "other") return <p id="ca-not-here" class="small">{t("sysinfo.caNotHere")}</p>;
  if (!download) return <p id="ca-proxied" class="small">{t("sysinfo.caProxied")}</p>;
  return (
    <>
      <p id="ca-can" class="notice small" role="note">{t("sysinfo.caCan")}</p>
      <p id="ca-check" class="small">{tParts("sysinfo.caCheck", { document: "docs/ca.md" }, { command: <TlsCommand /> })}</p>
      {/* a plain link: with the download attribute iOS keeps a file and offers no installation */}
      <p class="small"><a id="ca-download" href="ca.crt">{t("sysinfo.caDownload")}</a></p>
      {system === "ios" && <p id="ca-ios" class="small">{t("sysinfo.caIos")}</p>}
      {/* a desktop Firefox takes the certificate's type itself, so there is no file to check first */}
      {system === "desktop" && /Firefox\//.test(navigator.userAgent) && <p id="ca-firefox" class="small">{t("sysinfo.caFirefox")}</p>}
      <p class="muted small">{t("sysinfo.caDoc", { document: "docs/ca.md" })}</p>
    </>
  );
}

/** CaBody is the fold's body. */
function CaBody({ ca }: { ca: NonNullable<SystemInfo["ca"]> }) {
  const until = Date.parse(ca.not_after);
  const print = (id: string, text: string) => <Copy id={id} text={text} icon />;
  const facts: (Fact | false)[] = [
    [t("sysinfo.caFingerprint"), print("ca-fingerprint", ca.fingerprint), true],
    [t("sysinfo.caKeyFingerprint"), print("ca-key-fingerprint", ca.key_fingerprint), true],
    [t("sysinfo.caExpires"), isNaN(until) ? "–" : fmtInstant(new Date(until))],
    [t("sysinfo.caNames"), ca.names.join(", "), true],
    !!ca.not_below?.length && [t("sysinfo.caNotBelow"), ca.not_below.join(", "), true],
    [t("sysinfo.caAddresses"), ca.addresses.join(", "), true],
  ];
  return (
    <>
      <p class="muted small">{t("sysinfo.caIntro")}</p>
      <KvList facts={facts.filter((f): f is Fact => !!f)} />
      <Offer download={ca.download} />
    </>
  );
}

/** CaFold is System info's fold of the box's CA; nothing on a server without one. */
export function CaFold({ ca }: { ca: SystemInfo["ca"] }) {
  if (!ca) return null;
  return (
    <Fold id="ca-info" cls="sys-sub" open={folds.ca} onToggle={(open) => {
      folds.ca = open;
    }} summary={<span>{t("sysinfo.caTitle")}</span>}>
      {folds.ca && <CaBody ca={ca} />}
    </Fold>
  );
}
