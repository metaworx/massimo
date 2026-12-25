# AP BrowserCheck v1.0: Browser check at page load

## TL;DR

A small script of old JavaScript tests, at the page's load, for what the page
needs of a browser, and shows a warning, without blocking, where some of it
is missing. It is roadmap item 19, for 0.20.

- no check at all → `ui/browser-check.js` (ES5), first script of both pages
- syntax: `eval` refused by the CSP → `ui/browser-probe.js` sets a flag
- hard needs only; nothing cosmetic; no list of browser versions
- warning: a frame of the skeleton, hidden → shown, also in the loading state
- text: `data-i18n`; where `i18n.js` cannot run → the check reads the JSON
- closed by its button, until the next load

### Blocks

1. The probe, the check, the frame, the texts, the guards, the documents

## Discussion

### Decided by the owner

| Id | Taken |
|----|-------|
| D1-A | Syntax is tested by a probe file in the newest syntax the parts use; it sets a flag where the browser can read it. |
| D2-A | The text is English in the skeleton with `data-i18n`; where `i18n.js` cannot run, the check reads the language's JSON with `XMLHttpRequest`. |
| D3-A | Hard needs only: a lack that breaks the page. A cosmetic lack raises no warning. |

The item itself is the owner's, of 2026-12-09: test for what the page needs,
not for a list of versions; warn, without blocking; a plain script of old
JavaScript, since a browser too old cannot load the parts.

## Analysis

Read from the code on 2026-12-25; nothing was tried in an old browser.

### Why now

Since the app's connect page is built from parts too, a WebView too old for
the parts shows nothing there, and 0.20 ships the app.

### What exists

- No check of the browser, no `noscript`, no text about an old browser.
- `boot.js`, in the head of `index.html`, is not old JavaScript itself
  (`const`, an arrow function), and `connect.html` does not load it.
- While the page loads, `body.loading` shows `#boot` alone (`style.css`),
  and a browser too old never leaves that state.
- The pages' Content-Security-Policy (`ui.go`, and the `<meta>` of
  `connect.html`) refuses inline scripts, inline styles, `eval` and
  `new Function`. A style set from script (`el.style`) is allowed.
- `i18n.js` reads its texts with `fetch` and needs ES2015 and
  `String.prototype.matchAll`.

### What the page needs

The parts are bundled for ES2022 (`tools/uibundle/main.go`), so a syntax the
browser does not know takes the whole bundle.

| Kind | Needed, with no way round it in the code |
|------|------------------------------------------|
| Syntax | `?.`, `??`, `??=`, class fields (instance and static), `catch` without a binding, numeric separators, `\p{…}` in a regular expression |
| Library | `Array.prototype.at`, `Promise.allSettled`, `String.prototype.matchAll`, `Object.fromEntries` |
| Page | `fetch`, `AbortController`, `EventSource`, `customElements`, `ResizeObserver`, `MutationObserver`, `queueMicrotask`, `crypto.getRandomValues`, `TextEncoder`, `URLSearchParams` |
| Elements | `dialog.showModal`, `replaceChildren`, `getAnimations` |
| Sign-in | `WebAssembly` |
| Stylesheet | `:has()`, `dialog:modal` (also asked of `closest` and `matches` by the scripts), `inset` |

Left out, as cosmetic or with a way round it: `color-mix()`, container units,
`:focus-visible`, the `translate` property, `dvh`, `inert`,
notifications and the service worker, the clipboard.

### Related

The analysis of what retired plans left open homes "the oldest WebView the
app's pages can work in" on roadmap item 19. This plan's check covers it;
striking that item is the work of the session sorting that analysis.

## Implementation Plan

### Block 1: The probe, the check, the frame, the texts, the guards, the documents

Files: `internal/server/ui/browser-probe.js` and `browser-check.js` (new),
`index.html`, `connect.html`, `style.css`, `i18n/*.json`,
`internal/server/ui.go`, `internal/server/ui_test.go`,
`tools/ui-test/test_browser_check.py` (new), `docs/ui.md`, `docs/ui-testing.md`
where the kit grows, and a fragment under `CHANGELOG.d/0.20/Added/`.

