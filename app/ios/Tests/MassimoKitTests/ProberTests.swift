// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import XCTest

@testable import MassimoKit

/// What the probe reads of an answer, and how it writes it, as ProberTest.kt's.
final class ProberTests: XCTestCase {
    private let prober = Prober(userAgent: "Massimo/test", texts: Texts { $0 }, timeout: 0.5)

    private func read(_ body: String, code: Int = 200) -> ProbeResult {
        prober.interpret("u/", code, Data(body.utf8), nil)
    }

    func testHealthzOfAnAddress() {
        XCTAssertEqual(Prober.healthz("https://192.0.2.1:8099/"), "https://192.0.2.1:8099/healthz")
        XCTAssertEqual(Prober.healthz("http://192.0.2.1/massimo/"), "http://192.0.2.1/massimo/healthz")
        for bad in ["", "https://192.0.2.1", "ftp://x/", "https://u@x/"] { XCTAssertNil(Prober.healthz(bad), bad) }
    }

    func testInterpretTheAnswer() {
        let ok = read(#"{"ok":true,"node_id":"n","version":"1.2","features":{"key_proof":"1"}}"#)
        XCTAssertTrue(ok.ok)
        XCTAssertEqual(ok.node, "n")
        XCTAssertEqual(ok.version, "1.2")
        XCTAssertTrue(ok.keyProof)
        XCTAssertFalse(read("{}").ok)
        XCTAssertEqual(read("<html>").error, "probe_not_massimo")
        XCTAssertFalse(read(#"{"ok":"true"}"#).ok)
        XCTAssertFalse(read(#"{"ok":1}"#).ok)
        let status = read("", code: 503)
        XCTAssertTrue(status.unreached)
        XCTAssertFalse(status.ok)
    }

    func testTheEyeIsReadFromTheAnswer() {
        XCTAssertEqual(read(#"{"ok":true}"#).passwordReveal, true)
        XCTAssertEqual(read(#"{"ok":true,"password_reveal":false}"#).passwordReveal, false)
        XCTAssertEqual(read(#"{"ok":true,"password_reveal":"false"}"#).passwordReveal, true)
        XCTAssertNil(read("no").passwordReveal)
    }

    func testTheContractMinAndTheFeaturesAreReadFromTheAnswer() {
        XCTAssertEqual(read(#"{"ok":true,"app_contract":{"min":14}}"#).appMin, 14)
        for none in [#"{}"#, #"{"min":0}"#, #"{"min":-1}"#, #"{"min":"14"}"#, #"{"min":1.5}"#, #"{"min":true}"#] {
            XCTAssertEqual(read(#"{"ok":true,"app_contract":\#(none)}"#).appMin, 0, none)
        }
        XCTAssertEqual(read(#"{"ok":true,"features":{"a":"1","b":2}}"#).features, ["a": "1", "b": ""])
    }

    func testMaintenanceModeIsReadFromTheAnswer() {
        XCTAssertTrue(read(#"{"ok":true,"maintenance":true}"#).maintenance)
        XCTAssertFalse(read(#"{"ok":true,"maintenance":"true"}"#).maintenance)
        XCTAssertEqual(read(#"{"ok":true,"maintenance":true}"#).toJson()["maintenance"] as? Bool, true)
        XCTAssertNil(read(#"{"ok":true}"#).toJson()["maintenance"])
    }

    func testResultAsTheContractWritesIt() {
        var r = ProbeResult(url: "u/", ok: true, node: "n", version: "1", keyProof: true, appMin: 3)
        r.tls = Tls(fingerprint: "SHA256:AA", selfSigned: true, trusted: true)
        let json = r.toJson()
        XCTAssertEqual(
            Set(json.keys), ["url", "ok", "node", "version", "key_proof", "app_min", "features", "fingerprint", "self_signed", "trusted"]
        )
        r.ok = false
        r.error = "why"
        XCTAssertEqual(r.toJson()["error"] as? String, "why")
        XCTAssertNil(r.toJson()["app_min"])
        r.tls?.trusted = false
        XCTAssertNil(r.toJson()["error"], "an untrusted certificate is the page's question, not an error")
    }

    func testAPlainServer() async throws {
        let box = try TestCerts.box()
        let site = try TlsSite(leaf: nil, ca: nil, box: box, signer: try TestCerts.proofCert(box), node: "n")
        defer { site.stop() }
        let r = await Prober(userAgent: "Massimo/test").probe([site.base], pin: nil)[0]
        XCTAssertTrue(r.ok, r.error ?? "")
        XCTAssertEqual(r.node, "n")
        XCTAssertNil(r.tls)
        // a path without an answer, a port nothing listens on, and no address at all
        let closed = try TlsSite(leaf: nil, ca: nil, box: box, signer: try TestCerts.proofCert(box), node: "n")
        let gone = closed.base
        closed.stop()
        try await Task.sleep(nanoseconds: 200_000_000)
        let asked = [site.base + "other/", gone, "nonsense"]
        let got = await Prober(userAgent: "Massimo/test", texts: Texts { $0 }).probe(asked, pin: nil)
        XCTAssertEqual(got.map(\.url), asked)
        XCTAssertEqual(got.map(\.ok), [false, false, false])
        XCTAssertEqual(got.map(\.error), ["probe_status", "probe_unreachable", "err_bad_address"])
        XCTAssertEqual(site.paths().last, "/other/healthz")
    }

    func testAskedAtOnceAndGivenInTheirOrder() async throws {
        let box = try TestCerts.box()
        let proof = try TestCerts.proofCert(box)
        let a = try TlsSite(leaf: nil, ca: nil, box: box, signer: proof, node: "a")
        let b = try TlsSite(leaf: nil, ca: nil, box: box, signer: proof, node: "b")
        defer {
            a.stop()
            b.stop()
        }
        let got = await Prober(userAgent: "Massimo/test").probe([a.base, "x", b.base], pin: nil)
        XCTAssertEqual(got.map(\.node), ["a", "", "b"])
        XCTAssertEqual(got.map(\.url), [a.base, "x", b.base])
        let none = await prober.probe([], pin: nil)
        XCTAssertEqual(none, [])
    }

    func testANameThatCannotBeLookedUpIsSaidPlainly() async {
        let r = await Prober(userAgent: "Massimo/test", texts: Texts { $0 }).probe(["https://no-such-host.invalid/"], pin: nil)[0]
        XCTAssertEqual(r.error, "probe_no_name")
        XCTAssertTrue(r.unreached)
    }

    func testAServerThatDoesNotAnswerTimesOut() async throws {
        let box = try TestCerts.box()
        let site = try TlsSite(leaf: nil, ca: nil, box: box, signer: try TestCerts.proofCert(box), node: "n")
        defer { site.stop() }
        site.route("/healthz") { _ in
            Thread.sleep(forTimeInterval: 2)
            return .text("late")
        }
        let r = await prober.probe([site.base], pin: nil)[0]
        XCTAssertEqual(r.error, "probe_timeout")
        XCTAssertTrue(r.unreached)
    }

    func testTheSystemsTrustCounts() async throws {
        let box = try TestCerts.box()
        let site = try TlsSite(leaf: try TestCerts.selfSigned(), ca: nil, box: box, signer: try TestCerts.proofCert(box), node: "n")
        defer { site.stop() }
        var hosts: [String] = []
        let prober = Prober(userAgent: "Massimo/test", system: { _, host in
            hosts.append(host)
            return true
        })
        let r = await prober.probe([site.base], pin: nil)[0]
        XCTAssertTrue(r.ok, r.error ?? "")
        XCTAssertEqual(r.tls?.trusted, true)
        XCTAssertEqual(hosts, ["127.0.0.1"])
    }

    // the Android tests' certificates, which have no key
    private func shared(_ name: String) throws -> Certificate {
        var root = URL(fileURLWithPath: #filePath)
        for _ in 0..<5 { root.deleteLastPathComponent() }
        let pem = try String(contentsOf: root.appendingPathComponent("app/android/app/src/test/resources/" + name), encoding: .ascii)
        let body = pem.split(separator: "\n").filter { !$0.hasPrefix("-----") }.joined()
        return try XCTUnwrap(CaTrust.certificate(try XCTUnwrap(Data(base64Encoded: body, options: .ignoreUnknownCharacters))))
    }

    func testTheCertificatesDetails() throws {
        let d = CertDetails.of(try shared("san.pem"))
        XCTAssertEqual(d.subject, "CN=massimo.example.net,O=Massimo Test")
        XCTAssertEqual(d.issuer, d.subject)
        XCTAssertEqual(d.names, ["massimo.example.net", "massimo.local", "192.168.1.20"])
        XCTAssertEqual(d.notBefore, "2026-11-20T20:55:53Z")
        XCTAssertEqual(d.notAfter, "2036-11-17T20:55:53Z")
        let bare = CertDetails.of(try shared("selfsigned.pem"))
        XCTAssertEqual(bare.subject, "CN=massimo-test")
        XCTAssertEqual(bare.names, [])
        XCTAssertEqual(bare.notAfter, "2126-10-16T03:39:06Z")
    }

    func testANumberForTheEyeIsNotTheBooleanFalse() {
        XCTAssertEqual(read(#"{"ok":true,"password_reveal":0}"#).passwordReveal, true)
        XCTAssertEqual(read(#"{"ok":true,"password_reveal":1}"#).passwordReveal, true)
        XCTAssertEqual(read(#"{"ok":true,"password_reveal":null}"#).passwordReveal, true)
        XCTAssertEqual(read(#"{"ok":true,"password_reveal":true}"#).passwordReveal, true)
    }
}
