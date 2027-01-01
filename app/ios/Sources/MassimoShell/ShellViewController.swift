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
/// the server's certificate judged at every challenge (PageTrust); the
/// events to the connect page, and the appearance saved.
public final class ShellViewController: UIViewController, WKNavigationDelegate {
    private let bridge: Bridge
    private let trust: PageTrust
    private let settings: AppSettings
    private let network = NetworkWatch()
    private var web: WKWebView!
    private var opened: String? // the origin of the server opened, nil for none
    private var openedId: String? // its id in the store, nil where it was opened by none
    private var list = ListDocument()
    private var shown = false // whether a page of it has committed

    /// openAtStart, where set, is the server's address loaded in place of the list.
    public var openAtStart: URL?

    /// openAtStartServer is the id of the saved server `openAtStart` is an address of.
    public var openAtStartServer: String?

    /// loaded, where set, is told of each page that finished loading.
    public var loaded: ((WKWebView) -> Void)?

    /// init makes the shell over the servers and settings kept in `directory`
    /// (AppFiles). `pins`, where given, says what the page is held to in place
    /// of the servers kept, for a Debug build's checks.
    public init(directory: URL = AppFiles.directory(), version: String, pins: PinSource? = nil) {
        let store = ServerStore(file: directory.appendingPathComponent("servers.json"))
        let proven = Proven()
        settings = AppSettings(file: directory.appendingPathComponent("settings.json"))
        bridge = Bridge(
            store: store, settings: settings, version: version,
            userAgent: "Massimo/\(version) (iOS \(UIDevice.current.systemVersion); \(UIDevice.current.model))", proven: proven
        )
        trust = PageTrust(pins: pins ?? store, proven: proven)
        super.init(nibName: nil, bundle: nil)
        bridge.emit = { [weak self] detail in
            let script = Bridge.eventScript(detail)
            DispatchQueue.main.async { self?.send(script) }
        }
        bridge.appearance = { [weak self] appearance in
            DispatchQueue.main.async { self?.apply(appearance) }
        }
    }

    required init?(coder: NSCoder) {
        fatalError("no storyboard")
    }

    // send runs an event's script on the connect page, and on no other.
    private func send(_ script: String) {
        guard web != nil, list.committed else { return }
        web.evaluateJavaScript(script)
    }

    private func apply(_ appearance: String) {
        let style: UIUserInterfaceStyle = appearance == "dark" ? .dark : appearance == "light" ? .light : .unspecified
        overrideUserInterfaceStyle = style
        view.window?.overrideUserInterfaceStyle = style
    }

    public override func viewWillAppear(_ animated: Bool) {
        super.viewWillAppear(animated)
        apply(settings.appearance)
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
        network.start { [bridge] in bridge.emit(["type": "network"]) }
        if let url = openAtStart {
            openServer(url, id: openAtStartServer)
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
        openedId = nil
        shown = false
        list.leave()
        inject()
        web.load(URLRequest(url: URL(string: Origins.connectURL)!))
    }

    // openServer loads a saved server's page; the id says whose record judges its certificate.
    private func openServer(_ url: URL, id: String?) {
        guard let origin = Origins.of(url.absoluteString), origin != Origins.app else { return }
        opened = origin
        openedId = id
        shown = false
        list.leave()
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
        list.commit(origin: origin)
        if origin == Origins.app {
            if opened != nil {
                opened = nil
                openedId = nil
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
        list.leave()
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
        var now: OpenedServer?
        if let openedId, let opened { now = OpenedServer(id: openedId, origin: opened) }
        trust.judge(origin: origin, host: space.host, opened: now, at: Date(), chain: { Trust.chain(of: server) }, completion: { verdict in
            log.notice("trust: \(origin, privacy: .public): \(String(describing: verdict), privacy: .public)")
            // WebKit's handler is the main thread's
            DispatchQueue.main.async {
                switch verdict {
                case .accept:
                    completionHandler(.useCredential, URLCredential(trust: server))
                case .refuse:
                    completionHandler(.rejectProtectionSpace, nil)
                case .system:
                    completionHandler(.performDefaultHandling, nil)
                }
            }
        })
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
