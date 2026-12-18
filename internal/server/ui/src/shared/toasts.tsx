// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toasts.tsx
 *
 * The column of the messages at the page's foot (AP UiCleanup, Block 10),
 * drawn into #toasts (partials/toast.html and connect.html): the pile's
 * front card with its bar at the foot, frames behind it for the cards that
 * lie hidden, the previews above it, newest on top, and "hide previews"
 * above the topmost one. #toasts has no height and sits 16 px from the
 * window's foot and side; every card stands in a cell of its own, which the
 * store's place for it moves into position (toastlayout.ts says where; here
 * it is only written, as a transform, a height and a stacking order, so that
 * the card moves by a transition and is the same element throughout). A card
 * that leaves, and the cards that come down for it, wait for the ladder
 * (toaststore.ts fallWaits), which a delay of the transition does.
 *
 * Every cell is a PileFront (pilefront.tsx): the pile's front card has its
 * bar and frames in it, all others none, so that a card keeps its element,
 * its focus and its selection wherever it stands. The column's element is
 * where the page keeps it in view of the boxes (toastover.ts), and says its
 * height to the page, so that the "back to top" button stands above it
 * (--toasts-h on the document element).
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { IconButton } from "./icon";
import { useLang } from "./lang";
import { mounter } from "./region";
import { PileFront } from "./pilefront";
import { ToastBar } from "./toastbar";
import { ToastCard } from "./toastcard";
import { DURATIONS, styleProperties } from "./toastconst";
import { columnExtent, columnHost, frame, hideView, inSight, leaving, messages, pileView, pressHide, quick, type ToastEntry } from "./toaststore";
import { STEP } from "./toastconst";
import { watchOver } from "./toastover";

/** The cell's classes: what the card is doing, for the style sheet and for the tests. */
function cellClass(e: ToastEntry): string {
  const s = e.spot;
  const front = e.state === "pileVisible";
  return "toast-cell" + (front ? " front" : "") + (e.state === "waiting" ? " waiting" : "") + (s?.place === "behind" ? " behind" : "") +
    (s?.deep ? " deep" : "") + (e.leave ? " leaving" + (e.leave === "ran" ? " ran" : "") : "") + (front && !(s && s.room > 0) ? " nobar" : "") +
    (e.guarded ? " guarded" : "") + (e.shielded ? " shielded" : "");
}

/** Cell is where a card stands: the PileFront with the card, and for the pile's front card its bar and frames. */
function Cell({ entry }: { entry: ToastEntry }) {
  void frame.value; // the store says a place, a state or a guard changed
  const ref = useRef<HTMLDivElement>(null);
  const front = entry.state === "pileVisible";
  const s = entry.spot;
  const shift = front ? pileView.value.shift : 0;
  // The place is written by hand, in one go with the delay of its move, so that a delay lasts for one move only.
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el || !s || entry.leave) return;
    const st = el.style;
    const first = entry.fresh && entry.state !== "waiting";
    if (first) st.transition = "none";
    st.height = s.h + "px";
    st.transform = "translate(" + s.x + "px, " + -s.y + "px)";
    st.zIndex = String(s.z);
    st.transitionDelay = entry.wait ? entry.wait + "ms" : "";
    st.setProperty("--room", s.room + "px");
    st.setProperty("--reach", s.reach + "px");
    // the frames stand as far to the right of the card as it stands in from the margin
    st.setProperty("--s1", Math.min(shift, STEP) + "px");
    st.setProperty("--s2", Math.min(shift, 2 * STEP) + "px");
    if (!first) return;
    void el.offsetHeight; // placed without a move: the card comes in by its own animation
    st.transition = "";
    entry.fresh = false;
    if (!matchMedia("(prefers-reduced-motion: reduce)").matches && s.place !== "behind") {
      el.animate([{ opacity: 0, translate: "0 -48px" }, { opacity: 1, translate: "0 0" }],
        { duration: DURATIONS.slide, delay: entry.wait, easing: "ease", fill: "backwards" });
    }
  });
  return (
    <div ref={ref} class={cellClass(entry)} data-id={entry.id} data-state={entry.state} data-kind={entry.message.kind}
      inert={entry.leave ? true : undefined} aria-hidden={inSight(entry) ? undefined : "true"}>
      <PileFront behind={front ? pileView.value.tones : []} card={<ToastCard entry={entry} message={entry.message} at={entry.startTime} />}
        bar={front ? <ToastBar /> : null} />
    </div>
  );
}

/** HideButton is "hide previews", above the topmost preview: it puts the previews into the pile, and is off for a moment after it moved. */
function HideButton() {
  useLang();
  const v = hideView.value;
  const ref = useRef<HTMLButtonElement>(null);
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el || v.y === null) return;
    if (v.fresh) el.style.transition = "none";
    el.style.transform = "translateY(" + -v.y + "px)";
    el.style.transitionDelay = v.wait ? v.wait + "ms" : "";
    if (v.fresh) {
      void el.offsetHeight;
      el.style.transition = "";
    }
  });
  return (
    <IconButton buttonRef={ref} symbol="icon-previews-hide" cls="toast-hide" iconCls="ni toast-hide-icon" label={t("toast.hidePreviews")}
      hidden={v.y === null} aria-disabled={v.off ? "true" : undefined} onClick={() => void pressHide()} />
  );
}

/** Toasts is the column: the layer behind its gaps, each card in its cell, and "hide previews". */
function Toasts() {
  void frame.value;
  const cells = [...messages.value, ...leaving.value].sort((a, b) => a.id - b.id);
  const extent = columnExtent.value;
  const fast = quick.value;
  // biome-ignore lint/correctness/useExhaustiveDependencies: fast is what the class follows
  useLayoutEffect(() => {
    document.getElementById("toasts")?.classList.toggle("quick", fast);
  }, [fast]);
  useLayoutEffect(() => {
    const el = document.getElementById("toasts");
    if (!el) return;
    for (const [name, value] of Object.entries(styleProperties())) el.style.setProperty(name, value);
    const off = columnHost({
      box: () => el.getBoundingClientRect(),
      hideButton: () => el.querySelector<HTMLElement>(".toast-hide"),
    });
    const back = watchOver(el);
    return () => {
      off();
      back();
    };
  }, []);
  // the page's "back to top" button stands above the column, which says how high it is
  // biome-ignore lint/correctness/useExhaustiveDependencies: extent is what the property follows
  useLayoutEffect(() => {
    document.documentElement.style.setProperty("--toasts-h", extent > 0 ? extent + 8 + "px" : "0px");
  }, [extent]);
  return (
    <>
      <div class="toast-under column-under" style={{ height: extent + "px" }} aria-hidden="true" />
      {cells.map((e) => <Cell key={e.id} entry={e} />)}
      <HideButton />
    </>
  );
}

/** mountToasts draws the column into the page's #toasts, once; a page without it draws none. */
export const mountToasts = mounter("toasts", () => <Toasts />);
