# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The password asked again (AP KeyLife v1.3, Block 9; docs/api-v1.md,
"The password asked again"; docs/ui.md): a change that gives access, made
on a page signed in by a key, is refused 403 password_needed, and the
page asks for the user's password in its dialog, a wrong one said there,
the right one sending the change once more with its proof; the next
change asks again. A page whose session had its password just entered
(fresh_session) is not asked; in the app, a page leaving the screen
makes the server forget that; a user with keys alone is told who can
give it a password. The box's bodies of the password, the provider and
none lead with one line of their own, "This change requires your
authorization." (AP Dropdowns v1.4, Block 16, D50-A), above the text
that says the one thing each asks; the first password's, the code's and
the second step's have none. The dialog is modal without the browser's
top layer (AP Dropdowns, Block 20): the page's content behind it is
inert, and what a password manager's extension adds to the body is not,
nor hidden behind the dialog; the browser's own close request, the Back
of a phone's browser, closes it, a held one staying, an Escape from an
extension's node does not, and a click on its backdrop closes no box
that floats under it."""
import json
import urllib.error

import pytest

from conftest import URL, address_failures, api_call, fresh_session, password_proof, keys_only_page
from helpers import (ASK_OPEN, assert_error_x, assert_password_kept, eye_of, OPEN_SERVER, OWNER_PASSWORD, answer_ask, choose_dots, frames, hold, named_buttons, open_main_menu, owner_card, page_text, proofs_of,
                     safe_route, scroll_width, show_view, unhold, wait_held, wait_rooms, wait_until, remove_user, revoke_keys, own_page)

KEY_TOKENS = "/users/operator/tokens/"


def operator_panel(page):
    """System settings → Users, the operator's panel open; the panel."""
    show_view(page, "system")
    panel = page.locator(".user-panel[data-name='operator']")
    panel.wait_for()
    panel.locator("> summary").click()
    return panel


def key_form(panel, key):
    """In the panel, key's Change… form opened; the form."""
    row = panel.locator(f".user-tokens li[data-id='{key['id']}']")
    row.wait_for()
    choose_dots(row, ".change-key")
    form = row.locator("form.token-change")
    form.wait_for()
    return form


def kept(key):
    """Whether the operator's key is kept while unused, as the server
    stores it."""
    stored = [tk for tk in api_call("GET", "api/v1/users/operator/tokens") or [] if tk["id"] == key["id"]]
    return bool(stored and stored[0].get("idle_exempt"))


def test_a_pasted_key_is_asked_at_every_change(page, case, watch):
    """With the suite's key, a key's Keep while unused saved is asked for
    the owner's password in the dialog, which has the focus in its field
    and names the user; a wrong password is said in the dialog, the
    sign-in's own words, the password staying in the field, masked and
    selected, though the eye showed it as it was sent, the eye offering to
    show it again (AP AppPages v1.4, Block 16); the right one sends the PUT
    once more, the one PUT that carries the proof, and the key is kept,
    the address's failed checks forgotten. The next change asks again:
    Cancel closes the dialog, the users' line says why the change was
    not made, and the key stays as it was."""
    prefix = f"ui-test-ask-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "plain"})
    watch.expected += [(f"{KEY_TOKENS}{key['id']}", 403), ("/api/v1/login", 401)]  # the asks and the wrong password are the test's
    puts = proofs_of(page, KEY_TOKENS)
    try:
        panel = operator_panel(page)
        form = key_form(panel, key)
        form.locator("label.switch .slider").click()
        form.locator("button[type=submit]").click()
        assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
        ask = page.locator("dialog.password-ask")
        assert ask.locator("h3").inner_text() == page.evaluate("t('passwordAsk.title')"), "its title"
        named_buttons(page, "the password asked")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the dialog"
        page.locator("#password-ask-input").fill("not-the-password")
        eye_of(page, "password-ask-input").click()
        assert page.locator("#password-ask-input").get_attribute("type") == "text", "the eye shows the password as it is sent"
        with page.expect_response(lambda r: r.url.endswith("/api/v1/login") and r.status == 401):
            ask.locator("button[type=submit]").click()
        wrong = page.evaluate("t('login.wrong')")
        assert wait_until(page, "document.querySelector('dialog.password-ask .password-ask-error').textContent === %r" % wrong, 5), \
            f"the wrong password said in the dialog: {ask.locator('.password-ask-error').text_content()!r}"
        assert page.evaluate(ASK_OPEN), "the dialog stays"
        assert_password_kept(page, "not-the-password", "a wrong password")
        assert_error_x(page, "dialog.password-ask .password-ask-error", ["dialog.password-ask .form-cancel", "dialog.password-ask button[type=submit]"],
                       field="#password-ask-input")
        assert puts == [({"idle_exempt": True}, False)], f"nothing sent again for a wrong password: {puts}"
        with page.expect_response(lambda r: r.request.method == "PUT" and KEY_TOKENS in r.url and r.status == 200):
            answer_ask(page, "owner", OWNER_PASSWORD)
        assert puts == [({"idle_exempt": True}, False), ({"idle_exempt": True}, True)], f"the one PUT with the proof: {puts}"
        assert kept(key), "the key kept while unused"
        assert not address_failures(), "the right password forgets the wrong one's failed check"

        # the next change asks again; Cancel makes none
        form.wait_for(state="hidden")  # closed once saved
        form = key_form(panel, key)
        form.locator("label.switch .slider").click()
        form.locator("button[type=submit]").click()
        assert wait_until(page, ASK_OPEN, 5), "asked again"
        page.locator("dialog.password-ask .form-cancel").click()
        assert wait_until(page, "!" + ASK_OPEN, 5), "Cancel closes the dialog"
        said = page.evaluate("t('err.password_needed', { user: 'owner', way: 'password' })")
        assert wait_until(page, "document.getElementById('users-msg').textContent.includes(%r)" % said, 5), \
            f"the users' line says why: {page.locator('#users-msg').text_content()!r}"
        assert len(puts) == 3 and not puts[2][1], f"no proof sent: {puts}"
        assert kept(key), "the key as it was"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


