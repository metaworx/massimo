// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Network
import XCTest

@testable import MassimoKit

/// The settings, as AppSettingsTest.kt's.
final class AppSettingsTests: XCTestCase {
    func testTheSettingsAreKept() throws {
        let directory = try TestCerts.directory()
        defer { try? FileManager.default.removeItem(at: directory) }
        let file = directory.appendingPathComponent("settings.json")
        let s = AppSettings(file: file)
        XCTAssertEqual(s.appearance, "system")
        XCTAssertEqual(try s.save(["appearance": "dark"]) as? [String: String], ["appearance": "dark"])
        XCTAssertEqual(AppSettings(file: file).appearance, "dark")
        XCTAssertEqual(try s.save([:]) as? [String: String], ["appearance": "dark"], "what it does not name stays")
        for bad: Any in ["blue", "", 1, true] {
            XCTAssertThrowsError(try s.save(["appearance": bad])) { XCTAssertEqual(($0 as? BridgeError)?.key, "err_bad_call") }
        }
        XCTAssertEqual(s.appearance, "dark")
        XCTAssertFalse(FileManager.default.fileExists(atPath: file.path + ".new"))
        XCTAssertThrowsError(try s.save(["appearance": NSNull()])) { XCTAssertEqual(($0 as? BridgeError)?.key, "err_bad_call") }
        try Data(#"{"appearance":"sepia"}"#.utf8).write(to: file)
        XCTAssertEqual(s.appearance, "system", "one the app does not know")
        try Data("{".utf8).write(to: file)
        XCTAssertEqual(s.appearance, "system")
    }
}

/// Fingerprints, as FingerprintTest.kt's.
final class FingerprintTests: XCTestCase {
    func testOfACertificate() {
        XCTAssertEqual(
            Fingerprint.of(Data("abc".utf8)),
            "SHA256:BA:78:16:BF:8F:01:CF:EA:41:41:40:DE:5D:AE:22:23:B0:03:61:A3:96:17:7A:9C:B4:10:FF:61:F2:00:15:AD"
        )
    }

    func testCanonical() {
        let fp = Fingerprint.of(Data("abc".utf8))
        let bare = fp.dropFirst(7).replacingOccurrences(of: ":", with: "")
        for same in [fp, String(bare), bare.lowercased(), " sha256:" + bare + " "] {
            XCTAssertEqual(Fingerprint.canonical(same), fp, same)
        }
        for none in ["", "SHA256:", String(bare.dropLast()), String(bare.dropLast(2)), "SHA1:" + bare, bare + "0", String(repeating: "g", count: 64), String(repeating: "\u{ff21}", count: 64)] {
            XCTAssertNil(Fingerprint.canonical(none), none)
        }
        XCTAssertTrue(Fingerprint.same(fp, bare.lowercased()))
        XCTAssertFalse(Fingerprint.same("", ""))
        XCTAssertFalse(Fingerprint.same(nil, nil))
        XCTAssertFalse(Fingerprint.same(fp, nil))
        XCTAssertFalse(Fingerprint.same(fp, Fingerprint.of(Data("abd".utf8))))
    }
}

/// The one spelling of an origin, and what an address names its server by, as OriginsTest.kt's.
final class OriginsTests: XCTestCase {
    func testOneSpelling() {
        XCTAssertEqual(Origins.of("HTTPS://[FD00:0:0:0:0:0:0:20]:443/"), "https://[fd00::20]")
        XCTAssertEqual(Origins.of("https://[::ffff:192.0.2.1]/"), "https://[::ffff:c000:201]")
        XCTAssertEqual(Origins.of(scheme: "https", host: "FD00:0000::0020", port: 443), "https://[fd00::20]")
        XCTAssertEqual(Origins.of(scheme: "https", host: "[fd00:0::20]", port: 8443), "https://[fd00::20]:8443")
        XCTAssertEqual(Origins.of("https://xn--bcher-kva.example/"), "https://xn--bcher-kva.example")
        XCTAssertEqual(Origins.of("https://a.example.:8443/"), "https://a.example.:8443")
        XCTAssertEqual(Origins.of("http://192.0.2.1:0080/"), "http://192.0.2.1")
    }

    func testNoOriginOfASpellingAWebViewTakesForAnother() {
        for bad in [
            "http://0x7f.1/", "http://127.1/", "http://010.0.0.1/", "http://2130706433/", "http://192.0.2.256/", "http://192.0.2.1./",
            "https://b\u{fc}cher.example/", "https://a%2eb/", "https://a_b/", "https://[fe80::1%25en0]/", "https://[nope]/",
            "https://x:99999/", "https://x:1a/", "https:// x/", "https://x\\y/", "https://h:0/"
        ] {
            XCTAssertNil(Origins.of(bad), bad)
        }
    }

