// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/mail/index.tsx
 *
 * System settings → E-mail as a part (AP Mail, Block 2): drawn once into its
 * card's body and read each time System settings is shown, for the owner
 * of a server with users alone.
 */

import { mounter } from "../shared/region";
import { onView } from "../shared/pages";
import { can, me } from "../shared/me";
import { MailCard } from "./Mail";
import { forgetMail, loadMail, mailMsg, said, tested } from "./store";

const mount = mounter("sys-mail-body", () => <MailCard />);

/** signedOut forgets what the card kept of the user who was signed in (index.ts). */
export const signedOut = forgetMail;

onView("system", () => {
  said.value = null;
  tested.value = null;
  // the server refuses these routes outside users mode
  if (me.peek()?.mode !== "users" || !can("mail")) return;
  mount();
  loadMail().catch((e: Error) => mailMsg(t("mail.failed", { error: e.message }), false));
});
