// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Security

/// CertDetails is what the page is shown of a certificate.
public struct CertDetails: Equatable {
    public let subject: String
    public let issuer: String
    public let names: [String]
    public let notBefore: String
    public let notAfter: String

    static func of(_ c: Certificate) -> CertDetails {
        let utc = ISO8601DateFormatter()
        return CertDetails(
            subject: Certificate.rfc2253(c.subject), issuer: Certificate.rfc2253(c.issuer), names: c.names,
            notBefore: utc.string(from: c.notBefore), notAfter: utc.string(from: c.notAfter)
        )
    }
}

/// Tls is what a probe saw of a connection's certificate.
public struct Tls: Equatable {
    public var fingerprint: String
    public var selfSigned: Bool
    public var trusted: Bool
    public var cert: CertDetails?
    public var caKey = ""
    public var limit: NameLimit?
}

/// ProbeResult is what one address answered.
public struct ProbeResult: Equatable {
    public var url: String
    public var ok: Bool
    public var node = ""
    public var version = ""
    public var tls: Tls?
    public var error: String?
    public var keyProof = false
    public var passwordReveal: Bool?
    public var appMin = 0
    public var features: [String: String] = [:]
    public var maintenance = false
    public var movedTo: String?
    public var movedForGood = false
    public var unreached = false

    public func toJson() -> [String: Any] {
        var o: [String: Any] = ["url": url, "ok": ok, "node": node, "version": version, "key_proof": keyProof]
        if let passwordReveal { o["password_reveal"] = passwordReveal }
        if ok {
            o["app_min"] = appMin
            o["features"] = features
        }
        if maintenance { o["maintenance"] = true }
        if let movedTo {
            o["moved_to"] = movedTo
            o["moved_for_good"] = movedForGood
        }
        if let tls {
            o["fingerprint"] = tls.fingerprint
            o["self_signed"] = tls.selfSigned
            o["trusted"] = tls.trusted
            if let c = tls.cert {
                o["subject"] = c.subject
                o["issuer"] = c.issuer
                o["names"] = c.names
                o["not_before"] = c.notBefore
                o["not_after"] = c.notAfter
            }
            if !tls.caKey.isEmpty { o["ca"] = CaTrust.fingerprintOf(tls.caKey) }
            if let limit = tls.limit {
                o["ca_names"] = limit.names
                o["ca_excluded"] = limit.excluded
                o["ca_addresses"] = limit.addresses
            }
        }
        if !ok, let error, tls?.trusted != false { o["error"] = error }
        return o
    }
}

/// Judge judges one connection of the adapter's by TrustRule and keeps what it saw.
final class Judge {
    private let rule: TrustRule
    private let host: String
    private let system: SystemTrust
    private let now: () -> Date
    private var tls: Tls?
    private(set) var by: TrustRule.By?
    private(set) var refused = false
    private(set) var leaf: Data?
    private(set) var outdated: Certificate?

    init(rule: TrustRule, host: String, system: @escaping SystemTrust, now: @escaping () -> Date) {
        self.rule = rule
        self.host = host
        self.system = system
        self.now = now
    }

    func check(_ trust: SecTrust) -> Bool {
        check(chain: Trust.chain(of: trust))
    }

    func check(chain: [SecCertificate]) -> Bool {
        guard let first = chain.first else { return false }
        let der = Trust.der(first)
        let all = chain.map(Trust.der)
        leaf = der
        by = nil
        refused = false
        outdated = nil
        let box = CaTrust.boxCa(all, at: now())
        tls = Tls(
            fingerprint: Fingerprint.of(der), selfSigned: CaTrust.certificate(der).map { $0.subject == $0.issuer } == true && CaTrust.selfSigned(der),
            trusted: true, cert: CaTrust.certificate(der).map(CertDetails.of),
            caKey: box.map { $0.spki.base64EncodedString() } ?? "", limit: box.flatMap(CaTrust.limitOf)
        )
        switch rule.judge(der, system: { system(chain, host) }, at: now()) {
        case .success(let passed):
            by = passed
            return true
        case .failure:
            refused = true
            outdated = CaTrust.outdated(ca: rule.ca, der, at: now())
            return false
        }
    }

