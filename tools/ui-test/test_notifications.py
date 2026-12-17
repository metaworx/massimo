# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""👤 → Notifications (docs/ui.md, "Notifications"): the rules of the
token's user, the owner, with their defaults and the changes kept in its
preference notify; this browser turned on and off against a fake
pushManager, which conftest.py's page takes from an init script and a
reload, since a headless browser has no push service; the message of a
notification from the stream and from the service worker, shown once,
and a device error's, which names its flag;
a guest's page, which says why it has none, as does a role with
preferences and without notifications, while one with notifications
and without preferences has the card; a browser without push; and one
subscribed again by itself after the server's push key changed.
axe-core finds no violation on the page in each of its states.

The subscriptions go to an endpoint on the loopback's discard port, so
that a notification the server decides meanwhile reaches no network;
each test removes what it made, the four cases sharing the server, and
the page fixture removes the owner's rules before every page."""
import hashlib
import json
import urllib.error

from axe_playwright_python.sync_playwright import Axe

from conftest import api_call
from helpers import (TOAST, choose_dots, commit_field, held_timers, own_id, toast_gone, safe_route, scaled_ms, settled, show_view, stub_me, wait_until, FAKE_PUSH, reload_with,
                     page_text)


# A guest signed in, for a test that stubs /me: no capability
# notifications, so no notifications.
GUEST = {"mode": "users", "user": {"name": "guest1", "role": "guest", "has_password": True},
         "role": {"key": "guest"}, "capabilities": ["read"], "token": {"kind": "session"}}


def assert_axe(page, where):
    """axe-core finds no violation on the page, taken to its top first:
    Notifications is a card of the personal page, which opens scrolled to
    it, and a scrolled header on a phone has no room for the brand, the
    page's level-one heading (style.css, body.scrolled)."""
    page.evaluate("window.scrollTo(0, 0)")
    assert wait_until(page, "window.scrollY === 0 && !document.body.classList.contains('scrolled')", 3), \
        f"the page at its top, the header not compacted, before axe on {where}"
    results = Axe().run(page)
    assert results.violations_count == 0, f"axe on {where}:\n{results.generate_report()}"


def remove_test_subscriptions():
    """The owner's subscriptions a test made: the server keeps them, and
    the cases share it."""
    for s in api_call("GET", "api/v1/me/push") or []:
        if "/push/ui-test/" in s["endpoint"]:
            api_call("DELETE", f"api/v1/me/push/{s['id']}")


def server_rules():
    """The owner's notify preference, None for none (a 404)."""
    try:
        return api_call("GET", "api/v1/me/preferences/notify")
    except urllib.error.HTTPError as e:
        if e.code != 404:
            raise
        return None


def wait_rules(page, check, seconds=5):
    """Waits until the server's rules satisfy check, the page's writes
    waiting a second for the next, for seconds (scaled), and returns them
    as last read."""
    _, rules = settled(page, server_rules, lambda rules: rules is not None and check(rules), seconds)
    return rules


def rule_row(page, kind):
    return page.locator(f"#notify-rules .notify-row[data-kind={kind}]")


def assert_refused(page, row, bounds):
    """The row's value is refused on its field (its Limit): the box
    marked invalid, the range in amber before it, which the box names
    as its description."""
    box = row.locator("input[type=number]")
    hint = row.locator(".warn-text")
    hint.wait_for(state="visible")
    assert hint.inner_text() == page_text(page, "notify.range", **bounds)
    assert box.get_attribute("aria-invalid") == "true"
    assert box.get_attribute("aria-describedby") == hint.get_attribute("id")


def assert_taken(row):
    """The row's value is taken: no mark, no range."""
    row.locator(".warn-text").wait_for(state="hidden")
    box = row.locator("input[type=number]")
    assert box.get_attribute("aria-invalid") is None and box.get_attribute("aria-describedby") is None


