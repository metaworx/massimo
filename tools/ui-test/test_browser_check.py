# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The check of the browser at a page's load (browser-probe.js,
browser-check.js), on the page at / and on the apps' connect page: with
everything there, no warning; with something the page needs taken away
before its scripts, the warning names it and can be closed, the page as
usable as before; and its text is in the page's language, read by the
check itself where the page cannot translate it. Under the warning, a
line for what will not work without each missing need, in the page's
language."""
import json
from pathlib import Path

import pytest

from conftest import URL
from helpers import own_page, safe_route, settled, wait_rooms, wait_until

PAGES = pytest.mark.parametrize("where", ["web", "connect"])
WARNING = "#browser-warning"
TITLE = "#browser-warning .browser-title"
TITLES = {"en": "This browser is too old for Massimo", "de": "Dieser Browser ist zu alt für Massimo"}
MISSING = "window.massimoBrowser.missing"
# The texts of what will not work that are shown, read by evaluate:
# Playwright's locators need the MutationObserver that one need takes away.
EFFECTS = "Array.from(document.querySelectorAll('#browser-effects li:not([hidden])'), li => li.textContent.trim())"
TABLES = Path(__file__).resolve().parents[2] / "internal" / "server" / "ui" / "i18n"


def said(page, texts):
    """Waits until the warning is shown with exactly the texts of what will
    not work: whether it did, and the last look."""
    return settled(page, lambda: page.evaluate(f"document.getElementById('browser-warning').hidden ? [] : {EFFECTS}"),
                   lambda got: got == texts, 10)


def effect(lang, key):
    """The text of the effect of a key in the language's table."""
    return json.loads((TABLES / f"{lang}.json").read_text(encoding="utf-8"))[f"browser.effect.{key}"]


def without(name):
    """An init script that takes name, a dotted path from the window, away."""
    owner, _, prop = name.rpartition(".")
    return f"delete {owner or 'window'}.{prop};"


def unsupported(query):
    """An init script after which CSS.supports says no to query, its first argument."""
    return ("var supports = CSS.supports.bind(CSS); CSS.supports = function (q, v) {"
            f" if (q === {json.dumps(query)}) return false; return v === undefined ? supports(q) : supports(q, v); }};")


# As a browser without dialog:modal: CSS.supports says no to it, and a
# selector that holds it is refused.
NO_MODAL = unsupported("selector(dialog:modal)") + (
    "for (const [proto, name] of [[Document.prototype, 'querySelector'], [Document.prototype, 'querySelectorAll'],"
    " [Element.prototype, 'querySelector'], [Element.prototype, 'querySelectorAll'], [Element.prototype, 'matches'],"
    " [Element.prototype, 'closest']]) { const of = proto[name]; proto[name] = function (selector) {"
    " if (String(selector).includes(':modal')) throw new DOMException(`'${selector}' is not a valid selector`, 'SyntaxError');"
    " return of.call(this, selector); }; }")


# Each need browser-check.js tests: its name, the init script that takes it
# away (None for the syntax, taken away by the probe's answer) and the key of
# the text of what will not work without it.
NEEDS = [
    ("syntax", None, "load"),
    ("Array.at", without("Array.prototype.at"), "pages"),
    ("Promise.allSettled", without("Promise.allSettled"), "settled"),
    ("String.matchAll", without("String.prototype.matchAll"), "load"),
    ("Object.fromEntries", without("Object.fromEntries"), "load"),
    ("fetch", without("fetch"), "server"),
    ("AbortController", without("AbortController"), "server"),
    ("EventSource", without("EventSource"), "live"),
    ("customElements", "Object.defineProperty(window, 'customElements', {value: undefined});", "week"),
    ("ResizeObserver", without("ResizeObserver"), "load"),
    ("MutationObserver", without("MutationObserver"), "load"),
    ("queueMicrotask", without("queueMicrotask"), "load"),
    ("crypto.getRandomValues", "Object.defineProperty(Crypto.prototype, 'getRandomValues', {value: undefined});", "save"),
    ("TextEncoder", without("TextEncoder"), "names"),
    ("URLSearchParams", without("URLSearchParams"), "address"),
    ("dialog.showModal", without("HTMLDialogElement.prototype.showModal"), "dialogs"),
    ("replaceChildren", without("Element.prototype.replaceChildren"), "lines"),
    ("getAnimations", without("Element.prototype.getAnimations"), "pile"),
    ("WebAssembly", without("WebAssembly"), "password"),
    # as a browser that ignores 'wasm-unsafe-eval' in the page's policy does
    ("wasm-unsafe-eval", "WebAssembly.Module = function () { throw new Error('refused'); };", "password"),
    (":has()", unsupported("selector(:has(*))"), "layout"),
    ("dialog:modal", NO_MODAL, "pages"),
    ("inset", unsupported("inset"), "place"),
]


