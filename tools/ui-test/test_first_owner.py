# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The first owner in the sign-in card (AP FirstOwner, Block 2): a
server without users asks whoever opens its page from the local network
for its owner, in the sign-in card, at the page's start, where it is not
kept open and the load has not skipped it. GET /api/v1/me is stubbed to
say what such a server says (FirstOwner D16): the suite's server has
users, and its token, the owner's key, serves the page's other requests,
as on a server that is open. The owner's creation is stubbed where the
test server would keep a user it made."""
import json

import pytest

from conftest import TOKEN, URL, server_holds_settings
from helpers import (safe_route, NAME_BAD, OPERATOR_PASSWORD, ApiReads, assert_login_card_centred, assert_login_card_placed, frames, held_timers, pause_clock, scroll_width,
                     wait_bubble_at, wait_held, wait_rooms, wait_until)
from test_connect import FAKE_BRIDGE

OPEN = {"mode": "open", "user": None, "role": None, "capabilities": [], "setup": True}
DIALOG_OPEN = "document.getElementById('login-dialog').open"
OWNER_SHOWN = "!document.getElementById('setup').classList.contains('hidden')"
IN_FIELD = "!!document.activeElement && ['INPUT', 'SELECT', 'TEXTAREA'].includes(document.activeElement.tagName)"
APP = {"status": {"can": True, "user": "", "ask": "start", "plain": False}}


def me_route(page, answer):
    """GET /api/v1/me answered by answer(): a dict, or None for the server's own answer."""
    def handle(route):
        body = answer()
        if body is None:
            return route.continue_()
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
    safe_route(page, "**/api/v1/me", handle)


def start_page(new_context, guard, watch, me, app=None, init=None, clock=False, url=URL, **ctx_args):
    """A page loaded with GET /api/v1/me stubbed from its start (me, a
    dict, or a function as me_route takes it), with the owner's key: in
    a browser, or in the app (fake_bridge.js) with the login status app;
    init a script run before the page's own; with clock, under
    Playwright's clock, its time flowing until the test pauses it."""
    ctx = new_context(**ctx_args)
    if clock:
        ctx.clock.install()
    if app is None:
        ctx.add_init_script(f"localStorage.setItem('massimo.token', {TOKEN!r})")
    else:
        ctx.add_init_script(f"window.__fakeBridgeConfig = {json.dumps({'kind': 'server', 'token': TOKEN, 'login': app})};")
        ctx.add_init_script(path=FAKE_BRIDGE)
    if init:
        ctx.add_init_script(init)
    page = ctx.new_page()
    guard.page = page
    page.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
    page.requests = []
    page.on("request", lambda r: page.requests.append((r.method, r.url)))
    me_route(page, me if callable(me) else (lambda: me))
    page.goto(url)
    return page


def wrapped(page):
    """The first owner's buttons shown whose text takes more than one line,
    counted by a Range over the text, as assert_login_row counts them."""
    return page.evaluate("""() => [...document.querySelectorAll('#setup button')].filter((b) => b.offsetParent).filter((b) => {
      const tops = new Set();
      for (const n of b.childNodes) {
        if (n.nodeType !== Node.TEXT_NODE || !n.textContent.trim()) continue;
        const range = document.createRange();
        range.selectNodeContents(n);
        for (const r of range.getClientRects()) tops.add(Math.round(r.top));
      }
      return tops.size > 1;
    }).map((b) => b.textContent)""")


def sent(page, method, end):
    """The requests of method whose path ends with end, sent so far."""
    return [u for m, u in page.requests if m == method and u.split("?")[0].endswith(end)]


def owner_card(page):
    """The card open with the first owner's form."""
    assert wait_until(page, DIALOG_OPEN, 10), "the card opens"
    assert wait_until(page, OWNER_SHOWN, 5), "with the first owner's form"
    frames(page)


def turned(page):
    """The card turned to the sign-in: the password's way and its form,
    the reason said, the first owner's form gone, nothing carried over."""
    assert wait_until(page, "document.getElementById('setup').classList.contains('hidden')", 5), "the first owner's form gone"
    assert page.evaluate(DIALOG_OPEN), "the card stays open"
    assert page.locator("#login-form").is_visible() and page.locator("#login-ways").is_visible(), "the sign-in, its ways shown"
    assert page.locator("#login-ways .login-way[data-way='password']").get_attribute("aria-pressed") == "true", "the password's way"
    assert page.evaluate("document.getElementById('login-title').textContent === t('login.title')"), "the sign-in's title"
    assert page.evaluate("document.getElementById('login-error').textContent === t('setup.exists')"), "it says that the owner exists"
    assert page.locator("#login-user").input_value() == "", "no name carried into the sign-in"


def test_a_card_opened_again_at_once_stays(new_context, case, watch, guard):
    """The card skipped and opened again before the browser has told of the
    close, which it does a frame later: the second card stays open, and its
    Skip for now closes it. Fails on the page before: the first card's late
    close event dismissed the second."""
    page = start_page(new_context, guard, watch, OPEN)
    owner_card(page)
    page.evaluate("() => { document.getElementById('setup-skip').click(); askLogin('owner'); }")
    frames(page)
    assert page.evaluate(DIALOG_OPEN), "the second card stays open"
    page.locator("#setup-skip").click()
    assert wait_until(page, f"!({DIALOG_OPEN})", 5), "its Skip for now closes it"