def frost_off_saved(request):
    """The page's save of the rules with frost off."""
    if request.method != "PUT" or not request.url.endswith("/api/v1/me/preferences/notify"):
        return False
    return json.loads(request.post_data or "{}").get("frost", {}).get("on") is False


def test_rules_kept_on_the_server(page, case):
    """The rules show their defaults, a delay and a switch changed go to
    the preference notify, a delay or threshold out of bounds is marked
    on its field and not sent, its mark kept through a save until the
    field holds a value inside, and the page reads them back."""
    show_view(page, "notify")
    rows = page.locator("#notify-rules .notify-row")
    assert rows.count() == 13, "a row per kind, a server backup that failed among them: the owner holds backup.retry"
    assert rule_row(page, "battery_weak").locator("input[type=checkbox]").is_checked(), \
        "a weak battery is on by default (AP LegacyLogs v1.0, D152-A)"
    win = rule_row(page, "window_open")
    assert win.locator("input[type=checkbox]").is_checked(), "a window open is on by default"
    assert win.locator("input[type=number]").input_value() == "30"
    assert rule_row(page, "frost").locator("input[type=number]").input_value() == "8"
    stale = rule_row(page, "device_stale")
    assert not stale.locator("input[type=checkbox]").is_checked(), "a stale device is off by default"
    assert win.locator(".help-btn").count() == 1, "each kind has its help"
    assert_axe(page, "the rules")

    commit_field(win.locator("input[type=number]"), "45")
    stale.locator(".switch").click()
    rules = wait_rules(page, lambda r: r.get("window_open", {}).get("after_min") == 45 and r.get("device_stale", {}).get("on"))
    assert rules["window_open"] == {"on": True, "after_min": 45} and rules["device_stale"]["on"] is True, rules

    frost = rule_row(page, "frost")
    below = frost.locator("input[type=number]")
    commit_field(below, "50")
    assert_refused(page, frost, {"min": -10, "max": 20})
    commit_field(below, "8")
    assert_taken(frost)

    # frost switched off, and within its save's second a delay out of
    # bounds: the save's success leaves the delay's mark alone, whichever
    # comes first (a save once cleared the range error, 390-de)
    msg = page.locator("#notify-msg")
    minutes = win.locator("input[type=number]")
    with page.expect_request_finished(frost_off_saved, timeout=scaled_ms(10)):
        frost.locator(".switch").click()
        assert below.is_disabled(), "the threshold is off with its kind"
        commit_field(minutes, "2000")
        assert_refused(page, win, {"min": 1, "max": 1440})
    page.wait_for_timeout(300)  # the page takes the save's answer
    assert_refused(page, win, {"min": 1, "max": 1440})
    assert msg.is_hidden(), "the line has no word of a refused value, nor of a save that went well"
    assert_axe(page, "a delay refused")
    rules = wait_rules(page, lambda r: r.get("frost", {}).get("on") is False)
    assert rules["window_open"]["after_min"] == 45, "a delay out of bounds is not sent"
    commit_field(minutes, "45")
    assert_taken(win)

    reload_with(page)
    show_view(page, "notify")
    assert rule_row(page, "window_open").locator("input[type=number]").input_value() == "45", "the page reads the rules back"
    assert not rule_row(page, "frost").locator("input[type=checkbox]").is_checked()
    api_call("DELETE", "api/v1/me/preferences/notify")


