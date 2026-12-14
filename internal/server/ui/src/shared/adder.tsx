// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/adder.tsx
 *
 * The end of a list that adds an item (Add a user, Add a role, Add a
 * provider, Server backups' targets and keys): the new item's form in its
 * place while it is shown, and the button that shows it, hidden meanwhile.
 * Shown, the form takes the focus in its first field, in the drawing's own
 * turn, so that what is typed at once stays in the field it is typed in;
 * closed, by its Cancel or once the item is added, the focus goes back to
 * the button. The caller keeps whether it is shown (live state, so that it
 * outlives a reload of the list) and draws the form.
 * A list in a section card whose head has the item in its menu ⋯ (AP
 * Dropdowns v1.4, Block 18; cardMenu of card.ts) gives that card in place of
 * a button: the place has no button, and the focus goes back to the card's ⋯.
 */

import type { ComponentChildren } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import { cardMenuButton, unfoldCard } from "./card";
import { hid } from "./cls";

/** FIRST_FIELD is what a form's first field is: the first input or select that is on. */
const FIRST_FIELD = "input:not([disabled]), select:not([disabled])";

/**
 * showAdder is the choice of a card's menu item that shows the new item's
 * form of the place formId (Adder with a card): the card opened without
 * scrolling, the form shown by set(true), the focus in its first field where
 * it is shown already, which the Adder's own focus in the field as it comes
 * does not cover.
 */
export function showAdder(card: string, formId: string, shown: boolean, set: (shown: boolean) => void): void {
  unfoldCard(card);
  if (shown) document.getElementById(formId)?.querySelector<HTMLElement>(FIRST_FIELD)?.focus();
  else set(true);
}

/**
 * Adder is the form's place, of the id formId, holding children while
 * shown, and the row with the button of the id id and the label label,
 * which calls set(true); the caller's form calls set(false) to close. With
 * card, the id of the section card whose menu ⋯ holds the item that shows
 * the form (showAdder), there is no button (no id and no label) and the
 * focus goes back to the card's ⋯.
 */
export function Adder({ id, formId, label, card, shown, set, children }: {
  id?: string;
  formId: string;
  label?: string;
  card?: string;
  shown: boolean;
  set: (shown: boolean) => void;
  children?: ComponentChildren;
}) {
  const box = useRef<HTMLDivElement>(null);
  const btn = useRef<HTMLButtonElement>(null);
  const was = useRef(shown);
  // a form just shown takes the focus in its first field, one just closed gives it back to the button or the card's ⋯: in the drawing's own
  // turn, not a frame later, when the user may be typing in another of its fields already and would go on in the first
  useLayoutEffect(() => {
    if (was.current === shown) return;
    was.current = shown;
    if (shown) box.current?.querySelector<HTMLElement>(FIRST_FIELD)?.focus();
    else if (box.current?.contains(document.activeElement) || document.activeElement === document.body) (card ? cardMenuButton(card) : btn.current)?.focus();
  }, [shown, card]);
  return (
    <>
      <div ref={box} id={formId}>{shown && children}</div>
      {!card && (
        <div class="actions">
          <span class="actions-left">
            <button ref={btn} type="button" id={id} class={hid(shown).trim() || undefined} onClick={() => set(true)}>{label}</button>
          </span>
        </div>
      )}
    </>
  );
}
