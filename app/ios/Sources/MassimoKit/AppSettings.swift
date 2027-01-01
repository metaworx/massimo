// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation

/// AppSettings are the app's own settings, as AppSettings.kt's: the
/// appearance, `system`, `light` or `dark`.
public final class AppSettings {
    private static let appearances = ["system", "light", "dark"]

    private let file: URL
    private let lock = NSLock()

    public init(file: URL) {
        self.file = file
    }

    /// appearance is the one kept, `system` for none or an unreadable file.
    public var appearance: String {
        lock.lock()
        defer { lock.unlock() }
        guard let data = try? Data(contentsOf: file), let o = JSON.object(data),
              let a = o["appearance"] as? String, Self.appearances.contains(a)
        else { return "system" }
        return a
    }

    public func json() -> [String: Any] {
        ["appearance": appearance]
    }

    /// save keeps what `input` names, and gives the settings as they are then.
    @discardableResult
    public func save(_ input: [String: Any]) throws -> [String: Any] {
        var next = appearance
        if let given = input["appearance"] {
            guard let a = given as? String, Self.appearances.contains(a) else { throw BridgeError("err_bad_call") }
            next = a
        }
        lock.lock()
        defer { lock.unlock() }
        let out = ["appearance": next]
        try AppFiles.replace(file, with: JSONSerialization.data(withJSONObject: out))
        return out
    }
}
