// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation

/// Texts are the words the adapter gives the page, in the app's language:
/// Android's string resources under their names (Resources/*.lproj, which
/// TextsTests holds to values*/strings.xml).
public struct Texts {
    private let lookup: (String) -> String

    public init(lookup: @escaping (String) -> String) {
        self.lookup = lookup
    }

    /// app are the texts in the language the app runs in.
    public static let app = Texts { Bundle.module.localizedString(forKey: $0, value: nil, table: nil) }

    public func get(_ key: String, _ args: CVarArg...) -> String {
        format(key, args)
    }

    public func format(_ key: String, _ args: [CVarArg]) -> String {
        args.isEmpty ? lookup(key) : String(format: lookup(key), arguments: args)
    }
}

/// BridgeError is a call refused: the text's key and its arguments, and a
/// code where the page acts on it.
public struct BridgeError: Error, Equatable {
    public let key: String
    public let args: [String]
    public let code: String

    public init(_ key: String, _ args: [String] = [], code: String = "") {
        self.key = key
        self.args = args
        self.code = code
    }

    public func words(_ texts: Texts) -> String {
        texts.format(key, args)
    }
}
