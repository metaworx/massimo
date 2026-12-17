// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastcard.tsx
 *
 * A message's card at the page's foot (AP UiCleanup): when it came, small
 * and gray, above the message, its title in bold where it has one, the
 * whole with its copy icon, and each code of it with its own; its × bottom
 * right beside the text, or, with buttons or links, in a row below the text
 * with those left of it; its kind's colour at its left edge. An error
 * and a question are told a screen reader at once (role alert), the others
 * politely (status). Its time runs while it is seen in the list, and stands
 * while the pointer is on it or the keyboard's focus in it, at most 30 s
 * since either last moved (countdown.ts).
 *
 * A button does its own thing and takes the message away; a link opens in
 * a tab of its own and leaves it. Once the card is gone the focus it held
 * goes on: from the keyboard to the × of the card next to it, else to
 * where it was before it entered the messages.
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { CopyPair } from "./copy";
import { useHold } from "./countdown";
import { useLang } from "./lang";
import { Link } from "./link";
import { focusOn } from "./result";
import { fmtWhen } from "./time";
import { HOLD_MOST_MS } from "./toastconst";
import { type Message, plainText, removeMessage, type TagPart, type ToastEnd, type ToastEntry } from "./toaststore";

/** The element that had the focus before it entered the messages. */
let entered: HTMLElement | null = null;

/** inView is whether a card is seen in the list, which scrolls where its cards are taller than the window. */
function inView(card: HTMLElement): boolean {
  const list = card.parentElement?.getBoundingClientRect();
  const box = card.getBoundingClientRect();
  return !list || (box.bottom > list.top && box.top < list.bottom);
}

/**
 * giveFocus gives the focus on where card, which goes, holds it: from the
 * keyboard to the × of the card below, else above; else, and after a click
 * or a tap, without a scroll, to where it was before the messages, else to
 * from, the control used when the message came.
 */
function giveFocus(card: HTMLElement, from: HTMLElement | null): void {
  const at = document.activeElement;
  if (!at || !card.contains(at)) return;
  const keys = at.matches(":focus-visible");
  const heir = keys ? (card.nextElementSibling ?? card.previousElementSibling) : null;
  const opts = { preventScroll: !keys };
  if (focusOn(heir?.querySelector<HTMLElement>(".toast-close"), opts)) return;
  if (!focusOn(entered, opts)) focusOn(from, opts);
}

/** Tagged draws the parts of a text with tags, a code with its copy icon. */
function Tagged({ parts }: { parts: TagPart[] }) {
  return (
    <>
      {parts.map((p, i) => {
        if (typeof p === "string") return p;
        if (p.tag === "br") return <br key={i} />;
        if (p.tag === "b") return <b key={i}><Tagged parts={p.parts} /></b>;
        if (p.tag === "i") return <i key={i}><Tagged parts={p.parts} /></i>;
        const code = plainText(p.parts, "\n");
        return (
          <CopyPair key={i} get={() => code} label={t("copy.what", { what: code })}>
            <code><Tagged parts={p.parts} /></code>
          </CopyPair>
        );
      })}
    </>
  );
}

/** ToastCard is the card of entry's message, added or last put at at. */
export function ToastCard({ entry, message, at }: { entry: ToastEntry; message: Message; at: number }) {
  useLang(); // the date and the names follow the page's language
  const ref = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => (ref.current ? entry.clock.watch(ref.current, inView) : undefined), [entry]);
  const hold = useHold(entry.clock, ref, true, HOLD_MOST_MS);
  const gone = (why: ToastEnd) => {
    if (ref.current) giveFocus(ref.current, entry.from);
    removeMessage(entry, why);
  };
  const alert = message.kind === "error" || message.kind === "question";
  const extras = message.buttons.length + message.links.length > 0;
  const copy = () => (message.title ? message.title + "\n" : "") + plainText(message.text, "\n");
  return (
    <div ref={ref} class={extras ? "toast-card extras" : "toast-card"} data-kind={message.kind} role={alert ? "alert" : "status"} {...hold}
      onFocusIn={(ev) => {
        const before = ev.relatedTarget as HTMLElement | null;
        if (!ref.current?.parentElement?.contains(before)) entered = before;
        hold.onFocusIn();
      }}>
      <div class="toast-body">
        <p class="toast-when">{fmtWhen(new Date(at).toISOString())}</p>
        <CopyPair get={copy} label={t("copy.what", { what: t("toast.messageWhat") })}>
          <span class="toast-message">
            {message.title ? <strong class="toast-title">{message.title}</strong> : null}
            <span class="toast-text">{typeof message.text === "string" ? message.text : <Tagged parts={message.text} />}</span>
          </span>
        </CopyPair>
      </div>
      <div class="toast-foot">
        {extras ? (
          <div class="toast-does">
            {message.buttons.map((b) => (
              <button key={b.label} type="button" class="toast-action" onClick={() => {
                gone("answered");
                b.run();
              }}>{b.label}</button>
            ))}
            {message.links.map((l) => <Link key={l.label} url={l.href} text={l.label} cls="toast-link" />)}
          </div>
        ) : null}
        <button type="button" class="icon-btn toast-close" aria-label={t("action.close")} title={t("action.close")} onClick={() => gone("closed")}>×</button>
      </div>
    </div>
  );
}