ASKED_AT_ONCE = """async (way) => {
  const ask = MassimoParts.askPassword({ user: 'owner', way });
  for (let i = 0; i < 500 && !document.querySelector('dialog.password-ask[open]'); i++) await new Promise((r) => setTimeout(r, 1));
  const at = document.activeElement && document.activeElement.id;
  document.querySelector('dialog.password-ask .form-cancel').focus();
  return at;
}"""


@pytest.mark.parametrize("way,field", [("password", "password-ask-input"), ("first", "password-ask-new"), ("code", "password-ask-one-time")])
def test_the_field_has_the_focus_as_the_box_is_drawn_not_a_frame_later(page, way, field):
    """The box gives its field the focus in the drawing that opens it (a
    layout effect), not a frame later: at the open the field has it, and
    the focus put at once on another node of the box (a click there, as
    the modal dialog allows no node of the body to take it) stays through
    the frames that follow (GUIDELINES/project/_CONTRACT.md: a part gives
    the focus in the user's handler or in a layout effect)."""
    try:
        at = page.evaluate(ASKED_AT_ONCE, way)
        assert at == field, f"the field has the focus as the box opens: {at!r}"
        frames(page)
        assert page.evaluate("document.activeElement && document.activeElement.classList.contains('form-cancel')"), \
            "the focus stays on the node it was put on, no effect of the box takes it back"
    finally:
        page.locator("dialog.password-ask .form-cancel").click()
        wait_until(page, "!" + ASK_OPEN, 5)


def test_an_old_password_with_the_sign_in_off_is_said(page, case, watch):
    """With the password sign-in off, the owner's password, of version 1,
    is no longer checked: the dialog says that the password may be of the
    old kind and is to be changed in My profile first, rather than only
    that it is wrong (AP KeyLife v1.3, Block 9). The switch is turned on
    again with a session signed in before it went off."""
    prefix = f"ui-test-old-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "plain"})
    watch.expected += [(f"{KEY_TOKENS}{key['id']}", 403), ("/api/v1/login/finish", 401)]
    session = fresh_session()
    api_call("PUT", "api/v1/settings", {"auth.password_login": False})
    try:
        form = key_form(operator_panel(page), key)
        form.locator("label.switch .slider").click()
        form.locator("button[type=submit]").click()
        assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
        page.locator("#password-ask-input").fill(OWNER_PASSWORD)
        page.locator("dialog.password-ask button[type=submit]").click()
        said = page.evaluate("t('passwordAsk.wrongOrOld')")
        assert wait_until(page, "document.querySelector('dialog.password-ask .password-ask-error').textContent === %r" % said, 10), \
            f"the old kind said: {page.locator('dialog.password-ask .password-ask-error').text_content()!r}"
        page.locator("dialog.password-ask .form-cancel").click()
        assert wait_until(page, "!" + ASK_OPEN, 5), "Cancel closes the dialog"
        assert not kept(key), "the key as it was"
    finally:
        api_call("PUT", "api/v1/settings", {"auth.password_login": None}, token=session)
        password_proof("owner", OWNER_PASSWORD)  # the owner's failed sign-in forgotten
        revoke_keys(prefix)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_password_just_entered_is_not_asked(page, case):
    """A page whose session had its password entered in the last five
    minutes (fresh_session) saves Keep while unused at once: one PUT,
    without a proof, and no dialog."""
    prefix = f"ui-test-fresh-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "plain"})
    puts = proofs_of(page, KEY_TOKENS)
    try:
        assert page.evaluate("state.me.token.kind") == "session", "the page holds a session"
        form = key_form(operator_panel(page), key)
        form.locator("label.switch .slider").click()
        with page.expect_response(lambda r: r.request.method == "PUT" and KEY_TOKENS in r.url and r.status == 200):
            form.locator("button[type=submit]").click()
        assert puts == [({"idle_exempt": True}, False)], f"one PUT, no proof: {puts}"
        assert not page.evaluate(ASK_OPEN), "nothing asked"
        assert kept(key), "the key kept while unused"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


def test_the_app_forgets_the_password_as_it_leaves_the_screen(new_context, case, watch, guard):
    """In the app (fake_bridge.js), a page whose session had its password
    just entered sends DELETE api/v1/me/password-mark as it is hidden
    (D38-A), and the session's next change that gives access is asked
    for the password."""
    session = fresh_session()
    page = own_page(new_context, guard, watch, bridge={'kind': 'server', 'token': session})
    page.goto(URL)
    wait_rooms(page)
    assert page.evaluate("!!appBridge()") and page.evaluate("state.me.token.kind") == "session", "the app's page holds the session"
    with page.expect_response(lambda r: r.request.method == "DELETE" and r.url.endswith("/api/v1/me/password-mark")) as forgot:
        page.evaluate("""() => {
          Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true });
          document.dispatchEvent(new Event('visibilitychange'));
        }""")
    assert forgot.value.status == 204, f"forgotten: {forgot.value.status}"
    with pytest.raises(urllib.error.HTTPError) as refused:
        api_call("PUT", "api/v1/settings", {"auth.key_idle_days": 7}, token=session)
    answer = json.loads(refused.value.read() or b"{}")
    assert refused.value.code == 403 and answer.get("code") == "password_needed", f"the next change asked: {refused.value.code} {answer}"
    assert api_call("GET", "api/v1/settings")["auth.key_idle_days"]["value"] == "0", "and not made"


