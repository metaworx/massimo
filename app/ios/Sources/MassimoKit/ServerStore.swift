// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Security

/// KeyLeft is a login key of the app's that a server has not yet revoked, as
/// ServerStore.kt's. The sign-in that makes one is not built; the store keeps
/// what the file holds.
public struct KeyLeft: Equatable {
    public var user: String
    public var id: Int64
    public var code = ""
    public var taken = false
    public var refused = false

    func toJson() -> [String: Any] {
        var o: [String: Any] = ["user": user, "id": id]
        if !code.isEmpty { o["pending"] = true }
        if refused { o["refused"] = true }
        return o
    }

    func fileJson() -> [String: Any] {
        var o: [String: Any] = ["user": user, "id": id]
        if !code.isEmpty { o["code"] = code }
        if taken { o["taken"] = true }
        if refused { o["refused"] = true }
        return o
    }
}

/// SessionLeft is a session a server has not yet ended.
public struct SessionLeft: Equatable {
    public var user: String
    public var id: Int64
    public var createdAt = ""
    public var code = ""
    public var taken = false
    public var leftAt = ""

    func toJson() -> [String: Any] {
        var o: [String: Any] = ["user": user, "id": id, "created_at": createdAt]
        if !code.isEmpty { o["pending"] = true }
        return o
    }

    func fileJson() -> [String: Any] {
        var o: [String: Any] = ["user": user, "id": id, "created_at": createdAt]
        if !code.isEmpty { o["code"] = code }
        if taken { o["taken"] = true }
        if !leftAt.isEmpty { o["left_at"] = leftAt }
        return o
    }
}

/// HeldSession is the session the app holds at a server.
public struct HeldSession: Equatable {
    public var user: String
    public var id: Int64
    public var createdAt = ""
    public var code = ""
    public var keyId: Int64 = 0

    func fileJson() -> [String: Any] {
        var o: [String: Any] = ["user": user, "id": id, "created_at": createdAt]
        if !code.isEmpty { o["code"] = code }
        if keyId > 0 { o["key_id"] = keyId }
        return o
    }
}

/// Pin is what a connection to a saved server is held to.
public struct Pin: Equatable {
    public var fp = ""
    public var ca = ""
    public var node = ""
    public var id = ""
    public var followed: [String: String] = [:]
    public var certAt: Set<String> = []
    public var saved: Set<String> = []
    public var learned = ""

    public init(
        fp: String = "", ca: String = "", node: String = "", id: String = "", followed: [String: String] = [:],
        certAt: Set<String> = [], saved: Set<String> = [], learned: String = ""
    ) {
        self.fp = fp
        self.ca = ca
        self.node = node
        self.id = id
        self.followed = followed
        self.certAt = certAt
        self.saved = saved
        self.learned = learned
    }

    /// signer is the CA key a signed answer is verified with.
    public var signer: String { ca.isEmpty ? learned : ca }
}

/// Server is a server of the app's list, as ServerStore.kt's.
public struct Server: Equatable {
    public var id: String
    public var name = ""
    public var node = ""
    public var lan = ""
    public var remote = ""
    public var fp = ""
    public var ask = Server.askStart
    public var push = false
    public var start = false
    public var trustedAt = ""
    public var unrevoked: [KeyLeft] = []
    public var unended: [SessionLeft] = []
    public var held: HeldSession?
    public var untraded: Int64 = 0
    public var ca = ""
    public var followed: [String: String] = [:]
    public var certAt: Set<String> = []
    public var newKey = false
    /// moved are the addresses a redirect named, of this run alone.
    public var moved: Set<String> = []
    public var learnedCa = ""
    public var home: [String] = []
    public var homeProxy: [String] = []
    public var declined: Set<String> = []
    public var homeNets: [String] = []

    public static let askStart = "start"
    public static let asks: Set<String> = ["return", "start", "logout"]

    public var pin: Pin {
        Pin(fp: fp, ca: ca, node: node, id: id, followed: followed, certAt: certAt,
            saved: Set([lan, remote].filter { !$0.isEmpty }), learned: learnedCa)
    }

    /// has reports whether `url` is one of the server's addresses.
    public func has(_ url: String) -> Bool {
        !url.isEmpty && (url == lan || url == remote || moved.contains(url) || home.contains(url))
    }

