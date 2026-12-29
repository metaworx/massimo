// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/setupcode.tsx
 *
 * A one-time code, shown the one time the server gives it (AP SecondFactor
 * v1.12, Block 18; docs/api-v1.md, "One-time codes"): the next one of a
 * user who signs in with codes or puts the second factor off, and one made
 * for somebody else. It is kept nowhere but in the part that shows it.
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { useLang } from "./lang";
import { fmtShortTime } from "./time";

/**
 * NewCode shows code with the time it ends at (until, RFC 3339), Copy, and
 * "I have kept it", which calls done. text says whose it is and what it is
 * for, in place of the line for one's own. It takes the focus as it is
 * shown, unless quiet (the invitation card shows it at a switch, which
 * keeps the focus).
 */
export function NewCode({ code, until, text, done, quiet }: { code: string; until?: string; text?: string; done: () => void; quiet?: boolean }) {
  useLang();
  const top = useRef<HTMLParagraphElement>(null);
  // biome-ignore lint/correctness/useExhaustiveDependencies: as it is shown, not again where quiet changes
  useLayoutEffect(() => {
    if (!quiet) top.current?.focus();
  }, []);
  return (
    <div class="new-code">
      <p ref={top} tabIndex={-1} class="new-code-text">{text || t("code.keepText")}</p>
      <p class="new-code-value mono">{code}</p>
      {until && <p class="muted small new-code-until">{t("code.until", { date: fmtShortTime(Date.parse(until)) })}</p>}
      <div class="actions">
        <span class="actions-right">
          <button type="button" class="new-code-copy" onClick={async (ev) => {
            const el = ev.currentTarget;
            copied(el, await copyText(code));
          }}>{t("factor.copy")}</button>
          <button type="button" class="primary new-code-kept" onClick={done}>{t("code.kept")}</button>
        </span>
      </div>
    </div>
  );
}
