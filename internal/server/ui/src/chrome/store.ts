// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/chrome/store.ts
 *
 * What the plain code hands the page's chrome (MassimoParts.chrome): the
 * log's open alerts, the unseen and the open ones, which ☰ and its Log
 * entry show (the log's part, log/alerts.ts renderLogSign); the server's
 * version, ☰'s first row, is shared/server.tsx's (the sign-in's card
 * reads it too).
 */

import { signal } from "@preact/signals";

/** The log's open alerts: how many are unseen, how many open, the tone of the worst open one, "" for none, and whether there are more than counted. */
export const logSign = signal<{ unseen: number; open: number; tone: "" | "warn" | "bad"; more: boolean }>({ unseen: 0, open: 0, tone: "", more: false });