def test_a_user_with_keys_alone_is_told_who_can_help(new_context, case, watch, guard, after_pages):
    """A user with keys alone, the owner having a password (OWNER_PASSWORD),
    changing its own key's end date in My profile, is told in the dialog
    who can give it a password (way none), with Close alone, which makes
    no change."""
    name = f"askkeys-{case.width}-{case.lang}"
    try:
        page = keys_only_page(new_context, guard, watch, name)
        own = page.evaluate("state.me.token.id")
        puts = proofs_of(page, "/tokens/")
        show_view(page, "profile")
        row = page.locator(f"#profile-tokens li[data-id='{own}']")
        row.wait_for()
        choose_dots(row, ".change-key")
        form = row.locator("form.token-change")
        form.wait_for()
        form.locator(".token-end-input").fill("2031-02-03T12:30")
        form.locator("button[type=submit]").click()
        assert wait_until(page, ASK_OPEN, 5), "asked in the dialog"
        ask = page.locator("dialog.password-ask")
        assert ask.locator(".password-ask-text").inner_text() == page.evaluate("(user) => t('passwordAsk.noneText', { user })", name), \
            f"who can give it a password: {ask.locator('.password-ask-text').inner_text()!r}"
        assert ask.locator("input").count() == 0 and ask.locator("button[type=submit]").count() == 0, "nothing to enter"
        close = ask.locator(".form-cancel")
        assert close.inner_text().strip() == page.evaluate("t('action.close')"), "Close"
        close.click()
        assert wait_until(page, "!" + ASK_OPEN, 5), "Close closes the dialog"
        assert len(puts) == 1 and not puts[0][1], f"the one PUT, asked: {puts}"
        stored = [tk for tk in api_call("GET", f"api/v1/users/{name}/tokens") or [] if tk["id"] == own]
        assert stored and "expires_at" not in stored[0], f"no end date made: {stored}"
    finally:
        after_pages(lambda: remove_user(name))


# The dialog cancelled and asked for again before the browser has sent the
# first one's close event, which Chromium sends with the next frame: drawn
# closed, a task later, asked again. window.__second says whether the
# second ask still waits.
ASK_AGAIN_AT_ONCE = """async (user) => {
  document.querySelector('dialog.password-ask .actions .form-cancel').click();
  await new Promise((done) => setTimeout(done, 0));
  window.__second = 'waiting';
  MassimoParts.askPassword({ user, way: 'first' }).then(() => { window.__second = 'answered'; });
}"""


def test_an_ask_right_after_a_cancel_stays(page, case):
    """The dialog cancelled and another change asking before the browser has
    told of the close: the second dialog opens and stays, its Cancel
    answering it. Fails on the page before: the first dialog's late close
    event cancelled the second."""
    page.evaluate("() => { MassimoParts.askPassword({ user: 'ask-first', way: 'first' }); }")
    page.locator("#password-ask-new").wait_for(state="visible")
    page.evaluate(ASK_AGAIN_AT_ONCE, "ask-second")
    frames(page)
    assert page.evaluate("window.__second") == "waiting" and page.evaluate(ASK_OPEN), \
        f"the second ask stays open: {page.evaluate('window.__second')}"
    page.locator("dialog.password-ask .actions .form-cancel").click()
    assert wait_until(page, "window.__second === 'answered' && !" + ASK_OPEN, 5), "its Cancel answers it"


# The lead and the text of the body the box shows, read in the page: how
# many of each the dialog holds, their words, and the lead's element and
# its place against the text's.
LEAD_AND_TEXT = """() => {
  const ask = document.querySelector('dialog.password-ask');
  const leads = ask.querySelectorAll('.password-ask-lead'), texts = ask.querySelectorAll('.password-ask-text');
  const lead = leads[0], text = texts[0];
  return {leads: leads.length, texts: texts.length, lead: lead ? lead.textContent : null, text: text ? text.textContent : null,
          tag: lead ? lead.tagName : null, outside: lead && text ? !text.contains(lead) && !lead.contains(text) : null,
          above: lead && text ? lead.getBoundingClientRect().bottom <= text.getBoundingClientRect().top + 0.5 : null,
          same: lead && text ? lead.parentElement === text.parentElement : null};
}"""

# What each language's box says: the lead, then the texts that came with
# it, of the password's body, the provider's and the first password's.
BOX_TEXTS = {
    "en": ("This change requires your authorization.", "Enter the password of {user} to confirm.",
           "Sign in again as {user} through your provider; then make the change again.",
           "This server has no password yet. Set the password of {user}: from then on it confirms every change that needs authorization."),
    "de": ("Diese Änderung erfordert deine Autorisierung.", "Gib das Passwort von {user} ein, um zu bestätigen.",
           "Melde dich als {user} erneut über deinen Anmeldedienst an und nimm die Änderung dann noch einmal vor.",
           "Dieser Server hat noch kein Passwort. Setze das Passwort von {user}: von nun an bestätigt es jede Änderung, die eine Autorisierung erfordert."),
    "fr": ("Cette modification nécessite votre autorisation.", "Saisissez le mot de passe de {user} pour confirmer.",
           "Reconnectez-vous en tant que {user} via votre fournisseur, puis refaites la modification.",
           "Ce serveur n'a pas encore de mot de passe. Définissez celui de {user} : il confirmera désormais chaque modification qui nécessite une autorisation."),
    "it": ("Questa modifica richiede la tua autorizzazione.", "Inserisci la password di {user} per confermare.",
           "Accedi di nuovo come {user} tramite il tuo provider, poi rifai la modifica.",
           "Questo server non ha ancora una password. Imposta quella di {user}: da allora conferma ogni modifica che richiede un'autorizzazione."),
    "nl": ("Deze wijziging vereist je autorisatie.", "Voer het wachtwoord van {user} in om te bevestigen.",
           "Meld je opnieuw aan als {user} via je provider en maak de wijziging daarna opnieuw.",
           "Deze server heeft nog geen wachtwoord. Stel dat van {user} in: vanaf dan bevestigt het elke wijziging die autorisatie vereist."),
    "pl": ("Ta zmiana wymaga twojej autoryzacji.", "Wpisz hasło użytkownika {user}, aby potwierdzić.",
           "Zaloguj się ponownie jako {user} przez dostawcę, a potem wprowadź zmianę jeszcze raz.",
           "Ten serwer nie ma jeszcze hasła. Ustaw hasło użytkownika {user}: odtąd potwierdza ono każdą zmianę, która wymaga autoryzacji."),
}