def open_checked(new_context, guard, watch, where, init=None, routes=(), ready=True):
    """The page of where, in a context of its own: the page at / signed in,
    or the connect page with the fake bridge and no server. init runs
    before the page's scripts; routes, as (pattern, handler), are on the
    page before it loads; with ready, the page's usual state is waited
    for, the room tiles or the list of servers."""
    if where == "web":
        page = own_page(new_context, guard, watch, token=True, init=init, fresh_preferences=True)
    else:
        page = own_page(new_context, guard, watch, bridge={"servers": []}, init=init)
    for pattern, handler in routes:
        safe_route(page, pattern, handler)
    page.goto(URL if where == "web" else URL + "ui/connect.html")
    if ready:
        if where == "web":
            wait_rooms(page)
        else:
            page.locator("#servers").wait_for(state="visible")
    return page


def empty_script(route):
    """A script answered empty, as one the browser could not parse leaves it: nothing of it runs."""
    route.fulfill(status=200, content_type="text/javascript", body="")


def only_scripts(*names):
    """A route handler: every script of the page but those of names answered empty."""
    kept = tuple("/ui/" + name for name in names)

    def handler(route):
        if route.request.url.split("?")[0].endswith(kept):
            route.fallback()
        else:
            empty_script(route)

    return handler


@PAGES
def test_nothing_missing_shows_no_warning(new_context, case, watch, guard, where):
    page = open_checked(new_context, guard, watch, where)
    assert page.evaluate(MISSING) == []
    assert page.locator(WARNING).is_hidden()


@PAGES
def test_a_missing_feature_is_named_and_the_warning_closes(new_context, case, watch, guard, where):
    """EventSource taken away: the warning names it, in the case's language,
    the page reaches its usual state, and Close hides the warning. The page at / then fails to
    open its event stream, which is the lack the warning names."""
    page = open_checked(new_context, guard, watch, where, init="delete window.EventSource;")
    page.locator(WARNING).wait_for(state="visible")
    assert page.evaluate(MISSING) == ["EventSource"]
    assert page.locator("#browser-missing").inner_text() == "EventSource"
    assert page.locator(TITLE).inner_text() == TITLES[case.lang]
    page.locator("#browser-close").click()
    assert page.locator(WARNING).is_hidden()
    if where == "web":  # the connect page opens no stream
        # The page asks for the stream's ticket first, so its error may come late.
        came, _ = settled(page, lambda: any("EventSource" in p for p in watch.problems), bool, 10)
        assert came, "the page at / fails to open its event stream"
    watch.problems[:] = [p for p in watch.problems if "EventSource" not in p]


@PAGES
def test_a_syntax_the_browser_cannot_parse_is_named(new_context, case, watch, guard, where):
    """The probe answered empty, as a browser that cannot parse it leaves
    it: the warning names the syntax."""
    page = open_checked(new_context, guard, watch, where, routes=[("**/ui/browser-probe.js", empty_script)])
    page.locator(WARNING).wait_for(state="visible")
    assert page.locator("#browser-missing").inner_text() == "syntax"


# The page cannot translate, as in a browser too old: the probe and the check alone run.
CANNOT_TRANSLATE = [("**/ui/*.js", only_scripts("browser-probe.js", "browser-check.js"))]


@PAGES
def test_the_check_translates_where_the_page_cannot(new_context, case, watch, guard, where):
    """fetch taken away, and none of the page's scripts run: the warning is
    in the case's language all the same, the German read by the check
    itself. The page at / stays loading, as a browser too old leaves it,
    and the warning shows over the loading state."""
    page = open_checked(new_context, guard, watch, where, init="delete window.fetch;", routes=CANNOT_TRANSLATE, ready=False)
    page.locator(WARNING).wait_for(state="visible")
    assert wait_until(page, f"document.querySelector('{TITLE}').textContent === '{TITLES[case.lang]}'", 5)
    assert page.locator("#browser-missing").inner_text() == "fetch"
    if where == "web":
        assert page.evaluate("document.body.classList.contains('loading')"), "still loading"
        assert page.locator("#boot").is_visible()


@pytest.mark.cases("1100-de", "390-de")
@PAGES
def test_the_check_translates_where_the_syntax_cannot_be_parsed(new_context, case, watch, guard, where):
    """The probe and every other script of the page but the check answered
    empty, fetch left in place: the warning names the syntax, and its German
    is read by the check itself."""
    page = open_checked(new_context, guard, watch, where, routes=[("**/ui/*.js", only_scripts("browser-check.js"))], ready=False)
    page.locator(WARNING).wait_for(state="visible")
    assert wait_until(page, f"document.querySelector('{TITLE}').textContent === '{TITLES['de']}'", 5)
    assert page.locator("#browser-missing").inner_text() == "syntax"