    func seen() -> Tls? {
        var out = tls
        out?.trusted = !refused
        return out
    }
}

/// Prober asks a server's addresses who they are, as Prober.kt's.
public final class Prober {
    public static let timeout: TimeInterval = 4
    public static let maxRedirects = 5
    private static let grace: TimeInterval = 0.25
    private static let maxBody = 64 * 1024
    private static let steps = 3.0

    private let userAgent: String
    private let texts: Texts
    private let system: SystemTrust
    private let proven: Proven
    private let learnt: Learnt
    private let now: () -> Date
    private let wait: TimeInterval
    private let asker: Asker

    public init(
        userAgent: String, texts: Texts = .app, system: @escaping SystemTrust = Trust.system, proven: Proven = Proven(),
        learnt: Learnt = NothingLearnt(), now: @escaping () -> Date = { Date() }, timeout: TimeInterval = Prober.timeout
    ) {
        self.userAgent = userAgent
        self.texts = texts
        self.system = system
        self.proven = proven
        self.learnt = learnt
        self.now = now
        wait = timeout
        asker = Asker(userAgent: userAgent, system: system, proven: proven, learnt: learnt, timeout: timeout, now: now)
    }

    /// probe asks every address at once, and gives them in their order.
    public func probe(_ urls: [String], pin: Pin?) async -> [ProbeResult] {
        if urls.isEmpty { return [] }
        var got = [ProbeResult?](repeating: nil, count: urls.count)
        let deadline = UInt64((Prober.steps * wait + Prober.grace) * 1_000_000_000)
        await withTaskGroup(of: (Int, ProbeResult?).self) { group in
            for (i, url) in urls.enumerated() {
                group.addTask { (i, await self.one(url, pin: pin)) }
            }
            group.addTask {
                try? await Task.sleep(nanoseconds: deadline)
                return (-1, nil)
            }
            var left = urls.count
            for await (i, result) in group {
                if i < 0 { break }
                got[i] = result
                left -= 1
                if left == 0 { break }
            }
            group.cancelAll()
        }
        return got.enumerated().map { i, r in
            r ?? ProbeResult(url: urls[i], ok: false, error: texts.get("probe_timeout"), unreached: true)
        }
    }

    private func unreachable(_ e: URLError) -> String {
        e.code == .cannotFindHost || e.code == .dnsLookupFailed
            ? texts.get("probe_no_name") : texts.get("probe_unreachable", e.localizedDescription)
    }

    private struct Step {
        var result: ProbeResult
        var pin: Pin
        var judge: Judge?
        var code = 0
        var location: String?

        var passed: Bool {
            switch judge?.by {
            case .pin, .ca, .pass: return true
            case .system: return pin.signer.isEmpty
            case nil: return false
            }
        }
    }

    func one(_ url: String, pin: Pin?) async -> ProbeResult {
        var at = url
        var p = pin ?? Pin()
        // the plain address of a server with a CA is asked where it points, and for nothing else
        let pointer = !p.signer.isEmpty && Origins.plain(url)
        var permanent = true
        func failed(_ key: String) -> ProbeResult { ProbeResult(url: url, ok: false, error: texts.get(key)) }
        for hop in 0...Prober.maxRedirects {
            let step = await ask(at, p)
            p = step.pin
            guard let location = step.location else {
                if pointer && hop == 0 {
                    if step.code != 0 { return failed("probe_ca_plain") }
                    var result = step.result
                    result.url = url
                    return result
                }
                return arrived(url, at, step, permanent)
            }
            if hop == Prober.maxRedirects { break }
            guard let target = redirected(at, location) else { return failed("probe_redirect_bad") }
            if Origins.plain(target) { return failed("probe_redirect_plain") }
            permanent = permanent && step.code == 301 && step.passed
            at = target
        }
        return failed("probe_redirect_loop")
    }

    private func redirected(_ at: String, _ location: String) -> String? {
        guard let from = Prober.healthz(at).flatMap(URL.init(string:)),
              let to = URL(string: location, relativeTo: from)?.absoluteString, to.hasSuffix("/healthz")
        else { return nil }
        let base = String(to.dropLast("healthz".count))
        return Prober.healthz(base) == nil ? nil : base
    }

