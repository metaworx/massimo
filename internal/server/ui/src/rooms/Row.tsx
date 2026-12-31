// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/rooms/Row.tsx
 *
 * Home's row (AP HomePage v1.1, Block 7), kept at the top under the header
 * as the settings pages' rows are (chrome/Bar.tsx): the page's title, then,
 * with several Cubes, an entry per card that fits and, at the right end,
 * the sections menu with every card, in the order of the cards
 * (shared/order.ts). An entry wraps out of the row where it has no room
 * and is then hidden, from the Tab order and a screen reader too; on a
 * phone none is shown. An entry, of the row or of the menu, opens its
 * card and brings it into view (rooms part, showCard). The entry of the
 * card in view is filled: the last card whose top has passed under this
 * row, the first before any has, as the settings pages' list marks, and
 * the card asked for, while it is in sight, until the person scrolls.
 * Where that card has no room for its entry in the row, the list's button
 * is filled instead; on a phone, where the row never has entries, the list
 * alone marks it. Marking scrolls nothing and changes no size. With one
 * Cube, with an apartment shown and for a user limited to apartments, the row
 * is the title alone, not kept at the top. The title is "Apartments" where an
 * apartment is shown and for a user limited to apartments, else "Cubes"; before
 * who is in is known there is none, so that a limited user reads "Cubes" at no
 * moment (AP Apartments v1.6).
 */

import { signal } from "@preact/signals";
import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import { CubeIcon } from "../model/cube";
import { Icon } from "../shared/icon";
import { useLang } from "../shared/lang";
import { useLook } from "../shared/look";
import { cubelessOf, me } from "../shared/me";
import { Dropdown, MENU_BUTTONS, MenuItem } from "../shared/menu";
import { orderedCubes } from "../shared/order";
import { isShown, page } from "../shared/pages";

/** The card asked for last, by its Cube, "" once the person has scrolled or pressed elsewhere. */
const asked = signal("");

/** askCard says which card was brought into view on request, whose entry stays filled while it is in sight. */
export function askCard(serial: string): void {
  asked.value = serial;
}

/** What a person does that may scroll the page, after which the card asked for counts no longer. */
const BY_HAND = ["wheel", "touchstart", "keydown", "pointerdown"];

/** show opens the card and reads its rooms where it opens now, as its head's button does, brings it into view and gives its head the focus. */
function show(serial: string): void {
  window.MassimoParts.rooms.showCard(serial, true);
}

