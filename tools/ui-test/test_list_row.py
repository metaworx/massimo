# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A list row's head, the shared part of ui/src/shared/listrow.tsx (AP
Dropdowns v1.5, Block 19), drawn on the apps' connect page through its
handle, MassimoParts.rowHead(host, props), which the connect page's bundle
holds (docs/app.md): the plain head's icon, title, badges and ⋯ in one
line, with ⋯ the right-most item at the head's top right and the badges on
a line of their own where they do not fit; main "button", where the icon,
the title, the sub-line and the badges are ONE button and ⋯ is beside it,
never inside; a redraw with new props, which leaves the same nodes, the
focus on ⋯ and an open ⋯; no item, no ⋯; and the classes the caller gives.
The five rows that draw the part (a device's, Room settings' device head,
a server backup key's, a device of Your devices and a target's state) are
read by the tests of their own pages, which stand as they were.

Each test opens a page of its own with a fake bridge that lists no server,
the guard failing it on a page error, a console error and a horizontal
scroll."""
from conftest import URL
from helpers import dots_button, named_buttons, own_page, scroll_width, settled, wait_until

CONNECT = URL + "ui/connect.html"

# What a row of the page shows: a title too long for one line at 390 px, so that the badges do not fit beside it there.
TITLE = "A radiator thermostat with a rather long name in the guest room"
BADGES = [{"kind": "ok", "text": "Open"}, {"kind": "warn", "text": "Out of date"}, {"kind": "mode", "text": "Expert"}]
ITEMS = [{"cls": "row-first", "label": "First action"}, {"cls": "row-second", "label": "Second action"}]

# A row of its own in the page, mounted by the handle; the callbacks a plain script would give are made here: the
# button's open counts in window.__opened, an item's click names its class in window.__clicks. __attach makes the
# props of a mount or a redraw from data, and set draws a row again.
MOUNT = """([id, props]) => {
  window.__opened = window.__opened || 0;
  window.__clicks = window.__clicks || [];
  window.__rows = window.__rows || {};
  window.__attach = (p) => Object.assign({}, p, {
    onOpen: p.main === "button" ? () => { window.__opened++; } : undefined,
    items: Array.isArray(p.items) ? p.items.map((i) => Object.assign({}, i, { onClick: () => window.__clicks.push(i.cls) })) : p.items,
  });
  const box = document.createElement("div");
  box.id = id;
  document.querySelector(".connect-main").appendChild(box);
  window.__rows[id] = MassimoParts.rowHead(box, window.__attach(props));
}"""
SET = "([id, props]) => window.__rows[id].set(window.__attach(props))"

# The head's parts and where they lie: the order of its children, the boxes of the head, the who, ⋯ and the icon, and the
# title, a span, and the badges, against each other.
HEAD = """(sel) => {
  const host = document.querySelector(sel), head = host.querySelector(".list-row-head");
  const box = (e) => { const r = e.getBoundingClientRect(); return { left: r.left, right: r.right, top: r.top, bottom: r.bottom }; };
  const who = head.querySelector(".list-row-who"), dots = head.querySelector(":scope > details.dots"), icon = head.querySelector(".list-row-icon");
  const range = document.createRange();
  range.selectNodeContents(who.querySelector(".list-row-title"));
  const flags = [...who.querySelectorAll(".flag")].map(box);
  return {
    kids: [...head.children].map((c) => c.classList[0]),
    last: head.lastElementChild === dots,
    head: box(head), who: box(who), dots: box(dots), icon: icon && box(icon),
    titleBottom: Math.max(...[...range.getClientRects()].map((r) => r.bottom)),
    flagTop: flags.length ? Math.min(...flags.map((f) => f.top)) : null,
  };
}"""

# The button of main "button": what it holds and where ⋯ is, against it and the head.
BUTTON = """(sel) => {
  const host = document.querySelector(sel), head = host.querySelector(".list-row-head"), b = head.querySelector(".list-row-open");
  const box = (e) => { const r = e.getBoundingClientRect(); return { left: r.left, right: r.right, top: r.top, bottom: r.bottom }; };
  const dots = head.querySelector("details.dots");
  return {
    buttons: head.querySelectorAll("button.list-row-open").length,
    kids: [...head.children].map((c) => c.localName),
    next: b.nextElementSibling === dots, outside: !dots.closest("button"),
    nested: b.querySelectorAll("details, summary, button, a, input, select").length,
    inside: { icon: !!b.querySelector(".list-row-icon"), who: !!b.querySelector(".list-row-who"), flags: b.querySelectorAll(".flag").length,
      title: b.querySelector(".list-row-title")?.textContent, sub: b.querySelector(".list-row-sub")?.textContent },
    head: box(head), button: box(b), dots: box(dots),
  };
}"""

# The nodes a redraw has to leave, marked before it.
MARK = """(sel) => {
  const head = document.querySelector(sel + " .list-row-head");
  window.__marked = { head, icon: head.querySelector(".list-row-icon"), who: head.querySelector(".list-row-who"), menu: head.querySelector("details.dots"),
    summary: head.querySelector("details.dots > summary"), mode: [...head.querySelectorAll(".flag")].find((f) => f.textContent === "Expert"),
    title: head.querySelector(".list-row-title"), sub: head.nextElementSibling, item: null };
}"""
KEPT = """(sel) => {
  const head = document.querySelector(sel + " .list-row-head"), m = window.__marked, menu = head.querySelector("details.dots");
  return {
    head: head === m.head, icon: head.querySelector(".list-row-icon") === m.icon, who: head.querySelector(".list-row-who") === m.who,
    menu: menu === m.menu, summary: head.querySelector("details.dots > summary") === m.summary,
    mode: [...head.querySelectorAll(".flag")].find((f) => f.textContent === "Expert") === m.mode,
    title: head.querySelector(".list-row-title") === m.title, sub: head.nextElementSibling === m.sub,
    item: !m.item || document.querySelectorAll(sel + " .menu-items button")[1] === m.item,
    focus: document.activeElement === m.summary, open: menu.open,
    flags: [...head.querySelectorAll(".flag")].map((f) => f.textContent),
    text: head.querySelector(".list-row-title").textContent, subText: head.nextElementSibling.textContent,
    itemText: document.querySelectorAll(sel + " .menu-items button")[1]?.textContent,
  };
}"""


def open_page(new_context, guard, watch):
    """The connect page of a fake bridge that lists no server, with the handle of the row's head loaded."""
    page = own_page(new_context, guard, watch, bridge={"servers": []})
    page.on("console", lambda m: m.type == "error" and watch.problems.append(f"console: {m.text}"))
    page.goto(CONNECT)
    assert wait_until(page, "!!(window.MassimoParts && MassimoParts.rowHead)", 10), "the connect page's bundle holds MassimoParts.rowHead"
    return page


