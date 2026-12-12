// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/typedconfirm.tsx
 *
 * The typed-id confirmation as one part (AP AppPages v1.1, Block 7, D7-A),
 * out of the sign-in card's keep-open step (signin/KeepOpen.tsx) and the
 * app's take-on of another server (connect.tsx): the warning first, what
 * going on means, the id as a text that copies itself, a field to enter it
 * into, a line under the field where it differs, and the button, off until
 * what is typed is the id by the predicate the caller gives. It draws the
 * form's body only; the caller draws the form, holds what is typed, and
 * does what the button does (the sign-in card's askLogin, the app's
 * bridge), so that the part reads no state of the page it is on.
 */

import type { ComponentChildren, Ref } from "preact";
import { Copy } from "./copy";
import { Field } from "./field";
import { busyProps } from "./question";

/** The ids a TypedConfirm gives its elements, where the page names them: each, or none. */
export interface TypedConfirmIds {
  warning?: string;
  text?: string;
  /** The id's text that copies itself. */
  origin?: string;
  field?: string;
  hint?: string;
  confirm?: string;
}

/** A TypedConfirm's properties. */
export interface TypedConfirmProps {
  /** The prefix of the classes of its elements: name-warning, name-id, name-input, name-confirm. */
  name: string;
  ids?: TypedConfirmIds;
  /** The warning, which comes first. */
  warning: string;
  /** What going on means. */
  text: string;
  /** The id to copy: its text. */
  shown: string;
  /** What the id's copy is named, "Copy …" with it, the id itself where not given. */
  copyLabel?: string;
  /** The field's label. */
  enter: string;
  /** The line under the field where what is typed is not the id. */
  differs: string;
  /** The button's label. */
  confirm: string;
  /** What is typed. */
  value: string;
  setValue(v: string): void;
  /** Whether what is typed is the id: the caller's rule (spaces at its ends, the page's own origin). */
  matches(typed: string): boolean;
  /** The request the button sends runs: the button turns. */
  busy: boolean;
  /** The field's type: "text", or "url" for an address. */
  type?: "text" | "url";
  /** The line of what the request said, after the field. */
  msg?: ComponentChildren;
  /** Buttons before the confirming one (Back). */
  before?: ComponentChildren;
  /** The warning, given the focus where the page asks for it (tabindex -1 then). */
  warnRef?: Ref<HTMLParagraphElement>;
  /** The field, given the focus where the page asks for it. */
  fieldRef?: Ref<HTMLInputElement>;
}

/**
 * TypedConfirm is the body of a form that asks for an id to be typed
 * before it goes on: its button is the form's submit, and the caller's
 * submit handler checks matches again, as Enter must send nothing with
 * another id typed.
 */
export function TypedConfirm(p: TypedConfirmProps) {
  const ids = p.ids || {};
  const same = p.matches(p.value);
  const differs = !!p.value.trim() && !same;
  const warnId = ids.warning;
  const describedBy = differs && ids.hint ? (warnId ? warnId + " " + ids.hint : ids.hint) : warnId;
  const fieldId = ids.field || (warnId ? warnId + "-field" : "typed-confirm-field");
  // the input's typings tie "url" to attributes of its own; the two types take the same ones here, so the type is cast
  return (
    <>
      <p id={warnId} ref={p.warnRef} class={"notice " + p.name + "-warning"} role="note" tabIndex={p.warnRef ? -1 : undefined}>{p.warning}</p>
      <p id={ids.text} class="muted small">{p.text}</p>
      <p class={"keep-open-origin " + p.name + "-id"}><Copy id={ids.origin} text={p.shown} label={p.copyLabel} icon /></p>
      <Field label={p.enter} id={fieldId} wide hint={differs ? p.differs : undefined} hintId={ids.hint}>
        <input ref={p.fieldRef} id={fieldId} type={(p.type || "text") as "text"} class={"field-control " + p.name + "-input"} autocomplete="off" autocapitalize="none" spellcheck={false}
          inputMode={p.type === "url" ? "url" : undefined} value={p.value} aria-invalid={differs ? "true" : undefined} aria-describedby={describedBy}
          onInput={(ev) => p.setValue(ev.currentTarget.value)} />
      </Field>
      {p.msg}
      <div class="actions">
        <span class="actions-right">
          {p.before}
          <button type="submit" id={ids.confirm} {...busyProps("primary " + p.name + "-confirm", p.busy, !same)}>{p.confirm}</button>
        </span>
      </div>
    </>
  );
}
