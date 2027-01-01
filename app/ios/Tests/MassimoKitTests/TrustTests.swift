// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import XCTest

@testable import MassimoKit

private let node = "node-a"

/// Notes is what the app was told to keep.
private final class Notes: Learnt {
    private let lock = NSLock()
    private var all: [String] = []

    var got: [String] {
        lock.lock()
        defer { lock.unlock() }
        return all
    }

    func clear() {
        lock.lock()
        all = []
        lock.unlock()
    }

    private func add(_ note: String) {
        lock.lock()
        all.append(note)
        lock.unlock()
    }

    func pinned(id: String, ca: String) { add("pinned \(id) \(ca)") }
    func newKey(id: String, ca: String) { add("newKey \(id) \(ca)") }
    func learned(id: String, node: String, base: String, ca: String) -> Bool {
        add("learned \(id) \(ca)")
        return true
    }
    func answeredCert(id: String, origin: String) { add("cert \(id) \(origin)") }
    func moved(id: String, from: String, to: String, permanent: Bool) { add("moved \(id) \(from) \(to) \(permanent)") }
}

/// What the app asks of an address before it sends anything it holds there,
/// against servers on the loopback with certificates made here, as
/// TrustTest.kt's.
final class TrustTests: XCTestCase {
    private var box: TestCerts.Made!
    private var other: TestCerts.Made!
    private var signer: TestCerts.Made!
    private var sites: [TlsSite] = []
    private var directory: URL!
    private let notes = Notes()
    private let texts = Texts { $0 }
    // the certificates the phone's own authorities vouch for in a test
    private var vouched: Set<Data> = []
    private lazy var system: SystemTrust = { [unowned self] chain, _ in vouched.contains(Trust.der(chain[0])) }

    override func setUpWithError() throws {
        box = try TestCerts.box()
        other = try TestCerts.box("deadbeef")
        signer = try TestCerts.proofCert(box)
        directory = try TestCerts.directory()
    }

    override func tearDownWithError() throws {
        sites.forEach { $0.stop() }
        try FileManager.default.removeItem(at: directory)
    }

    private func site(_ leaf: TestCerts.Made?, _ ca: TestCerts.Made? = nil, host: String = "127.0.0.1", plainCa: Bool = false) throws -> TlsSite {
        let s = try TlsSite(leaf: leaf, ca: ca, host: host, box: box, signer: signer, node: node)
        sites.append(s)
        return s
    }

    // a server under the box's CA, its chain shown
    private func boxed(_ ca: TestCerts.Made? = nil) throws -> TlsSite {
        let ca: TestCerts.Made = ca ?? box
        return try site(try TestCerts.leaf(ca), ca)
    }

    private func prober(_ proven: Proven = Proven(), learnt: Learnt? = nil, texts: Texts? = nil) -> Prober {
        Prober(userAgent: "Massimo/test", texts: texts ?? self.texts, system: system, proven: proven, learnt: learnt ?? notes)
    }

    private func api(_ proven: Proven = Proven()) -> ServerApi {
        ServerApi(userAgent: "Massimo/test", system: system, proven: proven, learnt: notes)
    }

    private func probe(_ site: TlsSite, _ pin: Pin?, _ with: Prober? = nil) async -> ProbeResult {
        await (with ?? prober()).probe([site.base], pin: pin)[0]
    }

    private func caPin(_ ca: TestCerts.Made? = nil) -> Pin {
        Pin(fp: "SHA256:" + Array(repeating: "AB", count: 32).joined(separator: ":"), ca: (ca ?? box).ca, node: node, id: "s1")
    }

    func testAServerUnderItsCaIsReadAtOnce() async throws {
        let site = try boxed()
        let r = await probe(site, caPin())
        XCTAssertTrue(r.ok, r.error ?? "")
        XCTAssertEqual(r.tls?.caKey, box.ca)
        XCTAssertEqual(site.paths(), ["/healthz"])
    }

    func testAnotherCasServerIsReadNothingOf() async throws {
        let site = try boxed(other)
        let r = await probe(site, caPin())
        XCTAssertFalse(r.ok)
        XCTAssertEqual(r.tls?.trusted, false, "the user may be asked")
        XCTAssertEqual(r.tls?.caKey, other.ca)
        XCTAssertFalse(site.paths().contains("/healthz"), "healthz is not read")
        XCTAssertFalse(site.sent("authorization"))
    }

    func testAProxiedAddressIsProvenByTheSignedAnswer() async throws {
        let site = try site(try TestCerts.selfSigned("proxy"))
        vouched.insert(site.leaf!.der)
        site.answers()
        let p = prober()
        let r = await probe(site, caPin(), p)
        XCTAssertTrue(r.ok, r.error ?? "")
        let asked = try XCTUnwrap(site.seen.first { $0.path == "/api/v1/server-proof" })
        // the server's cross-origin protection refuses a request with these that a proxy passed on under another Host
        XCTAssertNil(asked.headers["origin"])
        XCTAssertNil(asked.headers["sec-fetch-site"])
        XCTAssertNil(asked.headers["authorization"])
        XCTAssertNil(asked.headers["cookie"])
        XCTAssertEqual(asked.headers["user-agent"], "Massimo/test")
        XCTAssertTrue(notes.got.contains("cert s1 \(site.origin)"))
        site.forget()
        let again = await probe(site, caPin(), p)
        XCTAssertTrue(again.ok)
        XCTAssertEqual(site.paths(), ["/healthz"], "the proof is kept while the app runs")
    }