def test_the_card_asks_at_the_start(new_context, case, watch, guard):
    """An open server that asks for its owner gets the sign-in card with
    the first owner's form at the page's start, the page behind it
    hidden and not read: no ways, no provider, ☰ there, the name in focus
    on a desktop. Skip for now shows the page as an open server's, its
    banner and its rooms, without putting the focus anywhere (FirstOwner
    D24); the next load asks again (D10). Fails on the page before: the
    form was a tile among the rooms, and no card opened."""
    page = start_page(new_context, guard, watch, OPEN)
    owner_card(page)
    assert page.locator("#setup-form").is_visible(), "the form in the card"
    assert page.evaluate("document.getElementById('login-title').textContent === t('setup.title')"), "titled that there are no users"
    assert page.locator("#login-ways").is_hidden() and page.locator("#login-form").is_hidden(), "no way to sign in"
    assert page.locator("#login-providers").is_hidden() and not sent(page, "GET", "/api/v1/login/providers"), "no provider read"
    assert page.locator("#login-menu").is_visible(), "the card's ☰"
    assert page.locator("main").is_hidden(), "the page hidden"
    assert wait_until(page, "document.activeElement && document.activeElement.id === 'setup-user'", 3), "the name in focus"
    assert_login_card_centred(page, "the first owner's card")
    api = sorted({u.split("?")[0].split("/api/v1/")[-1] for m, u in page.requests if "/api/v1/" in u or "/events" in u})
    assert set(api) <= {"me", "update"}, f"behind the card only who is in and the update's state, none of the page's data: {api}"
    page.locator("#setup-skip").click()
    assert wait_until(page, f"!({DIALOG_OPEN})", 5), "Skip for now closes the card"
    wait_rooms(page)
    assert wait_until(page, "state.eventsOpen", 10), "the page started"
    assert len(sent(page, "POST", "/events/ticket")) == 1, "started once"
    assert page.locator("#open-banner").is_visible(), "the open server's banner"
    assert not page.evaluate(IN_FIELD) and page.evaluate("document.activeElement === document.body"), "no focus placed"
    page.reload()
    owner_card(page)


def is_read(method, end):
    """A test of a request: of method, its path ending with end."""
    return lambda r: r.method == method and r.url.split("?")[0].endswith(end)


def test_no_poll_behind_the_owner_card(new_context, case, watch, guard):
    """The page's poll waits for the start's card: with the first owner's
    card open past two poll intervals, under the paused clock, the page
    reads neither the Cubes nor the log's alerts; once Skip for now has
    closed it, the page's start reads each once, and the poll reads the
    Cubes again at its interval (AP LooseEnds, Block 3). Fails on the page
    before: the start started the poll before the card, which read both at
    each interval behind it. The server holds the poll of 10 s, the
    browser's, that the test counts by (AP SteadyTests, Block 37): the
    start takes the server's, which an earlier test's page may have left
    at another, and no page fixture cleared it before this context."""
    server_holds_settings(True, poll=10)
    page = start_page(new_context, guard, watch, OPEN, clock=True)
    owner_card(page)
    pause_clock(page)
    try:
        every = page.evaluate("state.settings.poll") * 1000
        page.clock.run_for(2 * every + 1000)
        page.locator("#setup-skip").click()
        assert wait_until(page, f"!({DIALOG_OPEN})", 5), "Skip for now closes the card"
        wait_rooms(page)
        assert wait_until(page, "state.eventsOpen", 10), "the page started"
        counts = (len(sent(page, "GET", "/api/v1/cubes")), len(sent(page, "GET", "/api/v1/log/alerts")))
        assert counts == (1, 1), f"the Cubes and the alerts read once, by the start, none behind the card: {counts}"
        with page.expect_request(is_read("GET", "/api/v1/cubes")):
            page.clock.run_for(every)
        assert len(sent(page, "GET", "/api/v1/cubes")) == 2, "the poll reads the Cubes once the card has closed"
    finally:
        page.clock.resume()


def test_a_setting_applied_behind_the_card_starts_no_poll(new_context, case, watch, guard):
    """A running page that the first owner's card opened by the banner
    stands still behind it: a new poll interval applied meanwhile, under
    the paused clock, starts no poll, and past two intervals of it the
    page reads no Cube; Back to the page starts the poll at the new pace
    (AP LooseEnds, Block 3). Fails on the page before: applying the
    settings started the poll behind the card."""
    page = start_page(new_context, guard, watch, OPEN, clock=True)
    owner_card(page)
    page.locator("#setup-skip").click()
    wait_rooms(page)
    assert wait_until(page, "state.eventsOpen", 10), "the page started"
    page.locator("#open-banner-create").click()
    owner_card(page)
    pause_clock(page)
    try:
        before = len(sent(page, "GET", "/api/v1/cubes"))
        page.evaluate("() => { setSetting('poll', 5); applySettings(); }")
        page.clock.run_for(11000)
        page.locator("#setup-skip").click()
        assert wait_until(page, f"!({DIALOG_OPEN})", 5), "Back to the page closes the card"
        assert len(sent(page, "GET", "/api/v1/cubes")) == before, "no read of the Cubes behind the card"
        with page.expect_request(is_read("GET", "/api/v1/cubes")):
            page.clock.run_for(5100)
        assert len(sent(page, "GET", "/api/v1/cubes")) == before + 1, "the poll at the new pace once the card is left"
    finally:
        page.clock.resume()


@pytest.mark.parametrize("me", ["kept", "none", "users"])
def test_no_card_where_not_asked(new_context, case, watch, guard, me):
    """No card on a server kept open (auth.keep_open: kept_open), on a
    server without a store (mode none: no owner to create, FirstOwner
    D6), nor on one with users and the page's key: the page loads to its
    rooms, and the dialog is never shown. A forward guard: the page
    before showed no card on any server."""
    stub = {"kept": dict(OPEN, kept_open=True), "none": {"mode": "none", "user": None, "role": None, "capabilities": []}, "users": None}[me]
    shown = "HTMLDialogElement.prototype.show = ((show) => function () { window.__shown = (window.__shown || 0) + 1; return show.call(this); })(HTMLDialogElement.prototype.show);"
    page = start_page(new_context, guard, watch, stub, init=shown)
    wait_rooms(page)
    assert wait_until(page, "state.eventsOpen", 10), "the page started"
    assert page.evaluate("window.__shown || 0") == 0, "the card never shown"
    assert page.locator("#open-banner").is_visible() == (me != "users"), "the banner where the server is open"


def stub_creation(page, posts):
    """The owner's creation stubbed: the password's registration and the
    sign-in in the page (the sign-in's session is the owner's key), and
    POST /api/v1/users, noted in posts and answered 201."""
    def users(route):
        if route.request.method != "POST":
            return route.continue_()
        posts.append(route.request.url)
        route.fulfill(status=201, content_type="application/json", body="{}")
    safe_route(page, "**/api/v1/users", users)
    page.evaluate("""(token) => {
      registerPassword = async () => ({ record: "r", ksf: "m=19456,t=2,p=1" });
      signIn = async () => ({ token });
    }""", TOKEN)


