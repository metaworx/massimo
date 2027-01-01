// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Security

/// Exchange is one request of the adapter's own, over a session and a
/// connection of its own, so that no connection judged under one pin serves a
/// request under another. A redirect is never followed, nothing is cached and
/// no cookie or credential is sent. The certificate is judged by `trust`
/// alone, whatever the system thinks of it.
final class Exchange: NSObject, URLSessionDataDelegate {
    struct Reply {
        /// code is the answer's status, 0 where there was none.
        var code = 0
        var location: String?
        var body = Data()
        var error: URLError?
        /// tooLong is a body past the most taken; `body` is its start.
        var tooLong = false
    }

    private let trust: (SecTrust) -> Bool
    private let maxBody: Int
    private var reply = Reply()
    private var done: ((Reply) -> Void)?

    private init(trust: @escaping (SecTrust) -> Bool, maxBody: Int) {
        self.trust = trust
        self.maxBody = maxBody
    }

    /// send asks `request`: `timeout` is the longest wait for a byte, twice
    /// that for the whole answer.
    static func send(
        _ request: URLRequest, timeout: TimeInterval, maxBody: Int, trust: @escaping (SecTrust) -> Bool
    ) async -> Reply {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.timeoutIntervalForRequest = timeout
        configuration.timeoutIntervalForResource = 2 * timeout
        configuration.urlCache = nil
        configuration.httpCookieStorage = nil
        configuration.httpShouldSetCookies = false
        configuration.urlCredentialStorage = nil
        configuration.requestCachePolicy = .reloadIgnoringLocalCacheData
        configuration.waitsForConnectivity = false
        let delegate = Exchange(trust: trust, maxBody: maxBody)
        let session = URLSession(configuration: configuration, delegate: delegate, delegateQueue: nil)
        let task = session.dataTask(with: request)
        return await withTaskCancellationHandler {
            await withCheckedContinuation { continuation in
                delegate.done = { continuation.resume(returning: $0) }
                task.resume()
                session.finishTasksAndInvalidate()
            }
        } onCancel: {
            task.cancel()
        }
    }

    /// request is a request of the adapter: its name and what it takes.
    static func request(_ url: URL, userAgent: String, json body: Data? = nil) -> URLRequest {
        var request = URLRequest(url: url)
        request.setValue(userAgent, forHTTPHeaderField: "User-Agent")
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        if let body {
            request.httpMethod = "POST"
            request.httpBody = body
            request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        }
        return request
    }

    func urlSession(
        _ session: URLSession, didReceive challenge: URLAuthenticationChallenge,
        completionHandler: @escaping (URLSession.AuthChallengeDisposition, URLCredential?) -> Void
    ) {
        guard challenge.protectionSpace.authenticationMethod == NSURLAuthenticationMethodServerTrust else {
            completionHandler(.performDefaultHandling, nil)
            return
        }
        guard let server = challenge.protectionSpace.serverTrust, trust(server) else {
            completionHandler(.cancelAuthenticationChallenge, nil)
            return
        }
        completionHandler(.useCredential, URLCredential(trust: server))
    }

    func urlSession(
        _ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
        newRequest request: URLRequest, completionHandler: @escaping (URLRequest?) -> Void
    ) {
        completionHandler(nil)
    }

    func urlSession(
        _ session: URLSession, dataTask: URLSessionDataTask, didReceive response: URLResponse,
        completionHandler: @escaping (URLSession.ResponseDisposition) -> Void
    ) {
        let http = response as? HTTPURLResponse
        reply.code = http?.statusCode ?? 0
        reply.location = http?.value(forHTTPHeaderField: "Location")
        // of another answer than 200 the status is all that is read
        completionHandler(reply.code == 200 ? .allow : .cancel)
    }

    func urlSession(_ session: URLSession, dataTask: URLSessionDataTask, didReceive data: Data) {
        if reply.tooLong { return }
        reply.body.append(data)
        if reply.body.count > maxBody {
            reply.body = reply.body.prefix(maxBody)
            reply.tooLong = true
            dataTask.cancel()
        }
    }

    func urlSession(_ session: URLSession, task: URLSessionTask, didCompleteWithError error: Error?) {
        // what this class gave up itself is no failure
        let gaveUp = reply.tooLong || (reply.code != 0 && reply.code != 200)
        if !gaveUp { reply.error = error.map { $0 as? URLError ?? URLError(.unknown) } }
        done?(reply)
        done = nil
    }
}
