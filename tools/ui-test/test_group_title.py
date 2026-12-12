# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Section titles and one fold (ui/src/shared/grouptitle.tsx and fold.tsx;
AP Dropdowns v1.3, Block 8). The title of a section inside a card is one
heading, an h3 of the class group-title, muted, of one size and weight
wherever it is: My profile's Sessions and keys and Linked accounts (and
those of a user's panel and of an integration's user), Notifications'
three groups, My settings' Appearance and Maintenance's Server backups.
Its ⓘ is at the right end of its row, its text under the title, and it
takes the focus by script without being a stop of the Tab key. Change
password and Second factor (2FA) are one foldable: a plain fold with the
chevron and a muted summary, opened by a click or by the address, its
state kept when the page reads again, their ids as they were."""
import json

from conftest import URL, api_call
from helpers import (INTEGRATION_USERS, INTEGRATION_UUID, OPERATOR_PASSWORD, PHONE_USER, animations_done, ax_name, boxes, named_buttons, own_page,
                     safe_route, scroll_settled, scroll_width, settled, show_view, sign_in, toggle_fold, wait_until)

OPERATOR = ".user-panel[data-name='operator']"
TITLE = "h3.group-title"

# What a title looks like, and what it holds; named is, for a title with an end, how many elements of the page have the id its name is
# read from and whether the title holds it: one, and its own.
LOOK = """(h) => {
  const s = getComputedStyle(h), by = h.getAttribute('aria-labelledby');
  return { tag: h.tagName, size: s.fontSize, weight: s.fontWeight, color: s.color, line: s.borderTopWidth, tabindex: h.getAttribute('tabindex'),
           text: h.querySelector('.group-title-text').textContent,
           named: by ? [document.querySelectorAll('[id="' + by + '"]').length, h.contains(document.getElementById(by))] : null };
}"""


def titles(page, locator, want):
    """Each h3.group-title the locator finds, with the texts want (page
    keys), in order: its look, one per title."""
    texts = page.evaluate("(keys) => keys.map((k) => t(k))", want)
    locator.first.wait_for(state="visible")
    got = [locator.nth(i).evaluate(LOOK) for i in range(locator.count())]
    assert [g["text"] for g in got] == texts, f"the titles are {texts}, not {[g['text'] for g in got]}"
    assert all(g["tag"] == "H3" and g["tabindex"] == "-1" for g in got), f"each an h3 that takes the focus by script alone: {got}"
    assert all(g["named"] in (None, [1, True]) for g in got), f"a title's name is read from an id that is its own, in the whole page: {got}"
    return got


def test_every_section_title_is_one_heading(page, case, reads):
    """My profile (Sessions and keys, Linked accounts), a user's panel and an
    integration's user, Notifications, My settings' Appearance and Server
    backups: each title an h3 of the class and of one size, weight and
    colour; the line above it, none above Notifications' first; the old
    classes gone; Appearance's title leaves the column's cell empty."""
    reads.change("**/api/v1/users", lambda body: body + INTEGRATION_USERS)
    reads.change("**/api/v1/login/providers", lambda body: [{"key": "cloud", "name": "Cloud"}])
    # the stubbed integration's users have no keys and no identities to read
    stubbed = f"**/api/v1/users/{INTEGRATION_UUID}*/**"
    routed = safe_route(page, stubbed, lambda route: route.fulfill(status=200, content_type="application/json", body="[]"))
    found = {}
    try:
        show_view(page, "profile")
        found["My profile, Sessions and keys"] = titles(page, page.locator(f"#profile-tokens .user-tokens-box > {TITLE}"), ["users.tokens"])
        found["My profile, Linked accounts"] = titles(page, page.locator(f"#profile-identities .user-identities-box > {TITLE}"), ["profile.linked"])

        show_view(page, "system")
        for name in ("operator", PHONE_USER):
            panel = page.locator(f".user-panel[data-name='{name}']")
            panel.wait_for()
            if not panel.evaluate("(d) => d.open"):
                panel.locator(":scope > summary").click()
            found[f"a user's panel, {name}, Sessions and keys"] = titles(page, panel.locator(f".user-tokens-box > {TITLE}"), ["users.tokens"])
        found["a user's panel, Sign-in through providers"] = titles(page, page.locator(f"{OPERATOR} .user-identities-box > {TITLE}"), ["users.identities"])

        show_view(page, "notify")
        notify = titles(page, page.locator(f"#notify-body > {TITLE}"), ["notify.thisDevice", "notify.events", "notify.devices"])
        found["Notifications"] = notify
        assert notify[0]["line"] == "0px" and all(n["line"] == "1px" for n in notify[1:]), f"a line above each group but the first: {notify}"

        show_view(page, "prefs")
        row = page.locator("#prefs .col-group")
        found["Appearance"] = titles(page, row.locator(f":scope > {TITLE}"), ["appearance.title"])
        cell = row.locator(":scope > .col-cell")
        assert cell.count() == 1 and cell.evaluate("(c) => c.children.length === 0 && c.textContent.trim() === ''"), "the column's cell stays empty"
        assert row.evaluate("(r) => getComputedStyle(r).borderTopWidth") == "1px", "the row draws the line above Appearance"

        show_view(page, "maint")
        backups = page.locator("#sys-server-backups")
        backups.scroll_into_view_if_needed()
        found["Server backups"] = titles(page, backups.locator(TITLE), ["serverbackup.backups", "serverbackup.targets", "serverbackup.keys"])
        assert backups.locator(TITLE).evaluate_all("(hs) => hs.map((h) => h.id)") == ["sb-backups-h", "sb-targets-h", "sb-keys-h"], "the ids their sections are named by"
        for h in ("sb-backups-h", "sb-targets-h", "sb-keys-h"):
            assert backups.locator(f"section[aria-labelledby='{h}']").count() == 1, f"{h} names its section"

        looks = {(g["size"], g["weight"], g["color"]) for places in found.values() for g in places}
        assert len(looks) == 1, f"one size, weight and colour: {found}"
        size, weight, _ = looks.pop()
        assert size == page.evaluate("getComputedStyle(document.documentElement).fontSize") and weight == "600", f"1 rem, weight 600: {size}, {weight}"
        assert page.evaluate("document.querySelectorAll('.notify-group, .sb-group-title').length") == 0, "the old classes are gone"
        assert page.evaluate("document.querySelectorAll('.group-title .section-title, .group-title.section-title').length") == 0, "not the cards' own title"
        named_buttons(page, "the section titles")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        page.unroute(stubbed, routed)
        reads.clear("**/api/v1/users")
        reads.clear("**/api/v1/login/providers")
    show_view(page, "tiles")


def test_sessions_and_keys_has_its_help_at_its_title(new_context, case, watch, guard):
    """My profile's ⓘ of Sessions and keys is at the right end of the
    title's row, its text under the title, and Create key's row has none;
    the heading is named by its text alone. The title takes the focus by
    script and is no stop of the Tab key. The tag "this device" is on the
    session's row and not only in its ⋯; a key named by the address is
    marked and in view, below the title."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    made = api_call("POST", "api/v1/users/operator/tokens", {"label": f"ui-test-title-{case.width}-{case.lang}"})
    try:
        show_view(page, "profile")
        title = page.locator(f"#profile-tokens {TITLE}")
        title.wait_for(state="visible")
        text = page.evaluate("t('users.tokens')")
        assert ax_name(page, f"#profile-tokens {TITLE}") == text, "the heading is named by its text, not by the button in it"
        button = title.locator(".help-btn")
        assert button.count() == 1 and page.locator("#profile-tokens .actions .help-btn").count() == 0, "the ⓘ is in the title, not behind Create key"
        box, label, row = boxes(page, button, title.locator(".group-title-text"), title)  # one moment: the page may draw between three calls
        assert abs(box["x"] + box["width"] - (row["x"] + row["width"])) <= 1.5 and box["x"] >= label["x"] + label["width"] - 1, \
            f"at the right end of the row: {box}, {label}, {row}"
        explanation = page.locator("#" + button.get_attribute("aria-controls"))
        assert title.evaluate("(h, id) => h.nextElementSibling.id === id", explanation.get_attribute("id")), "its text right under the title"
        assert explanation.is_hidden(), "hidden until asked for"
        button.click()
        assert explanation.is_visible() and explanation.inner_text() == page.evaluate("t('help.profileTokens')"), "its explanation"
        button.click()
        assert explanation.is_hidden(), "closed again"
        assert scroll_width(page) <= case.width, "no horizontal scroll"

        # the focus by script, and no stop of the Tab key
        page.evaluate("(sel) => document.querySelector(sel).focus()", f"#profile-tokens {TITLE}")
        assert title.evaluate("(h) => h === document.activeElement"), "the title takes the focus by script"
        page.keyboard.press("Tab")
        assert button.evaluate("(b) => b === document.activeElement"), "Tab goes on to the ⓘ"
        page.keyboard.press("Shift+Tab")
        assert title.evaluate("(h) => h !== document.activeElement"), "Shift+Tab does not stop at the title"

        # the session in use: its tag on the row itself
        current = page.locator("#profile-tokens .user-tokens li.token-current")
        current.wait_for()
        assert page.evaluate("t('users.thisDevice')") in current.locator(".token-what").inner_text(), "this device, on the row"
        assert page.evaluate("t('users.thisDevice')") not in "".join(current.locator("details.dots .menu-items button").all_inner_texts()), "not only in ⋯"

        # a key of the address, marked and in view under the title
        page.evaluate("(id) => { location.hash = '#profile?key=' + id; }", made["id"])
        marked = page.locator(f"#profile-tokens li.token-marked[data-id='{made['id']}']")
        marked.wait_for()
        assert scroll_settled(page), "the scroll comes to rest"
        ok, seen = settled(page, lambda: (marked.bounding_box(), page.viewport_size["height"], title.bounding_box()),
                           lambda got: got[0]["y"] >= 0 and got[0]["y"] + got[0]["height"] <= got[1] and got[0]["y"] >= got[2]["y"] + got[2]["height"] - 1)
        assert ok, f"the marked row in view, below the title: {seen}"
    finally:
        api_call("DELETE", "api/v1/users/operator/tokens/%d" % made["id"])


