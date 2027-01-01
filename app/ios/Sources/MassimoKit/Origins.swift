// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation

/// Caller is who sent a message over the bridge (docs/app.md, "Where the bridge exists, and with what").
public enum Caller: Equatable {
    case connect, server, none
}

/// Navigation is what the web view does with a navigation of a page.
public enum Navigation: Equatable {
    case allow
    /// load goes to this address of the shell's own in its place.
    case load(String)
    /// external hands the address to the system.
    case external
    case drop
}

/// ListDocument says whether the document committed in the web view is the
/// connect page's, which alone is sent events: the web view's address is the
/// one being loaded, and says the list's while a server's page is still shown,
/// and the other way round.
public struct ListDocument {
    public private(set) var committed = false

    public init() {}

    /// commit is a navigation committed, to `origin`.
    public mutating func commit(origin: String?) { committed = origin == Origins.app }

    /// leave is the list's document given up: another is loaded in its place, or its process has ended.
    public mutating func leave() { committed = false }
}

/// Origins of the pages the shell shows, and what each may ask of the bridge,
/// as Origins.kt's.
public enum Origins {
    /// appScheme is the shell's own scheme, served by a WKURLSchemeHandler: a
    /// web view takes no handler for https, which Android's own origin has.
    public static let appScheme = "massimo-app"
    public static let appHost = "appassets"
    /// app is the shell's own origin: the connect page's.
    public static let app = "massimo-app://appassets"
    public static let connectURL = app + "/ui/connect.html"

    // the two lists are Origins.kt's, call for call: a change of the contract is made in both
    public static let connectCalls: Set<String> = [
        "hello", "servers", "save", "remove", "discover", "probe", "trust", "open", "forget", "forgetAll",
        "session", "signOut", "signOutAll", "settings", "saveSettings", "about", "exit", "keep", "proofStart", "proofFinish", "takeNode", "backOpen",
        "proofSecond", "secondFactor", "oneTimeCode", "readLink", "followLink", "takeLink", "appLink",
        "remoteOffer", "remoteAnswer",
        "linkKey",
        "signInStart", "signInFinish", "signInDrop", "signInSecond",
        "core.status", "core.setMode", "core.setLan", "core.setBoot", "core.install", "core.setup",
        "core.users", "core.createOwner", "core.setPassword", "core.setMaintenance"
    ]
    public static let serverCalls: Set<String> = [
        "hello", "token", "setToken", "login.status", "login.keep", "login.fingerprint", "login.off", "proof", "connect", "openServerSettings", "openAppSettings",
        "codeTaken", "codeWasTaken"
    ]

    /// of is the origin of an http or https URL or of one of the shell's own,
    /// `scheme://host[:port]` with the scheme's own port left out, in the one
    /// spelling a WKSecurityOrigin and an authentication challenge give:
    /// lower case, an IPv6 address as RFC 5952 writes it, in brackets. nil for
    /// any other URL, and for a spelling Android's java.net.URI gives no host
    /// of: a name with letters beyond ASCII (it is typed as punycode), with an
    /// underscore, or a number that is not four decimal parts (`0x7f.1`,
    /// `127.1`, `010.0.0.1`), which a web view would take for another.
    public static func of(_ url: String) -> String? {
        guard let parts = split(url) else { return nil }
        return "\(parts.scheme)://\(parts.host)" + suffix(parts.scheme, parts.port)
    }

    /// of is the origin of a scheme, a host and a port, 0 for the scheme's own,
    /// as a WKSecurityOrigin and a challenge's protection space give them.
    public static func of(scheme: String, host: String, port: Int) -> String {
        var h = host.lowercased()
        if h.hasPrefix("[") && h.hasSuffix("]") { h = String(h.dropFirst().dropLast()) }
        if h.contains(":") { h = "[" + (ipv6(h) ?? h) + "]" }
        let s = scheme.lowercased()
        return "\(s)://\(h)" + suffix(s, port)
    }

    private static func suffix(_ scheme: String, _ port: Int) -> String {
        let usual = scheme == "https" ? 443 : scheme == "http" ? 80 : 0
        return port == 0 || port == usual ? "" : ":\(port)"
    }

