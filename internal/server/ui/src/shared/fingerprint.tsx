// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/fingerprint.tsx
 *
 * A certificate's fingerprint as a part (AP AppPages v2.1, Block 25): the one that the app's connect page shows in a
 * server's Info and in its fingerprint sheet (src/connect/sheets.tsx).
 */

import { CopyPair, copyHandlers } from "./copy";

/**
 * Fingerprint is a certificate's fingerprint as the bare text a user
 * compares, its lines breaking after a colon only (a wbr after each), that
 * copies its colon form on a tap, Enter or Space, with its copy icon
 * beside it. Its own text is its accessible name, so it has no aria-label,
 * which would replace it; the name is its title and its icon's name. cls is
 * a class of its own element, id its id where the page names it.
 */
export function Fingerprint({ fp, cls, name, id }: { fp: string; cls?: string; name: string; id?: string }) {
  const groups = fp.split(":");
  return (
    <CopyPair get={() => fp} label={name}>
      <span id={id} class={"mono tls-fp copyable" + (cls ? " " + cls : "")} role="button" tabIndex={0} title={name} {...copyHandlers(() => fp)}>
        {groups.map((part, i) => (i < groups.length - 1 ? [part + ":", <wbr key={i} />] : part))}
      </span>
    </CopyPair>
  );
}