def test_change_password_and_second_factor_share_one_fold(new_context, case, watch, guard):
    """Both are the foldable: its class, a muted summary of 0.9 rem and the
    chevron, which turns as it opens, the ids they had; a click opens and
    closes each, the addresses #profile?password and #profile?factor open
    them, the state is kept as the page reads again, there are 6 px between
    Change password's summary and its form, and the second factor's title
    says (2FA) in every language."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    show_view(page, "profile")
    chevron = """(d) => {
      const s = getComputedStyle(d.querySelector(':scope > summary'), '::before'), sum = getComputedStyle(d.querySelector(':scope > summary'));
      return { content: s.content, border: s.borderRightWidth + ' ' + s.borderRightStyle, turn: s.transform, size: sum.fontSize, cursor: sum.cursor,
               marker: sum.listStyleType, color: sum.color };
    }"""
    muted = page.evaluate("(() => { const p = document.createElement('p'); p.className = 'muted'; document.body.append(p); const c = getComputedStyle(p).color; p.remove(); return c; })()")
    for fold, title, key in (("#me-password", "#me-password-title", "me.changePassword"), ("#me-factor", "#me-factor-title", "factor.title")):
        page.locator(title).wait_for(state="visible")
        assert page.locator(f"details{fold}.foldable").count() == 1 and page.locator(f"{fold} > summary{title}").count() == 1, f"{fold}: the foldable, its ids as they were"
        assert page.evaluate("(k) => t(k)", key) in page.locator(title).inner_text(), f"{fold}: its title"
        assert animations_done(page, fold), f"{fold}: nothing is moving"
        closed = page.locator(fold).evaluate(chevron)
        assert closed["content"] in ('""', "") and closed["border"] == "2px solid" and closed["marker"] == "none", f"{fold}: the chevron: {closed}"
        assert closed["size"] == "14.4px" and closed["cursor"] == "pointer" and closed["color"] == muted, f"{fold}: a muted summary of 0.9 rem: {closed}"
        assert page.locator(fold).evaluate("(d) => d.open") is False, f"{fold}: closed at first"
        assert toggle_fold(page, fold), f"{fold}: a click opens it"
        assert animations_done(page, fold), f"{fold}: the chevron's turn ends"  # read at once, it is the one it had closed
        opened = page.locator(fold).evaluate(chevron)
        assert opened["turn"] != closed["turn"], f"{fold}: the chevron turns as it opens"
        if fold == "#me-password":
            gap = page.evaluate("(() => { const s = document.querySelector('#me-password > summary'), f = document.querySelector('#me-password-form');"
                                " return f.getBoundingClientRect().top - s.getBoundingClientRect().bottom; })()")
            assert abs(gap - 6) <= 1, f"6 px between the summary and the form, as before the foldable: {gap}"
        # kept as the page reads again
        show_view(page, "tiles")
        show_view(page, "profile")
        assert page.locator(fold).evaluate("(d) => d.open"), f"{fold}: still open once the page read again"
        assert not toggle_fold(page, fold), f"{fold}: a click closes it"
    assert page.evaluate("t('factor.title')").endswith("(2FA)"), "the second factor's title"
    for lang in ("en", "de", "fr", "it", "nl", "pl"):
        page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", lang)
        assert page.evaluate("t('factor.title')").endswith("(2FA)"), f"{lang}: its title says (2FA)"
        assert wait_until(page, "document.getElementById('me-factor-title').textContent.includes(t('factor.title'))", 3), f"{lang}: its summary shows it"
    page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", case.lang)

    # the address opens a fold that is closed; #profile?factor starts the setup, whose request is answered here, so that nothing is begun in the store
    started = []

    def begin(route):
        if route.request.method != "POST":
            route.fallback()
            return
        started.append(route.request.url)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(
            {"secret": "ABCD EFGH IJKL MNOP", "uri": "otpauth://totp/Massimo:test?secret=ABCDEFGHIJKLMNOP", "qr": "data:image/svg+xml;base64,PHN2Zy8+",
             "expires_at": "2099-01-01T00:00:00Z"}))

    stubbed = "**/api/v1/users/operator/second-factor"
    routed = safe_route(page, stubbed, begin)
    for fold, address in (("#me-password", "#profile?password"), ("#me-factor", "#profile?factor")):
        assert not page.locator(fold).evaluate("(d) => d.open"), f"{fold}: closed before the address"
        page.evaluate("(a) => { location.hash = a; }", address)
        assert wait_until(page, f"document.querySelector('{fold}').open", 5), f"{address} opens {fold}"
    ok, _ = settled(page, lambda: list(started), lambda got: len(got) == 1)
    assert ok, f"#profile?factor starts the setup, once: {started}"
    page.unroute(stubbed, routed)
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    named_buttons(page, "My profile with its folds")