def test_create_the_owner_from_the_card(new_context, case, watch, guard):
    """Create the owner creates it, signs in and shows the page as the
    owner, its rooms and Sign out in ☰, with a toast that says so
    (FirstOwner D22); it turns until the card has closed, which waits for
    the read of who is in that follows the creation: a second submit
    then creates nothing (where the page before ended its turn first and
    a second tap was told that the name is taken). One read of who is in
    from the click to the page, as a sign-in at the start has. Fails on
    the page before: no card."""
    made = []
    held = []
    stage = {"me": OPEN}

    def me_answer(route):
        if stage["me"] == "hold":
            held.append(route)
            return
        if stage["me"] is None:
            return route.continue_()
        route.fulfill(status=200, content_type="application/json", body=json.dumps(stage["me"]))

    ctx = new_context()
    ctx.add_init_script(f"localStorage.setItem('massimo.token', {TOKEN!r})")
    page = ctx.new_page()
    guard.page = page
    page.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
    mes = []
    page.on("request", lambda r: mes.append(r.url) if r.method == "GET" and r.url.endswith("/api/v1/me") else None)
    safe_route(page, "**/api/v1/me", me_answer)
    page.goto(URL)
    owner_card(page)
    stub_creation(page, made)
    page.locator("#setup-user").fill(f"owner-{case.width}-{case.lang}")
    page.locator("#setup-password").fill("own-secret-1")
    page.locator("#setup-again").fill("own-secret-1")
    before = len(mes)
    stage["me"] = "hold"
    submit = page.locator("#setup-form button[type=submit]")
    submit.click()
    assert wait_held(page, held), "the read of who is in after the creation"
    assert len(made) == 1, f"the owner created once: {made}"
    assert submit.evaluate("(b) => b.classList.contains('busy') && b.disabled"), "Create the owner turns while who is in is read"
    assert page.evaluate(DIALOG_OPEN), "the card still open"
    page.evaluate("() => { document.getElementById('setup-form').requestSubmit(); }")
    stage["me"] = None
    held.pop().continue_()
    assert wait_until(page, f"!({DIALOG_OPEN})", 5), "the card closes"
    wait_rooms(page)
    assert wait_until(page, "state.eventsOpen", 10), "the page started"
    assert len(made) == 1, f"a second submit while it turned created nothing: {made}"
    assert len(mes) - before == 1, f"one read of who is in from the click to the page: {mes[before:]}"
    assert page.locator("#toast").is_visible() and page.evaluate(
        "document.getElementById('toast-body').textContent.startsWith(t('setup.done', {name: %s}))" % json.dumps(f"owner-{case.width}-{case.lang}")), \
        "a toast says the owner was created"
    assert page.evaluate("!document.getElementById('menu-logout').classList.contains('hidden')"), "signed in: Sign out in ☰"
    assert page.locator("#open-banner").is_hidden(), "no banner"


@pytest.mark.parametrize("refusal", ["401", "409"])
def test_a_refusal_turns_the_card_to_the_sign_in(new_context, case, watch, guard, refusal):
    """Where the server has users after all (another device made the
    owner meanwhile), the card becomes the sign-in's for that server
    (FirstOwner D15): the registration refused for lack of a session
    (401), or the creation refused as the first owner exists already
    (409). The password's way chosen, the reason said, the providers read
    once, the name not carried over, the focus in the name on a desktop;
    signed in, the page says nothing of a write not sent, since the
    form's own request is moot now. Fails on the page before: no card."""
    page = start_page(new_context, guard, watch, OPEN)
    owner_card(page)
    if refusal == "401":
        safe_route(page, "**/api/v1/users/*/register", lambda route: route.fulfill(
            status=401, content_type="application/json", body='{"error":"authentication required"}'))
    else:
        page.evaluate("""() => { registerPassword = async () => ({ record: "r", ksf: "m=19456,t=2,p=1" }); }""")
        safe_route(page, "**/api/v1/users", lambda route: route.fulfill(
            status=409, content_type="application/json", body='{"error":"the first owner exists already: sign in"}'))
    page.locator("#setup-user").fill("owner")
    page.locator("#setup-password").fill("own-secret-1")
    page.locator("#setup-again").fill("own-secret-1")
    page.locator("#setup-form button[type=submit]").click()
    turned(page)
    assert wait_until(page, "document.activeElement && document.activeElement.id === 'login-user'", 3), "the name in focus"
    assert page.locator("#setup-msg").is_hidden(), "the first owner's form says nothing"
    page.unroute("**/api/v1/me")
    frames(page)
    assert len(sent(page, "GET", "/api/v1/login/providers")) == 1, "the providers read once"
    page.locator("#login-user").fill("operator")
    page.locator("#login-password").fill(OPERATOR_PASSWORD)
    page.locator("#login-form button[type=submit]").click()
    wait_rooms(page)
    assert wait_until(page, f"!({DIALOG_OPEN}) && state.eventsOpen", 10), "signed in, the page started"
    assert page.evaluate("state.me && state.me.user && state.me.user.name") == "operator", "as the one who signed in"
    assert not page.evaluate("!document.getElementById('message').classList.contains('hidden') && "
                             "document.getElementById('message').textContent.includes(t('api.notSent'))"), "no write said not sent"


@pytest.mark.parametrize("where", ["card", "skipped"])
def test_a_page_left_open_learns_of_the_owner(new_context, case, watch, guard, where):
    """A page of an open server that another device has given an owner
    learns it when the server next refuses it: nothing reads who is in at
    a resync, but the stream's next ticket is refused once the server
    has users, and the page asks for a sign-in. With the first owner's
    card shown on a running page the page stands still, no stream opened
    (AP FirstOwner, D35), and what still reads by itself (the log's own
    poll, a read here) is refused: the card turns to the sign-in; after
    Skip for now the sign-in's card opens. The ticket asked again stands
    in for the stream the server ends at its next keep-alive. Fails on
    the page before: no card, no Skip."""
    stage = {"me": None if where == "card" else OPEN}
    page = start_page(new_context, guard, watch, lambda: stage["me"])
    if where == "card":
        # the card opened on a running page, at a read of who is in that finds the server open
        wait_rooms(page)
        assert wait_until(page, "state.eventsOpen", 10), "the page started"
        stage["me"] = OPEN
        page.evaluate("() => { loadMe(); }")
        owner_card(page)
    else:
        owner_card(page)
        page.locator("#setup-skip").click()
        wait_rooms(page)
        assert wait_until(page, "state.eventsOpen", 10), "the page started"
    safe_route(page, "**/events/ticket", lambda route: route.fulfill(status=401, content_type="application/json", body='{"error":"authentication required"}'))
    if where == "card":
        safe_route(page, "**/api/v1/me?again=1", lambda route: route.fulfill(status=401, content_type="application/json",
                                                                     body='{"error":"authentication required"}'))
        page.evaluate("() => { api('GET', 'api/v1/me?again=1').catch(() => {}); }")
        turned(page)
        page.unroute("**/api/v1/me?again=1")
    else:
        page.evaluate("() => { connectEvents(); }")
    if where != "card":
        assert wait_until(page, DIALOG_OPEN, 5), "the sign-in opens"
        assert page.locator("#login-ways").is_visible() and page.locator("#setup").is_hidden(), "the sign-in's card"
        assert page.locator("#login-ways .login-way[data-way='password']").get_attribute("aria-pressed") == "true", \
            "the password's way: a server seen open with a store (FirstOwner D42)"
    page.unroute("**/events/ticket")
    page.unroute("**/api/v1/me")
    page.locator("#login-user").fill("operator")
    page.locator("#login-password").fill(OPERATOR_PASSWORD)
    page.locator("#login-form button[type=submit]").click()
    wait_rooms(page)
    assert wait_until(page, f"!({DIALOG_OPEN}) && state.eventsOpen", 10), "signed in, the stream open again"


