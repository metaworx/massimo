// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/plain/header.d.ts
 *
 * The globals of the plain script ui/header.js that the parts call: a
 * Cube's radio budget, and its link's sign and word; the server's sign
 * drawn again, the version checked, a version split
 * and a certificate in words, the server's clock less the browser's,
 * and the address "Open at home address" opens.
 */

import type { CertStatus, Cube } from "../api";

declare global {
  /** A Cube's radio budget as the page shows it, "–" while unknown. */
  function budgetFacts(c: Cube): { duty: string; slots: string; pending: string; queued: string };
  /** The state of a Cube's network sign: "ok", "warn" or "bad". */
  function linkSign(c: Cube): string;
  /** A Cube's link in a few words, as its badge says it. */
  function linkWord(c: Cube): string;
  /** The server's certificate in a few words: its source, names and expiry, "–" for none. */
  function certText(tls: CertStatus | undefined): string;
  /** The server's clock less the browser's, in ms (header.js noteServerClock). */
  let serverSkew: number;
  /** Compares the server's version with the page's: a newer server reloads the page when nothing is open, else the pile offers the reload. */
  function checkVersion(): Promise<void>;
  /** Draws the server's sign again from the server's state (a part of the header). */
  function renderServerSign(): void;
  /** The address at home "Open at home address" opens at its click, with the session's handover token where the page holds one. */
  function homeLink(): string;
}

export {};
