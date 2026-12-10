# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The phone's signature on a server's page in the app (AP MobileApp v1.7,
Block 22; the bridge's version 8, docs/app.md): the page asks the bridge's
proof() once per 30-second window and adds X-Massimo-Key-Proof, with a
fresh t and d of its own, beside its bearer, through apiRequest and
apiRaw, the stream's ticket included; a 401 clock_off is answered by the
page asking proof(true), so that the app learns the server's clock itself,
and the request sent once more, a second one thrown, the session kept; a
bridge that fails (a locked phone) fails the request here, never sent
unsigned; a login not bound (proof() answering null) and a bridge without
proof() send none.

The fake bridge (fake_bridge.js) answers proof() from its configuration,
and the page's requests are the suite's real server's, which reads a
header of a token not bound as none, so that nothing here depends on a
signature being good. The console is not watched: the requests without a
token are refused on purpose, as in test_login.py."""
import json
import re
import time

from helpers import bridge_calls, own_page, safe_route, wait_rooms

STATUS = {"can": True, "user": "", "ask": "start", "plain": False}
HEADER = "x-massimo-key-proof"
FORM = re.compile(r"^t=(\d+), d=(-?\d+), w=(\d+), s=(\S+)$")
DATE = "Wed, 09 Dec 2026 12:00:00 GMT"
SIGNED = "c2lnbmF0dXJl"


def with_proof(new_context, guard, watch, proofs):
    page = own_page(new_context, guard, watch, app={"status": STATUS}, more={"proofs": proofs}, fresh_preferences=True)
    seen = []
    page.on("request", lambda r: seen.append((r.method, r.url, r.headers.get(HEADER))) if "/api/v1/" in r.url else None)
    page.reload()
    wait_rooms(page)
    return page, seen


def test_the_page_adds_the_phones_signature_to_every_request(new_context, case, watch, guard):
    """Every request of the page's own session carries the header, t and d
    made by the page from the bridge's offset, w and s as the bridge gave
    them; the bridge is asked once for the window, not per request; the
    stream's ticket and a raw request (apiRaw, a backup's) go with it."""
    page, seen = with_proof(new_context, guard, watch, [{"w": "now", "s": SIGNED, "off": 0}])
    # the event stream opens by its ticket alone, since an EventSource sends no header: the ticket's request carries it
    authed = [h for (_, url, h) in seen if "/api/v1/" in url and not url.endswith("/healthz") and "ticket=" not in url]
    assert authed and all(authed), f"every request of the session carries the header: {seen}"
    for h in authed:
        m = FORM.match(h)
        assert m, f"the header's form: {h!r}"
        assert abs(int(m.group(1)) - time.time()) < 90, "t is the server's time by the bridge's offset, made fresh"
        assert m.group(2) == "0", "d: the phone's clock less the server's, 0 for an offset of 0"
        assert m.group(4) == SIGNED, "the bridge's signature"
    asked = bridge_calls(page, "proof")
    assert 1 <= len(asked) <= 2 and all(c[1] is not True for c in asked), f"one window, one proof, never a resync: {asked}"
    # the stream's ticket and the raw request
    seen.clear()
    page.evaluate("() => api('POST', 'api/v1/cubes/none/events/ticket').catch(() => 0)")
    page.evaluate("() => apiRaw('GET', 'api/v1/me').catch(() => 0)")
    got = {url.rsplit("/api/v1/", 1)[1]: h for (_, url, h) in seen}
    assert got.get("cubes/none/events/ticket") and got.get("me"), f"the ticket's and apiRaw's requests carry the header: {got}"


def test_the_ts_are_fresh_in_a_kept_window(new_context, case, watch, guard):
    """One signature serves its whole window: a second request in it asks the
    bridge for nothing, and carries its own t; the page's clock is held in
    the middle of a window, so that no boundary falls between the two."""
    page, seen = with_proof(new_context, guard, watch, [{"w": "now", "s": SIGNED, "off": 0}])
    before = len(bridge_calls(page, "proof"))
    t1, t2 = page.evaluate("""() => {
        const w = keyProofWindow(Math.floor(Date.now() / 1000));
        let cur = (w * 30 + 45) * 1000; // 15 s into the window w
        const real = Date.now;
        Date.now = () => cur;
        try {
            keyProof = { w, s: "c2lnbmF0dXJl", off: 0 };
            const a = keyProofNow();
            cur += 1000;
            return [a, keyProofNow()];
        } finally {
            Date.now = real;
        }
    }""")
    m1, m2 = FORM.match(t1), FORM.match(t2)
    assert m1 and m2, (t1, t2)
    assert int(m2.group(1)) == int(m1.group(1)) + 1, "t made fresh for each request"
    assert m1.group(3) == m2.group(3) and m1.group(4) == m2.group(4), "the window's signature kept"
    assert len(bridge_calls(page, "proof")) == before, "the bridge not asked again within the window"


def test_a_login_not_bound_and_a_bridge_without_proof_send_none(new_context, case, watch, guard):
    """proof() answering null (a login not bound) adds no header, and the
    page asks the bridge no second time within half a minute; a bridge
    without proof() (an app before version 8) adds none either."""
    page, seen = with_proof(new_context, guard, watch, [None])
    authed = [h for (_, url, h) in seen if "/api/v1/" in url]
    assert authed and not any(authed), f"no header for a login not bound: {seen}"
    assert len(bridge_calls(page, "proof")) == 1, "asked once: not bound is kept for a while"
    page = own_page(new_context, guard, watch, app={"status": STATUS}, fresh_preferences=True)
    page.on("request", lambda r: seen.append((r.method, r.url, r.headers.get(HEADER))))
    seen.clear()
    page.reload()
    wait_rooms(page)
    assert seen and not any(h for (_, _, h) in seen), "a bridge without proof(): no header"


def test_a_clock_off_asks_the_app_to_learn_the_clock_and_sends_once_more(new_context, case, watch, guard):
    """A 401 clock_off of a request that carried the header has the page ask
    proof(true), so that the app learns the server's clock itself, never
    from the page, and the request goes once more with the signature the
    bridge then gives; the session is kept; a second clock_off is the
    request's error, with no third request."""
    page, seen = with_proof(new_context, guard, watch, [{"w": "now", "s": SIGNED, "off": 0}])
    token = page.evaluate("() => state.token")
    page.evaluate("""() => {
        const answers = [{w: window_now_(), s: "Zmlyc3Q", off: 0}, {w: window_now_(), s: "c2Vjb25k", off: 0}];
        window.massimo.proof = (resync) => { window.__fakeBridge.calls.push(["proof", resync === true]); return Promise.resolve(answers.length > 1 ? answers.shift() : answers[0]); };
        function window_now_() { return Math.floor((Date.now() / 1000 - 30) / 30); }
        keyProof = null;
    }""")
    sent = []
    page.on("request", lambda r: sent.append(r.headers.get(HEADER)) if r.url.endswith("/api/v1/me") else None)
    off = {"left": 1}

    def handler(route):
        if off["left"] > 0 and route.request.headers.get(HEADER):
            off["left"] -= 1
            route.fulfill(status=401, headers={"Date": DATE}, content_type="application/json",
                          body=json.dumps({"error": "off", "code": "clock_off", "params": {"offset": 90}}))
        else:
            route.continue_()

    safe_route(page, "**/api/v1/me", handler)
    got = page.evaluate("() => api('GET', 'api/v1/me').then((d) => d && d.mode || 'ok', (e) => 'error ' + e.status)")
    assert got != "error 401", "the request went through once more"
    proofs = bridge_calls(page, "proof")
    assert proofs[-1] == ["proof", True], f"the page asked the app to learn the clock, giving it nothing: {proofs}"
    assert len(sent) == 2 and sent[0] != sent[1], f"sent once more with the other signature: {sent}"
    assert sent[0].endswith("s=Zmlyc3Q") and sent[1].endswith("s=c2Vjb25k"), sent

    # a second clock_off: the request's error, no third request, the session kept
    sent.clear()
    off["left"] = 5
    page.evaluate("() => { keyProof = null; }")
    got = page.evaluate("() => api('GET', 'api/v1/me').then(() => 'ok', (e) => 'error ' + e.status + ' ' + e.code)")
    assert got == "error 401 clock_off", f"the second clock_off is the error: {got}"
    assert len(sent) == 2, f"sent once more only: {sent}"
    assert page.evaluate("() => state.token") == token, "the session is kept"
    assert ["setToken", None] not in bridge_calls(page, "setToken"), "and not forgotten at the app"

    # the same through apiRaw
    sent.clear()
    off["left"] = 5
    page.evaluate("() => { keyProof = null; }")
    got = page.evaluate("() => apiRaw('GET', 'api/v1/me').then(() => 'ok', (e) => 'error ' + e.status + ' ' + e.code)")
    assert got == "error 401 clock_off", f"apiRaw: the second clock_off is the error: {got}"
    assert len(sent) == 2, f"apiRaw sent once more only: {sent}"
    assert page.evaluate("() => state.token") == token, "the session is kept"
    assert ["setToken", None] not in bridge_calls(page, "setToken"), "and not forgotten at the app"


