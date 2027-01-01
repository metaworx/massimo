// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import CryptoKit
import Foundation
import Security

/// NameLimit is what a box CA's name constraints permit and exclude.
public struct NameLimit: Equatable {
    public let names: [String]
    public let excluded: [String]
    public let addresses: [String]
}

/// CaTrust's rules over a CA's key, a box's CA in a chain and what the
/// page is shown of a certificate, as CaTrust.kt's.
public extension CaTrust {
    /// boxCaName starts the common name of a box's CA.
    static let boxCaName = "Massimo box CA "

    /// keyFingerprint names a key as the server does: the base64 of its SHA-256.
    static func keyFingerprint(_ spki: Data) -> String {
        "SHA256:" + Data(SHA256.hash(data: spki)).base64EncodedString().replacingOccurrences(of: "=", with: "")
    }

    /// fingerprintOf is `keyFingerprint` of a CA key, "" for none.
    static func fingerprintOf(_ ca: String) -> String {
        guard !ca.isEmpty, let spki = Data(base64Encoded: ca) else { return "" }
        return keyFingerprint(spki)
    }

    /// canonical is `ca` in the one base64 form, nil where it is no key.
    static func canonical(_ ca: String) -> String? {
        guard publicKey(ca) != nil, let spki = Data(base64Encoded: ca) else { return nil }
        return spki.base64EncodedString()
    }

    /// proofSubject reports whether `cert`'s subject is the signing certificate's and nothing else.
    static func proofSubject(_ cert: Certificate) -> Bool {
        cert.subject.count == 1 && cert.subject[0].count == 1 && cert.commonNames == [proofName]
    }

    /// selfSigned reports whether `cert`'s own key signed it.
    static func selfSigned(_ der: Data) -> Bool {
        guard let cert = certificate(der), let key = ownKey(der) else { return false }
        return signedBy(cert, key)
    }

    /// ownKey is the key a certificate certifies, of any kind.
    static func ownKey(_ der: Data) -> SecKey? {
        SecCertificateCreateWithData(nil, der as CFData).flatMap(SecCertificateCopyKey)
    }

    /// outdated is the certificate where the CA `ca` signed it and it is outside its dates.
    static func outdated(ca: String, _ der: Data, at: Date) -> Certificate? {
        guard let key = publicKey(ca), let cert = certificate(der),
              !isProofCertificate(cert), signedBy(cert, key), !inDates(cert, at: at)
        else { return nil }
        return cert
    }

    /// boxCa is the certificate of a box's CA in `chain` that signed its leaf.
    static func boxCa(_ chain: [Data], at: Date) -> Certificate? {
        guard let first = chain.first, let leaf = certificate(first), !isProofCertificate(leaf), inDates(leaf, at: at) else { return nil }
        for der in chain.dropFirst() {
            guard let c = certificate(der), c.isAuthority, c.commonNames.contains(where: { $0.hasPrefix(boxCaName) }),
                  c.spki != leaf.spki, let key = publicKey(c.spki.base64EncodedString()), signedBy(leaf, key)
            else { continue }
            return c
        }
        return nil
    }

    /// limitOf are the name constraints of a CA's certificate, nil where it has none or they cannot be read.
    static func limitOf(_ ca: Certificate) -> NameLimit? {
        guard let value = ca.nameConstraints, let outer = Der.only(value), let trees = Der.children(outer.body) else { return nil }
        var names: [String] = []
        var excluded: [String] = []
        var addresses: [String] = []
        for tree in trees {
            guard let subtrees = Der.children(tree.body) else { return nil }
            for subtree in subtrees {
                guard let name = Der.children(subtree.body)?.first else { return nil }
                if name.tag == 0x82 && tree.tag == 0xA0 {
                    names.append(String(decoding: name.body, as: UTF8.self))
                } else if name.tag == 0x82 && tree.tag == 0xA1 {
                    excluded.append(String(decoding: name.body, as: UTF8.self))
                } else if name.tag == 0x87 && tree.tag == 0xA0, let r = range([UInt8](name.body)) {
                    addresses.append(r)
                }
            }
        }
        return NameLimit(names: names, excluded: excluded, addresses: addresses)
    }

    private static func range(_ b: [UInt8]) -> String? {
        guard b.count == 8 || b.count == 32 else { return nil }
        let half = b.count / 2
        let prefix = b[half...].reduce(0) { $0 + $1.nonzeroBitCount }
        let text = half == 4 ? b[..<4].map(String.init).joined(separator: ".") : Origins.ipv6(bytes: Array(b[..<half]))
        return "\(text)/\(prefix)"
    }
}

public extension Certificate {
    /// rfc2253 writes a name as RFC 2253 does, the last part first.
    static func rfc2253(_ name: [[Attribute]]) -> String {
        let types: [Data: String] = [
            Data([0x55, 0x04, 0x03]): "CN", Data([0x55, 0x04, 0x07]): "L", Data([0x55, 0x04, 0x08]): "ST",
            Data([0x55, 0x04, 0x0A]): "O", Data([0x55, 0x04, 0x0B]): "OU", Data([0x55, 0x04, 0x06]): "C",
            Data([0x55, 0x04, 0x09]): "STREET",
            Data([0x09, 0x92, 0x26, 0x89, 0x93, 0xF2, 0x2C, 0x64, 0x01, 0x19]): "DC",
            Data([0x09, 0x92, 0x26, 0x89, 0x93, 0xF2, 0x2C, 0x64, 0x01, 0x01]): "UID"
        ]
        return name.reversed().map { set in
            set.map { a in
                guard let type = types[a.type], let text = a.text else {
                    return dotted(a.type) + "=#" + a.der.map { String(format: "%02x", $0) }.joined()
                }
                return type + "=" + escaped(text)
            }.joined(separator: "+")
        }.joined(separator: ",")
    }

    private static func escaped(_ text: String) -> String {
        var out = ""
        for (i, c) in text.enumerated() {
            if ",+\"\\<>;".contains(c) || (i == 0 && (c == "#" || c == " ")) || (i == text.count - 1 && c == " ") { out.append("\\") }
            out.append(c)
        }
        return out
    }

    private static func dotted(_ oid: Data) -> String {
        var arcs: [Int] = []
        var n = 0
        for byte in oid {
            n = n << 7 | Int(byte & 0x7F)
            if byte & 0x80 == 0 {
                if arcs.isEmpty {
                    let first = min(n / 40, 2)
                    arcs = [first, n - 40 * first]
                } else {
                    arcs.append(n)
                }
                n = 0
            }
        }
        return arcs.map(String.init).joined(separator: ".")
    }
}
