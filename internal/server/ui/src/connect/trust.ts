// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/trust.ts
 *
 * The apps' connect page's fingerprint sheet (AP AppPages v2.1, Block 23; moved whole from connect.js's section "adding a
 * server"): a fingerprint broken only after a colon (keyForm, showFingerprint), copied by its icon (fingerprintCopy,
 * fingerprintName, initFingerprintSheet, nameFingerprintSheet) and the question whether to trust a certificate (askTrust).
 */

import { syncBack } from "./back";
import { hostOf } from "./addresses";
import { $ } from "./state";
import type { TrustSheet } from "./types";

// keyForm reports whether fp is a CA key's fingerprint, `SHA256:` and
// base64, as `massimo tls show` writes it, and not a certificate's, hex
// pairs between colons.
export function keyForm(fp: string | undefined): boolean {
  return !!fp && fp.split(":").length === 2;
}

// showFingerprint writes a fingerprint into an element so that a line
// breaks only after one of its colons, never inside a pair of digits,
// and a copy of it is the fingerprint as it is.
export function showFingerprint(el: HTMLElement, fp: string | undefined) {
  clear(el);
  el.classList.toggle("ca-key", keyForm(fp));
  const parts = (fp || "").split(":");
  parts.forEach((part, i) => {
    el.append(i < parts.length - 1 ? part + ":" : part);
    if (i < parts.length - 1) el.appendChild(document.createElement("wbr"));
  });
}

// fingerprintCopy makes the fingerprint shown in el copy what get()
// returns, the colon form, on a tap as the sign-in card's does (its text
// stays the bare fingerprint, its breaks in it), and returns its copy
// icon. The icon is named name; the fingerprint keeps its own text as its
// accessible name, which a user compares before trusting it, and has name
// as its tooltip only (fingerprintName).
export function fingerprintCopy(el: HTMLElement, get: () => string, name: string) {
  copyable(el, get, name);
  fingerprintName(el, name);
  return copyIcon(get, name);
}

// fingerprintName gives the fingerprint el the tooltip name, without an
// aria-label, which would replace its text as its accessible name.
export function fingerprintName(el: HTMLElement, name: string) {
  el.removeAttribute("aria-label");
  el.title = name;
}

// The fingerprints the sheet shows now, which its copy icons (the markup's)
// copy.
const fpSheetCopy = { old: "", fresh: "" };

// initFingerprintSheet puts a copy icon beside each fingerprint of the
// sheet, the markup's boxes (.copy-pair), once; they copy the fingerprints
// askTrust has set (fpSheetCopy).
export function initFingerprintSheet() {
  $("fp-old").after(fingerprintCopy($("fp-old"), () => fpSheetCopy.old, ""));
  $("fp-new").after(fingerprintCopy($("fp-new"), () => fpSheetCopy.fresh, ""));
  nameFingerprintSheet();
}

// nameFingerprintSheet names the sheet's fingerprints and their icons in
// the page's language of the time.
function nameFingerprintSheet() {
  // the new one is the certificate's, or the CA key's, as its label says (askTrust)
  const fresh = $("fp-new-ca").classList.contains("hidden") ? "connect.fpCopyNew" : "connect.fpCopyCA";
  for (const [id, key] of [["fp-old", "connect.fpCopyOld"], ["fp-new", fresh]]) {
    fingerprintName($(id), t(key));
    copyLabel($(id).nextElementSibling as HTMLElement | null, t(key));
  }
}

// askTrust shows the fingerprint sheet for the server at url and
// resolves true when the user trusts the certificate: fresh, the
// server's, for the first time, or in place of old, the one trusted
// until now, whose change it warns of. With ca, fresh is the fingerprint
// of the key of the box's CA that signed the certificate, which is what
// the app then pins; from is the address a redirect led here from, which
// the sheet names beside url; with trusted, a redirect's target whose
// certificate the phone trusts, where the question is the address. While
// it shows, Back closes it as Cancel does (syncBack, closeTop).
export function askTrust({ url, old, fresh, ca, from, trusted }: TrustSheet): Promise<boolean> {
  const dlg = $<HTMLDialogElement>("fp-dialog");
  const params = { address: hostOf(url) };
  $("fp-title").textContent = old ? t("connect.fpChangedTitle") : trusted ? t("connect.movedTitle") : t("connect.fpTitle");
  const text = trusted ? "connect.movedText" : old ? (ca ? "connect.fpCaChangedText" : "connect.fpChangedText") : ca ? "connect.fpCaText" : "connect.fpText";
  const moved = from ? t("connect.fpMoved", { from, address: url! }) + " " : "";
  $("fp-text").textContent = moved + t(text, params);
  // the label of the two that the sheet holds, each translated with the page
  $("fp-new-cert").classList.toggle("hidden", !!ca);
  $("fp-new-ca").classList.toggle("hidden", !ca);
  // the command on the box is code and copies itself, inside the sentence (AP MobileApp, D194-D)
  $("fp-compare").replaceChildren(...tNodes(ca ? "connect.fpCaCompare" : "connect.fpCompare", { command: copyEl("massimo tls show", { icon: true, cls: "mono tls-command" }) }));
  $("fp-old-row").classList.toggle("hidden", !old);
  showFingerprint($("fp-old"), old);
  showFingerprint($("fp-new"), fresh);
  fpSheetCopy.old = old!;
  fpSheetCopy.fresh = fresh!;
  nameFingerprintSheet();
  dlg.classList.toggle("fp-changed", !!old);
  return new Promise((resolve) => {
    let trusted = false;
    $("fp-trust").onclick = () => {
      trusted = true;
      dlg.close();
    };
    $("fp-cancel").onclick = () => dlg.close();
    dlg.onclose = () => {
      $("fp-trust").onclick = null;
      $("fp-cancel").onclick = null;
      dlg.onclose = null;
      resolve(trusted);
      syncBack();
    };
    dlg.showModal();
    $("fp-cancel").focus();
    syncBack(); // Back closes the sheet as its Cancel does (closeTop)
  });
}

// The names the plain rest of connect.js reads, on window (AP AppPages v2.1, Block 23).
// TEMPORARY: each goes once the last section that reads it has moved, with connect.js.
Object.assign(window, { initFingerprintSheet });
// PERMANENT: the tests call it by its name (D37-A; test_connect_logic.py).
Object.assign(window, { keyForm });
