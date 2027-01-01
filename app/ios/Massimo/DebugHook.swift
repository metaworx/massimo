// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

#if DEBUG
import MassimoKit
import MassimoShell
import os
import WebKit

/// DebugHook lets a Debug build be checked by hand in the Simulator
/// (app/README.md, "The iOS app"): the launch arguments `-massimoOpen <url>`
/// loads a server's page in place of the list, `-massimoCA <key>` gives the CA
/// key of the server there. A page opened so is judged by that key, or by the
/// system's authorities where none is given, and never by the servers kept:
/// it names no server's id. `-massimoCheck` logs whether the bridge answered
/// each loaded page's calls, and `-massimoScript <base64>` runs the body of an
/// async function on each loaded page and logs what it returns. A Release
/// build holds none of this.
enum DebugHook {
    private static let log = Logger(subsystem: "ch.metaworx.massimo", category: "check")

    private struct OneServer: PinSource {
        let origin: String?
        let key: String?

        func trustState(origin: String) -> TrustState {
            guard origin == self.origin, let key else { return .unknown }
            return .caConfirmed(Pin(ca: key))
        }

        func trustState(server id: String) -> TrustState { .unknown }
    }

    private static func argument(_ name: String) -> String? {
        let all = ProcessInfo.processInfo.arguments
        guard let i = all.firstIndex(of: name), i + 1 < all.count else { return nil }
        return all[i + 1]
    }

    static func shell(version: String) -> ShellViewController {
        let address = argument("-massimoOpen")
        let pins = address.map { OneServer(origin: Origins.of($0), key: argument("-massimoCA")) }
        let shell = ShellViewController(version: version, pins: pins)
        shell.openAtStart = address.flatMap(URL.init(string:))
        let check = ProcessInfo.processInfo.arguments.contains("-massimoCheck")
        let script = argument("-massimoScript").flatMap { Data(base64Encoded: $0) }.map { String(decoding: $0, as: UTF8.self) }
        if check || script != nil {
            shell.loaded = { web in
                if check { run(checks, on: web) }
                if let script { run(script, on: web) }
            }
        }
        return shell
    }

    // checks calls the bridge from the loaded page, as its own scripts do.
    private static let checks = """
        const b = window.massimo;
        const out = { origin: location.origin, secure: isSecureContext, title: document.title, version: b ? b.version : null };
        // whether a call answered, or its error's code; never what it answered, which of token() is a session
        const say = (p) => p.then(() => ({ answered: true }), (e) => ({ answered: false, code: e.code || null }));
        if (b && b.about) {
          out.about = await say(b.about());
          out.servers = await say(b.servers());
          out.notBuilt = await say(b.readLink(""));
          out.exit = typeof b.exit;
        }
        if (b && b.token) out.token = await say(b.token());
        return JSON.stringify(out);
        """

    private static func run(_ script: String, on web: WKWebView) {
        web.callAsyncJavaScript(script, arguments: [:], in: nil, in: .page) { result in
            switch result {
            case .success(let value): log.notice("check: \(String(describing: value), privacy: .public)")
            case .failure(let error): log.notice("check failed: \(String(describing: error), privacy: .public)")
            }
        }
    }
}
#endif
