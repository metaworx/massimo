// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/help.tsx
 *
 * A setting's help as a part (helpParts of app.js): a labelled button
 * with the question mark that shows and hides the setting's explanation,
 * help.<key> of the texts, hidden until asked for. An explanation shown
 * stays shown wherever the part is drawn again or in another place, by
 * its key, until its button is pressed again. Which are shown is the
 * page's one set, which the plain help buttons keep too: a host that the
 * web page registers (helpHost, index.ts: helpOpen of app.js), so that
 * this file reads no global of that page and the apps' connect page can
 * take it. Where no host is registered the parts keep a set of their own.
 * A part draws again by a counter of its own, so that a key is drawn by
 * one side only, as every key is today. useHelp gives the pair, which a
 * field's row, a switch and a group of My profile draw alike. A button can
 * open a box of the caller's in place of an explanation (the "?" of the
 * messages' bar, toasthelp.tsx): HelpFloat says where the box's state is.
 */

import { signal } from "@preact/signals";
import type { Ref } from "preact";
import { IconButton } from "./icon";
import { useOwnId } from "./ownid";

/** Counts the parts' changes of the set shown, so that the parts that read it are drawn again. */
const changes = signal(0);

/** The keys of the explanations shown: the page's set once a host is registered, else the parts' own. */
let open = new Set<string>();

/** helpHost registers the page's set of the keys of the explanations shown (helpOpen of app.js); the web page's index.ts calls it, the app's page has none. */
export function helpHost(keys: Set<string>): void {
  open = keys;
}

/** shown says whether the explanation of key is shown, read as a signal. */
function shown(help: string): boolean {
  void changes.value;
  return open.has(help);
}

/**
 * HelpFloat is a box a HelpButton opens in place of an explanation: whether it
 * is open and what a press does (the caller's state), the button's ref, which
 * the box floats from, and what the tooltip says (title) where "What does
 * this do?" says too little; cls is added to the button's classes; inert
 * takes the button out of the Tab order and out of the page's tree while
 * the box lies over it and draws a button of its own in its place. toggle is
 * given the click, to tell a keyboard's from a pointer's.
 */
export interface HelpFloat {
  open: boolean;
  toggle: (ev: MouseEvent) => void;
  buttonRef?: Ref<HTMLButtonElement>;
  title?: string;
  cls?: string;
  inert?: boolean;
}

/**
 * HelpButton is the button that shows and hides the explanation of key, of the id given, named after label, the setting's name;
 * with box it opens that box instead, which id is the id of, and key is not read.
 */
export function HelpButton({ help = "", id, label, box }: { help?: string; id: string; label: string; box?: HelpFloat }) {
  const on = box ? box.open : shown(help);
  return (
    <IconButton symbol="icon-help" iconCls="hi" cls={(on ? "help-btn active" : "help-btn") + (box?.cls ? " " + box.cls : "")} label={t("help.button", { label })}
      title={box?.title ?? t("help.title")} buttonRef={box?.buttonRef} aria-controls={id} aria-expanded={on ? "true" : "false"}
      aria-haspopup={box ? "dialog" : undefined} inert={box?.inert ? true : undefined} onClick={(ev) => {
        if (box) {
          box.toggle(ev);
          return;
        }
        if (on) open.delete(help);
        else open.add(help);
        changes.value++;
      }} />
  );
}

/** HelpText is the explanation of key, with the id its button controls; hidden until its button shows it. */
export function HelpText({ help, id }: { help: string; id: string }) {
  return <p id={id} class={shown(help) ? "help-text" : "help-text hidden"}>{t("help." + help)}</p>;
}

/**
 * useHelp is a setting's or a group's help, by the key of its help: its
 * button, named after label, and its explanation, of an id of their own
 * (help-<key>-…); the caller draws the button where it belongs (after a
 * label, behind a group's last button) and the text under it.
 */
export function useHelp(help: string, label: string) {
  const id = "help-" + help + "-" + useOwnId();
  return { button: <HelpButton help={help} id={id} label={label} />, text: <HelpText help={help} id={id} /> };
}
