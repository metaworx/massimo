// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation

/// Bridge is the native side of `window.massimo` (docs/app.md, contract
/// version 13) without the web view: it takes a message of the page's script
/// (bridge.js) and who sent it, and gives the reply. A reply is the JSON of
/// `{"result": ...}`, or of `{"error": words}` with the `code` and `params`
/// where there are some, which the script throws from, as bridge.js on
/// Android does: a WKScriptMessageHandlerWithReply's own error is a string
/// alone.
///
/// The app answers the calls of the list (AP IosApp v1.0, Block 2): the
/// servers, their search, probe and trust, the app's settings and about(),
/// and no link. Every other call of the contract is refused as not built.
public final class Bridge {
    /// contractVersion is `massimo.version`.
    public static let contractVersion = 13

    public static let notBuilt = "Not built yet in the iOS app."
    public static let notBuiltCode = "not_built"

    static let discoverMs = 5000
    static let minDiscoverMs = 500
    static let maxDiscoverMs = 60_000
    static let maxUrls = 16

    private let store: ServerStore
    private let settings: AppSettings
    private let version: String
    private let texts: Texts
    private let proven: Proven
    private let discovery: Discovering
    private let prober: Prober

    /// emit sends an event's `detail` to the connect page; it may be called on any thread.
    public var emit: ([String: Any]) -> Void = { _ in }
    /// appearance gives the app an appearance saved; it may be called on any thread.
    public var appearance: (String) -> Void = { _ in }

    public init(
        store: ServerStore, settings: AppSettings, version: String, userAgent: String, proven: Proven = Proven(),
        discovery: Discovering = Discovery(), system: @escaping SystemTrust = Trust.system, texts: Texts = .app
    ) {
        self.store = store
        self.settings = settings
        self.version = version
        self.texts = texts
        self.proven = proven
        self.discovery = discovery
        prober = Prober(userAgent: userAgent, texts: texts, system: system, proven: proven, learnt: store)
    }

    /// script is what the shell injects at a document's start: bridge.js,
    /// called with the shell's own origin, the opened server's ("" for none)
    /// and the contract's version. A web view's user script runs for every
    /// origin, so the script itself checks which page it is in.
    public static func script(opened: String?) -> String {
        let args = [Origins.app, opened ?? "", contractVersion] as [Any]
        let json = String(data: try! JSONSerialization.data(withJSONObject: args), encoding: .utf8)!
        return source + "(..." + json + ");"
    }

    /// source is bridge.js.
    public static var source: String {
        let url = Bundle.module.url(forResource: "bridge", withExtension: "js")!
        return try! String(contentsOf: url, encoding: .utf8)
    }

    /// logName is a message's call as a log may hold it: a name of the two
    /// lists, or a fixed word, since the message is the page's own text.
    public static func logName(of message: String) -> String {
        guard let call = call(of: message), Origins.connectCalls.contains(call) || Origins.serverCalls.contains(call) else { return "other" }
        return call
    }

    /// call is the call's name in `message`, nil where it names none.
    public static func call(of message: String) -> String? {
        guard let data = message.data(using: .utf8),
              let object = try? JSONSerialization.jsonObject(with: data) as? [String: Any]
        else { return nil }
        return object["call"] as? String
    }

    /// reply answers `message`, which `caller` sent.
    public func reply(to message: String, from caller: Caller) async -> String {
        guard let call = Bridge.call(of: message) else { return failure(BridgeError("err_bad_call")) }
        guard Origins.allowed(caller, call) else { return failure(BridgeError("err_not_allowed")) }
        let object = message.data(using: .utf8).flatMap(JSON.object) ?? [:]
        do {
            return try await dispatch(call, object["args"] as? [Any] ?? [])
        } catch let e as BridgeError {
            return failure(e)
        } catch {
            return failure(BridgeError("err_internal", [error.localizedDescription]))
        }
    }