    private func arrived(_ asked: String, _ at: String, _ step: Step, _ permanent: Bool) -> ProbeResult {
        let pin = step.pin
        let moved = at != asked
        let tls = step.result.tls
        let origin = Origins.of(at) ?? ""
        if let tls { proven.offer(tls.fingerprint, Candidate(ca: tls.caKey, follow: moved ? origin : "", leaf: step.judge?.leaf)) }
        if !moved { return step.result }
        var result = step.result
        result.url = asked
        result.movedTo = at
        result.movedForGood = permanent && step.result.ok
        if !result.ok {
            if !pin.ca.isEmpty {
                result.tls?.trusted = true
                result.error = result.error ?? texts.get("err_unproven_learned")
            }
            return result
        }
        if pin.ca.isEmpty && !pin.id.isEmpty {
            let known = pin.followed[origin]
            let followed = known != nil && tls != nil && (Fingerprint.same(tls!.fingerprint, known) || step.judge?.by == .system)
            if !followed {
                var refused = ProbeResult(url: asked, ok: false, tls: tls, movedTo: at, movedForGood: result.movedForGood)
                refused.tls?.trusted = false
                return refused
            }
        }
        if !pin.id.isEmpty && (pin.node.isEmpty || result.node == pin.node) {
            learnt.moved(id: pin.id, from: asked, to: at, permanent: permanent && !pin.ca.isEmpty)
        }
        return result
    }

    private func ask(_ at: String, _ pin: Pin) async -> Step {
        var step = await connect(at, pin)
        if step.location != nil { return step }
        guard let first = step.judge, let origin = Origins.of(at) else { return step }
        var p = pin
        if let leaf = first.outdated { return outdated(at, step, leaf) }
        if !p.ca.isEmpty {
            if first.refused, let (list, leaf) = await asker.statements(at),
               let followed = KeyStatements.newKey(list, ca: p.ca, node: p.node, leaf: leaf, at: now()) {
                if !p.id.isEmpty { learnt.newKey(id: p.id, ca: followed) }
                p.ca = followed
                step = await connect(at, p)
            }
            if let now = step.judge, now.refused || now.by == .system, step.location == nil, !Origins.plain(at) {
                step = await answered(at, p, step)
            }
        } else if !p.learned.isEmpty {
            if first.by == .system && !Origins.plain(at) { step = await answered(at, p, step) }
        } else if !p.fp.isEmpty && !p.node.isEmpty && first.refused {
            if let (list, leaf) = await asker.statements(at),
               let ca = KeyStatements.handOver(list, fp: p.fp, node: p.node, leaf: leaf, at: now()) {
                if !p.id.isEmpty { learnt.pinned(id: p.id, ca: ca) }
                p.ca = ca
                step = await connect(at, p)
            }
        }
        let got = step.judge
        let seen = got?.seen()
        if p.ca.isEmpty, !p.id.isEmpty, got?.by == .pin, let seen, !seen.caKey.isEmpty, Fingerprint.same(seen.fingerprint, p.fp) {
            learnt.pinned(id: p.id, ca: seen.caKey)
            p.ca = seen.caKey
        }
        if !p.ca.isEmpty, let seen, let by = got?.by, by != .system, by != .pass {
            proven.passed(p, origin, Pass(fp: seen.fingerprint))
        }
        step.pin = p
        return step
    }

    // answered asks for the server's signed answer and connects again under it.
    private func answered(_ at: String, _ pin: Pin, _ step: Step) async -> Step {
        var next: Step
        do {
            try await asker.answer(at, pin)
            next = await connect(at, pin)
        } catch {
            next = unproven(at, step, error)
        }
        if next.judge?.by == .system { next = unproven(at, next, Unproven("another certificate")) }
        return next
    }

