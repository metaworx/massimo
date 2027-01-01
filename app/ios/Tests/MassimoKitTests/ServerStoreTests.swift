// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import XCTest

@testable import MassimoKit

/// The store of servers, as ServerStoreTest.kt's.
final class ServerStoreTests: XCTestCase {
    private var directory: URL!
    private var file: URL { directory.appendingPathComponent("servers.json") }
    private let fp = "SHA256:" + Array(repeating: "AB", count: 32).joined(separator: ":")

    override func setUpWithError() throws {
        directory = try TestCerts.directory()
    }

    override func tearDownWithError() throws {
        try FileManager.default.removeItem(at: directory)
    }

    private func store(_ now: String = "2026-01-01T00:00:00Z") -> ServerStore {
        ServerStore(file: file, now: { now })
    }

    private func refused(_ key: String, code: String = "", _ work: () throws -> Void) {
        XCTAssertThrowsError(try work()) {
            XCTAssertEqual(($0 as? BridgeError)?.key, key)
            XCTAssertEqual(($0 as? BridgeError)?.code, code)
        }
    }

    func testSaveAddsInOrderWithAnId() throws {
        let s = store()
        let a = try s.save(["name": "A", "lan": "http://192.0.2.1/"])
        let b = try s.save(["name": "B", "remote": "https://b.example.invalid/"])
        XCTAssertEqual(s.list().map(\.name), ["A", "B"])
        XCTAssertEqual(a.id.count, 24)
        XCTAssertNotEqual(a.id, b.id)
        XCTAssertEqual(a.ask, "start")
        XCTAssertTrue(a.start, "the first opens at start")
        XCTAssertFalse(b.start)
    }

    func testSaveReplacesInPlaceAndKeepsThePin() throws {
        let s = store()
        let a = try s.save(["name": "A", "node": "n", "lan": "https://192.0.2.1/", "ask": "return"])
        _ = try s.save(["name": "B", "lan": "http://192.0.2.2/"])
        try s.trust(a.id, fp: fp)
        let changed = try s.save(["id": a.id, "name": "A2", "node": "n", "lan": "https://192.0.2.9/"])
        XCTAssertEqual(s.list().map(\.name), ["A2", "B"])
        XCTAssertEqual(changed.fp, fp)
        XCTAssertEqual(changed.ask, "return")
        XCTAssertEqual(changed.trustedAt, "2026-01-01T00:00:00Z")
    }

    func testSaveOfAnUnknownIdIsRefused() {
        refused("err_no_server") { try store().save(["id": "nope", "lan": "http://192.0.2.1/"]) }
    }

    func testAddressesAreChecked() throws {
        let s = store()
        refused("err_no_address") { try s.save(["name": "x"]) }
        for bad in [
            "ftp://x/", "http://192.0.2.1", "http://192.0.2.1/x", "http://u@192.0.2.1/", "http://192.0.2.1/?q=1", "http://192.0.2.1/#f",
            "massimo-app://appassets/", "not a url", "http://127.1/", "http://0x7f.1/", "http://010.0.0.1/", "http://2130706433/",
            "http://b\u{fc}cher.example/", "http://a_b/"
        ] {
            refused("err_bad_address") { try s.save(["lan": bad]) }
        }
        XCTAssertEqual(try s.save(["lan": " https://[FD00::20]:8443/x/ "]).lan, "https://[FD00::20]:8443/x/")
    }

    func testAServerWithoutANameIsNamedByItsHost() throws {
        XCTAssertEqual(try store().save(["lan": "http://massimo.local:8099/"]).name, "massimo.local")
        XCTAssertEqual(try store().save(["name": String(repeating: "n", count: 300), "lan": "http://192.0.2.1/"]).name.count, 200)
    }

    func testValuesOfTheWrongTypeAreNone() throws {
        let s = try store().save(["name": 5, "node": true, "lan": "http://192.0.2.1/", "push": "true", "start": 1, "ask": "never"])
        XCTAssertEqual(s.name, "192.0.2.1")
        XCTAssertEqual(s.node, "")
        XCTAssertFalse(s.push)
        XCTAssertEqual(s.ask, "start")
    }

    func testRemoveForgets() throws {
        let s = store()
        let a = try s.save(["lan": "http://192.0.2.1/"])
        try s.remove("nope")
        XCTAssertEqual(s.list().count, 1)
        try s.remove(a.id)
        XCTAssertEqual(s.list().count, 0)
        XCTAssertEqual(store().list().count, 0)
    }