    private func dispatch(_ call: String, _ args: [Any]) async throws -> String {
        func arg(_ i: Int) -> Any? { i < args.count ? args[i] : nil }
        func string(_ i: Int) throws -> String {
            guard let s = arg(i) as? String else { throw BridgeError("err_bad_call") }
            return s
        }
        func object(_ i: Int) throws -> [String: Any] {
            guard let o = arg(i) as? [String: Any] else { throw BridgeError("err_bad_call") }
            return o
        }
        switch call {
        case "hello", "takeLink": // no link reaches the app yet
            return result(NSNull())
        case "servers":
            return result(store.list().map(json))
        case "save":
            let input = try object(0)
            // a link is not read yet, so no key of one is proven here
            if !JSON.str(input, "link_ca").isEmpty { throw BridgeError("err_bad_call") }
            return result(json(try store.save(input)))
        case "remove":
            // nothing is held at a server before the sign-in is built, so there is nothing to revoke
            try store.remove(try string(0))
            return result([
                "revoked": false, "keys": [Any](), "sessions": [Any](), "local": false, "refused": [Any](),
                "refusedUnknown": false, "pending": false
            ] as [String: Any])
        case "discover":
            let ms = (arg(0) as? NSNumber)?.intValue ?? Bridge.discoverMs
            try await discovery.search(ms: min(max(ms, Bridge.minDiscoverMs), Bridge.maxDiscoverMs), found: emit)
            return result(NSNull())
        case "probe":
            guard let list = arg(0) as? [Any], let urls = list as? [String], urls.count <= Bridge.maxUrls else { throw BridgeError("err_bad_call") }
            let saved = (arg(2) as? String).flatMap { $0.isEmpty ? nil : store.get($0) }
            let pin = saved?.pin ?? (arg(1) as? String).flatMap { $0.isEmpty ? nil : Pin(fp: $0) }
            return result(await prober.probe(urls, pin: pin).map { $0.toJson() })
        case "trust":
            let id = try string(0)
            let fp = try string(1)
            let seen = proven.candidate(fp)
            try store.trust(
                id, fp: fp, ca: seen?.ca ?? "", follow: seen?.follow ?? "", added: JSON.flag(arg(2)), leaf: seen?.leaf
            )
            return result(NSNull())
        case "takeNode":
            let takeOn = TakeOn(servers: store, probe: prober.probe)
            let taken = try await takeOn.take(try string(0), node: try string(1))
            return result(json(store.get(taken.id) ?? taken))
        case "settings":
            return result(settings.json())
        case "saveSettings":
            let saved = try settings.save(try object(0))
            appearance(saved["appearance"] as? String ?? "system")
            return result(saved)
        case "about":
            return result(["version": version, "can": false] as [String: Any]) // no biometric login yet
        default:
            return failure(Bridge.notBuilt, code: Bridge.notBuiltCode, params: ["call": call])
        }
    }

    // with no sign-in kept, every server opens
    private func json(_ server: Server) -> [String: Any] {
        server.toJson(opening: "open")
    }

    private func result(_ value: Any) -> String {
        json(text: ["result": value])
    }

    private func failure(_ error: BridgeError) -> String {
        failure(error.words(texts), code: error.code)
    }

    private func failure(_ words: String, code: String = "", params: [String: Any] = [:]) -> String {
        var object: [String: Any] = ["error": words]
        if !code.isEmpty {
            object["code"] = code
            object["params"] = params
        }
        return json(text: object)
    }

    private func json(text object: [String: Any]) -> String {
        String(data: try! JSONSerialization.data(withJSONObject: object, options: [.sortedKeys]), encoding: .utf8)!
    }

    /// eventScript is what the shell evaluates on the connect page to send it `detail`.
    public static func eventScript(_ detail: [String: Any]) -> String {
        let data = try! JSONSerialization.data(withJSONObject: detail, options: [.sortedKeys])
        return "window.dispatchEvent(new CustomEvent(\"massimo\", { detail: \(String(data: data, encoding: .utf8)!) }));"
    }
}