    /// toJson is the server as the connect page is given it. Before the app
    /// signs in anywhere there is no login and no session, and a server opens
    /// (`opening`).
    public func toJson(opening: String = "") -> [String: Any] {
        var o: [String: Any] = [
            "id": id, "name": name, "node": node, "lan": lan, "remote": remote, "fp": fp,
            "login": "", "login_key": 0, "login_bound": false, "ask": ask, "push": push, "start": start,
            "session": NSNull(), "trusted_at": trustedAt,
            "unrevoked": unrevoked.filter { !$0.taken }.map { $0.toJson() },
            "unended": unended.filter { !$0.taken }.map { $0.toJson() }
        ]
        if !opening.isEmpty { o["opening"] = opening }
        if !ca.isEmpty { o["ca_fingerprint"] = CaTrust.fingerprintOf(ca) }
        if !learnedCa.isEmpty { o["ca_learned"] = true }
        return o
    }

    /// fileJson is the server as the file keeps it.
    func fileJson() -> [String: Any] {
        var o = toJson()
        for k in ["login", "login_key", "login_bound", "session", "ca_fingerprint", "ca_learned"] { o[k] = nil }
        if !ca.isEmpty { o["ca"] = ca }
        if !learnedCa.isEmpty { o["learned_ca"] = learnedCa }
        if !followed.isEmpty { o["followed"] = followed }
        if !certAt.isEmpty { o["cert_at"] = certAt.sorted() }
        if !home.isEmpty { o["home"] = home }
        if !homeProxy.isEmpty { o["home_proxy"] = homeProxy }
        if !homeNets.isEmpty { o["home_nets"] = homeNets }
        if !declined.isEmpty { o["declined_remote"] = declined.sorted() }
        if newKey { o["new_key"] = true }
        o["unrevoked"] = unrevoked.map { $0.fileJson() }
        o["unended"] = unended.map { $0.fileJson() }
        if let held { o["held"] = held.fileJson() }
        if untraded != 0 { o["untraded"] = untraded }
        return o
    }
}

/// TrustState is what the app knows of the server at an origin.
public enum TrustState: Equatable {
    /// unknown is an origin of no saved server.
    case unknown
    /// noCa is a server without a CA, trusted by its pinned and followed fingerprints.
    case noCa(Pin)
    case caConfirmed(Pin)
    case caLearned(Pin)
}

/// PinSource says what the app knows of the server opened, and of the one at an origin.
public protocol PinSource {
    func trustState(origin: String) -> TrustState
    func trustState(server id: String) -> TrustState
}

extension Server {
    /// trustState is what holds for a connection to this server.
    var trustState: TrustState {
        if !ca.isEmpty { return .caConfirmed(pin) }
        return learnedCa.isEmpty ? .noCa(pin) : .caLearned(pin)
    }
}

/// ServerStore is the app's servers, kept in one file, as ServerStore.kt's;
/// nothing of it is secret. Safe to use from any thread.
public final class ServerStore: PinSource, Learnt {
    public static let maxText = 200
    public static let caKept = "ca_kept"

    private let file: URL
    private let now: () -> String
    private let lock = NSRecursiveLock()
    private var servers: [Server]
    private var moves: [String: Set<String>] = [:]

    public init(file: URL, now: @escaping () -> String = { ServerStore.nowUtc() }) {
        self.file = file
        self.now = now
        servers = ServerStore.load(file)
    }

    private func locked<T>(_ work: () throws -> T) rethrows -> T {
        lock.lock()
        defer { lock.unlock() }
        return try work()
    }

    public func list() -> [Server] {
        locked { servers.map(withMoves) }
    }

    public func get(_ id: String) -> Server? {
        locked { servers.first { $0.id == id }.map(withMoves) }
    }

    private func withMoves(_ s: Server) -> Server {
        var out = s
        if let moved = moves[s.id] { out.moved = moved }
        if out.home.isEmpty { return out }
        var others: Set<String> = []
        for other in servers where other.id != s.id {
            for url in [other.lan, other.remote] + Array(moves[other.id] ?? []) {
                if let origin = Origins.of(url) { others.insert(origin) }
            }
        }
        out.home = out.home.filter { Origins.of($0).map { !others.contains($0) } ?? true }
        return out
    }

