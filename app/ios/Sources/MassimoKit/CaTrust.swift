// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Security

/// Certificate is what the rules of a box's CA read of a certificate's DER.
public struct Certificate: Equatable {
    /// tbs is the signed part as it is in the DER, its tag and length included.
    public let tbs: Data
    /// signatureAlgorithm is the OID the certificate is signed with, in DER, its value alone.
    public let signatureAlgorithm: Data
    public let signature: Data
    public let notBefore: Date
    public let notAfter: Date
    /// subject and issuer are the names' parts, as the DER orders them.
    public let subject: [[Attribute]]
    public let issuer: [[Attribute]]
    /// spki is the SubjectPublicKeyInfo.
    public let spki: Data
    /// isAuthority is basicConstraints' cA.
    public let isAuthority: Bool
    /// nameConstraints is the extension's value, nil where there is none.
    public let nameConstraints: Data?
    /// names are the subject's alternative names that are DNS names and IP addresses.
    public let names: [String]

    /// commonNames are the subject's common names.
    public var commonNames: [String] {
        subject.joined().filter { $0.type == Data([0x55, 0x04, 0x03]) }.compactMap(\.text)
    }

    /// Attribute is one pair of a Name: the type's OID value, the value's
    /// text where it is a string, and its DER.
    public struct Attribute: Equatable {
        public let type: Data
        public let text: String?
        public let der: Data
    }
}

/// Refusal is why a certificate is not the server's under its CA.
public enum Refusal: String, Error, Equatable {
    case unreadable
    /// untrusted is a certificate that is not the pinned one, or that the
    /// phone's authorities do not vouch for, or not for the name asked.
    case untrusted
    /// proofCertificate is the signed answer's certificate, which is never a server's.
    case proofCertificate
    case notOfTheCa
    /// outdated is a certificate the CA signed that is outside its dates.
    case outdated
}

/// CaTrust is the app's rules of a certificate under a server's CA (AP
/// ServerTrust, "What the app keeps and checks"; docs/app.md, "The server's
/// CA"): the pinned CA key signed it and it is within its dates; its names
/// are not compared. The leaf alone is judged, never a chain: a certificate
/// of the box's CA signs no other. A CA key is its SubjectPublicKeyInfo in
/// base64, as CaTrust.kt's.
public enum CaTrust {
    /// proofName is the subject common name of the signing certificate of the signed answer (D36-B), which is no server certificate.
    public static let proofName = "massimo server proof"

    private static let ecPublicKey = oid([0x2A, 0x86, 0x48, 0xCE, 0x3D, 0x02, 0x01])
    // the curves, by their OID and the length of an uncompressed point
    private static let curves: [(oid: Data, bits: Int, point: Int)] = [
        (oid([0x2A, 0x86, 0x48, 0xCE, 0x3D, 0x03, 0x01, 0x07]), 256, 65),
        (oid([0x2B, 0x81, 0x04, 0x00, 0x22]), 384, 97),
        (oid([0x2B, 0x81, 0x04, 0x00, 0x23]), 521, 133)
    ]
    // ecdsa-with-SHA256, -SHA384 and -SHA512,
    // and sha256-, sha384- and sha512WithRSAEncryption, which a certificate of a server's own may carry
    private static let algorithms: [(oid: Data, algorithm: SecKeyAlgorithm)] = [
        (oid([0x2A, 0x86, 0x48, 0x86, 0xF7, 0x0D, 0x01, 0x01, 0x0B]), .rsaSignatureMessagePKCS1v15SHA256),
        (oid([0x2A, 0x86, 0x48, 0x86, 0xF7, 0x0D, 0x01, 0x01, 0x0C]), .rsaSignatureMessagePKCS1v15SHA384),
        (oid([0x2A, 0x86, 0x48, 0x86, 0xF7, 0x0D, 0x01, 0x01, 0x0D]), .rsaSignatureMessagePKCS1v15SHA512),
        (oid([0x2A, 0x86, 0x48, 0xCE, 0x3D, 0x04, 0x03, 0x02]), .ecdsaSignatureMessageX962SHA256),
        (oid([0x2A, 0x86, 0x48, 0xCE, 0x3D, 0x04, 0x03, 0x03]), .ecdsaSignatureMessageX962SHA384),
        (oid([0x2A, 0x86, 0x48, 0xCE, 0x3D, 0x04, 0x03, 0x04]), .ecdsaSignatureMessageX962SHA512)
    ]

    private static func oid(_ b: [UInt8]) -> Data { Data(b) }

