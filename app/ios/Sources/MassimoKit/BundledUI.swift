// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation

/// BundledUI is what the shell serves on its own origin: the files of the
/// app's `ui/`, which the build copies from internal/server/ui
/// (tools/app-ios/bundle-ui.sh), as WebViewAssetLoader serves them on
/// Android.
public enum BundledUI {
    public enum Answer: Equatable {
        case file(URL, type: String)
        case notAllowed
        case notFound
    }

    private static let types = [
        "html": "text/html; charset=utf-8", "js": "text/javascript; charset=utf-8", "css": "text/css; charset=utf-8",
        "json": "application/json; charset=utf-8", "webmanifest": "application/manifest+json", "txt": "text/plain; charset=utf-8",
        "svg": "image/svg+xml", "png": "image/png", "ico": "image/x-icon", "wasm": "application/wasm"
    ]

    /// answer is what a request of `method` for `url` gets from the files
    /// under `root`, the directory that holds `ui/`. A GET alone is served:
    /// a form a page posts would keep its fragment (AP MobileApp, D73-A).
    /// Nothing outside `ui/` is.
    public static func answer(method: String, url: URL, root: URL) -> Answer {
        if method != "GET" { return .notAllowed }
        guard let parts = URLComponents(url: url, resolvingAgainstBaseURL: false),
              parts.scheme == Origins.appScheme, parts.host == Origins.appHost
        else { return .notFound }
        // the path decoded once, so that an encoded dot or slash is judged as it is opened
        let segments = parts.path.split(separator: "/", omittingEmptySubsequences: false).map(String.init)
        guard segments.count >= 3, segments[0] == "", segments[1] == "ui",
              !segments.dropFirst(2).contains(where: { $0.isEmpty || $0.hasPrefix(".") || $0.contains("\\") })
        else { return .notFound }
        let file = segments.dropFirst().reduce(root) { $0.appendingPathComponent($1) }
        var isDirectory: ObjCBool = false
        guard FileManager.default.fileExists(atPath: file.path, isDirectory: &isDirectory), !isDirectory.boolValue else { return .notFound }
        return .file(file, type: types[file.pathExtension.lowercased()] ?? "application/octet-stream")
    }
}
