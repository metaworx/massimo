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

import type { ServerHeadHandle } from "../connect/serverhead";
import type { Probe, Server } from "../connect/types";

declare global {
  /** Signs the session of a server out; btn and msg are the element that asked and its message line, null for none. */
  function signOut(id: string, btn: HTMLElement | null, msg: HTMLElement | null): Promise<void>;
  /** Forgets a server's kept login; menu is the row's head where the ⋯ asked. */
  function turnOff(id: string, btn: HTMLElement | null, msg: HTMLElement | null, menu?: ServerHeadHandle | null): void;
  /** Whether a refusal the bridge passed on is the server's ask for the password (403 password_needed). */
  function asksPassword(e: any): boolean;
  /** The Error Store login ends with where the password was not given: the refusal in plain words (e.said). */
  function storeAsked(e: any, s: Server): Error & { said?: string };
  /** Asks for the password in the shared dialog; resolves to the proof of it, or null. */
  function askPassword(id: string, url: string, params: unknown): Promise<{ proof: string } | null>;
  /** What the last probe that has finished found of a server, kept while a newer one runs. */
  function seenProbe(s: Server): Probe;
  /** Writes the Info section's Server of a server's open settings. */
  function fillServer(panel: HTMLElement, s: Server): void;
  /** Writes the Info section's Certificate of a server's open settings. */
  function fillCert(panel: HTMLElement, s: Server): void;
  /** Writes the Info section's link that adds the server to another phone. */
  function fillAppLink(panel: HTMLElement, s: Server): void;
  /** Reads again whether the phone has a strong biometric enrolled. */
  function askCan(): Promise<void>;
  /** Notes that a server's settings panel was opened or closed, and tells the app what is open. */
  function panelShown(name: string, on: boolean): void;
  /** The list's ☰ summary, null where it draws no button. */
  function menuButton(): HTMLElement | null;
  /** Asks whether to remove a server, from its row's ⋯. */
  function askRemove(id: string, menu: ServerHeadHandle): void;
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
