// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Security

/// Candidate is what a probe saw of a server not yet saved or trusted.
public struct Candidate: Equatable {
    public let ca: String
    public let follow: String
    public let leaf: Data?
}

/// Proven is what the addresses have shown in this run of the app, as
/// Proven.kt's; nothing of it is stored. Safe to use from any thread.
public final class Proven {
    private struct At: Hashable {
        let ca: String
        let node: String
        let origin: String
    }

    private struct First: Hashable {
        let id: String
        let node: String
        let base: String
    }

    private let lock = NSLock()
    private var passes: [At: Pass] = [:]
    private var certAt: Set<At> = []
    private var candidates: [String: Candidate] = [:]
    private var firstProofs: [First: Task<String?, Never>] = [:]
    private var learnedCas: [First: String] = [:]

    public init() {}

    private func locked<T>(_ work: () -> T) -> T {
        lock.lock()
        defer { lock.unlock() }
        return work()
    }

    /// firstProof asks once per server and address; an answer nil, which may
    /// be another next time, is not kept.
    func firstProof(_ pin: Pin, _ base: String, _ ask: @escaping () async -> String?) async -> String {
        let key = First(id: pin.id, node: pin.node, base: base)
        let asked = locked { () -> Task<String?, Never> in
            if let task = firstProofs[key] { return task }
            let task = Task { await ask() }
            firstProofs[key] = task
            return task
        }
        let got = await asked.value
        if got == nil { locked { if firstProofs[key] == asked { firstProofs[key] = nil } } }
        return got ?? ""
    }

    func learned(_ pin: Pin) -> String? {
        locked { learnedCas[First(id: pin.id, node: pin.node, base: "")] }
    }

    func learn(_ pin: Pin, _ ca: String) {
        locked { learnedCas[First(id: pin.id, node: pin.node, base: "")] = ca }
    }

    public func pass(_ pin: Pin, _ origin: String) -> Pass? {
        locked { passes[At(ca: pin.signer, node: pin.node, origin: origin)] }
    }

    func passed(_ pin: Pin, _ origin: String, _ pass: Pass) {
        locked { passes[At(ca: pin.signer, node: pin.node, origin: origin)] = pass }
    }

    func answeredCert(_ pin: Pin, _ origin: String) -> Bool {
        locked { pin.certAt.contains(origin) || certAt.contains(At(ca: pin.signer, node: pin.node, origin: origin)) }
    }

    func noteCert(_ pin: Pin, _ origin: String) {
        _ = locked { certAt.insert(At(ca: pin.signer, node: pin.node, origin: origin)) }
    }

    func offer(_ fp: String, _ candidate: Candidate) {
        locked { candidates[fp] = candidate }
    }

    public func candidate(_ fp: String) -> Candidate? {
        guard let canonical = Fingerprint.canonical(fp) else { return nil }
        return locked { candidates[canonical] }
    }
}

/// Learnt is where the app keeps what it learns of a saved server.
public protocol Learnt: AnyObject {
    func pinned(id: String, ca: String)
    func newKey(id: String, ca: String)
    func learned(id: String, node: String, base: String, ca: String) -> Bool
    func answeredCert(id: String, origin: String)
    func moved(id: String, from: String, to: String, permanent: Bool)
}

/// NothingLearnt keeps nothing.
public final class NothingLearnt: Learnt {
    public init() {}
    public func pinned(id: String, ca: String) {}
    public func newKey(id: String, ca: String) {}
    public func learned(id: String, node: String, base: String, ca: String) -> Bool { false }
    public func answeredCert(id: String, origin: String) {}
    public func moved(id: String, from: String, to: String, permanent: Bool) {}
}

// Shown is the chain a connection showed that nothing was judged of but that
// it is no signing certificate: what comes over it is verified against it.
private final class Shown {
    var chain: [SecCertificate] = []

    func take(_ trust: SecTrust) -> Bool {
        let certificates = Trust.chain(of: trust)
        guard let first = certificates.first, let leaf = CaTrust.certificate(Trust.der(first)),
              !CaTrust.isProofCertificate(leaf)
        else { return false }
        chain = certificates
        return true
    }

    var leaf: Data? { chain.first.map(Trust.der) }
}

/// Asker asks an address for the server's signed answer and key statements,
/// over a connection whose certificate is not yet judged, carrying nothing
/// held.
public final class Asker {
    private static let nonce = 32
    private static let maxBody = 128 * 1024

    private let userAgent: String
    private let system: SystemTrust
    private let proven: Proven
    private let learnt: Learnt
    private let timeout: TimeInterval
    private let now: () -> Date

    public init(
        userAgent: String, system: @escaping SystemTrust = Trust.system, proven: Proven, learnt: Learnt,
        timeout: TimeInterval = Prober.timeout, now: @escaping () -> Date = { Date() }
    ) {
        self.userAgent = userAgent
        self.system = system
        self.proven = proven
        self.learnt = learnt
        self.timeout = timeout
        self.now = now
    }