    func testACertificateTheSystemTrustsDoesNotProveTheServer() async throws {
        let site = try site(try TestCerts.selfSigned("proxy"))
        vouched.insert(site.leaf!.der)
        let stranger = try TestCerts.proofCert(other)
        for answer in [{}, { site.answers(node: "another") }, { site.answers(by: stranger) }] {
            answer()
            let r = await probe(site, caPin())
            XCTAssertFalse(r.ok)
            XCTAssertEqual(r.node, "")
            XCTAssertEqual(r.error, "err_unproven_learned")
            XCTAssertEqual(r.tls?.trusted, true, "no trust question of a certificate the phone trusts")
        }
    }

    // a refused certificate whose answer does not hold is the proof's failure, said as such
    func testARefusedCertificateWithAFalseAnswerSaysSo() async throws {
        let site = try site(try TestCerts.selfSigned("proxy"))
        site.answers(by: try TestCerts.proofCert(other))
        let r = await probe(site, caPin())
        XCTAssertFalse(r.ok)
        XCTAssertEqual(r.error, "err_unproven_learned")
        XCTAssertEqual(r.tls?.trusted, false)
    }

    func testAnOriginAnswerCountsWithTheSystemsAuthorityAloneAndNeverAfterACert() async throws {
        let site = try site(try TestCerts.selfSigned("proxy"))
        site.answers("origin")
        let unvouched = await probe(site, caPin())
        XCTAssertFalse(unvouched.ok, "a certificate no authority vouches for")
        vouched.insert(site.leaf!.der)
        let first = await probe(site, caPin())
        XCTAssertTrue(first.ok, first.error ?? "")
        // an address that named its certificate once, this run or before, never falls back to naming itself
        let named = Proven()
        site.answers("cert")
        let cert = await probe(site, caPin(), prober(named))
        XCTAssertTrue(cert.ok)
        site.answers("origin")
        var known = caPin()
        known.certAt = [site.origin]
        let after = await probe(site, known)
        XCTAssertFalse(after.ok)
        let asker = Asker(userAgent: "Massimo/test", system: system, proven: named, learnt: notes)
        do {
            try await asker.answer(site.base, caPin())
            XCTFail("an origin's answer after a certificate's")
        } catch let e as Unproven {
            XCTAssertEqual(e.reason, "cert before")
        }
    }

    // The system's authorities vouch once, to the signed answer, which names the origin: the request made after it is
    // refused, which is the proof's failure and not the network's.
    func testACertificateRefusedAfterItsAnswerIsAFailedProof() async throws {
        let site = try site(try TestCerts.selfSigned("proxy"))
        site.answers("origin")
        let calls = Count()
        let once: SystemTrust = { _, _ in calls.next() == 0 }
        var told: Unproven?
        let proves = await ServerApi(userAgent: "Massimo/test", system: once, learnt: notes)
            .proves(site.base, pin: caPin(), again: true, failed: { told = $0 })
        XCTAssertFalse(proves)
        XCTAssertEqual(told?.reason, "another certificate")

        // the same behind a redirect, where the probe has no question to ask
        calls.start(at: -1)
        let from = try self.site(nil)
        from.redirect("/healthz", 302, "\(site.base)healthz")
        let r = await probe(from, caPin(), Prober(userAgent: "Massimo/test", texts: texts, system: once, learnt: notes))
        XCTAssertFalse(r.ok)
        XCTAssertEqual(r.error, "err_unproven_learned")
    }

    func testTheHandOverPinsTheCaWithoutAQuestion() async throws {
        let old = try TestCerts.selfSigned()
        let site = try boxed()
        site.states(TestCerts.statement("certificate", node, old.fp, box, old))
        let r = await probe(site, Pin(fp: old.fp, node: node, id: "s1"))
        XCTAssertTrue(r.ok, r.error ?? "")
        XCTAssertEqual(notes.got, ["pinned s1 \(box.ca)"])
        XCTAssertFalse(site.sent("authorization"))
    }

    func testAStatementThatDoesNotHoldAsksTheTrustQuestion() async throws {
        let old = try TestCerts.selfSigned()
        let site = try boxed()
        for statement in [
            TestCerts.statement("certificate", "another", old.fp, box, old),
            TestCerts.statement("certificate", node, old.fp, box, try TestCerts.selfSigned()),
            // the connection shows a certificate of another CA than the one named
            TestCerts.statement("certificate", node, old.fp, other, old)
        ] {
            site.states(statement)
            let r = await probe(site, Pin(fp: old.fp, node: node, id: "s1"))
            XCTAssertFalse(r.ok)
            XCTAssertEqual(r.tls?.trusted, false)
        }
        // and none is followed for a server that has a CA pinned
        site.states(TestCerts.statement("certificate", node, old.fp, box, old))
        let pinned = await probe(site, Pin(fp: old.fp, ca: other.ca, node: node, id: "s1"))
        XCTAssertFalse(pinned.ok)
        XCTAssertEqual(notes.got, [])
    }