# the page's clock held 15 s into a 30-second slot of the server's time (t = 30 * slot + 15), so that no window's end
# falls inside a test: Date.now is given back by release
HOLD = """() => {
    window.__realNow = Date.now;
    const slot = Math.floor(window.__realNow() / 30000);
    window.__slot = slot;
    Date.now = () => (slot * 30 + 15) * 1000;
    return slot;
}"""
RELEASE = "() => { Date.now = window.__realNow; }"


def test_a_bridge_that_fails_fails_the_request_here_never_unsigned(new_context, case, watch, guard):
    """A phone locked, the app's proof() rejecting: the request is not sent
    (no 401 to sign the page out, no refusal on the key's row), the session
    is kept, the error is the app's own plain notice naming the server and
    the server's sign shows it, not a dead server's; the request goes again
    once the bridge signs; a window that passed while the proof was made is
    asked again once."""
    page, seen = with_proof(new_context, guard, watch, [{"w": "now", "s": SIGNED, "off": 0}])
    token = page.evaluate("() => state.token")
    slot = page.evaluate(HOLD)
    try:
        page.evaluate("() => { keyProof = null; window.massimo.proof = () => Promise.reject(new Error('locked')); }")
        seen.clear()
        got = page.evaluate("() => api('GET', 'api/v1/me').then(() => 'ok', (e) => ({ failed: e.keyProofFailed === true, status: e.status, text: e.message }))")
        assert isinstance(got, dict) and got["failed"] and got["status"] is None, f"the app's own failure, no status: {got}"
        assert page.evaluate("() => location.host") in got["text"], f"the notice names the server: {got}"
        assert not [x for x in seen if x[1].endswith("/api/v1/me")], f"nothing was sent: {seen}"
        assert page.evaluate("() => state.token") == token and ["setToken", None] not in bridge_calls(page, "setToken"), "the session is kept"

        # unlocked: a window past on the first answer, asked again once
        page.evaluate("""(slot) => {
            const w = slot - 1;
            const answers = [{w: w - 5, s: "c3RhbGU", off: 0}, {w, s: "ZnJlc2g", off: 0}];
            window.massimo.proof = () => { window.__fakeBridge.calls.push(["proof", "second"]); return Promise.resolve(answers.shift()); };
            keyProof = null;
        }""", slot)
        seen.clear()
        got = page.evaluate("() => api('GET', 'api/v1/me').then(() => 'ok', (e) => 'failed ' + e.message)")
        assert got == "ok", got
        sent = [h for (_, url, h) in seen if url.endswith("/api/v1/me")]
        assert len(sent) == 1 and sent[0].endswith("s=ZnJlc2g"), f"the second proof signed it: {sent}"
    finally:
        page.evaluate(RELEASE)


