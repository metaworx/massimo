// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/menu.tsx
 *
 * A menu that drops down, a details.menu whose list is a floating box
 * (popup.ts): one open at a time, under its button, the page scrolled to
 * make room, closed by a choice of one of its items, by Escape, by a click
 * outside it, by a change of page and by a sign-out; an item of a menu
 * (MenuItem); and the choice of one item (Picker), whose summary shows the
 * item chosen. The details is made once and kept, so that an open menu stays
 * open, and its items follow, when data comes in.
 */

import { createRef, type ComponentChildren, type Ref, type TargetedMouseEvent } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { Icon, tipAttrs } from "./icon";
import { float, type Floated } from "./popup";
import { busyProps } from "./question";
import type { Greyed } from "./tip";

/**
 * MENU_BUTTONS are the items of a menu whose items are its list's own buttons (MenuItem), for Dropdown's arrows: those
 * that are on, and not a button inside a row of the list, such as the copy icon of ☰'s version row.
 */
export const MENU_BUTTONS = ".menu-items > button:not(:disabled)";

/** mainMenuButton is the header's ☰ button, filled by the page's chrome (its Dropdown's summaryRef), for a part that gives the focus back there (the open server's Hide, ☰'s Create the owner…). */
export const mainMenuButton = createRef<HTMLElement>();

/**
 * onFloat makes a details.menu's list a floating box (popup.ts) while the
 * details is open, placed again, the page not scrolled, where its list
 * changes its size (new data in it), and closed at a click on any of its
 * buttons but one marked data-keep-open. sync takes a change of the details'
 * open at once, for a key that opens it (menuArrows of components.js), which
 * then gives the focus to an item; off takes the menu away.
 */
function onFloat(details: HTMLDetailsElement): { sync: () => void; off: () => void } {
  let floated: Floated | null = null;
  // a frame later: placing it sets its height, which the observer must not take within its own turn
  const grown = new ResizeObserver(() => requestAnimationFrame(() => floated?.place()));
  const off = () => {
    grown.disconnect();
    floated?.off();
    floated = null;
  };
  const sync = () => {
    if (details.open && !floated) {
      floated = float({
        button: () => details.querySelector<HTMLElement>(":scope > summary"),
        box: () => details.querySelector<HTMLElement>(":scope > .menu-items"),
        close: () => {
          details.open = false;
          sync();
        },
      });
      const list = details.querySelector(":scope > .menu-items");
      if (list) grown.observe(list);
    } else if (!details.open && floated) off();
  };
  // placed as it opens, before it is first drawn: the toggle event comes a task later, after a frame may
  // have drawn the list where the style sheet puts it
  const seen = new MutationObserver(sync);
  seen.observe(details, { attributes: true, attributeFilter: ["open"] });
  // and again after the other toggle listeners, which may fill the list
  details.addEventListener("toggle", () => {
    if (details.open) requestAnimationFrame(() => floated?.place(true));
  });
  // whether the click is on an item that closes the menu is read on its way down, before the item's own handler, which may take the item
  // out of the list (a row whose Put form opens leaves the menu its other items) and with it the way up to the item
  let closes = false;
  details.addEventListener("click", (ev) => {
    const b = (ev.target as Element).closest(".menu-items button");
    closes = !!b && !b.hasAttribute("data-keep-open");
  }, true);
  details.addEventListener("click", () => {
    if (closes) details.open = false;
    closes = false;
  });
  return {
    sync,
    off: () => {
      seen.disconnect();
      off();
    },
  };
}

/**
 * Dropdown is a details of the classes "menu" and cls (its id id): its
 * summary (summaryCls, its id summaryId, label its name for a screen
 * reader and, without title, its tooltip; without label it is named by
 * what it shows; with icon it shows an icon alone, so that its tooltip is
 * the page's own, which says label or title, and not the browser's:
 * tooltip.tsx) shows summary, its list (.menu-items and listCls) the
 * children; onClick sees every click in it, onOpen is told each time
 * it opens (a list that loads what it shows) and onClose each time it
 * closes (a list that keeps a timer while open). busy makes the summary turn
 * while a request sent from its list runs, as busyProps marks a button. With
 * arrows, a selector of its items, the arrow keys move between them
 * alone, a list, a field or a radio button in it keeping its own, and
 * closed ArrowDown and Alt+ArrowDown on its summary open it, the focus on
 * its first item (menuArrows of components.js); with focusCurrent opening
 * the menu puts the focus on the item marked aria-current, else on the
 * first, among arrows' items, or its list's buttons that are on without
 * arrows, and with arrows too it opens as a choice does, also at
 * Alt+ArrowUp and F4, the focus on that item at every key. A click
 * on any button of its list closes it, but on one marked keepOpen
 * (MenuItem); with focusBack such a click puts the focus on its summary
 * first, before the item acts (Dots). summaryRef holds its
 * summary, for an item whose result gives the focus back there (☰'s
 * Create the owner…). greyed (useTipOn, tip.tsx) makes it a menu that
 * cannot be used now: its summary greyed, its click and its arrow keys
 * opening nothing but the reason, and a menu left open closed.
 */
