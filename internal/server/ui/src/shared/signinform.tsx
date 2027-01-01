// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/signinform.tsx
 *
 * The password way's form of a sign-in (AP AppPages v2.2, Block 31): the
 * user's name, the password with its eye (password.tsx), the line that says
 * how it went, a state or what went wrong, and Sign in, a real form with named fields, for a password
 * manager. The sign-in's card draws it (signin/Card.tsx); it knows nothing of
 * sessions and reaches no state of its page: its caller says when it is busy
 * or off and what the line says, takes the name and the password at the
 * submit, and gives the rest of its own as content. The fields are not
 * controlled (AP UiParts D210): a draw never sets what they hold, they are
 * read at the submit, the name trimmed, and emptied only by the caller,
 * through the refs it holds; the eye is hidden again each time reset changes.
 * A submit while busy or off, a second Enter among them, does nothing (AP
 * LooseEnds, Block 2), busy and off as last drawn; the caller's useBusy stops
 * a second one in the same task. The focus is the caller's to give, through
 * the refs. Buttons given in the slots are type="button", since cancel stands
 * before Sign in and Enter would press it.
 */

import type { ComponentChildren, RefObject } from "preact";
import type { Outcome } from "./action";
import { ResultLine } from "./badge";
import { hid } from "./cls";
import { useLang } from "./lang";
import { PasswordInput } from "./password";
import { busyProps } from "./question";

/** SignInForm is the form; lead stands before the name, children between the password and the line, cancel left of Sign in, after under the buttons. */
export function SignInForm({ hidden, busy, off, said, reset, name, userRef, passRef, onSubmit, lead, cancel, after, children }: {
  hidden: boolean;
  busy: boolean;
  off: boolean;
  said: Outcome | null;
  reset: unknown;
  /** What the name's field holds as it is made, none for an empty one. */
  name?: string;
  userRef: RefObject<HTMLInputElement | null>;
  passRef: RefObject<HTMLInputElement | null>;
  onSubmit: (user: string, password: string) => void;
  lead?: ComponentChildren;
  cancel?: ComponentChildren;
  after?: ComponentChildren;
  children?: ComponentChildren;
}) {
  useLang();
  const submit = (ev: Event) => {
    ev.preventDefault();
    if (busy || off) return;
    onSubmit((userRef.current?.value || "").trim(), passRef.current?.value || "");
  };
  return (
    <form id="login-form" method="post" class={hid(hidden).trim() || undefined} onSubmit={submit}>
      {lead}
      <label><span>{t("login.user")}</span> <input ref={userRef} type="text" id="login-user" name="username" autocomplete="username" autocapitalize="none" spellcheck={false} defaultValue={name} /></label>
      <div class="login-field">
        <label for="login-password">{t("login.password")}</label>
        <PasswordInput id="login-password" name="password" autocomplete="current-password" inputRef={passRef} reset={reset} />
      </div>
      {children}
      <ResultLine id="login-error" cls="small" role="alert" res={said} />
      <div class="actions">
        {cancel}
        <button type="submit" {...busyProps("primary", busy, off)}>{t("login.submit")}</button>
      </div>
      {after}
    </form>
  );
}
