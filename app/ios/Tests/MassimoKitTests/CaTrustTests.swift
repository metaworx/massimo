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

    func testThePagesTrust() throws {
        let box = try TestCerts.authority()
        let other = try TestCerts.authority()
        struct OneServer: ServerStore {
            let ca: String
            func list() -> [[String: Any]] { [] }
            func caKey(origin: String) -> String? { origin == "https://192.0.2.1:8099" ? ca : nil }
        }
        let trust = PageTrust(store: OneServer(ca: box.ca))
        let origin = "https://192.0.2.1:8099"
        XCTAssertEqual(trust.judge(origin: origin, leaf: try TestCerts.leaf(other), at: Date()), .refuse(.notOfTheCa))
        XCTAssertEqual(trust.refusal(origin: origin), .notOfTheCa)
        XCTAssertNil(trust.refusal(origin: "https://192.0.2.2:8099"))
        XCTAssertEqual(trust.judge(origin: origin, leaf: try TestCerts.leaf(box), at: Date()), .accept)
        XCTAssertNil(trust.refusal(origin: origin))
        XCTAssertEqual(trust.judge(origin: "https://192.0.2.2:8099", leaf: try TestCerts.leaf(box), at: Date()), .system)
    }
}
