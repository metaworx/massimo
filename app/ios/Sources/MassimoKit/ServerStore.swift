// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation

/// ServerStore is what the shell asks of the servers the app keeps. The app
/// keeps none yet: the store of ServerStore.kt's records takes this seam's
/// place (AP IosApp v1.0, Block 2).
public protocol ServerStore {
    /// list is the servers as `servers()` answers them, in their order.
    func list() -> [[String: Any]]

    /// caKey is the CA key (SubjectPublicKeyInfo, base64) of the server whose
    /// page has `origin`, nil where no server with a CA is known there.
    func caKey(origin: String) -> String?
}

/// NoServers is the store of an app that keeps no server.
public struct NoServers: ServerStore {
    public init() {}
    public func list() -> [[String: Any]] { [] }
    public func caKey(origin: String) -> String? { nil }
}
