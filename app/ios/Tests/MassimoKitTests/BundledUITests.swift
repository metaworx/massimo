// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import XCTest

@testable import MassimoKit

/// What the shell's own origin serves.
final class BundledUITests: XCTestCase {
    private var top: URL!
    private var root: URL!

    override func setUpWithError() throws {
        top = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        root = top.appendingPathComponent("app")
        try FileManager.default.createDirectory(at: root.appendingPathComponent("ui/i18n"), withIntermediateDirectories: true)
        for name in ["ui/connect.html", "ui/i18n/en.json", "ui/.hidden", "secret"] {
            try Data("x".utf8).write(to: root.appendingPathComponent(name))
        }
        try Data("x".utf8).write(to: top.appendingPathComponent("outside"))
    }

    override func tearDownWithError() throws {
        try FileManager.default.removeItem(at: top)
    }

    private func answer(_ url: String, method: String = "GET") -> BundledUI.Answer {
        BundledUI.answer(method: method, url: URL(string: url)!, root: root)
    }

    func testTheUisFiles() {
        XCTAssertEqual(answer(Origins.connectURL + "?v=1#x"), .file(root.appendingPathComponent("ui/connect.html"), type: "text/html; charset=utf-8"))
        XCTAssertEqual(answer(Origins.app + "/ui/i18n/en.json"), .file(root.appendingPathComponent("ui/i18n/en.json"), type: "application/json; charset=utf-8"))
    }

    func testAGetAlone() {
        XCTAssertEqual(answer(Origins.connectURL, method: "POST"), .notAllowed)
    }

    func testNothingElse() {
        for path in ["/secret", "/ui/../secret", "/ui/%2e%2e/secret", "/ui/..%2F..%2Foutside", "/ui/.hidden", "/ui/i18n", "/ui/", "/ui//connect.html", "/ui/none.js"] {
            XCTAssertEqual(answer(Origins.app + path), .notFound, path)
        }
        XCTAssertEqual(answer("massimo-app://elsewhere/ui/connect.html"), .notFound)
        XCTAssertEqual(answer("https://appassets/ui/connect.html"), .notFound)
    }
}