@pytest.mark.cases("1100-en", "390-en")  # a German browser would get German anyway
def test_the_check_reads_the_stored_language(new_context, case, watch, guard):
    """German stored on this device, whatever the browser's language: the
    check, translating itself, writes the German."""
    page = open_checked(new_context, guard, watch, "web", init="delete window.fetch; localStorage.setItem('massimo.lang', 'de');",
                        routes=CANNOT_TRANSLATE, ready=False)
    page.locator(WARNING).wait_for(state="visible")
    assert wait_until(page, f"document.querySelector('{TITLE}').textContent === '{TITLES['de']}'", 5)


@pytest.mark.parametrize("need,init,key", NEEDS, ids=[need for need, _, _ in NEEDS])
def test_each_missing_need_says_what_will_not_work(new_context, case, watch, guard, need, init, key):
    """A need taken away: the warning names it and shows the text of what
    will not work without it, and no other, in the case's language."""
    routes = [] if init else [("**/ui/browser-probe.js", empty_script)]
    page = open_checked(new_context, guard, watch, "web", init=init, routes=routes, ready=False)
    came, shown = said(page, [effect(case.lang, key)])
    assert came, f"the text of what will not work, got {shown}"
    assert page.evaluate(MISSING) == [need]
    watch.problems.clear()  # the page lacks what was taken away


# What the connect page says otherwise than the page at /: it draws nothing
# without these, and nothing of it is seen to fail without Object.fromEntries.
CONNECT_NEEDS = [("Array.at", "load"), ("dialog:modal", "load"), ("replaceChildren", "load"), ("Object.fromEntries", None)]


@pytest.mark.parametrize("need,key", CONNECT_NEEDS, ids=[need for need, _ in CONNECT_NEEDS])
def test_the_connect_page_says_what_fails_there(new_context, case, watch, guard, need, key):
    """A need whose lack does to the connect page something else than to the
    page at /: the text is that of the connect page, or none."""
    init = next(init for name, init, _ in NEEDS if name == need)
    page = open_checked(new_context, guard, watch, "connect", init=init, ready=False)
    page.locator(WARNING).wait_for(state="visible")
    assert page.evaluate(MISSING) == [need]
    came, shown = said(page, [effect(case.lang, key)] if key else [])
    assert came, f"the text of what will not work, got {shown}"
    watch.problems.clear()


@PAGES
def test_both_pages_say_what_will_not_work(new_context, case, watch, guard, where):
    """Two needs of one text taken away from each page: the text is shown
    once, in the case's language; on the connect page it is that the page
    does not load, and it does not: its list of servers never shows."""
    page = open_checked(new_context, guard, watch, where, init=without("Array.prototype.at") + NO_MODAL, ready=False)
    came, shown = said(page, [effect(case.lang, "pages" if where == "web" else "load")])
    assert came, f"one text for both, got {shown}"
    if where == "connect":
        assert page.locator("#servers").is_hidden()
    watch.problems.clear()


@pytest.mark.cases("390-en", "390-de")  # the narrow width is where the texts push Close down
@PAGES
def test_a_page_that_does_not_load_says_that_alone(new_context, case, watch, guard, where):
    """Many needs missing, one of them of the page's loading: the warning
    says that the page does not load and nothing further, and Close is
    inside the window."""
    taken = ["MutationObserver", "fetch", "EventSource", "URLSearchParams", "TextEncoder", "WebAssembly",
             "Element.prototype.getAnimations", "HTMLDialogElement.prototype.showModal", "Promise.allSettled"]
    page = open_checked(new_context, guard, watch, where, init="".join(without(n) for n in taken) + unsupported("inset"), ready=False)
    came, shown = said(page, [effect(case.lang, "load")])
    assert came, f"that text alone, got {shown}"
    box = page.locator("#browser-close").bounding_box()
    size = page.viewport_size
    assert box["y"] >= 0 and box["y"] + box["height"] <= size["height"] and box["x"] + box["width"] <= size["width"], (box, size)
    watch.problems.clear()


@pytest.mark.cases("1100-en", "390-en")  # the stored language is what differs
def test_the_check_says_what_will_not_work_in_the_stored_language(new_context, case, watch, guard):
    """French stored on this device and none of the page's scripts but the
    probe and the check running: the check writes the French itself."""
    page = open_checked(new_context, guard, watch, "web", init=without("fetch") + "localStorage.setItem('massimo.lang', 'fr');",
                        routes=CANNOT_TRANSLATE, ready=False)
    came, shown = said(page, [effect("fr", "server")])
    assert came, f"the French text, got {shown}"
    watch.problems.clear()