    func testACaSignedCertificatesKeyHandsNothingOver() async throws {
        // the key of a server certificate, long past its end, signs no hand-over to another CA
        for stolen in [try TestCerts.leaf(box, from: -60, until: -30), try TestCerts.leaf(box)] {
            let site = try boxed(other)
            site.states(TestCerts.statement("certificate", node, stolen.fp, other, stolen))
            let r = await probe(site, Pin(fp: stolen.fp, node: node, id: "s1"))
            XCTAssertFalse(r.ok)
            XCTAssertEqual(r.tls?.trusted, false)
            XCTAssertEqual(notes.got, [])
        }
    }

    func testACaOfThePinnedCertificatesOwnKeyIsPinnedNever() async throws {
        let old = try TestCerts.selfSigned("Massimo box CA 0badcafe")
        let site = try site(old, try TestCerts.box(key: old.key))
        let r = await probe(site, Pin(fp: site.fp, node: node, id: "s1"))
        XCTAssertTrue(r.ok, r.error ?? "")
        XCTAssertEqual(notes.got, [])
    }

    func testThePinnedCertificateUnderTheBoxesCaPinsTheCa() async throws {
        let site = try boxed()
        let r = await probe(site, Pin(fp: site.fp, node: node, id: "s1"))
        XCTAssertTrue(r.ok, r.error ?? "")
        XCTAssertEqual(notes.got, ["pinned s1 \(box.ca)"])
    }

    func testACertificateOfTheCaOutsideItsDatesIsAnErrorWithTheDates() async throws {
        let site = try site(try TestCerts.leaf(box, from: -30, until: -1), box)
        site.answers()
        var said: [String] = []
        let prober = prober(texts: Texts { key in
            said.append(key)
            return key + " %@ %@ %@"
        })
        let r = await probe(site, caPin(), prober)
        XCTAssertFalse(r.ok)
        XCTAssertEqual(r.tls?.trusted, true, "no trust question: trusting cannot help")
        XCTAssertEqual(said, ["err_cert_dates"])
        XCTAssertEqual(r.error?.split(separator: " ").first, "err_cert_dates")
        XCTAssertEqual(site.paths(), [], "nothing asked of it")
    }

    func testATrustTakesNoCasPlaceForACertificateThatCaSigned() async throws {
        let site = try site(try TestCerts.leaf(box, from: -30, until: -1), box)
        let proven = Proven()
        let refused = await probe(site, caPin(), prober(proven))
        XCTAssertFalse(refused.ok)
        let store = ServerStore(file: directory.appendingPathComponent("kept.json"))
        let s = try store.save(["name": "Home", "node": node, "remote": site.base])
        try store.trust(s.id, fp: Fingerprint.of(Data([1])))
        store.pinned(id: s.id, ca: box.ca)
        let before = try XCTUnwrap(store.get(s.id))
        let seen = try XCTUnwrap(proven.candidate(site.fp))
        try store.trust(s.id, fp: site.fp, ca: seen.ca, follow: seen.follow, leaf: seen.leaf)
        XCTAssertEqual(store.get(s.id), before, "nothing changes")
        // one the CA did not sign takes no place of it, whatever the user says (D39-D)
        let stranger = try TestCerts.selfSigned()
        XCTAssertThrowsError(try store.trust(s.id, fp: stranger.fp, leaf: stranger.der)) {
            XCTAssertEqual(($0 as? BridgeError)?.code, "ca_kept")
        }
        XCTAssertEqual(store.get(s.id), before, "nothing changes")
    }

    func testOnlyARedirectThatMayBeSavedSaysSo() async throws {
        let target = try boxed()
        let from = try boxed()
        vouched = [target.leaf!.der, from.leaf!.der]
        for (status, forGood) in [(301, true), (302, false)] {
            from.redirect("/healthz", status, "\(target.base)healthz")
            let r = await probe(from, nil)
            XCTAssertTrue(r.ok, r.error ?? "")
            XCTAssertEqual(r.movedForGood, forGood)
            XCTAssertEqual(r.toJson()["moved_for_good"] as? Bool, forGood)
        }
        let plain = try site(nil)
        plain.redirect("/healthz", 301, "\(target.base)healthz")
        let r = await probe(plain, nil)
        XCTAssertTrue(r.ok, r.error ?? "")
        XCTAssertFalse(r.movedForGood, "over plain HTTP")
    }

    func testTheOldCertificateIsRefusedAfterAHandOver() async throws {
        let old = try TestCerts.selfSigned()
        let before = try site(old)
        let now = try boxed()
        now.states(TestCerts.statement("certificate", node, before.fp, box, old))
        let store = ServerStore(file: directory.appendingPathComponent("handed.json"))
        let saved = try store.save(["name": "Home", "node": node, "remote": now.base])
        try store.trust(saved.id, fp: before.fp)
        let first = await probe(before, store.get(saved.id)!.pin)
        XCTAssertTrue(first.ok, first.error ?? "")
        let handed = await probe(now, store.get(saved.id)!.pin, prober(learnt: store))
        XCTAssertTrue(handed.ok, handed.error ?? "")
        let r = await probe(before, store.get(saved.id)!.pin)
        XCTAssertFalse(r.ok, "the pinned certificate counts for nothing")
        XCTAssertEqual(r.tls?.trusted, false)
    }

