// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

#if os(iOS)
import MassimoKit
import os
import UIKit
import WebKit

let log = Logger(subsystem: "ch.metaworx.massimo", category: "shell")

/// ShellViewController is the app's one web view, MainActivity's on Android:
/// the bundled connect page at the shell's own origin, or the page of the
/// server opened, at its address; the bridge injected at a document's start;
/// the server's certificate judged at every challenge (PageTrust).
public final class ShellViewController: UIViewController, WKNavigationDelegate {
    private let bridge: Bridge
    private let trust: PageTrust
    private var web: WKWebView!
    private var opened: String? // the origin of the server opened, nil for none
    private var shown = false // whether a page of it has committed

    /// openAtStart, where set, is the server's address loaded in place of the list.
    public var openAtStart: URL?

    /// loaded, where set, is told of each page that finished loading.
    public var loaded: ((WKWebView) -> Void)?

    public init(store: ServerStore, version: String) {
        bridge = Bridge(store: store, version: version)
        trust = PageTrust(store: store)
        super.init(nibName: nil, bundle: nil)
    }

    required init?(coder: NSCoder) {
        fatalError("no storyboard")
    }

    public override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = UIColor { traits in
            // the page's ground, --bg of ui/style.css, as Android's R.color.background
            traits.userInterfaceStyle == .dark
                ? UIColor(red: 0x15 / 255, green: 0x15 / 255, blue: 0x14 / 255, alpha: 1)
                : UIColor(red: 0xF6 / 255, green: 0xF6 / 255, blue: 0xF4 / 255, alpha: 1)
        }
        let configuration = WKWebViewConfiguration()
        configuration.setURLSchemeHandler(BundledPage(root: Bundle.main.resourceURL!), forURLScheme: Origins.appScheme)
        configuration.userContentController.addScriptMessageHandler(
            BridgeHandler(bridge: bridge, opened: { [weak self] in self?.opened }),
            contentWorld: .page,
            name: BridgeHandler.name
        )
        web = WKWebView(frame: .zero, configuration: configuration)
        web.navigationDelegate = self
        web.isOpaque = false
        web.backgroundColor = .clear
        web.translatesAutoresizingMaskIntoConstraints = false
        view.addSubview(web)
        NSLayoutConstraint.activate([
            web.topAnchor.constraint(equalTo: view.safeAreaLayoutGuide.topAnchor),
            web.bottomAnchor.constraint(equalTo: view.safeAreaLayoutGuide.bottomAnchor),
            web.leadingAnchor.constraint(equalTo: view.safeAreaLayoutGuide.leadingAnchor),
            web.trailingAnchor.constraint(equalTo: view.safeAreaLayoutGuide.trailingAnchor)
        ])
        if let url = openAtStart {
            openServer(url)
        } else {
            showList()
        }
    }

    // inject replaces the user script with the one for the server opened.
    private func inject() {
        let content = web.configuration.userContentController
        content.removeAllUserScripts()
        content.addUserScript(WKUserScript(source: Bridge.script(opened: opened), injectionTime: .atDocumentStart, forMainFrameOnly: true))
    }

    private func showList() {
        opened = nil
        shown = false
        inject()
        web.load(URLRequest(url: URL(string: Origins.connectURL)!))
    }

    private func openServer(_ url: URL) {
        guard let origin = Origins.of(url.absoluteString), origin != Origins.app else { return }
        opened = origin
        shown = false
        inject()
        web.load(URLRequest(url: url))
    }

    // Where a navigation goes is Origins.navigation's to say; a new window
    // (no target frame) counts as the main frame's.
    public func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction, decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        guard let url = action.request.url else {
            decisionHandler(.cancel)
            return
        }
        let navigation = Origins.navigation(
            to: url.absoluteString,
            isMainFrame: action.targetFrame?.isMainFrame != false,
            isLink: action.navigationType == .linkActivated,
            opened: opened
        )
        switch navigation {
        case .allow:
            decisionHandler(.allow)
        case .load(let address):
            decisionHandler(.cancel)
            if let plain = URL(string: address) { webView.load(URLRequest(url: plain)) }
        case .external:
            UIApplication.shared.open(url)
            decisionHandler(.cancel)
        case .drop:
            decisionHandler(.cancel)
        }
    }

    // A committed list has left the server: its page is no longer the
    // bridge's, however the web view got back.
    public func webView(_ webView: WKWebView, didCommit navigation: WKNavigation!) {
        let origin = Origins.of(webView.url?.absoluteString ?? "")
        if origin == Origins.app {
            if opened != nil {
                opened = nil
                inject()
            }
            shown = false
        } else if origin != nil && origin == opened {
            shown = true
        }
    }

    // The page's process has gone, and the page with it: the list, as
    // Android's onRenderProcessGone does its part.
    public func webViewWebContentProcessDidTerminate(_ webView: WKWebView) {
        log.notice("page: its process ended")
        showList()
    }

    public func webView(_ webView: WKWebView, didReceive challenge: URLAuthenticationChallenge, completionHandler: @escaping (URLSession.AuthChallengeDisposition, URLCredential?) -> Void) {
        let space = challenge.protectionSpace
        guard space.authenticationMethod == NSURLAuthenticationMethodServerTrust else {
            completionHandler(.performDefaultHandling, nil)
            return
        }
        // nothing to judge is nothing to trust: never the system's say
        guard let server = space.serverTrust else {
            completionHandler(.rejectProtectionSpace, nil)
            return
        }
        // a server's certificate is shown by TLS alone
        let origin = Origins.of(scheme: "https", host: space.host, port: space.port)
        let verdict = trust.judge(origin: origin, leaf: CaTrust.leaf(of: server) ?? Data(), at: Date())
        log.notice("trust: \(origin, privacy: .public): \(String(describing: verdict), privacy: .public)")
        switch verdict {
        case .accept:
            completionHandler(.useCredential, URLCredential(trust: server))
        case .refuse:
            completionHandler(.rejectProtectionSpace, nil)
        case .system:
            completionHandler(.performDefaultHandling, nil)
        }
    }

    public func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) {
        log.notice("page: loaded \(Origins.of(webView.url?.absoluteString ?? "") ?? "?", privacy: .public)")
        loaded?(webView)
    }

    public func webView(_ webView: WKWebView, didFail navigation: WKNavigation!, withError error: Error) {
        failed(error)
    }

    public func webView(_ webView: WKWebView, didFailProvisionalNavigation navigation: WKNavigation!, withError error: Error) {
        failed(error)
    }

    // A server's page that fails to load gives way to the list, as on Android
    // (Origins.givesWay).
    private func failed(_ error: Error) {
        let e = error as NSError
        if !Origins.givesWay(domain: e.domain, code: e.code, shown: shown) { return }
        log.notice("page: failed, \(e.domain, privacy: .public) \(e.code, privacy: .public)")
        if opened != nil { showList() }
    }
}
#endif
