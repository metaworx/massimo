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
import type { Server } from "../connect/types";

declare global {
  /** A server's settings open under its row at a tab, or close (connect.js, "a server's settings"). */
  function toggleSettings(id: string, tab?: string): void;
  /** Whether a key or a session left at a server waits for its revoke code. */
  function hasPending(s: Server): boolean;
  /** The facts of an open settings panel, from the server's record. */
  function fillFacts(panel: HTMLElement, s: Server): void;
  /** Signs the session of a server out; btn and msg are the element that asked and its message line, null for none. */
  function signOut(id: string, btn: HTMLElement | null, msg: HTMLElement | null): Promise<void>;
  /** Forgets a server's kept login; menu is the row's head where the ⋯ asked. */
  function turnOff(id: string, btn: HTMLElement | null, msg: HTMLElement | null, menu: ServerHeadHandle | null): void;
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
