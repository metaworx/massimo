# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""New batteries in a device's row (AP RefreshBatteries v1.0, Block 4,
D8-A), an item of the row's menu ⋯ since AP Dropdowns v1.3, Block 13: offered while the device's battery level is weak or low and its
flag is off, for a role with configure; it sends {"replaced": true} to
POST …/devices/{rf}/battery and says the answer in the row, and the
badge goes with the level's battery event or the next device list, not
with the answer. The level and the flag come from the page's reads of
the rooms (reads), since the fake Cube does not change its states; the
POST is held and answered by the test, and the route has its Go tests.
The log says new batteries in the level's line and the change line."""
import json

from helpers import (dots_button, isolate_log, named_buttons, safe_route, scroll_width, show_view, stub_me, unhold, wait_held, wait_log_live,
                     wait_until, Device)

BATTERY = "**/api/v1/cubes/*/devices/*/battery"
# The capabilities of an operator, who has configure, and of a role
# without it (/me stubbed).
OPERATOR = ["read", "preferences", "setpoint", "lock", "configure"]
NO_CONFIGURE = ["read", "preferences", "setpoint", "lock"]
STILL_LOW = "device %s still reports its batteries low: wait for its next report"
# The row's New batteries off, turning and aria-busy, as setBusy makes a
# button whose request runs; the row's result line saying a text, in a
# class (ok, bad). Waited for, in one look at each try (Device.shows).
BUSY = "(() => { const b = document.querySelector(%s); return !!b && b.disabled && b.classList.contains('busy') && b.getAttribute('aria-busy') === 'true'; })()"
RESULT = """(([sel, text, cls]) => { const r = document.querySelector(sel);
  return !!r && r.textContent === text && r.classList.contains(cls); })(%s)"""


class Held:
    """The marks of new batteries the page sends, held until the test
    answers them: each one's path and body."""

    def __init__(self, page):
        self.page, self.routes, self.paths, self.bodies = page, [], [], []
        safe_route(page, BATTERY, self.handle)

    def handle(self, route):
        self.paths.append(route.request.url.split("/api/v1/")[-1])
        self.bodies.append(route.request.post_data_json)
        self.routes.append(route)

    def wait(self, n, seconds=5):
        """Waits until n marks have been sent (wait_held)."""
        return wait_held(self.page, self.routes, seconds, n)

    def answer(self, i, status, body):
        self.routes[i].fulfill(status=status, content_type="application/json", body=json.dumps(body))

    def close(self):
        unhold(self.page, BATTERY, self.routes)


