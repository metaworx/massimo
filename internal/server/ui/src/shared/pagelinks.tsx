// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/pagelinks.tsx
 *
 * A row of page links (AP AppPages v1.1, Block 11; the page-switch of
 * chrome/Bar.tsx before): a button per page with its icon and its name
 * (.page-link-label), the icon alone below 900 px but for the page shown
 * (style.css; its tooltip, the page's own, tooltip.tsx, then names it),
 * the page shown filled and marked current, a click on it
 * opening nothing, and all of them as wide as the longest name among
 * those shown (--tab-name), measured while the row is shown, to the
 * fraction, also of a name hidden on a phone. The row of a server's
 * settings pages (chrome/Bar.tsx) and the app's list (connect.tsx) draw
 * it, and take no global of the web page by it.
 */

import { useLayoutEffect, useRef } from "preact/hooks";
import { Icon } from "./icon";
import { useLang } from "./lang";

/** A page of the row: its view, its icon's symbol, the key of its name, and the classes that hide it from who may not open it. */
export interface PageLink {
  view: string;
  icon: string;
  key: string;
  needs?: string;
}

/**
 * PageLinks is the row of pages, current the view shown; onPick is told of
 * a page other than it. The names are measured again as the row is shown,
 * the language changes or one of watch changes, which are what else may
 * change the buttons shown. label is the key of the row's name for a
 * screen reader: the settings pages' by default.
 */
export function PageLinks({ pages, current, onPick, shown = true, watch = [], label = "page.switch" }: { pages: PageLink[]; current: string; onPick: (view: string) => void; shown?: boolean; watch?: unknown[]; label?: string }) {
  const lang = useLang();
  const ref = useRef<HTMLElement>(null);
  // biome-ignore lint/correctness/useExhaustiveDependencies: measured again when the row is shown, the language changes, the pages change or something in watch does, which changes the buttons shown; the names are read from the drawing itself.
  useLayoutEffect(() => {
    const nav = ref.current;
    if (!nav || !shown || !nav.offsetParent) return;
    const range = document.createRange();
    const widths = [...nav.querySelectorAll<HTMLElement>(".page-link")].filter((b) => b.offsetParent).map((b) => {
      const label = b.querySelector(".page-link-label");
      if (!label) return 0;
      range.selectNodeContents(label);
      return range.getBoundingClientRect().width;
    });
    if (widths.length) nav.style.setProperty("--tab-name", Math.ceil(Math.max(...widths)) + "px");
  }, [shown, lang, pages.map((p) => p.view).join(" "), ...watch]);
  return (
    <nav ref={ref} class="page-switch" aria-label={t(label)}>
      {pages.map((p) => {
        const here = p.view === current;
        return (
          <button key={p.view} type="button" class={"page-link " + (p.needs || "") + (here ? " current" : "")} data-view={p.view} aria-current={here ? "page" : undefined}
            data-tip={t(p.key)} onClick={() => here || onPick(p.view)}>
            <Icon symbol={p.icon} cls="ni" />
            <span class="page-link-label">{t(p.key)}</span>
          </button>
        );
      })}
    </nav>
  );
}
