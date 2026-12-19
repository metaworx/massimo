// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/header/AppOld.tsx
 *
 * The notice that the app is older than this server needs, at the top of
 * the page (#app-old-slot; AP AppPages v1.4, Block 22, D30-F): in the app,
 * where the bridge's number (`massimo.version`) is below the `min` of
 * /healthz's `app_contract` (shared/app.ts appOld), a note that stays, with
 * no Hide, and blocks nothing; none in a browser, and none where the app is
 * as new as the server needs. The sign-in card draws the same one
 * (signin/Card.tsx), since the page is hidden while signed out. It only
 * shows a message.
 */

import { appOld } from "../shared/app";
import { useLang } from "../shared/lang";
import { Notice } from "../shared/badge";

/** AppOld is the notice, drawn only while the app is older than the server needs. */
export function AppOld() {
  useLang();
  if (!appOld.value) return null;
  return <Notice id="app-old" cls="app-old" role="note" text={t("notice.appOld")} />;
}
