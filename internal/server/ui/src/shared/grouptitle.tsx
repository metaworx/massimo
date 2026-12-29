// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/grouptitle.tsx
 *
 * The group's title, the third level of the headers (AP UiCleanup, Block 8,
 * D70-A; docs/ui.md, "Headers and their levels"): the title of a titled
 * part of a card, My profile's Sessions and keys and Linked accounts,
 * Notifications' groups, Appearance, the server backups' Backups, Targets
 * and Keys, Integrations' Waiting and Found, Update history, the repair
 * box's title. One heading, an h4 of the one class group-title, muted, a
 * line above it (none above the first of Notifications' groups), below the
 * card's own title, an h3 of the card's head; the caption (Caption, an h4,
 * or an h5 inside a group) is the small title over a list or a set of
 * fields, and a column's heading (ColumnHead) is no title of this model.
 * The plain scripts write the same element and class. It reads no global
 * of the web page: the text is the caller's, and so is what it puts at the
 * row's right end.
 */

import type { ComponentChildren, Ref } from "preact";
import { useContext, useState } from "preact/hooks";
import { HeadingDepth } from "./caption";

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
  const Tag = `h${4 + useContext(HeadingDepth)}` as "h4" | "h5";
  return (
    <Tag id={id} ref={titleRef} class="group-title" tabIndex={-1} aria-labelledby={end ? textId : undefined}>
      <span id={end ? textId : undefined} class="group-title-text">{title}</span>
      {end ? <span class="group-title-end">{end}</span> : null}
    </Tag>
  );
}
