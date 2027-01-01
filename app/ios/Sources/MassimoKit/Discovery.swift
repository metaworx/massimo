// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import dnssd
import Foundation
import Network

/// Discovering finds the servers that announce themselves on the LAN.
public protocol Discovering {
    /// search looks for `ms` milliseconds and gives `found` each server's
    /// event; it returns at the search's end, and throws where the search
    /// cannot start.
    func search(ms: Int, found: @escaping ([String: Any]) -> Void) async throws
}

/// Found makes the page's event of a resolved service, as Found in
/// Discovery.kt.
public enum Found {
    public static func event(instance: String, hosts: [String], port: Int, txt: [String: String]) -> [String: Any]? {
        guard let host = pick(hosts), port >= 1, port <= 65535 else { return nil }
        func text(_ key: String) -> String { (txt[key] ?? "").trimmingCharacters(in: .whitespacesAndNewlines) }
        let service: [String: Any] = [
            "name": text("name").isEmpty ? instance : text("name"),
            "host": host,
            "port": port,
            "node": text("node"),
            "version": text("v"),
            "tls": text("tls") == "1",
            "fp": Fingerprint.canonical(text("fp")) ?? ""
        ]
        return ["type": "found", "service": service]
    }

    /// pick is the address to connect to of numeric ones: an IPv4 address
    /// first, else an IPv6 one that is not of one link; never a loopback one.
    public static func pick(_ hosts: [String]) -> String? {
        let bare = hosts.map { String($0.prefix { $0 != "%" }) }
        var four = in_addr()
        if let a = bare.first(where: { inet_pton(AF_INET, $0, &four) == 1 && !$0.hasPrefix("127.") }) { return a }
        return bare.first { text in
            var six = in6_addr()
            guard inet_pton(AF_INET6, text, &six) == 1 else { return false }
            let b = withUnsafeBytes(of: &six) { [UInt8]($0) }
            let loopback = b[0..<15].allSatisfy { $0 == 0 } && b[15] == 1
            let linkLocal = b[0] == 0xFE && b[1] & 0xC0 == 0x80
            return !loopback && !linkLocal
        }
    }
}

/// Discovery browses for `_massimo._tcp` with NWBrowser and resolves each
/// service by DNS-SD, which gives every address of it without a connection to
/// it. One search at a time: a new one ends the one before.
public final class Discovery: Discovering, @unchecked Sendable {
    public static let type = "_massimo._tcp"

    private let queue = DispatchQueue(label: "ch.metaworx.massimo.discovery")
    private var running: Search? // the queue's alone

    // a test's word that the search asked for last has started
    var started: (() -> Void)?

    public init() {}

    public func search(ms: Int, found: @escaping ([String: Any]) -> Void) async throws {
        try await withCheckedThrowingContinuation { (continuation: CheckedContinuation<Void, Error>) in
            queue.async {
                self.running?.end(nil)
                let search = Search(queue: self.queue, found: found) { error in
                    if let error { continuation.resume(throwing: error) } else { continuation.resume() }
                }
                self.running = search
                search.start(ms: ms)
                self.started?()
            }
        }
    }

    /// Sightings says which of the names a browser gives are resolved, and
    /// with which record: once each, and only once its record is there, since
    /// the first result of a service may come without it; near the search's
    /// end (`late`) a service still without one is resolved with none.
    struct Sightings {
        private var seen: Set<String> = []
        var late = false

        mutating func take(_ name: String, record: [String: String]?) -> [String: String]? {
            guard !seen.contains(name), let txt = record ?? (late ? [:] : nil) else { return nil }
            seen.insert(name)
            return txt
        }
    }

    // Search is one search; everything of it runs on the queue.
    final class Search {
        private let queue: DispatchQueue
        private let found: ([String: Any]) -> Void
        private var done: ((Error?) -> Void)?
        private var browser: NWBrowser?
        private var sightings = Sightings()
        private var resolutions: [String: Resolution] = [:]

        init(queue: DispatchQueue, found: @escaping ([String: Any]) -> Void, done: @escaping (Error?) -> Void) {
            self.queue = queue
            self.found = found
            self.done = done
        }

        func start(ms: Int) {
            let browser = NWBrowser(for: .bonjourWithTXTRecord(type: Discovery.type, domain: nil), using: NWParameters())
            browser.stateUpdateHandler = { [weak self] state in self?.changed(state) }
            browser.browseResultsChangedHandler = { [weak self] results, _ in self?.take(results) }
            self.browser = browser
            browser.start(queue: queue)
            queue.asyncAfter(deadline: .now() + .milliseconds(max(ms - min(ms / 4, 1500), 0))) { [weak self] in
                guard let self else { return }
                self.sightings.late = true
                self.take(self.browser?.browseResults ?? [])
            }
            // the deadline holds the search: it answers then, whoever else has let it go
            queue.asyncAfter(deadline: .now() + .milliseconds(ms)) { self.end(nil) }
        }

