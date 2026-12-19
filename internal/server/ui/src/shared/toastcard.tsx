// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastcard.tsx
 *
 * A message's card at the page's foot (AP UiCleanup): when it came, small
 * and gray, above the message, its title in bold where it has one, the
 * whole with its copy icon, and each code of it with its own; its × bottom
 * right beside the text, or, with buttons or links, in a row below the text
 * with those left of it; its kind's colour at its left edge; along its foot
 * the time it has left (a solid line: the card is gone at its end; a dashed
 * one: it moves on; gray while its time stands). An error and a question
 * are told a screen reader at once (role alert), the others politely
 * (status); a card is told once, as it first comes into sight: while it lies
 * hidden in the pile its cell is aria-hidden, and a card that comes forward
 * again has no live role, so that it is not told again.
 *
 * Where the card stands, its size and its time are the store's
 * (toaststore.ts): the card draws what it says. A text shrunk to keep the
 * column within its height limit scrolls inside the card and fades at its
 * foot. A card that has just moved by itself (guarded) or that comes into the
 * place of one the user cleared (shielded, an error or a question) has its
 * buttons dimmed and doing nothing for a moment; the user's own acts never
 * do that. A card holds no long-press menu where it is touched or pressed by
 * a pen, never where it is clicked or reached by the keyboard, and never on
 * a link (D97-A).
 *
 * A button does its own thing and takes the message away; a link opens in
 * a tab of its own and leaves it. Once the card is gone the focus it held
 * goes on: from the keyboard to the × of the card next to it, else to
 * where it was before it entered the messages.
 *
 * In the open pile (AP UiCleanup, Block 11) the card shows all its text and
 * flashes where a tap or the keyboard opened it; a card that the app took
 * back meanwhile (cancel) says "Resolved", its buttons off, until it is
 * closed. A finger or a pen drags it to the right to close it (swipeable,
 * toastgesture.ts).
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { CopyPair } from "./copy";
import { IconButton } from "./icon";
import { useLang } from "./lang";
import { Link } from "./link";
import { focusOn } from "./result";
import { fmtWhen } from "./time";
import { swipeable } from "./toastgesture";
import { enteredFrom, touchMenu } from "./toastinput";
import { drawn, flashing, frame, heirOf, inSight, lessMotion, lineOf, type Message, plainText, removeMessage, type TagPart, ticks, type ToastEnd, type ToastEntry } from "./toaststore";

/**
 * giveFocus gives the focus on where entry's card, which goes, holds it:
 * from the keyboard to the × of the card below, else above; else, and after a
 * click or a tap, without a scroll, to where it was before the messages, else
 * to from, the control used when the message came.
 */