def test_this_browser_on_and_off(page, case):
    """Turning this browser on registers the service worker, asks the
    permission, subscribes with the server's key and posts the
    subscription with its name; the list marks it, and the worker knows
    the language. Turning it off removes it at the server and in the
    browser."""
    try:
        reload_with(page, FAKE_PUSH)
        show_view(page, "notify")
        state = page.locator("#notify-device-state")
        assert state.inner_text() == page_text(page, "notify.isOff")
        assert page.locator("#notify-devices").inner_text() == page_text(page, "notify.noDevices")
        assert_axe(page, "a browser not notified")
        label = f"ui-test {case.width}-{case.lang}"
        page.locator("#notify-label").fill(label)
        page.locator("#notify-on").click()
        page.locator("#notify-off").wait_for(state="visible")
        assert state.inner_text() == page_text(page, "notify.isOn")
        # Turn off shows only once the lists are read again, the read
        # that used to clear the line
        msg = page.locator("#notify-msg")
        assert msg.is_visible() and msg.inner_text() == page_text(page, "notify.turnedOn"), "the outcome stays after the reload"
        assert page.evaluate("window.__push.registered") == "sw.js", "the worker beside the page"
        assert {"type": "lang", "lang": case.lang} in page.evaluate("window.__push.messages"), "the worker is told the language"
        subs = [s for s in api_call("GET", "api/v1/me/push") if "/push/ui-test/" in s["endpoint"]]
        assert len(subs) == 1 and subs[0]["label"] == label, subs
        device = page.locator(".notify-device", has_text=label)
        assert device.locator(".flag").inner_text() == page_text(page, "notify.thisBrowser")
        assert page.locator("#notify-label-row").is_hidden(), "the name is asked before turning on"
        assert_axe(page, "this browser notified")

        page.locator("#notify-off").click()
        page.locator("#notify-on").wait_for(state="visible")
        assert state.inner_text() == page_text(page, "notify.isOff")
        device.wait_for(state="detached")  # the lists read again
        assert msg.is_visible() and msg.inner_text() == page_text(page, "notify.turnedOff"), "the outcome stays after the reload"
        assert page.evaluate("window.__push.unsubscribed"), "the browser's subscription ends"
        assert not [s for s in api_call("GET", "api/v1/me/push") if "/push/ui-test/" in s["endpoint"]], "and the server's"
    finally:
        remove_test_subscriptions()


# A browser that had notifications on before the server's push key
# changed: a subscription made with another key, at an address of its own,
# after conftest's fake pushManager.
OLD_ENDPOINT = "http://127.0.0.1:9/push/ui-test/old"
OLD_PUSH = """(() => {
  window.Notification.permission = "granted";
  navigator.serviceWorker.register("sw.js");
  navigator.serviceWorker.ready.then((reg) => {
    const pm = reg.pushManager;
    const get = pm.getSubscription;
    let gone = false;
    const old = { endpoint: "%s", options: { applicationServerKey: new Uint8Array(65).buffer },
      unsubscribe: async () => { gone = true; window.__push.unsubscribed = true; return true; } };
    pm.getSubscription = async () => (gone ? get() : old);
  });
})();""" % OLD_ENDPOINT
# A browser that subscribes only at a tap: the page's own attempt fails.
NO_TAP = """navigator.serviceWorker.ready.then((reg) => {
  reg.pushManager.subscribe = async () => { throw new DOMException("needs a tap", "NotAllowedError"); };
});"""


def test_this_browser_subscribed_again_after_a_new_key(page, case):
    """Where the server's push key is new (the renewals, stubbed), a page
    opened and signed in subscribes this browser again by itself, under
    its old name and in the old one's place; a browser that wants a tap
    for it keeps the old one gone, and the card says to turn
    notifications on again."""
    renewal = {"id": hashlib.sha256(OLD_ENDPOINT.encode()).hexdigest(), "label": f"ui-test again {case.width}-{case.lang}"}
    safe_route(page, "**/api/v1/me/push/renewals",
               lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps([renewal])))
    sent = []
    page.on("request", lambda r: sent.append(r.post_data_json) if r.method == "POST" and r.url.endswith("/api/v1/me/push") else None)
    try:
        page.context.add_init_script(FAKE_PUSH)
        reload_with(page, OLD_PUSH)
        assert wait_until(page, "window.__push.messages.length > 0 && window.__push.unsubscribed", 10), "the old subscription let go"
        show_view(page, "notify")
        page.locator("#notify-off").wait_for(state="visible")
        assert page.locator("#notify-device-state").inner_text() == page_text(page, "notify.isOn")
        assert [b["replaces"] for b in sent] == [renewal["id"]], sent
        assert sent[0]["label"] == renewal["label"], sent
        subs = [s for s in api_call("GET", "api/v1/me/push") if "/push/ui-test/" in s["endpoint"]]
        assert [s["label"] for s in subs] == [renewal["label"]], subs
        remove_test_subscriptions()

        reload_with(page, NO_TAP)
        show_view(page, "notify")
        state = page.locator("#notify-device-state")
        want = page_text(page, "notify.renewFailed")
        assert wait_until(page, f"document.querySelector('#notify-device-state').textContent === {json.dumps(want)}", 10), state.inner_text()
        assert page.locator("#notify-on").is_visible(), "and offers Turn on"
    finally:
        page.unroute("**/api/v1/me/push/renewals")
        remove_test_subscriptions()


