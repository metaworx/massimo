// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, the OpenID Connect providers (docs/api-v1.md,
// "Providers" and "Identities"): the enabled ones, which the sign-in
// (login.js), My profile's linked accounts (ui/src/profile/) and a user's
// identities read; System settings → Sign-in providers is a part
// (ui/src/admin/).
"use strict";

const providersUI = {
  login: [], // GET /api/v1/login/providers: the enabled ones, by key and name
  removed: "", // when every password was removed, "" for not of late: the sign-in card's line
};

// The reader of the enabled providers, made at the first read (parts.js
// loads after this file).
let providerReads = null;

function providerReader() {
  providerReads = providerReads || MassimoParts.sharedReader(readLoginProviders);
  return providerReads;
}

// loadLoginProviders reads the enabled providers anew, for the sign-in's
// buttons, a user's identities (the part) and after a change of them; none
// where the server answers none.
function loadLoginProviders() {
  return providerReader().fresh();
}

// takeLoginProviders is loadLoginProviders for a load that reads them only
// where the page holds none (My profile): a read under way is taken.
function takeLoginProviders() {
  return providerReader().take();
}

async function readLoginProviders() {
  try {
    providersUI.login = (await apiRequest("GET", "api/v1/login/providers", undefined, {
      auth: false,
      answered: (resp) => { providersUI.removed = resp.headers.get("X-Massimo-Passwords-Removed") || ""; },
    })) || [];
  } catch (e) {
    providersUI.login = [];
  }
  return providersUI.login;
}