def mount(page, name, props):
    """A row's head drawn by the handle into a host of the page, #<name>, which is returned as a locator."""
    page.evaluate(MOUNT, [name, props])
    host = page.locator("#" + name)
    host.locator(".list-row-head").wait_for()
    return host


def test_the_plain_head_keeps_its_menu_right_most(new_context, case, watch, guard):
    """The plain head draws the icon, the title, the badges and ⋯ in one head,
    in that order: the icon named for a screen reader (role img, its label and
    tooltip), the title and then the badges in the who, and ⋯ the last item,
    at the head's top right, beside the who, whatever wraps. At 390 px the
    title takes the who's line and the badges come on a line of their own; at
    1100 px they are on the title's line. The sub-line is under the head, not
    in it. The page has no horizontal scroll."""
    page = open_page(new_context, guard, watch)
    host = mount(page, "plain", {"icon": "icon-servers", "iconLabel": "A kind of device", "title": TITLE, "badges": BADGES, "sub": "A sub-line under the head",
                                 "titleCls": "my-title", "subCls": "my-sub muted", "items": ITEMS, "label": "Actions of the row"})
    got = page.evaluate(HEAD, "#plain")
    assert got["kids"] == ["list-row-icon", "list-row-who", "menu"], f"the icon, the who and ⋯ in the head: {got['kids']}"
    assert got["last"], "⋯ is the head's last item"
    assert abs(got["dots"]["right"] - got["head"]["right"]) <= 1.5, f"⋯ at the head's right edge: {got}"
    assert got["dots"]["top"] - got["head"]["top"] <= 1.5, f"⋯ at the head's top: {got}"
    assert got["dots"]["left"] >= got["who"]["right"] - 1, f"⋯ beside the who, not over it: {got}"
    assert got["icon"]["right"] <= got["who"]["left"] + 1, f"the icon before the who: {got}"
    icon = host.locator(".list-row-icon")
    assert icon.get_attribute("role") == "img" and icon.get_attribute("aria-label") == "A kind of device" and icon.get_attribute("title") == "A kind of device"
    assert icon.locator("use").get_attribute("href") == "#icon-servers", "the icon's symbol"
    assert host.locator(".list-row-who").inner_text().startswith(TITLE), "the title first in the who, the badges after it"
    assert host.locator(".list-row-who .flag").all_inner_texts() == ["Open", "Out of date", "Expert"], "the badges"
    if case.width == 390:
        assert got["flagTop"] >= got["titleBottom"] - 1, f"the badges on a line of their own where they do not fit: {got}"
    else:
        assert got["flagTop"] < got["titleBottom"], f"the badges beside the title where they fit: {got}"
    title = host.locator(".list-row-who > .list-row-title")
    assert title.get_attribute("class").split() == ["my-title", "list-row-title"] and title.inner_text() == TITLE, "the title in a span of the caller's class"
    assert page.evaluate("(sel) => document.querySelector(sel + ' .list-row-who').firstElementChild.classList.contains('list-row-title')", "#plain"), \
        "the title's span is the who's first item"
    sub = host.locator(".list-row-head + .list-row-sub")
    assert sub.get_attribute("class").split() == ["my-sub", "muted", "list-row-sub"], "the sub-line in a span of the caller's classes, after the head"
    assert sub.inner_text() == "A sub-line under the head" and host.locator(".list-row-head .list-row-sub").count() == 0, \
        "the sub-line follows the head, outside it"
    assert scroll_width(page) <= case.width, f"no horizontal scroll: {scroll_width(page)} px"
    dots_button(host).click()
    host.locator(".menu-items button").first.wait_for(state="visible")
    assert host.locator(".menu-items button").all_inner_texts() == ["First action", "Second action"], "the items of the menu"
    named_buttons(page, "a list row's head")


