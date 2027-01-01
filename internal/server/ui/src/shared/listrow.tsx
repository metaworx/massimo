// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/listrow.tsx
 *
 * A list row's head as one shared part (AP Dropdowns v1.5, Block 19): an
 * icon, a title, badges and the menu ⋯, with a sub-line under them, in the
 * one order and with the ⋯ always the right-most item of the head, stated
 * once in style.css (.list-row-head). The icon is named for a screen reader
 * where the caller gives it a label (iconLabel), else it is decorative, hidden
 * from one (D60-A). RowHead is the head alone; ListRow is
 * the root of a row, the head, what follows it and the row's focus (the
 * hand-over of a row that goes with the focus in it, and the focus back on
 * ⋯ as a box that held it closes). The app's server row draws RowHead
 * through its own part (serverhead.tsx). It reads no global of the web page
 * and imports from the parts of the apps' connect page alone, so that
 * connect-parts.js holds it.
 *
 * A redraw is an update in place: every slot of the markup keeps its place
 * among its parent's children, a slot left out being null there, so that a
 * redraw with other props keeps the nodes, the focus on ⋯ and an open ⋯.
 */

import { type ComponentChildren, Fragment, type Ref, toChildArray } from "preact";
import { useCallback, useRef } from "preact/hooks";
import { Dots } from "./dots";
import { useFocusReturn, useHandover } from "./handover";
import { Icon } from "./icon";

/**
 * What a row's head draws. The nodes (title, badges, sub) are the caller's,
 * drawn with the classes it has; the part places them.
 */
export interface RowHeadProps {
  /** A sprite symbol, drawn before the title in a span of the class iconCls; none, none drawn. */
  icon?: string;
  /** The icon's own class, beside the part's list-row-icon. */
  iconCls?: string;
  /** The icon's name for a screen reader and its tooltip (title and aria-label of its span, whose role is img); none, or the empty text, and the icon is decorative: its span is aria-hidden, with no role, title or aria-label. */
  iconLabel?: string;
  /** The title: first in the who. A text (the plain code's) is drawn in a span of the classes titleCls and list-row-title; a node is drawn as it is. */
  title: ComponentChildren;
  /** The badges: after the title in the who. */
  badges?: ComponentChildren;
  /** The sub-line: under the head, in the row; inside the button, and so phrasing content, with main "button". A text is drawn in a span of the classes subCls and list-row-sub; a node is drawn as it is. */
  sub?: ComponentChildren;
  /** The classes of the span that a title given as text is drawn in, before the part's list-row-title; none for a title given as a node. */
  titleCls?: string;
  /** The classes of the span that a sub-line given as text is drawn in, before the part's list-row-sub; none for a sub-line given as a node. */
  subCls?: string;
  /** The ⋯'s items, MenuItems of the caller's, Dots' children: none drawn, no ⋯. */
  items?: ComponentChildren;
  /** The ⋯'s name for a screen reader, after what it acts on. */
  label?: string;
  /** Turns ⋯ while a request sent from it runs. */
  busy?: boolean;
  /** ⋯'s button, which a question or a form of the caller's floats from and gives the focus back to. */
  menuRef?: Ref<HTMLElement>;
  /** Dots' cls: the class of ⋯'s details. */
  menuCls?: string;
  /** Dots' summaryCls: the class of ⋯'s button. */
  menuSummaryCls?: string;
  /** Told as ⋯'s menu opens (true) and closes (false): for a row that reads what its items show only while the menu is open. */
  onMenu?: (open: boolean) => void;
  /** "plain" where not given; "button" puts the icon, the title, the sub-line and the badges into ONE button, onOpen its click, with ⋯ beside it, never inside. */
  main?: "plain" | "button";
  /** What the button of main "button" does. */
  onOpen?: () => void;
  /** The button's own class, beside the part's list-row-open. */
  openCls?: string;
  /** The head's class, beside the part's list-row-head. */
  headCls?: string;
  /** The who's class, beside the part's list-row-who. */
  whoCls?: string;
}

/** The row's own ⋯, which a ListRow's hand-over looks for under the row where its caller names no other. */
const OWN_DOTS = ":scope > .list-row-head > details.dots > summary";

/** No element to give the focus to besides the siblings' ⋯. */
const NOWHERE = (): HTMLElement[] => [];

/** join is the classes that are given, in order, as one attribute's text. */
function join(...names: (string | undefined)[]): string {
  return names.filter(Boolean).join(" ");
}

/** give hands an element to a ref of either kind. */
function give<T>(ref: Ref<T> | undefined, el: T | null): void {
  if (typeof ref === "function") ref(el);
  else if (ref) ref.current = el;
}

/**
 * drawn says whether items draw anything: a fragment of children that are
 * all false counts as none, as Dots' own check does not see it, so that the
 * caller may give its items as one fragment.
 */
function drawn(items: ComponentChildren): boolean {
  return toChildArray(items).some((c) => typeof c !== "object" || c.type !== Fragment || drawn((c.props as { children?: ComponentChildren }).children));
}

/**
 * wrapped draws a text, the plain code's title or sub-line, in a span of the
 * classes the caller gives and the part's own, so that the caller can style
 * it as it styles its own markup (the app's server name and address). A node
 * is drawn as it is: a caller of the parts gives its own element, which
 * gains no wrapper, and the empty text draws nothing.
 */
