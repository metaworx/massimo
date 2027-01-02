// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/lines.tsx
 *
 * The text of a result line whose lines each went their own way (the
 * House panel's, a line per room).
 */

import { type ComponentChildren, Fragment } from "preact";
import type { Outcome } from "./action";

/**
 * resultText is what a result line draws of res: its text, or where res
 * has lines, each in a span of its own, ok or bad by how it went, the
 * line breaks between them text, so that the element reads as res.text.
 */
export function resultText(res: Outcome | null | undefined): ComponentChildren {
  if (!res?.lines) return res?.text;
  return res.lines.map((line, i) => (
    <Fragment key={i}>
      {i > 0 && "\n"}
      <span class={line.ok ? "ok" : "bad"}>{line.text}</span>
    </Fragment>
  ));
}