    func testANewKeyIsFollowedByItsStatement() async throws {
        let next = try TestCerts.box("00000002")
        let site = try boxed(next)
        site.states(TestCerts.statement("ca", node, CaTrust.fingerprintOf(box.ca), next, box))
        let r = await probe(site, caPin())
        XCTAssertTrue(r.ok, r.error ?? "")
        XCTAssertEqual(notes.got, ["newKey s1 \(next.ca)"])
    }

    func testARedirectIsFollowedToATargetThatPasses() async throws {
        let target = try boxed()
        let from = try boxed()
        for (status, permanent) in [(301, true), (302, false)] {
            notes.clear()
            from.redirect("/healthz", status, "\(target.base)healthz")
            let r = await probe(from, caPin())
            XCTAssertTrue(r.ok, r.error ?? "")
            XCTAssertEqual(r.url, from.base)
            XCTAssertEqual(r.movedTo, target.base)
            XCTAssertEqual(notes.got, ["moved s1 \(from.base) \(target.base) \(permanent)"])
        }
        // another host: the CA's certificate is the server's whatever name it is reached by
        let elsewhere = target.base.replacingOccurrences(of: "127.0.0.1", with: "localhost")
        from.redirect("/healthz", 301, "\(elsewhere)healthz")
        let moved = await probe(from, caPin())
        XCTAssertTrue(moved.ok, moved.error ?? "")
        XCTAssertEqual(moved.movedTo, elsewhere)
        // another path of the same server
        from.redirect("/healthz", 301, "massimo/healthz")
        from.route("/massimo/healthz") { _ in .json(["ok": true, "node_id": node]) }
        let path = await probe(from, caPin())
        XCTAssertEqual(path.movedTo, "\(from.base)massimo/")
    }

    func testARedirectOverPlainHttpMovesNoSavedAddress() async throws {
        let target = try boxed()
        let from = try site(nil)
        from.redirect("/healthz", 301, "\(target.base)healthz")
        let r = await probe(from, caPin())
        XCTAssertTrue(r.ok, r.error ?? "")
        XCTAssertEqual(notes.got, ["moved s1 \(from.base) \(target.base) false"])
        XCTAssertNil(from.seen.first?.headers["authorization"])
        XCTAssertNil(from.seen.first?.headers["cookie"])
    }

    func testAPlainAddressOfAServerWithACaIsAskedWhereItPointsAlone() async throws {
        let from = try site(nil)
        let r = await probe(from, caPin())
        XCTAssertFalse(r.ok)
        XCTAssertEqual(r.node, "")
        XCTAssertEqual(r.error, "probe_ca_plain")
    }

    func testARedirectNeverGoesToPlainHttpNorASixthTime() async throws {
        let plain = try site(nil)
        let from = try boxed()
        from.redirect("/healthz", 301, "\(plain.base)healthz")
        let toPlain = await probe(from, caPin())
        XCTAssertEqual(toPlain.error, "probe_redirect_plain")
        XCTAssertEqual(plain.paths(), [], "nothing asked over plain HTTP")
        from.redirect("/healthz", 302, "/1/healthz")
        for i in 1...5 { from.redirect("/\(i)/healthz", 302, "/\(i + 1)/healthz") }
        let loop = await probe(from, caPin())
        XCTAssertEqual(loop.error, "probe_redirect_loop")
        XCTAssertFalse(from.paths().contains("/6/healthz"))
        from.route("/5/healthz") { _ in .json(["ok": true, "node_id": node]) }
        let five = await probe(from, caPin())
        XCTAssertTrue(five.ok, "five in a row")
        from.redirect("/healthz", 301, "/elsewhere")
        let bad = await probe(from, caPin())
        XCTAssertEqual(bad.error, "probe_redirect_bad")
    }

    func testARedirectsTargetThatDoesNotPassIsAFailureForAServerWithACa() async throws {
        let target = try boxed(other)
        let from = try boxed()
        from.redirect("/healthz", 301, "\(target.base)healthz")
        let r = await probe(from, caPin())
        XCTAssertFalse(r.ok)
        XCTAssertEqual(r.tls?.trusted, true, "no question: the CA stays")
        XCTAssertEqual(r.error, "err_unproven_learned")
        XCTAssertFalse(target.paths().contains("/healthz"))
        XCTAssertEqual(notes.got, [])
    }

