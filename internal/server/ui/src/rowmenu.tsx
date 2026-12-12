// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rowmenu.tsx
 *
 * A server's row on the apps' connect page has a ⋯ (AP AppPages v1.2, Block
 * 12), the shared Dots in place of the cog and the sign-in icon. The plain
 * script (connect.js) calls MassimoParts.rowMenu(host, actions) with the
 * row's slot .server-menu-host, which gives it a handle: show(state) says
 * what the ⋯ holds for the server now, button() is its summary (the anchor
 * of the questions asked from it, and where the focus goes back to), open()
 * opens it (a long press on the row), run(fn) shows its work while fn runs
 * (Dots' busy), destroy() takes it from the page, handing the focus on as
 * the row is taken (useHandover, which reads the row where it still is).
 *
 * Its items follow what the app holds for the server (D21-A): where a login
 * is kept or a session held, Open as {user}, its icon saying how it goes,
 * and Sign in another way…; with neither, Sign in…; Sign out where a
 * session is held; Forget login… where a login is kept; the settings at
 * their tab (Stored logins, Server info, Settings); Remove server…. Each
 * item has the class server-menu-<name>; the plain script's actions do the
 * rest, a question asked from button().
 */

import { render } from "preact";
import { signal } from "@preact/signals";
import { useRef } from "preact/hooks";
import { Dots } from "./shared/dots";
import { useHandover } from "./shared/handover";
import { Icon } from "./shared/icon";
import { useLang } from "./shared/lang";
import { MenuItem } from "./shared/menu";
import { register } from "./shared/region";

/** How Open goes, the icon of "Open as": the fingerprint asked first, the kept login's key at once, a held session's person; "" for an app that does not say (a blank place). */
export type OpenHow = "fingerprint" | "key" | "person" | "";

/** What a row's ⋯ holds for its server now. */
export interface RowMenuState {
  /** The server's name, which names the ⋯ for a screen reader. */
  name: string;
  /** Open as {user} is there: a login is kept or a session held; else Sign in…. */
  as: boolean;
  /** The user Open as names: the session's where the app holds both, else the login's. */
  user: string;
  how: OpenHow;
  signOut: boolean;
  forget: boolean;
}

/** What its items do; each is told the handle's run where it shows work, through the plain script. */
export interface RowMenuActions {
  /** Open as {user}, and Sign in…: the server opened as a tap on its row opens it. */
  open: () => void;
  /** Sign in another way…: the server opened at its sign-in card. */
  signIn: () => void;
  signOut: () => void;
  /** Forget login…: Block 4's question, from the ⋯. */
  forget: () => void;
  /** The settings at a tab: connection, login or info. */
  tab: (tab: string) => void;
  /** Remove server…: the question, from the ⋯. */
  remove: () => void;
  /** Where the focus goes where the row is taken and its neighbours cannot have it, in order. */
  leaveTo: () => (HTMLElement | null | undefined)[];
}

/** What the plain code holds of the ⋯ it mounted. */
export interface RowMenuHandle {
  show: (state: RowMenuState) => void;
  /** The ⋯'s summary; null once it is taken away. */
  button: () => HTMLElement | null;
  /** Opens the ⋯ where it is closed. */
  open: () => void;
  /** Runs fn with the ⋯ turning until it has settled; while one runs, another is not started. */
  run: <T>(fn: () => Promise<T>) => Promise<T | undefined>;
  destroy: () => void;
}

/** The longest user name Open as shows whole: a longer one ends in "…". */
const LONGEST = 24;

function shortUser(user: string): string {
  const chars = [...user];
  return chars.length > LONGEST ? chars.slice(0, LONGEST - 1).join("") + "…" : user;
}

const ICON: Record<string, string> = { fingerprint: "icon-fingerprint", key: "icon-key", person: "icon-user" };

/** RowMenu is the ⋯, drawn from the state signal; the texts are read as it is drawn. */
function RowMenu({ host, state, work, act }: { host: HTMLElement; state: { value: RowMenuState }; work: { value: number }; act: RowMenuActions }) {
  useLang();
  const row = useRef<Element | null>(null);
  row.current = host.closest(".server-row");
  // the ⋯ of the row itself: the settings panel under it holds no ⋯ of its own, but the row's is named so
  useHandover(row, { dots: ":scope > .server-menu-host > details.dots > summary", fallback: act.leaveTo });
  const s = state.value;
  const icon = (symbol: string) => <Icon symbol={symbol} cls="ni" />;
  return (
    <Dots label={t("connect.rowMenu", { name: s.name })} cls="server-dots" summaryCls="server-menu-btn" busy={work.value > 0}>
      {s.as ? (
        <>
          <MenuItem cls="server-menu-open" icon={s.how ? icon(ICON[s.how]) : undefined} blank={!s.how} label={t("connect.openAs", { user: shortUser(s.user) })} title={[...s.user].length > LONGEST ? s.user : undefined} onClick={act.open} />
          <MenuItem cls="server-menu-signin" icon={icon("icon-signin")} label={t("connect.signInOther")} onClick={act.signIn} />
        </>
      ) : (
        <MenuItem cls="server-menu-signin" icon={icon("icon-signin")} label={t("connect.signInMenu")} onClick={act.open} />
      )}
      {s.signOut && <MenuItem cls="server-menu-sign-out" icon={icon("icon-signout")} label={t("connect.signOut")} onClick={act.signOut} />}
      {s.forget && <MenuItem cls="server-menu-forget" blank label={t("connect.loginOff")} onClick={act.forget} />}
      <MenuItem cls="server-menu-logins" icon={icon("icon-id")} label={t("connect.rowLogins")} onClick={() => act.tab("login")} />
      <MenuItem cls="server-menu-info" icon={icon("icon-info")} label={t("connect.rowInfo")} onClick={() => act.tab("info")} />
      <MenuItem cls="server-menu-settings" icon={icon("icon-cog")} label={t("connect.settings")} onClick={() => act.tab("connection")} />
      <MenuItem cls="server-menu-remove" icon={icon("icon-trash")} label={t("connect.removeServerMenu")} onClick={act.remove} />
    </Dots>
  );
}

/** rowMenu draws a row's ⋯ into host, which stays where it is in the row, and returns the handle that says what it holds. */
function rowMenu(host: HTMLElement, act: RowMenuActions): RowMenuHandle {
  const state = signal<RowMenuState>({ name: "", as: false, user: "", how: "", signOut: false, forget: false });
  const work = signal(0);
  render(<RowMenu host={host} state={state} work={work} act={act} />, host);
  const button = () => host.querySelector<HTMLElement>(":scope > details > summary");
  return {
    show: (s) => { state.value = { ...s }; },
    button,
    open: () => {
      const b = button();
      if (b && !(b.parentElement as HTMLDetailsElement).open) b.click();
    },
    run: async (fn) => {
      if (work.value > 0) return undefined; // one at a time: a second choice while the first runs sends nothing
      work.value++;
      try {
        return await fn();
      } finally {
        work.value--;
      }
    },
    destroy: () => render(null, host),
  };
}

register("rowMenu", rowMenu);
