// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/index.tsx
 *
 * The house-wide settings as a part (AP HouseSettings, Block 5): each
 * Cube's run followed, and the one dialog of the review and the progress,
 * drawn into #house-runs. The plain code tells it of the stream's run
 * events, of every Cube, of a resync and of GET /healthz's cubes_loaded,
 * and of the sign-in asked, which closes the dialog: the runs go on.
 */

import { Modal } from "../shared/dialog";
import { useLook } from "../shared/look";
import { mounter, register } from "../shared/region";
import { Progress } from "./progress";
import { Review } from "./review";
import { forgetSelection } from "./selection";
import { closeView, forgetRuns, isLive, loaded, resynced, runEvent, runOf, view } from "./store";

/** Host is the dialog, open while there is a view. */
function Host() {
  useLook();
  const v = view.value;
  const title = !v ? "" : v.kind === "review" ? t("house.review.title") : t(v.serials.some((s) => isLive(runOf(s))) ? "house.progress" : "house.result");
  return (
    <Modal shown={!!v} title={title} cls="house-dialog" onClose={closeView}>
      {v?.kind === "review" && <Review v={v} />}
      {v?.kind === "progress" && <Progress v={v} />}
    </Modal>
  );
}

const mount = mounter("house-runs", () => <Host />);

/** What the plain code calls of the runs. */
const housePart = { runEvent, resynced, loaded, signInAsked: closeView };

export type HousePart = typeof housePart;

register("house", housePart);
mount();

/** signedOut forgets every run and choice and closes the dialog. */
export function signedOut(): void {
  forgetRuns();
  forgetSelection();
}
