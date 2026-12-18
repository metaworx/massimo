// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/software/index.tsx
 *
 * Maintenance → Software update as a part (AP UiParts, Block 12), drawn
 * once into its card's body as parts.js loads, since the header's check
 * for an update draws the card's badge before Maintenance is shown, and
 * updated in place. It is read each time Maintenance is shown, by Check
 * for updates, by the header's check every half hour, every 3 s while
 * the helper works, and for the stream's events while Maintenance is
 * shown (serverEvent, MassimoParts.serverEvent). The header's check
 * calls MassimoParts.software.load (header.js updateDue); whether an
 * update is out is shared/update.ts', which the server's sign reads.
 */

import type { UpdateInfo } from "../api";
import { mounter, register } from "../shared/region";
import { Ask } from "./Ask";
import { Software } from "./Software";
import { forgetSoftware, loadChannel, loadUpdate } from "./store";
import { can, cubelessOf } from "../shared/me";
import { onView } from "../shared/pages";

export { serverEvent } from "./store";

const mount = mounter("sys-software-body", () => <Software />);
mount();
// the automatic update's question under the header, on every page (Ask.tsx)
mounter("update-ask-slot", () => <Ask />)();

/** The functions the plain code calls, MassimoParts.software. */
const software = register("software", {
  /** load reads GET /api/v1/update and draws it; refresh asks for a release now (header.js updateDue, the header's check). */
  load(refresh: boolean): Promise<UpdateInfo | null> {
    return loadUpdate(refresh);
  },
});

/** MassimoParts.software, as index.ts declares it. */
export type SoftwarePart = typeof software;

/** signedOut forgets what the section kept of the user who was signed in (MassimoParts.signedOut, index.ts). */
export const signedOut = forgetSoftware;

// Maintenance shown: the versions read, then the channel's setting
onView("maint", () => {
  // a user the page reads no Cube route for asks for the versions only where it may install or choose a channel, as the header's check does (AP Apartments v1.5, Block 10, part 10a)
  if (cubelessOf() && !can("settings") && !can("update")) return;
  loadUpdate(false).then(() => loadChannel());
});
