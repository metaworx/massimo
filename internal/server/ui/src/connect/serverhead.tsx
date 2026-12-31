// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/serverhead.tsx
 *
 * A server's row on the apps' connect page draws the shared list row's
 * head (RowHead of shared/listrow.tsx; AP AppPages, Block 14, D27-D), which
 * had its ⋯ alone from Block 12 (AP AppPages v1.2): the servers icon (decorative,
 * with no name for a screen reader, which reads the name first), the
 * name, the address under it and the badges, all in ONE button that opens
 * the server, and the shared Dots beside it, right-most. The page's list
 * (serverlist.tsx) calls MassimoParts.serverHead(host, actions) with the row's
 * slot .server-head, which gives it a handle: show(state) says what the
 * head holds for the server now (its name, address, badges and what the ⋯
 * holds), button() is the ⋯'s summary (the anchor of the questions asked
 * from it, and where the focus goes back to), open() opens the ⋯ (a long
 * press on the row), run(fn) shows its work while fn runs (Dots' busy),
 * destroy() takes it from the page, handing the focus on as the row is
 * taken (useHandover, which reads the row where it still is). The head is
 * drawn as elements (RowHead), as the ⋯'s items keep their icons, busy and
 * the hand-over.
 *
 * The ⋯'s items follow what the app holds for the server (D21-A): where a
 * login is kept or a session held, Open as {user}, its icon saying how it
 * goes, and Sign in another way…; with neither, Sign in…; Sign out where a
 * session is held; Forget login… where a login is kept; the settings at
 * their tab (Stored logins, Server info, Settings); Remove server…. Each
 * item has the class server-menu-<name>; under them and a rule, a server whose
 * session is held and checked (its capabilities, which the app's check of
 * the session kept: D32-A) offers the server's own pages the session may
 * open, as its ☰ lists them (shared/menupages.ts, AP AppPages v1.4, Block
 * 20, F7), each opening the server at that page (server-menu-page-<view>); the page's actions do the
 * rest, a question asked from button(). The classes the Android tests read
 * stay: server-row, server-open (the button), server-menu-btn and
 * server-menu-<item>; server-name and server-where stay for the UI tests and
 * the styles.
 */

import { render } from "preact";
import { signal } from "@preact/signals";
import { useRef } from "preact/hooks";
import { Badge } from "../shared/badge";
import { useHandover } from "../shared/handover";
import { Icon } from "../shared/icon";
import { useLang } from "../shared/lang";
import { type RowBadge, RowHead } from "../shared/listrow";
import { MenuItem } from "../shared/menu";
import { menuPagesOf } from "../shared/menupages";
import { register } from "../shared/region";

/** How Open goes, the icon of "Open as": the fingerprint asked first, the kept login's key at once, a held session's person; "" for an app that does not say (a blank place). */
export type OpenHow = "fingerprint" | "key" | "person" | "";

/** What a server's row holds for its server now. */
export interface ServerHeadState {
  /** The server's name, the head's title, which names the ⋯ for a screen reader. */
  name: string;
  /** The address under the name; "" where it is the name already (nothing is drawn). */
  where: string;
  /** The badges after the name: what the probe found, a plain address, the session (its kind carries the classes session-badge and fill-ok or mode). */
  badges: RowBadge[];
  /** Open as {user} is there: a login is kept or a session held; else Sign in…. */
  as: boolean;
  /** The user Open as names: the session's where the app holds both, else the login's. */
  user: string;
  how: OpenHow;
  signOut: boolean;
  forget: boolean;
  /** What the checked session may do, as the app kept it; null for none held or not checked yet, which draws no server page (D32-A). */
  capabilities: string[] | null;
  /** The server is in maintenance mode: no sign-in is offered and no page of its ☰; a tap opens it, to its card. */
  maintenance: boolean;
}

/** What its items do; each is told the handle's run where it shows work, through the page's modules. */
export interface ServerHeadActions {
  /** A tap on the row's button: the server opened, not through run. */
  tap: () => void;
  /** Open as {user}, and Sign in…: the server opened as a tap on its row opens it. */
  open: () => void;
  /** Sign in another way…: the server opened at its sign-in card. */
  signIn: () => void;
  signOut: () => void;
  /** Forget login…: Block 4's question, from the ⋯. */
  forget: () => void;
  /** A page of the server's ☰ (its address, "#log"): the server opened at it as a tap opens it. */
  page: (hash: string) => void;
  /** The settings at a tab: connection, login or info. */
  tab: (tab: string) => void;
  /** Remove server…: the question, from the ⋯. */
  remove: () => void;
  /** Where the focus goes where the row is taken and its neighbours cannot have it, in order. */
  leaveTo: () => (HTMLElement | null | undefined)[];
}

/** What the page's modules hold of the head it mounted. */
export interface ServerHeadHandle {
  show: (state: ServerHeadState) => void;
  /** The ⋯'s summary; null once it is taken away. */
  button: () => HTMLElement | null;
  /** Opens the ⋯ where it is closed. */
  open: () => void;
  /** Runs fn with the ⋯ turning until it has settled; while one runs, another is not started, and every item of the ⋯ that goes through run is off: Open as, Sign in, Sign out, Forget login…, Remove server… and the server's pages; Logins, Info and Settings stay on (D52-A, D54-A). */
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

/** ServerHead is the row's head, drawn from the state signal; the texts are read as it is drawn. */
function ServerHead({ host, state, work, act }: { host: HTMLElement; state: { value: ServerHeadState }; work: { value: number }; act: ServerHeadActions }) {
  useLang();
  const row = useRef<Element | null>(null);
  row.current = host.closest(".server-row");
  // the ⋯ of the row itself: the settings panel under it holds no ⋯ of its own, but the row's is named so
  useHandover(row, { dots: ":scope > .server-head > .list-row-head > details.dots > summary", fallback: act.leaveTo });
  const s = state.value;
  const icon = (symbol: string) => <Icon symbol={symbol} cls="ni" />;
  const pages = s.maintenance ? [] : menuPagesOf(s.capabilities);
  // while an action of the ⋯ runs, what would start a second one is off: run() would send nothing (D52-A, D54-A)
  const turning = work.value > 0;
  const items = (
    <>
      {s.maintenance ? null : s.as ? (
        <>
          <MenuItem cls="server-menu-open" disabled={turning} icon={s.how ? icon(ICON[s.how]) : undefined} blank={!s.how} label={t("connect.openAs", { user: shortUser(s.user) })} title={[...s.user].length > LONGEST ? s.user : undefined} onClick={act.open} />
          <MenuItem cls="server-menu-signin" disabled={turning} icon={icon("icon-signin")} label={t("connect.signInOther")} onClick={act.signIn} />
        </>
      ) : (
        <MenuItem cls="server-menu-signin" disabled={turning} icon={icon("icon-signin")} label={t("connect.signInMenu")} onClick={act.open} />
      )}
      {s.signOut && <MenuItem cls="server-menu-sign-out" disabled={turning} icon={icon("icon-signout")} label={t("connect.signOut")} onClick={act.signOut} />}
      {s.forget && <MenuItem cls="server-menu-forget" blank label={t("connect.loginOff")} disabled={turning} onClick={act.forget} />}
      <MenuItem cls="server-menu-logins" icon={icon("icon-id")} label={t("connect.rowLogins")} onClick={() => act.tab("login")} />
      <MenuItem cls="server-menu-info" icon={icon("icon-info")} label={t("connect.rowInfo")} onClick={() => act.tab("info")} />
      <MenuItem cls="server-menu-settings" icon={icon("icon-cog")} label={t("connect.settings")} onClick={() => act.tab("connection")} />
      <MenuItem cls="server-menu-remove" icon={icon("icon-trash")} label={t("connect.removeServerMenu")} disabled={turning} onClick={act.remove} />
      {pages.length > 0 && <hr class="menu-sep" />}
      {/* "Settings" alone is this app's own item above */}
      {pages.map((p) => (
        <MenuItem key={p.view} cls={"server-menu-page server-menu-page-" + p.view} disabled={turning} icon={icon(p.icon)} label={t(p.view === "roomsettings" ? "connect.allRoomSettings" : p.key)} onClick={() => act.page(p.hash)} />
      ))}
    </>
  );
  return (
    <RowHead
      main="button"
      icon="icon-servers" // no iconLabel: the icon is decorative (aria-hidden), so that the button's name is the server's name and what follows (D60-A)
      title={s.name}
      titleCls="server-name"
      sub={s.where}
      subCls="server-where mono muted small"
      badges={s.badges.map((b) => (
        // a title is read out too, in a child that is not drawn: a screen reader hears no tooltip in a button's name
        <Badge key={b.kind + ":" + b.text} kind={b.kind} text={b.text} title={b.title}>{b.title && <span class="visually-hidden"> {b.title}</span>}</Badge>
      ))}
      items={items}
      label={t("connect.rowMenu", { name: s.name })}
      busy={turning}
      menuCls="server-dots"
      menuSummaryCls="server-menu-btn"
      openCls="server-open"
      onOpen={act.tap}
    />
  );
}

/** serverHead draws a row's head into host, which stays where it is in the row, and returns the handle that says what it holds. */
function serverHead(host: HTMLElement, act: ServerHeadActions): ServerHeadHandle {
  const state = signal<ServerHeadState>({ name: "", where: "", badges: [], as: false, user: "", how: "", signOut: false, forget: false, capabilities: null, maintenance: false });
  const work = signal(0);
  render(<ServerHead host={host} state={state} work={work} act={act} />, host);
  const button = () => host.querySelector<HTMLElement>(":scope > .list-row-head > details > summary");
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

register("serverHead", serverHead);