def box_open(page, params, waits_for):
    """The password box asked for params (askPassword's, not awaited) and
    open on its body, which has waits_for, a selector, in it; the lead and
    the text as LEAD_AND_TEXT reads them."""
    page.evaluate("(params) => { MassimoParts.askPassword(params); }", params)
    assert wait_until(page, ASK_OPEN, 5), f"{params}: the box open"
    page.locator("dialog.password-ask " + waits_for).first.wait_for()
    return page.evaluate(LEAD_AND_TEXT)


def box_closed(page, cancel, what):
    """The box closed by its Cancel, the selector cancel."""
    page.locator("dialog.password-ask " + cancel).click()
    assert wait_until(page, "!" + ASK_OPEN, 5), f"{what}: Cancel closes the box"


def led(got, lead, what):
    """One lead line, a p of its own above the text and beside it, outside
    it, the one text keeping its own words alone."""
    assert got["leads"] == 1 and got["lead"] == lead and got["tag"] == "P", f"{what}: one lead line, a p: {got}"
    assert got["outside"] and got["above"] and got["same"], f"{what}: its own p, above the text and beside it, outside it: {got}"
    assert got["texts"] == 1 and lead not in got["text"], f"{what}: the one text holds no lead: {got}"


def test_the_box_leads_with_one_line(page, case):
    """The password box's bodies of the password, the provider (with an
    account and without one, the app's text) and none lead with one line,
    "This change requires your authorization.", a p of its own above the p
    that holds the one text and outside it; the first password's body, the
    code's and the second step's draw none and keep their own text (AP
    Dropdowns v1.4, Block 16, D50-A). At 390 px in each of the six
    languages, the texts that came with the lead as they read."""
    user = "ask-lead-user"
    lead = page_text(page, "passwordAsk.lead")
    stub = lambda body: lambda route: route.fulfill(status=200, content_type="application/json", body=body)  # noqa: E731
    safe_route(page, f"**/api/v1/users/{user}/identities",
               stub('[{"id": 1, "provider": "example", "subject": "ui-test", "created_at": "2026-12-01T10:00:00Z"}]'))
    safe_route(page, f"**/api/v1/users/{user}-bare/identities", stub("[]"))
    safe_route(page, "**/api/v1/login/providers", stub('[{"key": "example", "name": "Example"}]'))
    got = box_open(page, {"user": user, "way": "password"}, "#password-ask-input")
    led(got, lead, "the password's body")
    assert got["text"] == page_text(page, "passwordAsk.text", user=user), f"its one text, naming the user: {got}"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the box"
    box_closed(page, ".form-cancel", "the password's body")

    got = box_open(page, {"user": user, "way": "provider"}, ".password-ask-provider")
    led(got, lead, "the provider's body")
    assert got["text"] == page_text(page, "passwordAsk.providerText", user=user), f"sign in again through the provider: {got}"
    box_closed(page, ".form-cancel", "the provider's body")

    bare = user + "-bare"
    page.evaluate("(params) => { MassimoParts.askPassword(params); }", {"user": bare, "way": "provider"})
    assert wait_until(page, "document.querySelector('dialog.password-ask .password-ask-text')?.textContent === "
                      f"t('passwordAsk.providerApp', {{ user: {bare!r} }})", 5), "the app's text, no account to sign in through"
    led(page.evaluate(LEAD_AND_TEXT), lead, "the provider's body without an account")
    box_closed(page, ".form-cancel", "the provider's body without an account")

    got = box_open(page, {"user": user, "way": "none"}, ".password-ask-text")
    led(got, lead, "none's body")
    assert got["text"] == page_text(page, "passwordAsk.noneText", user=user), f"who can give a password: {got}"
    box_closed(page, ".form-cancel", "none's body")

    got = box_open(page, {"user": user, "way": "first"}, "#password-ask-new")
    assert got["leads"] == 0 and got["texts"] == 1, f"the first password's body: no lead: {got}"
    assert got["text"] == page_text(page, "passwordAsk.firstText", user=user), f"its own text: {got}"
    box_closed(page, ".form-cancel", "the first password's body")

    got = box_open(page, {"user": user, "way": "code"}, "#password-ask-one-time")
    assert got["leads"] == 0 and got["texts"] == 1, f"the code's body: no lead: {got}"
    assert got["text"] == page_text(page, "passwordAsk.codeText", user=user), f"its own text: {got}"
    box_closed(page, ".form-cancel", "the code's body")

    page.evaluate("""() => { MassimoParts.askCode({ second: 'totp', pending: 'ui-test-pending', recovery_left: 0,
                                                     expires_at: new Date(Date.now() + 300000).toISOString() }); }""")
    page.locator("dialog.password-ask #password-ask-code").wait_for()
    got = page.evaluate(LEAD_AND_TEXT)
    assert got["leads"] == 0 and got["texts"] == 0, f"the second step's form: no lead, none of the box's own text: {got}"
    box_closed(page, ".second-cancel", "the second step's form")

    if case.width != 390:
        return
    for lang in ("en", "de", "fr", "it", "nl", "pl"):
        page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", lang)
        words, text, provider, first = (w.replace("{user}", user) for w in BOX_TEXTS[lang])
        got = box_open(page, {"user": user, "way": "password"}, "#password-ask-input")
        assert got["lead"] == words and got["text"] == text, f"{lang}: the password's body: {got}"
        assert scroll_width(page) <= case.width, f"{lang}: no horizontal scroll with the password's body"
        box_closed(page, ".form-cancel", lang)
        got = box_open(page, {"user": user, "way": "provider"}, ".password-ask-provider")
        assert got["lead"] == words and got["text"] == provider, f"{lang}: the provider's body: {got}"
        box_closed(page, ".form-cancel", lang)
        got = box_open(page, {"user": user, "way": "first"}, "#password-ask-new")
        assert got["leads"] == 0 and got["text"] == first, f"{lang}: the first password's body: {got}"
        assert scroll_width(page) <= case.width, f"{lang}: no horizontal scroll with the first password's body"
        box_closed(page, ".form-cancel", lang)
    page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", case.lang)


