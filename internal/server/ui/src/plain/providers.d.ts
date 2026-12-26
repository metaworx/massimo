// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/plain/providers.d.ts
 *
 * The globals of the plain script ui/providers.js that the parts call:
 * the enabled sign-in providers, which the sign-in and My profile read as
 * well.
 */

import type { LoginProvider } from "../api";

declare global {
  /** The enabled sign-in providers as last read, for the sign-in and My profile. */
  const providersUI: { login: LoginProvider[]; removed: string };
  /** Reads the enabled sign-in providers (GET /api/v1/login/providers) anew, keeps them for the sign-in and My profile, and returns them; none where the server answers none. */
  function loadLoginProviders(): Promise<LoginProvider[]>;
  /** The read of the enabled sign-in providers under way, else loadLoginProviders: for a load that reads them only where the page holds none. */
  function takeLoginProviders(): Promise<LoginProvider[]>;
}

export {};
