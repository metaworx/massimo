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


import type { Link } from "../connect/types";

declare global {
  /** Adds the server of a link, after asking; whether it was added. */
  function addLink(link: Link): Promise<boolean>;
  /** Brings the found servers up to date, and says how the search goes. */
  function renderFound(): void;
  /** Asks the app to look for servers on the LAN. */
  function search(): Promise<void>;
  /** Probes the server again and says in a message that it does not answer, where it still does not. */
  function sayUnreachable(id: string): Promise<void>;
}

export {};
