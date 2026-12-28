// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/maintkey.ts
 *
 * Entering with the maintenance key (POST /api/v1/maintenance/enter), as
 * the maintenance card does it (signin/) and the button beside a key the
 * page was just answered (maintenance/; AP IncidentTools v1.1, Block 10).
 */

/**
 * enterWithKey enters with the maintenance key: the page loads anew with
 * the session it opened (enterMaintenance, app.js); false where the
 * browser cannot keep it. A refusal is thrown as apiRequest throws it.
 */
export async function enterWithKey(key: string): Promise<boolean> {
  const answer = await apiRequest<{ token: string }>("POST", "api/v1/maintenance/enter", { key }, { auth: false });
  return enterMaintenance(answer.token);
}
