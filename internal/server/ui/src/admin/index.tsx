// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/admin/index.tsx
 *
 * System settings' lists as parts (AP UiParts, Block 10): Users, Roles,
 * Capabilities for every role and Sign-in providers, each drawn once
 * into its card's body and updated in place, read each time System
 * settings is shown and after each of its changes. Other regions call
 * MassimoParts.users, for a change made in My profile (profile/send.ts)
 * or in Integrations (integrations/store.ts). Every part of the lists
 * reads one store (store.ts), since they read each other's data.
 */

import { mounter, register } from "../shared/region";
import { ProvidersCard } from "./Providers";
import { CapsCard, RolesCard } from "./Roles";
import { loadProviders, providersMsg } from "./sendProviders";
import { loadRoles, rolesMsg } from "./sendRoles";
import { forgetAdmin, keptOff, reads, said } from "./store";
import { UsersCard } from "./Users";
import { loadPasswordLogin, loadUsers, usersMsg } from "./sendUsers";
import { onView } from "../shared/pages";
import { can, canManageUsersOf } from "../shared/me";
import { session, stillSession } from "../shared/session";

const mountUsers = mounter("sys-users-body", () => <UsersCard />);

/** The functions the plain code calls, MassimoParts.users. */
const users = register("users", {
  /** load reads the users again and draws them, for a change made in My profile (profile/send.ts) or in Integrations (integrations/store.ts). */
  async load(): Promise<void> {
    mountUsers();
    await loadUsers();
    reads.value++;
  },
  /** codeShown says whether an invitation's card is open: its one-time code is shown only there (header.js somethingOpen). */
  codeShown(): boolean {
    return !!document.getElementById("sys-users-body")?.querySelector(".invite-card");
  },
});

/** MassimoParts.users, as index.ts declares it. */
export type UsersPart = typeof users;

const mountRoles = mounter("sys-roles-body", () => <RolesCard />);
const mountCaps = mounter("sys-caps-body", () => <CapsCard />);

const mountProviders = mounter("sys-providers-body", () => <ProvidersCard />);

/** signedOut forgets what the lists kept of the user who was signed in (MassimoParts.signedOut, index.ts). */
export const signedOut = forgetAdmin;

// System settings shown: the users read and drawn, the open panels' sessions, keys and identities with them,
// and the card's settings read, whether or not the users were: what could not be read is said on the card's
// line, the users' own where both could not; only the newest showing speaks, and a change's line stays
let showing = 0;
onView("system", () => {
  const mine = ++showing;
  said.users = null;
  keptOff.showing = false; // a server's keeping open turned off in the last showing: its row goes now
  if (!canManageUsersOf()) return;
  mountUsers();
  const n = session();
  let listRead = true;
  loadUsers()
    .then(() => {
      reads.value++;
    })
    .catch((e: Error) => {
      listRead = false;
      if (stillSession(n) && mine === showing) usersMsg(t("users.failed", { name: "", error: e.message }), false);
    })
    .then(loadPasswordLogin)
    .catch((e: Error) => {
      if (listRead && stillSession(n) && mine === showing && !said.users) usersMsg(t("maint.cannotAsk", { error: e.message }), false);
    });
});

// System settings shown: the roles and the capabilities read and drawn
onView("system", () => {
  said.roles = null;
  if (!can("roles")) return;
  mountRoles();
  mountCaps();
  loadRoles().catch((e: Error) => rolesMsg(t("roles.failed", { role: "", error: e.message }), false));
});

// System settings shown: the providers read and drawn
onView("system", () => {
  said.providers = null;
  if (!can("auth")) return;
  mountProviders();
  loadProviders().catch((e: Error) => providersMsg(t("providers.failed", { name: "", error: e.message }), false, true));
});
