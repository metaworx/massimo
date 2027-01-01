// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

#if os(iOS)
import MassimoKit
import os
import WebKit

/// BridgeHandler takes the messages of the page's script (bridge.js), says
/// who sent each by its frame's security origin, and replies with what
/// MassimoKit's Bridge answers. A call of the bridge's lists is logged by
/// its name, never an argument.
final class BridgeHandler: NSObject, WKScriptMessageHandlerWithReply {
    static let name = "massimo"

    private let bridge: Bridge
    private let opened: () -> String?

    init(bridge: Bridge, opened: @escaping () -> String?) {
        self.bridge = bridge
        self.opened = opened
    }

    func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage, replyHandler: @escaping (Any?, String?) -> Void) {
        let origin = message.frameInfo.securityOrigin
        let caller = Origins.caller(
            origin: Origins.of(scheme: origin.protocol, host: origin.host, port: origin.port),
            isMainFrame: message.frameInfo.isMainFrame,
            opened: opened()
        )
        let body = message.body as? String ?? ""
        let bridge = self.bridge
        // the caller is taken as the message comes; the answer is made off the
        // main thread, and handed back on it
        Task.detached {
            let reply = await bridge.reply(to: body, from: caller)
            log.notice("bridge: \(Bridge.logName(of: body), privacy: .public) from \(String(describing: caller), privacy: .public): \(reply.hasPrefix("{\"result\"") ? "answered" : "refused", privacy: .public)")
            DispatchQueue.main.async { replyHandler(reply, nil) }
        }
    }
}
#endif
