// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/house/menubox.tsx
 *
 * The menu of a badge or an entry of the page Room settings (AP HouseSettings,
 * Block 7): a menu of shared/menu.tsx whose list is drawn while it is open,
 * whose items keep it open until they close it (a refusal is said in it),
 * and whose keys are the arrows, Home and End; Escape is popup.ts'. A choice
 * gives the focus back to the button that opened it, or, where that is gone,
 * to the card's button, as does a badge or an entry that goes while its menu
 * is open. An item that would change a Cube being sent to says why
 * (shared/runlock.tsx).
 */

import type { ComponentChildren } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { Icon } from "../shared/icon";
import { Dropdown } from "../shared/menu";
import { type Lock, useLock } from "../shared/runlock";
import { useLook } from "../shared/look";

/** What the items of an open menu do with it. */
export interface Opened {
  /** Closed, the focus back where it was opened. */
  done: () => void;
  /** Closed, and why the settings of the Cube that holds the item cannot be changed said at its button. */
  held: (serial: string) => void;
}

/**
 * refocus puts the focus on the button of key, else on the card's fold, else
 * on the page's heading; lost, only where the focus is on the page's body by
 * then: where the user put it elsewhere, it stays.
 */
export function refocus(key: string, card: string, lost = false): void {
  window.setTimeout(() => {
    if (lost && document.activeElement && document.activeElement !== document.body) return;
    const at = (selector: string) => document.querySelector<HTMLElement>("#roomsettings " + selector);
    (at(`[data-key="${CSS.escape(key)}"] summary`) || at(`[data-card="${card}"] .section-fold`) || at("h2"))?.focus();
  });
}

const ITEMS = ".menu-items :is(button, input, select)";

/**
 * MenuBox is the menu of id in the card named, summary its button's content
 * beside its caret and cls its button's classes.
 */
export function MenuBox({ id, card, cls, summary, children }: {
  id: string;
  card: string;
  cls: string;
  summary: ComponentChildren;
  children: (menu: Opened) => ComponentChildren;
}) {
  useLook();
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLSpanElement>(null);
  const want = useRef<"first" | "last" | null>(null);
  const [heldBy, setHeldBy] = useState("");
  const lock: Lock = useLock(heldBy);
  const opening = useRef(false);
  opening.current = open;
  const said = useRef(false);
  const items = () => [...(box.current?.querySelectorAll<HTMLElement>(ITEMS) || [])];
  const button = () => box.current?.querySelector<HTMLElement>("summary") as HTMLElement;
  const close = () => {
    const details = box.current?.querySelector("details");
    if (details) details.open = false;
  };
  useLayoutEffect(() => {
    if (!open || !want.current) return;
    const all = items();
    all[want.current === "first" ? 0 : all.length - 1]?.focus();
    want.current = null;
  });
  // gone with its menu open, or the lock's box gone with the focus in it: the focus is not left on the body
  // biome-ignore lint/correctness/useExhaustiveDependencies: at the unmount alone
  useLayoutEffect(() => () => {
    if (opening.current) refocus(id, card, true);
  }, []);
  useLayoutEffect(() => {
    if (said.current && !lock.hint && (!document.activeElement || document.activeElement === document.body)) refocus(id, card);
    said.current = !!lock.hint;
  });
  const keys = (ev: KeyboardEvent) => {
    if (!["ArrowDown", "ArrowUp", "Home", "End"].includes(ev.key) || ev.altKey || ev.ctrlKey || ev.metaKey) return;
    const details = box.current?.querySelector("details");
    const target = ev.target as HTMLElement;
    if (!details) return;
    if (!details.open) {
      if (target !== button()) return;
      ev.preventDefault();
      want.current = ev.key === "ArrowUp" || ev.key === "End" ? "last" : "first";
      details.open = true;
      return;
    }
    if (target.matches("input, select")) return; // a field keeps its own keys
    ev.preventDefault();
    const all = items();
    const i = all.indexOf(document.activeElement as HTMLElement);
    const to = ev.key === "Home" ? 0 : ev.key === "End" ? all.length - 1
      : i < 0 ? (ev.key === "ArrowUp" ? all.length - 1 : 0) : (i + (ev.key === "ArrowUp" ? -1 : 1) + all.length) % all.length;
    all[to]?.focus();
  };
  const opened: Opened = {
    done() {
      close();
      refocus(id, card);
    },
    held(serial) {
      setHeldBy(serial);
      close();
      button().focus(); // the box takes the focus from the badge's button, not from an item no longer shown
      lock.press(button());
    },
  };
  return (
    <span ref={box} class="sd-menu-box" data-key={id} onKeyDown={keys}>
      <Dropdown cls="sd-menu" summaryCls={cls} summary={<><span class="sd-text">{summary}</span><Icon symbol="icon-chevron-down" cls="ni caret" /></>} onOpen={() => setOpen(true)} onClose={() => setOpen(false)}>
        {open && children(opened)}
      </Dropdown>
      {lock.hint}
    </span>
  );
}