export function Dropdown({ id, cls, summaryId, summaryCls, summaryRef, label, title, icon, summary, listCls, arrows, focusCurrent, focusBack, busy, greyed, onClick, onOpen, onClose, children }: {
  id?: string;
  summaryRef?: Ref<HTMLElement>;
  cls?: string;
  summaryId?: string;
  summaryCls?: string;
  label?: string;
  title?: string;
  icon?: boolean;
  summary: ComponentChildren;
  listCls?: string;
  arrows?: string;
  focusCurrent?: boolean;
  focusBack?: boolean;
  busy?: boolean;
  greyed?: Greyed;
  onClick?: (ev: TargetedMouseEvent<HTMLDetailsElement>) => void;
  onOpen?: () => void;
  onClose?: () => void;
  children?: ComponentChildren;
}) {
  const ref = useRef<HTMLDetailsElement>(null);
  const opened = useRef(onOpen);
  opened.current = onOpen;
  const closed = useRef(onClose);
  closed.current = onClose;
  // biome-ignore lint/correctness/useExhaustiveDependencies: the listeners are added once to the details, which is made once; arrows, focusCurrent and focusBack are a menu's for its life, and listed they would add the listeners again.
  useLayoutEffect(() => {
    const details = ref.current;
    if (!details) return;
    const menu = onFloat(details);
    details.addEventListener("toggle", () => {
      const told = details.open ? opened.current : closed.current;
      if (told) told();
    });
    if (focusCurrent) {
      const among = arrows || ".menu-items button:not(:disabled)";
      details.addEventListener("toggle", () => {
        if (!details.open) return;
        const items = [...details.querySelectorAll<HTMLElement>(among)];
        const b = items.find((x) => x.getAttribute("aria-current") === "true") || items[0];
        if (b) b.focus();
      });
    }
    if (arrows) menuArrows(details, arrows, !!focusCurrent, menu.sync);
    // on its way down, before the item's own handler, which may open what takes the focus from the summary
    if (focusBack) {
      details.addEventListener("click", (ev) => {
        const b = (ev.target as Element).closest(".menu-items button");
        if (b && !b.hasAttribute("data-keep-open")) details.querySelector<HTMLElement>(":scope > summary")?.focus({ preventScroll: true });
      }, true);
    }
    return menu.off;
  }, []);
  const closedOff = !!greyed;
  useLayoutEffect(() => {
    if (closedOff && ref.current) ref.current.open = false;
  }, [closedOff]);
  const sum = summaryCls || "";
  const words = icon ? tipAttrs(label || "", title) : { title: title || label };
  return (
    <details ref={ref} id={id} class={cls ? "menu " + cls : "menu"} onClick={onClick}>
      <summary ref={summaryRef} id={summaryId} class={(busy ? sum + " busy" : sum) || undefined} {...words} aria-label={label}
        aria-busy={busy ? "true" : undefined} {...greyed}>{summary}</summary>
      <div class={listCls ? "menu-items " + listCls : "menu-items"}>{children}</div>
    </details>
  );
}

/**
 * MenuItem is a button of a menu's list: its
 * icon (an element such as a sign; with blank and no icon an empty place
 * of an icon's width, so that the labels line up), its label with icons
 * after it on its line where given, and under it in grey a second line
 * wherever sub is given, a text or elements, empty too (one that fills
 * once loaded), of the classes menu-item-sub and subCls; cls is the button's class, value its
 * data-value, current marks it aria-current ("page" for the entry of
 * the page shown, as ☰'s), busy makes it turn while the request it sent
 * runs (busyProps); keepOpen leaves its menu open after a click on it
 * (data-keep-open, which Dropdown reads), for an item
 * whose result shows in the list itself. id, title and aria are the
 * button's id, tooltip and name for a screen reader where the page names
 * them (☰'s entries), describedBy the id of an element that describes it (the
 * line that says why it is off), labelId the label's id, and after what follows the
 * label on its line, a mark at the item's end; data are its data-
 * attributes (the card a sections menu's item brings into view). greyed
 * (useTipOn, tip.tsx) makes it an item that cannot be used now, shown and
 * not hidden: aria-disabled, its reason as its description, and its click
 * showing the reason in a tip while the menu stays open. held is
 * aria-disabled too, its click the caller's to say why; an item has one of
 * the two at a time. buttonRef holds
 * the button, and box is the floating box it opens (float.tsx), by its id
 * and whether it is open, for an item with a box of its own.
 */
