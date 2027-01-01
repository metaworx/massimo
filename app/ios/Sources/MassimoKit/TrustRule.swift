// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Security

/// Vouched is what a signed answer vouched for: the certificate shown, or the origin.
public enum Vouched: Equatable {
    case cert, origin
}

/// Pass is a certificate an address was proven with, in this run of the app.
public struct Pass: Equatable {
    public let fp: String
    public let vouched: Vouched?

    public init(fp: String, vouched: Vouched? = nil) {
        self.fp = fp
        self.vouched = vouched
    }
}

/// SystemTrust reports whether the phone's authorities vouch for `chain`,
/// for the name `host` too.
public typealias SystemTrust = (_ chain: [SecCertificate], _ host: String) -> Bool

/// TrustRule judges one certificate: the one rule of the web view (PageTrust)
/// and of the adapter's own connections (Prober), as PinningTrustManager on
/// Android, so that the two can never differ.
public struct TrustRule {
    /// By is what let a certificate pass.
    public enum By: Equatable {
        case pin, ca, pass, system
    }

    /// accept is the pinned fingerprint of a server without a CA.
    public var accept: String?
    /// ca is the server's pinned CA key, "" for none.
    public var ca = ""
    /// also is the fingerprint followed at this origin.
    public var also: String?
    public var pass: Pass?
    /// learned is a server whose CA was learned, not pinned.
    public var learned = false
    /// systemToo lets the phone's authorities vouch where nothing else does.
    public var systemToo = false

    public init(accept: String? = nil, ca: String = "", also: String? = nil, pass: Pass? = nil, learned: Bool = false, systemToo: Bool = false) {
        self.accept = accept
        self.ca = ca
        self.also = also
        self.pass = pass
        self.learned = learned
        self.systemToo = systemToo
    }

    /// judge judges the leaf `der` at `at`. `system` is asked only where the
    /// phone's authorities have a say, and answers for the name too: a
    /// certificate of the pinned CA or the pinned fingerprint passes whatever
    /// name it carries.
    public func judge(_ der: Data, system: () -> Bool, at: Date) -> Result<By, Refusal> {
        guard let leaf = CaTrust.certificate(der) else { return .failure(.unreadable) }
        if CaTrust.isProofCertificate(leaf) { return .failure(.proofCertificate) }
        let fp = Fingerprint.of(der)
        func vouchedFor(_ by: By) -> Result<By, Refusal> { system() ? .success(by) : .failure(.untrusted) }
        if learned {
            if Fingerprint.same(fp, also) { return .success(.pin) }
            if !system() { return .failure(.untrusted) }
            if let pass, Fingerprint.same(fp, pass.fp) { return .success(.pass) }
            return systemToo ? .success(.system) : .failure(.untrusted)
        }
        if ca.isEmpty {
            if Fingerprint.same(fp, accept) || Fingerprint.same(fp, also) { return .success(.pin) }
            return vouchedFor(.system)
        }
        let why = CaTrust.judge(der, ca: ca, at: at)
        guard let why else { return .success(.ca) }
        if let pass, Fingerprint.same(fp, pass.fp), CaTrust.inDates(leaf, at: at) {
            return pass.vouched == .origin ? vouchedFor(.pass) : .success(.pass)
        }
        if systemToo && system() { return .success(.system) }
        return .failure(why)
    }
}

/// Trust is the phone's own say, and a connection's chain.
public enum Trust {
    /// system is the phone's authorities, for the TLS name asked.
    public static let system: SystemTrust = evaluating(anchors: [])

    // evaluating is the system's check, with a test's own anchors beside its authorities.
    static func evaluating(anchors: [SecCertificate]) -> SystemTrust {
        { chain, host in
            var bare = host
            if bare.hasPrefix("[") { bare = String(bare.dropFirst().dropLast()) }
            var trust: SecTrust?
            guard SecTrustCreateWithCertificates(chain as CFArray, SecPolicyCreateSSL(true, bare as CFString), &trust) == errSecSuccess, let trust
            else { return false }
            if !anchors.isEmpty {
                SecTrustSetAnchorCertificates(trust, anchors as CFArray)
                SecTrustSetAnchorCertificatesOnly(trust, false)
            }
            return SecTrustEvaluateWithError(trust, nil)
        }
    }

    /// chain are the certificates a connection showed, the leaf first.
    public static func chain(of trust: SecTrust) -> [SecCertificate] {
        (SecTrustCopyCertificateChain(trust) as? [SecCertificate]) ?? []
    }

    public static func der(_ certificate: SecCertificate) -> Data {
        SecCertificateCopyData(certificate) as Data
    }
}