    /// publicKey is the elliptic-curve key `ca` (SubjectPublicKeyInfo, base64), nil where it is none.
    public static func publicKey(_ ca: String) -> SecKey? {
        guard !ca.isEmpty, let spki = Data(base64Encoded: ca),
              let top = Der.only(spki), top.tag == 0x30,
              let parts = Der.children(top.body), parts.count == 2,
              parts[0].tag == 0x30, parts[1].tag == 0x03,
              let algorithm = Der.children(parts[0].body), algorithm.count == 2,
              algorithm[0].tag == 0x06, algorithm[0].body == ecPublicKey, algorithm[1].tag == 0x06,
              let curve = curves.first(where: { $0.oid == algorithm[1].body }),
              parts[1].body.count == curve.point + 1, parts[1].body.first == 0
        else { return nil }
        let attributes: [CFString: Any] = [
            kSecAttrKeyType: kSecAttrKeyTypeECSECPrimeRandom,
            kSecAttrKeyClass: kSecAttrKeyClassPublic,
            kSecAttrKeySizeInBits: curve.bits
        ]
        return SecKeyCreateWithData(Data(parts[1].body.dropFirst()) as CFData, attributes as CFDictionary, nil)
    }

    /// certificate reads a certificate from its DER form, nil where it is none.
    public static func certificate(_ der: Data) -> Certificate? {
        guard let top = Der.only(der), top.tag == 0x30,
              let outer = Der.children(top.body), outer.count == 3,
              outer[0].tag == 0x30, outer[1].tag == 0x30, outer[2].tag == 0x03,
              let algorithm = Der.children(outer[1].body), let algorithmID = algorithm.first, algorithmID.tag == 0x06,
              outer[2].body.first == 0,
              var fields = Der.children(outer[0].body)
        else { return nil }
        if fields.first?.tag == 0xA0 { fields.removeFirst() } // the version
        // serial, signature, issuer, validity, subject, the key
        guard fields.count >= 6, fields[1].body == outer[1].body, fields[2].tag == 0x30, fields[3].tag == 0x30,
              fields[4].tag == 0x30, fields[5].tag == 0x30,
              let validity = Der.children(fields[3].body), validity.count == 2,
              let notBefore = Der.time(validity[0]), let notAfter = Der.time(validity[1]),
              let issuer = name(fields[2]), let subject = name(fields[4])
        else { return nil }
        var isAuthority = false
        var constraints: Data?
        var names: [String] = []
        if let wrapped = fields.dropFirst(6).first(where: { $0.tag == 0xA3 }),
           let list = Der.only(wrapped.body), let extensions = Der.children(list.body) {
            for e in extensions {
                guard let parts = Der.children(e.body), parts.count >= 2, parts[0].tag == 0x06, let value = parts.last, value.tag == 0x04 else { continue }
                switch parts[0].body {
                case Data([0x55, 0x1D, 0x13]):
                    isAuthority = Der.only(value.body).flatMap { Der.children($0.body) }?.first.map { $0.tag == 0x01 && $0.body != Data([0]) } ?? false
                case Data([0x55, 0x1D, 0x1E]):
                    constraints = value.body
                case Data([0x55, 0x1D, 0x11]):
                    names = alternativeNames(value.body)
                default:
                    break
                }
            }
        }
        return Certificate(
            tbs: outer[0].whole,
            signatureAlgorithm: algorithmID.body,
            signature: Data(outer[2].body.dropFirst()),
            notBefore: notBefore,
            notAfter: notAfter,
            subject: subject,
            issuer: issuer,
            spki: fields[5].whole,
            isAuthority: isAuthority,
            nameConstraints: constraints,
            names: names
        )
    }

    private static func alternativeNames(_ value: Data) -> [String] {
        guard let list = Der.only(value), let all = Der.children(list.body) else { return [] }
        return all.compactMap { n in
            if n.tag == 0x82 { return String(decoding: n.body, as: UTF8.self) }
            if n.tag != 0x87 { return nil }
            let b = [UInt8](n.body)
            if b.count == 4 { return b.map(String.init).joined(separator: ".") }
            // as Java writes it: eight parts, none left out
            if b.count == 16 { return (0..<8).map { String(Int(b[2 * $0]) << 8 | Int(b[2 * $0 + 1]), radix: 16) }.joined(separator: ":") }
            return nil
        }
    }

    // name are the parts of a Name: a SEQUENCE of SETs of pairs. A name that
    // cannot be read makes the certificate none, so that the signed answer's
    // is not passed by an unknown string form.
    private static func name(_ name: Der.Value) -> [[Certificate.Attribute]]? {
        guard let sets = Der.children(name.body) else { return nil }
        var out: [[Certificate.Attribute]] = []
        for set in sets {
            guard let pairs = Der.children(set.body) else { return nil }
            var part: [Certificate.Attribute] = []
            for pair in pairs {
                guard let kv = Der.children(pair.body), kv.count == 2, kv[0].tag == 0x06 else { return nil }
                let encoding: String.Encoding?
                switch kv[1].tag {
                case 0x0C, 0x13, 0x16: encoding = .utf8 // UTF8String, PrintableString, IA5String
                case 0x14: encoding = .isoLatin1 // TeletexString
                case 0x1E: encoding = .utf16BigEndian // BMPString
                case 0x1C: encoding = .utf32BigEndian // UniversalString
                default: encoding = nil
                }
                let text = encoding.flatMap { String(data: kv[1].body, encoding: $0) }
                if text == nil && (encoding != nil || kv[0].body == Data([0x55, 0x04, 0x03])) { return nil }
                part.append(Certificate.Attribute(type: kv[0].body, text: text, der: kv[1].whole))
            }
            out.append(part)
        }
        return out
    }

