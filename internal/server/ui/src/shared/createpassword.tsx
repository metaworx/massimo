// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/createpassword.tsx
 *
 * How a user signs in, chosen where one is made or a password is reset (AP
 * Dropdowns v1.4, Block 17, D44-A, D52-C): the select "Signs in with", a
 * password, a one-time code in its place, or a key only, and, for a password,
 * the new password typed twice (NewPassword, shared/password.tsx): one eye
 * for both, the dice, the rule's line and the line of the pair's mismatch.
 * Its two callers are System settings → Users' New user form and the box of a
 * user's Reset password… (admin/Users.tsx), the variants new and reset: they
 * differ in the words of the choices and in what Key only does, none for a
 * new user, the removal of the password, of the second factor and of a pending
 * one-time code for a reset (AP Dropdowns v1.6, D56-D), whose hint says so, and
 * that a sign-in through a provider stays where the user has one (provider);
 * the reset's one-time code says that the password stops working only for a
 * user who has one (hasPassword). The caller keeps the
 * state, which useCreatePassword gives it: the choice, the two values, the
 * refusals the rule made and the fields' refs; it draws the form, sends what
 * the choice says and asks useListWait about the list of common passwords. A
 * one-time code is a signed-in person's to give: where the page is signed in
 * with a key (code false) the select offers none. It reads no global of the
 * web page, so that the app's bundle may take it.
 */

import type { RefObject } from "preact";
import { useRef, useState } from "preact/hooks";
import { hid } from "./cls";
import { Select } from "./field";
import { NewPassword, type NewPasswordProblem, newPasswordProblem } from "./password";

/** What the user signs in with: a password, a one-time code in its place, or neither, API keys alone. */
export type SignsIn = "password" | "code" | "keys";

/** What useCreatePassword holds for its caller. */
export interface CreatePasswordState {
  /** Whether a one-time code is offered. */
  code: boolean;
  /** Whether Key only is offered. */
  keys: boolean;
  /** What is chosen, one of those offered. */
  how: SignsIn;
  setHow: (how: SignsIn) => void;
  /** Whether the choice is the one-time code, and no password is typed. */
  oneTime: boolean;
  /** Whether the choice is Key only, and no password is typed. */
  keysOnly: boolean;
  /** The new password and its repetition. */
  password: string;
  /** The password as the choice sends it: what is typed for a password, else nothing. */
  typed: string;
  setPassword: (v: string) => void;
  again: string;
  setAgain: (v: string) => void;
  /** The count of the submits the rule refused (NewPassword's refused). */
  refused: number;
  passRef: RefObject<HTMLInputElement | null>;
  againRef: RefObject<HTMLInputElement | null>;
  /** Whether something is chosen or typed that differs from how the form started. */
  changed: boolean;
  /** What is wrong with the pair now: null for an acceptable one, and where no password is typed (the code, Key only). */
  problem: (context: readonly string[]) => NewPasswordProblem | null;
  /**
   * refuses is the form's check at a submit, of the pair alone: where it finds a
   * problem it says so and answers true. The rule's refusal is said by the first
   * field's line, the focus then in it; two that differ with the repetition typed
   * are said by its line, the focus in it; else (an empty pair, a repetition left
   * empty) the words go to say, and the focus into the first field, or the
   * repetition where only that is missing.
   */
  refuses: (context: readonly string[], say: (text: string) => void) => boolean;
  /** clear takes both values away and the choice back to where the form started. */
  clear: () => void;
}

/**
 * useCreatePassword is the state of a form that chooses how a user signs in:
 * code and keys, whether a one-time code and Key only are offered, first what
 * is chosen at first (New user: the code, where it is offered, as SecondFactor
 * D111-B has it; the box of a reset: the password, D53-A), else the password.
 */