    func testTrustTakesFingerprintsAlone() throws {
        let s = store()
        let a = try s.save(["lan": "https://192.0.2.1/"])
        refused("err_bad_fp") { try s.trust(a.id, fp: "abcd") }
        refused("err_no_server") { try s.trust("nope", fp: fp) }
        try s.trust(a.id, fp: String(repeating: "ab", count: 32))
        XCTAssertEqual(s.get(a.id)?.fp, fp)
    }

    func testTheFileKeepsThemAcrossStarts() throws {
        let s = store()
        let a = try s.save(["name": "A", "node": "n", "lan": "https://192.0.2.1/", "remote": "https://a.example.invalid/", "push": true])
        try s.trust(a.id, fp: fp)
        XCTAssertEqual(store().list(), s.list())
        XCTAssertFalse(FileManager.default.fileExists(atPath: file.path + ".new"))
    }

    func testAFileItCannotReadIsKeptAside() throws {
        try Data("not json".utf8).write(to: file)
        XCTAssertEqual(store().list(), [])
        XCTAssertEqual(try String(contentsOf: URL(fileURLWithPath: file.path + ".bad"), encoding: .utf8), "not json")
    }

    func testAChangeThatCannotBeWrittenIsNotTaken() throws {
        let s = ServerStore(file: directory.appendingPathComponent("no/such/directory.json"))
        XCTAssertThrowsError(try s.save(["lan": "http://192.0.2.1/"]))
        XCTAssertEqual(s.list(), [])
    }

    func testOneServerAtMostOpensAtStart() throws {
        let s = store()
        let a = try s.save(["lan": "http://192.0.2.1/"])
        let b = try s.save(["lan": "http://192.0.2.2/", "start": true])
        XCTAssertEqual(s.list().map(\.start), [false, true])
        _ = try s.save(["id": a.id, "lan": "http://192.0.2.1/", "start": true])
        XCTAssertEqual(s.list().map(\.start), [true, false])
        XCTAssertNotEqual(a.id, b.id)
        // a file with two is read with the first alone
        let two = [["id": "1", "start": true], ["id": "2", "start": true], ["id": "", "start": true]]
        try JSONSerialization.data(withJSONObject: two).write(to: file)
        XCTAssertEqual(store().list().map(\.start), [true, false])
    }

    func testTheCodesAndSessionsOfTheFileAreKeptInTheFileAloneAndDroppedWithTheNode() throws {
        let code = String(repeating: "a", count: 64)
        let old: [[String: Any]] = [[
            "id": "s1", "node": "n", "lan": "https://192.0.2.1/",
            "unrevoked": [["user": "anna", "id": 4, "code": code], ["user": "anna", "id": 5, "taken": true]],
            "unended": [["user": "anna", "id": 6, "created_at": "c", "left_at": "l"]],
            "held": ["user": "anna", "id": 7, "created_at": "c", "code": code, "key_id": 4], "untraded": 4
        ]]
        try JSONSerialization.data(withJSONObject: old).write(to: file)
        let s = store()
        let page = try XCTUnwrap(s.get("s1")).toJson()
        XCTAssertEqual(page["unrevoked"] as? NSArray, [["user": "anna", "id": 4, "pending": true]] as NSArray)
        XCTAssertEqual(page["unended"] as? NSArray, [["user": "anna", "id": 6, "created_at": "c"]] as NSArray)
        XCTAssertNil(page["held"])
        _ = try s.save(["id": "s1", "node": "n", "lan": "https://192.0.2.1/", "name": "x"])
        let kept = try XCTUnwrap(store().get("s1"))
        XCTAssertEqual(kept.unrevoked.map(\.code), [code, ""])
        XCTAssertEqual(kept.held?.keyId, 4)
        XCTAssertEqual(kept.untraded, 4)
        _ = try s.save(["id": "s1", "node": "m", "lan": "https://192.0.2.1/"])
        let moved = try XCTUnwrap(store().get("s1"))
        XCTAssertEqual(moved.unrevoked, [])
        XCTAssertEqual(moved.unended, [])
        XCTAssertNil(moved.held)
        XCTAssertEqual(moved.untraded, 0)
    }

    // A server with a CA: nothing of what the app trusts of it is changed (D39-D).
    func testAServerWithACaKeepsItsNode() throws {
        let box = try TestCerts.box()
        let s = store()
        let a = try s.save(["name": "A", "node": "n", "lan": "https://192.0.2.1/"])
        s.pinned(id: a.id, ca: box.ca)
        refused("err_ca_kept", code: "ca_kept") { try s.save(["id": a.id, "node": "m", "lan": "https://192.0.2.1/"]) }
        refused("err_ca_kept", code: "ca_kept") { try s.save(["node": "n", "lan": "https://192.0.2.2/"]) }
        refused("err_ca_kept", code: "ca_kept") { try s.trust(a.id, fp: fp) }
        XCTAssertEqual(try s.save(["id": a.id, "node": "m", "lan": "https://192.0.2.1/"], takingOn: true).ca, "")
        XCTAssertNil(try XCTUnwrap(s.get(a.id)).toJson()["ca"], "the key is no page field")
    }

