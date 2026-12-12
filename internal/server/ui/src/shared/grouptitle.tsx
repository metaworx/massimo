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

import type { ComponentChildren, Ref } from "preact";
import { useState } from "preact/hooks";

/** Counts the titles made, for the id of a title's text. */
let seq = 0;

/**
 * GroupTitle is a section's title, title, of the id given where the page
 * names it (a section's aria-labelledby). It takes tabIndex -1, so that
 * the focus can be put on it by script, where the row that held it goes,
 * without its being a stop of the Tab key; titleRef is its element, for
 * that (a component's own ref is not passed on). end is content at the
 * right end of its row (the section's ⓘ, its ⋯); the title is then the
 * heading's name alone, not the button's as well. The id of its text is
 * from a counter, as useId restarts in each root the page draws, so that
 * it could be another title's.
 */
export function GroupTitle({ title, id, end, titleRef }: { title: string; id?: string; end?: ComponentChildren; titleRef?: Ref<HTMLHeadingElement> }) {
  const [textId] = useState(() => "group-title-" + ++seq);
  return (
    <h3 id={id} ref={titleRef} class="group-title" tabIndex={-1} aria-labelledby={end ? textId : undefined}>
      <span id={end ? textId : undefined} class="group-title-text">{title}</span>
      {end ? <span class="group-title-end">{end}</span> : null}
    </h3>
  );
}