def test_new_batteries_offered(page, case, reads):
    """The row's menu ⋯ offers New batteries, its first item and named with
    the device, while its level is weak or low and its flag off; not
    while the flag is on, at ok, nor for a device of a server without
    levels; and only for a role with configure."""
    dev = Device(page, reads)
    dev.told("weak", False)
    dev.open()
    dev.shows(True, "weak, its flag off: New batteries, first item of the row's menu, beside the battery's badge", badge=True, first=True)
    assert dev.button.text_content() == page.evaluate("t('device.newBatteries')"), "its text"
    assert dev.button.get_attribute("aria-label") == page.evaluate("t('device.newBatteriesLabel', {device: %s})" % json.dumps(dev.name)), \
        "named with the device"
    assert dev.button.get_attribute("title") == page.evaluate("t('device.newBatteriesTitle')"), "its tooltip"
    named_buttons(page, "a device row with New batteries")
    assert dots_button(dev.row).is_visible(), "the row's ⋯ is there"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the menu"
    dev.told("weak", True)
    dev.shows(False, "not while the flag is on: the device has not reported its new batteries")
    dev.told("low", True)
    dev.shows(False, "low, the flag on: none")
    dev.told("low", False)
    dev.shows(True, "low, its flag off: New batteries")
    dev.told("ok", False)
    dev.shows(False, "none at ok")
    dev.told(None, True)
    dev.shows(False, "none by the flag alone, on a server without levels")
    dev.told("weak", False)
    try:
        stub_me(page, NO_CONFIGURE)
        assert wait_until(page, "document.body.classList.contains('no-configure')", 5), "no configure"
        dev.shows(False, "not for a role without configure")
        page.unroute("**/api/v1/me")
        stub_me(page, OPERATOR)
        assert wait_until(page, "!document.body.classList.contains('no-configure')", 5), "configure"
        dev.shows(True, "for an operator")
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_new_batteries_sent(page, case, reads, watch):
    """New batteries sends {"replaced": true} to the device's route by
    its serial and turns until the answer, which its line in the row
    says; the badge and the item stay until the level's battery event
    takes them; a 409 says the server's error in the row, in red."""
    dev = Device(page, reads)
    watch.expected.append(("/devices/%s/battery" % (dev.serial or dev.rf), 409))
    held = Held(page)
    try:
        dev.told("weak", False)
        dev.open()
        dev.press()
        assert held.wait(1), "the mark sent"
        assert held.paths == ["cubes/KEQ0000100/devices/%s/battery" % (dev.serial or dev.rf)], f"the device's route: {held.paths}"
        assert held.bodies == [{"replaced": True}], f"its body: {held.bodies}"
        assert wait_until(page, BUSY % json.dumps(dev.selector + " .device-batteries"), 5), \
            "New batteries is off with its spinner while the request runs"
        assert "busy" in (dots_button(dev.row).get_attribute("class") or ""), "and so is ⋯, which turns"
        held.answer(0, 200, {"battery": "ok", "from": "weak", "changed": True})
        done = page.evaluate("t('device.newBatteriesDone')")
        assert wait_until(page, RESULT % json.dumps([dev.selector + " .battery-result", done, "ok"]), 5), "the row says it, in green"
        dev.shows(True, "the badge and the item stay until the level's event", badge=True)
        # The level's battery event on the stream, as the server sends it.
        dev.want = {"level": "ok", "flag": False}
        page.evaluate("""(rf) => state.events.dispatchEvent(new MessageEvent("battery", { data: JSON.stringify({
          kind: "battery", device: rf, source: "device", level: "info", time: new Date().toISOString(),
          summary: { level: "ok", from: "weak", cause: "replaced" } }) }))""", dev.rf)
        dev.shows(False, "the item and the badge go with it", badge=False)

        dev.told("weak", False)
        dev.shows(True, "offered again")
        dev.press()
        assert held.wait(2), "sent again"
        held.answer(1, 409, {"error": STILL_LOW % dev.rf})
        failed = page.evaluate("t('device.newBatteriesFailed', {error: %s})" % json.dumps(STILL_LOW % dev.rf))
        assert wait_until(page, RESULT % json.dumps([dev.selector + " .battery-result", failed, "bad"]), 5), "the 409's error in the row, in red"
        assert wait_until(page, "(() => { const b = document.querySelector(%s); return !!b && !b.disabled; })()"
                          % json.dumps(dev.selector + " .device-batteries"), 5), "the item back"
        dev.shows(True, "the badge as it was", badge=True)
        assert scroll_width(page) <= case.width, "no horizontal scroll with the line"
    finally:
        held.close()


def test_new_batteries_in_the_log(page, case, reads):
    """The log says new batteries: the level's line ends with them and
    who marked them; the request's change line names its action and the
    device, without the body's replaced."""
    show_view(page, "log")
    isolate_log(page, reads)
    wait_log_live(page)
    name = page.evaluate("""() => {
      const d = state.rooms.flatMap((r) => r.devices).find((d) => isThermostat(d) && !d.virtual && d.serial && d.name);
      const by = { name: "anna", display_name: "Anna" };
      const send = (kind, ev) => state.events.dispatchEvent(new MessageEvent(kind, { data: JSON.stringify(Object.assign({ kind,
        time: new Date().toISOString(), level: "info", by }, ev)) }));
      send("change", { source: "config", serial: d.serial, summary: { action: "device.battery", target: "device:" + d.serial,
        set: { replaced: true } } });
      send("battery", { source: "device", device: d.rf_address, serial: d.serial, summary: { level: "ok", from: "low", cause: "replaced" } });
      return d.name;
    }""")
    assert wait_until(page, "document.querySelectorAll('#log-lines .log-line.kind-battery, #log-lines .log-line.kind-change').length >= 2", 5), \
        "the two lines"
    want = page.evaluate("""(name) => [
      t("log.by", { text: t("log.sum.batteryReplaced", { level: t("log.battery.ok"), from: t("log.batteryBefore.low") }), name: "Anna" }),
      t("log.by", { text: t("log.sum.change", { action: t("log.action.device.battery"), target: name }), name: "Anna" })]""", name)
    got = [page.locator("#log-lines .log-line.kind-battery .log-text").first.inner_text(),
           page.locator("#log-lines .log-line.kind-change .log-text").first.inner_text()]
    assert got == want, f"the lines {got}, want {want}"
    if case.lang == "en":
        assert want[0] == "Batteries ok (new batteries, before: low), by Anna", want[0]
    show_view(page, "tiles")