    public func trustState(server id: String) -> TrustState {
        get(id)?.trustState ?? .unknown
    }

    /// trustState is what holds for `origin` where it is not the opened
    /// server's: of several servers there, the one whose CA is confirmed,
    /// then learned, then any.
    public func trustState(origin: String) -> TrustState {
        var found: [Server] = []
        for s in list() {
            let urls = [s.lan, s.remote] + Array(s.moved) + s.home
            if s.followed[origin] != nil || urls.contains(where: { Origins.of($0) == origin }) { found.append(s) }
        }
        let best = found.first { !$0.ca.isEmpty } ?? found.first { !$0.learnedCa.isEmpty } ?? found.first
        return best?.trustState ?? .unknown
    }

    /// save adds a server or changes one, as docs/app.md's `save` says.
    /// `takingOn` lets a server with a CA take another node id; `pinCa` and
    /// `pinFp` pin a new server as it is made.
    @discardableResult
    public func save(_ input: [String: Any], takingOn: Bool = false, pinCa: String = "", pinFp: String = "") throws -> Server {
        try locked {
            let id = JSON.str(input, "id")
            var old: Server?
            if !id.isEmpty {
                guard let found = get(id) else { throw BridgeError("err_no_server") }
                old = found
            }
            let lan = try ServerStore.address(JSON.str(input, "lan"))
            let remote = try ServerStore.address(JSON.str(input, "remote"))
            if lan.isEmpty && remote.isEmpty { throw BridgeError("err_no_address") }
            var name = ServerStore.cut(JSON.str(input, "name"))
            if name.isEmpty { name = Origins.split(lan.isEmpty ? remote : lan)?.host ?? "" }
            let node = ServerStore.cut(JSON.str(input, "node"))
            let sameNode = old != nil && (old!.node.isEmpty || old!.node == node)
            let kept = old != nil && old!.node == node // what belongs to the node itself
            if let old, !sameNode, !takingOn, !old.pin.signer.isEmpty { throw BridgeError("err_ca_kept", code: ServerStore.caKept) }
            if !node.isEmpty && (old == nil || old!.node != node) && servers.contains(where: { $0.id != old?.id && $0.node == node && !$0.pin.signer.isEmpty }) {
                throw BridgeError("err_ca_kept", code: ServerStore.caKept)
            }
            var s = Server(id: old?.id ?? ServerStore.newId())
            s.name = name
            s.node = node
            s.lan = lan
            s.remote = remote
            s.fp = pinCa.isEmpty ? old?.fp ?? "" : pinFp
            let ask = JSON.str(input, "ask")
            s.ask = Server.asks.contains(ask) ? ask : old?.ask ?? Server.askStart
            s.push = JSON.flag(input["push"])
            s.start = JSON.flag(input["start"]) || (old == nil && servers.isEmpty)
            s.trustedAt = pinCa.isEmpty ? old?.trustedAt ?? "" : now()
            s.ca = !pinCa.isEmpty ? pinCa : sameNode ? old!.ca : ""
            if sameNode {
                s.followed = old!.followed
                s.newKey = old!.newKey
            }
            if kept, let old {
                s.unrevoked = old.unrevoked
                s.unended = old.unended
                s.held = old.held
                s.untraded = old.untraded
                s.certAt = old.certAt
                s.learnedCa = old.learnedCa
                s.home = old.home
                s.homeProxy = old.homeProxy
                s.declined = old.declined
                s.homeNets = old.homeNets
            }
            if let old, old.lan != lan || old.remote != remote || !sameNode { moves[s.id] = nil }
            var next = servers
            if s.start {
                for i in next.indices where next[i].id != s.id { next[i].start = false }
            }
            if let at = next.firstIndex(where: { $0.id == s.id }) { next[at] = s } else { next.append(s) }
            try write(next)
            return s
        }
    }

    private static func cut(_ text: String) -> String {
        String(text.trimmingCharacters(in: .whitespacesAndNewlines).prefix(maxText))
    }

    public func remove(_ id: String) throws {
        try locked {
            moves[id] = nil
            let next = servers.filter { $0.id != id }
            if next.count != servers.count { try write(next) }
        }
    }