def test_a_button_head_holds_one_button_with_its_menu_beside_it(new_context, case, watch, guard):
    """With main "button" the icon, the title, the sub-line and the badges are
    the content of ONE button, its class the caller's, and ⋯ is the button's
    next sibling, outside it, the right-most item of the head with its right
    edge the head's and its top the head's. A tap on the button calls the
    caller's onOpen once; a tap on ⋯ opens the menu and does not call it, and
    an item's click calls the item's action alone."""
    page = open_page(new_context, guard, watch)
    host = mount(page, "open", {"main": "button", "openCls": "row-open-btn", "icon": "icon-servers", "iconLabel": "A server", "title": "A server",
                                "sub": "https://server.example.test:8099/", "titleCls": "my-title", "subCls": "my-sub mono", "badges": BADGES, "items": ITEMS,
                                "label": "Actions of the server"})
    got = page.evaluate(BUTTON, "#open")
    assert got["buttons"] == 1 and got["kids"] == ["button", "details"], f"one button and ⋯ in the head: {got['kids']}"
    assert got["next"] and got["outside"] and got["nested"] == 0, f"⋯ beside the button, not inside it, which holds no other control: {got}"
    assert got["inside"]["icon"] and got["inside"]["who"] and got["inside"]["flags"] == 3, f"the icon, the title and the badges inside it: {got}"
    assert [got["inside"]["title"], got["inside"]["sub"]] == ["A server", "https://server.example.test:8099/"], f"the title and the sub-line inside it: {got}"
    assert "row-open-btn" in host.locator("button.list-row-open").get_attribute("class").split(), "the caller's class on the button"
    title, sub = host.locator("button.list-row-open .list-row-who > .list-row-title"), host.locator("button.list-row-open .list-row-text > .list-row-sub")
    assert title.get_attribute("class").split() == ["my-title", "list-row-title"] and title.inner_text() == "A server", "the title's span, the caller's class on it"
    assert sub.get_attribute("class").split() == ["my-sub", "mono", "list-row-sub"] and sub.inner_text() == "https://server.example.test:8099/", \
        "the sub-line's span, in the button after the who, the caller's classes on it"
    assert abs(got["dots"]["right"] - got["head"]["right"]) <= 1.5, f"⋯ at the head's right edge: {got}"
    assert got["dots"]["top"] - got["head"]["top"] <= 1.5, f"⋯ at the head's top: {got}"
    assert got["button"]["right"] <= got["dots"]["left"] + 1, f"the button ends where ⋯ begins: {got}"
    assert scroll_width(page) <= case.width, f"no horizontal scroll: {scroll_width(page)} px"
    host.locator("button.list-row-open").click()
    assert page.evaluate("window.__opened") == 1, "a tap on the button opens once"
    dots_button(host).click()
    host.locator(".menu-items button").first.wait_for(state="visible")
    assert page.evaluate("window.__opened") == 1, "a tap on ⋯ opens nothing"
    host.locator(".row-second").click()
    assert wait_until(page, "window.__clicks.length === 1", 3), "the item's action runs"
    assert page.evaluate("window.__clicks") == ["row-second"] and page.evaluate("window.__opened") == 1, "that action alone"
    named_buttons(page, "a button head")


