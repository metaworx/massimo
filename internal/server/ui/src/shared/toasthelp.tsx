// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toasthelp.tsx
 *
 * The help about the messages at the page's foot (AP UiCleanup, D94-A, Block
 * 13): the "?" at the left end of the bar (toastbar.tsx, the app's
 * HelpButton opening a box in place of an explanation) opens a box above it
 * (Float, opened upward, its left edge in line with the button's), up to the
 * room above the bar, or the whole window where less than HELP_ROOM px are
 * free, scrolling inside. It follows the bar through its moves, closes with
 * it, and closes by the "?" again, by Escape and by a press outside, the
 * focus going back to the button where it was in the box or nowhere; all
 * times stand while it is open (D90-A, the store's setHelp).
 *
 * Its text says what the messages are, how long they stay, what the user can
 * do with them, what the time line, the pile and the buttons of the bar are:
 * headed lists, each kind with its sign, the lines and the buttons with a
 * sample of their own looks and the same symbols as the buttons. The numbers
 * in it come from the constants of toastconst.ts and from the settings
 * "Shown in full" and "Messages stay until closed", so that a change of one
 * changes the text; the line about less motion comes where the system asks
 * for less. The box is the column's, drawn beside it as Clear all's box is
 * (toastclear.tsx), and is no result line or card: the tests that count
 * cards find none of it.
 */

import { effect, signal, untracked } from "@preact/signals";
import { type ComponentChildren, createRef } from "preact";
import { useLayoutEffect } from "preact/hooks";
import { Float } from "./float";
import { Icon } from "./icon";
import { useLang } from "./lang";
import { placePopups } from "./popup";
import { DURATIONS, EDGES, GUARD_MS, HELP_ROOM, HOLD_MOST_MS, PRESS_MS, ROUND_MS } from "./toastconst";
import { ToastSign } from "./toastsign";
import { TOAST_KINDS, type ToastKind } from "./toastkinds";
import { lessMotion, messagesStay, pileOpen, pileView, setHelp, shownPercent } from "./toaststore";
import { Tagged } from "./toasttagged";

/** The box's id, which its button controls. */
export const HELP_ID = "toast-help";

/** Whether the box is open, and the button it opens from (the bar's, toastbar.tsx). */
export const helpOpen = signal(false);
export const helpButton = createRef<HTMLButtonElement>();

/** setOpen opens or closes the box, and tells the store, which holds every time while it is open. */
function setOpen(on: boolean): void {
  if (helpOpen.peek() === on) return;
  helpOpen.value = on;
  setHelp(on);
}

// the box goes with the bar: with no "?" to float from there is no help
effect(() => {
  if (!(pileOpen.value || pileView.value.room > 0)) untracked(() => setOpen(false));
});

/** toggleHelp opens the box, or closes it: the "?" of the bar. */
export function toggleHelp(): void {
  setOpen(!helpOpen.peek());
}

/**
 * closeHelp closes the box. The focus goes back to the "?" where it was in the box or nowhere (a press on the page's own text takes none), and
 * stays where it is on a control that the press went to.
 */
export function closeHelp(): void {
  if (!helpOpen.peek()) return;
  const at = document.activeElement;
  const lost = !at || at === document.body || !!document.getElementById(HELP_ID)?.contains(at);
  setOpen(false);
  if (lost) helpButton.current?.focus({ preventScroll: true });
}

/** words is the text of key with its tags drawn. */
const words = (key: string, params?: Record<string, string | number>) => <Tagged parts={tTags(key, params)} />;

/** secs is a time in ms as seconds, in the page's language: 30, 0.5. */
const secs = (ms: number): string => fmtNum(ms / 1000, ms % 1000 ? 1 : 0);

/** Row is an entry of a list, with a sample of what it speaks of before it where there is one (of a kind: in that kind's colour). */
function Row({ sample, kind, children }: { sample?: ComponentChildren; kind?: ToastKind; children: ComponentChildren }) {
  return (
    <li class={sample ? "toast-help-row" : undefined}>
      {sample ? <span class="toast-help-sample" data-kind={kind} aria-hidden="true">{sample}</span> : null}
      <span class="toast-help-what">{children}</span>
    </li>
  );
}

/** Line is a sample of the time line along a card's foot: solid (it is gone at its end), dashed (it moves on) or gray (it stands); its own class, as the tests that watch the cards' lines find none here. */
function Line({ how }: { how: "gone" | "moves" | "idle" }) {
  return <span class={"toast-help-line" + (how === "moves" ? " move" : "") + (how === "idle" ? " idle" : "")} />;
}

/** BarIcon is a sample of a bar button's icon: the same symbol, the same look. */
function BarIcon({ symbol, cls = "ni toast-basket" }: { symbol: string; cls?: string }) {
  return <Icon symbol={symbol} cls={cls} />;
}

/** Pile is a sample of the pile's front message with two frames behind it and the bar's counts under it; its own classes, as the tests that count the cards, frames and counts find none of it. */
function Pile() {
  const counts: [ToastKind, number][] = [["error", 1], ["warning", 1], ["success", 2]];
  return (
    <div class="toast-help-pile" aria-hidden="true">
      <i class="toast-help-frame far" data-kind="warning" />
      <i class="toast-help-frame near" data-kind="error" />
      <span class="toast-help-card" data-kind="question">{t("toast.help.sample")}</span>
      <span class="toast-help-bar">
        {counts.map(([kind, n]) => (
          <span key={kind} class="toast-help-chip" data-kind={kind}>
            <ToastSign kind={kind} />
            {String(n)}
          </span>
        ))}
      </span>
    </div>
  );
}

/** BUTTONS are the bar's buttons, each with its symbol and what it does. */
const BUTTONS: [string, ComponentChildren, string][] = [
  ["help", <BarIcon symbol="icon-help" cls="hi" />, "toast.help.button.help"],
  ["stash", <BarIcon symbol="icon-basket-one" />, "toast.help.button.stash"],
  ["open", <BarIcon symbol="icon-basket-open" />, "toast.help.button.open"],
  ["close", <BarIcon symbol="icon-basket-pile" />, "toast.help.button.close"],
  ["clear", <BarIcon symbol="icon-basket-clear" />, "toast.help.button.clear"],
  ["hide", <BarIcon symbol="icon-previews-hide" />, "toast.help.button.hide"],
  ["scroll", <><BarIcon symbol="icon-up" cls="ni" /><BarIcon symbol="icon-up" cls="ni toast-help-down" /></>, "toast.help.button.scroll"],
];

/** HelpBox is the box, drawn beside the column: its content is drawn while it is open. */
export function HelpBox() {
  useLang();
  const bar = pileOpen.value || pileView.value.room > 0;
  const open = helpOpen.value && bar;
  const stays = messagesStay();
  const less = lessMotion.value;
  const shown = shownPercent();
  // The bar moves by a transition (the pile's front card steps in from the margin as hidden cards come and go): the box is placed against it
  // frame by frame while that lasts, and once more where it ends
  useLayoutEffect(() => {
    const root = document.getElementById("toasts");
    if (!open || !root) return;
    const end = performance.now() + DURATIONS.move + 50;
    let frameId = 0;
    const follow = () => {
      placePopups(root);
      if (performance.now() < end) frameId = requestAnimationFrame(follow);
    };
    frameId = requestAnimationFrame(follow);
    const done = () => placePopups(root);
    root.addEventListener("transitionend", done);
    return () => {
      cancelAnimationFrame(frameId);
      root.removeEventListener("transitionend", done);
    };
  });
  const titleId = HELP_ID + "-title";
  return (
    <Float button={helpButton} align="left" above whole={HELP_ROOM} open={open} onClose={closeHelp} focus=".float-body" scrolls quiet id={HELP_ID}
      role="dialog" labelledBy={titleId} cls="toast-help">
      <h3 id={titleId}>{t("toast.help.title")}</h3>

      <h4>{t("toast.help.kinds")}</h4>
      <ul>
        {TOAST_KINDS.map((k) => (
          <Row key={k} kind={k} sample={<ToastSign kind={k} />}>{words("toast.help.kind." + k)}</Row>
        ))}
      </ul>
      <p>{t("toast.help.kindsNote")}</p>

      <h4>{t("toast.help.stay")}</h4>
      {stays ? (
        <>
          <p>{t("toast.help.stayClosed.first")}</p>
          <p>{t("toast.help.stayClosed.read")}</p>
        </>
      ) : (
        <>
          <p>{t("toast.help.stay.first", { offline: t("notify.cube_offline.title") })}</p>
          <p>{t("toast.help.stay.front")}</p>
        </>
      )}

      <h4>{t("toast.help.do")}</h4>
      <ul>
        <Row sample={<Line how="idle" />}>{words("toast.help.do.read", { hold: secs(HOLD_MOST_MS), press: secs(PRESS_MS) })}</Row>
        <Row sample={<BarIcon symbol="icon-basket-open" />}>{words("toast.help.do.open")}</Row>
        <Row sample={<span class="toast-help-x">× →</span>}>{words("toast.help.do.close")}</Row>
        <Row sample={<span class="toast-help-action">{t("action.show")}</span>}>{words("toast.help.do.answer")}</Row>
        <Row>{words("toast.help.do.name")}</Row>
      </ul>
      <p>{t("toast.help.do.guard", { guard: secs(GUARD_MS) })}</p>

      <h4>{t("toast.help.line")}</h4>
      <ul>
        <Row sample={<Line how="gone" />}>{words("toast.help.line.solid")}</Row>
        <Row sample={<Line how="moves" />}>{words("toast.help.line.dashed")}</Row>
        <Row sample={<Line how="idle" />}>{words("toast.help.line.grey")}</Row>
      </ul>
      {less ? <p>{t("toast.help.line.less")}</p> : null}
      <p>{t("toast.help.line.stands")}</p>

      <h4>{t("toast.help.pile")}</h4>
      <Pile />
      <ul>
        <Row>{t("toast.help.pile.bar", { frames: EDGES })}</Row>
        <Row>{t("toast.help.pile.counts")}</Row>
        <Row>{t("toast.help.pile.above", { shown })}</Row>
        <Row>{t("toast.help.pile.waits")}</Row>
        <Row>{t("toast.help.pile.turns", { round: secs(ROUND_MS) })}</Row>
      </ul>

      <h4>{t("toast.help.buttons")}</h4>
      <ul>
        {BUTTONS.map(([name, symbol, key]) => (
          <Row key={name} sample={symbol}>{t(key)}</Row>
        ))}
      </ul>
    </Float>
  );
}
