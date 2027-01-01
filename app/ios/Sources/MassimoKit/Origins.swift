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
    /// `scheme://host[:port]` with the scheme's own port left out and an IPv6
    /// address in brackets, as the web view writes one; nil for any other URL.
    public static func of(_ url: String) -> String? {
        guard let parts = URLComponents(string: url.trimmingCharacters(in: .whitespaces)),
              let scheme = parts.scheme?.lowercased(), scheme == "http" || scheme == "https" || scheme == appScheme,
              let host = parts.host?.lowercased(), !host.isEmpty
        else { return nil }
        return of(scheme: scheme, host: host, port: parts.port ?? 0)
    }

    /// of is the origin of a scheme, a host and a port, 0 for the scheme's own,
    /// as a WKSecurityOrigin gives them.
    public static func of(scheme: String, host: String, port: Int) -> String {
        var h = host.lowercased()
        if h.contains(":") && !h.hasPrefix("[") { h = "[" + h + "]" }
        let s = scheme.lowercased()
        let usual = s == "https" ? 443 : s == "http" ? 80 : 0
        return port == 0 || port == usual ? "\(s)://\(h)" : "\(s)://\(h):\(port)"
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