def each_language(page, case, title, check):
    """check(lang) with each of French, Italian, Dutch and Polish chosen
    in the card's ☰, the card's title then the words of title in it; the
    browser's language, the case's, chosen again after, and ☰ closed."""
    page.locator("#login-menu summary").click()
    for lang in ("fr", "it", "nl", "pl"):
        page.locator("#login-lang").select_option(lang)
        assert wait_until(page, f"i18n.lang === {lang!r} && document.getElementById('login-title').textContent === t({title!r})", 5), \
            f"the card in {lang}"
        frames(page)
        check(lang)
    page.locator("#login-lang").select_option("auto")
    assert wait_until(page, f"i18n.lang === {case.lang!r} && document.getElementById('login-title').textContent === t({title!r})", 5), \
        f"the card in {case.lang} again"
    page.keyboard.press("Escape")
    frames(page)


def dice_pressed(page):
    """The dice beside the first owner's Password pressed: the field
    filled with a suggestion and the rule's line written anew, the part
    drawn (test_password_suggest.py's press, which imports this module)."""
    old = page.locator("#setup-password").input_value()
    page.locator(".pw-box:has(> #setup-password) > .pw-dice").click()
    assert wait_until(page, f"document.getElementById('setup-password').value !== {old!r} && document.getElementById('setup-password').value !== ''", 5), \
        "the dice fills Password"
    assert wait_until(page, "document.getElementById('setup-password-rule').textContent !== ''", 3), "the line written anew"
    frames(page)


@pytest.mark.parametrize("app", (False, True), ids=("browser", "app"))
def test_the_owner_card_measures(new_context, case, watch, guard, app):
    """The card with the first owner's form placed in the window, no
    wider than it, each button's text on one line, in a browser and in
    the app with its switch and Cancel: in the middle where it fits the
    room the window leaves it, at its top with the page scrolling to its
    end where it is taller (assert_login_card_placed; AP PasswordRules,
    D57-A); before a press of the dice and after one, whose shown line
    makes the card taller, in the app at 390 px taller than its room in
    German and French, and in Dutch with the test machine's fonts; at 390
    px in French, Italian, Dutch and Polish as well, chosen in the card's
    ☰ (FirstOwner D23: the owner's state at its own height). Fails on the
    page before: no card; with the sign-in card's measure
    (assert_login_card_centred), on the French card after a press in the
    app at 390 px."""
    page = start_page(new_context, guard, watch, OPEN, app=APP if app else None)
    owner_card(page)
    if app:
        page.locator("#setup-keep-row").wait_for(state="visible")
        assert page.locator("#setup-cancel").is_visible(), "Cancel in the app"

    def placed(what):
        assert_login_card_placed(page, what)
        assert scroll_width(page) <= case.width, f"no horizontal scroll on {what}"
        assert not wrapped(page), f"each button's text on one line on {what}: {wrapped(page)}"
    placed("the first owner's card")
    if case.width == 390:
        each_language(page, case, "setup.title", lambda lang: placed(f"the first owner's card in {lang}"))
    dice_pressed(page)
    placed("the first owner's card after a press of the dice")
    if case.width == 390:
        each_language(page, case, "setup.title", lambda lang: placed(f"the first owner's card after a press in {lang}"))


# The first owner's command as it stands: its text, its tops (one line or
# more), whether its box and its icon fit the card, and its font.
COMMAND = """() => {
  const c = document.querySelector('#setup-command .setup-command-text');
  const icon = document.querySelector('#setup-command .copy-icon');
  const card = document.getElementById('login-dialog').getBoundingClientRect();
  const r = document.createRange();
  r.selectNodeContents(c);
  const tops = new Set([...r.getClientRects()].map((x) => Math.round(x.top)));
  const text = document.querySelector('#setup-form > p.muted').getBoundingClientRect();
  const line = document.getElementById('setup-command').getBoundingClientRect();
  const ir = icon.getBoundingClientRect();
  return {text: c.textContent, lines: tops.size, inside: line.left >= card.left && ir.right <= card.right + 0.5,
          under: line.top >= text.bottom - 0.5, mono: getComputedStyle(c).fontFamily.includes('mono'),
          label: c.getAttribute('aria-label'), iconLabel: icon.getAttribute('aria-label'),
          inText: document.querySelector('#setup-form > p.muted').textContent.includes('massimo user add')};
}"""


def test_the_owner_command_on_a_line_of_its_own(new_context, case, watch, guard):
    """The first owner's text leaves the command out; `massimo user add`
    follows on a line of its own, under it, in monospace, never wrapped,
    inside the card at 390 px in the six languages, and copied by a tap
    and by its icon, each saying so in the bubble above it (AP MobileApp,
    Block 20)."""
    page = start_page(new_context, guard, watch, OPEN)
    owner_card(page)
    page.context.grant_permissions(["clipboard-read", "clipboard-write"], origin=page.evaluate("location.origin"))
    c = page.evaluate(COMMAND)
    assert c["text"] == "massimo user add" and not c["inText"], f"the command apart from the text: {c}"
    assert c["lines"] == 1 and c["inside"] and c["under"] and c["mono"], f"on a line of its own under the text, in monospace: {c}"
    assert c["label"] == c["iconLabel"] and "massimo user add" in c["label"], f"named by what it copies: {c}"
    if case.width == 390:
        def fits(lang):
            got = page.evaluate(COMMAND)
            assert got["lines"] == 1 and got["inside"], f"one line inside the card in {lang}: {got}"
        each_language(page, case, "setup.title", fits)
    with held_timers(page, "copied"):
        for sel in ("#setup-command .setup-command-text", "#setup-command .copy-icon"):
            page.evaluate("navigator.clipboard.writeText('')")
            page.locator(sel).click()
            assert wait_until(page, "navigator.clipboard.readText().then((t) => t === 'massimo user add')", 3), f"{sel} copies the command"
            where = wait_bubble_at(page, sel, page.evaluate("t('copy.done')"))
            assert where == "above", f"{sel}: Copied above it: {where}"