/** Row is the row; it follows the page's scrolling and size. */
export function Row() {
  useLook();
  useLang();
  const ref = useRef<HTMLDivElement>(null);
  const nav = useRef<HTMLElement>(null);
  // an apartment shown, or a limited user: the title alone, the Cubes' cards not shown
  const apart = !!state.apt || cubelessOf();
  const word = me.value ? t(apart ? "apartments.title" : "home.title") : "";
  const cubes = apart ? [] : orderedCubes();
  const several = cubes.length > 1;
  // an apartment chosen drops the card asked for
  useEffect(() => {
    if (apart) asked.value = "";
  }, [apart]);
  const shown = page.value === "tiles";
  const [inView, setInView] = useState("");
  const [elsewhere, setElsewhere] = useState(false);
  const want = asked.value;

  const mark = useRef(() => {});
  mark.current = () => {
    const bar = ref.current;
    if (!bar || !several || !isShown("tiles")) return;
    const cards = [...document.querySelectorAll<HTMLElement>("#rooms .cube-card:not(.hidden)")];
    if (!cards.length) return;
    const under = bar.getBoundingClientRect().bottom;
    const line = under + 24;
    let best = cards[0];
    for (const card of cards) if (card.getBoundingClientRect().top <= line) best = card;
    const wanted = asked.peek();
    if (wanted) {
      const card = cards.find((c) => c.dataset.cube === wanted);
      const box = card?.getBoundingClientRect();
      if (card && box && box.bottom > under && box.top < innerHeight) best = card;
    }
    setInView(best.dataset.cube || "");
  };
  // hidden: the entries that wrapped out of the row's one line; elsewhere:
  // the card in view is one of them
  const fit = useRef(() => {});
  fit.current = () => {
    const box = nav.current;
    if (!box?.offsetParent) {
      setElsewhere(false);
      return;
    }
    const top = box.querySelector<HTMLElement>(".bar-strut")?.offsetTop ?? 0;
    for (const b of box.querySelectorAll<HTMLElement>(".cube-entry")) b.classList.toggle("over", b.offsetTop > top);
    setElsewhere(!!box.querySelector(".cube-entry.current.over"));
  };

  useEffect(() => {
    let frame = 0;
    const later = () => {
      if (!frame) frame = requestAnimationFrame(() => {
        frame = 0;
        mark.current();
      });
    };
    const released = (ev: Event) => {
      if (!(ev.target instanceof Node && ref.current?.contains(ev.target))) asked.value = "";
    };
    addEventListener("scroll", later, { passive: true });
    addEventListener("resize", later);
    for (const ev of BY_HAND) addEventListener(ev, released, { passive: true });
    // a card opened, closed, read or moved changes what is in view without a scroll
    const grown = new ResizeObserver(later);
    const rooms = document.getElementById("rooms");
    if (rooms) grown.observe(rooms);
    return () => {
      removeEventListener("scroll", later);
      removeEventListener("resize", later);
      for (const ev of BY_HAND) removeEventListener(ev, released);
      grown.disconnect();
      cancelAnimationFrame(frame);
    };
  }, []);

  // the entries measured again after every drawing and at every change of their room
  useLayoutEffect(() => fit.current());
  // biome-ignore lint/correctness/useExhaustiveDependencies: marked again as the page is shown, another card is asked for and the cards change places; mark reads the page itself.
  useEffect(() => mark.current(), [shown, want, cubes.map((c) => c.serial).join(" ")]);
  // biome-ignore lint/correctness/useExhaustiveDependencies: several is when the entries appear and go; the observer is set anew then.
  useLayoutEffect(() => {
    const box = nav.current;
    if (!box) return;
    const ro = new ResizeObserver(() => fit.current());
    ro.observe(box);
    return () => ro.disconnect();
  }, [several]);
  // the row's height for the cards' scroll margin, written while this page is shown: none where the row is not kept at the top
  // biome-ignore lint/correctness/useExhaustiveDependencies: written again as the page is shown; the height is read from the drawing.
  useLayoutEffect(() => {
    const bar = ref.current;
    if (!bar) return;
    const set = () => {
      if (isShown("tiles") && bar.offsetHeight) document.documentElement.style.setProperty("--bar-h", (several ? bar.offsetHeight : 0) + "px");
    };
    set();
    const ro = new ResizeObserver(set);
    ro.observe(bar);
    return () => ro.disconnect();
  }, [shown, several]);

  const nameOf = (c: (typeof cubes)[number]) => c.name || c.serial;
  return (
    <div ref={ref} class={"page-bar cube-bar" + (several ? "" : " alone")}>
      {word && <h2 id="rooms-title" class="home-title" tabindex={-1}>{word}</h2>}
      {several && (
        <nav ref={nav} class="cube-entries" aria-label={t("home.title")}>
          <span class="bar-strut" />
          {cubes.map((c) => (
            <button key={c.serial} type="button" class={"page-link cube-entry" + (inView === c.serial ? " current" : "")} data-cube={c.serial}
              aria-current={inView === c.serial ? "true" : undefined} onClick={() => show(c.serial)}>
              <CubeIcon />
              <span class="page-link-label">{nameOf(c)}</span>
            </button>
          ))}
        </nav>
      )}
      {several && (
        <Dropdown cls={"sec-menu" + (elsewhere ? " marked" : "")} label={t("home.title")} title={t("home.title")} icon summary={<Icon symbol="icon-list" cls="ni" />} arrows={MENU_BUTTONS}>
          {cubes.map((c) => (
            <MenuItem key={c.serial} cls="toc-link cube-toc" data={{ cube: c.serial }} current={inView === c.serial} icon={<CubeIcon />} label={nameOf(c)} onClick={() => show(c.serial)} />
          ))}
        </Dropdown>
      )}
    </div>
  );
}
