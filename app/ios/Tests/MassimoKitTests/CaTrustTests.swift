// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import XCTest

@testable import MassimoKit

/// The app's rules of a box's CA, against certificates made here and the Go
/// server's vectors, as CaTrustTest.kt's.
final class CaTrustTests: XCTestCase {
    func testACertificateOfTheCaIsTheServersAndNoOther() throws {
        let box = try TestCerts.authority()
        let other = try TestCerts.authority()
        let leaf = try TestCerts.leaf(box)
        XCTAssertNil(CaTrust.judge(leaf, ca: box.ca, at: Date()))
        XCTAssertEqual(CaTrust.judge(try TestCerts.leaf(other), ca: box.ca, at: Date()), .notOfTheCa)
        XCTAssertEqual(CaTrust.judge(leaf, ca: other.ca, at: Date()), .notOfTheCa)
        XCTAssertEqual(CaTrust.judge(leaf, ca: "", at: Date()), .notOfTheCa)
    }

    func testOneChangedByte() throws {
        let box = try TestCerts.authority()
        var leaf = try TestCerts.leaf(box)
        // a letter of the subject's common name: the certificate still reads, and its signature is another's
        let name = try XCTUnwrap(leaf.range(of: Data("sample-box".utf8)))
        leaf[name.lowerBound] ^= 1
        XCTAssertNotNil(CaTrust.certificate(leaf))
        XCTAssertEqual(CaTrust.judge(leaf, ca: box.ca, at: Date()), .notOfTheCa)
    }

    func testOutsideItsDates() throws {
        let box = try TestCerts.authority()
        XCTAssertEqual(CaTrust.judge(try TestCerts.leaf(box, from: -30, until: -1), ca: box.ca, at: Date()), .outdated)
        XCTAssertEqual(CaTrust.judge(try TestCerts.leaf(box, from: 1, until: 30), ca: box.ca, at: Date()), .outdated)
    }

    func testTheSigningCertificateIsNeverAServers() throws {
        let box = try TestCerts.authority()
        // in the two string forms a name is commonly written in
        for tag: UInt8 in [0x0C, 0x1E] {
            let signer = try TestCerts.leaf(box, name: "massimo server proof", nameTag: tag)
            let cert = try XCTUnwrap(CaTrust.certificate(signer))
            XCTAssertTrue(CaTrust.signedBy(cert, try XCTUnwrap(CaTrust.publicKey(box.ca))), "the CA signed it")
            XCTAssertEqual(CaTrust.judge(signer, ca: box.ca, at: Date()), .proofCertificate)
        }
    }

    func testWhatIsNoCertificateAndNoKey() throws {
        let box = try TestCerts.authority()
        let leaf = try TestCerts.leaf(box)
        XCTAssertNotNil(SecCertificateCreateWithData(nil, leaf as CFData), "the test's certificates are certificates to the system too")
        XCTAssertEqual(CaTrust.judge(Data(), ca: box.ca, at: Date()), .unreadable)
        XCTAssertEqual(CaTrust.judge(leaf.dropLast(), ca: box.ca, at: Date()), .unreadable)
        XCTAssertEqual(CaTrust.judge(leaf + Data([0]), ca: box.ca, at: Date()), .unreadable)
        XCTAssertNil(CaTrust.publicKey("bm90IGEga2V5"))
        XCTAssertNil(CaTrust.publicKey("not base64"))
    }

    func testAChangedSignatureByte() throws {
        let box = try TestCerts.authority()
        var leaf = try TestCerts.leaf(box)
        leaf[leaf.endIndex - 1] ^= 1
        XCTAssertNotNil(CaTrust.certificate(leaf))
        XCTAssertEqual(CaTrust.judge(leaf, ca: box.ca, at: Date()), .notOfTheCa)
    }

