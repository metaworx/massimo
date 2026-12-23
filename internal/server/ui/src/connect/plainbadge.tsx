// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/connect/plainbadge.tsx
 *
 * The badge of a server reached over plain HTTP, in the apps' connect page's
 * list and in the list of those found (AP AppPages v2.2, Block 31, D57-A).
 */

import { Badge } from "../shared/badge";
import { Mark } from "../shared/icon";

/**
 * PlainBadge is the amber badge "http", a warning's mark before the word,
 * which is the protocol's own in every language. Its tooltip says that the
 * connection is not private, and is its name for a screen reader too, which
 * would else hear "http" alone: hence the badge that is a drawing (Badge's
 * sign).
 */
export function PlainBadge() {
  return <Badge kind="warn" title={t("connect.info.notPrivate")} sign={<><Mark state="warn" blink="warn:http" />http</>} />;
}
