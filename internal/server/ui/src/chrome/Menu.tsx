// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/chrome/Menu.tsx
 *
 * ☰, the page's one menu, and the header's page buttons (AP GlobalMenu,
 * AP UiParts Block 14): ↑ while the header is compacted, Rooms, and ☰
 * with every page but Rooms, at every width, each for the roles that may
 * open it (their needs-* classes, login.js applyCaps): the log, Week
 * programmes and Room settings; the settings pages; Personal settings, named after who is in in its
 * tooltip; a rule, then in the app App settings, This server's settings,
 * each where the app has its call, which hand over to the app's own page
 * as Select server does (AP MobileApp, D73-A), and Select server, none
 * with "…", since each only opens a page (D96-A), and a rule; and Sign
 * out, as the personal page's button says it, Forget key asking first, in
 * a box under ☰ (AP Dropdowns v1.0, N9), or on a server without
 * users where the owner can be created from here Create the owner…,
 * which opens the sign-in card with its form and gives the focus back to
 * ☰'s button when it is left (AP FirstOwner, D9). In a browser, without
 * the app's three, the two rules draw as one, the second left out, and
 * neither stands where nothing follows it (AP MobileApp, Block 20). Its
 * first row is Massimo's icon and the server's version, which copies
 * itself and closes ☰, its word at the window's foot (D115-D), a rule
 * under it. ☰ carries the worse of
 * the log's mark and the unsaved settings' (AP UnsavedMarks, Block 5), an
 * entry the disk where a page it leads to holds a form unsaved or failed
 * (shared/forms.ts), and its name and tooltip say both. ☰ and its Log
 * entry count the log's open alerts, "2/5" while 2 of 5 are unseen, "5"
 * once all are seen, nothing once none is open, said "2 unseen of 5 open
 * alerts" (AP OpenAlerts, D9-A). ☰ shows its mark and its count in one
 * badge at its bottom corner, the mark first, the mark alone while nothing
 * is counted (AP FailedSignIns, D3-A). The entry of the
 * page shown is current, and ☰ filled while one of its pages is shown;
 * a choice closes ☰ (Dropdown of shared/menu.tsx), the arrow keys move
 * between its entries shown, and ArrowDown and Alt+ArrowDown open it
 * closed, the focus on its first (AP ServerLimits, D16-A). Drawn once
 * into the header's nav, the details kept, so that ☰ stays open through
 * data.
 */

import { Fragment } from "preact";
import { toAppSettings, toServerSettings, toServers } from "../shared/app";
import { hid } from "../shared/cls";
import { unsavedTone } from "../shared/forms";
import { Icon, IconButton, Mark, Sign } from "../shared/icon";
import { useLang } from "../shared/lang";
import { firstOwnerOf, me, whoOf } from "../shared/me";
import { askOwner } from "../shared/owner";
import { Dropdown, MENU_BUTTONS, MenuItem, mainMenuButton } from "../shared/menu";
import { page, showView } from "../shared/pages";
import { Question, useAsk } from "../shared/question";
import { MENU_GROUPS, MENU_PAGES } from "./pages";
import { toTop } from "./scroll";
import { VersionRow } from "../shared/server";
import { logSign } from "./store";

/** worse is the worse of two tones: bad over warn over none. */
function worse(a: "" | "warn" | "bad", b: "" | "warn" | "bad"): "" | "warn" | "bad" {
  return a === "bad" || b === "bad" ? "bad" : a || b;
}

/** ItemMark is a menu item's disk, amber while a form of keys is unsaved, red where a save failed; nothing else. */
function ItemMark({ keys }: { keys: string[] }) {
  useLang();
  const tone = unsavedTone(keys);
  if (!tone) return null;
  return <Sign kind="disk" state={tone} cls="menu-unsaved" label={t("problem.unsaved")} />;
}

/** The most a number of ☰'s badge shows: above it, "99+", so that a long count covers less of the button beside ☰. */
const BADGE_MOST = 99;

/**
 * LogCount is the log's open alerts as ☰ and its Log entry show them, "2/5" while some are unseen, "5" once all are seen,
 * in their tone; nothing once none is open and no older ones follow. With cap, for ☰'s badge, a number above BADGE_MOST reads "99+" (AP
 * FailedSignIns, D15-A); the entry shows it whole. With more, older ones follow those counted: "1000+", "0+" where the
 * server read none to list so far, and the unseen are those among the counted. Its words are the name of what shows it (logWords), which says it whole.
 */
function LogCount({ unseen, open, tone, more, cap }: { unseen: number; open: number; tone: "" | "warn" | "bad"; more: boolean; cap?: boolean }) {
  if (!open && !more) return null;
  const number = (n: number, over: boolean) => (cap && n > BADGE_MOST ? BADGE_MOST + "+" : n + (over ? "+" : ""));
  return (
    <span class={"menu-count" + (tone ? " tone-" + tone : "")} aria-hidden="true">
      {unseen ? number(unseen, false) + "/" + number(open, more) : number(open, more)}
    </span>
  );
}

/** logWords says the log's open alerts for a screen reader: "Log: 2 unseen of 5 open alerts", "Log: 5 open alerts", "Log: more than 1000 open alerts" with more, "Log: older alerts may be open" with more and none counted, "" for none. */
function logWords(unseen: number, open: number, more: boolean): string {
  if (!open) return more ? t("nav.logOlder") : "";
  if (more) return unseen ? t("nav.logUnseenMore", { unseen, n: open }) : t("nav.logOpenMore", { n: open });
  return unseen ? tn("nav.logUnseen", open, { unseen }) : tn("nav.logOpen", open);
}

