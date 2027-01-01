// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import CryptoKit
import Foundation
import Security
import XCTest

@testable import MassimoKit

/// TestCerts makes the certificates of the trust's tests, as TestCerts of the
/// Android tests does: keys of this run alone, never stored, and the DER
/// written here.
enum TestCerts {
    struct Authority {
        let key: SecKey
        /// ca is the key as the app holds it: SubjectPublicKeyInfo, base64.
        let ca: String
    }

    /// Made is a certificate with the key of its own.
    struct Made {
        let der: Data
        let key: SecKey
        /// name is the subject's common name.
        let name: String
        /// ca is the public key in a Pin's form.
        let ca: String
        var fp: String { Fingerprint.of(der) }
    }

    /// box is a CA as a box's, `Massimo box CA` and eight digits, with a name limit.
    static func box(_ digits: String = "0badcafe", key: SecKey? = nil) throws -> Made {
        let key = try key ?? newKey()
        let name = "Massimo box CA " + digits
        func dns(_ n: String) -> [UInt8] { sequence(value(0x82, Array(n.utf8))) }
        let permitted = value(0xA0, dns("local") + dns("home.arpa") + sequence(value(0x87, [192, 168, 0, 0, 255, 255, 0, 0])))
        let excluded = value(0xA1, dns(".co.uk"))
        let constraints = extension_([0x55, 0x1D, 0x13], sequence(value(0x01, [0xFF])), critical: true)
            + extension_([0x55, 0x1D, 0x1E], sequence(permitted + excluded), critical: true)
        return try made(signer: key, issuer: name, name: name, key: key, extensions: constraints)
    }

    /// leaf is a server certificate `by` signs, for 127.0.0.1 and localhost.
    static func leaf(_ by: Made, name: String = "massimo", from: Int = -1, until: Int = 30) throws -> Made {
        try made(signer: by.key, issuer: by.name, name: name, key: try newKey(), from: from, until: until, extensions: alternativeNames)
    }

    /// anchor is a CA without a name limit, for the system's own check.
    static func anchor() throws -> Made {
        let key = try newKey()
        let name = "massimo test anchor"
        let constraints = extension_([0x55, 0x1D, 0x13], sequence(value(0x01, [0xFF])), critical: true)
        return try made(signer: key, issuer: name, name: name, key: key, extensions: constraints)
    }

    /// served is a server certificate `by` signs as the system wants one: with the names and the use of a server's.
    static func served(_ by: Made) throws -> Made {
        let use = extension_([0x55, 0x1D, 0x25], sequence(value(0x06, [0x2B, 0x06, 0x01, 0x05, 0x05, 0x07, 0x03, 0x01])), critical: false)
        return try made(signer: by.key, issuer: by.name, name: "massimo", key: try newKey(), extensions: alternativeNames + use)
    }

    /// privateKey is the P-256 private key of `hex`, for the fake keys of the Go vectors.
    static func privateKey(_ hex: String) throws -> SecKey {
        let digits = Array(hex)
        let raw = Data(stride(from: 0, to: digits.count, by: 2).map { UInt8(String(digits[$0...$0 + 1]), radix: 16)! })
        let x963 = try P256.Signing.PrivateKey(rawRepresentation: raw).x963Representation
        var error: Unmanaged<CFError>?
        let attributes: [CFString: Any] = [kSecAttrKeyType: kSecAttrKeyTypeECSECPrimeRandom, kSecAttrKeyClass: kSecAttrKeyClassPrivate, kSecAttrKeySizeInBits: 256]
        guard let key = SecKeyCreateWithData(x963 as CFData, attributes as CFDictionary, &error) else { throw error!.takeRetainedValue() }
        return key
    }

    /// selfSigned is a certificate of its own, as a server's before the CA.
    static func selfSigned(_ name: String = "massimo") throws -> Made {
        let key = try newKey()
        return try made(signer: key, issuer: name, name: name, key: key, extensions: alternativeNames)
    }

    /// proofCert is a signing certificate `by` signs, as the signed answer's.
    static func proofCert(_ by: Made, name: String = "massimo server proof", from: Int = -1, until: Int = 30) throws -> Made {
        try made(signer: by.key, issuer: by.name, name: name, key: try newKey(), from: from, until: until)
    }