    func testPlainHttpIsTold() {
        XCTAssertTrue(Origins.plain("http://192.0.2.1/"))
        XCTAssertTrue(Origins.plain("nothing"))
        for plain in ["HTTP://Massimo.Example.invalid/", "http://[fd00::20]:8099/", "https://[bad", "http://", "", "ftp://x/"] {
            XCTAssertTrue(Origins.plain(plain), plain)
        }
        for tls in ["HTTPS://Massimo.Example.invalid/", "https://[fd00::20]:8443/"] {
            XCTAssertFalse(Origins.plain(tls), tls)
        }
        XCTAssertFalse(Origins.plain("https://192.0.2.1/"))
    }

    func testAnAddressWrittenAsANumberIsTold() {
        for number in ["https://2130706433/", "https://0x7f.0.0.0x1/", "https://192.0.2.1./", "https://192.0.2.1/", "https://[fd00::1]/", "nothing", "https://a.1/", "https://192.0.2.1:8099/x/"] {
            XCTAssertTrue(Origins.numbered(number), number)
        }
        for name in ["https://massimo.local/", "https://localhost:1/", "https://1.example.net./"] {
            XCTAssertFalse(Origins.numbered(name), name)
        }
    }

    func testOnlyTheListsCommittedDocumentIsSentEvents() {
        var list = ListDocument()
        XCTAssertFalse(list.committed, "nothing committed yet")
        list.commit(origin: Origins.app)
        XCTAssertTrue(list.committed)
        list.leave()
        XCTAssertFalse(list.committed, "a server's page is loading")
        list.commit(origin: "https://massimo.local")
        XCTAssertFalse(list.committed)
        list.commit(origin: nil)
        XCTAssertFalse(list.committed)
    }
}

/// The announcement as the page's event, as FoundTest.kt's.
final class FoundTests: XCTestCase {
    private func service(_ event: [String: Any]?) -> NSDictionary? {
        (event?["service"] as? [String: Any]).map { $0 as NSDictionary }
    }

    func testTheEventOfTheAnnouncement() {
        let fp = Fingerprint.of(Data("abc".utf8))
        let event = Found.event(
            instance: "box", hosts: ["192.0.2.5"], port: 8099,
            txt: ["name": " Home ", "node": "n", "v": "1.0", "tls": "1", "fp": fp.lowercased()]
        )
        XCTAssertEqual(event?["type"] as? String, "found")
        XCTAssertEqual(
            service(event),
            ["name": "Home", "host": "192.0.2.5", "port": 8099, "node": "n", "version": "1.0", "tls": true, "fp": fp] as NSDictionary
        )
    }

    func testWhatTheAnnouncementLeavesOut() {
        XCTAssertEqual(
            service(Found.event(instance: "box", hosts: ["192.0.2.5"], port: 1, txt: ["tls": "yes", "fp": "abc"])),
            ["name": "box", "host": "192.0.2.5", "port": 1, "node": "", "version": "", "tls": false, "fp": ""] as NSDictionary
        )
        XCTAssertNil(Found.event(instance: "box", hosts: ["192.0.2.5"], port: 0, txt: [:]))
        XCTAssertNil(Found.event(instance: "box", hosts: ["192.0.2.5"], port: 70000, txt: [:]))
        XCTAssertNil(Found.event(instance: "box", hosts: [], port: 1, txt: [:]))
    }

    func testTheAddressToReachItAt() {
        XCTAssertEqual(Found.pick(["127.0.0.1", "fd00::5", "192.0.2.5"]), "192.0.2.5")
        XCTAssertEqual(Found.pick(["fe80::1%en0", "::1", "fd00::5%en0"]), "fd00::5")
        XCTAssertNil(Found.pick(["127.0.0.1", "::1", "fe80::1", "name.local"]))
    }
}

/// A search over the Mac's own mDNS: a service registered here is found,
/// resolved and told. The Android tests' fake of the system has no
/// counterpart: there is no lock to hold and no callback order to keep.
final class DiscoveryTests: XCTestCase {
    func testAnAnnouncedServiceIsFoundAndTheSearchEndsAtItsTime() async throws {
        let name = "massimo-test-" + UUID().uuidString.prefix(8)
        let listener = try NWListener(using: .tcp)
        var record = NWTXTRecord()
        record["node"] = "test-node"
        record["tls"] = "1"
        listener.service = NWListener.Service(name: String(name), type: Discovery.type, txtRecord: record)
        listener.newConnectionHandler = { $0.cancel() }
        listener.start(queue: .global())
        defer { listener.cancel() }
        var found: [[String: Any]] = []
        let start = Date()
        try await Discovery().search(ms: 5000) { found.append($0) }
        XCTAssertGreaterThanOrEqual(Date().timeIntervalSince(start), 4.9)
        let mine = found.compactMap { $0["service"] as? [String: Any] }.filter { $0["name"] as? String == String(name) }
        XCTAssertEqual(mine.count, 1, "told once")
        XCTAssertEqual(mine.first?["node"] as? String, "test-node")
        XCTAssertEqual(mine.first?["tls"] as? Bool, true)
        XCTAssertEqual(mine.first?["port"] as? Int, Int(listener.port?.rawValue ?? 0))
    }

