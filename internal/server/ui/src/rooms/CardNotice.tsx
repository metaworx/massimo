// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/CardNotice.tsx
 *
 * The notice inside the card of a Cube that is not connected: why its
 * card shows only what the server last had, with the address the server
 * tries, when the Cube last sent data or else last answered discovery,
 * what to check, and for a role with cubes the way to System settings →
 * Cubes (AP HomePage v1.1, Block 6).
 */

import type { Cube } from "../api";
import { hostPort } from "../model/cube";
import { Island } from "../shared/island";
import { can } from "../shared/me";
import { showView } from "../shared/pages";

/** detailOf is what the notice says of a Cube that is not connected, in one paragraph. */
function detailOf(cube: Cube): string {
  const parts = [cube.address ? t("home.address", { address: cube.address }) : t("home.noAddress")];
  const why = linkText(cube); // a held connection, a refusal: first
  if (why) parts.unshift(why);
  if (cube.name) parts.push(t("home.serial", { serial: cube.serial }));
  const data = timeOf(cube.updated);
  const seen = timeOf(cube.last_seen);
  if (data) parts.push(t("home.lastData", { time: fmtInstant(data) }));
  else if (seen) parts.push(t("home.lastSeen", { time: fmtInstant(seen) }));
  else parts.push(t("home.noData"));
  return parts.join(" ");
}

/**
 * Check is what to check: the usual checks; for a Cube outside this
 * machine's networks why and the way to an address here, with the
 * cube network line that copies, plain (home.js otherNetworkEls), filled
 * again only where the Cube or its address changed, so that a poll leaves
 * a focused copy icon where it is.
 */
function Check({ cube }: { cube: Cube }) {
  if (!cube.other_network) return <p class="home-notice-check small">{t("home.check")}</p>;
  const host = hostPort(cube.address).host;
  return <Island tag="p" cls="home-notice-check small" keys={[cube.serial, host]} fill={(el) => el.replaceChildren(...otherNetworkEls(cube, host))} />;
}

/** lastRead says of a Cube that is not connected when it was last read, in the closed card's line. */
export function lastRead(cube: Cube): string {
  const at = timeOf(cube.updated);
  return at ? t("card.offlineRead", { time: fmtInstant(at) }) : t("card.offline");
}

/** CardNotice is the notice of a Cube that is not connected. */
export function CardNotice({ cube }: { cube: Cube }) {
  return (
    <div class="home-notice card-notice">
      <p class="home-notice-title">{t("home.notConnected", { name: cube.name || cube.serial })}</p>
      <p class="home-notice-detail small">{detailOf(cube)}</p>
      <Check cube={cube} />
      {can("cubes") && <button type="button" class="card-notice-cubes" onClick={() => showView("system")}>{t("home.toCubes")}</button>}
    </div>
  );
}