    /// sign is `text` signed by `key`, as the server signs a statement and an answer.
    static func sign(_ text: String, _ key: SecKey) -> String {
        var error: Unmanaged<CFError>?
        let signature = SecKeyCreateSignature(key, .ecdsaSignatureMessageX962SHA256, Data(text.utf8) as CFData, &error)
        return (signature! as Data).base64EncodedString()
    }

    /// statement is a key statement of `kind` signed by `by`: for `node`, naming `pinned` and the new CA `new`.
    static func statement(_ kind: String, _ node: String, _ pinned: String, _ new: Made, _ by: Made) -> [String: Any] {
        let text = ["massimo key statement v1", kind, node, pinned, new.ca, "2026-12-14"].joined(separator: "\n")
        return ["text": text, "signature": sign(text, by.key), "certificate": kind == "certificate" ? by.der.base64EncodedString() : ""]
    }

    /// answer is a signed answer of `signer`'s for the request `asked`, naming `kind` and `value`.
    static func answer(_ signer: Made, _ asked: [String: Any], _ node: String, _ kind: String, _ value: String) -> [String: Any] {
        let text = ["massimo server proof v1", asked["purpose"] as! String, asked["nonce"] as! String, node, kind, value].joined(separator: "\n")
        return ["text": text, "signature": sign(text, signer.key), "certificate": signer.der.base64EncodedString()]
    }

    private static var alternativeNames: [UInt8] {
        extension_([0x55, 0x1D, 0x11], sequence(value(0x82, Array("localhost".utf8)) + value(0x87, [127, 0, 0, 1])), critical: false)
    }

    private static func extension_(_ oid: [UInt8], _ body: [UInt8], critical: Bool) -> [UInt8] {
        sequence(value(0x06, oid) + (critical ? value(0x01, [0xFF]) : []) + value(0x04, body))
    }

    private static func made(
        signer: SecKey, issuer: String, name: String, key: SecKey, from: Int = -1, until: Int = 30, extensions: [UInt8] = []
    ) throws -> Made {
        let der = try certificate(
            signer: signer, issuer: issuer, name: name, key: key, from: from, until: until,
            trailing: extensions.isEmpty ? [] : value(0xA3, sequence(extensions))
        )
        return Made(der: der, key: key, name: name, ca: try spki(key).base64EncodedString())
    }

    static func authority() throws -> Authority {
        let key = try newKey()
        return Authority(key: key, ca: try spki(key).base64EncodedString())
    }

    /// leaf is the DER of a certificate with the common name `name`, signed
    /// by `authority`, valid from `from` to `until`, in days from now; the
    /// rest makes one that is wrong in one point.
    static func leaf(
        _ authority: Authority, name: String = "sample-box", nameTag: UInt8 = 0x0C, from: Int = -1, until: Int = 30,
        generalized: Bool = false, outerAlgorithm: [UInt8]? = nil, trailing: [UInt8] = []
    ) throws -> Data {
        try certificate(
            signer: authority.key, issuer: "test authority", name: name, nameTag: nameTag, key: try newKey(),
            from: from, until: until, generalized: generalized, outerAlgorithm: outerAlgorithm, trailing: trailing
        )
    }

    /// chained is a certificate not of `authority`'s key that the system still
    /// builds a chain for: its issuer's certificate, a CA's by its
    /// constraints, is one `authority` signed. Both are returned, the leaf first.
    static func chained(_ authority: Authority) throws -> (leaf: Data, issuer: Data) {
        let middle = try newKey()
        // [3] extensions: basicConstraints (2.5.29.19), critical, cA TRUE
        let constraints = value(0xA3, sequence(sequence(
            value(0x06, [0x55, 0x1D, 0x13]) + value(0x01, [0xFF]) + value(0x04, sequence(value(0x01, [0xFF])))
        )))
        let issuer = try certificate(signer: authority.key, issuer: "test authority", name: "middle", key: middle, trailing: constraints)
        let leaf = try certificate(signer: middle, issuer: "middle", name: "stranger-box", key: try newKey())
        return (leaf, issuer)
    }