    /// signedBy reports whether `key`'s private key signed `cert`.
    public static func signedBy(_ cert: Certificate, _ key: SecKey) -> Bool {
        guard let algorithm = algorithms.first(where: { $0.oid == cert.signatureAlgorithm })?.algorithm else { return false }
        return SecKeyVerifySignature(key, algorithm, cert.tbs as CFData, cert.signature as CFData, nil)
    }

    /// inDates reports whether `at` is within `cert`'s validity.
    public static func inDates(_ cert: Certificate, at: Date) -> Bool {
        at >= cert.notBefore && at <= cert.notAfter
    }

    /// isProofCertificate reports whether `cert` is marked as signing answers alone: its common name is `proofName`.
    public static func isProofCertificate(_ cert: Certificate) -> Bool {
        cert.commonNames.contains(proofName)
    }

    /// leaf is the DER of the certificate a connection showed first, never
    /// one of its chain; nil where `trust` holds none.
    public static func leaf(of trust: SecTrust) -> Data? {
        (SecTrustCopyCertificateChain(trust) as? [SecCertificate])?.first.map { SecCertificateCopyData($0) as Data }
    }

    /// judge is why the certificate `der` is no server certificate of the CA
    /// `ca` at `at`, nil where it is one: signed by its key, within its dates,
    /// and not the signing certificate, which the same key signed.
    public static func judge(_ der: Data, ca: String, at: Date) -> Refusal? {
        guard let cert = certificate(der) else { return .unreadable }
        if isProofCertificate(cert) { return .proofCertificate }
        guard let key = publicKey(ca), signedBy(cert, key) else { return .notOfTheCa }
        return inDates(cert, at: at) ? nil : .outdated
    }

    /// serves reports whether `der` is a server certificate of the CA `ca` at `at`.
    public static func serves(_ der: Data, ca: String, at: Date) -> Bool {
        judge(der, ca: ca, at: at) == nil
    }
}

// Der reads the few DER values of a certificate and of a key: a tag of one
// byte and a definite length, nothing else.
enum Der {
    struct Value {
        let tag: UInt8
        let body: Data
        let whole: Data
    }

    static func read(_ b: [UInt8], _ at: Int) -> (Value, Int)? {
        var i = at
        guard i + 2 <= b.count else { return nil }
        let tag = b[i]
        if tag & 0x1F == 0x1F { return nil }
        i += 1
        var n = Int(b[i])
        i += 1
        if n >= 0x80 {
            let count = n & 0x7F
            guard count >= 1, count <= 3, i + count <= b.count else { return nil }
            n = 0
            for _ in 0..<count {
                n = n << 8 | Int(b[i])
                i += 1
            }
        }
        guard i + n <= b.count else { return nil }
        return (Value(tag: tag, body: Data(b[i..<i + n]), whole: Data(b[at..<i + n])), i + n)
    }

    // only is the one value `d` is, nil where bytes follow it.
    static func only(_ d: Data) -> Value? {
        let b = [UInt8](d)
        guard let (v, end) = read(b, 0), end == b.count else { return nil }
        return v
    }

    static func children(_ d: Data) -> [Value]? {
        let b = [UInt8](d)
        var out: [Value] = []
        var i = 0
        while i < b.count {
            guard let (v, end) = read(b, i) else { return nil }
            out.append(v)
            i = end
        }
        return out
    }

    // time reads a UTCTime (YYMMDDHHMMSSZ, 1950 to 2049) or a GeneralizedTime (YYYYMMDDHHMMSSZ).
    static func time(_ v: Value) -> Date? {
        let b = [UInt8](v.body)
        let digits: Int
        switch v.tag {
        case 0x17: digits = 12
        case 0x18: digits = 14
        default: return nil
        }
        guard b.count == digits + 1, b[digits] == UInt8(ascii: "Z"),
              b[0..<digits].allSatisfy({ $0 >= 0x30 && $0 <= 0x39 })
        else { return nil }
        let pairs = stride(from: 0, to: digits, by: 2).map { Int(b[$0] - 0x30) * 10 + Int(b[$0 + 1] - 0x30) }
        let year: Int
        let rest: [Int]
        if v.tag == 0x17 {
            year = pairs[0] >= 50 ? 1900 + pairs[0] : 2000 + pairs[0]
            rest = Array(pairs.dropFirst())
        } else {
            year = pairs[0] * 100 + pairs[1]
            rest = Array(pairs.dropFirst(2))
        }
        var calendar = Calendar(identifier: .gregorian)
        calendar.timeZone = TimeZone(identifier: "UTC")!
        let parts = DateComponents(year: year, month: rest[0], day: rest[1], hour: rest[2], minute: rest[3], second: rest[4])
        guard parts.isValidDate(in: calendar) else { return nil }
        return calendar.date(from: parts)
    }
}