def test_a_touch_screen_gets_no_focus_in_the_owner_card(new_context, case, watch, guard):
    """On a touch screen the first owner's card puts no focus into a
    field when it opens, so that the soft keyboard comes when a field is
    tapped (UiParts D224). Fails on the page before: no card."""
    page = start_page(new_context, guard, watch, OPEN, has_touch=True, is_mobile=case.width == 390)
    owner_card(page)
    assert page.evaluate("matchMedia('(pointer: coarse)').matches"), "the context is a touch screen"
    assert not page.evaluate(IN_FIELD), "no focus in a field at the opening"


def held_creation(page, keep=None):
    """The owner's creation stubbed and its sign-in held until
    window.__letSignIn(): POST /api/v1/users answered 201, the
    password's registration in the page; keep, where given, what the
    app's login.keep() answers."""
    def users(route):
        if route.request.method != "POST":
            return route.continue_()
        route.fulfill(status=201, content_type="application/json", body="{}")
    safe_route(page, "**/api/v1/users", users)
    page.evaluate("""([token, keep]) => {
      registerPassword = async () => ({ record: "r", ksf: "m=19456,t=2,p=1" });
      window.__signIn = signIn;
      signIn = () => new Promise((res) => { window.__letSignIn = () => res({ token }); });
      if (keep !== null) window.massimo.login.keep = async () => keep;
    }""", [TOKEN, keep])


def fill_owner(page, name="owner", password="own-secret-1", again="own-secret-1"):
    page.locator("#setup-user").fill(name)
    page.locator("#setup-password").fill(password)
    page.locator("#setup-again").fill(again)


# What a submit of a new password typed twice left: the repetition's line,
# the form's own line (msg) and the field in focus.
SAID_ONCE = """([again, msg]) => {
  const line = document.getElementById(again + '-problem');
  return {line: line ? line.textContent : null, msg: document.querySelector(msg).textContent,
          focus: document.activeElement ? document.activeElement.id : null};
}"""


def mismatch_said_once(page, again, msg, what, focus=None):
    """A submit where the two new passwords differ, the repetition typed,
    has said it once: on the line under the repetition, again, the form's
    own line, msg, saying nothing, the focus in the repetition, or in
    focus where the browser refused a field first (AP MobileApp, D118-A).
    Fails on the page before: the form's line said it too, and My profile
    left the focus on Save."""
    frames(page)
    s = page.evaluate(SAID_ONCE, [again, msg])
    want = {"line": page.evaluate("t('setup.mismatch')"), "msg": "", "focus": focus or again}
    assert s == want, f"{what}: the mismatch said once, under the repetition: {s}"


def test_skip_and_cancel_are_off_while_create_turns(new_context, case, watch, guard):
    """While Create the owner turns, Skip for now and the app's Cancel are
    off; a card closed meanwhile all the same (the dialog's close stands
    in for any other way) lets the start go on once, and the creation's
    late end then closes and starts nothing: one stream ticket, no toast.
    Fails on the page before: Skip was live, and the late end started the
    page a second time."""
    page = start_page(new_context, guard, watch, OPEN, app=APP)
    owner_card(page)
    held_creation(page)
    fill_owner(page)
    submit = page.locator("#setup-form button[type=submit]")
    submit.click()
    assert wait_until(page, "typeof window.__letSignIn === 'function'", 5), "the sign-in reached"
    assert page.evaluate("document.getElementById('setup-skip').disabled && document.getElementById('setup-cancel').disabled"), \
        "Skip for now and Cancel off while Create the owner turns"
    assert page.evaluate("document.getElementById('login-menu-servers').disabled"), "and the card's Select server"
    page.evaluate("() => { document.getElementById('login-dialog').close(); }")
    wait_rooms(page)
    assert wait_until(page, "state.eventsOpen", 10), "the page started"
    reads = ApiReads(page)
    page.evaluate("() => { window.__letSignIn(); }")
    assert wait_until(page, "!document.querySelector('#setup-form button[type=submit]').classList.contains('busy')", 5), "the creation ended"
    # what a second start would send (the preferences, the Cubes and the rooms, then the ticket) answered before the count
    assert reads.answered(), f"the page's reads answered: {reads.open}"
    assert len(sent(page, "POST", "/events/ticket")) == 1, f"the page started once: {sent(page, 'POST', '/events/ticket')}"
    assert page.locator("#toast").is_hidden(), "no toast for a creation whose card had closed"


def test_a_late_creation_leaves_a_later_sign_in_open(new_context, case, watch, guard):
    """A card closed while Create the owner turns, then a 401 that opens
    the sign-in: the creation's late end leaves that sign-in open, and a
    sign-in there answers the reads that wait for it. Fails on the page
    before: the late end closed the new card, whose promise then never
    answered."""
    page = start_page(new_context, guard, watch, OPEN)
    owner_card(page)
    held_creation(page)
    fill_owner(page)
    page.locator("#setup-form button[type=submit]").click()
    assert wait_until(page, "typeof window.__letSignIn === 'function'", 5), "the sign-in reached"
    page.evaluate("() => { document.getElementById('login-dialog').close(); }")
    wait_rooms(page)
    assert wait_until(page, "state.eventsOpen", 10), "the page started"
    safe_route(page, "**/events/ticket", lambda route: route.fulfill(status=401, content_type="application/json", body='{"error":"authentication required"}'))
    page.evaluate("() => { connectEvents(); }")
    assert wait_until(page, DIALOG_OPEN, 5), "a sign-in opens for the 401"
    page.evaluate("() => { window.__p = loginPromise; window.__p.then((ok) => { window.__answered = ok; }); }")
    page.evaluate("() => { window.__letSignIn(); }")
    assert wait_until(page, "!document.querySelector('#setup-form button[type=submit]').classList.contains('busy')", 5), "the creation ended"
    frames(page)
    assert page.evaluate(DIALOG_OPEN) and page.evaluate("loginPromise === window.__p"), "the sign-in stays open, its promise the same"
    page.unroute("**/events/ticket")
    page.unroute("**/api/v1/me")
    page.evaluate("() => { signIn = window.__signIn; }")  # the sign-in by OPAQUE again, for the operator
    page.locator("#login-user").fill("operator")
    page.locator("#login-password").fill(OPERATOR_PASSWORD)
    page.locator("#login-form button[type=submit]").click()
    assert wait_until(page, f"!({DIALOG_OPEN}) && window.__answered === true && state.eventsOpen", 10), \
        page.evaluate("({open: document.getElementById('login-dialog').open, answered: window.__answered, events: state.eventsOpen, "
                      "said: document.getElementById('login-error').textContent, lp: loginPromise === null})")