1. `browser-probe.js`: a classic script, inside one block so that it adds no
   name to the page, holding one small use of each syntax of the table above.
   Its last statement sets `window.massimoSyntax = true`.
   A browser that cannot parse it sets nothing.
2. `browser-check.js`: ES5, one function called at once, no name added to
   the page but `window.massimoBrowser`, `{missing: [...]}`, for the tests.
   - It tests each need of the table by its presence; the syntax by the
     probe's flag; the stylesheet's by `CSS.supports` with `selector(...)`
     and `inset`, a browser without `CSS.supports` counting as lacking them.
   - Nothing missing: it does nothing more.
   - Something missing: once the document is read, it shows `#browser-warning`
     (`hidden` taken off) and writes the missing names, as text, into
     `#browser-missing`.
   - The close button hides the frame until the next load.
   - Where `i18n.js` cannot run (no `fetch`, no `Promise`, no
     `String.prototype.matchAll`, or the probe's flag unset where `i18n.js`
     needs that syntax), it reads `ui/i18n/<lang>.json` with `XMLHttpRequest`,
     the language chosen as `i18n.js` chooses it, and writes the frame's texts
     as text. A request that fails leaves the English of the skeleton.
3. Both pages load `browser-probe.js`, then `browser-check.js`, as their first
   scripts: in `<head>`, in `index.html` ahead of `boot.js`.
4. The frame `#browser-warning` (`role="alert"`, `hidden`) in `index.html` and
   in `connect.html`: a title, a hint, the line of what is missing, and a
   labelled close button; the static texts with `data-i18n`.
   The hint names the update of the browser and, for Android, of
   "Android System WebView".
5. `style.css`: the frame at the top of the window, above `#boot`, in light
   and dark, at 390 px first, written with properties an old browser knows
   (no `inset`, no `gap`, no `:has()`), and shown in the loading state:
   `body.loading` hides everything but `#boot` and the frame.
6. The keys in all six `ui/i18n/<lang>.json`, FR, IT, NL and PL
   machine-translated and marked as the others are.
7. `ui.go`: both files embedded. `ui_test.go`: the connect page's exact list
   of scripts; a test that `browser-check.js` is old JavaScript (no `=>`,
   `const`, `let`, `class`, backtick, spread, `async`) and that both pages
   load the two files first, the probe ahead of the check.
8. `tools/ui-test/test_browser_check.py`, at both widths, on `/` and on the
   connect page: nothing missing, no frame; `EventSource` removed before the
   page's scripts, the frame names it, the page still works, and the button
   closes it; the probe answered empty, the frame names the syntax;
   German chosen, German text; `fetch` removed, the text still German, read
   by the check itself, in the loading state.
9. `docs/ui.md`: the two scripts in the list of the plain scripts and the
   frame in the skeleton's description; the fragment in `CHANGELOG.d/0.20/Added/`.

Tests: `go test ./internal/server -run 'TestUI'`; the new UI test file alone;
the whole suites on CI.

**Verification:**
with every need present neither page shows the frame; with one removed the
frame shows, names it, and the page behind it is as usable as before;
`TestUIPage`, `TestUINoHTMLInjection`, `TestUIScriptGlobals`,
`TestUIFileHeaders` and `TestUITranslations` pass.

## Proposed commit message

    chore(aps): +BrowserCheck v1.0, a check of the browser at the page's load

    A script of old JavaScript tests for what the page needs of a browser and warns, without blocking, where some of it is missing; roadmap item 19, for 0.20.

    File-revision-v1: GUIDELINES/wip/2026-12-25_05-11_AP_BrowserCheck_browser_check_at_page_load.md::v1.0::2026-12-25::All::One block, D1-A, D2-A and D3-A taken
    Assisted-by: claude-code:claude-fable-5-2

## Change History

- **v1.0** (2026-12-25): first revision, after the TL;DR gate.