def test_a_redraw_keeps_the_nodes_the_focus_and_an_open_menu(new_context, case, watch, guard):
    """A redraw with new props (the handle's set: another title, a badge gone
    and another come, another sub-line, an item off, an item without a class
    renamed) is an update in place: the head, the icon, the who, the title's
    span and the sub-line's, the badge that stays, the renamed item and ⋯ with
    its button are the same nodes, the focus stays on ⋯'s button and an open ⋯
    stays open with its items."""
    page = open_page(new_context, guard, watch)
    host = mount(page, "again", {"icon": "icon-servers", "iconLabel": "A kind", "title": "First title", "badges": BADGES, "sub": "First sub-line",
                                 "items": [ITEMS[0], {"label": "A plain item"}], "label": "Actions of the row"})
    page.evaluate(MARK, "#again")
    dots_button(host).click()
    host.locator(".menu-items button").first.wait_for(state="visible")
    page.evaluate("(sel) => { window.__marked.item = document.querySelectorAll(sel + ' .menu-items button')[1]; }", "#again")
    assert page.evaluate("document.activeElement === window.__marked.summary"), "the focus on ⋯ after its tap"
    page.evaluate(SET, ["again", {"icon": "icon-servers", "iconLabel": "A kind", "title": "Second title",
                                  "badges": [{"kind": "mode", "text": "Expert"}, {"kind": "bad", "text": "Gone"}], "sub": "Second sub-line",
                                  "items": [{"cls": "row-first", "label": "First action", "disabled": True}, {"label": "A renamed plain item"}],
                                  "label": "Actions of the row"}])
    ok, got = settled(page, lambda: page.evaluate(KEPT, "#again"), lambda k: k["text"] == "Second title")
    assert ok, f"the title changed: {got}"
    assert all(got[n] for n in ("head", "icon", "who", "menu", "summary", "mode", "title", "sub", "item")), f"the same nodes after a redraw: {got}"
    assert got["flags"] == ["Expert", "Gone"], f"a badge gone, another come, the one that stays: {got}"
    assert got["focus"] and got["open"], f"the focus on ⋯ and ⋯ open: {got}"
    assert got["subText"] == "Second sub-line", "the sub-line follows"
    assert got["itemText"] == "A renamed plain item", "an item without a class is the same node under another label"
    assert host.locator(".menu-items .row-first").is_disabled(), "an item's state follows"
    assert host.locator(".menu-items button").first.is_visible(), "the open menu's items are drawn"
    # with ⋯ closed and the focus on it, a redraw leaves both as well
    page.keyboard.press("Escape")
    assert wait_until(page, "!window.__marked.menu.open", 3), "Escape closes ⋯"
    page.evaluate("window.__marked.summary.focus()")
    page.evaluate(SET, ["again", {"icon": "icon-servers", "iconLabel": "A kind", "title": "Third title", "badges": BADGES, "sub": "Third sub-line",
                                  "items": ITEMS, "label": "Actions of the row"}])
    ok, got = settled(page, lambda: page.evaluate(KEPT, "#again"), lambda k: k["text"] == "Third title")
    assert ok and got["focus"] and not got["open"] and got["summary"] and got["menu"], f"the focus stays on a closed ⋯: {got}"