    func testTwoSignatureAlgorithmsThatDiffer() throws {
        let box = try TestCerts.authority()
        // ecdsa-with-SHA384 outside, SHA256 in the signed part
        let sha384: [UInt8] = [0x30, 0x0A, 0x06, 0x08, 0x2A, 0x86, 0x48, 0xCE, 0x3D, 0x04, 0x03, 0x03]
        XCTAssertEqual(CaTrust.judge(try TestCerts.leaf(box, outerAlgorithm: sha384), ca: box.ca, at: Date()), .unreadable)
    }

    // each is in the signed part, which the CA signed, so that the reader alone refuses it
    func testALengthThatIsNotDER() throws {
        let box = try TestCerts.authority()
        let cases: [(String, [UInt8])] = [
            ("an indefinite length", [0xA3, 0x80, 0x00, 0x00]),
            ("a length of four bytes", [0x04, 0x84, 0x00, 0x00, 0x00, 0x01, 0x00]),
            ("a length past the end", [0x04, 0x82, 0xFF, 0xFF])
        ]
        for (name, bytes) in cases {
            XCTAssertEqual(CaTrust.judge(try TestCerts.leaf(box, trailing: bytes), ca: box.ca, at: Date()), .unreadable, name)
        }
    }

    func testGeneralizedTimeDates() throws {
        let box = try TestCerts.authority()
        XCTAssertNil(CaTrust.judge(try TestCerts.leaf(box, generalized: true), ca: box.ca, at: Date()))
        XCTAssertEqual(CaTrust.judge(try TestCerts.leaf(box, from: -30, until: -1, generalized: true), ca: box.ca, at: Date()), .outdated)
    }

    // the system's trust of a connection that showed `certificates`, the first as its leaf
    private func trust(_ certificates: [Data]) throws -> SecTrust {
        let all = try certificates.map { try XCTUnwrap(SecCertificateCreateWithData(nil, $0 as CFData)) }
        var trust: SecTrust?
        XCTAssertEqual(SecTrustCreateWithCertificates(all as CFArray, SecPolicyCreateBasicX509(), &trust), errSecSuccess)
        return try XCTUnwrap(trust)
    }

    // as Kotlin's theLeafAloneIsCompared
    func testTheLeafAloneIsJudged() throws {
        let box = try TestCerts.authority()
        let stranger = try TestCerts.leaf(try TestCerts.authority())
        let leaf = try TestCerts.leaf(box)
        XCTAssertEqual(CaTrust.leaf(of: try trust([stranger, leaf])), stranger)
        XCTAssertEqual(CaTrust.leaf(of: try trust([leaf, stranger])), leaf)
        // a chain the system builds, with a certificate of the box's CA above a stranger's
        let chain = try TestCerts.chained(box)
        XCTAssertNil(CaTrust.judge(chain.issuer, ca: box.ca, at: Date()), "the box signed the issuer")
        let built = try trust([chain.leaf, chain.issuer])
        XCTAssertEqual((SecTrustCopyCertificateChain(built) as? [SecCertificate])?.count, 2, "the system built the chain")
        let judged = try XCTUnwrap(CaTrust.leaf(of: built))
        XCTAssertEqual(judged, chain.leaf)
        XCTAssertEqual(CaTrust.judge(judged, ca: box.ca, at: Date()), .notOfTheCa)
    }

