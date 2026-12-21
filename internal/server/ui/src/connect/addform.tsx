// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/addform.tsx
 *
 * The Add form of the apps' connect page as a part (AP AppPages v2.1, Block 29; connect.html's markup was it): the address
 * field, its hint and its warning for a plain-HTTP address outside the home network, the line under it where a refusal is said,
 * and the submit. It is drawn once into the Add card (addcard.tsx) and never again: the elements are the page's for as long as it
 * lives, as the markup's were, so that what is typed, its caret and its focus, a busy submit, and the lines' classes (set by
 * the logic, add.ts: showResult, warnPlain) stay where the logic put them; the part draws no state of its own. It wires what
 * init wired: the submit adds the server at the address (addAddress), the field's input shows the warning (warnPlain).
 * The logic reaches the elements through addEls, as it did by their ids, which no longer stand in connect.html.
 */

import { addAddress, warnPlain } from "./add";

/** The form's elements the logic works on, once drawn. */
export interface AddEls {
  input: HTMLInputElement;
  warn: HTMLElement;
  msg: HTMLElement;
  submit: HTMLButtonElement;
}

const els: Partial<AddEls> = {};

/** addEls gives the form's elements; the page has drawn the card by the time anything asks. */
export function addEls(): AddEls {
  return els as AddEls;
}

// stable references: a part's reference is set at its drawing and let go of at its removal, not at each redraw
const setInput = (el: HTMLInputElement | null) => {
  els.input = el!;
};
const setWarn = (el: HTMLElement | null) => {
  els.warn = el!;
};
const setMsg = (el: HTMLElement | null) => {
  els.msg = el!;
};
const setSubmit = (el: HTMLButtonElement | null) => {
  els.submit = el!;
};

/** leaveAdd takes back the line under the form once the page is left (showPage), as showPage did by hand. */
export function leaveAdd() {
  showResult(els.msg!, "", false);
}

/** AddForm is the form: no state of its own, nothing in it drawn again. */
export function AddForm() {
  return (
    <form
      id="add-form"
      class="add-form"
      onSubmit={(ev) => {
        ev.preventDefault();
        addAddress();
      }}
    >
      <div class="field wide">
        <label for="add-address">{t("connect.address")}</label>
        <input
          type="text"
          id="add-address"
          class="field-control"
          inputmode="url"
          autocomplete="off"
          autocapitalize="none"
          spellcheck={false}
          placeholder="192.168.1.20:8099"
          required
          ref={setInput}
          onInput={warnPlain}
        />
        <p class="muted small field-hint">{t("connect.addressHint")}</p>
        <p id="add-warn" class="small field-hint warn-text hidden" ref={setWarn}>
          {t("connect.plainHttp")}
        </p>
      </div>
      <p id="add-msg" class="small cubes-msg hidden" role="status" ref={setMsg} />
      <div class="actions">
        <span class="actions-right">
          <button type="submit" class="primary" ref={setSubmit}>
            {t("connect.addButton")}
          </button>
        </span>
      </div>
    </form>
  );
}
