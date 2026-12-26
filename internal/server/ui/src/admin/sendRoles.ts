// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/admin/sendRoles.ts
 *
 * What System settings → Roles and Capabilities for every role read and
 * send, line for line as roles.js did: the roles with every capability
 * and whether it is disabled for every role (GET /api/v1/roles), a
 * role's change, its disabling and its removal (PUT, PUT …/disabled,
 * DELETE …/roles/{key}), a new role (POST), a capability switched off or on
 * for every role but the owner (PUT /api/v1/capabilities/{key}) and its
 * mark as needing a second factor (PUT …/second-factor); where such a
 * change makes users need a factor, it is confirmed first
 * (shared/affected.tsx). A
 * change reads the roles again and says how it went under the roles; a
 * role gone from a load that went through forgets its form and its open
 * panel; an answer after a sign-out is dropped (shared/session.ts). The
 * user list's role choice takes the read under way (takeRoles).
 */

import type { Capability, Role } from "../api";
import { actionRunner } from "../shared/action";
import type { Confirmed } from "../shared/affected";
import { sharedReader } from "../shared/burst";
import { capLabel } from "../model/cap";
import { forgetForms } from "../shared/forms";
import { session, stillSession } from "../shared/session";
import { roleFormKey, roleUI, roles, said } from "./store";
import { can } from "../shared/me";

/** rolePath is a role's path in the API, rest after it. */
export function rolePath(key: string, rest = ""): string {
  return "api/v1/roles/" + encodeURIComponent(key) + rest;
}

/** readRoles reads the roles and the capabilities; a role the list no longer gives forgets its form. */
async function readRoles(): Promise<void> {
  const n = session();
  const res = (await api<{ roles?: Role[]; capabilities?: Capability[]; guest_capabilities?: string[] }>("GET", "api/v1/roles")) || {};
  if (!stillSession(n)) return; // signed out meanwhile: nothing of it is the next user's
  const list = res.roles || [];
  const now = new Set(list.map((r) => r.key));
  for (const r of roles.list || []) {
    if (now.has(r.key)) continue;
    forgetForms(roleFormKey(r.key));
    roleUI.forget(r.key); // made again under the same key, it does not open by itself
  }
  roles.list = list;
  roles.caps = res.capabilities || [];
  roles.guestCaps = res.guest_capabilities || [];
  roles.loaded = true;
}

/** The roles' reader: the roles card reads them anew (loadRoles), the user list takes the read under way (takeRoles). */
const rolesReader = sharedReader(readRoles);

/**
 * loadRoles reads the roles and the capabilities, for a holder of roles;
 * a role the list no longer gives forgets its form. A load that fails
 * throws before it and leaves the lists as they were.
 */
export async function loadRoles(): Promise<void> {
  if (can("roles")) await rolesReader.fresh();
}

/**
 * takeRoles is loadRoles for a load that only needs the roles where the
 * page holds none: the read under way, as the one the roles card asks for
 * as System settings is shown, else a read of its own (AP SteadyTests
 * v2.11, Block 28, D117-A).
 */
export async function takeRoles(): Promise<void> {
  if (can("roles")) await rolesReader.take();
}

/** The roles' runner: its message under the roles, the roles read again after a change. */
const runner = actionRunner({
  set: (res) => {
    said.roles = res;
  },
  reload: loadRoles,
  bound: true,
});

/** rolesMsg shows text under the roles, ok green, else red; no text hides it. */
export const rolesMsg = runner.say;

/** run sends a change of the role or capability key, says ok, or that it failed and why. */
function run(key: string, fn: () => Promise<unknown>, ok: string): Promise<boolean> {
  return runner.run(fn, ok, (error) => t("roles.failed", { role: key, error }));
}

/** saveRole sends a role's change, its name and its set where they differ (PUT). */
export function saveRole(r: Role, body: Record<string, unknown>, confirmed: Confirmed): Promise<boolean> {
  return run(r.key, () => confirmed((q) => api("PUT", rolePath(r.key) + q, body)), t("roles.saved", { role: r.key }));
}

/**
 * disableRole disables a role, or enables it again (PUT …/disabled): disabled
 * says which, the other way from what the role is where the caller leaves it
 * out. A question that asked to disable a role names it, so that a role
 * disabled elsewhere meanwhile is not enabled by its Yes.
 */
export function disableRole(r: Role, confirmed: Confirmed, disabled = !r.disabled): Promise<boolean> {
  return run(r.key, () => confirmed((q) => api("PUT", rolePath(r.key, "/disabled") + q, { disabled })),
    t(disabled ? "roles.disabledNow" : "roles.enabledNow", { role: r.key }));
}

/** removeRole removes a created role nobody has (DELETE). */
export function removeRole(r: Role): Promise<boolean> {
  return run(r.key, () => api("DELETE", rolePath(r.key)), t("roles.removed", { role: r.key }));
}

/** createRole adds a role (POST): its key, its set and, where given, its name. */
export function createRole(body: { key: string; capabilities: string[]; name?: string; guest?: boolean }): Promise<boolean> {
  return run(body.key, () => api("POST", "api/v1/roles", body), t("roles.created", { role: body.key }));
}

/** setCapability switches a capability on or off for every role but the owner (PUT /api/v1/capabilities/{key}). */
export function setCapability(key: string, on: boolean, confirmed: Confirmed): Promise<boolean> {
  return run(key, () => confirmed((q) => api("PUT", "api/v1/capabilities/" + encodeURIComponent(key) + q, { disabled: !on })),
    t(on ? "roles.capEnabled" : "roles.capDisabled", { cap: capLabel(key) }));
}

/** setCapabilityFactor marks a capability as needing a second factor, or takes the mark away (PUT …/second-factor). */
export function setCapabilityFactor(key: string, required: boolean, confirmed: Confirmed): Promise<boolean> {
  return run(key, () => confirmed((q) => api("PUT", "api/v1/capabilities/" + encodeURIComponent(key) + "/second-factor" + q, { required })),
    t(required ? "roles.capNeeds" : "roles.capNeedsNot", { cap: capLabel(key) }));
}