    /// answer proves `base` as the server's of `pin`.
    @discardableResult
    public func answer(_ base: String, _ pin: Pin) async throws -> Pass {
        guard let origin = Origins.of(base) else { throw Unproven("address") }
        if pin.signer.isEmpty || !origin.hasPrefix("https://") { throw Unproven("plain") }
        let pass = try await ask(base, origin, pin, learning: false).pass
        // once an address was answered for its certificate, the weaker word of the origin is not taken again
        if pass.vouched == .origin && proven.answeredCert(pin, origin) { throw Unproven("cert before") }
        keep(pin, origin, pass)
        return pass
    }

    /// learn is the CA of a server with nothing pinned, learned from its
    /// answer at a public address, "" where none is.
    public func learn(_ base: String, _ pin: Pin) async -> String {
        if pin.id.isEmpty || pin.node.isEmpty || !pin.signer.isEmpty || !pin.fp.isEmpty || !pin.followed.isEmpty { return "" }
        if let ca = proven.learned(pin) { return ca }
        guard let origin = Origins.of(base), pin.saved.contains(base), origin.hasPrefix("https://"), !Origins.numbered(base)
        else { return "" }
        return await proven.firstProof(pin, base) { [self] in
            do {
                let got = try await ask(base, origin, pin, learning: true)
                if !learnt.learned(id: pin.id, node: pin.node, base: base, ca: got.ca) { return "" }
                var learnedPin = pin
                learnedPin.learned = got.ca
                keep(learnedPin, origin, got.pass)
                proven.learn(pin, got.ca)
                return got.ca
            } catch let e as Unproven {
                return e.later ? nil : ""
            } catch {
                return nil
            }
        }
    }

    private func keep(_ pin: Pin, _ origin: String, _ pass: Pass) {
        if pass.vouched == .cert {
            proven.noteCert(pin, origin)
            if !pin.id.isEmpty { learnt.answeredCert(id: pin.id, origin: origin) }
        }
        proven.passed(pin, origin, pass)
    }

    private struct Answered {
        let ca: String
        let pass: Pass
    }

    private func ask(_ base: String, _ origin: String, _ pin: Pin, learning: Bool) async throws -> Answered {
        var bytes = [UInt8](repeating: 0, count: Asker.nonce)
        precondition(SecRandomCopyBytes(kSecRandomDefault, bytes.count, &bytes) == errSecSuccess)
        let nonce = Data(bytes).base64EncodedString()
        let body = try JSONSerialization.data(withJSONObject: ["purpose": SignedAnswer.purpose, "nonce": nonce, "origin": origin])
        let (got, shown) = try await fetch(base, "api/v1/server-proof", body)
        if got.code != 200 { throw Unproven("refused", later: got.code == 429 || got.code >= 500) }
        guard let leaf = shown.leaf else { throw Unproven("no certificate") }
        guard let answer = JSON.object(got.body) else { throw Unproven("not an answer") }
        var ca = pin.signer
        if learning {
            guard let key = CaTrust.canonical(JSON.str(answer, "ca_key")) else { throw Unproven("no CA key") }
            ca = key
        }
        let vouchedFor = Origins.split(base).map { system(shown.chain, $0.bare) } ?? false
        let vouched = try SignedAnswer.verify(
            answer, ca: ca, node: pin.node, nonce: nonce, origin: origin, leaf: leaf, systemVouched: vouchedFor, at: now()
        )
        // a pinned fingerprint's own CA was learned: only the system's word opens such an address
        if pin.ca.isEmpty && !vouchedFor { throw Unproven("no system authority") }
        return Answered(ca: ca, pass: Pass(fp: Fingerprint.of(leaf), vouched: vouched))
    }

    /// statements are the server's key statements at `base` and the leaf the
    /// connection showed, nil where there are none to be had.
    public func statements(_ base: String) async -> ([KeyStatement], Data)? {
        if Origins.plain(base) { return nil }
        guard let (got, shown) = try? await fetch(base, "api/v1/key-statements", nil), let leaf = shown.leaf,
              got.code == 200, let o = JSON.object(got.body)
        else { return nil }
        return (KeyStatements.parse(o), leaf)
    }

    private func fetch(_ base: String, _ path: String, _ body: Data?) async throws -> (Exchange.Reply, Shown) {
        guard let healthz = Prober.healthz(base), let url = URL(string: healthz.dropLast("healthz".count) + path)
        else { throw URLError(.badURL) }
        if url.scheme?.lowercased() != "https" { throw Unproven("plain") }
        let shown = Shown()
        let got = await Exchange.send(
            Exchange.request(url, userAgent: userAgent, json: body), timeout: timeout, maxBody: Asker.maxBody, trust: shown.take
        )
        if let error = got.error { throw error }
        if got.tooLong { throw URLError(.dataLengthExceedsMaximum) }
        return (got, shown)
    }
}
