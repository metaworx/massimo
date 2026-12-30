// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/ownid.ts
 *
 * An element's id that no other of the page has, for aria-labelledby and
 * its like: from a counter, as Preact's useId restarts in each root the
 * page draws, so that a dialog could be named by another root's element.
 */

import { useState } from "preact/hooks";

let seq = 0;

/** useOwnId is an id for one element of the part, the same at every drawing. */
export function useOwnId(prefix = "own"): string {
  const [id] = useState(() => prefix + "-" + ++seq);
  return id;
}