    // the certificates the Go server makes, of the signed answer's vectors
    func testTheServersVectors() throws {
        struct Vector: Decodable {
            struct Answer: Decodable { let certificate: String }
            struct Case: Decodable {
                let name: String
                let seen_certificate_der_base64: String
                let answer: Answer
            }
            let ca_public_spki_der_base64: String
            let at: String
            let cases: [Case]
        }
        var root = URL(fileURLWithPath: #filePath)
        for _ in 0..<5 { root.deleteLastPathComponent() }
        let data = try Data(contentsOf: root.appendingPathComponent("internal/server/testdata/server_proof_vector.json"))
        let vector = try JSONDecoder().decode(Vector.self, from: data)
        let at = try XCTUnwrap(ISO8601DateFormatter().date(from: vector.at))
        let ca = vector.ca_public_spki_der_base64
        let box = try XCTUnwrap(vector.cases.first { $0.name == "the certificate of the connection" })
        let proxy = try XCTUnwrap(vector.cases.first { $0.name == "the first of the proxy's certificates" })
        let der = try XCTUnwrap(Data(base64Encoded: box.seen_certificate_der_base64))
        XCTAssertNil(CaTrust.judge(der, ca: ca, at: at))
        XCTAssertEqual(CaTrust.judge(der, ca: ca, at: at.addingTimeInterval(20 * 365 * 86400)), .outdated)
        XCTAssertEqual(CaTrust.judge(try XCTUnwrap(Data(base64Encoded: proxy.seen_certificate_der_base64)), ca: ca, at: at), .notOfTheCa)
        XCTAssertEqual(CaTrust.judge(try XCTUnwrap(Data(base64Encoded: box.answer.certificate)), ca: ca, at: at), .proofCertificate)
    }

    func testTheBoxesCaIsReadOfTheChain() throws {
        let box = try TestCerts.box()
        let leaf = try TestCerts.leaf(box).der
        XCTAssertEqual(CaTrust.boxCa([leaf, box.der], at: Date()), CaTrust.certificate(box.der))
        XCTAssertNil(CaTrust.boxCa([leaf, try TestCerts.box("deadbeef").der], at: Date()), "another's chain")
        XCTAssertNil(CaTrust.boxCa([leaf], at: Date()), "no chain")
        // an authority with the certificate's own key is whoever holds that key, not a box's CA
        let own = try TestCerts.selfSigned("Massimo box CA 0badcafe")
        XCTAssertNil(CaTrust.boxCa([own.der, try TestCerts.box(key: own.key).der], at: Date()), "the leaf's own key")
        let limit = try XCTUnwrap(CaTrust.limitOf(try XCTUnwrap(CaTrust.certificate(box.der))))
        XCTAssertEqual(limit.names, ["local", "home.arpa"])
        XCTAssertEqual(limit.excluded, [".co.uk"])
        XCTAssertEqual(limit.addresses, ["192.168.0.0/16"])
        XCTAssertNil(CaTrust.limitOf(try XCTUnwrap(CaTrust.certificate(leaf))))
    }

    func testTheKeysFingerprintAsTheServerWritesIt() throws {
        let identity = try vectorData("internal/store/testdata/identity_key_vector.json")
        let o = try XCTUnwrap(JSONSerialization.jsonObject(with: identity) as? [String: Any])
        let ca = try XCTUnwrap(o["ca"] as? [String: Any])
        let spki = try XCTUnwrap(ca["public_spki_der_base64"] as? String)
        XCTAssertEqual(CaTrust.fingerprintOf(spki), ca["fingerprint"] as? String)
        XCTAssertEqual(CaTrust.canonical(spki), spki)
        XCTAssertEqual(CaTrust.fingerprintOf(""), "")
        XCTAssertNil(CaTrust.canonical("bm90IGEga2V5"))
    }

    func testTheCertificateThePageIsShown() throws {
        let leaf = try TestCerts.leaf(try TestCerts.box())
        let details = CertDetails.of(try XCTUnwrap(CaTrust.certificate(leaf.der)))
        XCTAssertEqual(details.subject, "CN=massimo")
        XCTAssertEqual(details.issuer, "CN=Massimo box CA 0badcafe")
        XCTAssertEqual(details.names, ["localhost", "127.0.0.1"])
        XCTAssertNotNil(ISO8601DateFormatter().date(from: details.notBefore))
        XCTAssertTrue(CaTrust.selfSigned(try TestCerts.selfSigned().der))
        XCTAssertFalse(CaTrust.selfSigned(leaf.der))
    }

    // the Go server's vectors of the signed answer, as the app takes each
    func testTheServersVectorsOfTheSignedAnswer() throws {
        let v = try XCTUnwrap(JSONSerialization.jsonObject(with: try vectorData("internal/server/testdata/server_proof_vector.json")) as? [String: Any])
        let ca = try XCTUnwrap(v["ca_public_spki_der_base64"] as? String)
        let at = try XCTUnwrap(ISO8601DateFormatter().date(from: v["at"] as! String))
        let node = try XCTUnwrap(v["node_id"] as? String)
        var taken = 0
        var origins = 0
        for c in v["cases"] as! [[String: Any]] {
            let name = c["name"] as! String
            let asked = c["asked"] as! [String: Any]
            let leaf = try XCTUnwrap(Data(base64Encoded: c["seen_certificate_der_base64"] as! String))
            func verify() throws -> Vouched {
                try SignedAnswer.verify(
                    c["answer"] as! [String: Any], ca: ca, node: node, nonce: asked["nonce"] as! String,
                    origin: asked["origin"] as! String, leaf: leaf, systemVouched: true, at: at
                )
            }
            if c["taken"] as! Bool {
                taken += 1
                XCTAssertNoThrow(try verify(), name)
                // an address's answer counts with the system's word alone
                if try verify() == .origin {
                    origins += 1
                    XCTAssertThrowsError(try SignedAnswer.verify(
                        c["answer"] as! [String: Any], ca: ca, node: node, nonce: asked["nonce"] as! String,
                        origin: asked["origin"] as! String, leaf: leaf, systemVouched: false, at: at
                    ), name)
                }
            } else {
                XCTAssertThrowsError(try verify(), name) {
                    XCTAssertEqual(($0 as? Unproven)?.reason, c["refused_for"] as? String, name)
                }
            }
        }
        XCTAssertGreaterThan(taken, 0)
        XCTAssertGreaterThan(origins, 0)
    }

    private func vectorData(_ path: String) throws -> Data {
        var root = URL(fileURLWithPath: #filePath)
        for _ in 0..<5 { root.deleteLastPathComponent() }
        return try Data(contentsOf: root.appendingPathComponent(path))
    }

    private struct OneServer: PinSource {
        let state: TrustState
        func trustState(origin: String) -> TrustState { origin == "https://192.0.2.1:8099" ? state : .unknown }
        func trustState(server id: String) -> TrustState { .unknown }
    }

    private func chain(_ der: Data) throws -> [SecCertificate] {
        [try XCTUnwrap(SecCertificateCreateWithData(nil, der as CFData))]
    }

    // what the page does with a certificate, for each state of what the app knows of its server
    func testThePagesTrust() throws {
        let box = try TestCerts.box()
        let own = try TestCerts.leaf(box)
        let stranger = try TestCerts.selfSigned("proxy")
        let origin = "https://192.0.2.1:8099"
        let host = "192.0.2.1"
        var vouched: Set<Data> = []
        let system: SystemTrust = { chain, _ in vouched.contains(Trust.der(chain[0])) }
        func verdict(_ state: TrustState, _ leaf: Data, _ proven: Proven = Proven()) throws -> PageTrust.Verdict {
            PageTrust(pins: OneServer(state: state), proven: proven, system: system)
                .judge(origin: origin, host: host, chain: try chain(leaf), at: Date())
        }

        XCTAssertEqual(try verdict(.unknown, stranger.der), .system, "a server the app does not know")

        let pinned = Pin(fp: stranger.fp, id: "s1")
        XCTAssertEqual(try verdict(.noCa(pinned), stranger.der), .accept)
        XCTAssertEqual(try verdict(.noCa(pinned), own.der), .system, "the system's to judge, which refuses what it does not trust")
        XCTAssertEqual(try verdict(.noCa(Pin(followed: [origin: stranger.fp])), stranger.der), .accept)

        let confirmed = Pin(ca: box.ca, node: "n", id: "s1")
        XCTAssertEqual(try verdict(.caConfirmed(confirmed), own.der), .accept)
        XCTAssertEqual(try verdict(.caConfirmed(confirmed), stranger.der), .refuse(.notOfTheCa))
        vouched = [stranger.der]
        XCTAssertEqual(try verdict(.caConfirmed(confirmed), stranger.der), .refuse(.notOfTheCa), "the system's trust does not count")
        let proven = Proven()
        proven.passed(confirmed, origin, Pass(fp: stranger.fp, vouched: .cert))
        vouched = []
        XCTAssertEqual(try verdict(.caConfirmed(confirmed), stranger.der, proven), .accept, "a certificate the answer named")
        proven.passed(confirmed, origin, Pass(fp: stranger.fp, vouched: .origin))
        XCTAssertEqual(try verdict(.caConfirmed(confirmed), stranger.der, proven), .refuse(.untrusted), "an origin's answer without the system")
        vouched = [stranger.der]
        XCTAssertEqual(try verdict(.caConfirmed(confirmed), stranger.der, proven), .accept)

        let learned = Pin(node: "n", id: "s1", learned: box.ca)
        XCTAssertEqual(try verdict(.caLearned(learned), stranger.der), .refuse(.untrusted), "learned: trusted is not proven")
        XCTAssertEqual(try verdict(.caLearned(learned), own.der), .refuse(.untrusted), "learned only narrows")
        let shown = Proven()
        shown.passed(learned, origin, Pass(fp: stranger.fp, vouched: .cert))
        XCTAssertEqual(try verdict(.caLearned(learned), stranger.der, shown), .accept)
        vouched = []
        XCTAssertEqual(try verdict(.caLearned(learned), stranger.der, shown), .refuse(.untrusted))
    }

    func testARefusalIsRememberedByOrigin() throws {
        let box = try TestCerts.box()
        let origin = "https://192.0.2.1:8099"
        let trust = PageTrust(pins: OneServer(state: .caConfirmed(Pin(ca: box.ca))), system: { _, _ in false })
        let other = try TestCerts.leaf(try TestCerts.box("deadbeef"))
        XCTAssertEqual(trust.judge(origin: origin, host: "192.0.2.1", chain: try chain(other.der), at: Date()), .refuse(.notOfTheCa))
        XCTAssertEqual(trust.refusal(origin: origin), .notOfTheCa)
        XCTAssertNil(trust.refusal(origin: "https://192.0.2.2:8099"))
        XCTAssertEqual(trust.judge(origin: origin, host: "192.0.2.1", chain: try chain(try TestCerts.leaf(box).der), at: Date()), .accept)
        XCTAssertNil(trust.refusal(origin: origin))
    }

    func testAnAnswerThatDoesNotHold() throws {
        let box = try TestCerts.box()
        let signer = try TestCerts.proofCert(box)
        let leaf = try TestCerts.leaf(box)
        let asked: [String: Any] = ["purpose": "address", "nonce": "bm9uY2U="]
        let origin = "https://massimo.example.invalid"
        func verify(_ answer: [String: Any], _ seen: Data? = nil, vouched: Bool = true) throws -> Vouched {
            try SignedAnswer.verify(
                answer, ca: box.ca, node: "node-a", nonce: "bm9uY2U=", origin: origin, leaf: seen ?? leaf.der,
                systemVouched: vouched, at: Date()
            )
        }
        func reason(_ work: () throws -> Vouched) -> String? {
            do {
                _ = try work()
                return nil
            } catch {
                return (error as? Unproven)?.reason
            }
        }
        XCTAssertEqual(try verify(TestCerts.answer(signer, asked, "node-a", "cert", leaf.fp)), .cert)
        let expired = try TestCerts.leaf(box, from: -30, until: -1)
        XCTAssertEqual(reason { try verify(TestCerts.answer(signer, asked, "node-a", "cert", expired.fp), expired.der) }, "shown certificate")
        let at = TestCerts.answer(signer, asked, "node-a", "origin", origin)
        XCTAssertEqual(try verify(at), .origin)
        XCTAssertEqual(reason { try verify(at, vouched: false) }, "no system authority")
        XCTAssertEqual(reason { try verify(TestCerts.answer(signer, asked, "node-a", "origin", origin + "/massimo")) }, "value", "a path is bound by no answer")
        XCTAssertEqual(reason { try verify(TestCerts.answer(signer, asked, "node-a", "name", origin)) }, "kind")
        let wrong = try TestCerts.proofCert(box, name: "massimo")
        XCTAssertEqual(reason { try verify(TestCerts.answer(wrong, asked, "node-a", "origin", origin)) }, "name")
    }

    private func identityVector() throws -> [String: Any] {
        try XCTUnwrap(JSONSerialization.jsonObject(with: try vectorData("internal/store/testdata/identity_key_vector.json")) as? [String: Any])
    }

    private func text(_ o: [String: Any]) throws -> String {
        String(decoding: try XCTUnwrap(Data(base64Encoded: o["text_base64"] as! String)), as: UTF8.self)
    }

    func testTheHandOverOfTheServersVector() throws {
        let identity = try identityVector()
        let ca = identity["ca"] as! [String: Any]
        let statement = (identity["certificates"] as! [String: Any])["statement"] as! [String: Any]
        let old = statement["certificate_der_base64"] as! String
        let s = KeyStatement(text: try text(statement), signature: statement["signature_base64"] as! String, certificate: old)
        let node = statement["node_id"] as! String
        let fp = Fingerprint.of(try XCTUnwrap(Data(base64Encoded: old)))
        let spki = ca["public_spki_der_base64"] as! String
        // the connection shows a certificate of the vector's CA, made here with its test key
        let vectorCa = try TestCerts.box(key: try TestCerts.privateKey(ca["private_hex"] as! String))
        let leaf = try TestCerts.leaf(vectorCa).der
        func handOver(_ s: KeyStatement, _ fp: String, _ node: String, _ leaf: Data) -> String? {
            KeyStatements.handOver([s], fp: fp, node: node, leaf: leaf, at: Date())
        }
        XCTAssertEqual(CaTrust.fingerprintOf(spki), ca["fingerprint"] as? String)
        XCTAssertEqual(handOver(s, fp, node, leaf), CaTrust.canonical(spki))
        XCTAssertNil(handOver(s, fp, "node-b", leaf), "another node")
        XCTAssertNil(handOver(s, fp, node, try TestCerts.leaf(try TestCerts.box()).der), "a connection of another CA")
        XCTAssertNil(handOver(s, Fingerprint.of(Data([1])), node, leaf), "another pin")
        let changed = KeyStatement(text: s.text.replacingOccurrences(of: "2026", with: "2027"), signature: s.signature, certificate: s.certificate)
        XCTAssertNotEqual(changed.text, s.text)
        XCTAssertNil(handOver(changed, fp, node, leaf), "a text changed")
    }

    func testTheNewKeyOfTheServersVector() throws {
        let identity = try identityVector()
        let statement = (identity["certificates"] as! [String: Any])["new_key"] as! [String: Any]
        let s = KeyStatement(text: try text(statement), signature: statement["signature_base64"] as! String, certificate: "")
        let node = statement["node_id"] as! String
        let old = (identity["ca"] as! [String: Any])["public_spki_der_base64"] as! String
        let new = statement["new_public_spki_der_base64"] as! String
        let newCa = try TestCerts.box(key: try TestCerts.privateKey(statement["new_private_hex"] as! String))
        let leaf = try TestCerts.leaf(newCa).der
        let box = try TestCerts.box()
        func newKey(_ s: KeyStatement, _ ca: String, _ node: String, _ leaf: Data) -> String? {
            KeyStatements.newKey([s], ca: ca, node: node, leaf: leaf, at: Date())
        }
        XCTAssertEqual(CaTrust.fingerprintOf(new), statement["new_fingerprint"] as? String)
        XCTAssertEqual(newKey(s, old, node, leaf), CaTrust.canonical(new))
        XCTAssertNil(newKey(s, old, "node-b", leaf), "another node")
        XCTAssertNil(newKey(s, box.ca, node, leaf), "another pinned key")
        XCTAssertNil(newKey(s, old, node, try TestCerts.leaf(box).der), "a connection of another CA")
        let changed = KeyStatement(text: s.text.replacingOccurrences(of: "2026", with: "2027"), signature: s.signature, certificate: "")
        XCTAssertNotEqual(changed.text, s.text)
        XCTAssertNil(newKey(changed, old, node, leaf), "a text changed")
    }

    func testANewKeyOfTheCaBefore() throws {
        let box = try TestCerts.box()
        let other = try TestCerts.box("deadbeef")
        let next = try TestCerts.box("00000002")
        let last = try TestCerts.box("00000003")
        let node = "node-a"
        func statement(_ from: TestCerts.Made, _ to: TestCerts.Made, of: String = "node-a", signer: TestCerts.Made? = nil) -> KeyStatement {
            KeyStatements.parse(["statements": [TestCerts.statement("ca", of, CaTrust.fingerprintOf(from.ca), to, signer ?? from)]])[0]
        }
        func newKey(_ statements: [KeyStatement], _ of: TestCerts.Made) throws -> String? {
            KeyStatements.newKey(statements, ca: box.ca, node: node, leaf: try TestCerts.leaf(of).der, at: Date())
        }
        let one = statement(box, next)
        let two = statement(next, last)
        XCTAssertEqual(try newKey([one], next), next.ca)
        XCTAssertEqual(try newKey([one, two], last), last.ca, "a chain of two")
        XCTAssertNil(try newKey([two], last), "the first's old key is not the pinned one")
        XCTAssertNil(try newKey([statement(box, next, signer: other)], next), "signed by another")
        XCTAssertNil(try newKey([statement(other, next, signer: box)], next), "signed by the pinned key, naming another as the one before")
        XCTAssertNil(try newKey([one], other), "a connection of another CA")
        XCTAssertNil(try newKey([statement(box, next, of: "node-b")], next), "another node")
        XCTAssertNil(try newKey([one, statement(next, box)], box), "back to the pinned one")
        XCTAssertNil(try newKey([], box), "no statement")
        let handOver = KeyStatement(text: one.text.replacingOccurrences(of: "\nca\n", with: "\ncertificate\n"), signature: one.signature, certificate: "")
        XCTAssertNil(try newKey([handOver], next), "a statement of the other kind")
        let wrongKind = TestCerts.statement("certificate", node, CaTrust.fingerprintOf(box.ca), next, box)
        XCTAssertNil(try newKey(KeyStatements.parse(["statements": [wrongKind]]), next), "a statement of the other kind, well signed")

        // eight statements in a row are followed, nine are not
        var cas = [box]
        var chain: [KeyStatement] = []
        for i in 1...9 {
            cas.append(try TestCerts.box(String(format: "%08d", i)))
            chain.append(statement(cas[i - 1], cas[i]))
        }
        XCTAssertEqual(try newKey(Array(chain.prefix(8)), cas[8]), cas[8].ca)
        XCTAssertNil(try newKey(chain, cas[9]), "more than eight")
    }

    // two homes with one address, each its own CA: the server opened says which holds
    func testTheOpenedServersRecordJudgesWhateverElseHasItsAddress() throws {
        let directory = try TestCerts.directory()
        defer { try? FileManager.default.removeItem(at: directory) }
        let store = ServerStore(file: directory.appendingPathComponent("servers.json"))
        let boxA = try TestCerts.box()
        let boxB = try TestCerts.box("deadbeef")
        let a = try store.save(["node": "a", "lan": "https://192.168.1.20:8099/"])
        let b = try store.save(["node": "b", "lan": "https://192.168.1.20:8099/"])
        store.pinned(id: a.id, ca: boxA.ca)
        store.pinned(id: b.id, ca: boxB.ca)
        let origin = "https://192.168.1.20:8099"
        let page = PageTrust(pins: store, system: { _, _ in false })
        let leafA = try chain(try TestCerts.leaf(boxA).der)
        let leafB = try chain(try TestCerts.leaf(boxB).der)
        func judge(_ leaf: [SecCertificate], _ opened: Server?, at: String? = nil) -> PageTrust.Verdict {
            page.judge(origin: at ?? origin, host: "192.168.1.20", chain: leaf, at: Date(), opened: opened.map { OpenedServer(id: $0.id, origin: origin) })
        }
        XCTAssertEqual(judge(leafA, a), .accept)
        XCTAssertEqual(judge(leafB, a), .refuse(.notOfTheCa), "B's certificate at A's home")
        XCTAssertEqual(judge(leafB, b), .accept)
        XCTAssertEqual(judge(leafA, b), .refuse(.notOfTheCa), "A's certificate at B's home")
        XCTAssertEqual(judge(leafA, nil), .accept, "none opened: the first with a CA")
        let c = try store.save(["node": "c", "lan": "https://192.168.1.21:8099/"])
        store.pinned(id: c.id, ca: boxB.ca)
        XCTAssertEqual(judge(leafB, a, at: "https://192.168.1.21:8099"), .accept, "another origin than the opened one's is looked up")
        XCTAssertEqual(store.trustState(server: "gone"), .unknown)
    }

    // the state is read once for one judgement
    func testTheStateIsReadOnce() throws {
        final class Counted: PinSource {
            var reads = 0
            let state: TrustState
            init(_ state: TrustState) { self.state = state }
            func trustState(origin: String) -> TrustState {
                reads += 1
                return state
            }
            func trustState(server id: String) -> TrustState { .unknown }
        }
        let pins = Counted(.noCa(Pin()))
        let page = PageTrust(pins: pins, system: { _, _ in false })
        _ = page.judge(origin: "https://h", host: "h", chain: try chain(try TestCerts.selfSigned().der), at: Date())
        XCTAssertEqual(pins.reads, 1)
    }

    func testNoCertificateIsRefused() throws {
        let page = PageTrust(pins: OneServer(state: .caConfirmed(Pin(ca: try TestCerts.box().ca))), system: { _, _ in true })
        XCTAssertEqual(page.judge(origin: "https://192.0.2.1:8099", host: "192.0.2.1", chain: [], at: Date()), .refuse(.unreadable))
        let judge = Judge(rule: TrustRule(), host: "h", system: { _, _ in true }, now: { Date() })
        XCTAssertFalse(judge.check(chain: []))
        XCTAssertNil(judge.seen())
    }

    // judged off the caller's thread, each path answering once
    func testTheJudgementIsGivenOnceOffTheMainThread() throws {
        let box = try TestCerts.box()
        let page = PageTrust(pins: OneServer(state: .caConfirmed(Pin(ca: box.ca))), system: { _, _ in false })
        let cases: [([SecCertificate], String, PageTrust.Verdict)] = [
            (try chain(try TestCerts.leaf(box).der), "https://192.0.2.1:8099", .accept),
            (try chain(try TestCerts.selfSigned().der), "https://192.0.2.1:8099", .refuse(.notOfTheCa)),
            (try chain(try TestCerts.selfSigned().der), "https://192.0.2.2:8099", .system),
            ([], "https://192.0.2.1:8099", .refuse(.unreadable))
        ]
        for (leaf, origin, want) in cases {
            let answered = expectation(description: "answered")
            answered.assertForOverFulfill = true
            var read = false
            page.judge(origin: origin, host: "192.0.2.1", opened: nil, at: Date(), chain: {
                XCTAssertFalse(Thread.isMainThread)
                read = true
                return leaf
            }, completion: { verdict in
                XCTAssertFalse(Thread.isMainThread)
                XCTAssertEqual(verdict, want)
                answered.fulfill()
            })
            wait(for: [answered], timeout: 10)
            XCTAssertTrue(read)
        }
    }

    // the system's own check, the name included, under an anchor of the test's
    func testTheSystemsCheckAsksTheName() throws {
        let anchor = try TestCerts.anchor()
        let leaf = try TestCerts.served(anchor)
        let chain = try chain(leaf.der) + self.chain(anchor.der)
        let system = Trust.evaluating(anchors: try self.chain(anchor.der))
        XCTAssertTrue(system(chain, "localhost"))
        XCTAssertTrue(system(chain, "127.0.0.1"))
        XCTAssertFalse(system(chain, "other.example.invalid"), "the name holds")
        XCTAssertFalse(Trust.system(chain, "localhost"), "without the anchor")
    }
}