    /// Parts are an address taken apart; `host` is canonical, without brackets
    /// only where it is no IPv6 address.
    public struct Parts {
        public let scheme: String
        public let host: String
        public let port: Int
        public let userInfo: String?
        public let path: String
        public let query: String?
        public let fragment: String?
        /// bare is the host without an IPv6 address's brackets.
        public var bare: String {
            host.hasPrefix("[") ? String(host.dropFirst().dropLast()) : host
        }
    }

    // what java.net.URI refuses anywhere in an address
    private static let illegal = CharacterSet(charactersIn: " \"<>\\^`{|}").union(.controlCharacters).union(.whitespacesAndNewlines)

    public static func split(_ url: String) -> Parts? {
        let text = url.trimmingCharacters(in: .whitespaces)
        guard text.unicodeScalars.allSatisfy({ !illegal.contains($0) }), let colon = text.range(of: "://") else { return nil }
        let scheme = text[..<colon.lowerBound].lowercased()
        guard scheme == "http" || scheme == "https" || scheme == appScheme else { return nil }
        var rest = text[colon.upperBound...]
        var fragment: String?
        var query: String?
        if let at = rest.firstIndex(of: "#") {
            fragment = String(rest[rest.index(after: at)...])
            rest = rest[..<at]
        }
        if let at = rest.firstIndex(of: "?") {
            query = String(rest[rest.index(after: at)...])
            rest = rest[..<at]
        }
        let slash = rest.firstIndex(of: "/") ?? rest.endIndex
        var authority = rest[..<slash]
        let path = String(rest[slash...])
        var userInfo: String?
        if let at = authority.lastIndex(of: "@") {
            userInfo = String(authority[..<at])
            authority = authority[authority.index(after: at)...]
        }
        let host: String
        var after: Substring
        if authority.hasPrefix("[") {
            guard let end = authority.firstIndex(of: "]"),
                  let six = ipv6(String(authority[authority.index(after: authority.startIndex)..<end]))
            else { return nil }
            host = "[" + six + "]"
            after = authority[authority.index(after: end)...]
        } else {
            let end = authority.firstIndex(of: ":") ?? authority.endIndex
            guard let name = name(String(authority[..<end])) else { return nil }
            host = name
            after = authority[end...]
        }
        var port = 0
        if !after.isEmpty {
            guard after.first == ":" else { return nil }
            after = after.dropFirst()
            if !after.isEmpty {
                guard after.allSatisfy({ $0.isASCII && $0.isNumber }), let n = Int(after), n >= 1, n <= 65535 else { return nil }
                port = n
            }
        }
        return Parts(scheme: scheme, host: host, port: port, userInfo: userInfo, path: path, query: query, fragment: fragment)
    }

    // name is a host's name or IPv4 address in lower case, nil for another spelling.
    private static func name(_ host: String) -> String? {
        let h = host.lowercased()
        guard !h.isEmpty, h.unicodeScalars.allSatisfy({ $0.isASCII && (CharacterSet.alphanumerics.contains($0) || $0 == "-" || $0 == ".") })
        else { return nil }
        var labels = h.split(separator: ".", omittingEmptySubsequences: false)
        if labels.count > 1 && labels.last == "" { labels.removeLast() }
        guard !labels.contains(""), let last = labels.last else { return nil }
        if last.first?.isNumber != true { return h }
        // a number: four decimal parts, written one way alone
        let parts = h.split(separator: ".", omittingEmptySubsequences: false)
        guard parts.count == 4, parts.allSatisfy({ p in Int(p).map { $0 >= 0 && $0 <= 255 && String($0) == p } == true }) else { return nil }
        return h
    }

    // ipv6 is an IPv6 address as RFC 5952 writes it, in hex alone; nil for
    // another text, and for one with a zone, which names no server.
    private static func ipv6(_ text: String) -> String? {
        var address = in6_addr()
        guard !text.contains("%"), inet_pton(AF_INET6, text, &address) == 1 else { return nil }
        let b = withUnsafeBytes(of: &address) { [UInt8]($0) }
        return ipv6(bytes: b)
    }

