// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Security
import XCTest

/// TestCerts makes the certificates of the trust's tests, as TestCerts of the
/// Android tests does: keys of this run alone, never stored, and the DER
/// written here.
enum TestCerts {
    struct Authority {
        let key: SecKey
        /// ca is the key as the app holds it: SubjectPublicKeyInfo, base64.
        let ca: String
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

    private static func newKey() throws -> SecKey {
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

    private static func value(_ tag: UInt8, _ body: [UInt8]) -> [UInt8] {
        let n = body.count
        if n < 0x80 { return [tag, UInt8(n)] + body }
        if n < 0x100 { return [tag, 0x81, UInt8(n)] + body }
        return [tag, 0x82, UInt8(n >> 8), UInt8(n & 0xFF)] + body
    }

    private static func sequence(_ body: [UInt8]) -> [UInt8] { value(0x30, body) }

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
