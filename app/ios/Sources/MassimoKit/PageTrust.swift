// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation

/// PageTrust is what the web view does with a server's certificate, at every
/// authentication challenge, as MainActivity.onReceivedSslError on Android,
/// which the WebView asks of an untrusted certificate alone: iOS asks the app
/// at every new connection, whatever the system thinks of the certificate, so
/// that a server with a CA is judged by its CA alone. That a certificate was
/// refused is remembered by origin, for the page's message. It is used on the
/// main thread.
public final class PageTrust {
    public enum Verdict: Equatable {
        /// accept is a certificate of the server's CA.
        case accept
        /// refuse rejects the protection space: cancelling the challenge
        /// instead leaves an EventSource without an error event.
        case refuse(Refusal)
        /// system leaves a server without a CA to the system's authorities.
        case system
    }

    private let store: ServerStore
    private var refused: [String: Refusal] = [:]

    public init(store: ServerStore) {
        self.store = store
    }

    /// judge judges the leaf certificate `der` that `origin` showed at `at`.
    public func judge(origin: String, leaf der: Data, at: Date) -> Verdict {
        guard let ca = store.caKey(origin: origin) else { return .system }
        if let why = CaTrust.judge(der, ca: ca, at: at) {
            refused[origin] = why
            return .refuse(why)
        }
        refused[origin] = nil
        return .accept
    }

    /// refusal is why the certificate last shown at `origin` was refused, nil where it was not.
    public func refusal(origin: String) -> Refusal? {
        refused[origin]
    }
}