function wrapped(node: ComponentChildren, own: string, cls?: string): ComponentChildren {
  if (typeof node !== "string" && typeof node !== "number") return node;
  return node === "" ? null : <span class={join(cls, own)}>{node}</span>;
}

/**
 * RowHead is a row's head, left to right: the icon, the who (the title, then
 * the badges), and ⋯, the right-most item. In the plain mode the sub-line
 * follows the head, a sibling of it; with main "button" the icon and, in a
 * column beside it, the who and the sub-line are the content of one button,
 * which fills the head up to ⋯. The ⋯ stays a sibling of the button: a
 * button holds no other control.
 */
export function RowHead({ icon, iconCls, iconLabel, title, titleCls, badges, sub, subCls, items, label, busy, menuRef, menuCls, menuSummaryCls, onMenu, main, onOpen, openCls, headCls, whoCls }: RowHeadProps) {
  const name = wrapped(title, "list-row-title", titleCls);
  const line = wrapped(sub, "list-row-sub", subCls);
  // a named icon is an image (role img, with its title); one without a name is decorative, as an image with no name is a failure (axe: role-img-alt); one span either way, so that a label that comes or goes is an update in place
  const named = !!iconLabel;
  const mark = icon ? (
    <span class={join(iconCls, "list-row-icon")} role={named ? "img" : undefined} title={named ? iconLabel : undefined} aria-label={named ? iconLabel : undefined} aria-hidden={named ? undefined : "true"}>
      <Icon symbol={icon} cls="ni" />
    </span>
  ) : null;
  const who = (
    <span class={join(whoCls, "list-row-who")}>
      {name}
      {badges}
    </span>
  );
  const menu = (
    <Dots label={label || ""} cls={menuCls} summaryCls={menuSummaryCls} summaryRef={menuRef} busy={busy}
      onOpen={onMenu && (() => onMenu(true))} onClose={onMenu && (() => onMenu(false))}>
      {drawn(items) ? items : null}
    </Dots>
  );
  if (main === "button") {
    return (
      <div class={join(headCls, "list-row-head")}>
        <button type="button" class={join(openCls, "list-row-open")} onClick={onOpen}>
          {mark}
          <span class="list-row-text">
            {who}
            {line}
          </span>
        </button>
        {menu}
      </div>
    );
  }
  return (
    <>
      <div class={join(headCls, "list-row-head")}>
        {mark}
        {who}
        {menu}
      </div>
      {line}
    </>
  );
}

/** What a ListRow draws: its head's, and its root's. */
export interface ListRowProps extends RowHeadProps {
  /** The root's element: "div" where not given, "li" or "form". */
  as?: "div" | "li" | "form";
  /** The root's classes, which come first, the part's list-row after them. */
  cls?: string;
  /** The root's element, for a caller that reads it (a form's useForm ref, a fallback that looks for the tile around). */
  rootRef?: Ref<HTMLElement>;
  /** The root's other attributes: data-…, a form's onSubmit, its useForm props except the ref. */
  rootProps?: Record<string, unknown>;
  /** The selector of the row's ⋯, read with the row as its :scope by the hand-over; the head's own where not given. */
  dots?: string;
  /** Where the focus goes where the row goes with it and no sibling's ⋯ can have it, in order (useHandover's fallback). */
  fallback?: () => (HTMLElement | null | undefined)[];
  /** True while a box that holds the focus is open in the row (a repairs box): as it turns off, the focus goes back to ⋯ (useFocusReturn). */
  focusBack?: boolean;
  /** What follows the head and its sub-line. */
  children?: ComponentChildren;
}

/**
 * ListRow is a row of a list: the root, its head (RowHead), then its
 * children. A row that goes from the page with the focus in it, on ⋯, on an
 * item of its menu or in a box that floats from it, gives it to the next
 * row's ⋯, else the one before's, else to what fallback gives
 * (useHandover); where focusBack, the focus goes back to ⋯ as the box that
 * held it turns off (useFocusReturn).
 */
export function ListRow({ as, cls, rootRef, rootProps, dots, fallback, focusBack, children, menuRef, ...head }: ListRowProps) {
  const root = useRef<HTMLElement | null>(null);
  const button = useRef<HTMLElement | null>(null);
  const rootIs = useCallback((el: HTMLElement | null) => {
    root.current = el;
    give(rootRef, el);
  }, [rootRef]);
  const buttonIs = useCallback((el: HTMLElement | null) => {
    button.current = el;
    give(menuRef, el);
  }, [menuRef]);
  useHandover(root, { dots: dots || OWN_DOTS, fallback: fallback || NOWHERE });
  useFocusReturn(!!focusBack, root, button);
  const Root = (as || "div") as "div";
  return (
    <Root ref={rootIs} class={join(cls, "list-row")} {...(rootProps as object)}>
      <RowHead {...head} menuRef={buttonIs} />
      {children}
    </Root>
  );
}

/** A badge as the app's server row gives it, data the part draws as a Badge: its kind (ok, warn, bad, mode, …), its text and its tooltip. */
export interface RowBadge {
  kind: string;
  text: string;
  title?: string;
}
