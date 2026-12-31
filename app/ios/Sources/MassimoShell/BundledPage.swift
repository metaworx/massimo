// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

#if os(iOS)
import MassimoKit
import WebKit

/// BundledPage serves the shell's own origin from the app's files
/// (BundledUI); nothing of it goes to the network. A load is answered at
/// once, on the main thread, so that there is none to stop.
final class BundledPage: NSObject, WKURLSchemeHandler {
    private let root: URL

    init(root: URL) {
        self.root = root
    }

    func webView(_ webView: WKWebView, start task: WKURLSchemeTask) {
        guard let url = task.request.url else {
            task.didFailWithError(URLError(.badURL))
            return
        }
        var status = 404
        var headers: [String: String] = [:]
        var body = Data()
        switch BundledUI.answer(method: task.request.httpMethod ?? "GET", url: url, root: root) {
        case .file(let file, let type):
            if let data = try? Data(contentsOf: file) {
                status = 200
                headers["Content-Type"] = type
                body = data
            }
        case .notAllowed:
            status = 405
            headers["Allow"] = "GET"
        case .notFound:
            break
        }
        headers["Content-Length"] = String(body.count)
        task.didReceive(HTTPURLResponse(url: url, statusCode: status, httpVersion: "HTTP/1.1", headerFields: headers)!)
        task.didReceive(body)
        task.didFinish()
    }

    func webView(_ webView: WKWebView, stop task: WKURLSchemeTask) {}
}
#endif
