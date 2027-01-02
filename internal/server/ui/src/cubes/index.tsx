// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/cubes/index.tsx
 *
 * The Cubes as a part (AP UiParts, Block 5): System settings → Cubes, for
 * cubes the button that searches for new Cubes (AP HomePage v1.0, D4-B), the
 * served Cubes each in its panel and the fold of those found, and Cube
 * settings, the panel of the Cube seen last alone, open. A panel is drawn in one
 * place at a time, as its ids are its serial's. The plain code calls
 * MassimoParts.cubes (app.js' loads and stream, home.js showFound); the
 * panels follow the Cubes' list in place, the settings typed for a Cube
 * that is no longer served, and for its rooms, are forgotten, and the
 * Cubes card's head says at a glance how they stand (an effect, below).
 */

import { useEffect } from "preact/hooks";
import type { Cube } from "../api";
import { cubeFormKey, roomFormKey } from "../model/cube";
import { forgetForms } from "../shared/forms";
import { mounter, register } from "../shared/region";
import { forgetPairing, loadCubeRooms, loadPairing, pairingEvent, pairingJoined } from "./flow";
import { msg, searchCube, speaksOf } from "./send";
import { Found } from "./Found";
import { Panel } from "./Panel";
import { ServerProxySwitch } from "./ProxySwitch";
import { cubeUI, devices, folds, forgetProxy, loadDevices, loadProxySetting, openPanel, panelLoads, place } from "./store";
import { isShown, onView } from "../shared/pages";
import { useLook } from "../shared/look";
import { effect } from "@preact/signals";
import { type BadgeSpec, cardBadges, keepInView, unfoldCard } from "../shared/card";
import { discoverCubes, discovery } from "../shared/discover";
import { can, cubelessOf } from "../shared/me";
import { busyProps } from "../shared/question";
import { lang } from "../shared/lang";
import { type ServerEvent, settingsChanged } from "../model/event";

/** List is System settings → Cubes: the server's proxy switch, a panel per served Cube, then the fold of those found; empty while Cube settings holds the panel. */
function List() {
  useLook();
  if (place.value !== "list") return null;
  return (
    <>
      <ServerProxySwitch />
      {can("cubes") && can("discover") && (
        <p class="cubes-search">
          <button type="button" {...busyProps("search-cubes", discovery.running)} onClick={() => void discoverCubes()}>
            {t(discovery.running ? "discover.searching" : "discover.search")}
          </button>
        </p>
      )}
      {!state.cubes.length && <p class="muted small">{t("cubes.none")}</p>}
      {state.cubes.map((c) => <Panel key={c.serial} c={c} page={false} />)}
      {state.found.length > 0 && <Found found={state.found} />}
    </>
  );
}

/** pageLoaded is the serial Cube settings has loaded the pairing and the devices for since it was last shown: its showing loads them, and its panel where another Cube is shown while it is open. */
let pageLoaded = "";

/**
 * PagePanel is Cube settings' panel of a Cube, which loads what it shows once per Cube and showing of the page.
 * The panel stands under the page's h2 in no card, so its title is a card's h3 that only a screen reader meets
 * (the class visually-hidden), the Cube's name as the panel names it, so that the repairs' group (an h4) and
 * their entries (h5) that open in it follow an h3 (AP UiCleanup, Block 8; docs/ui-internals.md "Headers and their levels").
 */
function PagePanel({ c }: { c: Cube }) {
  useEffect(() => {
    if (pageLoaded === c.serial) return;
    pageLoaded = c.serial;
    panelLoads(c.serial);
  });
  return (
    <>
      <h3 class="cube-page-name visually-hidden">{c.name || c.serial}</h3>
      <Panel c={c} page />
    </>
  );
}

/** seen is the Cube Cube settings shows, the one seen last; undefined while there is none. */
function seen() {
  return state.cubes.find((c) => c.serial === state.serial);
}

/** Page is Cube settings: the panel of one Cube, the one seen last, open, or that no Cube is configured. */
function Page() {
  useLook();
  if (place.value !== "page") return null;
  const c = seen();
  if (!c) return <p class="muted small">{t("cubes.none")}</p>;
  return <PagePanel key={c.serial} c={c} />;
}

/** served are the Cubes the list gave last, each by its serial, with its name. */
let served = new Map<string, string>();

/**
 * forgetGone forgets the settings typed for the Cubes the list no longer
 * gives, the Cube's own and its rooms': removed, by this page or another
 * client. It runs at polled
 * alone, which loadCubes calls after a load that went through; a load
 * that fails throws before it, and leaves state.cubes as it was.
 */
function forgetGone(): void {
  const now = new Map(state.cubes.map((c) => [c.serial, c.name || c.serial]));
  for (const [serial, name] of served) {
    if (now.has(serial)) continue;
    forgetForms(cubeFormKey(serial));
    forgetForms(roomFormKey(serial));
    cubeUI.forget(serial);
    // still the Cube seen: loadCubes moves on to another after this
    if (serial === state.serial && isShown("cube")) msg(t("cubes.removed", { serial: name }), true);
  }
  served = now;
}

const mountList = mounter("cubes-list", () => <List />);
const mountPage = mounter("cube-page-body", () => <Page />);

/** The functions the plain code calls, MassimoParts.cubes. */
const cubes = register("cubes", {
  /** render draws the Cubes where they are shown now: on Cube settings while it is shown, else in System settings (home.js, a Cube found shown). */
  render(): void {
    mountList();
    mountPage();
    place.value = isShown("cube") ? "page" : "list";
  },
  /** polled takes a load of the Cubes' list (cubesPolled): every panel follows it in place, and a Cube no longer given forgets its form. */
  polled(): void {
    mountList();
    mountPage();
    forgetGone();
  },
  /** search searches the LAN for a Cube that is not connected (Search again of its card). */
  search: searchCube,
  /** openFound opens the fold of the Cubes found (showFound). */
  openFound(): void {
    folds.found = true;
  },
  /**
   * show leads to a Cube's panel in System settings' list, from another card
   * of that page: the Cubes' card unfolded, the panel open (openPanel), the
   * focus on its head, and the panel kept in view while what it loads comes in.
   */
  show(serial: string): void {
    unfoldCard("sys-cubes");
    openPanel(serial);
    const panel = document.querySelector<HTMLElement>(`#cubes-list .cube-panel[data-serial="${CSS.escape(serial)}"]`);
    if (!panel) return;
    panel.querySelector<HTMLElement>(":scope > summary")?.focus({ preventScroll: true });
    keepInView(panel, 2000);
  },
  /** pairingEvent takes a Cube's pairing_started and pairing_ended (app.js connectEvents): its pairing state is asked for. */
  pairingEvent,
  /** pairingJoined takes a paired event of a Cube (app.js connectEvents): the device is listed at once. */
  pairingJoined,
  /** forgetPairing forgets what the page keeps by a Cube's serial, as a user limited to apartments reads none (app.js cubeModeFollows). */
  forgetPairing: signedOut,
  /** cubeChanged takes back what the message line says of the Cube left (app.js seeCube), not what it says of the Cube now shown; nothing for a user limited to apartments. */
  cubeChanged(): void {
    if (!cubelessOf() && isShown("cube") && !speaksOf(state.serial || "")) msg("");
  },
});

/**
 * signedOut forgets what the Cubes' parts kept of the user who was signed
 * in (MassimoParts.signedOut, index.ts): every Cube's pairing and rooms,
 * and the devices its panel read; the panels follow, drawn from nothing.
 */
export function signedOut(): void {
  forgetPairing();
  forgetProxy();
  devices.value = {}; // the devices a panel read, the user's who was
  cubeUI.clear(); // the address typed to hide, the reset window
  served = new Map();
}

/**
 * The Cubes card's head, which cubes.js drew at every poll before: how many are served; those not connected by their link's
 * state, as their signs show it, a cross red ("not connected"), a held
 * connection or a reboot amber; the proxies that do not listen, the Cubes
 * found at another address, those found and not served. An effect of the
 * Cubes' list and the language, which writes the card's badges alone
 * (shared/card.ts), its panels open or not.
 */
effect(() => {
  void lang.value; // the badges' words in the page's language
  const cs = state.cubes;
  const count = (link: string) => cs.filter((c) => linkState(c) === link).length;
  const lost = cs.filter((c) => linkSign(c) === "bad").length;
  const badges: BadgeSpec[] = [{ text: tn("cubes.badge.served", cs.length), kind: "mode" }];
  if (lost) badges.push({ text: tn("cubes.badge.disconnected", lost), kind: "bad" });
  if (count("held")) badges.push({ text: tn("cubes.badge.held", count("held")), kind: "warn" });
  if (count("rebooting")) badges.push({ text: tn("cubes.badge.rebooting", count("rebooting")), kind: "warn" });
  const failing = cs.reduce((n, c) => n + (c.proxy_failing || []).length, 0);
  if (failing) badges.push({ text: tn("proxy.badge.failing", failing), kind: "warn" });
  const elsewhere = cs.filter((c) => c.found_elsewhere).length;
  if (elsewhere) badges.push({ text: tn("cubes.badge.elsewhere", elsewhere), kind: "warn" });
  if (state.found.length) badges.push({ text: tn("cubes.badge.found", state.found.length), kind: "warn" });
  cardBadges("sys-cubes", badges);
});

/**
 * serverEvent reads the server's proxy switch again while System settings
 * is shown, where a change event says proxy.enabled was set, here or
 * elsewhere, and at a resync of the stream (MassimoParts.serverEvent).
 */
export function serverEvent(ev: ServerEvent): void {
  if (!isShown("system")) return;
  if (ev.kind === "resync" || settingsChanged(ev).includes("proxy.enabled")) loadProxySetting();
}

/** MassimoParts.cubes, as index.ts declares it. */
export type CubesPart = typeof cubes;

// Cube settings draws its panel when it is shown, which loads what it
// shows; System settings draws its list, and the panels still open from
// before load what they would load when opened.
onView("cube", () => {
  msg("");
  cubes.render();
  // each showing loads what the panel shows, the page drawn again or not:
  // the place and the Cube may be what they were at the last showing
  const c = seen();
  pageLoaded = c ? c.serial : "";
  if (c) panelLoads(c.serial);
});
onView("system", () => {
  msg("");
  cubes.render();
  loadProxySetting();
  for (const c of state.cubes) {
    if (!cubeUI.of(c.serial).open) continue;
    loadDevices(c.serial);
    loadPairing(c.serial);
    loadCubeRooms(c.serial);
  }
});