    /// ipv6 writes the 16 bytes of an address as RFC 5952 does.
    static func ipv6(bytes b: [UInt8]) -> String {
        let g = (0..<8).map { Int(b[2 * $0]) << 8 | Int(b[2 * $0 + 1]) }
        var best = -1
        var length = 1
        var i = 0
        while i < 8 {
            var j = i
            while j < 8 && g[j] == 0 { j += 1 }
            if j - i > length {
                best = i
                length = j - i
            }
            i = j == i ? i + 1 : j
        }
        func hex(_ from: Int, _ to: Int) -> String { g[from..<to].map { String($0, radix: 16) }.joined(separator: ":") }
        return best < 0 ? hex(0, 8) : hex(0, best) + "::" + hex(best + length, 8)
    }

    /// plain reports whether `url` is reached without TLS, or is no address.
    public static func plain(_ url: String) -> Bool {
        of(url)?.hasPrefix("http://") ?? true
    }

    /// numbered reports whether `url` names its server by a number, or not at all.
    public static func numbered(_ url: String) -> Bool {
        guard var host = split(url)?.host else { return true }
        if host.hasSuffix(".") { host.removeLast() }
        if host.isEmpty || host.contains(":") { return true }
        return host.split(separator: ".").last?.first?.isNumber != false
    }

    /// byPage is where a page's own navigation to `url` on the shell's origin
    /// goes instead, or nil where it goes as it is: without its fragment,
    /// since what the connect page opens at its start (a server's settings,
    /// App settings) is the bridge's handover alone, never a page's own link
    /// or script (AP MobileApp, D73-A).
    public static func byPage(_ url: String) -> String? {
        guard let at = url.firstIndex(of: "#"), of(url) == app else { return nil }
        return String(url[..<at])
    }

    /// externalScheme reports whether the system is handed a link of this
    /// scheme: the web, mail and the authenticator's `otpauth:`, as Android's.
    public static func externalScheme(_ scheme: String?) -> Bool {
        ["http", "https", "mailto", "otpauth"].contains(scheme?.lowercased() ?? "")
    }

    /// navigation is what becomes of a navigation to `url`: a frame's own is
    /// its page's affair; the main frame stays on the shell's origin and on
    /// `opened`, and leaves for the system only where WebKit calls it a link
    /// (`isLink`), which it may also call a script's click: Android asks for
    /// the user's gesture (Origins.handsOn).
    public static func navigation(to url: String, isMainFrame: Bool, isLink: Bool, opened: String?) -> Navigation {
        if !isMainFrame { return .allow }
        // No load of the app's own carries a fragment yet, so every one is a
        // page's; the handover of openServerSettings will have to be told apart.
        if let plain = byPage(url) { return .load(plain) }
        let origin = of(url)
        if origin == app || (origin != nil && origin == opened) { return .allow }
        return isLink && externalScheme(URLComponents(string: url)?.scheme) ? .external : .drop
    }

    /// givesWay reports whether a failure to load ends a server's page for
    /// the list (AP MobileApp, D108-A). A load given up for another is no
    /// failure, and a load the app's own policy interrupted (WebKit's error
    /// 102: a navigation refused, a response it cannot show) leaves a page
    /// that is `shown`: it ends the server's first load alone.
    public static func givesWay(domain: String, code: Int, shown: Bool) -> Bool {
        if domain == NSURLErrorDomain && code == NSURLErrorCancelled { return false }
        return !(shown && domain == "WebKitErrorDomain" && code == 102)
    }

    /// caller is who a message from `origin` is: the connect page from the
    /// shell's own origin, the opened server's page from `opened`'s; a
    /// frame inside a page is nobody.
    public static func caller(origin: String, isMainFrame: Bool, opened: String?) -> Caller {
        guard isMainFrame, let o = of(origin) else { return .none }
        if o == app { return .connect }
        return o == opened ? .server : .none
    }

    /// allowed reports whether `caller` may make `call`.
    public static func allowed(_ caller: Caller, _ call: String) -> Bool {
        switch caller {
        case .connect: return connectCalls.contains(call)
        case .server: return serverCalls.contains(call)
        case .none: return false
        }
    }
}