    /// trust takes on what the user accepted of a server: never for one
    /// whose CA key the app holds.
    public func trust(_ id: String, fp: String, ca: String = "", follow: String = "", added: Bool = false, leaf: Data? = nil) throws {
        try locked {
            guard let canonical = Fingerprint.canonical(fp) else { throw BridgeError("err_bad_fp") }
            guard let at = servers.firstIndex(where: { $0.id == id }) else { throw BridgeError("err_no_server") }
            var s = servers[at]
            let old = servers[at]
            if let leaf, let cert = CaTrust.certificate(leaf), let key = CaTrust.publicKey(old.ca), CaTrust.signedBy(cert, key) { return }
            if !old.pin.signer.isEmpty { throw BridgeError("err_ca_kept", code: ServerStore.caKept) }
            if !follow.isEmpty { s.followed[follow] = canonical }
            if follow.isEmpty || !old.ca.isEmpty || added {
                let pinned = !ca.isEmpty ? ca : old.fp == canonical ? old.ca : ""
                s.fp = canonical
                s.trustedAt = now()
                s.ca = pinned
                s.learnedCa = ""
                if pinned != old.pin.signer { s.certAt = [] }
                s.newKey = old.newKey && pinned == old.ca
            }
            var next = servers
            next[at] = s
            try write(next)
        }
    }

    public func pinned(id: String, ca: String) {
        change(id) {
            if $0.ca.isEmpty {
                $0.ca = ca
                $0.learnedCa = ""
            }
        }
    }

    public func learned(id: String, node: String, base: String, ca: String) -> Bool {
        locked {
            guard let s = get(id), s.node == node, base == s.lan || base == s.remote,
                  s.ca.isEmpty, s.fp.isEmpty, s.followed.isEmpty
            else { return false }
            if s.learnedCa.isEmpty { change(id) { $0.learnedCa = ca } }
            return get(id)?.learnedCa == ca
        }
    }

    public func newKey(id: String, ca: String) {
        change(id) {
            if $0.ca != ca {
                $0.ca = ca
                $0.newKey = true
            }
        }
    }

    public func answeredCert(id: String, origin: String) {
        change(id) { $0.certAt.insert(origin) }
    }

    public func moved(id: String, from: String, to: String, permanent: Bool) {
        locked {
            guard let s = servers.first(where: { $0.id == id }), from == s.lan || from == s.remote,
                  let target = try? ServerStore.address(to)
            else { return }
            moves[id, default: []].insert(target)
            if permanent {
                change(id) {
                    if $0.lan == from { $0.lan = target }
                    if $0.remote == from { $0.remote = target }
                }
            }
        }
    }

    // change writes a server changed by what the app learnt; a file that
    // cannot be written leaves the list as it was.
    private func change(_ id: String, _ to: (inout Server) -> Void) {
        locked {
            guard let at = servers.firstIndex(where: { $0.id == id }) else { return }
            var next = servers
            to(&next[at])
            if next[at] == servers[at] { return }
            try? write(next)
        }
    }

    // write keeps `next`, and takes it on only once it is on disk.
    private func write(_ next: [Server]) throws {
        let data = try JSONSerialization.data(withJSONObject: next.map { $0.fileJson() }, options: [.sortedKeys])
        try AppFiles.replace(file, with: data)
        servers = next
    }

    public static func nowUtc() -> String {
        ISO8601DateFormatter().string(from: Date())
    }

    private static func newId() -> String {
        var bytes = [UInt8](repeating: 0, count: 12)
        precondition(SecRandomCopyBytes(kSecRandomDefault, bytes.count, &bytes) == errSecSuccess)
        return bytes.map { String(format: "%02x", $0) }.joined()
    }

    /// address is a server's address as the store takes it, "" for none: an
    /// http or https URL that ends in "/", without user, query or fragment,
    /// and not the app's own.
    public static func address(_ url: String) throws -> String {
        let s = url.trimmingCharacters(in: .whitespacesAndNewlines)
        if s.isEmpty { return "" }
        guard let parts = Origins.split(s), let origin = Origins.of(s), origin != Origins.app, parts.scheme != Origins.appScheme,
              parts.userInfo == nil, parts.query == nil, parts.fragment == nil, parts.path.hasSuffix("/"),
              URL(string: s) != nil
        else { throw BridgeError("err_bad_address", [s]) }
        return s
    }

