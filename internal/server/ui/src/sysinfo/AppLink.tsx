// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/sysinfo/AppLink.tsx
 *
 * System info's fold Add to the Android app (AP ServerTrust, "The link
 * and its code"): the link that adds this server to the app, copyable,
 * and its QR code, which the server draws (GET /api/v1/app-link), read
 * each time the fold is opened; where the server has no address a phone
 * could reach it at, it says so, and, where the proxy's certificate is
 * why, says that; a read that failed says why, with a
 * button that tries again.
 */

import { StateLine } from "../shared/badge";
import { CopyPair } from "../shared/copy";
import { Fold } from "../shared/fold";
import { Link } from "../shared/link";
import { busyProps } from "../shared/question";
import { appLink, folds, loadAppLink } from "./store";

/** NONE is the text of why there is no address, where the proxy's certificate is why (D55-A). */
const NONE: Record<string, string> = { proxy_cert_several: "applink.noneSeveral", proxy_cert_wildcard: "applink.noneWildcard" };

/** AppLinkBody is the fold's body: the link and its code, or why there is none. */
function AppLinkBody() {
  const v = appLink.view;
  if (appLink.error) {
    return (
      <StateLine text={t("applink.failed", { error: appLink.error })} ok={false} cls="small cubes-msg">
        {" "}
        <button type="button" id="app-link-retry" {...busyProps("small", appLink.loading)} onClick={() => loadAppLink()}>{t("credits.retry")}</button>
      </StateLine>
    );
  }
  if (!v) return <p class="muted small">{t("applink.loading")}</p>;
  if (!v.link) return <p id="app-link-none" class="small">{t(NONE[v.why ?? ""] ?? "applink.none")}</p>;
  return (
    <>
      <p class="muted small">{t("applink.intro")}</p>
      <img id="app-link-qr" class="app-link-qr" src={v.qr} alt={t("applink.qrAlt")} />
      <div id="app-link-url" class="mono small sys-url">
        <CopyPair get={() => v.link} label={t("applink.copy")}><Link url={v.link} text={v.link} cls="mono" /></CopyPair>
      </div>
    </>
  );
}

/** AppLinkFold is System info's fold of the link that adds the server to the app. */
export function AppLinkFold() {
  return (
    <Fold id="app-link-info" cls="sys-sub" open={folds.appLink} onToggle={(open) => {
      folds.appLink = open;
      if (open) loadAppLink();
    }} summary={<span>{t("applink.title")}</span>}>
      {folds.appLink && <AppLinkBody />}
    </Fold>
  );
}