def test_the_passwords_are_checked_before_anything_is_sent(new_context, case, watch, guard):
    """The two passwords read at the submit: where they differ, the line
    under Again says so, the form's own line nothing (AP MobileApp,
    D118-A), also with the first one empty, which the browser refuses
    first, the fields being required; nothing is sent. A forward guard:
    the page before checked them so in its tile."""
    page = start_page(new_context, guard, watch, OPEN)
    owner_card(page)
    for password, again, focus in (("own-secret-1", "other", None), ("", "own-secret-1", "setup-password")):
        fill_owner(page, password=password, again=again)
        page.locator("#setup-form button[type=submit]").click()
        mismatch_said_once(page, "setup-again", "#setup-msg", f"the passwords differ: {password!r}, {again!r}", focus)
    assert not sent(page, "POST", "/register") and not sent(page, "POST", "/api/v1/users"), "nothing sent"


def test_the_form_says_only_what_is_wrong_now(new_context, case, watch, guard):
    """Each Create the owner says what is wrong at that submit alone and
    puts the focus on the field to change, in its handler: a mismatch says
    so once, under Again, with the focus on Again (AP MobileApp, D118-A);
    Again fixed and a bad name, the name's rule alone, the mismatch's line
    gone, the focus on the name. No password at all the browser refuses
    itself (the fields are required), Password invalid and in focus.
    Nothing is sent. Fails on the page before: the mismatch's line stayed
    beside the name's rule, and the focus stayed on Create the owner (the
    walk-through of AP LooseEnds, finding 3); and the form's line said the
    mismatch beside Again's (D118-A)."""
    page = start_page(new_context, guard, watch, OPEN)
    owner_card(page)
    submit = page.locator("#setup-form button[type=submit]")
    fill_owner(page, password="own-secret-1", again="other")
    submit.click()
    mismatch_said_once(page, "setup-again", "#setup-msg", "the passwords differ")
    fill_owner(page, name="bad name", password="own-secret-1", again="own-secret-1")
    submit.click()
    assert wait_until(page, "!document.getElementById('setup-name-msg').classList.contains('hidden')", 3), "the name's rule"
    assert page.locator("#setup-name-msg").inner_text() == NAME_BAD[case.lang], "the store's rule"
    assert page.locator("#setup-msg").is_hidden(), "and no line of the earlier attempt"
    assert page.evaluate("document.activeElement.id") == "setup-user", "the focus on the name"
    fill_owner(page, password="", again="")
    submit.click()
    assert wait_until(page, "document.activeElement && document.activeElement.id === 'setup-password'", 3), "the browser's focus on Password"
    assert page.evaluate("document.getElementById('setup-password').matches(':invalid')"), "Password refused by the browser"
    assert not sent(page, "POST", "/register") and not sent(page, "POST", "/api/v1/users"), "nothing sent"


def test_the_owner_card_empties_its_passwords_after_the_owner(new_context, case, watch, guard):
    """A mismatch and Keep it open… and Back keep both passwords. Once the
    owner is made and the card has closed, the two stay while the page's
    read of the owner's settings, its first after the close, is held, and
    go once it has settled: both empty and hidden, the name kept (AP
    LooseEnds, D13, D41-A). Fails on the page before: they kept the
    passwords until the next opening (FirstOwner D43)."""
    stage = {"me": OPEN}
    page = start_page(new_context, guard, watch, lambda: stage["me"])
    owner_card(page)
    stub_creation(page, [])
    held, once = [], {"held": False}

    def prefs(route):
        if route.request.method == "GET" and not once["held"]:
            once["held"] = True
            held.append(route)
            return
        route.continue_()

    safe_route(page, "**/api/v1/me/preferences", prefs)
    fill_owner(page, password="own-secret-1", again="other")
    page.locator("#setup-form button[type=submit]").click()
    mismatch_said_once(page, "setup-again", "#setup-msg", "the passwords differ")
    page.locator("#setup-keep-open").click()
    page.locator("#keep-open-back").click()
    frames(page)
    assert [page.locator(f).input_value() for f in ("#setup-password", "#setup-again")] == ["own-secret-1", "other"], \
        "a refusal and Back keep both"
    page.locator("#setup-again").fill("own-secret-1")
    eye = page.locator("#setup-step .pw-eye").last
    eye.wait_for(state="visible")
    eye.click()
    assert page.locator("#setup-again").get_attribute("type") == "text", "Again shown"
    stage["me"] = None
    page.locator("#setup-form button[type=submit]").click()
    assert wait_until(page, f"!({DIALOG_OPEN})", 10), "the owner made, the card closed"
    assert wait_held(page, held), "the owner's settings read, held"
    frames(page)
    assert [page.locator(f).input_value() for f in ("#setup-password", "#setup-again")] == ["own-secret-1", "own-secret-1"], \
        "kept while the read after the close has not settled"
    held.pop().continue_()
    assert wait_until(page, "document.getElementById('setup-password').value === '' && document.getElementById('setup-again').value === ''", 10), \
        "both emptied once it has"
    for f in ("#setup-password", "#setup-again"):
        assert page.locator(f).get_attribute("type") == "password", f"{f} hidden"
    assert page.locator("#setup-user").input_value() == "owner", "the name kept"


