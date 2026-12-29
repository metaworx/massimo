// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/signin/Invitation.tsx
 *
 * The question of an invitation's link opened while someone is signed in (AP
 * Apartments v1.6, Block 15): "Sign out and accept the invitation?", under ☰,
 * in the page's own question (shared/question.tsx), its Cancel with the focus,
 * so that an Enter signs nobody out. Yes signs out and the sign-in's card takes
 * the invitation; anything else, Escape or a click outside among it, keeps the
 * session and forgets the invitation (login.js takeInvitation).
 */

import { signal } from "@preact/signals";
import { useLayoutEffect, useState } from "preact/hooks";
import { useLang } from "../shared/lang";
import { live } from "../shared/live";
import { mainMenuButton } from "../shared/menu";
import { Question, useAsk } from "../shared/question";
import { mounter } from "../shared/region";

/** The ask shown: who is signed in, what Yes does, and what anything else does; id tells one ask's box from the next's. */
interface Asking {
  id: number;
  name: string;
  accept: () => unknown;
  drop: () => void;
}

const asking = signal<Asking | null>(null);

let asks = 0;

/** The box of one ask. */
function Box({ a }: { a: Asking }) {
  useLang();
  const [held] = useState(() => live({ asking: true }));
  const ask = useAsk<HTMLElement>(held);
  const [accepted, setAccepted] = useState(false);
  ask.ref.current = mainMenuButton.current;
  const over = !ask.asking;
  // biome-ignore lint/correctness/useExhaustiveDependencies: told once, as the question ends
  useLayoutEffect(() => {
    if (!over) return;
    if (!accepted) a.drop();
    if (asking.peek() === a) asking.value = null;
  }, [over]);
  if (over) return null;
  return (
    <Question ask={ask} kind="warning" text={t("invite.ask", { name: a.name })} yes={t("invite.accept")} focusNo onYes={async () => {
      setAccepted(true);
      ask.done(false);
      // not awaited: the sign-out ends with the sign-in's card closed
      a.accept();
    }} />
  );
}

/** Invitation is the question while an ask waits, nothing else. */
function Invitation() {
  const a = asking.value;
  return a && <Box key={a.id} a={a} />;
}

const mount = mounter("invitation-ask", () => <Invitation />);

/** closeInvitation takes the question away without its answer, where the session it asks about has ended. */
export function closeInvitation(): void {
  asking.value = null;
}

/** askInvitation asks the user signed in, name, whether to sign out and accept an invitation: accept does it, drop forgets it. */
export function askInvitation(name: string, accept: () => unknown, drop: () => void): void {
  // a question shown stays: its Yes takes the invitation held then, the latest
  if (!mount() || asking.peek()) return;
  asking.value = { id: ++asks, name, accept, drop };
}
