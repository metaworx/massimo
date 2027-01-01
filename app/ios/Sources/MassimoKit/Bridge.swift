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
/// The app answers what it can answer honestly before it keeps any server
/// (AP IosApp v1.0, Block 1): the version, about(), an empty list of
/// servers, the settings' defaults and no link. Every other call of the
/// contract is refused as not built.
public struct Bridge {
    /// contractVersion is `massimo.version`.
    public static let contractVersion = 13

    public static let notAllowed = "This page may not ask the app for that."
    public static let badCall = "The page asked the app for something it does not know."
    public static let notBuilt = "Not built yet in the iOS app."
    public static let notBuiltCode = "not_built"

    private let store: ServerStore
    private let version: String

    public init(store: ServerStore, version: String) {
        self.store = store
        self.version = version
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
    public func reply(to message: String, from caller: Caller) -> String {
        guard let call = Bridge.call(of: message) else { return failure(Bridge.badCall) }
        guard Origins.allowed(caller, call) else { return failure(Bridge.notAllowed) }
        switch call {
        case "hello", "takeLink": // no link reaches the app yet
            return result(NSNull())
        case "servers":
            return result(store.list())
        case "settings":
            return result(["appearance": "system"])
        case "about":
            return result(["version": version, "can": false] as [String: Any]) // no biometric login yet
        default:
            return failure(Bridge.notBuilt, code: Bridge.notBuiltCode, params: ["call": call])
        }
    }

    private func result(_ value: Any) -> String {
        json(["result": value])
    }

    private func failure(_ words: String, code: String = "", params: [String: Any] = [:]) -> String {
        var object: [String: Any] = ["error": words]
        if !code.isEmpty {
            object["code"] = code
            object["params"] = params
        }
        return json(object)
    }

    private func json(_ object: [String: Any]) -> String {
        String(data: try! JSONSerialization.data(withJSONObject: object, options: [.sortedKeys]), encoding: .utf8)!
    }
}
