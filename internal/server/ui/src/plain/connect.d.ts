// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/plain/connect.d.ts
 *
 * TEMPORARY (AP AppPages v2.1, Block 23): the functions of the plain script
 * ui/connect.js that the moved sections of src/connect/ call, at run time and
 * by their bare names, until their own sections have moved. Each entry goes
 * with its section; the file goes with connect.js.
 */


declare global {
  /** Reads again whether the phone has a strong biometric enrolled. */
  function askCan(): Promise<void>;
  /** Notes that a server's settings panel was opened or closed, and tells the app what is open. */
  function panelShown(name: string, on: boolean): void;
  /** Whether fp is a CA key's fingerprint (`SHA256:` and base64), not a certificate's. */
  function keyForm(fp: string | undefined): boolean;
  /** The page shown now: "servers", "add" or "app". */
  function pageNow(): string;
  /** Shows the page chosen and tells the app what is open. */
  function renderPages(): void;
  /** Tells the app whether anything is open that Back closes. */
  function syncBack(): void;
  /** The fingerprint sheet: resolves true where the user trusts the certificate. */
  function askTrust(p: { url?: string; old?: string; fresh?: string; ca?: boolean; from?: string; trusted?: boolean }): Promise<boolean>;
  /** Probes the server again and says in a message that it does not answer, where it still does not. */
  function sayUnreachable(id: string): Promise<void>;
}

export {};
