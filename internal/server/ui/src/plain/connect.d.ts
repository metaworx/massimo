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
  /** Whether fp is a CA key's fingerprint (`SHA256:` and base64), not a certificate's. */
  function keyForm(fp: string | undefined): boolean;
  /** Asks the app to look for servers on the LAN. */
  function search(): Promise<void>;
  /** The fingerprint sheet: resolves true where the user trusts the certificate. */
  function askTrust(p: { url?: string; old?: string; fresh?: string; ca?: boolean; from?: string; trusted?: boolean }): Promise<boolean>;
  /** Probes the server again and says in a message that it does not answer, where it still does not. */
  function sayUnreachable(id: string): Promise<void>;
}

export {};