# A control of the page's, in the page's own content and in a corner of the
# window, with the focus, as the control that asks for the password has it,
# and a count of the clicks it gets; the ask, not awaited, its answer kept
# in window.__answer.
ASKED_FROM = """(user) => {
  const b = document.createElement('button');
  b.id = 'ask-opener';
  b.textContent = 'opener';
  Object.assign(b.style, { position: 'fixed', left: '0', top: '0', width: '12px', height: '12px', padding: '0' });
  window.__opened = 0;
  b.addEventListener('click', () => { window.__opened++; });
  document.querySelector('main').append(b);
  b.focus();
  window.__answer = 'waiting';
  MassimoParts.askPassword({ user, way: 'password' }).then((a) => { window.__answer = a; });
}"""

# What the dialog is, and what is inert, read in the page.
DIALOG_STATE = """() => {
  const d = document.querySelector('dialog.password-ask');
  const root = document.getElementById('page-root');
  const back = document.querySelector('.page-backdrop');
  const rule = [...document.styleSheets].flatMap((s) => [...s.cssRules]).find((r) => r.selectorText === 'dialog::backdrop');
  return {open: d.open, modal: d.matches(':modal'), role: d.getAttribute('role'), aria: d.getAttribute('aria-modal'),
          named: d.getAttribute('aria-labelledby') === d.querySelector('h3').id, position: getComputedStyle(d).position,
          rootInert: root.inert, bodyInert: document.body.inert, htmlInert: document.documentElement.inert,
          outside: !root.contains(d) && !root.contains(back),
          inertChildren: [...document.body.children].filter((c) => c.inert).map((c) => c.id),
          backdrop: back ? {rect: back.getBoundingClientRect().toJSON(), dim: getComputedStyle(back).backgroundColor, z: +getComputedStyle(back).zIndex} : null,
          dialogZ: +getComputedStyle(d).zIndex, dimOfModal: rule.style.backgroundColor, window: [innerWidth, innerHeight]};
}"""

# Where the focus is: in the dialog, in the page's own content, or on the document.
FOCUS_AT = """() => {
  const a = document.activeElement;
  if (!a || a === document.body || a === document.documentElement) return 'document';
  return a.closest('dialog.password-ask') ? 'dialog' : a.closest('#page-root') ? 'page' : 'other:' + (a.id || a.tagName);
}"""


