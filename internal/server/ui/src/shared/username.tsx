// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/username.tsx
 *
 * A new user's login name and its check, for the two forms that make a
 * user: System settings → Users' Add a user and the first owner's form
 * (AP UiParts, Block 14; users.js and login.js before). The name is
 * checked NAME_CHECK_MS after the last keystroke and when the field is
 * left, against the store's rule and the names in use; a keystroke that
 * fixes it clears the line under the field at once; a refusal the server
 * words alike (wordNameError) goes to the same line.
 */

import type { Ref } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import { ResultLine } from "./badge";
import { Field } from "./field";

/** MAX_USER_NAME is the most characters of a user's name: the store's MaxUserName (internal/store/usernames.go). */
const MAX_USER_NAME = 254;

/** USER_NAME is the store's rule for a user's name (userName in internal/store/usernames.go), after NormalName: trimmed and lower case. The store's test reads this line and holds it to its own rule (TestPageUserName). What the setting auth.user_names asks besides is the server's to say: a holder of users may not read it. */
export const USER_NAME = /^[a-z0-9][a-z0-9._@+'-]{0,253}$/;

/** NAME_CHECK_MS is how long a name being typed waits before it is checked: the owner asked for a check once the field has not changed for 2 s. */
const NAME_CHECK_MS = 2000;

/** nameProblem says what is wrong with a new user's name, "" for nothing: the store's rule, or a name in use among taken. An empty field is nothing, the browser asking for it; one of spaces alone is the rule's where blank is true, else the form's to say. */
function nameProblem(name: string, taken: string[], blank: boolean): string {
  const n = name.trim().toLowerCase();
  if (!n) return blank && name ? t("users.nameBad") : "";
  if (!USER_NAME.test(n)) return t("users.nameBad");
  if ((taken || []).includes(n)) return t("users.nameTaken", { name: n });
  return "";
}

/** userNamesRefusal is the words of what the setting auth.user_names refuses a new name for, as api() has given them, or "" for another error. */
export function userNamesRefusal(e: Error & { code?: string }): string {
  return e.code === "user_name_not_email" || e.code === "user_name_no_mail_domain" || e.code === "user_name_lookup_unanswered" ? e.message : "";
}

/** wordNameError words the server's refusal of a new user's name as the check does, or returns "" for another error: 409, the name is in use; the code user_name_bad, the rule; and what auth.user_names refuses (user_name_not_email, user_name_no_mail_domain, user_name_lookup_unanswered), in the words api() has given it. */
export function wordNameError(e: Error & { status?: number; code?: string }, name: string): string {
  if (e.status === 409) return t("users.nameTaken", { name: name.trim().toLowerCase() });
  if (e.code === "user_name_bad") return t("users.nameBad");
  return userNamesRefusal(e);
}

/** A name's check as a form keeps it (useNameCheck): what is wrong now, and how the field and the submit ask. */
export interface NameCheck {
  /** What the line under the field says, "" for nothing. */
  problem: string;
  /** say puts a text on the line, a refusal the server worded. */
  say(text: string): void;
  /** check checks v at once and reports whether it may be sent. */
  check(v: string): boolean;
  /** typed is told of every keystroke: a fixed name clears the line, a wrong one is checked NAME_CHECK_MS later. */
  typed(v: string): void;
}

/** useNameCheck is a new name's check, against the names taken returns; blank refuses a name of spaces alone too, which the server refuses (the first owner's form says its own words for it). */
export function useNameCheck(taken: () => string[], blank = false): NameCheck {
  const [problem, setProblem] = useState("");
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);
  const check = (v: string) => {
    clearTimeout(timer.current);
    const p = nameProblem(v, taken(), blank);
    setProblem(p);
    return !p;
  };
  return {
    problem,
    say: setProblem,
    check,
    typed(v) {
      clearTimeout(timer.current);
      if (!nameProblem(v, taken(), blank)) setProblem("");
      else timer.current = setTimeout(() => check(v), NAME_CHECK_MS);
    },
  };
}

/** The name's value: the form's own value and set, or neither, the field not controlled and read through inputRef. */
type NameValue =
  | { value: string; set: (v: string) => void; inputRef?: Ref<HTMLInputElement> }
  | { value?: undefined; set?: undefined; inputRef: Ref<HTMLInputElement> };

/**
 * UserNameField is a new user's name as a field row: the input of id,
 * the line msgId under it that says what is wrong (the input marked
 * invalid and described by it), checked by nc as it is typed and left;
 * value and set are the form's own, or neither, the field not controlled
 * (the sign-in card's first owner's form, UiParts D210), its caller
 * reading it through inputRef; name, autocomplete and placeholder
 * are the input's (the first owner's form names it not, as its plain
 * markup did, so that a password manager pairs that form as before),
 * inputRef gives it the focus; typed is told of each keystroke and of
 * each change event (a fill that sends no input event), for a caller
 * that draws from a field not controlled (the first owner's password
 * line, whose rule takes the name).
 */
export function UserNameField({ label, id, msgId, value, set, nc, name, autocomplete, placeholder, inputRef, typed }: NameValue & {
  label: string;
  id: string;
  msgId: string;
  nc: NameCheck;
  name?: string;
  autocomplete: string;
  placeholder?: string;
  typed?: (v: string) => void;
}) {
  return (
    <Field label={label} id={id} wide>
      <input ref={inputRef} id={id} type="text" name={name} class="field-control" autocomplete={autocomplete} autocapitalize="none" spellcheck={false}
        maxLength={MAX_USER_NAME} required placeholder={placeholder} value={value} aria-invalid={nc.problem ? "true" : undefined} aria-describedby={msgId}
        onInput={(ev) => {
          const v = ev.currentTarget.value;
          set?.(v);
          nc.typed(v);
          typed?.(v);
        }}
        onChange={typed ? (ev) => typed(ev.currentTarget.value) : undefined}
        onBlur={(ev) => nc.check(ev.currentTarget.value)} />
      <ResultLine id={msgId} cls="small cubes-msg field-hint" role="status" res={nc.problem ? { text: nc.problem, ok: false, state: true } : null} />
    </Field>
  );
}
