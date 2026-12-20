// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/toasttagged.tsx
 *
 * A text with tags drawn as elements (AP UiCleanup, D113-B): the parts that
 * tTags of i18n.js reads from a translated text, a string, a bold or italic
 * part, a line break, or a code with its copy icon. A message's card draws
 * its text so (toastcard.tsx), and so does the help of the messages'
 * bar (toasthelp.tsx). Drawn as elements, never as markup written into the
 * page.
 */

import { CopyPair } from "./copy";
import { plainText, type TagPart } from "./toaststore";

/** Tagged draws the parts of a text with tags, a code with its copy icon. */
export function Tagged({ parts }: { parts: TagPart[] }) {
  return (
    <>
      {parts.map((p, i) => {
        if (typeof p === "string") return p;
        if (p.tag === "br") return <br key={i} />;
        if (p.tag === "b") return <b key={i}><Tagged parts={p.parts} /></b>;
        if (p.tag === "i") return <i key={i}><Tagged parts={p.parts} /></i>;
        const code = plainText(p.parts, "\n");
        return (
          <CopyPair key={i} get={() => code} label={t("copy.what", { what: code })}>
            <code><Tagged parts={p.parts} /></code>
          </CopyPair>
        );
      })}
    </>
  );
}
