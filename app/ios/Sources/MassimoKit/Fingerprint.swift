// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import CryptoKit

/// Fingerprint is the SHA-256 fingerprint of a certificate as the server
/// writes it, as Fingerprint.kt's.
public enum Fingerprint {
    private static let prefix = "SHA256:"

    /// of is the fingerprint of a certificate in DER form.
    public static func of(_ der: Data) -> String {
        prefix + SHA256.hash(data: der).map { String(format: "%02X", $0) }.joined(separator: ":")
    }

    /// canonical is `fp` in the server's form, nil where it is no SHA-256
    /// fingerprint; the prefix may be missing, the colons too, and the case
    /// does not matter.
    public static func canonical(_ fp: String) -> String? {
        var s = fp.trimmingCharacters(in: .whitespacesAndNewlines)
        if s.uppercased().hasPrefix(prefix) { s = String(s.dropFirst(prefix.count)) }
        s = s.replacingOccurrences(of: ":", with: "")
        let digits = Array(s.uppercased())
        guard digits.count == 64, s.unicodeScalars.allSatisfy({ $0.isASCII }), digits.allSatisfy(\.isHexDigit) else { return nil }
        return prefix + stride(from: 0, to: 64, by: 2).map { String(digits[$0...$0 + 1]) }.joined(separator: ":")
    }

    /// same reports whether `a` and `b` name one certificate; an empty or malformed one names none.
    public static func same(_ a: String?, _ b: String?) -> Bool {
        guard let a, let x = canonical(a), let b else { return false }
        return x == canonical(b)
    }
}
