// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/app.ts
 *
 * The sign-in's part of the app (docs/app.md, "The login by
 * fingerprint"): what the app's status of the login by fingerprint
 * offers (shared/app.ts, which My profile reads too), line for line as
 * login.js renderAppLogin and renderSetupKeep read it, and the keeping
 * of the login after a password's sign-in (keepLogin, keepOnce), the
 * session of a key kept bound taken in the password's place; the server the
 * page was opened for is shared/app.ts' serverOf, which the rule of a
 * new password reads too. Nothing of it in a browser: the status is null
 * there.
 */

import { askKeep, keepEnded } from "./store";

/** offer says whether the switch that keeps the login by fingerprint is offered: the phone can, the address takes a key and none is kept. */
export function offer(st: AppLoginStatus | null): boolean {
  return !!(st && st.can && !st.plain && !st.user);
}

/** kept says whether the app keeps a login by fingerprint the address takes: the fingerprint first among the ways, named with its user. */
export function kept(st: AppLoginStatus | null): boolean {
  return !!(st && st.user && !st.plain);
}

/** plainHere says whether the phone could keep a login but the address takes no key (plain HTTP, the home network's included): the card's notice. */
export function plainHere(st: AppLoginStatus | null): boolean {
  return !!(st && st.can && st.plain);
}

/** AppKeep is the bridge's login.keep, which keepOnce asks. */
type AppKeep = { keep(trade?: boolean): Promise<boolean | string> };

/**
 * keepOnce asks the app once to keep the login (login.keep), saying the
 * page takes a session made from a key it binds (true; AP MobileApp,
 * D165-A): where it answers one, the page takes it in place of the
 * password's (takeKeyed, login.js), before the sign-in goes on. It reports
 * whether the login was kept, and throws as login.keep throws.
 */
export async function keepOnce(login: AppKeep): Promise<boolean> {
  const kept = await login.keep(true);
  if (typeof kept === "string" && kept) await takeKeyed(kept);
  return !!kept;
}

/**
 * keepLogin keeps the login by fingerprint after a sign-in with the
 * switch on (keepOnce, which asks for the fingerprint, the sign-in's
 * button busy meanwhile); where it is not kept the card says so and
 * offers Try again and Sign in without it, and goes on once either is
 * chosen (login.js keepLogin before). It reports whether the sign-in goes
 * on: false where the choice was dropped, the card closed or opened anew.
 */
export async function keepLogin(login: AppKeep): Promise<boolean> {
  for (;;) {
    let said: string;
    try {
      if (await keepOnce(login)) break;
      said = t("login.keepFailed");
    } catch (e) {
      said = t("login.keepError", { error: (e as Error).message });
    }
    const again = await askKeep(said);
    if (again === null) return false;
    if (!again) break;
  }
  keepEnded();
  return true;
}
