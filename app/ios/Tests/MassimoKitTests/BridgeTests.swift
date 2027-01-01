// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import XCTest

@testable import MassimoKit

/// The bridge's messages, and who may send which, as OriginsTest.kt's.
final class BridgeTests: XCTestCase {
    private let bridge = Bridge(store: NoServers(), version: "0.0.0-test")
    private let opened = "https://192.0.2.1:8099"

    private func ask(_ call: String, from caller: Caller) throws -> [String: Any] {
        let reply = bridge.reply(to: #"{"call":"\#(call)","args":[]}"#, from: caller)
        return try XCTUnwrap(JSONSerialization.jsonObject(with: Data(reply.utf8)) as? [String: Any])
    }

    func testWhatTheAppAnswers() throws {
        XCTAssertEqual(bridge.reply(to: #"{"call":"servers","args":[]}"#, from: .connect), #"{"result":[]}"#)
        XCTAssertEqual(bridge.reply(to: #"{"call":"settings"}"#, from: .connect), #"{"result":{"appearance":"system"}}"#)
        XCTAssertEqual(bridge.reply(to: #"{"call":"about"}"#, from: .connect), #"{"result":{"can":false,"version":"0.0.0-test"}}"#)
        XCTAssertEqual(bridge.reply(to: #"{"call":"takeLink"}"#, from: .connect), #"{"result":null}"#)
    }

    func testACallNotBuiltSaysSoWithItsCode() throws {
        for (call, caller) in [("probe", Caller.connect), ("token", .server), ("login.status", .server)] {
            let reply = try ask(call, from: caller)
            XCTAssertNil(reply["result"], call)
            XCTAssertEqual(reply["error"] as? String, Bridge.notBuilt, call)
            XCTAssertEqual(reply["code"] as? String, "not_built", call)
            XCTAssertEqual(reply["params"] as? [String: String], ["call": call], call)
        }
    }

    func testARefusalHasNoCode() throws {
        for (call, caller) in [("servers", Caller.server), ("token", .connect), ("servers", .none), ("anything", .connect)] {
            let reply = try ask(call, from: caller)
            XCTAssertEqual(reply["error"] as? String, Bridge.notAllowed, call)
            XCTAssertNil(reply["code"], call)
            XCTAssertNil(reply["result"], call)
        }
        for message in ["", "[]", "{}", #"{"call":1}"#] {
            XCTAssertEqual(bridge.reply(to: message, from: .connect), #"{"error":"\#(Bridge.badCall)"}"#, message)
        }
    }

    func testCallerByOrigin() {
        XCTAssertEqual(Origins.caller(origin: Origins.app, isMainFrame: true, opened: opened), .connect)
        XCTAssertEqual(Origins.caller(origin: opened, isMainFrame: true, opened: opened), .server)
        XCTAssertEqual(Origins.caller(origin: "https://192.0.2.2:8099", isMainFrame: true, opened: opened), .none)
        XCTAssertEqual(Origins.caller(origin: opened, isMainFrame: true, opened: nil), .none)
        // a frame inside a page is nobody, the shell's own included
        XCTAssertEqual(Origins.caller(origin: Origins.app, isMainFrame: false, opened: opened), .none)
        XCTAssertEqual(Origins.caller(origin: opened, isMainFrame: false, opened: opened), .none)
        XCTAssertEqual(Origins.caller(origin: "null", isMainFrame: true, opened: opened), .none)
    }

    func testOriginOfAUrl() {
        XCTAssertEqual(Origins.of("https://Massimo.Example.net/"), "https://massimo.example.net")
        XCTAssertEqual(Origins.of("https://massimo.example.net:443/ui/"), "https://massimo.example.net")
        XCTAssertEqual(Origins.of("http://massimo.example.net:80/"), "http://massimo.example.net")
        XCTAssertEqual(Origins.of("http://192.168.1.20:8099/"), "http://192.168.1.20:8099")
        XCTAssertEqual(Origins.of("https://[fd00::20]:8443/"), "https://[fd00::20]:8443")
        XCTAssertEqual(Origins.of(scheme: "https", host: "fd00::20", port: 8443), "https://[fd00::20]:8443")
        XCTAssertEqual(Origins.of(Origins.connectURL), Origins.app)
        XCTAssertEqual(Origins.of(scheme: Origins.appScheme, host: Origins.appHost, port: 0), Origins.app)
        for bad in ["ftp://massimo.example.net/", "file:///tmp/x.html", "about:blank", "not a url", "http:///nohost"] {
            XCTAssertNil(Origins.of(bad), bad)
        }
    }

    func testAPagesOwnWayToTheListCarriesNoFragment() {
        XCTAssertEqual(Origins.byPage(Origins.connectURL + "#settings=0123"), Origins.connectURL)
        XCTAssertNil(Origins.byPage(Origins.connectURL))
        XCTAssertNil(Origins.byPage(opened + "/#profile"))
    }

    // as Kotlin's externalSchemesAreTheWebMailAndOtpauth
    func testExternalSchemesAreTheWebMailAndOtpauth() {
        for scheme in ["http", "https", "mailto", "otpauth", "OTPAUTH"] {
            XCTAssertTrue(Origins.externalScheme(scheme), scheme)
        }
        for scheme in ["massimo", "massimo-app", "tel", "file", "javascript", "data", "intent", ""] {
            XCTAssertFalse(Origins.externalScheme(scheme), scheme)
        }
        XCTAssertFalse(Origins.externalScheme(nil))
    }

    // as Kotlin's aLinkThatAddsAServerNeedsATap (handsOn): here nothing goes
    // to the system but by a link, which is what WebKit calls a tap
    func testALinkAloneLeavesForTheSystem() {
        func to(_ url: String, isLink: Bool) -> Navigation {
            Origins.navigation(to: url, isMainFrame: true, isLink: isLink, opened: opened)
        }
        for url in ["https://example.org/", "http://example.org/", "mailto:someone@example.org", "https://app.massimo.metaworx.ch/add", "otpauth://totp/x"] {
            XCTAssertEqual(to(url, isLink: true), .external, url)
            XCTAssertEqual(to(url, isLink: false), .drop, url)
        }
        for url in ["massimo://add", "tel:0", "file:///tmp/x", "about:blank", "javascript:void(0)"] {
            XCTAssertEqual(to(url, isLink: true), .drop, url)
        }
    }

    func testTheMainFrameStaysOnTheShellAndTheOpenedServer() {
        for isLink in [false, true] {
            func to(_ url: String, opened: String?) -> Navigation {
                Origins.navigation(to: url, isMainFrame: true, isLink: isLink, opened: opened)
            }
            XCTAssertEqual(to(opened + "/#profile", opened: opened), .allow)
            XCTAssertEqual(to(Origins.connectURL, opened: opened), .allow)
            XCTAssertEqual(to(Origins.connectURL + "#settings=0123", opened: opened), .load(Origins.connectURL))
            // a server that is not the one opened is another origin
            XCTAssertEqual(to("https://192.0.2.2:8099/", opened: opened), isLink ? .external : .drop)
            XCTAssertEqual(to(opened + "/", opened: nil), isLink ? .external : .drop)
            // a frame's navigation is its page's affair
            XCTAssertEqual(Origins.navigation(to: "https://example.org/", isMainFrame: false, isLink: isLink, opened: opened), .allow)
        }
    }

    func testWhatEndsAServersPageForTheList() {
        XCTAssertFalse(Origins.givesWay(domain: NSURLErrorDomain, code: NSURLErrorCancelled, shown: false))
        XCTAssertFalse(Origins.givesWay(domain: "WebKitErrorDomain", code: 102, shown: true))
        XCTAssertTrue(Origins.givesWay(domain: "WebKitErrorDomain", code: 102, shown: false), "the first load")
        XCTAssertTrue(Origins.givesWay(domain: "WebKitErrorDomain", code: 101, shown: true))
        XCTAssertTrue(Origins.givesWay(domain: NSURLErrorDomain, code: NSURLErrorCannotConnectToHost, shown: true))
        XCTAssertTrue(Origins.givesWay(domain: NSURLErrorDomain, code: 102, shown: true))
    }

    // The calls of each page by their names, as OriginsTest.whoMayCallWhat
    // of app/android/ pins connectCalls and serverCalls of Origins.kt: a call
    // added there alone is noticed where the two tests' lists are compared.
    func testWhoMayCallWhat() {
        XCTAssertEqual(Origins.connectCalls, [
            "hello", "servers", "save", "remove", "discover", "probe", "trust", "open", "forget", "forgetAll",
            "session", "signOut", "signOutAll", "settings", "saveSettings", "about", "exit", "keep", "proofStart", "proofFinish", "takeNode", "backOpen",
            "proofSecond", "secondFactor", "oneTimeCode", "readLink", "followLink", "takeLink", "appLink",
            "remoteOffer", "remoteAnswer",
            "linkKey",
            "signInStart", "signInFinish", "signInDrop", "signInSecond",
            "core.status", "core.setMode", "core.setLan", "core.setBoot", "core.install", "core.setup",
            "core.users", "core.createOwner", "core.setPassword", "core.setMaintenance"
        ])
        XCTAssertEqual(Origins.serverCalls, [
            "hello", "token", "setToken", "login.status", "login.keep", "login.fingerprint", "login.off", "proof", "connect", "openServerSettings", "openAppSettings",
            "codeTaken", "codeWasTaken"
        ])
        XCTAssertFalse(Origins.allowed(.none, "hello"))
        XCTAssertTrue(Origins.allowed(.connect, "probe"))
        XCTAssertFalse(Origins.allowed(.server, "probe"))
        XCTAssertFalse(Origins.allowed(.connect, "token"))
    }

    func testALogHoldsNoWordOfThePagesOwn() {
        XCTAssertEqual(Bridge.logName(of: #"{"call":"servers","args":[]}"#), "servers")
        XCTAssertEqual(Bridge.logName(of: #"{"call":"token"}"#), "token")
        for message in [#"{"call":"a-secret"}"#, #"{"call":"\#(String(repeating: "x", count: 10_000))"}"#, "", #"{"call":1}"#] {
            XCTAssertEqual(Bridge.logName(of: message), "other", String(message.prefix(40)))
        }
    }

    // The script defines the calls Origins lets each page make, but for those
    // the iPhone's app has not: a call in a list alone does nothing in the app.
    func testTheScriptDefinesTheCallsOfEachPage() throws {
        let source = Bridge.source
        let start = try XCTUnwrap(source.range(of: #"if (kind === "connect") {"#))
        let other = try XCTUnwrap(source.range(of: "} else {", range: start.upperBound..<source.endIndex))
        let end = try XCTUnwrap(source.range(of: "Object.defineProperty", range: other.upperBound..<source.endIndex))
        func calls(_ part: Substring) throws -> Set<String> {
            let text = String(part)
            let pattern = try NSRegularExpression(pattern: #"call\("([A-Za-z.]+)""#)
            return Set(pattern.matches(in: text, range: NSRange(text.startIndex..., in: text)).map { String(text[Range($0.range(at: 1), in: text)!]) })
        }
        let absent = Origins.connectCalls.filter { $0.hasPrefix("core.") }.union(["hello", "exit", "backOpen"])
        XCTAssertEqual(try calls(source[start.upperBound..<other.lowerBound]), Origins.connectCalls.subtracting(absent))
        XCTAssertEqual(try calls(source[other.upperBound..<end.lowerBound]), Origins.serverCalls.subtracting(["hello"]))
    }

    func testTheScriptIsCalledWithTheOriginsAndTheVersion() {
        XCTAssertEqual(Bridge.contractVersion, 13)
        XCTAssertTrue(Bridge.script(opened: nil).hasSuffix(#"(...["massimo-app:\/\/appassets","",13]);"#))
        XCTAssertTrue(Bridge.script(opened: opened).hasSuffix(#"(...["massimo-app:\/\/appassets","https:\/\/192.0.2.1:8099",13]);"#))
    }
}
