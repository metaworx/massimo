// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toastclear.tsx
 *
 * Clear all of the open pile of messages at the page's foot (AP UiCleanup,
 * D86-A, Block 11): the bar's button opens a floating box (Float, placed
 * above its button, right-aligned with it) that asks "Clear messages?" with a
 * checkbox for each kind present (Choices, look "check"), each with its sign
 * and its count ("2 errors"), in the order of the kinds. Every kind is
 * checked but questions, unless only questions are there, as they stay until
 * answered; the box's button says how many messages it clears and is off
 * with none checked. Cancel, Escape and a press outside close the box and
 * leave the pile as it is, the focus back on the button that opened it; the
 * pile stays open after a clear, and closes with its last card. The column is
 * a polite live region and the box opens in it: Float's quiet keeps a screen
 * reader from reading the box as it opens, the focus on Cancel gives it.
 *
 * It is no question of the page's own kind (ConfirmBox), whose open box has
 * the column step aside (toastover.ts): the column stays in view with it.
 */

import { effect, signal } from "@preact/signals";
import { createRef } from "preact";
import { Choices } from "./choices";
import { Float } from "./float";
import { useLang } from "./lang";
import { useOwnId } from "./ownid";
import { ToastSign } from "./toastsign";
import { TOAST_KINDS, type ToastKind } from "./toastkinds";
import { clearKinds, messages, pileOpen } from "./toaststore";

/** Whether the box is open, and the button it opens from (the bar's, toastbar.tsx). */
export const clearOpen = signal(false);
export const clearButton = createRef<HTMLButtonElement>();
/** What the user has chosen in the open box, null while the defaults stand. */
const picked = signal<string[] | null>(null);

// the box goes with the pile: a pile opened again asks anew
effect(() => {
  if (!pileOpen.value && clearOpen.peek()) {
    clearOpen.value = false;
    picked.value = null;
  }
});

/** toggleClear opens the box, or closes it. */
export function toggleClear(): void {
  picked.value = null;
  clearOpen.value = !clearOpen.peek();
}

/** closeClear closes the box, the focus back on its button where it was in the box. */
export function closeClear(): void {
  if (!clearOpen.peek()) return;
  clearOpen.value = false;
  picked.value = null;
  clearButton.current?.focus({ preventScroll: true });
}

/** The kinds that are checked as the box opens: every one present but questions, unless only questions are there. */
export function defaults(present: readonly ToastKind[]): ToastKind[] {
  const rest = present.filter((k) => k !== "question");
  return rest.length ? rest : [...present];
}

/** ClearBox is the box, drawn while the pile is open; its content is drawn while it is open, so that it asks of the messages as they are then. */
export function ClearBox() {
  useLang();
  const open = clearOpen.value && pileOpen.value;
  const id = useOwnId();
  const counts = new Map<ToastKind, number>();
  if (open) for (const e of messages.value) counts.set(e.message.kind, (counts.get(e.message.kind) ?? 0) + 1);
  const present = TOAST_KINDS.filter((k) => counts.has(k));
  // what is chosen belongs to the opening; a kind that has gone from the pile while the box is open is no longer chosen
  const kinds: string[] = open ? (picked.value ? picked.value.filter((k) => counts.has(k as ToastKind)) : defaults(present)) : [];
  const n = kinds.reduce((sum, k) => sum + (counts.get(k as ToastKind) ?? 0), 0);
  return (
    <Float button={clearButton} align="right" above quiet open={open} onClose={closeClear} focus=".toast-clear-no" role="dialog" labelledBy={id} cls="toast-clear"
      foot={
        <>
          <button type="button" class="toast-clear-no" onClick={closeClear}>{t("action.cancel")}</button>
          <button type="button" class="toast-clear-yes primary" disabled={n === 0}
            onClick={() => {
              clearKinds(kinds as ToastKind[]);
              closeClear();
            }}>{tn("toast.clear.yes", n)}</button>
        </>
      }>
      <p id={id} class="toast-clear-title">{t("toast.clear.title")}</p>
      <Choices look="check" label={t("toast.clear.title")} cls="toast-clear-kinds" chosen={kinds} set={(k) => {
        picked.value = k;
      }}
        options={present.map((k) => [k, tn("toast.count." + k, counts.get(k) ?? 0), false, { sign: <ToastSign kind={k} /> }])} />
    </Float>
  );
}
