// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The fake bridge of the web UI suite (test_connect.py, test_tls.py):
// window.massimo as docs/app.md describes it, put into the page before
// the page's own scripts by Playwright's add_init_script, as an app's
// adapter puts the real one there. It answers from window.__fakeBridgeConfig, an init
// script of the test's before this one, which the test may change while
// the page runs:
//
//   kind     "connect" (the default) for the connect page's calls,
//            "server" for a server's page's, token, setToken, login.*,
//            connect, openServerSettings and openAppSettings
//   servers  the servers the app keeps, as {id, name, node, lan, …,
//            login, login_key, ask, start, session, trusted_at, unrevoked,
//            unended, and opening, how a tap opens it: open, ask, login or
//            trade, worked out as Opening.of does where the test gives
//            none, absent in a bridge before contract version 10,
//            and capabilities, what the checked session may do, an array
//            the test gives as the app's check found it, absent for a
//            session not checked yet (AP AppPages v1.4, Block 20)}
//   answers  by URL, how /healthz answers there: {node, version,
//            fingerprint, self_signed, subject, issuer, names,
//            not_before, not_after, password_reveal, app_min, features: the app_contract.min of the answer and its
//            features map, by address as the rest is}; a self-signed certificate is
//            trusted only with its fingerprint given; no answer is a
//            refused connection; an HTTPS answer without the
//            certificate's details names the host in them. Contract
//            version 11: ca, the fingerprint of the box's CA key that
//            signed the certificate, ca_names, ca_addresses and
//            ca_excluded, its name limit, and moved_to, the address a
//            redirect led to, which answers as the rest says. A saved
//            server with a ca_fingerprint (probe's id) takes its CA's
//            certificate whatever the fingerprint, and trust pins the ca of
//            the answer with the fingerprint trusted. A saved server
//            with home, the addresses of its box the app learned of
//            (AP ServerTrust, D45-A), has them probed too where neither
//            of its own answers. The ids probe was
//            given are kept in probeIds
//   sessions by server id, what session(id, url) finds of the session
//            the app holds (contract version 3): a user's name, null for
//            one the server refused (forgotten), or "error:<message>";
//            without an entry the server's session stands
//   checked  by server id, the capabilities session(id, url) finds the
//            session may use, as the app's check keeps them (AP AppPages
//            v1.4, Block 20); servers() has them only for a server whose
//            session was found, as the adapter's, never from the start
//   sessionMs how long session(id, url) takes, 20 ms by default
//   settings the app's settings settings() answers, {appearance}
//            ("system" by default), or rejects with "error:<message>";
//            saveSettings keeps what it is given, or rejects with
//            saveSettingsError where that is set
//   holdSettings true: settings() answers only once the test calls
//            window.__fakeBridge.answerSettings()
//   holdProbe true: probe() answers only once the test calls
//            window.__fakeBridge.releaseProbes(), all it holds together
//   holdSave true: save() applies at once but answers only once the test
//            calls window.__fakeBridge.answerSave() (the last held call), as
//            holdSettings does
//            (AP AppPages v2.2, Block 32)
//   holdSignOut true: signOut() and signOutAll() answer only once the test
//            calls window.__fakeBridge.answerSignOut() or answerSignOutAll()
//            (the last held call of each); the session goes with the
//            answer, not at the call: signOut() and signOutAll() apply the
//            sign-out when they answer, 30 ms after the call without a hold
//   holdRemove true: remove() applies at once but answers only once the test
//            calls window.__fakeBridge.answerRemove() (the last held call)
//            (AP AppPages v2.2, Block 32)
//   holdForget true: forget() (Turn off) applies at once but answers only
//            once the test calls window.__fakeBridge.answerForget() (the
//            last held call) (AP AppPages v2.2, Block 32)
//   saveError a message: save() rejects with it where it answers (held
//            with holdSave) and applies nothing (AP AppPages v2.2, Block 32)
//   holdKeep true: keep() answers only once the test calls
//            window.__fakeBridge.answerKeep() (the last held call); the
//            login is applied at the answer, unlike holdSave, holdRemove
//            and holdForget, which apply at the call; the refusals without
//            a session or at an address that is not the server's, and a
//            keep that asks for the password first, answer at once, the
//            keep with its proof held (AP AppPages v2.2, Block 32, D48-A)
//   found    the services a search finds, sent as found events
//   core     the server on the phone's status, for a bridge with core (contract
//            within version 13; AP MobileApp v2.0, Block 7): {addon, needs_setup, owner,
//            mode, lan, boot, running, starting, address, url, version, error,
//            notifications, battery}, what the test gives over these defaults:
//            the add-on app "Massimo Server" fine (addon "ok"), set up, with an
//            owner, off, nothing on, not running, notifications and battery
//            granted. Where
//            addon is not "ok" the status is as the adapter gives it then: the
//            mode off, every boolean false and every string empty, whatever
//            the test holds beside it, and setMode, setLan, setBoot and setup
//            reject with the code err_no_addon. core.status(),
//            setMode(mode), setLan(on) and setBoot(on) answer the status as
//            window.__fakeBridge.core holds it, which a test may set at any
//            time, and send the event `core` with the new status only where
//            the test calls window.__fakeBridge.coreEvent(), as the adapter
//            does when the state moves by itself (a user's answer to a
//            permission, a core that stopped). setMode takes "off", "foreground"
//            and "permanent", any other rejects with the code err_bad_call; the
//            core runs for foreground and permanent, at 127.0.0.1:8099 (the page
//            is open, so the app is in front), and permanent leaves
//            notifications and battery as they are, the user's answers to the
//            phone's dialogs being the test's to set. setLan and setBoot take a
//            boolean alone. core.setMaintenance(on) takes a boolean, sets the status's
//            `maintenance` (there only where the test or a call set it) and
//            resolves {on, since}. core.users() resolves cfg.coreUsers (["anna",
//            "bert"]), none without an owner; core.createOwner(name, password)
//            and core.setPassword(name, password, secondFactorOff) resolve
//            cfg.coreAnswers.createOwner or .setPassword, read at each call ({}:
//            done), and a createOwner that was done, or refused owner_exists,
//            gives the server its owner. core.install() (the add-on's download page) and
//            core.setup() (Massimo Server's setup) resolve null, the status
//            changing by an event of the test's alone. core.deleteData() is refused
//            err_core_not_off unless the mode is off, else the status has no owner and `deletable` false, and the
//            servers kept at the phone's loopback, or with the CA key the status named, go; it resolves the status. The status
//            names `ca`, that of the answer at https://127.0.0.1:8099/, once the server has an owner made here or runs. coreFails {status, setMode,
//            setLan, setBoot, setMaintenance, users, createOwner, setPassword, deleteData, install, setup}: the message the
//            call rejects with, read at each call, also for status; holdCore true: the next
//            setMode, setLan or setBoot answers only once the test calls
//            window.__fakeBridge.answerCore(), the state set at once, so that a
//            test sees the page while a change is sent; answerCore(status) answers
//            with that status instead of the state as it stands, as the adapter's
//            answer is the state of the moment it was taken, which an event posted
//            since may have left behind. status() answers the state as
//            it was when it was asked, and window.__fakeBridge.coreAnswered counts its
//            answers. The fake's default
//            contract is 13 (below); a bridge with core has it whatever the
//            number
//   fails    {signOut, signOutAll, forget, remove}: the message the call rejects with, read at each call and said where it answers: after 20 to 30 ms, or held
//            with holdSignOut, holdForget, holdRemove (a row's ⋯ says it in the toast; AP AppPages v2.2, Block 32);
//            {open: {error, code}}: what open rejects with, as the app's check of a server with a CA does
//   owed     by server id, true for a session held there that is owed a trade
//            for the kept login's key (Opening's trade), for `opening`
//   push     true for a bridge with push
//   token    the token the app keeps, for kind "server"
//   codeCalls for kind "server", false for an app before contract version
//            12's codeTaken and codeWasTaken (AP AppPages v1.4, Block 17)
//   appEntries for kind "server", false for an app before contract
//            version 5: no openServerSettings and openAppSettings, which
//            are there otherwise, login or none
//   revokeAtSignIn for kind "server", {user, ids, ms}: the keys and
//            sessions left there that the app revokes with a new token
//            before setToken answers, as {revoked: ids} (contract version
//            5): each revoked at the page's server with that token, ms
//            after the call, as the app's check takes its time
//   proofs   for kind "server", the answers of proof(resync) in turn (contract
//            version 8), the last one repeated: {w, s, off} (the window, its
//            signature and the server's clock less the phone's in ms), with
//            w "now" worked out when the call comes, the window of the
//            server's time then; null for a login not bound; "error:<message>"
//            for a bridge that fails (a locked phone); without proofs the
//            bridge has no proof(), as a browser's has none. Each call is
//            recorded with its argument (true for the page's clock_off).
//            Read at each call: a test gives new answers while the page
//            runs (bridge_proofs of helpers.py)
//   login    for kind "server", the login by fingerprint (contract
//            version 2): {status: {can, user, ask, plain, key_id, server}, keep: [answers
//            of login.keep in turn, true, false or "error:<message>"],
//            fingerprint: the token login.fingerprint resolves to, null,
//            or "error:<message>", a token it resolves to kept as
//            setToken keeps one, traded: read at each call, the session
//            login.keep(true) resolves to in place of true, one the app
//            made from the key it kept bound (within contract version 9, AP
//            MobileApp D165-A), which the fake holds not: the page hands
//            it to setToken}; a keep that resolves true keeps the
//            user given as keepAs; without it the page has no login.
//            setToken, and login.fingerprint's token, end at the server
//            the session they replace, as the app does (POST
//            /api/v1/logout, a key the server refusing it with 400)
//   openLogin for kind "connect", what the prompt of open does at a
//            server with a kept login, a tap's (open(id, url), the rule
//            of contract version 5, its prompt simplified to every tap
//            there) and {login: true}'s: true (the default) or false, a
//            tap opening the page, at its card where false, and
//            {login: true} opening nothing for false; or
//            "error:<message>", the kept key refused and forgotten
//   keys     by server id, the key {user, id} its kept login holds, the
//            id 0 for a login kept before the id was (contract version 4)
//   unrevokable the ids of the servers whose key the server does not
//            revoke (it fails there)
//   refusing the ids of the servers that refuse the key's own revoke
//            (`401`, as for a key given a new secret elsewhere, AP
//            MobileApp D137-A): where one answers, Turn off says refused
//            and leaves the key's id from keys, with no code
//   sessionIds by server id, the session the app holds there as its last
//            check found it, {user, id} (contract version 5): where the app
//            forgets it without reaching the server, it is left in the
//            server's unended
//   probeMs  how long a probe takes, 30 ms by default
//   serversMs how long servers() takes, at once by default
//   holdServers true: servers() answers only once the test calls
//            window.__fakeBridge.answerServers() (the last held call)
//   codes    true for an app that keeps the revoke codes of what it leaves
//            (contract version 6): a key or a session it leaves is
//            pending, signOut, forget and remove say pending where one
//            waits, forgetAll names those servers, and session(id, url)
//            takes the server's pending entries first, as a server that
//            takes codes does, its entries gone from the list
//   contract the bridge's `version` for both kinds, 14 by default (the number
//            the app has now, so that a real app_contract.min is no notice on
//            every page; a test sets a lower one for an app older than a
//            server needs); for kind "connect", 6
//            leaves out version 7's about, exit and keep, 8 version 9's
//            takeNode, 9 version 10's backOpen, 11 version 12's readLink,
//            followLink, takeLink and appLink
//   links    by text, what readLink(text) answers (contract version 12):
//            the app reads the link's form (Link.kt), the fake answers what
//            the test gives, {node, ca, name, addresses} or {error}; null
//            for a text the map does not have
//   followed by address, what followLink answers, as links
//   linkKeys by address, the CA key's fingerprint the signed answer there carries
//            for a link's server, which linkKey(url, node, ca) compares with
//            the link's ca ({match}), "error:<message>" for an address that
//            proves nothing, and nothing for one the app does not ask (plain,
//            or written as a number): a match is kept, so that the save of a
//            new server with that link_ca pins it (ca_fingerprint), and one
//            without a match kept is refused, as the app's
//   appLinks by server id, what appLink(id, url) answers, as the app asks
//            the server with the session held: {link, qr}, {unsupported: true}
//            for a server before the link, "error:<message>", or nothing for
//            none
//   remoteOffers by server id, what remoteOffer(id, url) reads of the server's
//            link (contract version 12; AP ServerTrust v1.4, Block 13, D57-B):
//            the offer {address, host, unicode} the app's PublicOffer would
//            make of it, "error:<message>", or nothing for none; as the app,
//            the fake offers nothing to a server with a remote address, one
//            without a session or an address the user declined, which it keeps
//            in the tab's session storage, so that a reload of the page keeps
//            it, as the app's file does. remoteAnswer(id, address, yes, url)
//            saves the address as the server's remote for Yes and notes it
//            declined for No
//   signIn   the four calls by which the password confirms a new server
//            (docs/app.md, "The password confirms the server"): the messages
//            of OPAQUE go to the page's own server (api/v1/login/start and
//            /finish, without a purpose), so that the page opens a real
//            answer, and a server saved gets a session. {error: {start,
//            finish}: the code the call rejects with; ksf, ke2: what
//            signInStart answers in the server's place, which in another form
//            than the contract's arrives as `unreached`; user: the name
//            signInFinish answers, "" for one not read; failed: true for a
//            sign-in that failed after the check; removed: true for a server
//            removed from the list while signInFinish ran, which answers
//            {server, failed: true}; step: the pending step's
//            `second` in the server's place; holdStart, holdFinish: answered
//            when the test calls window.__fakeBridge.answerStart() or
//            answerFinish()}. A handle lives from a start until it is
//            finished or dropped, and a start meanwhile rejects with `busy`
//   pending  what takeLink answers in turn, the links of intents; a test
//            gives a further one with window.__fakeBridge.link(answer),
//            which sends the event "link"
//   holdNoLink true for a takeLink() with no link waiting to be answered
//            only at window.__fakeBridge.answerNoLink(), so that a link's
//            event can arrive before that answer
//   appVersion the app's version about() gives, "0.18.0-test" by default
//   canStrong false for a phone without a strong biometric enrolled, as
//            about()'s can says (true by default)
//   holdFront true: front() answers only once the test calls
//            window.__fakeBridge.answerFront(inFront); else true at once
//   coreNotDeleted true: core.deleteData() forgets the phone's entries and
//            rejects with the code not_deleted, the data left, as read at
//            each call
//   storeLogin keep(id, url, proof)'s answers in turn (Store login,
//            contract version 7): true (the default), the server's
//            session's user then its login, its key's id from keys;
//            false; "error:<message>"; or {asked: {user, way}}, a server
//            that asks for the password first (AP MobileApp, D162-A): a
//            keep without a proof rejects as the app's bridge passes the
//            refusal on, with the code password_needed and those params,
//            and one with a proof is true; a server without a session
//            refuses it. proofStart and proofFinish, the two messages of
//            the proof the page makes by OPAQUE, go to the page's own
//            server (api/v1/login/start and /finish), whatever
//            the server and the address, as the app's bridge carries them,
//            a refusal rejecting with its code and params. A user with a
//            second factor gets the pending step from proofFinish in place
//            of the proof, an object with second, pending, expires_at and
//            recovery_left, which proofSecond(id, url, pending, code)
//            answers with the proof or a further step (AP AppPages v1.1,
//            Block 5), each with skew, the server's clock less the phone's
//            in ms the app noted (config skew {<server id>: ms}, 0 by
//            default; Block 13). held {<server id>: token} is the session the app
//            holds at a server, which secondFactor(id, url) (GET api/v1/me)
//            and oneTimeCode(id, url, code, factorCode) (POST
//            api/v1/me/second-factor) use as their bearer
//
// The connect page's bridge is version 7: save keeps start at one server
// at most and turns it on for the first one added, as the adapters do,
// and a server's unrevoked as it was; trust notes trusted_at; open takes
// a server's lan or remote, alone or with #profile?key=<id> or one of the
// pages of the server's ☰ (#log, #programmes, #roomsettings, #cube, #system, #maintenance, #info, #me;
// AP AppPages v1.4, Block 20), and refuses
// any other URL; forget (Turn off) and signOut end the server's session;
// signOut answers {ended, pending}, ended true where it was given an address, pending where it was not and a revoke code is kept; open
// with {signIn: true} opens at once, without a prompt. Turning a
// login off, as Turn off, Forget all and Remove do, as the app's Revoker
// does: the key revoked where the server answers (an address given, or
// one of its addresses in answers, as the app looks for one) and is not
// unrevokable; else, with a key id from keys, left once in the server's
// unrevoked; else forgotten on the phone alone. forget answers
// {revoked, left, refused, pending}, forgetAll {revoked, left, local, refused} by server id, remove
// {revoked, keys, refused, refusedUnknown, sessions, local, pending} with keys and sessions the ids of the
// keys and the sessions still valid there, and refused the ids of the keys
// the server refused (D139-A), which an entry of unrevoked with refused: true is. A session the app forgets
// without reaching the server (Sign out without an address, Turn off,
// Forget all and Remove where the server does not answer) is left in the
// server's unended by its id in sessionIds; Remove signs out first. A
// session found (session) revokes the keys and the sessions left there for
// its user. takeNode (version 9; AP MobileApp v1.7, D164-C) takes on the
// server that answers at a server's addresses with the node given, as the
// app's TakeOn does: refused where the node saved answers at one of them,
// or none answers with the node given (answers, with the server's pinned
// fingerprint); else the server answered with the node taken, its login,
// its key, its session and the keys and sessions left there forgotten,
// its certificate kept.
// backOpen (version 10; AP AppPages v1.1, Block 3) keeps what the page says is
// open in window.__fakeBridge.backOpen, as the app's back callback is on
// exactly while it is true; window.__fakeBridge.back() presses the phone's
// Back as the app does: the event "back" sent to the page where the state
// says open, and where it does not, the app left, counted in
// window.__fakeBridge.left. It returns whether the event was sent.
// Every call is recorded in window.__fakeBridge.calls as [name, args…]
// (signInStart's without its ke1, signInFinish's without its handle and ke3,
// signInSecond's without its code, keep's proof only where one is given, proofStart's without its ke1,
// proofFinish's without its login and ke3, proofSecond's without its code,
// oneTimeCode's without its codes),
// and the servers, the settings and the token as they stand in
// window.__fakeBridge.
(() => {
  const cfg = window.__fakeBridgeConfig || {};
  const copy = (v) => (v === undefined ? null : JSON.parse(JSON.stringify(v)));
  const rec = {
    calls: [],
    probeIds: [], // the id of each probe's saved server, "" for none (version 11)
    servers: copy(cfg.servers || []),
    settings: copy(cfg.settings || { appearance: "system" }),
    token: cfg.token === undefined ? null : cfg.token,
    backOpen: false, // what the page last said is open (version 10)
    left: 0, // the times a Back found nothing open: the app left
    back() {
      if (!rec.backOpen) {
        rec.left += 1;
        return false;
      }
      window.dispatchEvent(new CustomEvent("massimo", { detail: { type: "back" } }));
      return true;
    },
  };
  window.__fakeBridge = rec;
  const call = (name, ...args) => rec.calls.push([name, ...copy(args)]);
  const later = (v, ms) => new Promise((resolve) => setTimeout(() => resolve(copy(v)), ms || 0));
  // refused rejects as the app's bridge passes a refusal of the server's
  // on: its words, its code and its params (contract version 7, D162-A).
  const refused = (message, code, params, ms) =>
    new Promise((_, reject) =>
      setTimeout(() => {
        const e = new Error(message);
        e.code = code;
        e.params = copy(params || {});
        reject(e);
      }, ms || 0),
    );
  // relay posts body to path at the page's own server (the connect page's
  // <base> is the server's root), as the app's bridge carries a proof's
  // message, and resolves what pick takes of the answer, or rejects with
  // the refusal's words, code and params.
  // relay posts body to the page's own server, with the bearer token where one is given, and picks the answer
  const relay = async (path, body, pick, token) => {
    const headers = { "Content-Type": "application/json" };
    if (token) headers.Authorization = "Bearer " + token;
    const resp = await fetch(path, { method: "POST", headers, body: JSON.stringify(body) });
    const o = await resp.json().catch(() => ({}));
    if (!resp.ok) return refused(o.error || "status " + resp.status, o.code || "", o.params, 0);
    return pick(o);
  };
  // proved is a proof's end as the app's bridge answers it (Bridge.kt proved): the proof, a string, or the pending step, its four fields and skew
  // the step also carries skew, the server's clock less the phone's the app noted, config skew {<server id>: ms} (AP AppPages, Block 13 (D25-A))
  const proved = (id) => (o) => (o.second ? { second: o.second, pending: o.pending, expires_at: o.expires_at || "", recovery_left: o.recovery_left || 0, skew: (cfg.skew || {})[id] || 0 } : o.proof);
  // taken is the TOTP codes the server took from this phone, as the app's TakenCodes keeps them (contract version 12; AP AppPages
  // v1.4, Block 17, D31-D): per server, six digits once the spaces are left out, 90 s on the page's own clock (which a test's
  // moved clock moves), 16 at most
  const taken = new Map();
  const digitsOf = (code) => {
    const d = String(code).replace(/\s+/g, "");
    return /^[0-9]{6}$/.test(d) ? d : "";
  };
  const took = (id, code) => {
    const d = digitsOf(code);
    if (!d) return;
    const m = taken.get(id) || new Map();
    taken.set(id, m);
    m.delete(d);
    m.set(d, Date.now());
    while (m.size > 16) m.delete(m.keys().next().value);
  };
  const wasTaken = (id, code) => {
    const d = digitsOf(code);
    const m = taken.get(id);
    if (!d || !m) return false;
    for (const [c, at] of m) if (Date.now() - at >= 90000) m.delete(c);
    return m.has(d);
  };
  // held is the session the app holds at server id, config held: never given to the page
  const held = (id) => (cfg.held || {})[id] || "";
  // answerOf resolves an answer, or rejects one of "error:<message>".
  const answerOf = (v, ms) => (typeof v === "string" && v.startsWith("error:") ? new Promise((_, reject) => setTimeout(() => reject(new Error(v.slice(6))), ms || 0)) : later(v, ms));
  // hold keeps the token t as the server's page's, returning the one it replaces.
  const hold = (t) => {
    const old = rec.token;
    rec.token = t;
    return old;
  };
  // replaced ends at the server a session the new token t replaces, as the
  // app does (POST /api/v1/logout with it): before the new one's check and
  // the answer, which wait for it (D127-A); a key the page held is not
  // ended, which the server refuses there with 400; nothing for null,
  // which forgets alone. It returns the request, which never rejects.
  const replaced = (old, t) => {
    if (t && old && old !== t) return fetch("api/v1/logout", { method: "POST", headers: { Authorization: "Bearer " + old } }).catch(() => {});
    return Promise.resolve();
  };

  if (cfg.kind === "server") {
    const api = {
      version: cfg.contract || 14,
      token() {
        call("token");
        return later(rec.token, 20);
      },
      async setToken(t) {
        call("setToken", t);
        const old = hold(t);
        if (!t) return later(null);
        // the session it replaces ended first, as the app does (D127-A), then the check before the answer
        await replaced(old, t);
        // as the app's check before its answer: what is left there revoked with the new token (D67-A)
        const left = cfg.revokeAtSignIn || { user: "", ids: [] };
        if (left.ms) await new Promise((resolve) => setTimeout(resolve, left.ms));
        for (const id of left.ids || []) {
          await fetch("api/v1/users/" + encodeURIComponent(left.user) + "/tokens/" + id, { method: "DELETE", headers: { Authorization: "Bearer " + t } });
        }
        return later({ revoked: left.ids || [] });
      },
    };
    if (cfg.proofs) {
      api.proof = (resync) => {
        call("proof", resync);
        const p = cfg.proofs.length > 1 ? cfg.proofs.shift() : cfg.proofs[0];
        if (p && p.w === "now") {
          const t = Math.floor((Date.now() + (p.off || 0)) / 1000);
          return later({ ...p, w: Math.floor((t - 30) / 30) });
        }
        return answerOf(p);
      };
    }
    if (cfg.login) {
      rec.status = copy(cfg.login.status || { can: true, user: "", ask: "start", plain: false });
      const keeps = copy(cfg.login.keep || [true]);
      api.login = {
        status() {
          call("login.status");
          return later(rec.status);
        },
        keep(trade) {
          call("login.keep", trade);
          const a = keeps.length > 1 ? keeps.shift() : keeps[0];
          if (a === true) rec.status.user = cfg.login.keepAs || "operator";
          // a login kept bound, its session traded for one of the key, which the page takes with setToken (D165-A)
          if (a === true && trade === true && cfg.login.traded) return later(cfg.login.traded, 30);
          return answerOf(a, 30);
        },
        off() {
          call("login.off");
          rec.status.user = "";
          rec.status.rebind = false;
          return later(true);
        },
        fingerprint() {
          call("login.fingerprint");
          // the session it resolves to kept as setToken would keep it, the one it replaces ended (docs/app.md)
          return answerOf(cfg.login.fingerprint === undefined ? null : cfg.login.fingerprint, 30).then(async (t) => {
            if (t) await replaced(hold(t), t);
            return t;
          });
        },
      };
      api.connect = () => {
        call("connect");
        return later(null);
      };
    }
    if (cfg.appEntries !== false) {
      // ☰'s two entries (contract version 5): the app's own page with this server's settings, or App settings
      api.openServerSettings = () => {
        call("openServerSettings");
        return later(null);
      };
      api.openAppSettings = () => {
        call("openAppSettings");
        return later(null);
      };
    }
    if (cfg.codeCalls !== false) {
      // the codes the server took (version 12), never recorded with their code; codeCalls false is an app before them
      api.codeTaken = (code) => {
        call("codeTaken");
        took("", code);
        return later(null);
      };
      api.codeWasTaken = (code) => {
        call("codeWasTaken");
        return later(wasTaken("", code));
      };
    }
    window.massimo = api;
    return;
  }

  // a config without password_reveal stands for a server with the setting off, which the answer says as false; the real probe reads a /healthz
  // without the field as on (ProberTest), the default here is off so that the other tests' dialogs keep no eye (AP AppPages v1.4, Block 18)
  const healthzFields = (a) => ({ password_reveal: a.password_reveal === true, app_min: a.app_min || 0, features: copy(a.features || {}), ...(a.maintenance ? { maintenance: true } : {}) });
  const answer = (url, fp, id) => {
    const a = (cfg.answers || {})[url];
    if (!a) return { url, ok: false, error: "connection refused" };
    // a plain address that redirects answers as its target does, over TLS
    if (!url.startsWith("https:") && !a.moved_to) return { url, ok: true, node: a.node || "", version: a.version || "", key_proof: a.key_proof === true, ...healthzFields(a) };
    const host = new URL(a.moved_to || url).hostname;
    const r = {
      url,
      fingerprint: a.fingerprint || "",
      self_signed: !!a.self_signed,
      subject: a.subject || "CN=" + host,
      issuer: a.issuer || (a.self_signed ? "CN=" + host : "CN=Test CA,O=Massimo Test"),
      names: copy(a.names || [host]),
      not_before: a.not_before || "2026-11-01T00:00:00Z",
      not_after: a.not_after || "2027-11-01T00:00:00Z",
    };
    if (a.ca) Object.assign(r, { ca: a.ca, ca_names: copy(a.ca_names || []), ca_addresses: copy(a.ca_addresses || []), ca_excluded: copy(a.ca_excluded || []) });
    if (a.moved_to) Object.assign(r, { moved_to: a.moved_to, moved_for_good: a.moved_for_good === true });
    const saved = id ? server(id) : null;
    // at the phone's own address the app pins the CA key of its add-on unasked (PhonePin): the page's fingerprint plays no
    // part, and a saved entry of another CA keeps its own
    const pinned = saved && saved.ca_fingerprint ? a.ca === saved.ca_fingerprint : atPhone(url) ? !!a.ca : a.fingerprint === fp;
    if (a.self_signed && !pinned) return Object.assign(r, { ok: false, trusted: false });
    return Object.assign(r, { ok: true, node: a.node || "", version: a.version || "", key_proof: a.key_proof === true }, healthzFields(a));
  };
  const server = (id) => rec.servers.find((x) => x.id === id);
  // atPhone says whether url is the address of the server on this phone, where the app pins its add-on's CA key
  const atPhone = (url) => url.startsWith("https://127.0.0.1:8099/");
  // shown is a server as the bridge answers it: with how a tap would open it, `opening` (within contract version 10; AP
  // AppPages v1.2, Block 12), as Opening.of works it out: a login kept and none held logs in, a session held and owed a trade
  // (cfg.owed, by server id) trades, one asked at each return asks, else the page opens; a test's own `opening` stands,
  // and a bridge before version 10 gives none
  const shown = (s) => {
    if (s.opening !== undefined || (cfg.contract || 11) < 10) return s;
    const kept = !!s.login;
    const held = !!s.session;
    const how = !kept ? "open" : !held ? "login" : (cfg.owed || {})[s.id] ? "trade" : s.ask === "return" ? "ask" : "open";
    return { ...s, opening: how };
  };
  // signedOut forgets the session the app holds for s, left by its id in
  // the server's unended, once, where the server was not reached.
  const signedOut = (s, reached) => {
    const held = (cfg.sessionIds || {})[s.id];
    if (s.session && !reached && held && held.id > 0) {
      s.unended = s.unended || [];
      if (!s.unended.some((x) => x.user === held.user && x.id === held.id)) s.unended.push(Object.assign(copy(held), cfg.codes ? { pending: true } : {}));
    }
    s.session = null;
  };
  // pending reports whether a key or a session left at s waits for its code (contract version 6).
  const pending = (s) => !!s && [...(s.unrevoked || []), ...(s.unended || [])].some((x) => x.pending === true);
  // keyKnown reports whether the key the login of s keeps has an id, so that a refused key's id is noted (D137-A).
  const keyKnown = (s) => !!s && ((cfg.keys || {})[s.id] || {}).id > 0;
  // turnOff turns a server's kept login off, as the app's Revoker does,
  // and says how its key went: "revoked", "left" (by its id, once, in the
  // server's unrevoked), "refused" (the server refused the key, which is
  // left by its id with no code where the id is known, D137-A) or "local";
  // the session signed out.
  const turnOff = (s, reached) => {
    const key = (cfg.keys || {})[s.id];
    s.login = "";
    s.login_key = 0;
    signedOut(s, reached);
    if (reached && (cfg.refusing || []).includes(s.id)) {
      if (key && key.id > 0) {
        s.unrevoked = s.unrevoked || [];
        if (!s.unrevoked.some((k) => k.user === key.user && k.id === key.id)) s.unrevoked.push(Object.assign(copy(key), { refused: true }));
      }
      return "refused";
    }
    if (reached && !(cfg.unrevokable || []).includes(s.id)) return "revoked";
    if (!key || !(key.id > 0)) return "local";
    s.unrevoked = s.unrevoked || [];
    if (!s.unrevoked.some((k) => k.user === key.user && k.id === key.id)) s.unrevoked.push(Object.assign(copy(key), cfg.codes ? { pending: true } : {}));
    return "left";
  };
  // reached reports whether the app reaches s: at url where the page gave
  // one, else at an address that answers, as the app looks for one.
  const reached = (s, url) => !!url || !!((cfg.answers || {})[s.lan] || (cfg.answers || {})[s.remote]);
  // opens reports whether open may load url for s: its lan or remote,
  // alone or with My profile's fragment that marks a key, a page of ☰ or an invitation's (ServerStore.opening).
  const opens = (s, url) => {
    const at = url.indexOf("#");
    const base = at < 0 ? url : url.slice(0, at);
    if (!base || (base !== s.lan && base !== s.remote)) return false;
    return at < 0 || /^((invite=([a-z2-7]{5}-[a-z2-7]{5})?&)?user=[a-z0-9]([a-z0-9._'-]|%40|%2B){0,253}|profile\?key=[1-9][0-9]{0,14}|log|programmes|roomsettings|cube|system|maintenance|info|me)$/.test(url.slice(at + 1));
  };
  // declined are the public addresses the user declined for the server id, kept in the tab's session storage; [add] notes one more
  const declined = (id, add) => {
    const all = JSON.parse(sessionStorage.getItem("__fakeDeclined") || "{}");
    if (add) {
      all[id] = [...(all[id] || []), add];
      sessionStorage.setItem("__fakeDeclined", JSON.stringify(all));
    }
    return all[id] || [];
  };
  let seq = 0;
  const stores = copy(cfg.storeLogin || [true]);
  // signingOut answers a sign-out and applies it when it answers: 30 ms after the call or, with holdSignOut, when the test
  // says; with a failure (fails.signOut) it rejects and the session stays
  const signingOut = (fail, hold, apply) => {
    const answer = () => {
      if (fail) return Promise.reject(new Error(fail));
      return Promise.resolve(copy(apply()));
    };
    if (!cfg.holdSignOut) return later(null, 30).then(answer);
    return new Promise((resolve, reject) => hold(() => answer().then(resolve, reject)));
  };
  // answering answers a call after 30 ms or, held, when the test calls rec[name]; answer says what it resolves or rejects with
  const answering = (hold, name, answer, ms = 30) => {
    if (!hold) return later(null, ms).then(answer);
    return new Promise((resolve, reject) => {
      rec[name] = () => answer().then(resolve, reject);
    });
  };
  // saved answers a save at once or, with holdSave, when the test says; with saveError it rejects
  const saved = (s) =>
    answering(cfg.holdSave, "answerSave", () => (cfg.saveError ? Promise.reject(new Error(cfg.saveError)) : Promise.resolve(copy(s))), 0);
  // the sign-in at a server not saved yet: the live handle and what its start was given
  let handle = null;
  const signIn = cfg.signIn || {};
  // only cert_dates and save_failed have a message to show; every other code's message is the code itself
  const coded = (code) => refused(code === "cert_dates" || code === "save_failed" ? "the app's text of " + code : code, code, null, 20);
  // forfeit ends at the page's server a sign-in the page did not finish, as the app's drop does: 64 zero bytes as KE3
  const forfeit = (login) => relay("api/v1/login/finish", { login, ke3: "A".repeat(86) }, (o) => o).catch(() => undefined);
  const signInFinished = (at, name, addresses, o) => {
    const a = (cfg.answers || {})[at.url] || {};
    const node = a.node || at.node;
    // listed names the saved server in its params, the app's own data; signIn.listed, where set, is what the params are
    const kept = node && rec.servers.find((x) => x.node === node);
    if (kept) return refused("listed", "listed", signIn.listed === undefined ? { id: kept.id } : signIn.listed, 20);
    const s = { id: "new" + ++seq, name, node, lan: "", remote: "", fp: a.fingerprint || "", ca_fingerprint: a.ca || at.ca, login: "", login_key: 0,
      ask: "start", push: false, start: rec.servers.length === 0, session: null, trusted_at: "2026-11-20T12:00:00Z", unrevoked: [], unended: [] };
    for (const u of [at.url, ...addresses]) {
      if (!u.startsWith("https:")) continue;
      const where = /^https:\/\/(127\.|10\.|192\.168\.|[^/]*\.local[:/])/.test(u) ? "lan" : "remote";
      s[where] = s[where] || u;
    }
    if (signIn.removed) return Promise.resolve({ server: copy(s), failed: true });
    rec.servers.push(s);
    if (signIn.failed || !o) return Promise.resolve({ server: copy(s), failed: true });
    const second = signIn.step || o.second;
    if (second) return Promise.resolve({ server: copy(s), step: { second, pending: o.pending, expires_at: o.expires_at || "", recovery_left: o.recovery_left || 0, skew: 0 } });
    s.session = signIn.user === undefined ? at.user : signIn.user;
    return Promise.resolve({ server: copy(s), user: s.session });
  };
  // held answers when the test says, under rec[name], else at once
  const heldFor = (on, name, answer) => {
    if (!on) return later(null, 20).then(answer);
    return new Promise((resolve, reject) => {
      rec[name] = () => answer().then(resolve, reject);
    });
  };
  window.massimo = {
    version: cfg.contract || 14,
    signInStart(url, user, ke1, node, ca) {
      call("signInStart", url, user, node, ca);
      const code = (signIn.error || {}).start;
      return heldFor(signIn.holdStart, "answerStart", () => {
        if (code) return coded(code);
        if (handle) return coded("busy");
        return relay("api/v1/login/start", { user, ke1 }, (o) => o).then((o) => {
          const ksf = signIn.ksf || o.ksf;
          const ke2 = signIn.ke2 || o.ke2;
          // signIn.unfiltered hands the page what the app would refuse, for the page's own check
          if (!signIn.unfiltered && (!/^m=\d+,t=\d+,p=\d+$/.test(ksf) || !/^[A-Za-z0-9_-]{427}$/.test(ke2))) return forfeit(o.login).then(() => coded("unreached"));
          handle = { id: o.login, url, user, node, ca };
          return { handle: o.login, ke2, ksf };
        }, () => coded("unreached"));
      });
    },
    signInFinish(id, ke3, name, addresses) {
      call("signInFinish", name, addresses);
      const at = handle && handle.id === id ? handle : null;
      handle = null;
      const code = (signIn.error || {}).finish;
      return heldFor(signIn.holdFinish, "answerFinish", () => {
        if (!at) return coded("expired");
        // the server's sign-in ends either way, so that it holds the address for no other start
        if (code) return relay("api/v1/login/finish", { login: id, ke3 }, (o) => o).then(() => coded(code), () => coded(code));
        return relay("api/v1/login/finish", { login: id, ke3 }, (o) => o).then(
          (o) => signInFinished(at, name, addresses, o),
          () => signInFinished(at, name, addresses, null),
        );
      });
    },
    signInDrop(id) {
      call("signInDrop");
      if (!handle || handle.id !== id) return later(null, 20);
      handle = null;
      // dropped counts the drops the server has taken: a test ends only then, else the server holds the address
      return forfeit(id).then(() => {
        rec.dropped = (rec.dropped || 0) + 1;
        return null;
      });
    },
    signInSecond(id, url, pending, code) {
      call("signInSecond", id, url, pending);
      return relay("api/v1/login/second", { pending, code }, (o) => {
        if (o.second) return { step: { second: o.second, pending: o.pending, expires_at: o.expires_at || "", recovery_left: o.recovery_left || 0, skew: 0 } };
        const s = server(id);
        if (s) s.session = "operator";
        return { user: (s || {}).session || "" };
      });
    },
    servers() {
      call("servers");
      if (!cfg.holdServers) return later(rec.servers.map(shown), cfg.serversMs);
      return new Promise((resolve) => {
        rec.answerServers = () => resolve(rec.servers.map(shown));
      });
    },
    save(input) {
      call("save", input);
      const s = copy(input);
      if (cfg.saveError) return saved(null);
      const old = server(s.id);
      // as the app's ServerStore: a server with a CA keeps its node, and no second record has the node of one (D39-D)
      const hasCA = (x) => !!(x.ca_fingerprint || x.ca_learned);
      const nodeOf = old ? old.node || "" : "";
      if (s.node && s.node !== nodeOf && rec.servers.some((x) => x.id !== s.id && x.node === s.node && hasCA(x))) {
        return refused("The app trusts a certificate authority (CA) for this server.", "ca_kept", null, 20);
      }
      if (old && nodeOf && s.node !== nodeOf && hasCA(old)) return refused("The app trusts a certificate authority (CA) for this server.", "ca_kept", null, 20);
      s.start = s.start === true || (!old && rec.servers.length === 0);
      // as the app's PhonePin: a server saved at the phone's own address is pinned to the CA key its add-on names
      const phone = [s.lan, s.remote].find((u) => u && atPhone(u));
      const own = phone && ((cfg.answers || {})[phone] || {}).ca;
      if (own && !(old && old.ca_fingerprint)) s.ca_fingerprint = own;
      if (s.start) for (const x of rec.servers) x.start = false;
      if (old) {
        s.fp = old.fp;
        s.login = old.login || "";
        s.login_key = old.login_key || 0;
        s.session = old.session || null;
        s.trusted_at = old.trusted_at || "";
        s.unrevoked = old.unrevoked || [];
        s.unended = old.unended || [];
        Object.assign(old, s);
        return saved(shown(old));
      }
      s.id = "new" + ++seq;
      s.fp = "";
      s.login = "";
      s.login_key = 0;
      s.session = null;
      s.trusted_at = "";
      s.unrevoked = [];
      s.unended = [];
      // as the app's save: a link_ca the app did not prove saves nothing, and one it did is pinned as confirmed
      if (s.link_ca) {
        if (!(rec.linked || {})[s.node + "|" + s.link_ca]) return answerOf("error:The app cannot do that.", 20);
        s.ca_fingerprint = s.link_ca;
        s.trusted_at = cfg.trustedAt || "2026-11-20T12:00:00Z";
        delete s.link_ca;
      }
      rec.servers.push(s);
      return saved(shown(s));
    },
    remove(id, url) {
      call("remove", id, url);
      const fail = (cfg.fails || {}).remove; // decided at the call, said where the call answers
      if (fail) return answering(cfg.holdRemove, "answerRemove", () => Promise.reject(new Error(fail)), 20);
      const s = server(id);
      let went = "";
      if (s && s.login) went = turnOff(s, reached(s, url));
      else if (s) signedOut(s, reached(s, url)); // signed out first (D69-A)
      const keys = s ? (s.unrevoked || []).filter((k) => k.refused !== true).map((k) => k.id) : [];
      const refused = s ? (s.unrevoked || []).filter((k) => k.refused === true).map((k) => k.id) : []; // D139-A
      const sessions = s ? (s.unended || []).map((x) => x.id) : [];
      rec.servers = rec.servers.filter((x) => x.id !== id);
      const answer = { revoked: went === "revoked", keys, refused, refusedUnknown: went === "refused" && !keyKnown(s), sessions, local: went === "local", pending: !!cfg.codes && pending(s) };
      return answering(cfg.holdRemove, "answerRemove", () => Promise.resolve(copy(answer)));
    },
    discover(ms) {
      call("discover", ms);
      (cfg.found || []).forEach((service, i) => {
        setTimeout(() => window.dispatchEvent(new CustomEvent("massimo", { detail: { type: "found", service: copy(service) } })), 50 * (i + 1));
      });
      return later(null, 50 * ((cfg.found || []).length + 2));
    },
    probe(urls, fp, id) {
      call("probe", urls, fp);
      rec.probeIds.push(id || "");
      const answers = () => {
        const results = urls.map((u) => answer(u, fp, id));
        const saved = id ? server(id) : null;
        // as the app's Bridge.withLearned: the box's learned addresses where the public one is asked and none answers
        if (saved && urls.includes(saved.remote) && !results.some((r) => r.ok && r.node === saved.node)) {
          for (const u of saved.home || []) {
            const r = answer(u, fp, id);
            if (r.ok && r.node === saved.node) results.push(r);
          }
        }
        return results;
      };
      if (cfg.holdProbe) {
        return new Promise((resolve) => {
          rec.heldProbes = rec.heldProbes || [];
          rec.heldProbes.push(() => resolve(answers()));
          rec.releaseProbes = () => {
            const held = rec.heldProbes;
            rec.heldProbes = [];
            for (const f of held) f();
          };
        });
      }
      return later(answers(), cfg.probeMs || 30);
    },
    trust(id, fp, added) {
      if (added) call("trust", id, fp, true);
      else call("trust", id, fp);
      const s = rec.servers.find((x) => x.id === id);
      if (!s) return Promise.reject(new Error("no such server"));
      // as the app's ServerStore: a certificate the pinned CA signed changes nothing; any other trust of a server with a CA,
      // confirmed or learned, is refused (D39-D)
      const signed = Object.values(cfg.answers || {}).some((a) => a.fingerprint === fp && a.ca && a.ca === s.ca_fingerprint);
      if (signed) return later(null);
      if (s.ca_fingerprint || s.ca_learned) return refused("The app trusts a certificate authority (CA) for this server.", "ca_kept", null, 20);
      s.fp = fp;
      const seen = Object.values(cfg.answers || {}).find((a) => a.fingerprint === fp && a.ca);
      if (seen) s.ca_fingerprint = seen.ca;
      s.trusted_at = cfg.trustedAt || "2026-11-20T12:00:00Z";
      return later(null);
    },
    open(id, url, opts) {
      if (opts) call("open", id, url, opts);
      else call("open", id, url);
      const target = server(id);
      if (!target || !opens(target, url)) return answerOf("error:That address is not one of the server's.", 20);
      // the app's Server.otherCa: the link's CA key against the one confirmed or learned (cfg.learned, by id, never the page's)
      const held = target.ca_fingerprint || (cfg.learned || {})[id];
      if (opts && opts.ca && held && opts.ca !== held) return refused("That address is not one of the server's.", "ca_other", null, 20);
      const no = (cfg.fails || {}).open;
      if (no) return refused(no.error, no.code, null, 20);
      if (opts && opts.signIn) return later(true); // the sign-in card, no prompt
      // a tap's rule: no opts, or an invitation's {ca} alone
      if (opts && opts.ca) opts = undefined;
      if (!target.login || (opts && !opts.login)) return later(true);
      const a = cfg.openLogin === undefined ? true : cfg.openLogin;
      if (typeof a === "string") target.login = ""; // a key the server refused is forgotten
      if (typeof a === "string" || (opts && opts.login)) return answerOf(a, 30);
      return later(true, 30); // a tap: the page, signed in or at its card
    },
    forget(id, url) {
      call("forget", id, url);
      const fail = (cfg.fails || {}).forget;
      if (fail) return answering(cfg.holdForget, "answerForget", () => Promise.reject(new Error(fail)), 20);
      const s = server(id);
      const went = s && s.login ? turnOff(s, reached(s, url)) : "local"; // Turn off signs out too
      const answer = { revoked: went === "revoked", left: went === "left", refused: went === "refused", pending: went !== "revoked" && went !== "refused" && pending(s) };
      return answering(cfg.holdForget, "answerForget", () => Promise.resolve(copy(answer)));
    },
    forgetAll() {
      call("forgetAll");
      const res = { revoked: [], left: [], local: [], pending: [], refused: [] };
      for (const s of rec.servers) {
        if (s.login) res[turnOff(s, reached(s, ""))].push(s.id); // at the address that answers; "refused" is its own list (D139-A)
        if (pending(s)) res.pending.push(s.id);
      }
      return later(res, 30);
    },
    session(id, url) {
      call("session", id, url);
      const s = server(id);
      if (s && cfg.codes) {
        // the codes first, at the address that answered: taken, their entries gone from the list
        s.unrevoked = (s.unrevoked || []).filter((k) => k.pending !== true);
        s.unended = (s.unended || []).filter((x) => x.pending !== true);
      }
      const found = cfg.sessions && id in cfg.sessions ? cfg.sessions[id] : s ? s.session || null : null;
      if (s && typeof found !== "string") s.session = null; // refused: forgotten
      if (s && typeof found === "string" && !found.startsWith("error:")) {
        s.session = found;
        // what the app's check found the session may do (`capabilities`): the test's, by server id, else what the server entry has
        if (cfg.checked && id in cfg.checked) s.capabilities = copy(cfg.checked[id]);
        s.unrevoked = (s.unrevoked || []).filter((k) => k.user !== found); // revoked with that session
        s.unended = (s.unended || []).filter((x) => x.user !== found);
      }
      return answerOf(found, cfg.sessionMs || 20);
    },
    signOut(id, url) {
      call("signOut", id, url);
      const fail = (cfg.fails || {}).signOut; // decided at the call
      const s = server(id);
      return signingOut(fail, (cb) => (rec.answerSignOut = cb), () => {
        if (s) signedOut(s, !!url);
        return { ended: !!url, pending: !url && pending(s) };
      });
    },
    signOutAll() {
      call("signOutAll");
      return signingOut((cfg.fails || {}).signOutAll, (cb) => (rec.answerSignOutAll = cb), () => {
        for (const s of rec.servers) signedOut(s, reached(s, ""));
        return null;
      });
    },
    settings() {
      call("settings");
      if (!cfg.holdSettings) return answerOf(rec.settings);
      return new Promise((resolve) => {
        rec.answerSettings = () => resolve(answerOf(rec.settings));
      });
    },
    saveSettings(input) {
      call("saveSettings", input);
      if (cfg.saveSettingsError) return answerOf("error:" + cfg.saveSettingsError, 20);
      rec.settings = { appearance: input.appearance };
      return later(rec.settings, 20);
    },
  };
  if (!(cfg.contract < 12)) {
    // version 12: the link that adds a server (AP ServerTrust, "The link and its code")
    rec.pending = copy(cfg.pending || []);
    rec.link = (v) => {
      rec.pending.push(v);
      window.dispatchEvent(new CustomEvent("massimo", { detail: { type: "link" } }));
    };
    Object.assign(window.massimo, {
      readLink(text) {
        call("readLink", text);
        return later((cfg.links || {})[text] || null);
      },
      followLink(address) {
        call("followLink", address);
        return later((cfg.followed || {})[address] || null);
      },
      takeLink() {
        call("takeLink");
        if (rec.pending.length || !cfg.holdNoLink) return later(rec.pending.length ? rec.pending.shift() : null);
        return new Promise((resolve) => {
          rec.answerNoLink = () => resolve(null);
        });
      },
      linkKey(url, node, ca) {
        call("linkKey", url, node, ca);
        const key = (cfg.linkKeys || {})[url];
        if (typeof key === "string" && key.startsWith("error:")) return answerOf(key, 20);
        if (!key) return later(null, 20);
        if (key === ca) (rec.linked = rec.linked || {})[node + "|" + ca] = true;
        return later({ match: key === ca }, 20);
      },
      appLink(id, url) {
        call("appLink", id, url);
        return answerOf((cfg.appLinks || {})[id] || null, 20);
      },
      remoteOffer(id, url) {
        call("remoteOffer", id, url);
        const s = server(id);
        const offer = (cfg.remoteOffers || {})[id] || null;
        if (typeof offer === "string") return answerOf(offer, 20);
        if (!s || s.remote || !s.session || !offer || declined(id).includes(offer.address)) return later(null, 20);
        return later(offer, 20);
      },
      remoteAnswer(id, address, yes, url) {
        call("remoteAnswer", id, address, yes, url);
        const s = server(id);
        if (!s) return answerOf("error:There is no such server in the app.", 20);
        if (!yes) {
          declined(id, address);
          return later(null, 20);
        }
        if (s.remote) return later(shown(s), 20);
        s.remote = address;
        return later(shown(s), 20);
      },
    });
  }
  if (!(cfg.contract < 7)) {
    // version 7: the app's version, Exit and Store login (AP MobileApp, Block 19)
    Object.assign(window.massimo, {
      front() {
        call("front");
        if (!cfg.holdFront) return later(true, 20);
        return new Promise((resolve) => {
          rec.answerFront = resolve;
        });
      },
      about() {
        call("about");
        return later({ version: cfg.appVersion || "0.18.0-test", can: cfg.canStrong !== false });
      },
      exit() {
        call("exit");
        return later(null);
      },
      keep(id, url, proof) {
        if (proof) call("keep", id, url, proof);
        else call("keep", id, url);
        const s = server(id);
        if (!s || !s.session) return answerOf("error:Not signed in: sign in with your password first.", 20);
        if (url !== s.lan && url !== s.remote) return answerOf("error:That address is not one of the server's.", 20);
        let a = stores.length > 1 ? stores.shift() : stores[0];
        if (a && typeof a === "object" && a.asked) {
          if (!proof) return refused("The server asks for the password again first.", "password_needed", a.asked, 30);
          a = true;
        }
        const apply = () => {
          if (a === true) {
            s.login = s.session;
            s.login_key = ((cfg.keys || {})[id] || {}).id || 0;
          }
        };
        if (!cfg.holdKeep) {
          apply();
          return answerOf(a, 30);
        }
        // held: applied and answered when the test says, the last held call's
        return new Promise((resolve, reject) => {
          rec.answerKeep = () => {
            apply();
            answerOf(a, 0).then(resolve, reject);
          };
        });
      },
      // the proof's two messages (D162-A), carried to the page's own server
      proofStart(id, url, user, ke1) {
        call("proofStart", id, url, user);
        return relay("api/v1/login/start", { user, ke1, purpose: "proof" }, (o) => ({ login: o.login, ke2: o.ke2, ksf: o.ksf, v1: !!o.v1 }));
      },
      proofFinish(id, url, login, ke3) {
        call("proofFinish", id, url);
        return relay("api/v1/login/finish", { login, ke3 }, proved(id));
      },
      // the code of the second factor a proof's pending step asks for (AP AppPages v1.1, Block 5): the proof, or a further step
      proofSecond(id, url, pending, code) {
        call("proofSecond", id, url, pending);
        // as Bridge.kt does (TakenCodes.relayed): an answer that is no refusal records the code, a 2fa_wrong for a code on the record carries used
        return relay("api/v1/login/second", { pending, code }, proved(id)).then(
          (r) => {
            took(id, code);
            return r;
          },
          (e) => {
            if (e.code === "2fa_wrong" && wasTaken(id, code)) e.params = { ...e.params, used: true };
            throw e;
          },
        );
      },
      // whether the user of the session the app holds at the server has a second factor (GET api/v1/me with it)
      async secondFactor(id, url) {
        call("secondFactor", id, url);
        const resp = await fetch("api/v1/me", { headers: { Authorization: "Bearer " + held(id) } });
        const o = await resp.json().catch(() => ({}));
        if (!resp.ok) return refused(o.error || "status " + resp.status, o.code || "", o.params, 0);
        return !!(o.user && o.user.second_factor);
      },
      // the one-time code of a user without a password, with the factor's code where the user has one: the proof and the next code
      oneTimeCode(id, url, code, factorCode) {
        call("oneTimeCode", id, url);
        const body = { code, proof: true };
        if (factorCode) body.factor_code = factorCode;
        return relay("api/v1/me/second-factor", body, (o) => o, held(id));
      },
    });
  }
  if (!(cfg.contract < 9)) {
    // version 9: the take-on of another server at a server's addresses, the app's words for a refusal (res/values/strings.xml)
    window.massimo.takeNode = (id, node) => {
      call("takeNode", id, node);
      const s = server(id);
      if (!s) return answerOf("error:There is no such server in the app.", 20);
      const want = String(node || "").trim();
      if (!want) return answerOf("error:The page asked the app for something it does not know.", 20);
      if (want === s.node) return later(shown(s), 20);
      const results = [s.lan, s.remote].filter(Boolean).map((u) => answer(u, s.fp));
      if (results.some((r) => r.ok && r.node === s.node)) {
        return answerOf("error:The server saved answers at one of its addresses again: there is nothing to take on.", 30);
      }
      if (!results.some((r) => r.ok && r.node === want)) {
        return answerOf("error:No server answers at the server's addresses with that id now. Check again, then try again.", 30);
      }
      Object.assign(s, { node: want, login: "", login_key: 0, session: null, unrevoked: [], unended: [] });
      return later(shown(s), 30);
    };
  }
  if (!(cfg.contract < 10)) {
    // version 10: whether anything is open on the page, which the app's Back follows
    window.massimo.backOpen = (open) => {
      call("backOpen", open);
      rec.backOpen = open === true;
      return later(null);
    };
  }
  if (cfg.push) window.massimo.push = {};
  if (cfg.core) {
    // the server on the phone (within contract version 13; AP MobileApp v2.0, Block 7), as docs/app.md says the adapter answers
    const st = Object.assign({ addon: "ok", needs_setup: false, owner: true, mode: "off", lan: false, boot: false, running: false, starting: false, address: "", url: "", version: "v0.0.0-test", error: "", notifications: true, battery: true }, copy(cfg.core));
    rec.core = st;
    // the status as the adapter gives it: the state held, or, where the add-on is not fine, nothing on and nothing said but which way it is not
    const view = () =>
      st.addon === "ok"
        ? copy(st)
        : { addon: st.addon, needs_setup: false, owner: false, mode: "off", lan: false, boot: false, running: false, starting: false, address: "", url: "", version: "", error: "", notifications: false, battery: false };
    rec.coreEvent = () => window.dispatchEvent(new CustomEvent("massimo", { detail: { type: "core", status: view() } }));
    const MODES = ["off", "foreground", "permanent"];
    // the status names the server's CA key once there is one, as the answer at the loopback has it
    const named = () => {
      const ca = ((cfg.answers || {})["https://127.0.0.1:8099/"] || {}).ca;
      if (ca) st.ca = ca;
    };
    const noAddon = () => refused("Massimo Server is not available on this phone.", "err_no_addon", {}, 20);
    // one call that changes the state: its rejection (a refusal of the argument as the bridge's err_bad_call, no add-on, or the test's failure),
    // the state set, and its answer at once or where the test says (holdCore); the answer is the status as it stands then
    const change = (name, bad, apply) => {
      const e = bad ? Object.assign(new Error("The page asked the app for something it does not know."), { code: "err_bad_call" }) : null;
      if (e) return new Promise((_, reject) => setTimeout(() => reject(e), 20));
      if (st.addon !== "ok") return noAddon();
      const fail = (cfg.coreFails || {})[name];
      if (fail) return answerOf("error:" + fail, 20);
      apply();
      if (!cfg.holdCore) return later(view(), 20);
      return new Promise((resolve) => {
        rec.answerCore = (status) => resolve(copy(status || view()));
      });
    };
    // one of the calls that opens something of the phone's and answers nothing
    const opens = (name) => {
      const fail = (cfg.coreFails || {})[name];
      return fail ? answerOf("error:" + fail, 20) : later(null, 20);
    };
    // a write of the server's users: refused as the test says (coreFails), else the answer it gives, the state then changed
    const write = (name, apply) => {
      if (st.addon !== "ok") return noAddon();
      const fail = (cfg.coreFails || {})[name];
      if (fail) return answerOf("error:" + fail, 20);
      const answer = copy((cfg.coreAnswers || {})[name] || {});
      apply(answer);
      return later(answer, 20);
    };
    window.massimo.core = {
      status() {
        call("core.status");
        const fail = (cfg.coreFails || {}).status;
        if (fail) return answerOf("error:" + fail, 20);
        // the state as it is when the app is asked, answered a moment later; coreAnswered counts the answers, for a test that
        // waits for one that an event overtook
        return later(view(), 20).then((v) => {
          rec.coreAnswered = (rec.coreAnswered || 0) + 1;
          return v;
        });
      },
      setMode(mode) {
        call("core.setMode", mode);
        return change("setMode", !MODES.includes(mode), () => {
          st.mode = mode;
          st.error = "";
          st.running = mode !== "off";
          st.starting = false;
          st.address = st.running ? "127.0.0.1:8099" : "";
          st.url = st.running ? "https://127.0.0.1:8099/" : "";
          if (st.running) named();
        });
      },
      setLan(on) {
        call("core.setLan", on);
        return change("setLan", typeof on !== "boolean", () => {
          st.lan = on;
        });
      },
      setBoot(on) {
        call("core.setBoot", on);
        return change("setBoot", typeof on !== "boolean", () => {
          st.boot = on;
        });
      },
      setMaintenance(on) {
        call("core.setMaintenance", on);
        if (typeof on !== "boolean") return refused("The page asked the app for something it does not know.", "err_bad_call", {}, 20);
        if (st.addon !== "ok") return noAddon();
        const fail = (cfg.coreFails || {}).setMaintenance;
        if (fail) return answerOf("error:" + fail, 20);
        st.maintenance = on;
        return later(on ? { on, since: "2026-11-01T12:00:00Z" } : { on }, 20);
      },
      users() {
        call("core.users");
        if (st.addon !== "ok") return noAddon();
        const fail = (cfg.coreFails || {}).users;
        return fail ? answerOf("error:" + fail, 20) : later(st.owner ? copy(cfg.coreUsers || ["anna", "bert"]) : [], 20);
      },
      createOwner(name, password) {
        call("core.createOwner", name, password);
        return write("createOwner", (a) => {
          if (!a.refused || a.refused === "owner_exists") {
            Object.assign(st, { owner: true, deletable: true });
            named();
          }
        });
      },
      setPassword(name, password, secondFactorOff) {
        call("core.setPassword", name, password, secondFactorOff);
        return write("setPassword", () => {});
      },
      install() {
        call("core.install");
        return opens("install");
      },
      deleteData() {
        call("core.deleteData");
        if (st.addon !== "ok") return noAddon();
        if (st.mode !== "off") return refused("Turn the server on this phone off first.", "err_core_not_off", {}, 20);
        const fail = (cfg.coreFails || {}).deleteData;
        if (fail) return answerOf("error:" + fail, 20);
        const left = !!cfg.coreNotDeleted;
        Object.assign(st, { owner: false, deletable: left, lan: false, boot: false });
        // the adapter forgets its entries of the server on this phone: at the loopback, or with the CA key it named
        const ca = st.ca;
        delete st.ca;
        rec.servers = rec.servers.filter((s) => !(ca && s.ca_fingerprint === ca) && ![s.lan, s.remote].some((u) => /^https?:\/\/127\.0\.0\.1:8099\//.test(u || "")));
        if (left) return refused("The data could not all be deleted.", "not_deleted", {}, 20);
        return later(view(), 20);
      },
      setup() {
        call("core.setup");
        return st.addon === "ok" ? opens("setup") : noAddon();
      },
    };
  }
})();