    private func outdated(_ at: String, _ step: Step, _ leaf: Certificate) -> Step {
        let format = DateFormatter()
        format.dateStyle = .medium
        format.timeStyle = .short
        let error = texts.get("err_cert_dates", format.string(from: leaf.notBefore), format.string(from: leaf.notAfter), format.string(from: now()))
        var tls = step.judge?.seen()
        tls?.trusted = true
        return Step(result: ProbeResult(url: at, ok: false, tls: tls, error: error), pin: step.pin, judge: step.judge)
    }

    private func unproven(_ at: String, _ step: Step, _ e: Error) -> Step {
        var tls = step.judge?.seen()
        tls?.trusted = step.judge?.refused == false
        let refusal = e as? Unproven
        let error = refusal.map { texts.get($0.textKey) } ?? unreachable(e as? URLError ?? URLError(.unknown))
        return Step(result: ProbeResult(url: at, ok: false, tls: tls, error: error, unreached: refusal == nil), pin: step.pin, judge: step.judge)
    }

    private func connect(_ at: String, _ pin: Pin) async -> Step {
        guard let target = Prober.healthz(at), let url = URL(string: target), let parts = Origins.split(target) else {
            return Step(result: ProbeResult(url: at, ok: false, error: texts.get("err_bad_address", at)), pin: pin)
        }
        var judge: Judge?
        if parts.scheme == "https" {
            let origin = Origins.of(at)
            let rule = TrustRule(
                accept: Fingerprint.canonical(pin.fp), ca: pin.ca, also: origin.flatMap { pin.followed[$0] },
                pass: origin.flatMap { proven.pass(pin, $0) }, learned: pin.ca.isEmpty && !pin.learned.isEmpty, systemToo: true
            )
            judge = Judge(rule: rule, host: parts.bare, system: system, now: now)
        }
        let reply = await Exchange.send(
            Exchange.request(url, userAgent: userAgent), timeout: wait, maxBody: Prober.maxBody,
            trust: { judge?.check($0) ?? false }
        )
        let seen = judge?.seen()
        if let error = reply.error {
            var result: ProbeResult
            if let seen, !seen.trusted {
                result = ProbeResult(url: at, ok: false, tls: seen)
            } else if error.code == .timedOut {
                result = ProbeResult(url: at, ok: false, tls: seen, error: texts.get("probe_timeout"), unreached: true)
            } else {
                result = ProbeResult(url: at, ok: false, tls: seen, error: unreachable(error), unreached: true)
            }
            return Step(result: result, pin: pin, judge: judge)
        }
        let location = reply.code == 301 || reply.code == 302 ? reply.location : nil
        return Step(result: interpret(at, reply.code, reply.body, seen), pin: pin, judge: judge, code: reply.code, location: location)
    }

    func interpret(_ url: String, _ code: Int, _ body: Data, _ tls: Tls?) -> ProbeResult {
        if code != 200 {
            return ProbeResult(url: url, ok: false, tls: tls, error: texts.get("probe_status", code), unreached: true)
        }
        guard let o = JSON.object(body), JSON.flag(o["ok"]) else {
            return ProbeResult(url: url, ok: false, tls: tls, error: texts.get("probe_not_massimo"))
        }
        let features = o["features"] as? [String: Any]
        var result = ProbeResult(url: url, ok: true, node: JSON.str(o, "node_id"), version: JSON.str(o, "version"), tls: tls)
        result.keyProof = features?["key_proof"] != nil
        // the boolean false alone turns it off, as Kotlin's `opt(...) != false`
        result.passwordReveal = (o["password_reveal"] as? NSNumber).map { CFGetTypeID($0) != CFBooleanGetTypeID() || $0.boolValue } ?? true
        let min = (o["app_contract"] as? [String: Any])?["min"] as? NSNumber
        if let min, CFGetTypeID(min) != CFBooleanGetTypeID(), !CFNumberIsFloatType(min), min.intValue > 0 { result.appMin = min.intValue }
        result.features = (features ?? [:]).mapValues { $0 as? String ?? "" }
        result.maintenance = JSON.flag(o["maintenance"])
        return result
    }

    /// healthz is the address asked who it is, nil for no server's address.
    public static func healthz(_ url: String) -> String? {
        guard let base = try? ServerStore.address(url), !base.isEmpty else { return nil }
        return base + "healthz"
    }
}
