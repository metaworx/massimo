// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation

/// TakeOn is the taking on of a saved server's new node id, as TakeOn.kt's:
/// the app probes itself and takes the id only where no address answers as
/// the saved server and one answers with it. The app holds no login and no
/// session yet; both are to be forgotten here.
public struct TakeOn {
    private let servers: ServerStore
    private let probe: ([String], Pin?) async -> [ProbeResult]

    public init(servers: ServerStore, probe: @escaping ([String], Pin?) async -> [ProbeResult]) {
        self.servers = servers
        self.probe = probe
    }

    public func take(_ id: String, node: String) async throws -> Server {
        guard let s = servers.get(id) else { throw BridgeError("err_no_server") }
        let want = node.trimmingCharacters(in: .whitespacesAndNewlines)
        if want.isEmpty { throw BridgeError("err_bad_call") }
        if want == s.node { return s }
        let results = await probe([s.lan, s.remote].filter { !$0.isEmpty }, s.pin)
        if results.contains(where: { $0.ok && (s.node.isEmpty || $0.node == s.node) }) { throw BridgeError("err_take_saved") }
        if !results.contains(where: { $0.ok && $0.node == want }) { throw BridgeError("err_take_gone") }
        var input = s.toJson()
        input["node"] = want
        return try servers.save(input, takingOn: true)
    }
}