    func testARedirectOfAServerWithoutACaAsksOnce() async throws {
        let cert = try TestCerts.selfSigned()
        let target = try site(cert)
        target.route("/healthz") { _ in
            .text(#"{"ok":true,"node_id":"node-a","app_contract":{"min":14},"features":{"vwt":"1.0"},"maintenance":true}"#)
        }
        let from = try site(cert)
        from.redirect("/healthz", 301, "\(target.base)healthz")
        let pin = Pin(fp: from.fp, node: node, id: "s1")
        let proven = Proven()
        let asked = await probe(from, pin, prober(proven))
        XCTAssertFalse(asked.ok)
        XCTAssertEqual(asked.node, "")
        XCTAssertEqual(asked.movedTo, target.base)
        XCTAssertEqual(asked.tls?.trusted, false)
        XCTAssertNil(asked.passwordReveal, "a redirect not followed carries no eye")
        for key in ["password_reveal", "app_min", "features", "maintenance"] {
            XCTAssertNil(asked.toJson()[key], key)
        }
        XCTAssertEqual(proven.candidate(target.fp)?.follow, target.origin, "what the user's trust takes")
        XCTAssertEqual(notes.got, [])
        var trusted = pin
        trusted.followed = [target.origin: target.fp]
        let followed = await probe(from, trusted, prober(proven))
        XCTAssertTrue(followed.ok, followed.error ?? "")
        XCTAssertEqual(followed.passwordReveal, true, "the target's own answer, which has no field")
        XCTAssertEqual(followed.appMin, 14)
        XCTAssertEqual(followed.features, ["vwt": "1.0"])
        XCTAssertTrue(followed.maintenance, "the target's own answer, in maintenance mode")
        XCTAssertEqual(notes.got, ["moved s1 \(from.base) \(target.base) false"], "the saved address stays")
        // a server not saved yet holds nothing to compare: any address's check
        let new = await probe(from, Pin(fp: from.fp))
        XCTAssertTrue(new.ok)
    }

    func testARedirectsTargetPinsNoCaForTheAddressThatRedirects() async throws {
        let cert = try TestCerts.selfSigned()
        let target = try boxed()
        let from = try site(cert)
        from.redirect("/healthz", 301, "\(target.base)healthz")
        let r = await probe(from, Pin(fp: from.fp, node: node, id: "s1", followed: [target.origin: target.fp]))
        XCTAssertTrue(r.ok, r.error ?? "")
        XCTAssertEqual(notes.got, ["moved s1 \(from.base) \(target.base) false"], "no CA pinned by it")
        let store = ServerStore(file: directory.appendingPathComponent("followed.json"))
        let s = try store.save(["name": "Home", "node": node, "remote": from.base])
        try store.trust(s.id, fp: from.fp)
        try store.trust(s.id, fp: target.fp, ca: box.ca, follow: target.origin)
        XCTAssertEqual(store.get(s.id)?.ca, "")
        XCTAssertEqual(store.get(s.id)?.fp, from.fp)
        // a server the system alone vouched for keeps it so
        let public_ = try store.save(["name": "Public", "node": node, "remote": "https://old.example.invalid/"])
        try store.trust(public_.id, fp: target.fp, ca: box.ca, follow: target.origin)
        XCTAssertEqual(store.get(public_.id)?.fp, "")
        XCTAssertEqual(store.get(public_.id)?.ca, "")
        XCTAssertEqual(store.get(public_.id)?.followed, [target.origin: target.fp])
        // one added at the target is pinned as any other
        let added = try store.save(["name": "Added", "node": "\(node)-added", "remote": target.base])
        try store.trust(added.id, fp: target.fp, ca: box.ca, follow: target.origin, added: true)
        XCTAssertEqual(store.get(added.id)?.fp, target.fp)
        XCTAssertEqual(store.get(added.id)?.ca, box.ca)
        // one added at the address typed, which redirects over plain HTTP, takes what was trusted at the target
        let typed = try store.save(["name": "Typed", "node": "\(node)-typed", "lan": "http://192.0.2.7/"])
        try store.trust(typed.id, fp: target.fp, ca: box.ca, follow: target.origin, added: true)
        XCTAssertEqual(store.get(typed.id)?.ca, box.ca)
        XCTAssertEqual(store.get(typed.id)?.followed, [target.origin: target.fp])
    }

    func testNothingHeldGoesToAPlainAddressOfAServerWithACa() async throws {
        let plain = try site(nil)
        let refused = await api().proves(plain.base, pin: caPin())
        XCTAssertFalse(refused)
        XCTAssertEqual(plain.paths(), [])
        let without = await api().proves(plain.base, pin: Pin())
        XCTAssertTrue(without, "without a CA as before")
    }

    func testAnAddressIsProvenBeforeAnythingHeld() async throws {
        let site = try site(try TestCerts.selfSigned("proxy"))
        vouched.insert(site.leaf!.der)
        site.answers()
        let api = api()
        let proven = await api.proves(site.base, pin: caPin())
        XCTAssertTrue(proven)
        XCTAssertEqual(site.paths(), ["/api/v1/server-proof", "/healthz"], "asked after the proof")
        site.forget()
        let again = await api.proves(site.base, pin: caPin())
        XCTAssertTrue(again)
        XCTAssertEqual(site.paths(), [])
    }

    func testNothingHeldGoesWhereTheAnswerDoesNotHold() async throws {
        for vouch in [true, false] {
            let site = try site(try TestCerts.selfSigned("proxy"))
            if vouch { vouched.insert(site.leaf!.der) }
            site.answers(node: "another")
            var failed: [String] = []
            let proven = await api().proves(site.base, pin: caPin(), failed: { failed.append($0.reason) })
            XCTAssertFalse(proven)
            XCTAssertEqual(failed, ["node"])
            XCTAssertFalse(site.paths().contains("/healthz"))
            XCTAssertFalse(site.sent("authorization"))
        }
    }

    // The CA of a server the app has pinned nothing of (D37-A): learned at a public address, it only narrows.
    // A site with a certificate of a public authority's, as a reverse proxy shows one, at a name.
    private func publicSite(_ vouch: Bool = true) throws -> TlsSite {
        let s = try site(try TestCerts.selfSigned("proxy"), host: "localhost")
        if vouch { vouched.insert(s.leaf!.der) }
        s.answers()
        return s
    }

    private func bare(_ site: TlsSite) -> Pin {
        Pin(node: node, id: "s1", saved: [site.base])
    }

    func testAPublicAddressTeachesTheCaOfAServerWithNothingPinned() async throws {
        let site = try publicSite()
        let proven = Proven()
        let asker = Asker(userAgent: "Massimo/test", system: system, proven: proven, learnt: notes)
        async let one = asker.learn(site.base, bare(site))
        async let two = asker.learn(site.base, bare(site))
        let both = await [one, two]
        XCTAssertEqual(both, [box.ca, box.ca])
        XCTAssertEqual(site.paths(), ["/api/v1/server-proof"], "asked once")
        XCTAssertTrue(notes.got.contains("learned s1 \(box.ca)"))
        XCTAssertEqual(proven.learned(bare(site)), box.ca)
    }

    func testNothingIsLearnedWithoutTheSystemsAuthorityNorOfAPinnedServer() async throws {
        let unvouched = try publicSite(false)
        let asker = Asker(userAgent: "Massimo/test", system: system, proven: Proven(), learnt: notes)
        let none = await asker.learn(unvouched.base, bare(unvouched))
        XCTAssertEqual(none, "")
        let site = try publicSite()
        var pinned = bare(site)
        pinned.fp = site.fp
        var elsewhere = bare(site)
        elsewhere.saved = []
        var unknown = bare(site)
        unknown.node = ""
        for pin in [pinned, elsewhere, unknown] {
            let got = await asker.learn(site.base, pin)
            XCTAssertEqual(got, "")
        }
        XCTAssertEqual(site.paths(), [])
        XCTAssertEqual(notes.got, [])
    }

    func testAnAddressByNumberTeachesNothing() async throws {
        let site = try site(try TestCerts.selfSigned("proxy"))
        vouched.insert(site.leaf!.der)
        site.answers()
        let asker = Asker(userAgent: "Massimo/test", system: system, proven: Proven(), learnt: notes)
        let got = await asker.learn(site.base, bare(site))
        XCTAssertEqual(got, "")
        XCTAssertEqual(site.paths(), [])
    }

    func testAPublicAddressWithALearnedCaIsTakenWithItsAnswerAlone() async throws {
        let site = try publicSite()
        var pin = bare(site)
        pin.learned = box.ca
        let r = await probe(site, pin)
        XCTAssertTrue(r.ok, r.error ?? "")
        // asked under the system's trust, then proven and asked again
        XCTAssertEqual(site.paths(), ["/healthz", "/api/v1/server-proof", "/healthz"])
        site.answers(node: "another")
        let refused = await probe(site, pin)
        XCTAssertFalse(refused.ok)
        XCTAssertEqual(refused.error, "err_unproven_learned")
    }

    func testASigningCertificateIsNeverTakenAsAServers() async throws {
        let site = try site(signer, box)
        vouched.insert(site.leaf!.der)
        for pin in [caPin(), Pin(fp: site.fp), nil] {
            let r = await probe(site, pin)
            XCTAssertFalse(r.ok)
            XCTAssertEqual(r.tls?.trusted, false)
        }
        XCTAssertEqual(site.paths(), [])
    }

    func testEachConnectionIsJudgedAgain() async throws {
        // a TLS session resumed would pass a certificate that the pin now refuses
        let site = try boxed()
        let p = prober()
        let first = await probe(site, caPin(), p)
        XCTAssertTrue(first.ok)
        let second = await probe(site, caPin(other), p)
        XCTAssertFalse(second.ok)
    }

    private func store(_ name: String, _ addresses: [String: String]) throws -> (ServerStore, String) {
        let s = ServerStore(file: directory.appendingPathComponent(name + ".json"))
        var input: [String: Any] = ["name": "Home", "node": node]
        for (k, v) in addresses { input[k] = v }
        return (s, try s.save(input).id)
    }

    // the box's own address on the LAN: a certificate its CA signed, which the system does not know
    private func lanSite() throws -> TlsSite { try boxed() }

    func testALearnedKeyAcceptsNoCertificateTheSystemDoesNot() async throws {
        let lan = try lanSite()
        var pin = Pin(node: node, id: "s1", saved: [lan.base], learned: box.ca)
        var proves = await api().proves(lan.base, pin: pin)
        XCTAssertFalse(proves)
        XCTAssertFalse(lan.paths().contains("/healthz"))
        // nor after a pass of the run's for the very certificate
        let proven = Proven()
        proven.passed(pin, lan.origin, Pass(fp: lan.fp, vouched: .cert))
        proves = await api(proven).proves(lan.base, pin: pin, again: true)
        XCTAssertFalse(proves)
        XCTAssertFalse(lan.paths().contains("/healthz"))
        let asked = await probe(lan, pin, prober(proven))
        XCTAssertFalse(asked.ok)
        XCTAssertEqual(asked.tls?.trusted, false)
        XCTAssertEqual(asked.tls?.caKey, box.ca)
        // one the user trusted at a redirect's target counts as before
        pin.followed = [lan.origin: lan.fp]
        proves = await api().proves(lan.base, pin: pin)
        XCTAssertTrue(proves)
    }

    func testALearnedKeyKeepsWhatTheAppHoldsOffPlainHttp() async throws {
        let site = try publicSite()
        let plain = try self.site(nil, host: "localhost")
        let (s, id) = try store("plain", ["lan": plain.base, "remote": site.base])
        let before = s.get(id)!.pin
        let api = ServerApi(userAgent: "Massimo/test", system: system, learnt: s)
        var proves = await api.proves(site.base, pin: before)
        XCTAssertTrue(proves)
        XCTAssertEqual(s.get(id)?.learnedCa, box.ca)
        // the record as it is now, and one a caller read before the key was learned
        for pin in [s.get(id)!.pin, before] {
            proves = await api.proves(plain.base, pin: pin)
            XCTAssertFalse(proves)
        }
        XCTAssertEqual(plain.paths(), [])
    }

    func testTrustingTheLanCertificateOfAServerWithALearnedKeyIsRefused() async throws {
        for (n, learned) in [box!, other!].enumerated() {
            let site = try publicSite()
            site.answers(by: try TestCerts.proofCert(learned), key: learned.ca)
            let lan = try lanSite()
            let (s, id) = try store("repair-\(n)", ["lan": lan.base, "remote": site.base])
            let proven = Proven()
            let api = ServerApi(userAgent: "Massimo/test", system: system, proven: proven, learnt: s)
            var proves = await api.proves(site.base, pin: s.get(id)!.pin)
            XCTAssertTrue(proves)
            XCTAssertEqual(s.get(id)?.learnedCa, learned.ca)
            let asked = await probe(lan, s.get(id)!.pin, prober(proven, learnt: s))
            XCTAssertEqual(asked.tls?.trusted, false, "the trust question")
            // as the bridge's trust takes what the probe offered
            let seen = try XCTUnwrap(proven.candidate(asked.tls!.fingerprint))
            XCTAssertThrowsError(try s.trust(id, fp: asked.tls!.fingerprint, ca: seen.ca, leaf: seen.leaf)) {
                XCTAssertEqual(($0 as? BridgeError)?.code, "ca_kept")
            }
            XCTAssertEqual(s.get(id)?.learnedCa, learned.ca)
            XCTAssertEqual(s.get(id)?.ca, "")
            proves = await api.proves(lan.base, pin: s.get(id)!.pin, again: true)
            XCTAssertFalse(proves)
        }
    }

    func testAnAskingThatWasNotAnsweredOrToldToComeLaterUsesUpNothing() async throws {
        let failures: [TlsSite.Response] = [TlsSite.Response(drop: true), .text("{}", status: 429), .text("{}", status: 503)]
        for failure in failures {
            notes.clear()
            let site = try publicSite()
            site.route("/api/v1/server-proof") { _ in failure }
            let api = api()
            var proves = await api.proves(site.base, pin: bare(site))
            XCTAssertTrue(proves)
            XCTAssertEqual(notes.got, [])
            site.answers()
            proves = await api.proves(site.base, pin: bare(site), again: true)
            XCTAssertTrue(proves)
            XCTAssertEqual(notes.got.first, "learned s1 \(box.ca)")
        }
    }

    func testAnAnswerThatTricklesInHoldsNothingForLong() async throws {
        // headers that never end, and a body that does not
        for slow in [TlsSite.Response(trickle: true), TlsSite.Response(trickleBody: true)] {
            let site = try publicSite()
            site.route("/api/v1/server-proof") { _ in slow }
            let asker = Asker(userAgent: "Massimo/test", system: system, proven: Proven(), learnt: notes, timeout: 1)
            let start = Date()
            let got = await asker.learn(site.base, bare(site))
            XCTAssertEqual(got, "")
            XCTAssertLessThan(Date().timeIntervalSince(start), 6)
            XCTAssertEqual(site.paths(), ["/api/v1/server-proof"])
        }
    }

    func testWhereTheAnswerGivesNoCaNothingChanges() async throws {
        let stranger = try TestCerts.leaf(box)
        let expired = try TestCerts.proofCert(box, from: -30, until: -1)
        let refusals: [(String, (TlsSite) -> Void)] = [
            ("an older server", { $0.route("/api/v1/server-proof") { _ in .text("", status: 404) } }),
            ("a refusal", { $0.route("/api/v1/server-proof") { _ in .text(#"{"code":"server_proof_unvouched"}"#, status: 403) } }),
            ("no key", { $0.answers(key: "") }),
            ("no key of the text", { $0.answers(key: "not a key") }),
            ("another key than signed", { [other] in $0.answers(key: other!.ca) }),
            ("another node", { $0.answers(node: "another") }),
            ("not the signing certificate", { $0.answers(by: stranger) }),
            ("outside its dates", { $0.answers(by: expired) })
        ]
        for (what, answer) in refusals {
            notes.clear()
            let site = try publicSite()
            answer(site)
            let proves = await api().proves(site.base, pin: bare(site))
            XCTAssertTrue(proves, what)
            XCTAssertEqual(site.paths(), ["/api/v1/server-proof"], what)
            XCTAssertEqual(notes.got, [], what)
        }
    }

    func testForAServerWithACaThePinnedKeyDecides() async throws {
        let site = try publicSite()
        site.answers(key: other.ca)
        var proves = await api().proves(site.base, pin: caPin())
        XCTAssertTrue(proves)
        XCTAssertEqual(notes.got, ["cert s1 \(site.origin)"])
        site.answers(by: try TestCerts.proofCert(other), key: other.ca)
        proves = await api().proves(site.base, pin: caPin())
        XCTAssertFalse(proves)
    }

    func testAKeyIsKeptOnlyWhereTheRecordIsStillWhatTheAskingStartedFrom() async throws {
        for n in 0..<3 {
            let site = try publicSite()
            let (s, id) = try store("changed-\(n)", ["remote": site.base])
            let signer: TestCerts.Made = self.signer
            let ca = box.ca
            let leaf = site.fp
            let base = site.base
            site.route("/api/v1/server-proof") { request in
                // the user corrects the record while the address is asked
                switch n {
                case 0: _ = try! s.save(["id": id, "name": "Home", "node": node, "remote": "https://right.example.invalid/"])
                case 1: _ = try! s.save(["id": id, "name": "Home", "node": "anew", "remote": base])
                default: try! s.trust(id, fp: Fingerprint.of(Data([1])))
                }
                var answer = TestCerts.answer(signer, JSON.object(request.body)!, node, "cert", leaf)
                answer["ca_key"] = ca
                return .json(answer)
            }
            let pin = s.get(id)!.pin
            _ = await ServerApi(userAgent: "Massimo/test", system: system, learnt: s).proves(base, pin: pin)
            XCTAssertEqual(site.paths(), ["/api/v1/server-proof"])
            XCTAssertEqual(s.get(id)?.learnedCa, "", "\(n)")
        }
    }

    func testAnAddressNotReachedIsNoFailedProof() async throws {
        let gone = try boxed()
        let plain = try site(nil)
        gone.stop()
        plain.stop()
        try await Task.sleep(nanoseconds: 200_000_000)
        var failed = 0
        var unreached = 0
        let proves = await api().proves(gone.base, pin: caPin(), unreached: { _ in unreached += 1 }, failed: { _ in failed += 1 })
        XCTAssertFalse(proves)
        XCTAssertEqual([unreached, failed], [1, 0])
        for base in [gone.base, plain.base] {
            let r = await prober().probe([base], pin: caPin())[0]
            XCTAssertTrue(r.unreached, base)
            XCTAssertEqual(r.error, "probe_unreachable", base)
        }
    }

    func testTheTakeOnCountsNoAnswerOfAPlainAddressOfAServerWithACa() async throws {
        let secure = try boxed()
        let plain = try site(nil)
        secure.route("/healthz") { _ in .json(["ok": true, "node_id": "other-node"]) }
        let (s, id) = try store("take", ["lan": plain.base, "remote": secure.base])
        s.pinned(id: id, ca: box.ca)
        let p = prober()
        let taken = try await TakeOn(servers: s) { await p.probe($0, pin: $1) }.take(id, node: "other-node")
        // the plain address still answers with the node saved, which counts for nothing
        XCTAssertEqual(plain.paths(), ["/healthz"])
        XCTAssertFalse(plain.sent("authorization"))
        XCTAssertEqual([taken.node, taken.ca, taken.learnedCa], ["other-node", "", ""])
    }

    func testARequestUnderTheCaAsksNoAnswer() async throws {
        let site = try boxed()
        let proven = Proven()
        let proves = await api(proven).proves(site.base, pin: caPin())
        XCTAssertTrue(proves)
        XCTAssertEqual(site.paths(), ["/healthz"])
        XCTAssertNotNil(proven.pass(caPin(), site.origin))
    }

    // After the answer the pass no longer counts, here as its certificate ran out meanwhile: the system's trust alone
    // lets the next connection through, which is not the certificate the answer proved.
    func testACertificateTheSystemAloneLetsThroughAfterItsAnswerIsRefused() async throws {
        let site = try site(try TestCerts.selfSigned("proxy"))
        vouched.insert(site.leaf!.der)
        site.answers()
        let clock = Clock()
        let prober = Prober(userAgent: "Massimo/test", texts: texts, system: system, learnt: clock, now: { clock.now })
        let r = await probe(site, caPin(), prober)
        XCTAssertTrue(clock.moved)
        XCTAssertFalse(r.ok)
        XCTAssertEqual(r.error, "err_unproven_learned")
    }
}

private final class Count: @unchecked Sendable {
    private let lock = NSLock()
    private var n = 0

    func start(at value: Int) {
        lock.lock()
        defer { lock.unlock() }
        n = value
    }

    func next() -> Int {
        lock.lock()
        defer { lock.unlock() }
        defer { n += 1 }
        return n
    }
}

// Clock is a learner whose note of an answer moves the time past a certificate's end.
private final class Clock: Learnt {
    private let lock = NSLock()
    private var offset: TimeInterval = 0

    var now: Date {
        lock.lock()
        defer { lock.unlock() }
        return Date().addingTimeInterval(offset)
    }

    var moved: Bool { now.timeIntervalSinceNow > 86400 }

    func answeredCert(id: String, origin: String) {
        lock.lock()
        defer { lock.unlock() }
        offset = 40 * 86400
    }

    func pinned(id: String, ca: String) {}
    func newKey(id: String, ca: String) {}
    func learned(id: String, node: String, base: String, ca: String) -> Bool { false }
    func moved(id: String, from: String, to: String, permanent: Bool) {}
}