def test_the_dialog_is_modal_but_not_in_the_top_layer(page, case):
    """The password dialog is modal in look and behaviour, not in the
    browser's top layer, which a password manager's icon and list, nodes
    its extension adds to the body, would be hidden behind and blocked by
    (AP Dropdowns, Block 20): a dialog opened with show(), fixed in the
    window, aria-modal, with a backdrop element as large as the window,
    under it, which a click leaves alone; the page's own content, one
    element (#page-root), is inert, the body and the root never, and
    the dialog and its mount are not in it; Tab does not reach the page
    behind; a node of the body with a z-index of an extension's, over the
    dialog and over the page, shows and is clicked; Escape closes the
    dialog, the focus back where it was, and the page is not inert any
    more. Fails on the page before: its dialog is :modal, over the top
    layer, and the page has no #page-root."""
    page.evaluate(ASKED_FROM, "ask-top-layer")
    assert wait_until(page, ASK_OPEN, 5), "the dialog open"
    page.locator("#password-ask-input").wait_for(state="visible")
    assert wait_until(page, "!!document.querySelector('.page-backdrop')", 5), "its backdrop drawn"
    got = page.evaluate(DIALOG_STATE)
    assert got["open"] and not got["modal"], f"open, but not modal as the browser says it (top layer): {got}"
    assert got["role"] == "dialog" and got["aria"] == "true" and got["named"], f"a modal dialog for a screen reader, named by its title: {got}"
    assert got["position"] == "fixed", f"fixed in the window: {got}"
    assert got["rootInert"] and not got["bodyInert"] and not got["htmlInert"], f"the page's content inert, the body and the root not: {got}"
    assert got["inertChildren"] == ["page-root"], f"nothing else of the body inert: {got}"
    assert got["outside"], f"the dialog and its backdrop outside the inert content: {got}"
    # the backdrop covers the window, dimmed as a modal dialog's is, under the dialog, over the page
    back = got["backdrop"]
    assert [back["rect"]["x"], back["rect"]["y"], back["rect"]["width"], back["rect"]["height"]] == [0, 0, *got["window"]], f"it covers the window: {back}"
    assert back["dim"] == got["dimOfModal"], f"the dim of a modal dialog's backdrop: {back['dim']} against {got['dimOfModal']}"
    assert 50 < back["z"] < got["dialogZ"] < 2147483000, f"over the page's boxes, under the dialog, far under an extension's: {back['z']}, {got['dialogZ']}"
    box = page.locator("dialog.password-ask").bounding_box()
    assert box["x"] >= 0 and box["y"] >= 0 and box["x"] + box["width"] <= case.width, f"the dialog inside the window: {box}"
    centre = box["x"] + box["width"] / 2
    assert abs(centre - case.width / 2) < 2, f"in the middle: {box}"
    assert scroll_width(page) <= case.width, "no horizontal scroll"

    # the page behind takes no click: the backdrop is what is hit, and clicking it neither presses the page nor closes the dialog
    assert page.evaluate("document.elementFromPoint(5, 5).className") == "page-backdrop", "the backdrop is what a point of the window outside the dialog hits"
    page.mouse.click(5, 5)
    frames(page)
    assert page.evaluate("window.__opened") == 0, "the page's own control under the backdrop is not pressed"
    assert page.evaluate(ASK_OPEN) and page.evaluate("window.__answer") == "waiting", "a click on the backdrop closes nothing"
    assert page.evaluate(FOCUS_AT) == "dialog", "and takes no focus from the dialog"

    # Tab and Shift+Tab stay in the dialog, or leave to the document, never into the page
    page.locator("#password-ask-input").focus()
    seen = []
    for key in ["Tab"] * 12 + ["Shift+Tab"] * 12:
        page.keyboard.press(key)
        seen.append(page.evaluate(FOCUS_AT))
    assert "page" not in seen and "dialog" in seen, f"Tab reaches the dialog's controls and not the page's: {seen}"

    # what an extension adds to the body: over the dialog, over the page, above everything the page has
    page.evaluate("""() => {
      window.__ext = 0;
      const field = document.getElementById('password-ask-input').getBoundingClientRect();
      const spot = [['ext-icon', field.right - 36, field.top + 4], ['ext-away', 20, 40]];
      for (const [id, x, y] of spot) {
        const b = document.createElement('button');
        b.id = id;
        b.textContent = 'x';
        Object.assign(b.style, { position: 'fixed', left: x + 'px', top: y + 'px', width: '30px', height: '24px', padding: '0', zIndex: '2147483646' });
        b.addEventListener('click', () => { window.__ext++; });
        document.body.append(b);
      }
    }""")
    try:
        for ext in ("ext-icon", "ext-away"):
            at = page.locator("#" + ext).bounding_box()
            hit = page.evaluate("([x, y]) => document.elementFromPoint(x, y).id", [at["x"] + 5, at["y"] + 5])
            assert hit == ext, f"{ext}: shown over the dialog and the page, not behind the top layer: {hit}"
            before = page.evaluate("window.__ext")
            page.locator("#" + ext).click()
            assert page.evaluate("window.__ext") == before + 1, f"{ext}: clicked"
        assert page.evaluate(ASK_OPEN), "the clicks on them leave the dialog open"
        # a bubble for a control in it
        page.evaluate("() => showBubble('copied', document.querySelector('dialog.password-ask .form-cancel'))")
        assert page.evaluate("""() => {
          const b = document.getElementById('bubble');
          return b.closest('dialog') === document.querySelector('dialog.password-ask') && !b.classList.contains('hidden');
        }"""), "a bubble for a control in the dialog shows in it, where the body's own z-index would put it behind"
    finally:
        page.evaluate("() => { for (const id of ['ext-icon', 'ext-away']) document.getElementById(id)?.remove(); }")

    # Escape, wherever the focus is: the dialog closes, the page is its own again, the focus is back where it was
    page.locator("dialog.password-ask h3").click()  # the focus leaves the field, to the document
    page.keyboard.press("Escape")
    assert wait_until(page, "!" + ASK_OPEN + " && window.__answer === null", 5), "Escape closes the dialog and answers none"
    assert wait_until(page, "!document.getElementById('page-root').inert && !document.querySelector('.page-backdrop')", 5), "the page is its own again"
    assert wait_until(page, "document.activeElement && document.activeElement.id === 'ask-opener'", 3), "the focus back on the control that had it"
    page.mouse.click(5, 5)
    assert page.evaluate("window.__opened") == 1, "and the page takes the click again"
    page.evaluate("document.getElementById('ask-opener').remove()")


# Every key kept from the page's own listeners, so that an Escape is the
# browser's close request alone, as the Back of a phone's browser is one: a
# headless browser has no Back, and its Escape makes the same request.
KEYS_TO_THE_BROWSER = """() => {
  window.__noKeys = (ev) => ev.stopPropagation();
  addEventListener('keydown', window.__noKeys, true);
}"""
KEYS_TO_THE_PAGE = "() => removeEventListener('keydown', window.__noKeys, true)"


def test_a_close_request_of_the_browser_closes_the_dialog(page, case):
    """The Back of a phone's browser sends a dialog a close request, not a
    key, which a dialog that show() opened takes only where it says so
    (closedby), so the password dialog says it: the request closes it as
    Cancel does, the page its own again and the focus back, and Back does
    not leave the page behind an open dialog (AP Dropdowns, Block 20).
    Sent here by an Escape that no listener of the page hears; the gesture
    itself, and a browser without closedby, a headless Chromium cannot
    show."""
    page.evaluate(ASKED_FROM, "ask-close-request")
    assert wait_until(page, ASK_OPEN, 5), "the dialog open"
    page.locator("#password-ask-input").wait_for(state="visible")
    assert page.evaluate("document.querySelector('dialog.password-ask').closedBy") == "closerequest", "it takes the browser's close requests"
    page.evaluate(KEYS_TO_THE_BROWSER)
    try:
        page.keyboard.press("Escape")
        assert wait_until(page, "!" + ASK_OPEN + " && window.__answer === null", 5), "the close request closes the dialog and answers none"
        assert wait_until(page, "!document.getElementById('page-root').inert && !document.querySelector('.page-backdrop')", 5), "the page is its own again"
        assert wait_until(page, "document.activeElement && document.activeElement.id === 'ask-opener'", 3), "the focus back on the control that had it"
    finally:
        page.evaluate(KEYS_TO_THE_PAGE)
        page.evaluate("() => document.getElementById('ask-opener').remove()")