    func testANewSearchEndsTheOneBefore() async throws {
        let discovery = Discovery()
        let running = expectation(description: "the first runs")
        running.assertForOverFulfill = false
        discovery.started = { running.fulfill() }
        let ended = expectation(description: "the first ended")
        Task {
            try await discovery.search(ms: 30_000) { _ in }
            ended.fulfill()
        }
        await fulfillment(of: [running], timeout: 5)
        try await discovery.search(ms: 300) { _ in }
        await fulfillment(of: [ended], timeout: 5)
    }

    // a search nothing else holds still answers at its deadline
    func testASearchLetGoAnswersAtItsDeadline() async {
        let queue = DispatchQueue(label: "massimo.test.discovery")
        let done = expectation(description: "done")
        queue.sync {
            let search = Discovery.Search(queue: queue, found: { _ in }, done: { _ in done.fulfill() })
            search.start(ms: 200)
        }
        await fulfillment(of: [done], timeout: 5)
    }

    func testAFailedBrowserEndsTheSearchWithItsError() {
        let queue = DispatchQueue(label: "massimo.test.discovery")
        var errors: [String?] = []
        queue.sync {
            let search = Discovery.Search(queue: queue, found: { _ in }, done: { errors.append(($0 as? BridgeError)?.key) })
            search.changed(.waiting(.dns(-65570)))
            XCTAssertEqual(errors.count, 0, "waiting goes on")
            search.changed(.failed(.dns(-65537)))
            search.changed(.failed(.dns(-65537)))
        }
        XCTAssertEqual(errors, ["err_internal"])
    }

    func testAServiceIsResolvedOnceItsRecordIsThereOrNearTheEnd() {
        var seen = Discovery.Sightings()
        XCTAssertNil(seen.take("box", record: nil), "the record may follow")
        XCTAssertEqual(seen.take("box", record: ["tls": "1"]), ["tls": "1"])
        XCTAssertNil(seen.take("box", record: ["tls": "1"]), "once")
        XCTAssertNil(seen.take("bare", record: nil))
        seen.late = true
        XCTAssertEqual(seen.take("bare", record: nil), [:])
        XCTAssertNil(seen.take("box", record: nil))
    }
}

/// The taking on of a new node id, as TakeOnTest.kt's, without the sessions and logins.
final class TakeOnTests: XCTestCase {
    func testTakenOnlyWhereNoAddressAnswersAsSavedAndOneAsAsked() async throws {
        let directory = try TestCerts.directory()
        defer { try? FileManager.default.removeItem(at: directory) }
        let store = ServerStore(file: directory.appendingPathComponent("servers.json"))
        let box = try TestCerts.box()
        let s = try store.save(["node": "old", "lan": "https://192.0.2.1/", "remote": "https://a.example.invalid/"])
        store.pinned(id: s.id, ca: box.ca)
        var answers: [String] = []
        var asked: [(urls: [String], pin: Pin?)] = []
        let takeOn = TakeOn(servers: store) { urls, pin in
            asked.append((urls, pin))
            return zip(urls, answers).map { ProbeResult(url: $0, ok: !$1.isEmpty, node: $1) }
        }
        func refused(_ key: String, _ id: String, _ node: String) async {
            do {
                _ = try await takeOn.take(id, node: node)
                XCTFail(key)
            } catch {
                XCTAssertEqual((error as? BridgeError)?.key, key)
            }
        }
        await refused("err_no_server", "nope", "new")
        await refused("err_bad_call", s.id, " ")
        let same = try await takeOn.take(s.id, node: "old")
        XCTAssertEqual(same.node, "old")
        XCTAssertTrue(asked.isEmpty)
        answers = ["new", "old"]
        await refused("err_take_saved", s.id, "new")
        XCTAssertEqual(asked.last?.urls, ["https://192.0.2.1/", "https://a.example.invalid/"])
        XCTAssertEqual(asked.last?.pin?.ca, box.ca)
        answers = ["", "third"]
        await refused("err_take_gone", s.id, "new")
        XCTAssertEqual(store.get(s.id)?.node, "old")
        answers = ["", "new"]
        let taken = try await takeOn.take(s.id, node: "new")
        XCTAssertEqual(taken.node, "new")
        XCTAssertEqual(taken.ca, "", "what belonged to the old node goes with it")
        XCTAssertEqual(store.get(s.id)?.node, "new")
    }