def test_another_device_removed(page, case):
    """A device of the user's other than this browser is listed with its
    name and removed by Remove in its ⋯ menu."""
    try:
        reload_with(page, FAKE_PUSH)
        made = page.evaluate("""async () => {
          const pair = await crypto.subtle.generateKey({ name: "ECDH", namedCurve: "P-256" }, true, ["deriveBits"]);
          const raw = new Uint8Array(await crypto.subtle.exportKey("raw", pair.publicKey));
          const b64 = (b) => btoa(String.fromCharCode(...b)).replace(/\\+/g, "-").replace(/\\//g, "_").replace(/=+$/, "");
          return { p256dh: b64(raw), auth: b64(crypto.getRandomValues(new Uint8Array(16))) };
        }""")
        label = f"ui-test phone {case.width}-{case.lang}"
        api_call("POST", "api/v1/me/push", {"endpoint": f"http://127.0.0.1:9/push/ui-test/phone-{own_id()}", "keys": made, "label": label})
        show_view(page, "notify")
        device = page.locator(".notify-device", has_text=label)
        device.wait_for(state="visible")
        assert device.locator(".flag").count() == 0, "not this browser"
        assert page_text(page, "notify.added", **{"when": ""}).strip() in device.inner_text()
        choose_dots(device, ".remove-device")
        device.wait_for(state="detached")
        assert not [s for s in api_call("GET", "api/v1/me/push") if s["label"] == label]
    finally:
        remove_test_subscriptions()


def notification(minutes, when):
    return {"kind": "window_open", "cube": "KEQ0000100", "device": "0a0102", "serial": "MEQ0000001",
            "device_name": "Window", "room": 3, "room_name": "Bath", "values": {"minutes": minutes},
            "time": when, "url": "/"}


def test_toast(page, case):
    """A notification on the stream shows a message in the page's
    language, once; the service worker's copy of one shows another;
    the message closes."""
    n = notification(30, "2026-11-09T06:42:00Z")
    send = """(n) => state.events.dispatchEvent(new MessageEvent("notification", { data: JSON.stringify({ kind: "notification", notification: n }) }))"""
    toast = page.locator(TOAST)
    with held_timers(page, "toast"):  # shown until its × is clicked, after axe, not until it is read
        page.evaluate(send, n)
        toast.wait_for(state="visible")
        assert toast.locator(".toast-title").inner_text() == page_text(page, "notify.window_open.title")
        assert toast.locator(".toast-text").inner_text() == page_text(page, "notify.window_open.body", **{"where": "Window (Bath)", "minutes": "30"})
        assert_axe(page, "the message")
        toast.locator(".toast-close").click()
        assert toast_gone(page), "closed"
    page.evaluate(send, n)
    page.wait_for_timeout(300)
    assert toast.count() == 0, "the same notification shows once"
    page.evaluate("""(n) => navigator.serviceWorker.dispatchEvent(new MessageEvent("message", { data: { type: "notification", notification: n } }))""",
                  notification(45, "2026-11-09T06:57:00Z"))
    toast.wait_for(state="visible")
    assert "45" in toast.locator(".toast-text").inner_text(), "the service worker's notification"


