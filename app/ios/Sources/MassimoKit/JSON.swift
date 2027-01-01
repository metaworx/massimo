// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import CoreFoundation
import Foundation

/// JSON reads values of a parsed object as Android's org.json is read in this
/// app: a string is a string alone, a boolean is `true` or `false` alone.
enum JSON {
    static func str(_ o: [String: Any], _ key: String) -> String {
        o[key] as? String ?? ""
    }

    static func flag(_ value: Any?) -> Bool {
        guard let n = value as? NSNumber, CFGetTypeID(n) == CFBooleanGetTypeID() else { return false }
        return n.boolValue
    }

    static func int(_ value: Any?) -> Int64 {
        if let n = value as? NSNumber { return n.int64Value }
        return (value as? String).flatMap { Int64($0) } ?? 0
    }

    static func object(_ data: Data) -> [String: Any]? {
        (try? JSONSerialization.jsonObject(with: data)) as? [String: Any]
    }
}

/// AppFiles are the app's own files, in Application Support, never in a backup.
public enum AppFiles {
    /// directory is `massimo` in the app's Application Support, made where it
    /// is not there and excluded from backups, as the Android app backs up
    /// nothing.
    public static func directory(in base: URL? = nil) -> URL {
        let root = base ?? FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
        var dir = root.appendingPathComponent("massimo", isDirectory: true)
        try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        var values = URLResourceValues()
        values.isExcludedFromBackup = true
        try? dir.setResourceValues(values)
        return dir
    }

    /// replace writes `data` to `file` whole or not at all: a new file beside it, then renamed over it.
    static func replace(_ file: URL, with data: Data) throws {
        let tmp = URL(fileURLWithPath: file.path + ".new")
        try data.write(to: tmp)
        if rename(tmp.path, file.path) != 0 { throw POSIXError(POSIXErrorCode(rawValue: errno) ?? .EIO) }
    }
}