        // .waiting goes on: iOS waits so while it asks the user for the local network
        func changed(_ state: NWBrowser.State) {
            if case .failed(let error) = state { end(BridgeError("err_internal", [error.localizedDescription])) }
        }

        private func take(_ results: Set<NWBrowser.Result>) {
            for result in results {
                guard case .service(let name, let type, let domain, _) = result.endpoint, done != nil else { continue }
                var record: [String: String]?
                if case .bonjour(let found) = result.metadata { record = found.dictionary }
                guard let txt = sightings.take(name, record: record) else { continue }
                let resolution = Resolution(queue: queue) { [weak self] hosts, port in
                    guard let self, self.done != nil, let event = Found.event(instance: name, hosts: hosts, port: port, txt: txt)
                    else { return }
                    self.found(event)
                }
                resolutions[name] = resolution
                resolution.start(name: name, type: type, domain: domain)
            }
        }

        func end(_ error: Error?) {
            guard let done else { return }
            self.done = nil
            browser?.cancel()
            browser = nil
            resolutions.values.forEach { $0.stop() }
            resolutions = [:]
            done(error)
        }
    }

    // Resolution resolves one service to its port and addresses: DNSServiceResolve,
    // then DNSServiceGetAddrInfo. It reports once, at the first IPv4 address
    // that is no loopback one, or a second after the first address.
    private final class Resolution {
        private let queue: DispatchQueue
        private var report: (([String], Int) -> Void)?
        private var ref: DNSServiceRef?
        private var port = 0
        private var hosts: [String] = []

        init(queue: DispatchQueue, report: @escaping ([String], Int) -> Void) {
            self.queue = queue
            self.report = report
        }

        private var context: UnsafeMutableRawPointer { Unmanaged.passUnretained(self).toOpaque() }

        func start(name: String, type: String, domain: String) {
            let callback: DNSServiceResolveReply = { _, _, _, error, _, target, port, _, _, context in
                guard let context, let target else { return }
                let me = Unmanaged<Resolution>.fromOpaque(context).takeUnretainedValue()
                if error == kDNSServiceErr_NoError { me.addresses(of: String(cString: target), port: Int(UInt16(bigEndian: port))) }
            }
            var made: DNSServiceRef?
            guard DNSServiceResolve(&made, 0, 0, name, type, domain, callback, context) == kDNSServiceErr_NoError, let made else { return }
            ref = made
            DNSServiceSetDispatchQueue(made, queue)
        }

        // the addresses of the target on every interface: a resolve may answer on the loopback's first
        private func addresses(of target: String, port: Int) {
            guard self.port == 0 else { return }
            self.port = port
            if let old = ref { DNSServiceRefDeallocate(old) }
            ref = nil
            let callback: DNSServiceGetAddrInfoReply = { _, _, _, error, _, address, _, context in
                guard let context, let address, error == kDNSServiceErr_NoError else { return }
                Unmanaged<Resolution>.fromOpaque(context).takeUnretainedValue().add(address)
            }
            var made: DNSServiceRef?
            let both = DNSServiceProtocol(kDNSServiceProtocol_IPv4 | kDNSServiceProtocol_IPv6)
            guard DNSServiceGetAddrInfo(&made, 0, 0, both, target, callback, context) == kDNSServiceErr_NoError, let made else { return }
            ref = made
            DNSServiceSetDispatchQueue(made, queue)
        }

        private func add(_ address: UnsafePointer<sockaddr>) {
            var name = [CChar](repeating: 0, count: Int(NI_MAXHOST))
            let family = Int32(address.pointee.sa_family)
            let length = socklen_t(family == AF_INET ? MemoryLayout<sockaddr_in>.size : MemoryLayout<sockaddr_in6>.size)
            guard getnameinfo(address, length, &name, socklen_t(name.count), nil, 0, NI_NUMERICHOST) == 0 else { return }
            let text = String(cString: name)
            hosts.append(text)
            if family == AF_INET && Found.pick([text]) != nil {
                finish()
            } else if hosts.count == 1 {
                queue.asyncAfter(deadline: .now() + 1) { [weak self] in self?.finish() }
            }
        }

        private func finish() {
            guard let report else { return }
            self.report = nil
            report(hosts, port)
        }

        func stop() {
            report = nil
            if let ref { DNSServiceRefDeallocate(ref) }
            ref = nil
        }

        deinit {
            if let ref { DNSServiceRefDeallocate(ref) }
        }
    }
}