    func testAServerWithoutAPinIsProbedWithoutAndThePinnedCertificateStays() async throws {
        let directory = try TestCerts.directory()
        defer { try? FileManager.default.removeItem(at: directory) }
        let store = ServerStore(file: directory.appendingPathComponent("servers.json"))
        var pins: [Pin?] = []
        let takeOn = TakeOn(servers: store) { urls, pin in
            pins.append(pin)
            return urls.map { ProbeResult(url: $0, ok: true, node: "new") }
        }
        let bare = try store.save(["node": "old", "lan": "http://192.0.2.1/"])
        _ = try await takeOn.take(bare.id, node: "new")
        XCTAssertEqual(pins.last??.fp, "")
        XCTAssertEqual(pins.last??.ca, "")
        let fp = Fingerprint.of(Data([7]))
        let pinned = try store.save(["node": "old-2", "lan": "https://192.0.2.2/"])
        try store.trust(pinned.id, fp: fp)
        try store.trust(pinned.id, fp: fp, follow: "https://away.example.invalid")
        XCTAssertEqual(store.get(pinned.id)?.followed.count, 1)
        let taken = try await takeOn.take(pinned.id, node: "new")
        XCTAssertEqual(taken.fp, fp, "the pinned certificate stays")
        XCTAssertEqual(taken.followed, [:], "the redirect targets go")
        XCTAssertEqual(pins.last??.fp, fp)
    }
}

/// The app's texts are Android's, in each of its languages.
final class TextsTests: XCTestCase {
    func testTheTextsAreAndroidsOwn() throws {
        var root = URL(fileURLWithPath: #filePath)
        for _ in 0..<5 { root.deleteLastPathComponent() }
        let sources = root.appendingPathComponent("app/ios/Sources/MassimoKit/Resources")
        let english = try XCTUnwrap(NSDictionary(contentsOf: sources.appendingPathComponent("en.lproj/Localizable.strings")) as? [String: String])
        for (language, values) in ["en": "values", "de": "values-de", "fr": "values-fr", "it": "values-it", "nl": "values-nl", "pl": "values-pl"] {
            let mine = try XCTUnwrap(
                NSDictionary(contentsOf: sources.appendingPathComponent("\(language).lproj/Localizable.strings")) as? [String: String]
            )
            XCTAssertEqual(Set(mine.keys), Set(english.keys), language)
            let theirs = try AndroidStrings.read(root.appendingPathComponent("app/android/app/src/main/res/\(values)/strings.xml"))
            for (key, text) in mine {
                XCTAssertEqual(text, theirs[key], "\(language) \(key)")
            }
        }
        XCTAssertEqual(Texts.app.get("probe_status", 503).contains("503"), true)
        XCTAssertEqual(Texts.app.get("err_bad_address", "x/").hasSuffix("x/"), true)
    }
}

// AndroidStrings reads a strings.xml's strings in the form of a .strings file's values.
private final class AndroidStrings: NSObject, XMLParserDelegate {
    private var out: [String: String] = [:]
    private var name: String?
    private var text = ""

    static func read(_ url: URL) throws -> [String: String] {
        let reader = AndroidStrings()
        let parser = try XCTUnwrap(XMLParser(contentsOf: url))
        parser.delegate = reader
        XCTAssertTrue(parser.parse())
        return reader.out
    }

    func parser(_ parser: XMLParser, didStartElement element: String, namespaceURI: String?, qualifiedName: String?, attributes: [String: String]) {
        if element == "string" {
            name = attributes["name"]
            text = ""
        }
    }

    func parser(_ parser: XMLParser, foundCharacters string: String) {
        text += string
    }

    func parser(_ parser: XMLParser, didEndElement element: String, namespaceURI: String?, qualifiedName: String?) {
        guard element == "string", let name else { return }
        self.name = nil
        var value = text.trimmingCharacters(in: .whitespacesAndNewlines)
        if value.count > 1 && value.hasPrefix("\"") && value.hasSuffix("\"") { value = String(value.dropFirst().dropLast()) }
        var plain = ""
        var escaped = false
        for c in value {
            if escaped {
                plain.append(c == "n" ? "\n" : c == "t" ? "\t" : c)
                escaped = false
            } else if c == "\\" {
                escaped = true
            } else {
                plain.append(c)
            }
        }
        for (android, apple) in [("s", "@"), ("d", "ld")] {
            plain = plain.replacingOccurrences(of: "%(\\d+\\$)?\(android)", with: "%$1\(apple)", options: .regularExpression)
        }
        out[name] = plain
    }
}