    func testThePageSeesTheCaByItsFingerprint() throws {
        let box = try TestCerts.box()
        let s = store()
        let a = try s.save(["node": "n", "lan": "https://192.0.2.1/"])
        s.pinned(id: a.id, ca: box.ca)
        let json = try XCTUnwrap(s.get(a.id)).toJson()
        XCTAssertEqual(json["ca_fingerprint"] as? String, CaTrust.fingerprintOf(box.ca))
        XCTAssertNil(json["ca_learned"])
        XCTAssertEqual(store().get(a.id)?.ca, box.ca)
    }

    func testWhatIsLearntIsKeptForItsNodeAndAddress() throws {
        let box = try TestCerts.box()
        let s = store()
        let a = try s.save(["node": "n", "remote": "https://a.example.invalid/"])
        XCTAssertFalse(s.learned(id: a.id, node: "m", base: a.remote, ca: box.ca))
        XCTAssertFalse(s.learned(id: a.id, node: "n", base: "https://b.example.invalid/", ca: box.ca))
        XCTAssertTrue(s.learned(id: a.id, node: "n", base: a.remote, ca: box.ca))
        XCTAssertFalse(s.learned(id: a.id, node: "n", base: a.remote, ca: try TestCerts.box().ca))
        XCTAssertEqual(store().get(a.id)?.learnedCa, box.ca)
        XCTAssertEqual(try XCTUnwrap(s.get(a.id)).toJson()["ca_learned"] as? Bool, true)
        s.answeredCert(id: a.id, origin: "https://a.example.invalid")
        XCTAssertEqual(store().get(a.id)?.certAt, ["https://a.example.invalid"])
    }

    func testARedirectMovesTheAddressForTheRunAndForGood() throws {
        let s = store()
        let a = try s.save(["node": "n", "remote": "https://a.example.invalid/"])
        s.moved(id: a.id, from: "https://other.example.invalid/", to: "https://d.example.invalid/", permanent: true)
        s.moved(id: a.id, from: a.remote, to: "https://b.example.invalid/", permanent: false)
        XCTAssertEqual(s.get(a.id)?.moved, ["https://b.example.invalid/"])
        XCTAssertEqual(s.get(a.id)?.remote, a.remote)
        XCTAssertEqual(store().get(a.id)?.moved, [], "the run's alone")
        s.moved(id: a.id, from: a.remote, to: "https://c.example.invalid/", permanent: true)
        XCTAssertEqual(store().get(a.id)?.remote, "https://c.example.invalid/")
    }

    func testAnAnnouncedAddressTakesNoOtherServersPlace() throws {
        let kept: [[String: Any]] = [
            ["id": "a", "node": "na", "remote": "https://a.example.invalid/", "home": ["https://192.0.2.20:62910/", "https://b.example.invalid/", "https://192.0.2.10:62910/"]],
            ["id": "b", "node": "nb", "lan": "https://192.0.2.20:62910/", "remote": "https://b.example.invalid/"]
        ]
        try JSONSerialization.data(withJSONObject: kept).write(to: file)
        let s = store()
        XCTAssertEqual(s.get("a")?.home, ["https://192.0.2.10:62910/"])
        XCTAssertEqual(s.get("a")?.has("https://192.0.2.20:62910/"), false)
        XCTAssertEqual(s.list().first?.home, ["https://192.0.2.10:62910/"])
        // nor one that a server saved later has
        _ = try s.save(["node": "nc", "lan": "https://192.0.2.10:62910/"])
        XCTAssertEqual(s.get("a")?.home, [])
    }

    func testASaveKeepsWhatBelongsToTheNode() throws {
        let kept: [[String: Any]] = [[
            "id": "a", "node": "n", "remote": "https://a.example.invalid/", "home": ["https://192.0.2.10/"],
            "home_proxy": ["https://192.0.2.11/"], "declined_remote": ["https://no.example.invalid"], "home_nets": ["net"]
        ]]
        try JSONSerialization.data(withJSONObject: kept).write(to: file)
        _ = try store().save(["id": "a", "node": "n", "remote": "https://a.example.invalid/", "name": "x"])
        let now = try XCTUnwrap(store().get("a"))
        XCTAssertEqual(now.home, ["https://192.0.2.10/"])
        XCTAssertEqual(now.homeProxy, ["https://192.0.2.11/"])
        XCTAssertEqual(now.declined, ["https://no.example.invalid"])
        XCTAssertEqual(now.homeNets, ["net"])
        _ = try store().save(["id": "a", "node": "m", "remote": "https://a.example.invalid/"])
        let moved = try XCTUnwrap(store().get("a"))
        XCTAssertEqual([moved.home, moved.homeProxy, Array(moved.declined), moved.homeNets], [[], [], [], []])
    }