def test_an_escape_from_a_node_of_the_body_leaves_the_dialog(page, case):
    """An Escape pressed in a node that an extension added to the body (a
    password manager's own field) is not the dialog's: it stays, and no
    close request of the browser's is made of the key; one in the dialog
    closes it (AP Dropdowns, Block 20)."""
    page.evaluate(ASKED_FROM, "ask-escape-outside")
    assert wait_until(page, ASK_OPEN, 5), "the dialog open"
    page.locator("#password-ask-input").wait_for(state="visible")
    try:
        page.evaluate("""() => {
          const b = document.createElement('button');
          b.id = 'ext-field';
          b.textContent = 'x';
          Object.assign(b.style, { position: 'fixed', left: '20px', top: '40px', zIndex: '2147483646' });
          document.body.append(b);
          b.focus();
        }""")
        assert page.evaluate("document.activeElement.id") == "ext-field", "the focus in the extension's node"
        page.keyboard.press("Escape")
        frames(page)
        assert page.evaluate(ASK_OPEN) and page.evaluate("window.__answer") == "waiting", "the dialog stays"
        assert page.evaluate("document.getElementById('page-root').inert"), "the page still inert"
        page.locator("#password-ask-input").focus()
        page.keyboard.press("Escape")
        assert wait_until(page, "!" + ASK_OPEN + " && window.__answer === null", 5), "an Escape in the dialog closes it"
    finally:
        page.evaluate("() => { for (const id of ['ext-field', 'ask-opener']) document.getElementById(id)?.remove(); }")


def test_a_click_on_the_backdrop_closes_no_box_under_the_dialog(page, case):
    """A modal dialog's backdrop is part of it, and the password dialog's,
    an element of its own, is too: a click on it closes no box that floats
    under the dialog, such as the one whose request asked for the password,
    and nor does the dialog's Cancel; a click outside the box closes it
    after, as before (AP Dropdowns, Block 20). The header's ☰ stands for
    the box."""
    menu = open_main_menu(page)
    page.evaluate("""() => {
      window.__answer = 'waiting';
      MassimoParts.askPassword({ user: 'operator', way: 'password' }).then((a) => { window.__answer = a; });
    }""")
    assert wait_until(page, "!!document.querySelector('.page-backdrop')", 5), "the dialog and its backdrop"
    page.mouse.click(5, 5)
    frames(page)
    assert page.evaluate(ASK_OPEN), "the dialog stays"
    assert menu.get_attribute("open") is not None, "and the menu under it"
    page.locator("dialog.password-ask .form-cancel").click()
    assert wait_until(page, "!" + ASK_OPEN, 5), "Cancel closes the dialog"
    frames(page)
    assert menu.get_attribute("open") is not None, "the menu stays through its Cancel"
    page.mouse.click(5, 5)
    assert wait_until(page, "!document.getElementById('nav-menu').open", 5), "a click outside closes the menu"


def test_a_held_dialog_stays_open_at_escape(page, case):
    """While the dialog holds something that must not be left (a request
    for the code that may show codes once is on its way), Escape leaves it
    open as it leaves a modal dialog open, with the page still inert, and
    so do the browser's close requests, the one it lets no page refuse
    among them, at which the dialog is opened again; once nothing is held,
    Escape closes it (AP Dropdowns, Block 20)."""
    second = "**/api/v1/login/second"
    held, sent = [], []
    hold(page, second, "POST", held, sent)
    try:
        page.evaluate("""() => {
          window.__answer = 'waiting';
          MassimoParts.askCode({ second: 'password', pending: 'ui-test-pending', expires_at: new Date(Date.now() + 300000).toISOString() })
            .then((a) => { window.__answer = a; });
        }""")
        page.locator("dialog.password-ask .second-codes").click()
        assert wait_held(page, held), "the request on its way"
        page.keyboard.press("Escape")
        frames(page)
        assert page.evaluate(ASK_OPEN) and page.evaluate("window.__answer") == "waiting", "Escape leaves the held dialog open"
        assert page.evaluate("document.getElementById('page-root').inert"), "the page still inert"
        page.evaluate(KEYS_TO_THE_BROWSER)
        for n in (1, 2, 3):
            page.keyboard.press("Escape")
            frames(page)
            assert wait_until(page, ASK_OPEN, 3) and page.evaluate("window.__answer") == "waiting", f"close request {n} leaves the held dialog open"
        page.evaluate(KEYS_TO_THE_PAGE)
        assert page.evaluate("document.getElementById('page-root').inert"), "the page inert through them"
    finally:
        unhold(page, second, held)
    assert wait_until(page, "!!document.querySelector('dialog.password-ask .second-error')?.textContent", 5), "the request failed, its line said"
    page.keyboard.press("Escape")
    assert wait_until(page, "!" + ASK_OPEN + " && window.__answer === null", 5), "nothing held: Escape closes it"
    assert wait_until(page, "!document.getElementById('page-root').inert", 5), "the page is its own again"