# hide sends the request of a page that hides and says whether it went out: whether apiRequest called fetch, since a
# request not sent and the delete's 204 both give null
HIDE = """() => {
    const real = window.fetch;
    let went = false;
    window.fetch = (...args) => { went = true; return real.apply(window, args); };
    const said = () => went ? 'sent' : 'not sent';
    return apiRequest('DELETE', 'api/v1/me/password-mark', undefined, { keepalive: true }).then(said, said).finally(() => { window.fetch = real; });
}"""


def hide(page):
    return page.evaluate(HIDE)


def test_the_hide_keepalive_goes_signed_and_is_never_dropped_for_a_login_not_bound(new_context, case, watch, guard):
    """The request sent as the page hides (the password mark's delete, the
    preferences) is never dropped for a login not bound, however long ago
    the bridge said "not bound"; for a bound login it goes with the newest
    proof the server still takes, a few seconds into a new window with the
    one before's, and not at all with one past that (the server takes the
    windows of its time two back from the current, KeyLife D38-A)."""
    page, seen = with_proof(new_context, guard, watch, [None])
    assert page.evaluate("() => !!keyProof && !!keyProof.none"), "answered not bound"
    page.evaluate("() => { keyProof.none = Date.now() - 1; }")  # the answer has lapsed: only when to ask again
    seen.clear()
    assert hide(page) == "sent"
    assert [h for (m, url, h) in seen if m == "DELETE"] == [None], f"sent, unsigned: {seen}"

    page, seen = with_proof(new_context, guard, watch, [{"w": "now", "s": SIGNED, "off": 0}])
    slot = page.evaluate(HOLD)
    try:
        # the proof of the slot before, as a few seconds into this slot it is: sent with it
        page.evaluate("(slot) => { Date.now = () => (slot * 30 + 2) * 1000; keyProof = { w: slot - 2, s: 'cHJldg', off: 0 }; }", slot)
        seen.clear()
        assert hide(page) == "sent"
        got = [h for (m, url, h) in seen if m == "DELETE"]
        assert len(got) == 1 and got[0] and got[0].endswith("s=cHJldg") and f"w={slot - 2}," in got[0], f"signed with the previous window's proof: {got}"
        # one more window back: the server would refuse it, and it is not sent
        page.evaluate("(slot) => { keyProof = { w: slot - 3, s: 'b2xk', off: 0 }; }", slot)
        seen.clear()
        assert hide(page) == "not sent"
        assert not [x for x in seen if x[0] == "DELETE"], seen
    finally:
        page.evaluate(RELEASE)
