// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/grouptitle.tsx
 *
 * The title of a section inside a card (AP Dropdowns v1.3, Block 8): My
 * profile's Sessions and keys and Linked accounts, Notifications' groups,
 * Appearance, the server backups' Backups, Targets and Keys. One heading,
 * an h3 of the one class group-title, muted, a line above it (none above
 * the first of Notifications' groups), as the cards' own titles are h3
 * already; the cards' titles (section-title), a column's heading
 * (ColumnHead) and the plain h4s that head lists in a card are not it.
 * It reads no global of the web page: the text is the caller's, and so is
 * what it puts at the row's right end.
 */

import type { ComponentChildren } from "preact";
import { useId } from "preact/hooks";

/**
 * GroupTitle is a section's title, title, of the id given where the page
 * names it (a section's aria-labelledby). It takes tabIndex -1, so that
 * the focus can be put on it by script, where the row that held it goes,
 * without its being a stop of the Tab key. end is content at the right
 * end of its row (the section's ⓘ, its ⋯); the title is then the
 * heading's name alone, not the button's as well.
 */
export function GroupTitle({ title, id, end }: { title: string; id?: string; end?: ComponentChildren }) {
  const textId = "group-title-" + useId();
  return (
    <h3 id={id} class="group-title" tabIndex={-1} aria-labelledby={end ? textId : undefined}>
      <span id={end ? textId : undefined} class="group-title-text">{title}</span>
      {end ? <span class="group-title-end">{end}</span> : null}
    </h3>
  );
}
