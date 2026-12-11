// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/tip.tsx
 *
 * A tip: a button with a short label, which shows a text under itself
 * while open, such as the label's full term (a room tile's IS and SET).
 * The button is named by its label and then the text, "IS measured
 * temperature", so that its name holds what it shows (WCAG 2.5.3) and
 * what it opens; the text's box gives its text to the name while
 * hidden too, as a name's parts named by id do. A tip is a popup
 * (popup.ts): one tip or other popup is open at a time, and one with the
 * page's menus: the click that opens a tip closes an open menu, as every
 * click outside a menu does (dropdown of components.js), and a menu that
 * opens, by a click, by the keyboard or by the page's code, closes the
 * tip. Escape closes it and nothing else, and a click outside it closes
 * it too, as a sign-out does. The button says whether the tip is open
 * (aria-expanded) and names the text as what it controls; the button
 * and Escape leave the focus on it. A tip is no menu: it has no items
 * and takes no focus.
 *
 * useTipOn gives buttons that are there already such a tip, for those
 * that cannot be used now and say why (a room tile's AUTO, a tab of its
 * configuration): they are greyed with aria-disabled, not disabled, which
 * would swallow the click that shows the reason.
 */

import type { ComponentChildren, TargetedEvent } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { hid } from "./cls";
import { placePopup, placeUnder, usePopup } from "./popup";

/**
 * Tip is a button of the classes tip-btn and cls, its content the
 * children (an icon) and then label, its short label, in a span of the
 * class labelCls; named by label and then text (aria-labelledby), and
 * text in a small box under it while the tip is open; a click on the
 * button opens and closes it, as Enter and Space do.
 */
export function Tip({ text, label, labelCls, cls, children }: {
  text: string;
  label: string;
  labelCls?: string;
  cls?: string;
  children?: ComponentChildren;
}) {
  const wrap = useRef<HTMLSpanElement>(null);
  const box = useRef<HTMLSpanElement>(null);
  const place = () => {
    if (box.current) placePopup(box.current);
  };
  const { id, open, toggle } = usePopup("tip", { within: () => [wrap.current], place });
  // biome-ignore lint/correctness/useExhaustiveDependencies: text is not read, but listed so that the box is placed again where its text changed (the language); it is placed as it opens, before it is drawn.
  useLayoutEffect(() => {
    if (open && box.current) placePopup(box.current);
  }, [open, text]);
  return (
    <span ref={wrap} class="tip">
      <button type="button" class={cls ? "tip-btn " + cls : "tip-btn"} aria-labelledby={id + "-label " + id} aria-expanded={open ? "true" : "false"}
        aria-controls={id} onClick={toggle}>{children}<span id={id + "-label"} class={labelCls}>{label}</span></button>
      <span ref={box} id={id} class={"tip-text" + hid(!open)}>{text}</span>
    </span>
  );
}

/**
 * Greyed is what a button that is there takes while it cannot be used,
 * its onClick in place of what it does: aria-disabled, the reason as its
 * description, and the click that shows it in a tip.
 */
export interface Greyed {
  "aria-disabled": "true";
  "aria-describedby": string;
  onClick: (ev: TargetedEvent<HTMLElement>) => void;
}

/**
 * useTipOn is a tip with text for buttons that are there already, which
 * cannot be used now: greyed, spread on each, opens it under the button
 * pressed, by a click, a tap, Enter or Space, and the same button closes
 * it again; the click goes no further than that, a summary's menu staying
 * closed. box is the tip's, drawn once near the buttons, "" for text
 * leaving it out. It is a popup (popup.ts) like a Tip, one open at a time,
 * Escape and a click outside closing it, the focus staying on the button.
 * It follows its button: placed again at every drawing while open, and
 * what holds the box is what it is placed against meanwhile (style.css),
 * so that it moves along where something above that grows.
 */
export function useTipOn(text: string): { greyed: Greyed; box: ComponentChildren } {
  const box = useRef<HTMLSpanElement>(null);
  const at = useRef<HTMLElement | null>(null);
  const place = () => {
    if (box.current && at.current) placeUnder(box.current, at.current);
  };
  const { id, open, toggle, close } = usePopup("why", { within: () => [at.current, box.current], place });
  // placed as it opens, before it is drawn, and again at every drawing while open: what lies above its button comes and goes (a tile's line that its commands are refused), and its text follows the language
  useLayoutEffect(() => {
    if (open) place();
  });
  // nothing left to say: the buttons can be used again
  // biome-ignore lint/correctness/useExhaustiveDependencies: close is made at every drawing; the tip is closed where its text goes, and nowhere else.
  useLayoutEffect(() => {
    if (!text) close();
  }, [text]);
  return {
    greyed: {
      "aria-disabled": "true",
      "aria-describedby": id,
      onClick: (ev) => {
        ev.preventDefault(); // a summary's click would open its menu
        const b = ev.currentTarget;
        if (open && at.current === b) {
          close();
          return;
        }
        at.current = b;
        if (open) place();
        else toggle();
      },
    },
    box: text ? <span ref={box} id={id} class={"tip-text tip-on" + hid(!open)}>{text}</span> : null,
  };
}