# A modal dialog of the top layer opened by script, with a button, as the
# restore's dialog is, and the focus on it.
NATIVE_UNDER = """() => {
  const d = document.createElement('dialog');
  d.id = 'ask-under';
  const b = document.createElement('button');
  b.id = 'ask-under-button';
  b.textContent = 'under';
  window.__under = 0;
  b.addEventListener('click', () => { window.__under++; });
  d.append(b);
  document.body.append(d);
  d.showModal();
  b.focus();
  window.__answer = 'waiting';
  MassimoParts.askPassword({ user: 'owner', way: 'password' }).then((a) => { window.__answer = a; });
}"""


def test_the_dialog_over_a_modal_dialog_of_the_top_layer_is_one_too(page, case):
    """A modal dialog in the top layer lies over a dialog that is not, and
    blocks it: where one is open as the password is asked (a server
    backup's restore, whose request is refused for the password), the
    password dialog opens as a modal dialog of the top layer too, over it
    (AP Dropdowns, Block 20). It takes the owner's password and answers
    the proof, the dialog under it, which was not made inert, then taking
    its clicks again, and the page's content is never made inert."""
    page.evaluate(NATIVE_UNDER)
    try:
        assert wait_until(page, ASK_OPEN, 5), "the dialog open over it"
        got = page.evaluate("""() => ({ask: document.querySelector('dialog.password-ask').matches(':modal'), under: document.getElementById('ask-under').matches(':modal'),
                                       inert: document.getElementById('page-root').inert || document.getElementById('ask-under').inert,
                                       backdrop: !!document.querySelector('.page-backdrop')})""")
        assert got == {"ask": True, "under": True, "inert": False, "backdrop": False}, f"both in the top layer, nothing made inert, no backdrop of its own: {got}"
        answer_ask(page, "owner", OWNER_PASSWORD)
        assert wait_until(page, "window.__answer && typeof window.__answer.proof === 'string'", 5), f"the proof answered: {page.evaluate('window.__answer')}"
        assert page.evaluate("document.getElementById('ask-under').matches(':modal')"), "the dialog under it is open still"
        page.locator("#ask-under-button").click()
        assert page.evaluate("window.__under") == 1, "and takes its clicks"
    finally:
        page.evaluate("() => document.getElementById('ask-under')?.remove()")
    assert not page.evaluate("document.getElementById('page-root').inert"), "the page's content never inert"


def test_the_sign_in_card_behind_the_dialog_is_inert_too(new_context, case, watch, guard):
    """The first owner's card signs the new owner in with no place of its
    own for a second step, so where the owner's role requires a factor the
    password dialog opens over the card (AP SecondFactor v1.4, Block 8):
    the card is part of the page's content (#page-root), so it is inert
    behind the dialog as it is behind a modal one, Tab never reaching it
    (AP Dropdowns, Block 20)."""
    page = own_page(new_context, guard, watch, OPEN_SERVER)
    owner_card(page)
    page.evaluate("""() => {
      window.__answer = 'waiting';
      MassimoParts.askCode({ second: 'totp', pending: 'ui-test-pending', recovery_left: 0, expires_at: new Date(Date.now() + 300000).toISOString() })
        .then((a) => { window.__answer = a; });
    }""")
    page.locator("#password-ask-code").wait_for(state="visible")
    assert page.evaluate("document.getElementById('login-dialog').open && !!document.getElementById('login-dialog').closest('[inert]')"), \
        "the card is open behind the dialog, and inert"
    page.locator("#password-ask-code").focus()
    seen = []
    for key in ["Tab"] * 12 + ["Shift+Tab"] * 12:
        page.keyboard.press(key)
        seen.append(page.evaluate(FOCUS_AT))
    assert set(seen) <= {"dialog", "document"} and "dialog" in seen, f"Tab stays in the dialog or leaves to the document: {seen}"
    page.keyboard.press("Escape")
    assert wait_until(page, "!" + ASK_OPEN + " && window.__answer === null", 5), "Escape closes the dialog"
    assert wait_until(page, "!document.getElementById('page-root').inert", 5), "the card is usable again"
    page.locator("#setup-user").click()
    assert page.evaluate("document.activeElement.id") == "setup-user", "and takes the focus"


# A modal dialog of the top layer opened over the password dialog after it,
# the focus on its button, as the list of the forms with changes not saved
# opens on the browser's Back.
NATIVE_OVER = """() => {
  const d = document.createElement('dialog');
  d.id = 'ask-over';
  const b = document.createElement('button');
  b.textContent = 'over';
  d.append(b);
  document.body.append(d);
  d.showModal();
  b.focus();
}"""


def test_escape_over_a_later_modal_dialog_closes_that_one_first(page, case):
    """A modal dialog of the top layer opened after the password dialog
    lies over it, so Escape is that dialog's, as it is over any modal
    dialog, and the password dialog takes the next one (AP Dropdowns,
    Block 20). A guard: the browser kept this order by itself while both
    were modal dialogs; the password dialog is not in the top layer, so
    its own listener has to."""
    page.evaluate(ASKED_FROM, "ask-top-layer")
    assert wait_until(page, ASK_OPEN, 5), "the dialog open"
    page.locator("#password-ask-input").wait_for(state="visible")
    assert not page.evaluate("document.querySelector('dialog.password-ask').matches(':modal')"), "the password dialog is not in the top layer"
    try:
        page.evaluate(NATIVE_OVER)
        page.keyboard.press("Escape")
        assert wait_until(page, "!document.getElementById('ask-over').open", 5), "Escape closes the dialog on top"
        frames(page)
        assert page.evaluate(ASK_OPEN) and page.evaluate("window.__answer") == "waiting", "and leaves the password dialog, which lies under it"
        page.keyboard.press("Escape")
        assert wait_until(page, "!" + ASK_OPEN + " && window.__answer === null", 5), "the next Escape is the password dialog's"
    finally:
        page.evaluate("() => { document.getElementById('ask-over')?.remove(); document.getElementById('ask-opener')?.remove(); }")