export function MenuItem({ id, data, icon, blank, label, labelId, icons, after, sub, subCls, cls, title, aria, describedBy, value, current, disabled, held, busy, keepOpen, greyed, buttonRef, box, onClick }: {
  id?: string;
  data?: Record<string, string>;
  icon?: ComponentChildren;
  blank?: boolean;
  label: string;
  labelId?: string;
  icons?: ComponentChildren;
  after?: ComponentChildren;
  sub?: ComponentChildren;
  subCls?: string;
  cls?: string;
  title?: string;
  aria?: string;
  describedBy?: string;
  value?: string;
  current?: boolean | "page";
  disabled?: boolean;
  held?: boolean;
  busy?: boolean;
  keepOpen?: boolean;
  greyed?: Greyed;
  buttonRef?: Ref<HTMLButtonElement>;
  box?: { id: string; open: boolean };
  onClick?: () => void;
}) {
  const name = icons ? (
    <span class="menu-item-line">
      <span id={labelId} class="menu-item-label">{label}</span>
      <span class="menu-item-icons">{icons}</span>
    </span>
  ) : <span id={labelId} class="menu-item-label">{label}</span>;
  const b = busyProps(cls || "", !!busy, disabled);
  const attrs: Record<string, string> = {};
  for (const [k, v] of Object.entries(data || {})) attrs["data-" + k] = v;
  return (
    <button ref={buttonRef} type="button" id={id} {...attrs} class={b.class || undefined} title={title || undefined} aria-label={aria || undefined} aria-describedby={greyed ? greyed["aria-describedby"] : describedBy} data-value={value} disabled={b.disabled}
      aria-busy={b["aria-busy"]} aria-current={current === "page" ? "page" : current ? "true" : undefined} data-keep-open={keepOpen || greyed ? "" : undefined}
      aria-disabled={greyed || held ? "true" : undefined} aria-haspopup={box ? "dialog" : undefined} aria-expanded={box ? (box.open ? "true" : "false") : undefined}
      aria-controls={box?.id} onClick={greyed ? greyed.onClick : onClick}>
      {icon || (blank && <span class="menu-icon-none" />)}
      {sub !== undefined ? <span class="menu-item-text">{name}<span class={subCls ? "menu-item-sub " + subCls : "menu-item-sub"}>{sub}</span></span> : name}
      {after}
    </button>
  );
}

/**
 * An entry of a Picker's list: an item to choose, by its value, with its
 * icon, label, the icons after it, its grey second line, and whether it
 * cannot be chosen; or a group's heading; or a separator.
 */
export type PickEntry =
  | { value: string; label: string; sub?: string; icon?: ComponentChildren; icons?: ComponentChildren; disabled?: boolean }
  | { group: string }
  | { separator: true };

/**
 * Picker makes a menu the choice of one item, where a select could not show the chosen item's name
 * alone while its list shows more: its summary shows shown's icon and
 * label (the icon alone where a phone's width hides the label), its tooltip,
 * the page's own, shown.title and its name for a screen reader
 * shown.aria; its list the entries, the item of value marked current. A
 * click on an item calls onPick with its value; the arrow keys move
 * between the items that can be chosen, ArrowDown, Alt+ArrowDown,
 * Alt+ArrowUp and F4 open it closed, and opening puts the focus on the
 * chosen one; a choice puts the focus back on the summary. id, cls,
 * summaryId and summaryCls are the Dropdown's.
 */
export function Picker({ id, cls, summaryId, summaryCls, entries, value, onPick, onOpen, shown }: {
  id?: string;
  cls?: string;
  summaryId?: string;
  summaryCls?: string;
  entries: PickEntry[];
  value: string;
  onPick: (value: string) => void;
  /** Told each time the list opens, as Dropdown's onOpen is. */
  onOpen?: () => void;
  shown: { icon?: ComponentChildren; label: string; title?: string; aria?: string };
}) {
  const blank = entries.some((e) => "value" in e && !!e.icon);
  return (
    <Dropdown id={id} cls={cls} summaryId={summaryId} summaryCls={summaryCls} label={shown.aria || shown.label} title={shown.title || shown.label}
      icon arrows={MENU_BUTTONS} focusCurrent focusBack onOpen={onOpen} summary={
        <>
          <span class="picker-icon">{shown.icon}</span>
          <span class="picker-label">{shown.label}</span>
          <Icon symbol="icon-chevron-down" cls="ni caret" />
        </>
      }>
      {entries.map((e, i) => {
        if ("group" in e) return <p key={"group:" + e.group} class="menu-group">{e.group}</p>;
        if ("separator" in e) return <hr key={"sep:" + i} class="menu-sep" />;
        return <MenuItem key={e.value} value={e.value} icon={e.icon} blank={blank} label={e.label} icons={e.icons} sub={e.sub || undefined}
          current={e.value === value} disabled={e.disabled} onClick={() => onPick(e.value)} />;
      })}
    </Dropdown>
  );
}
