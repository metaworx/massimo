// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Security

/// OpenedServer is the server whose page the web view shows or loads, and the
/// origin it is opened at, as Bridge.Opened on Android.
public struct OpenedServer: Equatable {
    public let id: String
    public let origin: String

    public init(id: String, origin: String) {
        self.id = id
        self.origin = origin
    }
}

/// PageTrust is what the web view does with a server's certificate, at every
/// authentication challenge, as MainActivity.onReceivedSslError on Android,
/// which the WebView asks of an untrusted certificate alone: iOS asks the app
/// at every new connection, whatever the system thinks of the certificate, so
/// that a server with a CA is judged by its CA, and a signed answer, alone.
/// The opened server's origin is judged by that server's record, whatever
/// other server has the same address; another origin by what the app keeps of
/// it. That a certificate was refused is remembered by origin, for the page's
/// message. Safe to use from any thread.
public final class PageTrust {
    public enum Verdict: Equatable {
        /// accept is a certificate of the server's CA.
        case accept
        /// refuse rejects the protection space: cancelling the challenge
        /// instead leaves an EventSource without an error event.
        case refuse(Refusal)
        /// system leaves a server without a CA to the system's authorities.
        case system
    }

    private let pins: PinSource
    private let proven: Proven
    private let system: SystemTrust
    private let queue = DispatchQueue(label: "ch.metaworx.massimo.trust")
    private let lock = NSLock()
    private var refused: [String: Refusal] = [:]

    public init(pins: PinSource, proven: Proven = Proven(), system: @escaping SystemTrust = Trust.system) {
        self.pins = pins
        self.proven = proven
        self.system = system
    }

    /// judge judges off the caller's thread, since the system's evaluation may
    /// go to the network: `chain` is read there too, and `completion` is called
    /// there, once.
    public func judge(
        origin: String, host: String, opened: OpenedServer?, at: Date,
        chain: @escaping () -> [SecCertificate], completion: @escaping (Verdict) -> Void
    ) {
        queue.async {
            completion(self.judge(origin: origin, host: host, chain: chain(), at: at, opened: opened))
        }
    }

    /// judge judges the chain, its leaf first, that `origin` showed to the
    /// host `host` at `at`, by the rule the adapter's own connections are
    /// judged by (TrustRule).
    public func judge(origin: String, host: String, chain: [SecCertificate], at: Date, opened: OpenedServer? = nil) -> Verdict {
        let state = opened.flatMap { $0.origin == origin ? pins.trustState(server: $0.id) : nil } ?? pins.trustState(origin: origin)
        var rule: TrustRule
        switch state {
        case .unknown:
            return .system
        case .noCa(let pin):
            // the pinned and the followed certificate open a page; any other is the system's to judge
            rule = TrustRule(accept: Fingerprint.canonical(pin.fp), also: pin.followed[origin])
        case .caConfirmed(let pin):
            rule = TrustRule(ca: pin.ca, pass: proven.pass(pin, origin))
        case .caLearned(let pin):
            rule = TrustRule(also: pin.followed[origin], pass: proven.pass(pin, origin), learned: true)
        }
        guard let first = chain.first else {
            remember(origin, .unreadable)
            return .refuse(.unreadable)
        }
        var bySystem = false
        switch rule.judge(Trust.der(first), system: { bySystem = true; return system(chain, host) }, at: at) {
        case .success(let by):
            remember(origin, nil)
            if by == .system { return .system }
            return .accept
        case .failure(let why):
            // a server without a CA whose certificate is neither pinned nor the system's is left to the system, which refuses it
            if case .noCa = state, bySystem {
                remember(origin, nil)
                return .system
            }
            remember(origin, why)
            return .refuse(why)
        }
    }

    private func remember(_ origin: String, _ why: Refusal?) {
        lock.lock()
        defer { lock.unlock() }
        refused[origin] = why
    }

    /// refusal is why the certificate last shown at `origin` was refused, nil where it was not.
    public func refusal(origin: String) -> Refusal? {
        lock.lock()
        defer { lock.unlock() }
        return refused[origin]
    }
}
