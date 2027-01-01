// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Security

// The texts a server signs (docs/api-v1.md, "The signed answer" and "Key
// statements"), as SignedTexts.kt's.

/// Unproven is an address that did not prove it is the server's.
public struct Unproven: Error, Equatable {
    public let reason: String
    /// later is a refusal that may pass: asked again at another time.
    public let later: Bool

    public init(_ reason: String, later: Bool = false) {
        self.reason = reason
        self.later = later
    }

    /// textKey names the words the page is given.
    public var textKey: String {
        if reason == "plain" { return "probe_ca_plain" }
        return later || reason == "no system authority" ? "err_unproven" : "err_unproven_learned"
    }
}

private func signed(_ text: String, _ signature: String, _ key: SecKey) -> Bool {
    guard !signature.isEmpty, let sig = Data(base64Encoded: signature) else { return false }
    return SecKeyVerifySignature(key, .ecdsaSignatureMessageX962SHA256, Data(text.utf8) as CFData, sig as CFData, nil)
}

private func lines(of text: String) -> [String] {
    text.split(separator: "\n", omittingEmptySubsequences: false).map(String.init)
}

/// SignedAnswer is the server's signed answer for an address.
public enum SignedAnswer {
    private static let label = "massimo server proof v1"
    public static let purpose = "address"

    /// verify takes `answer` for the request with `nonce` and `origin` over a
    /// connection that showed `leaf`, where the CA `ca` signed it for `node`.
    public static func verify(
        _ answer: [String: Any], ca: String, node: String, nonce: String, origin: String, leaf: Data,
        systemVouched: Bool, at: Date
    ) throws -> Vouched {
        guard let caKey = CaTrust.publicKey(ca) else { throw Unproven("no pinned CA") }
        guard let der = Data(base64Encoded: JSON.str(answer, "certificate")), let cert = CaTrust.certificate(der)
        else { throw Unproven("certificate") }
        if !CaTrust.signedBy(cert, caKey) { throw Unproven("ca") }
        if !CaTrust.inDates(cert, at: at) { throw Unproven("dates") }
        if !CaTrust.proofSubject(cert) { throw Unproven("name") }
        let text = JSON.str(answer, "text")
        guard let key = CaTrust.ownKey(der), signed(text, JSON.str(answer, "signature"), key) else { throw Unproven("signature") }
        let l = lines(of: text)
        if l.count != 6 || l[0] != label { throw Unproven("label") }
        if l[1] != purpose { throw Unproven("purpose") }
        if l[2] != nonce { throw Unproven("nonce") }
        if node.isEmpty || l[3] != node { throw Unproven("node") }
        let value = l[5]
        switch l[4] {
        case "cert":
            let seen = Fingerprint.of(leaf)
            if !value.split(separator: ",").contains(where: { Fingerprint.same(String($0), seen) }) { throw Unproven("value") }
            guard let shown = CaTrust.certificate(leaf), !CaTrust.isProofCertificate(shown), CaTrust.inDates(shown, at: at)
            else { throw Unproven("shown certificate") }
            return .cert
        case "origin":
            if value != origin || !origin.hasPrefix("https://") { throw Unproven("value") }
            if !systemVouched { throw Unproven("no system authority") }
            return .origin
        default:
            throw Unproven("kind")
        }
    }
}

/// KeyStatement is one statement of a server about its keys.
public struct KeyStatement: Equatable {
    public let text: String
    public let signature: String
    public let certificate: String
}

public enum KeyStatements {
    private static let label = "massimo key statement v1"
    public static let maxChain = 8
    private static let maxStatements = 64

    public static func parse(_ o: [String: Any]) -> [KeyStatement] {
        (o["statements"] as? [Any] ?? []).prefix(maxStatements).compactMap { value in
            (value as? [String: Any]).map {
                KeyStatement(text: JSON.str($0, "text"), signature: JSON.str($0, "signature"), certificate: JSON.str($0, "certificate"))
            }
        }
    }

    private static func lines(_ s: KeyStatement, _ kind: String, _ node: String) -> [String]? {
        let l = MassimoKit.lines(of: s.text)
        return l.count == 6 && l[0] == label && l[1] == kind && !node.isEmpty && l[2] == node ? l : nil
    }

    /// handOver is the CA the server's pinned self-signed certificate `fp` hands over to, which `leaf` is of.
    public static func handOver(_ statements: [KeyStatement], fp: String, node: String, leaf: Data, at: Date) -> String? {
        guard let pinned = Fingerprint.canonical(fp) else { return nil }
        for s in statements.reversed() {
            guard let l = lines(s, "certificate", node), let old = Data(base64Encoded: s.certificate),
                  l[3] == pinned, Fingerprint.of(old) == pinned, CaTrust.selfSigned(old),
                  let key = CaTrust.ownKey(old), signed(s.text, s.signature, key),
                  let ca = CaTrust.canonical(l[4])
            else { continue }
            if CaTrust.serves(leaf, ca: ca, at: at) { return ca }
        }
        return nil
    }

    /// newKey is the CA the pinned `ca` was followed by, over at most `maxChain` statements, which `leaf` is of.
    public static func newKey(_ statements: [KeyStatement], ca: String, node: String, leaf: Data, at: Date) -> String? {
        guard var current = CaTrust.canonical(ca) else { return nil }
        var seen: Set<String> = [current]
        while true {
            guard let key = CaTrust.publicKey(current) else { return nil }
            let print = CaTrust.fingerprintOf(current)
            let next = statements.reversed().lazy.compactMap { s -> String? in
                guard let l = lines(s, "ca", node), l[3] == print, signed(s.text, s.signature, key) else { return nil }
                return CaTrust.canonical(l[4])
            }.first
            guard let next else { break }
            if !seen.insert(next).inserted || seen.count > maxChain + 1 { return nil }
            current = next
        }
        return seen.count > 1 && CaTrust.serves(leaf, ca: current, at: at) ? current : nil
    }
}