export function useCreatePassword({ code, keys, first }: { code: boolean; keys: boolean; first: SignsIn }): CreatePasswordState {
  const [chosen, setHow] = useState<SignsIn>(first);
  const [password, setPassword] = useState("");
  const [again, setAgain] = useState("");
  const [refused, setRefused] = useState(0);
  const passRef = useRef<HTMLInputElement>(null);
  const againRef = useRef<HTMLInputElement>(null);
  // what is chosen while it is offered, else the password: who is in and the user may change what is
  const offered = (h: SignsIn) => h === "password" || (h === "code" ? code : keys);
  const how = offered(chosen) ? chosen : "password";
  const start = offered(first) ? first : "password";
  const oneTime = how === "code";
  const keysOnly = how === "keys";
  const problem = (context: readonly string[]) => (oneTime || keysOnly ? null : newPasswordProblem(password, again, context));
  return {
    code,
    keys,
    how,
    setHow,
    oneTime,
    keysOnly,
    password,
    typed: how === "password" ? password : "",
    setPassword,
    again,
    setAgain,
    refused,
    passRef,
    againRef,
    changed: how !== start || password !== "" || again !== "",
    problem,
    refuses(context, say) {
      const found = problem(context);
      if (!found) return false;
      if (found.rule) {
        setRefused((r) => r + 1);
        passRef.current?.focus();
      } else if (found.again) {
        againRef.current?.focus();
      } else {
        say(found.text);
        // the repetition only where it shows (the eye hides it) and the first is there
        (password && againRef.current?.offsetParent ? againRef : passRef).current?.focus();
      }
      return true;
    },
    clear() {
      setPassword("");
      setAgain("");
      setHow(start);
    },
  };
}

/**
 * CreatePassword is the part: the select Signs in with, of the id id + "-how"
 * and its hint's id + "-how-hint", the hint of a choice that is no
 * password, and the pair of the ids id + "-password" and
 * id + "-password-again", its first labelled by the variant (Password for a
 * new user, New password for a reset), its rule's words context; the pair
 * stays in its place, hidden, while another choice is made, what was typed
 * kept. name is the user's, which the reset's hints name; hasPassword and
 * provider are what the reset's hints say of the user. reset hides a
 * password shown again at each of its changes (NewPassword's).
 */
export function CreatePassword({ state, id, variant, name = "", hasPassword = true, provider = false, context, reset }: {
  state: CreatePasswordState;
  id: string;
  variant: "new" | "reset";
  name?: string;
  /** Whether the user has a password (a reset's one-time code hint says it stops working only then). */
  hasPassword?: boolean;
  /** Whether the user signs in through a provider too (a reset's Key only hint says that stays). */
  provider?: boolean;
  context: () => readonly string[];
  reset?: unknown;
}) {
  const fresh = variant === "new";
  const options: [string, string][] = [["password", t("login.password")]];
  if (state.code) options.unshift(["code", t("code.label")]);
  if (state.keys) options.push(["keys", t(fresh ? "users.keyOnlyOption" : "users.keyOnlyRemoveOption")]);
  const codeHint = fresh ? "users.codeHint" : hasPassword ? "users.resetCodeHint" : "users.resetCodeHintNoPassword";
  const keysHint = fresh ? t("users.keyOnlyHint") : t("users.keyOnlyRemoveHint", { name }) + (provider ? " " + t("users.keyOnlyRemoveProvider") : "");
  const hint = state.oneTime ? t(codeHint, { name }) : state.keysOnly ? keysHint : undefined;
  return (
    <>
      <Select label={t("users.signInWith")} id={id + "-how"} wide options={options} value={state.how} onChange={(v) => state.setHow(v === "code" || v === "keys" ? v : "password")}
        hint={hint} hintId={id + "-how-hint"} />
      <NewPassword ids={[id + "-password", id + "-password-again"]} names={["password", "again"]} label={t(fresh ? "login.password" : "users.password")} reset={reset}
        value={state.password} set={state.setPassword} again={state.again} setAgain={state.setAgain} inputRef={state.passRef} againRef={state.againRef}
        context={context} refused={state.refused} suggest cls={hid(state.oneTime || state.keysOnly).trim() || undefined} />
    </>
  );
}