function giveFocus(card: HTMLElement, entry: ToastEntry): void {
  const at = document.activeElement;
  if (!at || !card.contains(at)) return;
  const keys = at.matches(":focus-visible");
  const heir = keys ? heirOf(entry)?.el : null;
  const opts = { preventScroll: !keys };
  if (focusOn(heir?.querySelector<HTMLElement>(".toast-close"), opts)) return;
  if (!focusOn(enteredFrom(), opts)) focusOn(entry.from, opts);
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

/** TimeLine is the line along a card's foot: the part of its time that is left, or none. */
function TimeLine({ entry }: { entry: ToastEntry }) {
  const line = lineOf(entry); // reads ticks: this part alone is drawn again at each tick
  void ticks.value;
  if (!line) return <span class="toast-clock" hidden />;
  // with less motion asked for, the line goes in quarters (D96-A), followed live
  const part = lessMotion.value ? Math.ceil(line.part * 4) / 4 : line.part;
  return (
    <span class={"toast-clock" + (line.gone ? "" : " move") + (line.idle ? " idle" : "")} style={{ width: Math.max(0, part) * 100 + "%" }}
      data-part={Math.max(0, part).toFixed(3)} data-line={line.gone ? "gone" : "moves"} data-idle={line.idle ? "true" : undefined} />
  );
}

/** ToastCard is the card of entry's message, added or last put at at. */
export function ToastCard({ entry, message, at }: { entry: ToastEntry; message: Message; at: number }) {
  useLang(); // the date and the names follow the page's language
  void frame.value; // the store says a place, a guard or a shrink changed
  const ref = useRef<HTMLDivElement>(null);
  const text = useRef<HTMLSpanElement>(null);
  useLayoutEffect(() => {
    drawn(entry, ref.current);
  }, [entry]);
  // a finger or a pen drags the card to the right to close it
  useLayoutEffect(() => (ref.current ? swipeable(ref.current, entry) : undefined), [entry]);
  // what a screen reader is told: a card is told once, as it first comes into sight; one that lay hidden in the pile (aria-hidden, in the column's
  // cell) and comes forward is not told again, so it comes without the live role
  const sight = inSight(entry);
  useLayoutEffect(() => {
    if (sight) {
      if (entry.told === "new") entry.told = "told";
    } else if (entry.told === "told") entry.told = "quiet";
  }, [sight, entry]);
  // a shrunk text fades at its foot while there is more under it
  const cut = entry.cut > 0;
  // biome-ignore lint/correctness/useExhaustiveDependencies: the fade is read again where the shrunk height or the text changes
  useLayoutEffect(() => {
    const el = text.current;
    if (!el) return;
    const more = () => el.classList.toggle("more", cut && el.scrollTop + el.clientHeight < el.scrollHeight - 1);
    more();
    el.addEventListener("scroll", more, { passive: true });
    return () => el.removeEventListener("scroll", more);
  }, [cut, entry.textTo, message]);
  const gone = (why: ToastEnd) => {
    if (entry.guarded || entry.shielded) return;
    if (ref.current) giveFocus(ref.current, entry);
    removeMessage(entry, why);
  };
  const alert = message.kind === "error" || message.kind === "question";
  const extras = message.buttons.length + message.links.length > 0;
  const copy = () => (message.title ? message.title + "\n" : "") + plainText(message.text, "\n");
  // a card that has just moved or come has both its answers and its × off; one the app took back has only its answers off, its × closes it
  const guard = entry.guarded || entry.shielded;
  const stopped = guard || !!entry.resolved;
  return (
    <div ref={ref} class={"toast-card" + (extras ? " extras" : "") + (entry.guarded ? " guarded" : "") + (entry.shielded ? " shielded" : "") +
      (entry.leave ? " leaving" : "") + (flashing.value.has(entry.id) ? " flash" : "") + (entry.resolved ? " resolved" : "")}
      data-kind={message.kind} role={entry.told === "quiet" ? undefined : alert ? "alert" : "status"}
      onContextMenu={(ev) => {
        if (touchMenu(ev)) ev.preventDefault();
      }}>
      <div class={extras ? "toast-in extras" : "toast-in"}>
        <div class="toast-body">
          <p class="toast-when">
            {fmtWhen(new Date(at).toISOString())}
            {entry.resolved ? <b class="toast-resolved">{t("toast.resolved")}</b> : null}
          </p>
          <CopyPair get={copy} label={t("copy.what", { what: t("toast.messageWhat") })}>
            <span ref={text} class={cut ? "toast-message cut" : "toast-message"} style={cut ? { maxHeight: entry.textTo + "px" } : undefined}>
              {message.title ? <strong class="toast-title">{message.title}</strong> : null}
              <span class="toast-text">{typeof message.text === "string" ? message.text : <Tagged parts={message.text} />}</span>
            </span>
          </CopyPair>
        </div>
        <div class="toast-foot">
          {extras ? (
            <div class="toast-does"
              onClickCapture={(ev) => {
                // a link of a card that has just moved is not followed either
                if (entry.guarded && (ev.target as Element).closest("a")) {
                  ev.preventDefault();
                  ev.stopPropagation();
                }
              }}>
              {message.buttons.map((b) => (
                <button key={b.label} type="button" class="toast-action" aria-disabled={stopped ? "true" : undefined} onClick={() => {
                  if (stopped) return;
                  gone("answered");
                  b.run();
                }}>{b.label}</button>
              ))}
              {message.links.map((l) => <Link key={l.label} url={l.href} text={l.label} cls="toast-link" />)}
            </div>
          ) : null}
          <IconButton glyph="×" cls="icon-btn toast-close" label={t("action.close")} aria-disabled={guard ? "true" : undefined}
            onClick={() => gone("closed")} />
        </div>
      </div>
      <TimeLine entry={entry} />
    </div>
  );
}
