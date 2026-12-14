// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/affected.tsx
 *
 * A change that makes users need a second factor, as the server asks
 * about it (AP SecondFactor v1.14, Block 20, D97-A; docs/api-v1.md, "A
 * change that asks for confirmation"): the mark of a capability, a role's
 * Save, enabling a capability or a role, and a user's Save. The server
 * refuses such a change once or twice before it makes it:
 *
 * - 409 2fa_choose_first: whoever makes it would need a factor too. The
 *   dialog asks whether to set it up now, or later with a one-time code,
 *   and the change is sent again, with own_code=1 for the second; the
 *   code its answer holds is then shown.
 * - 409 2fa_affects: others would need one. A question floats from the
 *   control that asked, with who they are, and its Yes sends the change
 *   again, confirmed.
 *
 * Cancel at either changes nothing: the request fails as Cancelled
 * (action.ts), which says nothing.
 */

import type { ComponentChildren } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import { Cancelled } from "./action";
import { useLang } from "./lang";
import { Question, useAsk } from "./question";

/** One of those a change affects, as the refusal lists them. */
interface Affected {
  name: string;
  display?: string;
  never_signed_in?: boolean;
  has_code?: boolean;
}

/**
 * The dialogs of one's own the sign-in's region gives (signin/Unlock.tsx):
 * choose asks how one comes by a second factor, null for Cancel; keepCode
 * shows a one-time code until it is kept.
 */
export const dialogs: {
  choose?: () => Promise<"setUp" | "code" | null>;
  keepCode?: (code: string, until?: string, text?: string) => Promise<void>;
} = {};

/** Confirmed sends a change, asking what the server asks about it first; req sends it with the query it is given. */
export type Confirmed = <T>(req: (query: string) => Promise<T>) => Promise<T>;

/** The question shown: who is affected, how many more, and its answer. */
interface Asking {
  affected: Affected[];
  others: number;
  answer: (yes: boolean) => void;
}

/**
 * useAffected is a control's way to send such a change: send is Confirmed,
 * its question floating from the element from gives as it comes, and
 * question is that question, which the control draws beside itself.
 */
export function useAffected(from: () => HTMLElement | null | undefined): { send: Confirmed; question: ComponentChildren } {
  const ask = useAsk<HTMLElement>();
  const [asking, setAsking] = useState<Asking | null>(null);
  const pending = useRef<Asking | null>(null);
  const answer = (yes: boolean) => {
    const a = pending.current;
    pending.current = null;
    setAsking(null);
    a?.answer(yes);
  };
  // a control that leaves the page takes its question along
  // biome-ignore lint/correctness/useExhaustiveDependencies: at the end of the control's life alone
  useEffect(() => () => answer(false), []);

  const confirm = (affected: Affected[], others: number) => new Promise<boolean>((resolve) => {
    pending.current = { affected, others, answer: resolve };
    setAsking(pending.current);
    ask.ref.current = from() || null;
    ask.ask();
  });

  const send: Confirmed = async <T,>(req: (query: string) => Promise<T>) => {
    let own = false;
    let confirmed = false;
    for (;;) {
      const query = [own ? "own_code=1" : "", confirmed ? "second_factor=confirmed" : ""].filter(Boolean).join("&");
      try {
        const got = await req(query ? "?" + query : "");
        const code = got as { setup_code?: string; setup_code_expires_at?: string } | null;
        if (own && code?.setup_code) {
          await dialogs.keepCode?.(code.setup_code, code.setup_code_expires_at);
          await loadMe(); // this session now has what needs the factor off, until the code is given
        }
        return got;
      } catch (e) {
        const err = e as Error & { code?: string; data?: { affected?: Affected[]; others?: number } };
        if (err.code === "2fa_choose_first" && !own) {
          const how = await dialogs.choose?.();
          if (!how) throw new Cancelled();
          own = how === "code";
        } else if (err.code === "2fa_affects" && !confirmed) {
          if (!(await confirm(err.data?.affected || [], err.data?.others || 0))) throw new Cancelled();
          confirmed = true;
        } else throw e;
      }
    }
  };

  const question = ask.asking && asking && (
    <List ask={{ ...ask, done: (focus?: boolean) => {
      answer(false);
      ask.done(focus);
    } }} asking={asking} yes={async () => {
      answer(true);
      ask.done();
    }} />
  );
  return { send, question };
}

/** List is the question: what the change does, those it affects with what each has, and how many more there are. */
function List({ ask, asking, yes }: { ask: ReturnType<typeof useAsk<HTMLElement>>; asking: Asking; yes: () => Promise<void> }) {
  useLang();
  return (
    <Question ask={ask} cls="affected-ask" text={t("affected.text")} yes={t("affected.yes")} onYes={yes}>
      <ul class="affected-list">
        {asking.affected.map((a) => (
          <li key={a.name}>
            <span class="affected-name">{a.display || a.name}</span>
            {a.has_code ? <span class="muted small">{t("affected.hasCode")}</span> : a.never_signed_in && <span class="muted small">{t("affected.atFirst")}</span>}
          </li>
        ))}
        {asking.others > 0 && <li class="muted affected-others">{tn("affected.others", asking.others)}</li>}
      </ul>
    </Question>
  );
}
