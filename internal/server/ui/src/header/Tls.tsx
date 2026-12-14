// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/header/Tls.tsx
 *
 * The line under the header about the certificate the server serves, from
 * GET /healthz's tls: while it is the server's own, signed by the box's CA
 * or by itself, to compare the fingerprint
 * the browser shows for it with massimo tls show on the box before
 * signing in, but in the app, which pinned the fingerprint the user
 * compared when the server was added; a warning while it ends within two
 * weeks, or while the server has none yet, computed here so that it
 * speaks the page's language. The page shows no fingerprint: it comes over
 * the very connection in question, and a man in the middle would pass the
 * server's along, or rewrite it. The sign-in dialog's line stays plain
 * (header.js renderTLS).
 */

import type { ComponentChildren } from "preact";
import type { CertStatus } from "../api";
import { Notice } from "../shared/badge";
import { tParts } from "../shared/lang";
import { TlsCommand } from "../shared/tlscommand";
import { cert, pinned } from "./store";
import { useLook } from "../shared/look";

/** tlsTexts are the line's sentences for a certificate, none where all is well; inApp leaves out the comparison the app made. */
function tlsTexts(tls: CertStatus, inApp: boolean): ComponentChildren[] {
  const texts: ComponentChildren[] = [];
  if ((tls.self_signed || tls.ca_fingerprint) && !inApp) texts.push(tParts("header.selfSigned", {}, { command: <TlsCommand /> }));
  const until = Date.parse(tls.not_after || "");
  if (isNaN(until)) {
    if (tls.warning) texts.push(t("header.certMissing"));
  } else {
    const days = Math.floor((until - Date.now()) / 86400000);
    if (days < 0) texts.push(t("header.certExpired"));
    else if (days < 14) texts.push(tn("header.certExpires", days));
  }
  return texts;
}

/** TlsNotice is the line, a shared Notice, kept in its place and hidden where it has nothing to say. */
export function TlsNotice() {
  useLook();
  const texts = cert.value ? tlsTexts(cert.value, pinned.value) : [];
  return (
    <Notice id="tls-notice" role="status" hidden={!texts.length}>
      <span id="tls-notice-text">{texts.flatMap((x, i) => (i ? [" ", x] : [x]))}</span>
    </Notice>
  );
}