/** Menu is ☰ with its entries; view is the page shown. */
function Menu({ view }: { view: string }) {
  useLang();
  const log = logSign.value;
  const who = whoOf(me.value);
  const keys = MENU_PAGES.flatMap((p) => p.forms);
  const forms = unsavedTone(keys);
  const tone = worse(log.tone, forms);
  const words = logWords(log.unseen, log.open, log.more);
  // ☰'s badge: its mark, the worse of the log's and the forms', then the log's count (AP FailedSignIns, D3-A)
  const badge = !!tone || log.open > 0 || log.more;
  const extra = [words, forms ? t("problem.unsaved") : ""].filter(Boolean);
  const label = [t("nav.more"), ...extra].join(", ");
  const title = [t("nav.moreTitle"), ...extra].join(" · ");
  const servers = !!appConnect();
  const serverSettings = !!appServerSettings();
  const appSettings = !!appAppSettings();
  const owner = firstOwnerOf(me.value);
  const forget = useAsk<HTMLElement>();
  // a session is signed out at once; a key is forgotten once asked
  const out = () => {
    if (!who.keyOnly) {
      logout();
      return;
    }
    forget.ref.current = mainMenuButton.current;
    forget.ask();
  };
  // the rules around the app's three: the first where anything follows it, the second where the app's three show and
  // Sign out or Create the owner follows them, so that a browser has one, and none stands at ☰'s end
  const last = !!who.signOut || !!owner;
  const inApp = servers || serverSettings || appSettings;
  const entry = (p: (typeof MENU_PAGES)[number]) => (
    <MenuItem key={p.view} id={p.id} cls={p.needs || undefined} current={view === p.view ? "page" : undefined}
      icon={p.view === "log" ? <Sign kind="log" state={log.tone} blink="log-sign" /> : <Icon symbol={p.icon} cls="ni" />}
      label={t(p.key)} aria={p.view === "log" && words ? words : undefined}
      title={p.view === "me" && who.name ? t("nav.userNamed", { name: who.name }) : undefined}
      after={p.view === "log" ? <LogCount {...log} /> : p.forms.length ? <ItemMark keys={p.forms} /> : undefined} onClick={() => showView(p.view)} />
  );
  return (
    <>
      <Dropdown id="nav-menu" cls="nav-menu" summaryCls={view in MENU_VIEWS ? "nav-btn active" : "nav-btn"} summaryRef={mainMenuButton} label={label} title={title}
        icon arrows={MENU_BUTTONS} summary={
          <>
            <Icon symbol="icon-menu" cls="ni" />
            {badge && (
              <span class="menu-badge">
                {tone && <Mark state={tone} blink="log-sign-menu" />}
                <LogCount {...log} cap />
              </span>
            )}
          </>
        }>
        <VersionRow id="version-short" />
        <hr class="menu-sep" />
        {MENU_GROUPS.map((pages, i) => (
          <Fragment key={pages[0]?.view}>
            {/* no rule for a group none of whose pages the user may open: a user limited to apartments */}
            {i > 0 && <hr class={"menu-sep" + hid(!pages.some((p) => p.may(me.value)))} />}
            {pages.map(entry)}
          </Fragment>
        ))}
        <hr id="menu-app-sep" class={"menu-sep" + hid(!inApp && !last)} />
        <MenuItem id="menu-app-settings" cls={appSettings ? undefined : "hidden"} icon={<Icon symbol="icon-sliders" cls="ni" />}
          label={t("app.appSettings")} onClick={toAppSettings} />
        <MenuItem id="menu-server-settings" cls={serverSettings ? undefined : "hidden"} icon={<Icon symbol="icon-cog" cls="ni" />}
          label={t("app.serverSettings")} onClick={toServerSettings} />
        <MenuItem id="menu-servers" cls={servers ? undefined : "hidden"} icon={<Icon symbol="icon-servers" cls="ni" />} label={t("app.selectServer")}
          onClick={toServers} />
        <hr id="menu-out-sep" class={"menu-sep" + hid(!inApp || !last)} />
        <MenuItem id="menu-logout" cls={who.signOut ? undefined : "hidden"} icon={<Icon symbol={who.icon} cls="ni" useId="menu-logout-icon" />}
          label={who.signOut || t("me.signOut")} labelId="menu-logout-label" onClick={out} />
        <MenuItem id="menu-owner" cls={owner ? undefined : "hidden"} icon={<Icon symbol="icon-user" cls="ni" />} label={t("setup.ask")}
          onClick={() => askOwner(mainMenuButton.current)} />
      </Dropdown>
      {forget.asking && who.keyOnly && (
        <Question ask={forget} kind="warning" text={t("me.forgetKeyAsk")} yes={t("me.forgetKey")}
          onYes={() => {
            forget.done(false);
            return logout();
          }} />
      )}
    </>
  );
}

/** The pages of ☰, by their views. */
const MENU_VIEWS: Record<string, true> = Object.fromEntries(MENU_PAGES.map((p) => [p.view, true]));

/** Nav is the header's page buttons: ↑ while the header is compacted, Rooms, and ☰. */
export function Nav() {
  useLang();
  const view = page.value;
  const rooms = view === "tiles";
  return (
    <>
      <IconButton symbol="icon-up" id="top-btn" cls="icon-btn nav-btn top-btn" label={t("page.toTop")} title={t("page.toTopTitle")} onClick={toTop} />
      <IconButton symbol="icon-house" id="view-tiles" cls={rooms ? "icon-btn nav-btn active" : "icon-btn nav-btn"} aria-current={rooms ? "page" : undefined}
        label={t("nav.rooms")} title={t("nav.roomsTitle")} onClick={() => showView("tiles")} />
      <Menu view={view} />
    </>
  );
}