    func testTrustNotesWhen() throws {
        let a = try store().save(["lan": "https://192.0.2.1/", "trusted_at": "never"])
        XCTAssertEqual(a.trustedAt, "")
        try store("2026-11-20T12:00:00Z").trust(a.id, fp: fp)
        XCTAssertEqual(store().get(a.id)?.trustedAt, "2026-11-20T12:00:00Z")
        try store("2026-11-21T08:30:00Z").trust(a.id, fp: Fingerprint.of(Data([2])))
        XCTAssertEqual(store().get(a.id)?.trustedAt, "2026-11-21T08:30:00Z", "a second trust, a new time")
        _ = try store().save(["id": a.id, "lan": "https://192.0.2.1/", "trusted_at": "never"])
        XCTAssertEqual(store().get(a.id)?.trustedAt, "2026-11-21T08:30:00Z", "the page's is ignored")
        XCTAssertNotNil(ServerStore.nowUtc().range(of: #"^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$"#, options: .regularExpression))
    }

    func testASaveWithoutStartTurnsItOff() throws {
        let s = store()
        let a = try s.save(["lan": "http://192.0.2.1/"])
        XCTAssertTrue(a.start)
        _ = try s.save(["id": a.id, "lan": "http://192.0.2.1/"])
        XCTAssertEqual(s.list().map(\.start), [false])
        XCTAssertEqual(store().list().map(\.start), [false])
    }

    // a server with a CA, confirmed or learned, takes no trust and no other node; an edit keeps the CA (D39-D)
    func testAServerWithACaTakesNoTrustAndNoOtherNodeConfirmedOrLearned() throws {
        let box = try TestCerts.box()
        let other = try TestCerts.box("deadbeef")
        let two = Fingerprint.of(Data([2]))
        let at = "https://home.example.invalid/"
        for confirmed in [true, false] {
            let file = directory.appendingPathComponent("kept-\(confirmed).json")
            let s = ServerStore(file: file)
            let id = try s.save(["node": "n", "remote": at]).id
            if confirmed {
                try s.trust(id, fp: fp)
                s.pinned(id: id, ca: box.ca)
            } else {
                XCTAssertTrue(s.learned(id: id, node: "n", base: at, ca: box.ca))
            }
            let before = try XCTUnwrap(s.get(id))
            refused("err_ca_kept", code: "ca_kept") { try s.trust(id, fp: two) }
            refused("err_ca_kept", code: "ca_kept") { try s.trust(id, fp: two, ca: other.ca) }
            refused("err_ca_kept", code: "ca_kept") { try s.trust(id, fp: two, follow: "https://to.example.invalid") }
            refused("err_ca_kept", code: "ca_kept") { try s.trust(id, fp: two, added: true) }
            refused("err_ca_kept", code: "ca_kept") { try s.save(["id": id, "node": "anew", "remote": at]) }
            refused("err_ca_kept", code: "ca_kept") { try s.save(["id": id, "node": "", "remote": at]) }
            refused("err_ca_kept", code: "ca_kept") { try s.save(["node": "n", "remote": "https://second.example.invalid/"]) }
            XCTAssertEqual(s.get(id), before)
            XCTAssertEqual(ServerStore(file: file).get(id), before)
            let edited = try s.save(["id": id, "name": "Ours", "node": "n", "remote": at])
            XCTAssertEqual([edited.ca, edited.learnedCa, edited.fp], [before.ca, before.learnedCa, before.fp])
            try s.remove(id)
            XCTAssertEqual(try s.save(["node": "n", "remote": at]).node, "n", "the removed record is gone")
        }
    }

    func testAStoreTakesALearnedCaOnlyWhereNothingIsPinned() throws {
        let box = try TestCerts.box()
        let other = try TestCerts.box("deadbeef")
        let s = store()
        func url(_ name: String) -> String { "https://\(name).example.invalid/" }
        func saved(_ name: String) throws -> String { try s.save(["node": "n-" + name, "remote": url(name)]).id }
        func takes(_ id: String, _ name: String, _ ca: String) -> Bool { s.learned(id: id, node: "n-" + name, base: url(name), ca: ca) }
        let bare = try saved("bare")
        XCTAssertTrue(takes(bare, "bare", box.ca))
        XCTAssertTrue(takes(bare, "bare", box.ca), "learned at another address too")
        XCTAssertFalse(takes(bare, "bare", other.ca))
        let pinned = try saved("pinned")
        try s.trust(pinned, fp: fp)
        XCTAssertFalse(takes(pinned, "pinned", box.ca))
        let followed = try saved("followed")
        try s.trust(followed, fp: fp, follow: "https://to.example.invalid")
        XCTAssertFalse(takes(followed, "followed", box.ca))
        XCTAssertFalse(s.learned(id: "gone", node: "", base: "", ca: box.ca))
        let handed = try saved("handed")
        XCTAssertTrue(takes(handed, "handed", box.ca))
        s.pinned(id: handed, ca: other.ca)
        XCTAssertEqual([s.get(handed)?.ca, s.get(handed)?.learnedCa], [other.ca, ""])
        s.moved(id: bare, from: url("bare"), to: "https://moved.example.invalid/", permanent: false)
        XCTAssertEqual(s.get(bare)?.pin.saved, [url("bare")], "a redirect's target is none of those saved")
    }

    func testTheStoreKeepsWhatWasLearntAcrossAStart() throws {
        let box = try TestCerts.box()
        let other = try TestCerts.box("deadbeef")
        let s = store()
        let a = try s.save(["node": "n", "remote": "https://old.example.invalid/"])
        try s.trust(a.id, fp: fp)
        s.pinned(id: a.id, ca: box.ca)
        s.pinned(id: a.id, ca: other.ca)
        XCTAssertEqual(store().get(a.id)?.ca, box.ca, "a CA once pinned is not replaced by the hand-over")
        s.newKey(id: a.id, ca: other.ca)
        XCTAssertEqual(store().get(a.id)?.newKey, true)
        XCTAssertEqual(store().get(a.id)?.ca, other.ca)
        s.moved(id: a.id, from: "https://old.example.invalid/", to: "https://now.example.invalid/", permanent: false)
        XCTAssertEqual(s.get(a.id)?.has("https://now.example.invalid/"), true)
        XCTAssertEqual(store().get(a.id)?.has("https://now.example.invalid/"), false)
        s.moved(id: a.id, from: "https://old.example.invalid/", to: "https://new.example.invalid/", permanent: true)
        XCTAssertEqual(store().get(a.id)?.remote, "https://new.example.invalid/")
        let plain = try s.save(["node": "p", "remote": "https://plain.example.invalid/"]).id
        try s.trust(plain, fp: fp)
        try s.trust(plain, fp: Fingerprint.of(Data([3])), follow: "https://moved.example.invalid")
        XCTAssertEqual(store().get(plain)?.fp, fp)
        XCTAssertEqual(store().get(plain)?.followed, ["https://moved.example.invalid": Fingerprint.of(Data([3]))])
    }

    func testWhatTheAppKnowsOfAnOrigin() throws {
        let box = try TestCerts.box()
        let s = store()
        let a = try s.save(["node": "n", "lan": "https://Massimo.local:443/"])
        try s.trust(a.id, fp: fp)
        let origin = "https://massimo.local"
        XCTAssertEqual(s.trustState(origin: "https://192.0.2.9"), .unknown)
        XCTAssertEqual(s.trustState(origin: origin), .noCa(s.get(a.id)!.pin))
        s.pinned(id: a.id, ca: box.ca)
        XCTAssertEqual(s.trustState(origin: origin), .caConfirmed(s.get(a.id)!.pin))
        // another server at the same address has its own record, by its id
        let second = try s.save(["node": "other", "lan": "https://massimo.local/"])
        XCTAssertEqual(s.trustState(server: second.id), .noCa(s.get(second.id)!.pin))
        XCTAssertEqual(s.trustState(server: a.id), .caConfirmed(s.get(a.id)!.pin))
        let b = try s.save(["node": "m", "remote": "https://b.example.invalid/"])
        XCTAssertTrue(s.learned(id: b.id, node: "m", base: b.remote, ca: box.ca))
        XCTAssertEqual(s.trustState(origin: "https://b.example.invalid"), .caLearned(s.get(b.id)!.pin))
    }

    func testTheDirectoryIsKeptOutOfBackups() throws {
        let dir = AppFiles.directory(in: directory)
        XCTAssertEqual(dir.lastPathComponent, "massimo")
        XCTAssertEqual(try URL(fileURLWithPath: dir.path).resourceValues(forKeys: [.isExcludedFromBackupKey]).isExcludedFromBackup, true)
    }
}
