// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Network

/// NetworkWatch tells of each change of the phone's network (NWPathMonitor),
/// for the page's `network` event.
public final class NetworkWatch {
    private let monitor = NWPathMonitor()
    private let queue = DispatchQueue(label: "ch.metaworx.massimo.network")
    private var first = true // the queue's alone

    public init() {}

    /// start calls `changed` on the watch's own queue.
    public func start(_ changed: @escaping () -> Void) {
        monitor.pathUpdateHandler = { [weak self] _ in
            guard let self else { return }
            // the first is the network as it is, which is no change
            if self.first {
                self.first = false
                return
            }
            changed()
        }
        monitor.start(queue: queue)
    }

    deinit {
        monitor.cancel()
    }
}
