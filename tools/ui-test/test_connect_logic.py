# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The connect page's logic, ui/src/connect/ (docs/app.md), held by cases that
say what each of its functions answers to what it is given (AP AppPages
v2.1, Block 23, D34-D). The plain script that held them was moved into the
typed modules, section by section; these cases passed against the script and,
unchanged, against the modules after each move, so that a move that changes
what a rule decides fails a named row.

A table is a function's rows: its arguments, the fields of `conn` it reads,
and the answer expected, as JSON; a table is evaluated in the page in one
call, and each row compared by itself, so that a failure names its function
and its row. A function that throws is a row too (Throws). The answers are
what the page does today, its quirks included (characterization): a row
that records one that looks like a defect says so in its comment, and no
row says what the page should do.

Only the functions that touch neither the page (document, `$(`, the
elements, the templates, MassimoParts) nor the bridge (`conn.bridge`, `back`,
`theBridge`) are here, but for versionNote, whose rows set `conn.bridge` to
the app's version it reads; AP ServerTrust's rules lead them (AppPages' plan,
"AP ServerTrust's rules, moved unedited"). A function is called by its bare
name, and `conn` is written by whole fields: the functions are window
properties, which the modules put there for the tests (the entry's header
names them), and `conn` is one, as they were a classic script's globals
before Block 23. A row that sets a field of `conn` has it back after
the row (the page's own start has settled by then, see ready).

No wait is needed for the answers: every function here returns at once (the
async moveableLan only on the rows that end before its probe). The page is
ready once its start has read the list (conn.listed), which the one wait
below, wait_until, polls for; the bridge, fake_bridge.js, holds no server."""
import pytest

from conftest import URL
from helpers import own_page, wait_until

# No row depends on the width: the two cases the kit runs a file in whose pages do not differ by it (test_parts_guard.py,
# docs/ui-testing.md), one a width and a language each; in the other two the file is deselected at collection.
pytestmark = pytest.mark.cases("1100-en", "390-de")

LAN = "http://192.168.1.10:8099/"
LAN2 = "http://192.168.1.11:8099/"
LAN_TLS = "https://192.168.1.10:8443/"
REMOTE = "https://home.example.net/"
OLD = "https://old.example.invalid/"
PUBLIC_PLAIN = "http://203.0.113.5/"
NODE = "11111111-1111-4111-8111-111111111111"
NODE2 = "22222222-2222-4222-8222-222222222222"
FP = "SHA256:" + ":".join(["A1"] * 32)
CA_KEY = "SHA256:" + "A" * 43 + "="
CA_KEY2 = "SHA256:" + "B" * 43 + "="


class Throws(str):
    """A row's answer: the function throws, an error of this name."""


def row(label, args=(), want=None, **conn):
    """One row: its label, the arguments, the answer expected and the fields
    of conn it sets (each written whole, and put back after the row)."""
    return {"label": label, "args": list(args), "want": want, "conn": conn}


def saved(**kw):
    """A server as the app keeps it (ui/src/connect/, `conn.servers`)."""
    return {"id": "s1", "name": "Home", "node": NODE, "lan": LAN, "remote": REMOTE, **kw}


# Runs one table: the rows in turn, each with its fields of conn set whole
# and put back, the call's answer made JSON (undefined as null), a throw as
# its error's name.
RUN = """async (call, rows) => {
  const out = [];
  for (const r of rows) {
    const kept = {};
    for (const k of Object.keys(r.conn)) { kept[k] = conn[k]; conn[k] = r.conn[k]; }
    try {
      const v = await call(r.args);
      out.push({ value: v === undefined ? null : JSON.parse(JSON.stringify(v)) });
    } catch (e) {
      out.push({ threw: e && e.name ? e.name : String(e) });
    } finally {
      for (const k of Object.keys(kept)) conn[k] = kept[k];
    }
  }
  return out;
}"""


def run_tables(page, tables):
    """Evaluates every table, each as (the call as JS over `a`, the
    arguments' array, rows), in one page.evaluate, and fails with each row
    that did not answer as expected, by its function's name and its label."""
    source = "async (tables) => {\n  const run = " + RUN + ";\n  const got = {};\n"
    for name, (call, _) in tables.items():
        source += f"  got[{name!r}] = await run((a) => {call}, tables[{name!r}]);\n"
    source += "  return got;\n}"
    answers = page.evaluate(source, {name: rows for name, (_, rows) in tables.items()})
    problems = []
    for name, (_, rows) in tables.items():
        assert len(answers[name]) == len(rows), f"{name}: {len(answers[name])} answers for {len(rows)} rows"
        for r, got in zip(rows, answers[name]):
            want = {"threw": str(r["want"])} if isinstance(r["want"], Throws) else {"value": r["want"]}
            if got != want:
                problems.append(f"{name}[{r['label']}]: got {got}, expected {want}")
    assert not problems, f"{len(problems)} row(s) answered otherwise:\n" + "\n".join(problems)


# rowMenuState of a[0] with a sign-out of it running: conn.signingOut is a Map, which a row cannot set as JSON
SIGNING_OUT = "(() => { conn.signingOut.set(a[0].id, Promise.resolve()); try { return rowMenuState(a[0]); } finally { conn.signingOut.delete(a[0].id); } })()"


def ready_page(new_context, guard, watch):
    """The connect page on a bridge with no server, its start done."""
    page = own_page(new_context, guard, watch, bridge={"servers": []})
    # a console error is a problem the guard fails the test with, as test_connect.py's pages do (the kit's own page has none)
    page.on("console", lambda m: watch.problems.append(f"console: {m.text}") if m.type == "error" else None)
    page.goto(URL + "ui/connect.html")
    page.locator("#servers").wait_for(state="attached")
    assert wait_until(page, "conn.listed === true", 10), "the page has read the list"
    return page


# ---- AP ServerTrust's rules ------------------------------------------------

def test_connect_logic_trust_addresses(new_context, case, watch, guard):
    """plainOutside, plainHTTP and hasCA (AP ServerTrust, D26-A, D27-A,
    D3-A): which addresses are plain, which of those are outside the home
    network, and which server has shown a CA."""
    page = ready_page(new_context, guard, watch)
    run_tables(page, {
        "plainOutside": ("plainOutside(...a)", [
            row("plain, public name", ["http://example.invalid/"], True),
            row("plain, public IPv4", [PUBLIC_PLAIN], True),
            row("plain, home address", [LAN], False),
            row("plain, 10/8", ["http://10.0.0.5/"], False),
            row("plain, 172.16/12 first", ["http://172.16.0.1/"], False),
            row("plain, just outside 172.16/12", ["http://172.32.0.1/"], True),
            row("plain, name without a dot", ["http://nas/"], False),
            row("plain, localhost", ["http://localhost:8099/"], False),
            row("plain, .local name", ["http://nas.local/"], False),
            row("plain, public IPv6", ["http://[2001:db8::1]/"], True),
            row("plain, unique-local IPv6", ["http://[fd00::1]/"], False),
            row("https, public", ["https://example.invalid/"], False),
            row("https, home", [LAN_TLS], False),
            row("scheme in capitals", ["HTTP://EXAMPLE.INVALID"], True),
            row("another scheme", ["ftp://example.invalid/"], False),
            row("not an address", ["not a url"], False),
            row("empty", [""], False),
            row("null", [None], False),
        ]),
        "plainHTTP": ("plainHTTP(...a)", [
            row("plain, home", [LAN], True),
            row("plain, public", ["http://example.invalid/"], True),
            row("https, home", [LAN_TLS], False),
            row("https, public", [REMOTE], False),
            row("https in capitals", ["HTTPS://EXAMPLE.INVALID"], False),
            row("another scheme counts as plain", ["ftp://example.invalid/"], True),  # not "http:" but not "https:" either
            row("websocket scheme counts as plain", ["wss://example.invalid/"], True),
            row("unreadable counts as plain", ["not a url"], True),
            row("empty counts as plain", [""], True),
            row("null counts as plain", [None], True),
            row("no scheme counts as plain", ["//example.invalid/"], True),
        ]),
        "hasCA": ("hasCA(...a)", [
            row("a pinned CA", [{"ca_fingerprint": CA_KEY}], True),
            row("a learned CA", [{"ca_learned": True}], True),
            row("both", [{"ca_fingerprint": CA_KEY, "ca_learned": True}], True),
            row("learned false", [{"ca_learned": False}], False),
            row("an empty fingerprint", [{"ca_fingerprint": ""}], False),
            row("a certificate pin only", [{"fp": FP}], False),
            row("a truthy learned flag counts", [{"ca_learned": 1}], True),  # any truthy value, not only true
            row("a string learned flag counts", [{"ca_learned": "no"}], True),  # "no" is truthy too
            row("an empty record", [{}], False),
            row("null", [None], False),
            row("empty string", [""], False),
        ]),
    })


def answer(url, **kw):
    """A probe's answer from the bridge (docs/app.md, "A probe result")
    that came: ok, with the server's node."""
    return {"url": url, "ok": True, "node": NODE, **kw}


def state(name, url, **kw):
    """probeState's answer for a server that answered at url."""
    return {"state": name, "url": url, "send": url, "cert": None, "bind": False, "version": "", "reveal": False, "appMin": 0, "features": {}, "maintenance": False, **kw}


def test_connect_logic_trust_probe(new_context, case, watch, guard):
    """probeState (AP ServerTrust, D3-A; AP MobileApp, D164-C): what a
    server's probe found, and the plain answer a server with a CA drops."""
    page = ready_page(new_context, guard, watch)
    pinned = saved(ca_fingerprint=CA_KEY)
    learned = saved(ca_learned=True)
    plain_cert = {"url": LAN, "ok": False, "trusted": False, "fingerprint": FP}
    # asked, the third argument, is the addresses probed: the server's two where a row gives none (probeServer)
    run_tables(page, {"probeState": ("probeState(a[0], a[1], a[2] || [a[0]?.lan, a[0]?.remote].filter(Boolean))", [
        row("the LAN address answers", [saved(), [answer(LAN, version="1.2.3")]], state("lan", LAN, version="1.2.3")),
        row("the remote address answers", [saved(), [answer(REMOTE)]], state("remote", REMOTE)),
        row("the first answer in the list wins, not the LAN's", [saved(), [answer(REMOTE), answer(LAN)]], state("remote", REMOTE)),
        row("a LAN answer first", [saved(), [answer(LAN), answer(REMOTE)]], state("lan", LAN)),
        # AP ServerTrust, D45-A: a result at an address the page did not ask is one of the box's in the home network
        row("an answer at an address not asked is the LAN's", [saved(), [answer("https://other.example.invalid/")]], state("lan", "https://other.example.invalid/")),
        row("an asked address that is not the LAN's is remote", [saved(), [answer("https://other.example.invalid/")], ["https://other.example.invalid/"]], state("remote", "https://other.example.invalid/")),
        row("a server without a node takes any answer", [saved(node=""), [answer(LAN, node=NODE2)]], state("lan", LAN)),
        row("a redirect's target is opened and sent to, the state by the address asked", [saved(), [answer(LAN, moved_to=REMOTE)]], state("lan", REMOTE)),
        row("the certificate of an answer", [saved(), [answer(REMOTE, fingerprint=FP, self_signed=True, subject="home", issuer="home")]],
            state("remote", REMOTE, cert={"fingerprint": FP, "self_signed": True, "subject": "home", "issuer": "home", "names": [], "not_before": "", "not_after": "",
                                           "ca": "", "ca_names": [], "ca_excluded": []})),
        row("key_proof true binds", [saved(), [answer(LAN, key_proof=True)]], state("lan", LAN, bind=True)),
        row("key_proof as text does not", [saved(), [answer(LAN, key_proof="true")]], state("lan", LAN)),
        row("password_reveal true", [saved(), [answer(LAN, password_reveal=True)]], state("lan", LAN, reveal=True)),
        row("the version as text", [saved(), [answer(LAN, version=5)]], state("lan", LAN, version="5")),
        row("a null version is empty", [saved(), [answer(LAN, version=None)]], state("lan", LAN)),
        row("app_min a whole number above 0", [saved(), [answer(LAN, app_min=5)]], state("lan", LAN, appMin=5)),
        row("app_min as text is none", [saved(), [answer(LAN, app_min="5")]], state("lan", LAN)),
        row("app_min 0 is none", [saved(), [answer(LAN, app_min=0)]], state("lan", LAN)),
        row("app_min negative is none", [saved(), [answer(LAN, app_min=-1)]], state("lan", LAN)),
        row("app_min fractional is none", [saved(), [answer(LAN, app_min=2.5)]], state("lan", LAN)),
        row("features as sent", [saved(), [answer(LAN, features={"a": 1})]], state("lan", LAN, features={"a": 1})),
        row("features null is empty", [saved(), [answer(LAN, features=None)]], state("lan", LAN)),
        row("features as text is empty", [saved(), [answer(LAN, features="x")]], state("lan", LAN)),
        row("features as a list are kept", [saved(), [answer(LAN, features=[])]], state("lan", LAN, features=[])),  # an array is an object to typeof
        row("maintenance true", [saved(), [answer(LAN, maintenance=True)]], state("lan", LAN, maintenance=True)),
        row("maintenance as text is not", [saved(), [answer(LAN, maintenance="true")]], state("lan", LAN)),
        # a certificate that is not the one trusted
        row("a changed certificate", [saved(), [{"url": REMOTE, "ok": False, "trusted": False, "fingerprint": FP}]],
            {"state": "cert", "url": REMOTE, "fingerprint": FP, "ca": "", "from": ""}),
        row("a changed certificate with a CA of the answer", [saved(), [{"url": REMOTE, "trusted": False, "fingerprint": FP, "ca": CA_KEY2}]],
            {"state": "cert", "url": REMOTE, "fingerprint": FP, "ca": CA_KEY2, "from": ""}),
        row("a changed certificate behind a redirect names where it came from", [saved(), [{"url": OLD, "moved_to": REMOTE, "trusted": False, "fingerprint": FP}]],
            {"state": "cert", "url": REMOTE, "fingerprint": FP, "ca": "", "from": OLD}),
        row("an untrusted answer without a fingerprint is no certificate", [saved(), [{"url": REMOTE, "ok": False, "trusted": False}]], {"state": "offline", "error": ""}),
        row("a trusted certificate that failed is only an error", [saved(), [{"url": REMOTE, "trusted": True, "fingerprint": FP, "error": "x"}]], {"state": "offline", "error": "x"}),
        row("an answer wins over a certificate", [saved(), [{"url": REMOTE, "trusted": False, "fingerprint": FP}, answer(LAN)]], state("lan", LAN)),
        # another server answers
        row("another node answers", [saved(), [answer(LAN, node=NODE2, version="2.0")]], {"state": "other", "url": LAN, "node": NODE2, "version": "2.0"}),
        row("another node's answer without a version", [saved(), [answer(LAN, node=NODE2)]], {"state": "other", "url": LAN, "node": NODE2, "version": ""}),
        row("a certificate wins over another server", [saved(), [answer(LAN, node=NODE2), {"url": REMOTE, "trusted": False, "fingerprint": FP}]],
            {"state": "cert", "url": REMOTE, "fingerprint": FP, "ca": "", "from": ""}),
        row("an answer without a node is none", [saved(), [{"url": LAN, "ok": True}]], {"state": "offline", "error": ""}),
        row("an answer with an empty node is none", [saved(), [{"url": LAN, "ok": True, "node": ""}]], {"state": "offline", "error": ""}),
        # nothing
        row("no probe", [saved(), []], {"state": "offline", "error": ""}),
        row("a failed probe's error", [saved(), [{"url": LAN, "ok": False, "error": "connection refused"}]], {"state": "offline", "error": "connection refused"}),
        row("the first error is said", [saved(), [{"ok": False, "error": "a"}, {"ok": False, "error": "b"}]], {"state": "offline", "error": "a"}),
        row("an entry that is null", [saved(), [None]], {"state": "offline", "error": ""}),
        row("no server and no answer", [None, []], {"state": "offline", "error": ""}),
        row("no server and an answer throws", [None, [answer(LAN)]], Throws("TypeError")),  # a server null is not read until an answer is
        row("probed null throws", [saved(), None], Throws("TypeError")),
        # a server with a CA is never reached over plain HTTP (AP ServerTrust, D3-A)
        row("a pinned CA drops a plain answer", [pinned, [answer(LAN)]], {"state": "offline", "error": ""}),
        row("a learned CA drops a plain answer", [learned, [answer(LAN)]], {"state": "offline", "error": ""}),
        row("a CA keeps an https answer", [pinned, [answer(REMOTE)]], state("remote", REMOTE)),
        row("a CA drops the plain answer and takes the https one after it", [pinned, [answer(LAN), answer(REMOTE)]], state("remote", REMOTE)),
        row("a CA keeps a plain address that was redirected to https", [pinned, [answer(LAN, moved_to=REMOTE)]], state("lan", REMOTE)),
        row("a CA drops an https address that was redirected to plain", [pinned, [answer(REMOTE, moved_to=LAN)]], {"state": "offline", "error": ""}),
        row("a CA drops another server's plain answer too", [pinned, [answer(LAN, node=NODE2)]], {"state": "offline", "error": ""}),
        row("a CA does not drop a failed plain probe: its error is said", [pinned, [{"url": LAN, "ok": False, "error": "refused"}]], {"state": "offline", "error": "refused"}),
        row("a CA does not drop a plain certificate answer", [pinned, [plain_cert]],  # an untrusted plain answer with a fingerprint: shown as a certificate
            {"state": "cert", "url": LAN, "fingerprint": FP, "ca": "", "from": ""}),
        row("no CA keeps the plain answer", [saved(), [answer(LAN)]], state("lan", LAN)),
        row("a certificate pin is no CA", [saved(fp=FP), [answer(LAN)]], state("lan", LAN)),
    ])})


def test_connect_logic_trust_rows(new_context, case, watch, guard):
    """rowMenuState, caNotGoneOn, firstPage and the bridge-free rows of
    moveableLan (AP ServerTrust, D26-A, D27-A, D39-D, D40-A, D3-A)."""
    page = ready_page(new_context, guard, watch)
    other = {"en": "other than the one this app trusts", "de": "andere Zertifizierungsstelle als die"}[case.lang]
    learned = {"en": "not proven to be the server's", "de": "nicht als das des Servers bewiesen"}[case.lang]
    probe = lambda url: {"s1": {"state": "lan", "url": url}}  # noqa: E731
    plain, tls = probe(LAN), probe(LAN_TLS)
    menu = lambda **kw: {"as": False, "user": "", "how": "", "signOut": False, "forget": False, "capabilities": None, "maintenance": False, **kw}  # noqa: E731
    run_tables(page, {
        "rowMenuState while a sign-out runs": (SIGNING_OUT, [
            row("its own: no Sign out, the rest as it was", [{"id": "s1", "session": "alice", "login": "alice"}], menu(**{"as": True, "user": "alice", "forget": True})),
        ]),
        "rowMenuState": ("rowMenuState(...a)", [
            row("nothing kept", [{"id": "s1"}], menu()),
            row("a session, the rule open, https: the person's own", [{"id": "s1", "session": "alice", "opening": "open"}], menu(**{"as": True, "user": "alice", "how": "person", "signOut": True}), probes=tls),
            row("a login, the rule open, https: the key", [{"id": "s1", "login": "alice", "opening": "open"}], menu(**{"as": True, "user": "alice", "how": "key", "forget": True}), probes=tls),
            row("a session and a login: the session's user, the key", [{"id": "s1", "session": "alice", "login": "bob", "opening": "open"}],
                menu(**{"as": True, "user": "alice", "how": "key", "signOut": True, "forget": True}), probes=tls),
            row("the rule ask asks for the fingerprint", [{"id": "s1", "login": "alice", "opening": "ask"}], menu(**{"as": True, "user": "alice", "how": "fingerprint", "forget": True}), probes=tls),
            row("the rule ask over plain HTTP too", [{"id": "s1", "login": "alice", "opening": "ask"}], menu(**{"as": True, "user": "alice", "how": "fingerprint", "forget": True}), probes=plain),
            row("the rule login, https, asks", [{"id": "s1", "login": "alice", "opening": "login"}], menu(**{"as": True, "user": "alice", "how": "fingerprint", "forget": True}), probes=tls),
            row("the rule login over plain HTTP opens the card with no prompt", [{"id": "s1", "login": "alice", "opening": "login"}], menu(**{"as": True, "user": "alice", "forget": True}), probes=plain),
            row("the rule trade, https, asks", [{"id": "s1", "session": "alice", "opening": "trade"}], menu(**{"as": True, "user": "alice", "how": "fingerprint", "signOut": True}), probes=tls),
            row("the rule trade over plain HTTP opens at once with the session held", [{"id": "s1", "session": "alice", "opening": "trade"}],
                menu(**{"as": True, "user": "alice", "how": "person", "signOut": True}), probes=plain),
            row("the rule trade over plain HTTP, a login kept: the key", [{"id": "s1", "session": "alice", "login": "alice", "opening": "trade"}],
                menu(**{"as": True, "user": "alice", "how": "key", "signOut": True, "forget": True}), probes=plain),
            row("no rule from an app before contract 10", [{"id": "s1", "login": "alice"}], menu(**{"as": True, "user": "alice", "forget": True}), probes=tls),
            row("an unknown rule asks", [{"id": "s1", "login": "alice", "opening": "later"}], menu(**{"as": True, "user": "alice", "how": "fingerprint", "forget": True}), probes=tls),  # anything but open is a question
            row("no user, no icon", [{"id": "s1", "opening": "ask"}], menu(), probes=tls),
            row("no probe: not plain", [{"id": "s1", "login": "alice", "opening": "login"}], menu(**{"as": True, "user": "alice", "how": "fingerprint", "forget": True})),
            row("a probe still running has no address: not plain", [{"id": "s1", "login": "alice", "opening": "login"}], menu(**{"as": True, "user": "alice", "how": "fingerprint", "forget": True}),
                probes={"s1": {"state": "probing"}}),
            row("capabilities of a session checked", [{"id": "s1", "session": "alice", "opening": "open", "capabilities": ["log", "cube"]}],
                menu(**{"as": True, "user": "alice", "how": "person", "signOut": True, "capabilities": ["log", "cube"]}), probes=tls),
            row("capabilities with no session are none", [{"id": "s1", "login": "alice", "opening": "open", "capabilities": ["log"]}],
                menu(**{"as": True, "user": "alice", "how": "key", "forget": True}), probes=tls),
            row("capabilities that are no list are none", [{"id": "s1", "session": "alice", "opening": "open", "capabilities": "log"}],
                menu(**{"as": True, "user": "alice", "how": "person", "signOut": True}), probes=tls),
            row("an empty list of capabilities is kept", [{"id": "s1", "session": "alice", "opening": "open", "capabilities": []}],
                menu(**{"as": True, "user": "alice", "how": "person", "signOut": True, "capabilities": []}), probes=tls),
            # AP AppPages v2.2, Block 32, D44-A: no Sign out while Sign out of all runs (a sign-out of the one server: the row below)
            row("in maintenance mode", [{"id": "s1", "login": "alice", "opening": "open"}], menu(**{"as": True, "user": "alice", "how": "key", "forget": True, "maintenance": True}),
                probes={"s1": {"state": "lan", "url": LAN_TLS, "maintenance": True}}),
            row("a probe still running keeps the maintenance last found", [{"id": "s1"}], menu(maintenance=True),
                probes={"s1": {"state": "probing", "last": {"state": "lan", "url": LAN_TLS, "maintenance": True}}}),
            row("Sign out of all runs: no Sign out", [{"id": "s1", "session": "alice", "opening": "open"}], menu(**{"as": True, "user": "alice", "how": "person"}), probes=tls,
                signingOutAll=True),
        ]),
        "caNotGoneOn": ("(() => { const text = caNotGoneOn(a[0], a[1]); "
                        f"return {{other: text.includes({other!r}), learned: text.includes({learned!r}), address: text.includes(a[2])}}; }})()", [
            row("another CA than the one confirmed", [{"ca_fingerprint": CA_KEY}, LAN_TLS, "192.168.1.10:8443"], {"other": True, "learned": False, "address": True}),
            row("a key learned, not confirmed", [{"ca_learned": True}, LAN_TLS, "192.168.1.10:8443"], {"other": False, "learned": True, "address": True}),
            row("both: the confirmed one's text", [{"ca_fingerprint": CA_KEY, "ca_learned": True}, REMOTE, "home.example.net"], {"other": True, "learned": False, "address": True}),
            row("neither: the learned text", [{}, REMOTE, "home.example.net"], {"other": False, "learned": True, "address": True}),  # no CA at all is said as a key learned
            row("the address is the host and port of the url", [{"ca_fingerprint": CA_KEY}, "https://203.0.113.5:8443/x", "203.0.113.5:8443"], {"other": True, "learned": False, "address": True}),
        ]),
        "firstPage": ("firstPage()", [
            row("no server: Add", [], "add", servers=[]),
            row("a server: Servers", [], "servers", servers=[saved()]),
            row("servers: Servers", [], "servers", servers=[saved(), saved(id="s2")]),
        ]),
        "moveableLan": ("moveableLan(...a)", [
            row("an address that is none", [saved(), "not a url"], False),
            row("an empty address", [saved(), ""], False),
            row("a public name", [saved(), "https://example.invalid/"], False),
            row("a public plain address", [saved(), PUBLIC_PLAIN], False),
            row("a public IPv6 address", [saved(), "https://[2001:db8::1]/"], False),
            row("a plain announcement moves no address of a server with a pinned CA", [saved(lan=LAN, ca_fingerprint=CA_KEY), LAN2], False),
            row("nor of one with a learned CA", [saved(lan=LAN, ca_learned=True), LAN2], False),
            row("a plain announcement where the saved LAN address is https, with a pin", [saved(lan=LAN_TLS, fp=FP), LAN2], False),
            row("a plain announcement where the server has an https remote address", [saved(lan="", fp="", remote=REMOTE), LAN2], False),
            row("a plain announcement where the LAN address is https, no pin", [saved(lan=LAN_TLS, fp="", remote=""), LAN2], False),
            # the rows that go on to the bridge's probe (the announced address answered with the node, no redirect, the pin) are not here
        ]),
    })


# ---- addresses ----------------------------------------------------------

def test_connect_logic_plain(new_context, case, watch, guard):
    """Plain HTTP for a new server (AP AppPages v2.2, Block 31, D57-A):
    savedURL, the address a probe's answer gives a new server; offer, the
    found list's entry of a server; shownPlain, which row has the badge
    "http"."""
    page = ready_page(new_context, guard, watch)
    plain, same, other = "http://example.invalid/", "https://example.invalid:8443/", "https://other.example.invalid/"
    moved = lambda to, **kw: {"url": plain, "moved_to": to, **kw}  # noqa: E731
    entry = lambda url, node="n1", name="A": {"name": name, "url": url, "node": node}  # noqa: E731
    tls, clear = "https://192.168.1.60:8099/", "http://192.168.1.60:8099/"
    probe = lambda state, url=None, **kw: {"state": state, **({"url": url} if url else {}), **kw}  # noqa: E731
    both = saved(lan=LAN, remote="http://example.invalid/", fp="")
    run_tables(page, {
        "savedURL": ("savedURL(...a)", [
            row("no redirect: the address asked", [{"url": plain}], plain),
            row("a plain redirect to https on the same host", [moved(same)], same),
            row("to another host: the address asked", [moved(other)], plain),
            row("for good on the same host: the target", [moved(same, moved_for_good=True)], same),
            row("to plain on the same host, not for good", [moved("http://example.invalid:81/")], plain),
            row("https redirecting on the same host, not for good", [{"url": same, "moved_to": "https://example.invalid/"}], same),
        ]),
        "offer": ("offer(...a).map((f) => f.url)", [
            row("a new one", [[], entry(clear)], [clear]),
            row("TLS replaces plain of the node", [[entry(clear)], entry(tls)], [tls]),
            row("plain does not replace TLS of the node", [[entry(tls)], entry(clear)], [tls]),
            row("plain at another address does not either", [[entry(tls)], entry("http://192.168.1.61:8099/")], [tls]),
            row("plain of another node is added", [[entry(tls)], entry("http://192.168.1.61:8099/", "n2")], [tls, "http://192.168.1.61:8099/"]),
            row("plain without a node is added", [[entry(tls)], entry("http://192.168.1.61:8099/", "")], [tls, "http://192.168.1.61:8099/"]),
            row("plain replaces plain of the node", [[entry("http://192.168.1.61:8099/")], entry(clear)], [clear]),
        ]),
        "shownPlain": ("shownPlain(...a)", [
            row("found plain", [saved(), probe("lan", LAN)], True),
            row("found https", [saved(), probe("lan", LAN_TLS)], False),
            row("another server answers, plain", [saved(), probe("other", LAN)], True),
            row("no answer, every saved address plain", [both, probe("offline")], True),
            row("no answer, one saved address https", [saved(lan=LAN, remote=REMOTE, fp=""), probe("offline")], False),
            row("no answer, nothing saved", [saved(lan="", remote="", fp=""), probe("offline")], False),
            row("a pinned CA", [saved(ca_fingerprint=CA_KEY), probe("lan", LAN)], False),
            row("a learned CA, no answer", [saved(ca_learned=True, lan=LAN, remote=""), probe("offline")], False),
            row("the first probe running", [saved(), probe("probing")], False),
            row("a probe running keeps a plain one", [saved(), probe("probing", last=probe("lan", LAN))], True),
            row("a probe running keeps an https one", [both, probe("probing", last=probe("lan", LAN_TLS))], False),
            row("a probe running keeps no answer", [both, probe("probing", last=probe("offline"))], True),
        ]),
    })


def test_connect_logic_addresses(new_context, case, watch, guard):
    """The address helpers: parseURL, addressURLs, hostOf, isPrivateHost,
    serviceURL, keyForm and takes."""
    page = ready_page(new_context, guard, watch)
    run_tables(page, {
        "parseURL": ("parseURL(...a)", [
            row("a plain address with a port", ["http://192.168.1.10:8099"], LAN),
            row("an address ending in a slash", [LAN], LAN),
            row("the query and the fragment are dropped, the path kept", ["https://example.invalid/app?x=1#f"], "https://example.invalid/app/"),
            row("the path gets a slash", ["https://example.invalid/app"], "https://example.invalid/app/"),
            row("a file's name gets a slash too", ["https://example.invalid/a.html"], "https://example.invalid/a.html/"),  # appends to anything not ending in /
            row("the scheme and host in capitals", ["HTTPS://EXAMPLE.INVALID"], "https://example.invalid/"),
            row("the default port goes", ["https://example.invalid:443/"], "https://example.invalid/"),
            row("an IPv6 address", ["http://[::1]:8099"], "http://[::1]:8099/"),
            row("a blank in the path", ["http://192.168.1.10:8099/a b"], "http://192.168.1.10:8099/a%20b/"),
            row("another scheme", ["ftp://example.invalid/"], None),
            row("a script scheme", ["javascript:alert(1)"], None),
            row("a user", ["http://user@example.invalid/"], None),
            row("a user and a password", ["http://user:secret@example.invalid/"], None),
            row("no host", ["https://"], None),
            row("not an address", ["not a url"], None),
            row("empty", [""], None),
            row("null", [None], None),
        ]),
        "addressURLs": ("addressURLs(...a)", [
            row("empty", [""], []),
            row("blanks", ["   "], []),
            row("a URL as it is", ["http://192.168.1.10:8099"], [LAN]),
            row("a URL in capitals", ["HTTP://Example.Invalid"], ["http://example.invalid/"]),
            row("a URL of another scheme", ["ftp://example.invalid"], []),
            row("a URL with no host", ["http://"], []),
            row("a host alone: the usual ports, then serve's", ["  192.168.1.10  "], ["https://192.168.1.10/", "http://192.168.1.10/", "https://192.168.1.10:8099/", LAN]),
            row("a host and a port: https, then http", ["192.168.1.10:8443"], ["https://192.168.1.10:8443/", "http://192.168.1.10:8443/"]),
            row("port 80", ["192.168.1.10:80"], ["https://192.168.1.10:80/", "http://192.168.1.10/"]),
            row("port 443", ["192.168.1.10:443"], ["https://192.168.1.10/", "http://192.168.1.10:443/"]),
            row("a name and a path", ["example.invalid/app"], ["https://example.invalid/app/", "http://example.invalid/app/", "https://example.invalid:8099/app/", "http://example.invalid:8099/app/"]),
            row("a port and a slash", ["192.168.1.10:8099/"], ["https://192.168.1.10:8099/", LAN]),
            row("an IPv6 address and a port", ["[::1]:8099"], ["https://[::1]:8099/", "http://[::1]:8099/"]),
            row("an IPv6 address alone", ["[::1]"], ["https://[::1]/", "http://[::1]/", "https://[::1]:8099/", "http://[::1]:8099/"]),
            row("a port beyond 65535 gives none", ["example.invalid:99999"], []),
            row("a port of six digits", ["example.invalid:123456"], []),
            row("a user", ["user@example.invalid"], []),
            row("a blank in the middle", ["example invalid"], []),
            row("a query", ["example.invalid?x"], []),
            row("a query after a path", ["example.invalid/a?x"], []),
            row("a scheme without slashes", ["mailto:x"], []),
        ]),
        "hostOf": ("hostOf(...a)", [
            row("a home address", [LAN], "192.168.1.10:8099"),
            row("a name and a path", ["https://example.invalid/x"], "example.invalid"),
            row("the default port is not shown", ["https://example.invalid:443/"], "example.invalid"),
            row("an IPv6 address", ["http://[::1]:8099/"], "[::1]:8099"),
            row("not an address is kept as it is", ["not a url"], "not a url"),
            row("empty", [""], ""),
            row("null", [None], ""),
            row("an address it cannot read, its authority alone", ["https://[fe80::1%wlan0]:8099/words/"], "[fe80::1%wlan0]:8099"),
            row("an address it cannot read, cut at the query", ["https://[bad?words"], "[bad"),
        ]),
        "originOf": ("originOf(...a)", [
            row("the path goes", ["https://example.invalid/words/"], "https://example.invalid"),
            row("an address it cannot read", ["https://[fe80::1%wlan0]/words/"], "https://[fe80::1%wlan0]"),
            row("an address it cannot read, cut at the fragment", ["https://[bad#words"], "https://[bad"),
            row("not an address is kept as it is", ["not a url"], "not a url"),
        ]),
        "isPrivateHost": ("isPrivateHost(...a)", [
            row("localhost", ["localhost"], True),
            row("localhost in capitals", ["LOCALHOST"], True),
            row("a .local name", ["nas.local"], True),
            row("a name without a dot", ["nas"], True),
            row("a public name", ["example.invalid"], False),
            row("a name that starts as a private address", ["10.example.invalid"], False),
            row("10/8", ["10.1.2.3"], True),
            row("loopback", ["127.0.0.1"], True),
            row("172.15", ["172.15.0.1"], False),
            row("172.16", ["172.16.0.1"], True),
            row("172.31", ["172.31.255.1"], True),
            row("172.32", ["172.32.0.1"], False),
            row("192.168/16", ["192.168.1.10"], True),
            row("192.169", ["192.169.0.1"], False),
            row("link-local", ["169.254.1.1"], True),
            row("a public IPv4", ["203.0.113.5"], False),
            row("0.0.0.0", ["0.0.0.0"], False),
            row("octets beyond 255 are read as numbers", ["999.999.999.999"], False),
            row("three octets", ["10.0.0"], False),
            row("IPv6 loopback", ["::1"], True),
            row("IPv6 loopback in brackets", ["[::1]"], True),
            row("unique local, fc", ["fc00::1"], True),
            row("unique local, fd", ["fd00::1"], True),
            row("link-local, fe80", ["fe80::1"], True),
            row("link-local, fea0", ["fea0::1"], True),
            row("link-local, febf", ["febf::1"], True),
            row("fec0 is no link-local", ["fec0::1"], False),
            row("a public IPv6", ["2001:db8::1"], False),
            row("a public IPv6 in brackets", ["[2001:db8::1]"], False),
            row("an IPv4 address mapped into IPv6 is not private", ["::ffff:192.168.1.1"], False),  # the dotted tail is not read as IPv4
            row("empty counts as a name without a dot", [""], True),  # an empty host is "private"
            row("null reads as the text null", [None], True),  # String(null) is a name without a dot
            row("a number reads as its text", [5], True),
        ]),
        "serviceURL": ("serviceURL(...a)", [
            row("plain", [{"host": "192.168.1.10", "port": 8099, "tls": False}], LAN),
            row("tls", [{"host": "192.168.1.10", "port": 8443, "tls": True}], LAN_TLS),
            row("an IPv6 host gets its brackets", [{"host": "fe80::1", "port": 8099}], "http://[fe80::1]:8099/"),
            row("a bracketed host is wrapped again and is none", [{"host": "[::1]", "port": 8099}], None),
            row("a port as text", [{"host": "192.168.1.10", "port": "8099"}], LAN),
            row("the default port goes", [{"host": "192.168.1.10", "port": 80}], "http://192.168.1.10/"),
            row("the default tls port goes", [{"host": "192.168.1.10", "port": 443, "tls": True}], "https://192.168.1.10/"),
            row("a name in capitals", [{"host": "NAS.local", "port": 8099}], "http://nas.local:8099/"),
            row("no port is none", [{"host": "192.168.1.10"}], None),
            row("a port beyond 65535 is none", [{"host": "192.168.1.10", "port": 70000}], None),
            row("no host is none", [{"port": 8099}], None),
            row("an empty host is none", [{"host": "", "port": 8099}], None),
            row("null throws", [None], Throws("TypeError")),
        ]),
        "keyForm": ("keyForm(...a)", [
            row("a CA key's fingerprint", [CA_KEY], True),
            row("a certificate's fingerprint", [FP], False),
            row("a word", ["abc"], False),
            row("empty", [""], False),
            row("null", [None], False),
            row("two parts of anything", ["a:b"], True),
            row("a lone colon", [":"], True),  # two empty parts count as a key
        ]),
        "takes": ("takes(...a)", [
            row("moved for good on the same host", [{"url": "http://example.invalid/", "moved_to": "https://example.invalid/", "moved_for_good": True}], True),
            row("another port, the same host", [{"url": "http://example.invalid/", "moved_to": "https://example.invalid:8443/", "moved_for_good": True}], True),
            row("the host in capitals", [{"url": "http://EXAMPLE.invalid/", "moved_to": "https://example.invalid/", "moved_for_good": True}], True),
            row("another host", [{"url": "http://example.invalid/", "moved_to": "https://other.example.invalid/", "moved_for_good": True}], False),
            row("not for good", [{"url": "http://example.invalid/", "moved_to": "https://example.invalid/", "moved_for_good": False}], False),
            row("the flag as text", [{"url": "http://example.invalid/", "moved_to": "https://example.invalid/", "moved_for_good": "true"}], False),
            row("no flag", [{"url": "http://example.invalid/", "moved_to": "https://example.invalid/"}], False),
            row("no redirect", [{"url": "http://example.invalid/", "moved_for_good": True}], False),
            row("a target that is none throws", [{"url": "http://example.invalid/", "moved_to": "not a url", "moved_for_good": True}], Throws("TypeError")),
            row("no url throws", [{"moved_to": "https://example.invalid/", "moved_for_good": True}], Throws("TypeError")),
        ]),
    })


# ---- the servers --------------------------------------------------------

def test_connect_logic_servers(new_context, case, watch, guard):
    """What the list does with its servers and their probes: keepServer,
    serverById, certOf, shownName, byName, shownDown, stateBadge, rowBadge,
    namedByAddress, seenProbe and versionNote."""
    page = ready_page(new_context, guard, watch)
    texts = {"en": {"lan": "on the LAN", "remote": "remote", "cert": "certificate changed", "offline": "not reachable", "other": "another server answers here", "probing": "checking…"},
             "de": {"lan": "im LAN", "remote": "von außen", "cert": "Zertifikat geändert", "offline": "nicht erreichbar", "other": "ein anderer Server antwortet hier", "probing": "wird geprüft…"}}[case.lang]
    badge = lambda key, kind: {"kind": kind, "text": texts[key]}  # noqa: E731
    names = lambda *items: [{"id": f"s{i}", "name": n, "lan": lan} for i, (n, lan) in enumerate(items)]  # noqa: E731
    certificate = {"fingerprint": FP, "self_signed": True, "subject": "home", "issuer": "home", "names": ["a", "b"], "not_before": "n", "not_after": "m",
                   "ca": CA_KEY, "ca_names": ["c"], "ca_excluded": ["d"]}
    run_tables(page, {
        "keepServer": ("(() => { const r = keepServer(a[0]); return {same: r === a[0], names: conn.servers.map((s) => s.name)}; })()", [
            row("a server in the list is replaced in its place", [{"id": "s2", "name": "B2"}], {"same": True, "names": ["A", "B2", "C"]},
                servers=[{"id": "s1", "name": "A"}, {"id": "s2", "name": "B"}, {"id": "s3", "name": "C"}]),
            row("a new server is put at the end", [{"id": "s4", "name": "D"}], {"same": True, "names": ["A", "D"]}, servers=[{"id": "s1", "name": "A"}]),
            row("into an empty list", [{"id": "s1", "name": "A"}], {"same": True, "names": ["A"]}, servers=[]),
        ]),
        "serverById": ("serverById(...a)", [
            row("found", ["s2"], {"id": "s2", "name": "B"}, servers=[{"id": "s1", "name": "A"}, {"id": "s2", "name": "B"}]),
            row("missing is null", ["s9"], None, servers=[{"id": "s1", "name": "A"}]),
            row("an empty list", ["s1"], None, servers=[]),
            row("undefined is null", [None], None, servers=[{"id": "s1", "name": "A"}]),
            row("the first of two with one id", ["s1"], {"id": "s1", "name": "first"}, servers=[{"id": "s1", "name": "first"}, {"id": "s1", "name": "second"}]),
        ]),
        "certOf": ("certOf(...a)", [
            row("null", [None], None),
            row("no answer's certificate", [{}], None),
            row("plain HTTP has no fingerprint", [{"fingerprint": ""}], None),
            row("a fingerprint alone fills the rest", [{"fingerprint": FP}], {"fingerprint": FP, "self_signed": False, "subject": "", "issuer": "", "names": [], "not_before": "", "not_after": "",
                                                                          "ca": "", "ca_names": [], "ca_excluded": []}),
            row("all of it", [{**certificate, "ca_addresses": ["e"]}], {**certificate, "ca_names": ["c", "e"]}),
            row("the CA's addresses join its names", [{"fingerprint": FP, "ca_names": ["c"], "ca_addresses": ["e", "f"]}],
                {"fingerprint": FP, "self_signed": False, "subject": "", "issuer": "", "names": [], "not_before": "", "not_after": "", "ca": "", "ca_names": ["c", "e", "f"], "ca_excluded": []}),
            row("the CA's addresses without names are dropped", [{"fingerprint": FP, "ca_addresses": ["e"]}],  # only a list of names takes them in
                {"fingerprint": FP, "self_signed": False, "subject": "", "issuer": "", "names": [], "not_before": "", "not_after": "", "ca": "", "ca_names": [], "ca_excluded": []}),
            row("a truthy self_signed is true", [{"fingerprint": FP, "self_signed": 1}], {"fingerprint": FP, "self_signed": True, "subject": "", "issuer": "", "names": [], "not_before": "",
                                                                                          "not_after": "", "ca": "", "ca_names": [], "ca_excluded": []}),
            row("names that are text are none, numbers become text", [{"fingerprint": FP, "names": "x", "subject": 5, "ca_excluded": [1, "z"]}],
                {"fingerprint": FP, "self_signed": False, "subject": "5", "issuer": "", "names": [], "not_before": "", "not_after": "", "ca": "", "ca_names": [], "ca_excluded": ["1", "z"]}),
            row("null fields are empty", [{"fingerprint": FP, "subject": None, "issuer": None, "ca": None}],
                {"fingerprint": FP, "self_signed": False, "subject": "", "issuer": "", "names": [], "not_before": "", "not_after": "", "ca": "", "ca_names": [], "ca_excluded": []}),
        ]),
        "savedAt": ("savedAt(...a)", [
            row("the public address first", [{"lan": LAN, "remote": REMOTE}], REMOTE + ", " + LAN),
            row("the LAN address alone", [{"lan": LAN, "remote": ""}], LAN),
            row("the public address alone", [{"lan": "", "remote": REMOTE}], REMOTE),
            row("none", [{"lan": "", "remote": ""}], ""),
        ]),
        "shownName": ("shownName(...a)", [
            row("the name", [{"name": "Home", "lan": LAN}], "Home"),
            row("else the LAN address's host", [{"name": "", "lan": LAN, "remote": REMOTE}], "192.168.1.10:8099"),
            row("else the remote address's host", [{"name": "", "lan": "", "remote": REMOTE}], "home.example.net"),
            row("no name, no address", [{"name": "", "lan": "", "remote": ""}], ""),
            row("nothing", [{}], ""),
        ]),
        "byName": ("byName(a[0]).map((s) => s.id)", [
            row("by the name, case ignored", [names(("b", ""), ("A", ""), ("c", ""))], ["s1", "s0", "s2"]),
            row("numbers by their value", [names(("server 10", ""), ("server 9", ""), ("Server 2", ""))], ["s2", "s1", "s0"]),
            row("accents ignored, equal names in the order kept", [names(("eb", ""), ("\u00c9a", ""), ("Ea", ""))], ["s1", "s2", "s0"]),
            row("case ignored, equal names in the order kept", [names(("a", ""), ("A", ""))], ["s0", "s1"]),
            row("a server without a name by its address's host", [names(("", "http://zzz.example.invalid/"), ("Mid", ""))], ["s1", "s0"]),
            row("the host sorts among the names", [names(("", "http://aaa.example.invalid/"), ("Mid", ""))], ["s0", "s1"]),
            row("empty", [[]], []),
        ]),
        "byName keeps the list as it is": ("(() => { byName(a[0]); return a[0].map((s) => s.id); })()", [
            row("the order the app keeps stays", [names(("b", ""), ("a", ""))], ["s0", "s1"]),
        ]),
        "shownDown": ("shownDown(...a)", [
            row("lan", [{"state": "lan"}], False),
            row("remote", [{"state": "remote"}], False),
            row("offline", [{"state": "offline"}], True),
            row("cert", [{"state": "cert"}], True),
            row("another server", [{"state": "other"}], True),
            row("probing for the first time", [{"state": "probing"}], False),
            row("probing, it was on the LAN", [{"state": "probing", "was": "lan"}], False),
            row("probing, it was remote", [{"state": "probing", "was": "remote"}], False),
            row("probing, it was offline", [{"state": "probing", "was": "offline"}], True),
            row("probing, it was a certificate", [{"state": "probing", "was": "cert"}], True),
            row("no state", [{}], False),
            row("a state of no name counts as down", [{"state": "later"}], True),
        ]),
        "stateBadge": ("stateBadge(...a)", [
            row("lan", ["lan"], badge("lan", "ok")),
            row("remote", ["remote"], badge("remote", "ok")),
            row("cert", ["cert"], badge("cert", "warn")),
            row("other", ["other"], badge("other", "warn")),
            row("offline", ["offline"], badge("offline", "bad")),
            row("probing", ["probing"], badge("probing", "mode")),
            row("no state is probing", [None], badge("probing", "mode")),
            row("a state of no name is probing", ["later"], badge("probing", "mode")),
        ]),
        "rowBadge": ("rowBadge(...a)", [
            row("text and kind", ["not private", "warn"], {"kind": "warn", "text": "not private"}),
            row("no kind", ["x"], {"text": "x"}),  # the kind is undefined, which JSON leaves out
        ]),
        "namedByAddress": ("namedByAddress(...a)", [
            row("named by the LAN address's host", [{"name": "192.168.1.10:8099", "lan": LAN, "remote": REMOTE}], True),
            row("named by the remote address's host", [{"name": "home.example.net", "lan": LAN, "remote": REMOTE}], True),
            row("a name the user gave", [{"name": "Home", "lan": LAN, "remote": REMOTE}], False),
            row("the host without its port", [{"name": "192.168.1.10", "lan": LAN}], False),
            row("no name, no address", [{"name": "", "lan": "", "remote": ""}], False),
            row("no name, an address", [{"name": "", "lan": LAN}], False),
            row("an address that is none is its own host", [{"name": "x", "lan": "x"}], True),
            row("nothing", [{}], False),
        ]),
        "seenProbe": ("seenProbe(...a)", [
            row("no probe", [{"id": "s1", "node": NODE}], {}),
            row("an answer", [{"id": "s1", "node": NODE}], {"state": "lan", "url": LAN}, probes={"s1": {"state": "lan", "url": LAN}}),
            row("a probe running keeps the last one's", [{"id": "s1", "node": NODE}], {"state": "offline", "error": "x"},
                probes={"s1": {"state": "probing", "was": "offline", "last": {"state": "offline", "error": "x"}}}),
            row("a first probe running has found nothing", [{"id": "s1", "node": NODE}], {}, probes={"s1": {"state": "probing"}}),
            row("another server answering", [{"id": "s1", "node": NODE, "lan": LAN}], {"state": "other", "url": LAN, "node": NODE2},
                probes={"s1": {"state": "other", "url": LAN, "node": NODE2}}),
            row("another server whose node was taken on is the server's own, on the LAN", [{"id": "s1", "node": NODE2, "lan": LAN}], {"state": "lan", "url": LAN, "node": NODE2},
                probes={"s1": {"state": "other", "url": LAN, "node": NODE2}}),
            row("taken on, at another address: remote", [{"id": "s1", "node": NODE2, "lan": LAN}], {"state": "remote", "url": REMOTE, "node": NODE2},
                probes={"s1": {"state": "other", "url": REMOTE, "node": NODE2}}),
            row("taken on, seen by a probe running", [{"id": "s1", "node": NODE2, "lan": LAN}], {"state": "lan", "url": LAN, "node": NODE2},
                probes={"s1": {"state": "probing", "last": {"state": "other", "url": LAN, "node": NODE2}}}),
        ]),
        "versionNote": ("versionNote(...a)", [
            row("the answer needs a newer app", [{"state": "lan", "appMin": 5}], {"old": True, "lacks": []}, bridge={"version": 3}),
            row("the same version", [{"state": "lan", "appMin": 3}], {"old": False, "lacks": []}, bridge={"version": 3}),
            row("one above", [{"state": "remote", "appMin": 4}], {"old": True, "lacks": []}, bridge={"version": 3}),
            row("no minimum", [{"state": "lan", "appMin": 0}], {"old": False, "lacks": []}, bridge={"version": 0}),
            row("a server that does not answer says nothing", [{"state": "offline", "appMin": 99}], {"old": False, "lacks": []}, bridge={"version": 3}),
            row("a probe running says nothing", [{"state": "probing", "appMin": 99}], {"old": False, "lacks": []}, bridge={"version": 3}),
            row("an app that has no version number", [{"state": "lan", "appMin": 99}], {"old": False, "lacks": []}, bridge={}),
            row("a version number as text", [{"state": "lan", "appMin": 99}], {"old": False, "lacks": []}, bridge={"version": "3"}),
            row("no bridge", [{"state": "lan", "appMin": 99}], {"old": False, "lacks": []}, bridge=None),
            row("no probe", [None], {"old": False, "lacks": []}, bridge={"version": 3}),
        ]),
    })


# ---- a server's settings ---------------------------------------------------

def test_connect_logic_settings(new_context, case, watch, guard):
    """What a server's settings read of the server: keptValues, keysLeft,
    sessionsLeft, hasPending, connectionDiffers and pageNow."""
    page = ready_page(new_context, guard, watch)
    kept = {"name": "", "lan": "", "remote": "", "start": False, "ask": "start", "push": False}
    key = lambda **kw: {"user": "alice", "id": 5, **kw}  # noqa: E731
    run_tables(page, {
        "keptValues": ("keptValues(...a)", [
            row("an empty record", [{}], kept),
            row("all of it", [{"name": "Home", "lan": LAN, "remote": REMOTE, "start": True, "ask": "logout", "push": True}],
                {"name": "Home", "lan": LAN, "remote": REMOTE, "start": True, "ask": "logout", "push": True}),
            row("ask return", [{"ask": "return"}], {**kept, "ask": "return"}),
            row("ask of no name is start", [{"ask": "later"}], kept),
            row("ask null is start", [{"ask": None}], kept),
            row("truthy flags are true", [{"start": 1, "push": "x"}], {**kept, "start": True, "push": True}),
            row("null name is empty", [{"name": None}], kept),
        ]),
        "keysLeft": ("keysLeft(...a)", [
            row("no server", [None], []),
            row("no list", [{}], []),
            row("a list that is none", [{"unrevoked": "x"}], []),
            row("a key", [{"unrevoked": [key()]}], [key()]),
            row("what a key carries stays", [{"unrevoked": [key(refused=True, pending=True)]}], [key(refused=True, pending=True)]),
            row("id 0 is none", [{"unrevoked": [key(id=0)]}], []),
            row("a negative id is none", [{"unrevoked": [key(id=-1)]}], []),
            row("a fractional id is none", [{"unrevoked": [key(id=1.5)]}], []),
            row("an id as text is none", [{"unrevoked": [key(id="5")]}], []),
            row("the largest id", [{"unrevoked": [key(id=999999999999999)]}], [key(id=999999999999999)]),
            row("one beyond it", [{"unrevoked": [key(id=1000000000000000)]}], []),
            row("a user that is no text", [{"unrevoked": [key(user=5)]}], []),
            row("an entry that is null", [{"unrevoked": [None, key()]}], [key()]),
        ]),
        "sessionsLeft": ("sessionsLeft(...a)", [
            row("no server", [None], []),
            row("no list", [{"unrevoked": [key()]}], []),
            row("a session", [{"unended": [key()]}], [key()]),
            row("a session pending", [{"unended": [key(pending=True)]}], [key(pending=True)]),
            row("id 0 is none", [{"unended": [key(id=0)]}], []),
            row("one beyond the largest", [{"unended": [key(id=1000000000000000)]}], []),
            row("a user that is no text", [{"unended": [key(user=None)]}], []),
        ]),
        "hasPending": ("hasPending(...a)", [
            row("nothing left", [{}], False),
            row("a key left, not pending", [{"unrevoked": [key()]}], False),
            row("a key pending", [{"unrevoked": [key(pending=True)]}], True),
            row("a session pending", [{"unended": [key(pending=True)]}], True),
            row("pending as text is not", [{"unrevoked": [key(pending="true")]}], False),
            row("a pending entry that is none is not counted", [{"unrevoked": [key(id=0, pending=True)]}], False),
            row("null", [None], False),
        ]),
        "connectionDiffers": ("(() => { const was = conn.form; conn.form = a[0] === null ? null : { differs: () => a[1] }; "
                              "try { return connectionDiffers(); } finally { conn.form = was; } })()", [
            row("no form open", [None, True], False),
            row("a form that differs", [{}, True], True),
            row("a form that does not", [{}, False], False),
            row("what differs gives is returned as it is", [{}, 1], 1),  # not made a boolean
        ]),
        "pageNow": ("pageNow()", [
            row("none chosen, no server", [], "add", page=None, servers=[]),
            row("none chosen, a server", [], "servers", page=None, servers=[saved()]),
            row("Servers chosen, none saved", [], "servers", page="servers", servers=[]),
            row("Add chosen, a server saved", [], "add", page="add", servers=[saved()]),
            row("a page of no name is the first", [], "servers", page="later", servers=[saved()]),
            row("a page of no name, no server", [], "add", page="later", servers=[]),
            # App settings, chosen, ask the bridge whether the app has them (can): not here
        ]),
    })


# ---- words ----------------------------------------------------------------

def test_connect_logic_words(new_context, case, watch, guard):
    """The page's words for an answer: fmtWhen, refusalSaid, stepFailed and
    storeAsked, in the page's language."""
    page = ready_page(new_context, guard, watch)
    de = case.lang == "de"
    wrong = "falscher Name oder falsches Passwort" if de else "wrong name or password"
    needs = "diese Änderung braucht erneut das Passwort von alice (Weg: password)" if de else "this change needs the password of alice again (way: password)"
    asked = (lambda user: f"Die Anmeldung mit Fingerabdruck wurde nicht gespeichert: Der Server verlangt zuerst das Passwort von {user}.") if de else \
        (lambda user: f"The login by fingerprint was not kept: the server asks for the password of {user} first.")
    run_tables(page, {
        "fmtWhen": ("(() => { const r = fmtWhen(a[0]); return a[1] ? {formatted: r !== a[0], year: r.includes('2026')} : r; })()", [
            row("a time is formatted", ["2026-12-20T10:00:00Z", True], {"formatted": True, "year": True}),
            row("a day alone is formatted", ["2026-12-20", True], {"formatted": True, "year": True}),
            row("a text that is no time stays", ["not a time", False], "not a time"),
            row("empty stays empty", ["", False], ""),
        ]),
        "refusalSaid": ("refusalSaid(...a)", [
            row("no refusal", [None], ""),
            row("a refusal of no code says its message", [{"message": "boom"}], "boom"),
            row("no message either", [{}], ""),
            row("a code that has no text says the message", [{"code": "no_such_code", "message": "boom"}], "boom"),
            row("a code that has a text says it", [{"code": "login_wrong", "message": "boom"}], wrong),
            row("with the refusal's params", [{"code": "password_needed", "message": "boom", "params": {"user": "alice", "way": "password"}}], needs),
            row("a code that is no text", [{"code": 5, "message": "boom"}], "boom"),
            row("an empty code says the message", [{"code": "", "message": "boom"}], "boom"),
        ]),
        "stepFailed": ("(() => { const e = a[0]; const r = stepFailed(e); "
                       "return r === null || typeof r !== 'object' ? r : {same: r === e, message: r.message, status: r.status === undefined ? null : r.status}; })()", [
            row("nothing", [None], None),
            row("a text stays", ["boom"], "boom"),
            row("a refusal already said stays as it is", [{"said": "x", "code": "login_wrong", "message": "boom"}], {"same": True, "message": "boom", "status": None}),
            row("a wrong password: the page's words, status 401", [{"code": "login_wrong", "message": "boom"}], {"same": True, "message": wrong, "status": 401}),
            row("another code: the message, no status", [{"code": "no_such_code", "message": "boom"}], {"same": True, "message": "boom", "status": None}),
        ]),
        "storeAsked": ("(() => { const e = storeAsked(a[0], a[1]); return {message: e.message, said: e.said === e.message, isError: e instanceof Error}; })()", [
            row("the refusal's user", [{"params": {"user": "alice"}}, {"session": "bob"}], {"message": asked("alice"), "said": True, "isError": True}),
            row("else the session's user", [None, {"session": "bob"}], {"message": asked("bob"), "said": True, "isError": True}),
            row("an empty user is the session's", [{"params": {"user": ""}}, {"session": "bob"}], {"message": asked("bob"), "said": True, "isError": True}),
            row("a user that is no text is the session's", [{"params": {"user": 5}}, {"session": "bob"}], {"message": asked("bob"), "said": True, "isError": True}),
            row("no user at all", [{}, {}], {"message": asked(""), "said": True, "isError": True}),
        ]),
    })


# ---- the model's signals --------------------------------------------------

# The fields state.ts adopts as signals (its adopt(conn, [...])) and the ones it leaves plain; the page cannot tell them, so
# they are written out here, and a field moved from one list to the other in state.ts moves here too (AP AppPages v2.1, Block 24).
SIGNAL_FIELDS = ["servers", "probes", "probeSeq", "seen", "heard", "found", "moveAsking", "searching", "searchError", "page", "app", "open",
                 "opening", "panels", "can", "version", "listed"]
PLAIN_FIELDS = ["bridge", "links", "panel", "form", "menu", "toast", "moveNo", "linking", "linkWaits", "remoteTried", "remoteAsking", "signingOut", "signingOutAll", "lineFailures"]


def test_connect_logic_model_fields(new_context, case, watch, guard):
    """conn's data fields are signals underneath (a getter, which adopt of
    ui/src/shared/adopt.ts defines), its handles plain data properties; so that
    a field adopted by mistake, or one left out, fails by its name."""
    page = ready_page(new_context, guard, watch)
    got = page.evaluate("""(fields) => {
      const kind = (f) => { const d = Object.getOwnPropertyDescriptor(conn, f); return !d ? "none" : typeof d.get === "function" ? "signal" : "plain"; };
      return Object.fromEntries(fields.map((f) => [f, kind(f)]));
    }""", SIGNAL_FIELDS + PLAIN_FIELDS)
    want = {**{f: "signal" for f in SIGNAL_FIELDS}, **{f: "plain" for f in PLAIN_FIELDS}}
    assert got == want
    every = page.evaluate("Object.keys(conn).sort()")
    assert every == sorted(SIGNAL_FIELDS + PLAIN_FIELDS), "a field of conn this test does not list"
