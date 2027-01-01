// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/index.tsx
 *
 * The house-wide settings as a part (AP HouseSettings, Block 5): each
 * Cube's run followed, and the one dialog of the review and the progress,
 * drawn into #house-runs. The plain code tells it of the stream's run
 * events, of every Cube, of a resync and of GET /healthz's cubes_loaded,
 * and of the sign-in asked, which closes the dialog: the runs go on. And the
 * pages Week programmes (Programmes.tsx), drawn into #programmes-slot, and
 * Room settings (Settings.tsx), into #roomsettings-slot.
 */

import { Modal } from "../shared/dialog";
import { useLook } from "../shared/look";
import { mounter, register } from "../shared/region";
import { forgetOverviews, stale } from "./overview";
import { Programmes } from "./Programmes";
import { Progress } from "./progress";
import { Review } from "./review";
import { Settings } from "./Settings";
import { forgetView, sheet } from "./view";
import { forgetSelection } from "../shared/runselection";
import { forgetPlans, replan } from "../shared/runcost";
import { arm, closeView, forgetRuns, isLive, loaded, resynced, runEvent, runOf, view } from "../shared/runs";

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
const mountProgrammes = mounter("programmes-slot", () => <Programmes />);
const mountSettings = mounter("roomsettings-slot", () => <Settings />);

/** What the plain code calls of the runs. */
const housePart = {
  runEvent,
  /** A lost stream: the runs are read again and the plans asked again. */
  resynced(serial?: string) {
    resynced(serial);
    replan(serial);
    stale(serial);
  },
  /** A Cube's devices or their configuration changed: its plan is another, and what a page shows of it. */
  valuesChanged(serial: string) {
    replan(serial);
    stale(serial);
  },
  loaded,
  /** The stream closed: what its events would have said is read on a timer. */
  streamClosed: arm,
  /** Who is in is limited to apartments now: none of it is theirs (AP Apartments D73-A). */
  forget: () => signedOut(),
  signInAsked: () => {
    view.value = null; // the card takes the focus
    sheet.value = null;
  },
};

export type HousePart = typeof housePart;

register("house", housePart);
mount();
mountProgrammes();
mountSettings();

/** signedOut forgets every run and choice and closes the dialog. */
export function signedOut(): void {
  forgetRuns();
  forgetPlans();
  forgetSelection();
  forgetOverviews();
  forgetView();
}