    // load reads the file; one that cannot be read as the list is kept aside
    // as .bad, and the app starts without servers.
    private static func load(_ file: URL) -> [Server] {
        guard let data = try? Data(contentsOf: file) else { return [] }
        guard let list = (try? JSONSerialization.jsonObject(with: data)) as? [[String: Any]] else {
            rename(file.path, file.path + ".bad")
            return []
        }
        var out: [Server] = []
        var started = false
        for o in list {
            var s = Server(id: JSON.str(o, "id"))
            if s.id.isEmpty { continue }
            s.name = JSON.str(o, "name")
            s.node = JSON.str(o, "node")
            s.lan = JSON.str(o, "lan")
            s.remote = JSON.str(o, "remote")
            s.fp = JSON.str(o, "fp")
            let ask = JSON.str(o, "ask")
            s.ask = Server.asks.contains(ask) ? ask : Server.askStart
            s.push = JSON.flag(o["push"])
            s.start = JSON.flag(o["start"]) && !started
            started = started || s.start
            s.trustedAt = JSON.str(o, "trusted_at")
            s.unrevoked = keysLeft(o["unrevoked"])
            s.unended = sessionsLeft(o["unended"])
            s.held = heldOf(o["held"])
            s.untraded = JSON.int(o["untraded"])
            s.ca = CaTrust.canonical(JSON.str(o, "ca")) ?? ""
            s.followed = (o["followed"] as? [String: Any] ?? [:]).compactMapValues { ($0 as? String).flatMap(Fingerprint.canonical) }
            s.certAt = Set(strings(o["cert_at"]))
            s.home = strings(o["home"])
            s.homeProxy = strings(o["home_proxy"])
            s.declined = Set(strings(o["declined_remote"]))
            s.homeNets = strings(o["home_nets"])
            s.newKey = JSON.flag(o["new_key"])
            s.learnedCa = JSON.str(o, "ca").isEmpty ? CaTrust.canonical(JSON.str(o, "learned_ca")) ?? "" : ""
            out.append(s)
        }
        return out
    }

    private static func strings(_ value: Any?) -> [String] {
        var seen: Set<String> = []
        return (value as? [Any] ?? []).compactMap { $0 as? String }.filter { !$0.isEmpty && seen.insert($0).inserted }
    }

    // code is a revoke code as it was kept: 64 hex digits, as RevokeCode.kt's.
    private static func code(_ o: [String: Any]) -> String {
        let c = JSON.str(o, "code")
        return c.utf8.count == 64 && c.allSatisfy { "0123456789abcdef".contains($0) } ? c : ""
    }

    private static func keysLeft(_ value: Any?) -> [KeyLeft] {
        var out: [KeyLeft] = []
        for case let o as [String: Any] in value as? [Any] ?? [] {
            let k = KeyLeft(user: JSON.str(o, "user"), id: JSON.int(o["id"]), code: code(o), taken: JSON.flag(o["taken"]), refused: JSON.flag(o["refused"]))
            if !k.user.isEmpty && k.id > 0 && !out.contains(where: { $0.user == k.user && $0.id == k.id }) { out.append(k) }
        }
        return out
    }

    private static func sessionsLeft(_ value: Any?) -> [SessionLeft] {
        var out: [SessionLeft] = []
        for case let o as [String: Any] in value as? [Any] ?? [] {
            let x = SessionLeft(
                user: JSON.str(o, "user"), id: JSON.int(o["id"]), createdAt: JSON.str(o, "created_at"), code: code(o),
                taken: JSON.flag(o["taken"]), leftAt: JSON.str(o, "left_at")
            )
            if !x.user.isEmpty && x.id > 0 && !out.contains(where: { $0.user == x.user && $0.id == x.id && $0.createdAt == x.createdAt }) { out.append(x) }
        }
        return out
    }

    private static func heldOf(_ value: Any?) -> HeldSession? {
        guard let o = value as? [String: Any] else { return nil }
        let h = HeldSession(user: JSON.str(o, "user"), id: JSON.int(o["id"]), createdAt: JSON.str(o, "created_at"), code: code(o), keyId: max(JSON.int(o["key_id"]), 0))
        return h.user.isEmpty || h.id <= 0 ? nil : h
    }
}
