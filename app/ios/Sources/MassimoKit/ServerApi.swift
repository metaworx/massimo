// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Security

/// ServerApi is what the app asks of a server's API, as ServerApi.kt's. So
/// far: whether an address is the server's (`proves`), which everything that
/// later carries something held asks first, and the learning of a CA on the
/// way. The sign-in, the keys and the sessions are not built.
public final class ServerApi {
    private static let timeout: TimeInterval = 10

    private let userAgent: String
    private let system: SystemTrust
    private let proven: Proven
    private let now: () -> Date
    private let asker: Asker

    public init(
        userAgent: String, system: @escaping SystemTrust = Trust.system, proven: Proven = Proven(),
        learnt: Learnt = NothingLearnt(), now: @escaping () -> Date = { Date() }
    ) {
        self.userAgent = userAgent
        self.system = system
        self.proven = proven
        self.now = now
        asker = Asker(userAgent: userAgent, system: system, proven: proven, learnt: learnt, now: now)
    }

    /// proves reports whether `base` may be given something held for the
    /// server of `pin`: a server without a CA's is judged at its connection;
    /// one with a CA is never reached over plain HTTP, and shows its
    /// certificate or signed answer first. `failed` is told of an address
    /// that did not prove it, `unreached` of one not reached.
    public func proves(
        _ base: String, pin: Pin, again: Bool = false, unreached: (Error) -> Void = { _ in }, failed: (Unproven) -> Void = { _ in }
    ) async -> Bool {
        let known = await learned(base, pin)
        if known.signer.isEmpty { return true }
        if Origins.plain(base) { return false }
        guard let origin = Origins.of(base) else { return false }
        if !again && proven.pass(known, origin) != nil { return true }
        do {
            try await healthz(base, known)
            return true
        } catch let e as Unproven {
            failed(e)
        } catch {
            unreached(error)
        }
        return false
    }

    private func learned(_ base: String, _ pin: Pin) async -> Pin {
        let ca = await asker.learn(base, pin)
        var out = pin
        if !ca.isEmpty { out.learned = ca }
        return out
    }

    // healthz asks over the pin, and once more after a signed answer where the certificate was refused.
    private func healthz(_ base: String, _ pin: Pin) async throws {
        guard let target = Prober.healthz(base), let url = URL(string: target), let parts = Origins.split(target), let origin = Origins.of(base)
        else { throw URLError(.badURL) }
        var asked = false
        while true {
            let rule = TrustRule(
                accept: Fingerprint.canonical(pin.fp), ca: pin.ca, also: pin.followed[origin], pass: proven.pass(pin, origin),
                learned: pin.ca.isEmpty && !pin.learned.isEmpty
            )
            let judge = Judge(rule: rule, host: parts.bare, system: system, now: now)
            let reply = await Exchange.send(
                Exchange.request(url, userAgent: userAgent), timeout: ServerApi.timeout, maxBody: 64 * 1024, trust: judge.check
            )
            if let error = reply.error {
                if pin.signer.isEmpty || !judge.refused { throw error }
                if asked { throw Unproven("another certificate") }
                asked = true
                try await asker.answer(base, pin)
                continue
            }
            if !pin.ca.isEmpty, judge.by == .ca, let seen = judge.seen() { proven.passed(pin, origin, Pass(fp: seen.fingerprint)) }
            if reply.code != 200 { throw URLError(.badServerResponse) }
            return
        }
    }
}
