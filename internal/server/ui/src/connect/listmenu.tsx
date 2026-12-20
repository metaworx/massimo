// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/listmenu.tsx
 *
 * The apps' connect page's ☰ (AP AppPages v1.1, Block 6): the shared
 * Dropdown, MenuItem and VersionRow, at the logo's right, where a server's
 * page has its ☰. The plain script (connect.js) calls
 * MassimoParts.menu(host, actions) with the slot #list-menu of
 * connect.html's header, which gives it a handle: button() is the ☰'s
 * summary, null where it draws none; show(state) says what the ☰ holds now: the app's version (its
 * row with its copy icon, a rule under it), Sign out of all, Forget all
 * stored credentials and Exit, each where it does something. A ☰ that
 * holds nothing (no server, and an app before contract version 7, which
 * has neither a version nor Exit) draws no button. The ids stay those the
 * tests and the emulator tests read: servers-menu (the details),
 * menu-version, menu-version-sep, menu-sign-out-all, menu-forget-all and
 * menu-exit. A question asked from it is the plain script's
 * (MassimoParts.confirm, from the ☰'s summary).
 */

import { render } from "preact";
import { signal } from "@preact/signals";
import { Icon } from "../shared/icon";
import { useLang } from "../shared/lang";
import { Dropdown, MENU_BUTTONS, MenuItem } from "../shared/menu";
import { register } from "../shared/region";
import { VersionRow } from "../shared/server";

/** What the ☰ holds: the app's version ("" for none), and which of its entries do something now. */
export interface ListMenuState {
  version: string;
  signOutAll: boolean;
  forgetAll: boolean;
  exit: boolean;
}

/** What its entries do. */
export interface ListMenuActions {
  signOutAll: () => void;
  forgetAll: () => void;
  exit: () => void;
}

/** What the plain code holds of the ☰ it mounted. */
export interface ListMenuHandle {
  show: (state: ListMenuState) => void;
  /** The ☰'s summary, where the focus goes back to and the questions are asked from; null where it draws no button. */
  button: () => HTMLElement | null;
}

/** ListMenu is the ☰, drawn from the state signal; the texts are read as it is drawn, so that a state given again takes the page's language. */
function ListMenu({ state, act }: { state: { value: ListMenuState }; act: ListMenuActions }) {
  useLang();
  const s = state.value;
  if (!s.version && !s.signOutAll && !s.forgetAll && !s.exit) return null;
  const items = s.signOutAll || s.forgetAll || s.exit;
  return (
    <Dropdown id="servers-menu" cls="nav-menu servers-menu" summaryCls="nav-btn" label={t("connect.menu")} icon arrows={MENU_BUTTONS}
      summary={<Icon symbol="icon-menu" cls="ni" />}>
      {!!s.version && <VersionRow id="menu-version" value={s.version} named={(v) => t("connect.version", { version: v })} />}
      {!!s.version && items && <hr id="menu-version-sep" class="menu-sep" />}
      {s.signOutAll && <MenuItem id="menu-sign-out-all" icon={<Icon symbol="icon-signout" cls="ni" />} label={t("connect.signOutAll")} onClick={act.signOutAll} />}
      {s.forgetAll && <MenuItem id="menu-forget-all" icon={<Icon symbol="icon-key" cls="ni" />} label={t("connect.forgetAll")} onClick={act.forgetAll} />}
      {s.exit && <MenuItem id="menu-exit" icon={<Icon symbol="icon-power" cls="ni" />} label={t("connect.exit")} onClick={act.exit} />}
    </Dropdown>
  );
}

/** menu draws the list's ☰ into host, which stays where it is in the header, and returns the handle that says what it holds. */
function menu(host: HTMLElement, act: ListMenuActions): ListMenuHandle {
  const state = signal<ListMenuState>({ version: "", signOutAll: false, forgetAll: false, exit: false });
  render(<ListMenu state={state} act={act} />, host);
  return {
    show: (s) => { state.value = { ...s }; },
    button: () => host.querySelector<HTMLElement>(":scope > details > summary"),
  };
}

register("menu", menu);
