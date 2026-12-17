// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/icon.tsx
 *
 * An icon, a sign and a mark as parts, drawn once and updated in place
 * (an icon as iconEl of components.js draws one); and a button that is an
 * icon alone (IconButton, which iconButton of components.js is the plain
 * scripts' twin of). A mark is an element of
 * its own (use.mark), which is what blinks; it is made again only where
 * its state changes, and then starts its blinking where the mark of its
 * key first came (keepBlink), so that a mark that stays keeps its phase
 * by itself.
 */

import type { ButtonHTMLAttributes, Ref } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { useIcons } from "./look";

/**
 * APARTMENT_ICON is the symbol an apartment is shown by (the Cube choice, its entry and the House tile): the window, which reads as a flat;
 * not the house, which the Rooms button has beside the choice.
 */
export const APARTMENT_ICON = "icon-window";

/**
 * Icon is a small inline icon of a symbol of the page (iconEl); with mark,
 * the symbol is a mark (use.mark), which blinks where the page's style
 * makes it, as a sign's state that calls for a look; useId is its use
 * element's id, where the page names it.
 */
export function Icon({ symbol, cls, mark, useId }: { symbol: string; cls: string; mark?: boolean; useId?: string }) {
  return (
    <svg class={cls} aria-hidden="true">
      <use id={useId} href={"#" + symbol} class={mark ? "mark" : undefined} />
    </svg>
  );
}

/**
 * MarkUse is a mark's drawing, the triangle of a warning or the cross of
 * a failure; blink names it across the page (keepBlink). Give it a key of
 * its state, so that another state is another element.
 */
function MarkUse({ href, bad, blink }: { href: string; bad: boolean; blink?: string }) {
  const ref = useRef<SVGUseElement>(null);
  useLayoutEffect(() => {
    if (ref.current) keepBlink(ref.current, blink);
  }, [blink]);
  return <use ref={ref} href={"#" + href} class={bad ? "mark x" : "mark"} />;
}

/**
 * Sign is the icon of a kind of SIGNS in a state: "" or "ok"
 * plain, "warn" with a triangle, "bad" with a cross, coloured by the
 * state, in the drawing the person chose for the window and the radio
 * (it reads the choice itself); cls adds classes, blink names the mark across the page, and
 * label, where given, names the sign for a screen reader (a sign that
 * stands alone for a state), else it is hidden from one.
 */
export function Sign({ kind, state, cls, blink, label }: { kind: string; state: string; cls?: string; blink?: string; label?: string }) {
  useIcons(); // the drawing of the window and the radio is the person's choice
  const s = signOf(kind);
  const mark = (s as unknown as Record<string, string | undefined>)[state];
  return (
    <svg class={"ni sign" + (state ? " tone-" + state : "") + (cls ? " " + cls : "")} role={label ? "img" : undefined} aria-label={label}
      aria-hidden={label ? undefined : "true"}>
      <use href={"#" + (mark ? s.base : s.icon)} />
      {mark && <MarkUse key={mark} href={mark} bad={state === "bad"} blink={blink} />}
    </svg>
  );
}

/** Mark is a mark alone, for a badge or a list: "warn" or "bad". */
export function Mark({ state, blink }: { state: "warn" | "bad"; blink?: string }) {
  return (
    <svg class={"ni mark-sign tone-" + state} aria-hidden="true">
      <MarkUse key={state} href={state === "bad" ? "mark-x" : "mark-warn"} bad={state === "bad"} blink={blink} />
    </svg>
  );
}

/**
 * CountIcon is an icon with a number in its corner badge, hidden from a screen reader, which the label beside it
 * tells; cls is its class, which colours and places it.
 */
export function CountIcon({ symbol, n, cls }: { symbol: string; n: number; cls: string }) {
  return (
    <span class={cls} aria-hidden="true">
      <Icon symbol={symbol} cls="ni" />
      <b>{String(n)}</b>
    </span>
  );
}

/**
 * tipAttrs are the attributes of an icon-only element's tooltip (the page's
 * own, tooltip.tsx, in place of the browser's title): data-tip, which says
 * title where the element has one, else its name (label), and, where the
 * title says more than the name, aria-description, which keeps it for a
 * screen reader as the title did. IconButton and a menu's icon summary
 * (Dropdown's icon) take them, and so does a hand-built element that
 * IconButton cannot be (a button drawn by the style sheet alone).
 */
export function tipAttrs(label: string, title?: string): { "data-tip": string | undefined; "aria-description": string | undefined } {
  const tip = title || label;
  return { "data-tip": tip || undefined, "aria-description": tip === label ? undefined : tip };
}

/**
 * IconButton is a button that shows an icon alone (iconButton of
 * components.js): label names it for a screen reader and, without title,
 * is its tooltip; title is the tooltip where it says more than the name, and
 * then a screen reader has it as the button's description (tipAttrs). The
 * tooltip is the page's own (tooltip.tsx), not the browser's title. cls is
 * its class, iconCls the icon's ("ni" by default, "hi" for help's line
 * drawing), mark draws the symbol as a mark (Icon); glyph, in place of a
 * symbol, is a character of the text that the button is drawn as (a ×, a −,
 * a ⌃); buttonRef is the button's ref (a function component takes none of
 * its own); the other properties are the button's (an id, aria-expanded,
 * aria-controls, data- attributes, the handlers).
 */
export function IconButton({ symbol, glyph, label, title, cls, iconCls, mark, buttonRef, ...rest }: {
  label: string;
  title?: string;
  cls?: string;
  iconCls?: string;
  mark?: boolean;
  buttonRef?: Ref<HTMLButtonElement>;
} & ({ symbol: string; glyph?: undefined } | { symbol?: undefined; glyph: string })
  & Omit<ButtonHTMLAttributes<HTMLButtonElement>, "class" | "title" | "children" | "type">) {
  return (
    <button ref={buttonRef} type="button" class={cls} aria-label={label} {...tipAttrs(label, title)} {...rest}>
      {symbol ? <Icon symbol={symbol} cls={iconCls || "ni"} mark={mark} /> : glyph}
    </button>
  );
}