def test_device_error_names_the_flag(page, case):
    """A device error's message names its flag (D180-B): the communication
    error with the radiogram that failed, a code the list lacks as its
    number, the link error, both; the radiogram only with the
    communication error."""
    send = """(n) => state.events.dispatchEvent(new MessageEvent("notification", { data: JSON.stringify({ kind: "notification", notification: n }) }))"""
    where = {"where": "Radiator (Bath)"}

    def failed(radiogram):
        return " " + page_text(page, "notify.device_error.radiogram", **{"radiogram": radiogram})

    control = {"code": 64, "name": "ControlMode"}
    toast = page.locator(TOAST)
    for i, (values, want) in enumerate([
        ({"error": True, "link_error": False, "failed_radiogram": control}, page_text(page, "notify.device_error.error", **where) + failed("ControlMode (0x40)")),
        ({"error": True, "link_error": False, "failed_radiogram": {"code": 246}}, page_text(page, "notify.device_error.error", **where) + failed("0xf6")),
        ({"error": False, "link_error": True}, page_text(page, "notify.device_error.link", **where)),
        ({"error": True, "link_error": True, "failed_radiogram": control}, page_text(page, "notify.device_error.both", **where) + failed("ControlMode (0x40)")),
    ]):
        n = {"kind": "device_error", "cube": "KEQ0000100", "device": "0a0103", "serial": "MEQ0000003", "device_name": "Radiator",
             "room": 3, "room_name": "Bath", "values": values, "time": f"2026-11-09T07:0{i}:00Z", "url": "/"}
        page.evaluate(send, n)
        toast.wait_for(state="visible")
        assert toast.locator(".toast-title").inner_text() == page_text(page, "notify.device_error.title")
        assert toast.locator(".toast-text").inner_text() == want, values
        toast.locator(".toast-close").click()
        assert toast_gone(page), "closed"


def test_guest_has_none(page, case):
    """A guest has no notifications: the page says why, naming the
    capability notifications (AP IntegrationLeftovers, D7-C), and shows
    no rules."""
    safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(GUEST)))
    reload_with(page)
    show_view(page, "notify")
    none = page.locator("#notify-none")
    none.wait_for(state="visible")
    assert none.inner_text() == page_text(page, "notify.noCapability")
    assert "notifications" in none.inner_text() and "preferences" not in none.inner_text(), \
        f"the line names the capability notifications: {none.inner_text()}"
    assert page.locator("#notify-body").is_hidden()
    assert_axe(page, "a guest's page")


def test_preferences_without_notifications(page, case):
    """A role with preferences and without notifications has no
    notifications: the card says why and shows no rules, while the
    settings still follow the user (AP IntegrationLeftovers, D7-C)."""
    try:
        stub_me(page, ["read", "preferences"])
        show_view(page, "notify")
        none = page.locator("#notify-none")
        none.wait_for(state="visible")
        assert none.inner_text() == page_text(page, "notify.noCapability")
        assert page.locator("#notify-body").is_hidden()
        assert page.evaluate("!document.body.classList.contains('no-sync')"), "the settings follow the user"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_notifications_without_preferences(page, case):
    """A role with notifications and without preferences has the card:
    every rule but the server backup's, a rule changed sent to the route
    the page uses for the rules, PUT …/me/preferences/notify, while the
    settings stay in the browser (AP IntegrationLeftovers, D7-C, D14-A).
    Only /me is stubbed, so the owner's session makes the write: the
    capability the route asks is the Go tests' (TestNotificationsRoutes)."""
    try:
        stub_me(page, ["read", "notifications"])
        show_view(page, "notify")
        assert wait_until(page, "document.querySelectorAll('#notify-rules .notify-row').length === 12", 5), "every kind but one"
        assert page.locator("#notify-none").is_hidden() and page.locator("#notify-body").is_visible()
        assert page.evaluate("document.body.classList.contains('no-sync')"), "the settings stay in the browser"
        stale = rule_row(page, "device_stale")
        with page.expect_request(lambda r: r.method == "PUT" and r.url.endswith("/api/v1/me/preferences/notify"), timeout=scaled_ms(10)):
            stale.locator(".switch").click()
        rules = wait_rules(page, lambda r: r.get("device_stale", {}).get("on"))
        assert rules is not None and rules["device_stale"]["on"] is True, rules
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
        api_call("DELETE", "api/v1/me/preferences/notify")


