// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/trust.ts
 *
 * The apps' connect page's fingerprint sheet (AP AppPages v2.1, Block 23; moved whole from connect.js's section "adding a
 * server"): whether a fingerprint is a CA key's (keyForm) and the question whether to trust a certificate (askTrust),
 * which the sheet part draws and answers (src/connect/sheets.tsx, Block 25; it drew the sheet itself before), at its turn in
 * the sheets' queue (queue.ts, AP AppPages v2.2, Block 33).
 */

import { hostOf, originOf } from "./addresses";
import { inSheets } from "./queue";
import { showTrust } from "./sheets";
import type { TrustSheet } from "./types";

// keyForm reports whether fp is a CA key's fingerprint, `SHA256:` and
// base64, as `massimo tls show` writes it, and not a certificate's, hex
// pairs between colons.
export function keyForm(fp: string | undefined): boolean {
  return !!fp && fp.split(":").length === 2;
}

// askTrust shows the fingerprint sheet for the server at url and
// resolves true when the user trusts the certificate: fresh, the
// server's, for the first time, or in place of old, the one trusted
// until now, whose change it warns of. With ca, fresh is the fingerprint
// of the key of the box's CA that signed the certificate, which is what
// the app then pins; from is the address a redirect led here from, which
// the sheet names beside url; with trusted, a redirect's target whose
// certificate the phone trusts, where the question is the address. While
// it shows, Back closes it as Cancel does (syncBack, closeTop). A sheet that
// is asked while another is asked or open waits its turn (inSheets).
export function askTrust(ask: TrustSheet): Promise<boolean> {
  return inSheets("fp-dialog", () => trustSheet(ask));
}

// trustSheet draws and shows askTrust's sheet, at its turn in the queue.
function trustSheet({ url, old, fresh, ca, from, trusted }: TrustSheet): Promise<boolean> {
  const params = { address: hostOf(url) };
  const text = trusted ? "connect.movedText" : old ? (ca ? "connect.fpCaChangedText" : "connect.fpChangedText") : ca ? "connect.fpCaText" : "connect.fpText";
  const moved = from ? t("connect.fpMoved", { from: originOf(from), address: originOf(url!) }) + " " : "";
  // the sheet draws it and resolves true at Trust (sheets.tsx; Back closes it as Cancel does)
  return showTrust({
    title: old ? t("connect.fpChangedTitle") : trusted ? t("connect.movedTitle") : t("connect.fpTitle"),
    text: moved + t(text, params),
    ca: !!ca,
    old,
    fresh,
  });
}

// The names the tests read by name stay on window (AP AppPages v2.1, Block 23; D37-A): test_connect_logic.py.
Object.assign(window, { keyForm });