def test_the_menu_passes_the_callers_classes_and_goes_with_its_items(new_context, case, watch, guard):
    """The head carries the classes the caller gives beside the part's own
    (the head's, the who's, the icon's, the menu's and the menu button's); a
    head without an item has no ⋯, one that gains an item has it, and one
    that loses its items has none again, its other parts staying."""
    page = open_page(new_context, guard, watch)
    host = mount(page, "classes", {"icon": "icon-servers", "iconLabel": "A kind", "title": "A title", "sub": "A sub-line", "badges": BADGES,
                                   "headCls": "my-head", "whoCls": "my-who",
                                   "iconCls": "my-icon", "menuCls": "my-menu", "menuSummaryCls": "my-menu-sum", "items": ITEMS, "label": "Actions of the row"})
    classes = lambda sel: host.locator(sel).get_attribute("class").split()
    assert classes(".list-row-head") == ["my-head", "list-row-head"], "the head's class beside the part's"
    assert classes(".list-row-who") == ["my-who", "list-row-who"], "the who's"
    assert classes(".list-row-icon") == ["my-icon", "list-row-icon"], "the icon's"
    assert classes(".list-row-title") == ["list-row-title"] and classes(".list-row-sub") == ["list-row-sub"], "a text's span with no class of the caller's: the part's alone"
    assert classes(".list-row-head > details") == ["menu", "dots", "my-menu"], "the menu's: Dots' own, then the caller's"
    assert classes(".list-row-head > details > summary") == ["my-menu-sum"], "the menu button's"
    assert host.locator(".list-row-head > details > summary").get_attribute("aria-label") == "Actions of the row", "named after what it acts on"
    # no item, no ⋯
    page.evaluate(SET, ["classes", {"icon": "icon-servers", "iconLabel": "A kind", "title": "A title", "badges": BADGES, "headCls": "my-head", "whoCls": "my-who",
                                    "iconCls": "my-icon", "items": [], "label": "Actions of the row"}])
    assert wait_until(page, "!document.querySelector('#classes details.dots')", 3), "no item, no ⋯"
    assert host.locator(".list-row-icon").count() == 1 and host.locator(".list-row-who .flag").count() == 3, "the icon, the title and the badges stay"
    page.evaluate(SET, ["classes", {"title": "A title without an icon", "badges": [], "items": ITEMS, "label": "Actions of the row"}])
    assert wait_until(page, "!!document.querySelector('#classes details.dots')", 3), "an item brings ⋯ in"
    assert host.locator(".list-row-icon").count() == 0, "no icon given, none drawn"
    assert host.locator(".list-row-head").count() == 1 and scroll_width(page) <= case.width, "one head, no horizontal scroll"
