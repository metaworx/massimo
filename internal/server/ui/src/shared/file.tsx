// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/file.tsx
 *
 * A button that opens the browser's choice of a file, as components.js'
 * filePicker made one: a hidden file input of the types it accepts
 * beside the button; a file chosen goes to onFile, and the input is
 * emptied, so that the same file can be chosen again. The button's id
 * and the input's, and the input's name in the page's language, are the
 * caller's where it names them (the Appearance card's Import…, whose
 * input a test and a screen reader find). Where the button is an item of
 * a menu (AP Dropdowns v1.3, Block 11: Appearance's ⋯), the caller draws
 * the input alone (FileInput) outside the menu's list, which is not drawn
 * while the menu is closed, and the item's click opens the choice.
 */

import type { RefObject } from "preact";
import { useRef } from "preact/hooks";

/**
 * FileInput is the hidden file input of the types accept, whose choice a
 * click on the element input holds opens (a button of the caller's, an
 * item of its menu): inputId and inputLabel are its id and its name in the
 * page's language where the page names them; a file chosen goes to onFile,
 * and the input is emptied.
 */
export function FileInput({ input, accept, inputId, inputLabel, onFile }: {
  input: RefObject<HTMLInputElement | null>;
  accept: string;
  inputId?: string;
  inputLabel?: string;
  onFile: (file: File) => void;
}) {
  return (
    <input ref={input} type="file" id={inputId} class="hidden" accept={accept} aria-label={inputLabel} onChange={(ev) => {
      const el = ev.currentTarget;
      const file = el.files?.[0];
      el.value = "";
      if (file) onFile(file);
    }} />
  );
}

/** FileButton is the button (id, cls, label, off) and its hidden input of the types accept (inputId, inputLabel); onFile gets the file chosen. */
export function FileButton({ id, cls, label, accept, off, inputId, inputLabel, onFile }: {
  id?: string;
  cls?: string;
  label: string;
  accept: string;
  off?: boolean;
  inputId?: string;
  inputLabel?: string;
  onFile: (file: File) => void;
}) {
  const input = useRef<HTMLInputElement>(null);
  return (
    <>
      <button type="button" id={id} class={cls} disabled={off} onClick={() => input.current?.click()}>{label}</button>
      <FileInput input={input} accept={accept} inputId={inputId} inputLabel={inputLabel} onFile={onFile} />
    </>
  );
}
