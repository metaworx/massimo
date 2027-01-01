// swift-tools-version: 5.9
// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The iOS app's code (app/README.md, "The iOS app"). MassimoKit is what
// needs no web view: the trust, the origins, the bridge's messages, the
// bundled page's files; `swift test` runs its tests on the Mac itself.
// MassimoShell is the adapter with the web view, for iOS alone. No
// dependency from outside: Apple's frameworks only.

import PackageDescription

let package = Package(
    name: "MassimoApp",
    defaultLocalization: "en",
    platforms: [.iOS(.v15), .macOS(.v12)],
    products: [
        .library(name: "MassimoShell", targets: ["MassimoShell"])
    ],
    targets: [
        .target(name: "MassimoKit", resources: [.copy("bridge.js"), .process("Resources")]),
        .target(name: "MassimoShell", dependencies: ["MassimoKit"]),
        .testTarget(name: "MassimoKitTests", dependencies: ["MassimoKit"])
    ]
)
