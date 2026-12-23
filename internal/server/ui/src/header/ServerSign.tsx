// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/header/ServerSign.tsx
 *
 * The server's sign, first in the header's pile: its icon in its state's
 * colour, green while the server answers, blue while an update is out for
 * one who may install it, amber once the server runs a new version (its
 * triangle blinks), red after a poll without an answer (it blinks, and the
 * pile is filled red); and, while its state offers something to do, that
 * as an item of the pile's list: Software update, the reload for the new
 * version, or, while the server cannot be reached, the way back to the
 * app's servers or, in a browser, the address at home.
 */

import { Icon } from "../shared/icon";
import { MenuItem } from "../shared/menu";
import { showCard } from "../shared/card";
import { showView } from "../shared/pages";
import { toServers } from "../shared/app";
import { updateLatest, updateOut } from "../shared/update";

/** The icon of each state of the server's sign. */
const SERVER_ICON: Record<string, string> = { up: "icon-plug-on", info: "icon-info", new: "mark-warn", down: "icon-plug-off" };

/**
 * serverState is the state the server's sign shows: "down" while the
 * last poll failed, "new" once the server runs another version than the
 * page, "info" while an update is out for one who may install it
 * (updateOut of shared/update.ts), "up" otherwise.
 */
export function serverState(): string {
  if (state.serverDown) return "down";
  if (state.newVersion) return "new";
  return updateOut() ? "info" : "up";
}

/** serverWords say the server's state, for the pile's label and tooltip. */
export function serverWords(st: string): string {
  if (st === "down" && state.cannotSign) return state.cannotSign;
  return t("server." + st, { version: updateLatest(), seconds: state.settings.poll });
}

/** ServerIcon is the server's sign in the pile's summary, its state its class. */
export function ServerIcon({ st }: { st: string }) {
  return <Icon symbol={SERVER_ICON[st]} cls={"ni server-icon state-" + st} mark={st === "new"} />;
}

/** openSoftware opens Software update on Maintenance. */
function openSoftware(): void {
  showView("maint");
  showCard("sys-software");
}

/**
 * ServerItem is what the server's state offers, an item of the pile's
 * list: while an update is out, Software update; once the server runs a
 * new version, the page's reload; while it cannot be reached, in the app
 * "Back to the server list" (connect()). That is the way out, so it stands
 * for whatever kept the server from answering, the app's refusal to sign
 * the request among it (AP AppPages v2.2, Block 30, D53-A). In a browser
 * the item is then "Open at home address" where the page has learned one, in a new tab that keeps no
 * hold of this one (header.js loadHomeAddress, which reads none in the
 * app), with the session's handover token where the page holds one
 * (homeLink); nothing otherwise, where Refresh now is what there is to do.
 */
export function ServerItem({ st }: { st: string }) {
  if (st === "info") {
    return <MenuItem cls="server-item" icon={<Icon symbol="icon-info" cls="ni" />} label={t("server.toUpdate", { version: updateLatest() })} onClick={openSoftware} />;
  }
  if (st === "new") {
    return <MenuItem cls="server-item" icon={<Icon symbol="icon-refresh" cls="ni" />} label={t("server.reload")} onClick={() => location.reload()} />;
  }
  if (st === "down" && appConnect()) {
    return <MenuItem cls="server-item" icon={<Icon symbol="icon-servers" cls="ni" />} label={t("server.backToList")} onClick={toServers} />;
  }
  const home = state.homeAddress;
  if (st === "down" && !state.cannotSign && home) {
    return <MenuItem cls="server-item" icon={<Icon symbol="icon-house" cls="ni" />} label={t("server.openHome")} sub={new URL(home).host}
      onClick={() => window.open(homeLink(), "_blank", "noopener,noreferrer")} />;
  }
  return null;
}
