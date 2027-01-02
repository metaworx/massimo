// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/caption.tsx
 *
 * The caption, the fourth level of the headers (AP UiCleanup, Block 8,
 * D70-A; docs/ui-internals.md, "Headers and their levels"): the small title over a
 * list or a set of fields, in a group, a panel, a form or a box: a room's
 * configuration's Radiator thermostats and Devices, the lists of the copy's
 * choices, the users inside an Integrations panel, a repair's name, the
 * sections of the help of the messages. One look, the class caption: 0.9
 * rem, weight 600, no line (style.css); its place is the context's. An h4,
 * and an h5 inside a group (the title of a GroupTitle above it, as a
 * repair's name is under the repair box's title), so that no level is
 * skipped. In a box headed by an h4 itself, a room's tile under its Cube's
 * card, both are one level lower (HeadingDepth), as is a group's title.
 * The plain scripts (week-program.js, src/connect/infosection.tsx) write the same
 * element and class. It reads no global of the web page: the text is the
 * caller's.
 */

import { type ComponentChildren, createContext } from "preact";
import { useContext } from "preact/hooks";

/** HeadingDepth is how many levels lower than under a card's title a group's title and a caption are: 1 in a room's tile. */
export const HeadingDepth = createContext(0);

/**
 * Caption is a caption of the text title. group makes it an h5, for one
 * that stands under a group's title (a GroupTitle, an h4), else it is an
 * h4 under a card's title. cls is a class of the caller's for what it
 * finds the caption by or places it with (the look is the class caption's
 * alone), id the heading's id.
 */
export function Caption({ title, group, cls, id }: { title: ComponentChildren; group?: boolean; cls?: string; id?: string }) {
  const Tag = `h${4 + useContext(HeadingDepth) + (group ? 1 : 0)}` as "h4" | "h5" | "h6";
  return <Tag id={id} class={cls ? "caption " + cls : "caption"}>{title}</Tag>;
}