def test_the_name_is_checked_as_it_is_typed(new_context, case, watch, guard):
    """The owner's name, read through the field alone, is checked 2 s
    after the last keystroke, under the paused clock: nothing said before,
    the store's rule after; a fixed name clears the line at once. A
    forward guard: the tile checked it so."""
    page = start_page(new_context, guard, watch, OPEN, clock=True)
    owner_card(page)
    pause_clock(page)
    name = page.locator("#setup-user")
    name.fill("bad name")
    page.clock.run_for(1500)
    assert page.locator("#setup-name-msg").is_hidden(), "nothing said while it is typed"
    page.clock.run_for(600)
    assert wait_until(page, "!document.getElementById('setup-name-msg').classList.contains('hidden')", 3), "checked 2 s later"
    assert page.locator("#setup-name-msg").inner_text() == NAME_BAD[case.lang], "the store's rule"
    assert name.get_attribute("aria-invalid") == "true", "the field marked"
    name.fill("owner")
    assert wait_until(page, "document.getElementById('setup-name-msg').classList.contains('hidden')", 3), "a fixed name clears the line"
    page.clock.resume()


def test_the_toast_says_the_login_was_not_kept(new_context, case, watch, guard):
    """In the app, with the switch on and the login by fingerprint not
    kept, the owner is in all the same, and the toast says both
    (FirstOwner D22, D26). Fails on the page before: no card, no toast."""
    stage = {"me": OPEN}
    page = start_page(new_context, guard, watch, lambda: stage["me"], app=APP)
    owner_card(page)
    held_creation(page, keep=False)
    page.locator("#setup-keep-row").wait_for(state="visible")
    fill_owner(page, name=f"owner-{case.width}-{case.lang}")
    page.locator("#setup-keep-row .slider").click()
    page.locator("#setup-form button[type=submit]").click()
    assert wait_until(page, "typeof window.__letSignIn === 'function'", 5), "the sign-in reached"
    stage["me"] = None
    page.evaluate("() => { window.__letSignIn(); }")
    assert wait_until(page, f"!({DIALOG_OPEN})", 10), "the card closes"
    want = "t('setup.done', {name: %s}) + ' ' + t('setup.notKept')" % json.dumps(f"owner-{case.width}-{case.lang}")
    assert wait_until(page, f"document.getElementById('toast-body').textContent === {want}", 5), \
        page.evaluate("document.getElementById('toast-body').textContent")


def test_the_owner_card_on_a_short_screen(new_context, case, watch, guard):
    """In the app on a phone of 390 by 640 px, the owner's card, taller
    than the window, starts at the window's top and the page scrolls to
    its end, the card showing all it holds and each of its controls inside
    it and in view at some scroll (AP MobileApp, F27;
    assert_login_card_placed). Fails on the page before: no card."""
    page = start_page(new_context, guard, watch, OPEN, app=APP)
    page.set_viewport_size({"width": 390, "height": 640})
    owner_card(page)
    page.locator("#setup-keep-row").wait_for(state="visible")
    box = page.evaluate("(() => { const r = document.getElementById('login-dialog').getBoundingClientRect(); return [r.top, r.height, innerHeight]; })()")
    assert box[1] > box[2], f"the card is taller than the window: {box}"
    assert_login_card_placed(page, "a phone of 640 px")


def test_no_sign_in_notice_on_the_owner_card_over_plain_http(new_context, case, watch, guard):
    """In the app over plain HTTP outside the home network, the owner's
    card shows neither the switch nor the sign-in's notice, whose words
    are for a sign-in by password. Fails on the page before: no card."""
    page = start_page(new_context, guard, watch, OPEN, app={"status": {"can": True, "user": "", "ask": "start", "plain": True}})
    owner_card(page)
    assert wait_until(page, "window.__fakeBridge.calls.some((c) => c[0] === 'login.status')", 5), "the app's status read"
    frames(page)
    assert page.locator("#login-fp-plain").is_hidden(), "no sign-in's notice"
    assert page.locator("#setup-keep-row").is_hidden(), "no switch over plain HTTP"


# What was set up before the first owner, as the first owner's answer
# lists it (AP AccessEnds, Block 3), and what the toast says of it after
# setup.done.
OPEN_SETUP = {
    "integration": {"integrations": [{"uuid": "0a0b0c0d-0000-4000-8000-000000000001", "name": "Kitchen"}], "roles": [{"key": "viewer"}]},
    "roles": {"providers": [{"key": "cloud", "name": "Nextcloud", "auto_create": True}], "roles": [{"key": "viewer"}, {"key": "night", "name": "Night shift"}],
              "capabilities_off": ["update"]},
    # longer than the window at either width, where nothing caps the toast's height
    "long": {
        "integrations": [{"uuid": f"0a0b0c0d-0000-4000-8000-0000000000{i:02d}", "name": f"Home Assistant Ferienhaus Oberdorf {i}"} for i in range(1, 25)],
        "providers": [{"key": "cloud", "name": "Nextcloud", "auto_create": True}, {"key": "google", "name": "Google"}],
        "roles": [{"key": "viewer"}, {"key": "operator"}, {"key": "night", "name": "Night shift"}],
        "capabilities_off": ["update", "pair", "repair"],
    },
    "nothing": None,
}
TOLD = {
    "integration": {
        "en": "Still in effect from before you: 1 integration: Kitchen; roles added or changed: Viewer. Check it.",
        "de": "Noch wirksam aus der Zeit vor dir: 1 Integration: Kitchen; hinzugefügte oder geänderte Rollen: Betrachter. Prüfe es.",
    },
    "roles": {
        "en": "Still in effect from before you: sign-in providers: Nextcloud (creates users); "
              "roles added or changed: Viewer, Night shift; capabilities off: start a software update. Check it.",
        "de": "Noch wirksam aus der Zeit vor dir: Anmeldedienste: Nextcloud (legt Benutzer an); "
              "hinzugefügte oder geänderte Rollen: Betrachter, Night shift; abgeschaltete Fähigkeiten: ein Software-Update starten. Prüfe es.",
    },
}
SHOW = {"en": "Show", "de": "Anzeigen"}
# a rectangle of an element, the window's height beside it
RECT = "(s) => { const r = document.querySelector(s).getBoundingClientRect(); return {top: r.top, bottom: r.bottom, left: r.left, right: r.right, vh: innerHeight}; }"