def test_server_backup_failed_for_backup_retry_alone(page, case):
    """A server backup that failed is told only to a holder of
    backup.retry (AP ServerBackup, Block 2), and offered to them alone: a
    user with notifications and no backup.retry has every other row."""
    try:
        stub_me(page, ["read", "notifications"])
        show_view(page, "notify")
        assert wait_until(page, "document.querySelectorAll('#notify-rules .notify-row').length === 12", 5), "every kind but one"
        assert rule_row(page, "server_backup_failed").count() == 0, "not offered without backup.retry"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    assert wait_until(page, "!!document.querySelector('#notify-rules .notify-row[data-kind=server_backup_failed]')", 5), "the owner's again"


def test_browser_without_push(page, case):
    """A browser without push says so and offers no button."""
    reload_with(page, "delete window.PushManager;")
    show_view(page, "notify")
    assert page.locator("#notify-device-state").inner_text() == page_text(page, "notify.unsupported")
    assert page.locator("#notify-on").is_hidden() and page.locator("#notify-off").is_hidden()


def test_service_worker_shows_a_push(page, case, context):
    """The page's own service worker, sw.js, takes a push that Chromium's
    DevTools deliver as a push service would: the page's message while
    the page is in front; else the system's notification, in the
    language the page told it, from the texts it fetched. A headless
    browser has neither a page behind another nor notifications, so the
    worker is made to see no window and to keep what it would show."""
    page.evaluate("navigator.serviceWorker.register('sw.js').then(() => navigator.serviceWorker.ready).then(() => tellWorkerLanguage())")
    cdp = context.new_cdp_session(page)
    regs = {}
    cdp.on("ServiceWorker.workerRegistrationUpdated", lambda e: regs.update({r["scopeURL"]: r["registrationId"] for r in e["registrations"]}))
    cdp.send("ServiceWorker.enable")
    scope = page.evaluate("new URL('.', location.href).href")
    ok, _ = settled(page, lambda: scope in regs and context.service_workers, bool)
    assert ok, f"the worker at {scope}: {regs}"
    worker = context.service_workers[0]
    told = "caches.open('massimo-notify').then((c) => c.match(scoped('massimo-lang'))).then((r) => (r ? r.text() : ''))"
    settled(page, lambda: worker.evaluate(told), lambda lang: lang == case.lang)  # the worker keeps the language it was told

    def push(minutes, when):
        n = notification(minutes, when)
        cdp.send("ServiceWorker.deliverPushMessage", {"origin": scope.rstrip("/"), "registrationId": regs[scope], "data": json.dumps(n)})
        return (page_text(page, "notify.window_open.title"), page_text(page, "notify.window_open.body", **{"where": "Window (Bath)", "minutes": str(minutes)}))

    want = push(30, "2026-11-09T07:00:00Z")
    toast = page.locator(TOAST)
    toast.wait_for(state="visible")
    assert (toast.locator(".toast-title").inner_text(), toast.locator(".toast-text").inner_text()) == want

    worker.evaluate("""() => {
      self.__shown = [];
      self.clients.matchAll = async () => [];
      self.registration.showNotification = async (title, opts) => { self.__shown.push([title, opts.body, opts.lang, opts.tag]); };
    }""")
    want = push(45, "2026-11-09T07:15:00Z")
    _, shown = settled(page, lambda: worker.evaluate("self.__shown"), bool)
    assert shown == [[want[0], want[1], case.lang, "window_open-0a0102"]], shown