    private static func certificate(
        signer: SecKey, issuer: String, name: String, nameTag: UInt8 = 0x0C, key: SecKey, from: Int = -1, until: Int = 30,
        generalized: Bool = false, outerAlgorithm: [UInt8]? = nil, trailing: [UInt8] = []
    ) throws -> Data {
        let ecdsaSHA256 = sequence(value(0x06, [0x2A, 0x86, 0x48, 0xCE, 0x3D, 0x04, 0x03, 0x02]))
        let text: [UInt8] = nameTag == 0x1E ? [UInt8](name.data(using: .utf16BigEndian)!) : Array(name.utf8)
        var fields: [UInt8] = value(0xA0, value(0x02, [2])) // version 3
        fields += value(0x02, [1]) // serial
        fields += ecdsaSHA256
        fields += commonName(issuer, 0x0C)
        fields += sequence(time(from, generalized) + time(until, generalized))
        fields += sequence(value(0x31, sequence(value(0x06, [0x55, 0x04, 0x03]) + value(nameTag, text))))
        fields += [UInt8](try spki(key))
        fields += trailing
        let tbs = sequence(fields)
        var error: Unmanaged<CFError>?
        guard let signature = SecKeyCreateSignature(signer, .ecdsaSignatureMessageX962SHA256, Data(tbs) as CFData, &error) else {
            throw error!.takeRetainedValue()
        }
        return Data(sequence(tbs + (outerAlgorithm ?? ecdsaSHA256) + value(0x03, [0] + [UInt8](signature as Data))))
    }

    static func newKey() throws -> SecKey {
        var error: Unmanaged<CFError>?
        let attributes: [CFString: Any] = [kSecAttrKeyType: kSecAttrKeyTypeECSECPrimeRandom, kSecAttrKeySizeInBits: 256]
        guard let key = SecKeyCreateRandomKey(attributes as CFDictionary, &error) else { throw error!.takeRetainedValue() }
        return key
    }

    private static func spki(_ key: SecKey) throws -> Data {
        var error: Unmanaged<CFError>?
        let public_ = try XCTUnwrap(SecKeyCopyPublicKey(key))
        guard let point = SecKeyCopyExternalRepresentation(public_, &error) else { throw error!.takeRetainedValue() }
        let algorithm = sequence(
            value(0x06, [0x2A, 0x86, 0x48, 0xCE, 0x3D, 0x02, 0x01]) + value(0x06, [0x2A, 0x86, 0x48, 0xCE, 0x3D, 0x03, 0x01, 0x07])
        )
        return Data(sequence(algorithm + value(0x03, [0] + [UInt8](point as Data))))
    }

    static func value(_ tag: UInt8, _ body: [UInt8]) -> [UInt8] {
        let n = body.count
        if n < 0x80 { return [tag, UInt8(n)] + body }
        if n < 0x100 { return [tag, 0x81, UInt8(n)] + body }
        return [tag, 0x82, UInt8(n >> 8), UInt8(n & 0xFF)] + body
    }

    static func sequence(_ body: [UInt8]) -> [UInt8] { value(0x30, body) }

    private static func commonName(_ name: String, _ tag: UInt8) -> [UInt8] {
        sequence(value(0x31, sequence(value(0x06, [0x55, 0x04, 0x03]) + value(tag, Array(name.utf8)))))
    }

    // UTCTime, or GeneralizedTime with the year in four digits
    private static func time(_ days: Int, _ generalized: Bool) -> [UInt8] {
        let format = DateFormatter()
        format.locale = Locale(identifier: "en_US_POSIX")
        format.timeZone = TimeZone(identifier: "UTC")
        format.dateFormat = generalized ? "yyyyMMddHHmmss'Z'" : "yyMMddHHmmss'Z'"
        return value(generalized ? 0x18 : 0x17, Array(format.string(from: Date().addingTimeInterval(Double(days) * 86400)).utf8))
    }
}

extension TestCerts {
    /// directory is a new directory of this test's own.
    static func directory() throws -> URL {
        let url = FileManager.default.temporaryDirectory.appendingPathComponent("massimo-test-" + UUID().uuidString)
        try FileManager.default.createDirectory(at: url, withIntermediateDirectories: true)
        return url
    }
}