def created_with(new_context, case, watch, guard, setup):
    """A page whose first owner was created by the card, the creation
    answered with setup as its open_setup (None for none), each toast
    asked for noted in window.__toasts beside what it shows; once the
    page has started and the toast is shown."""
    name = f"owner-{case.width}-{case.lang}"
    stage = {"me": OPEN}
    page = start_page(new_context, guard, watch, lambda: stage["me"])
    owner_card(page)
    made = []
    stub_creation(page, made)
    answer = {"name": name, "role": "owner"}
    if setup:
        answer["open_setup"] = setup

    def users(route):
        if route.request.method != "POST":
            return route.continue_()
        made.append(route.request.url)
        route.fulfill(status=201, content_type="application/json", body=json.dumps(answer))
    safe_route(page, "**/api/v1/users", users)
    page.evaluate("""() => {
      window.__toasts = [];
      const show = showToast;
      showToast = (text, opts) => { window.__toasts.push({ text, opts: opts || {} }); show(text, opts); };
    }""")
    fill_owner(page, name=name)
    stage["me"] = None
    page.locator("#setup-form button[type=submit]").click()
    assert wait_until(page, f"!({DIALOG_OPEN})", 10), "the card closes"
    wait_rooms(page)
    assert len(made) == 1, f"the owner created once: {made}"
    assert page.locator("#toast").is_visible(), "a toast"
    return page, name


@pytest.mark.parametrize("what", ["integration", "roles", "long", "nothing"])
def test_the_owner_is_told_what_was_set_up(new_context, case, watch, guard, what):
    """Where the creation's answer lists what was set up before the owner
    and still works (open_setup), the toast says it after the owner's
    creation, roles by their names, in the warn tone for 30 s, inside the
    window however long the list, its Show under the text at phone width;
    Show, by the keyboard, opens System settings → Integrations with the
    card in view and its heading in focus where an integration is listed,
    else the log with its title in focus (AP AccessEnds, D11, D13);
    without it the toast says the creation alone, as before, with nothing
    to show. Fails on the page before with what was set up: the page
    dropped the creation's answer, and its toast said the creation alone,
    as the case without it holds it."""
    page, name = created_with(new_context, case, watch, guard, OPEN_SETUP[what])
    done = page.evaluate("t('setup.done', {name: %s})" % json.dumps(name))
    body = page.locator("#toast-body").inner_text()
    asked = page.evaluate("window.__toasts")
    assert len(asked) == 1, f"one toast: {asked}"
    if what == "nothing":
        assert body == done, f"the creation alone: {body}"
        assert not page.evaluate("document.getElementById('toast').classList.contains('warn')"), "not in the warn tone"
        assert page.locator("#toast-action").count() == 0, "nothing to show"
        assert "ms" not in asked[0]["opts"], f"for the usual time: {asked}"
        return
    if what in TOLD:
        assert body == done + " " + TOLD[what][case.lang], f"what was set up before: {body}"
    assert page.evaluate("document.getElementById('toast').classList.contains('warn')"), "in the warn tone"
    assert asked[0]["opts"].get("ms") == 30000 and asked[0]["opts"].get("tone") == "warn", f"for 30 s: {asked}"
    action = page.locator("#toast-action")
    assert action.is_visible() and action.inner_text() == SHOW[case.lang], "with Show"
    assert page.locator("#toast-close").is_visible(), "and its close button"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    toast, close, show = page.evaluate(RECT, "#toast"), page.evaluate(RECT, "#toast-close"), page.evaluate(RECT, "#toast-action")
    assert toast["top"] >= 0 and toast["bottom"] <= toast["vh"], f"the toast inside the window: {toast}"
    assert close["top"] >= toast["top"] and close["bottom"] <= toast["bottom"], f"its × inside the toast's visible part: {close}, {toast}"
    assert show["top"] >= toast["top"] and show["bottom"] <= toast["bottom"], f"its Show inside the toast's visible part: {show}, {toast}"
    if case.width < 760:
        # in the text's column, not beside it; below its end where the text is not scrolled
        text = page.evaluate(RECT, "#toast .toast-text")
        assert show["left"] >= text["left"] - 1 and show["right"] <= text["right"] + 1, f"Show under the text at phone width: {show}, {text}"
        assert what == "long" or show["top"] >= text["bottom"] - 1, f"Show under the text at phone width: {show}, {text}"
    if what == "long":
        return
    action.focus()
    page.keyboard.press("Enter")
    assert toast_hidden(page), "Show closes the toast"
    if what == "integration":
        assert wait_until(page, "MassimoParts.pages.shown() === 'system'", 5), "System settings shown"
        assert wait_until(page, "!!document.activeElement && !!document.activeElement.closest('#sys-integrations')", 5), \
            "the Integrations card's heading in focus"
        # in view: its top in the window's upper third, or as high as the
        # page's end lets it (since AP ServerBackup's Block 3 no card
        # follows the flow's two columns), its heading inside the window,
        # once the scroll has settled
        assert wait_until(page, """(() => { const c = document.getElementById('sys-integrations').getBoundingClientRect();
          const h = document.activeElement.getBoundingClientRect();
          const end = Math.ceil(scrollY + innerHeight) >= document.documentElement.scrollHeight - 1;
          return c.top >= 0 && (c.top <= innerHeight / 3 || end) && h.top >= 0 && h.bottom <= innerHeight; })()""", 5), \
            f"the Integrations card in view: {page.evaluate(RECT, '#sys-integrations')}"
    else:
        assert wait_until(page, "MassimoParts.pages.shown() === 'log'", 5), "the log shown"
        assert wait_until(page, "!!document.activeElement && document.activeElement.tagName === 'H2' && !!document.activeElement.closest('#logview')", 5), \
            f"the log's title in focus: {page.evaluate('document.activeElement && document.activeElement.outerHTML.slice(0, 80)')}"


def toast_hidden(page):
    """Whether the page's toast is taken away within a few seconds."""
    return wait_until(page, "document.getElementById('toast').classList.contains('hidden')", 5)


def test_a_sign_out_takes_the_owners_toast_away(new_context, case, watch, guard):
    """A sign-out within the toast's 30 s takes away what it says was set
    up before the owner, so that the next user to sign in does not find
    it (AP AccessEnds, Block 3). Fails on the page before: the toast
    stayed, beside the sign-in card too."""
    from helpers import sign_out
    page, _ = created_with(new_context, case, watch, guard, OPEN_SETUP["integration"])
    sign_out(page)
    assert toast_hidden(page), "the toast taken away at the sign-out"
