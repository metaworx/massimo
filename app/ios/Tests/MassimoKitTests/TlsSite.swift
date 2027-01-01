// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import Foundation
import Network
import Security
import XCTest

@testable import MassimoKit

/// TlsSite is a server on the loopback for the trust's tests, as TlsSite.kt:
/// HTTPS with a certificate made in the test, or plain HTTP with none, with
/// routes, and what it was asked.
///
/// Its identity comes of a PKCS#12 that /usr/bin/openssl writes: the key and
/// the bundle lie in a temporary directory of the test's for that moment and
/// are deleted, and the import goes to memory alone
/// (kSecImportToMemoryOnly, macOS 15). The run leaves nothing in a keychain
/// and the repository holds no key.
final class TlsSite {
    struct Request {
        let method: String
        let path: String
        let headers: [String: String]
        let body: Data
    }

    struct Response {
        var status = 200
        var headers: [String: String] = [:]
        var body = Data()
        /// drop closes the connection without an answer; trickle sends headers that never end, byte by byte.
        var drop = false
        var trickle = false
        /// trickleBody sends the headers whole and then the body byte by byte.
        var trickleBody = false

        static func json(_ object: Any, status: Int = 200) -> Response {
            Response(status: status, body: try! JSONSerialization.data(withJSONObject: object))
        }

        static func text(_ text: String, status: Int = 200) -> Response {
            Response(status: status, body: Data(text.utf8))
        }
    }

    let leaf: TestCerts.Made?
    private let host: String
    private let signer: TestCerts.Made
    private let box: TestCerts.Made
    let node: String

    private let listener: NWListener
    private let queue = DispatchQueue(label: "massimo.test.site")
    private let lock = NSLock()
    private var routes: [String: (Request) -> Response] = [:]
    private var asked: [Request] = []
    private var connections: [NWConnection] = []
    private var port: UInt16 = 0

    init(leaf: TestCerts.Made?, ca: TestCerts.Made?, host: String = "127.0.0.1", box: TestCerts.Made, signer: TestCerts.Made, node: String) throws {
        self.leaf = leaf
        self.host = host
        self.box = box
        self.signer = signer
        self.node = node
        let parameters: NWParameters
        if let leaf {
            let tls = NWProtocolTLS.Options()
            let identity = try TlsSite.identity(leaf)
            let chain = try [leaf.der, ca?.der].compactMap { $0 }.map { try XCTUnwrap(SecCertificateCreateWithData(nil, $0 as CFData)) }
            let secured = try XCTUnwrap(sec_identity_create_with_certificates(identity, chain as CFArray))
            sec_protocol_options_set_local_identity(tls.securityProtocolOptions, secured)
            parameters = NWParameters(tls: tls)
        } else {
            parameters = .tcp
        }
        parameters.requiredLocalEndpoint = .hostPort(host: "127.0.0.1", port: .any)
        listener = try NWListener(using: parameters)
        routes["/healthz"] = { [node] _ in .json(["ok": true, "node_id": node, "version": "1"]) }
        let ready = DispatchSemaphore(value: 0)
        listener.stateUpdateHandler = { state in
            if case .ready = state { ready.signal() }
        }
        listener.newConnectionHandler = { [weak self] connection in self?.serve(connection) }
        listener.start(queue: queue)
        XCTAssertEqual(ready.wait(timeout: .now() + 10), .success, "the test's server listens")
        port = listener.port!.rawValue
    }

    var base: String { "\(leaf == nil ? "http" : "https")://\(host):\(port)/" }
    var origin: String { String(base.dropLast()) }
    var fp: String { leaf!.fp }

    var seen: [Request] { locked { asked } }
    func paths() -> [String] { seen.map(\.path) }
    func sent(_ header: String) -> Bool { seen.contains { $0.headers[header] != nil } }
    func forget() { locked { asked = [] } }

    func route(_ path: String, _ answer: @escaping (Request) -> Response) {
        locked { routes[path] = answer }
    }

    func redirect(_ path: String, _ status: Int, _ to: String) {
        route(path) { _ in Response(status: status, headers: ["Location": to]) }
    }

    /// answers gives the signed answer naming `kind`: the certificate shown, or the origin asked.
    /// `key` is the CA's public key the answer carries, "" for an older server's answer without one.
    func answers(_ kind: String = "cert", node named: String? = nil, by: TestCerts.Made? = nil, key: String? = nil) {
        let signer = by ?? self.signer
        let node = named ?? self.node
        let ca = key ?? box.ca
        let fp = leaf?.fp ?? ""
        route("/api/v1/server-proof") { request in
            let asked = JSON.object(request.body)!
            let value = kind == "cert" ? fp : asked["origin"] as! String
            var answer = TestCerts.answer(signer, asked, node, kind, value)
            if !ca.isEmpty { answer["ca_key"] = ca }
            return .json(answer)
        }
    }

    func states(_ statements: [String: Any]...) {
        route("/api/v1/key-statements") { _ in .json(["statements": statements]) }
    }

    func stop() {
        listener.cancel()
        locked { connections.forEach { $0.cancel() } }
    }

    private func locked<T>(_ work: () -> T) -> T {
        lock.lock()
        defer { lock.unlock() }
        return work()
    }

    private func serve(_ connection: NWConnection) {
        locked { connections.append(connection) }
        connection.start(queue: queue)
        read(connection, Data())
    }

    private func read(_ connection: NWConnection, _ had: Data) {
        connection.receive(minimumIncompleteLength: 1, maximumLength: 65536) { [weak self] data, _, done, error in
            guard let self else { return }
            var all = had
            if let data { all.append(data) }
            if let request = self.parse(all) {
                self.answer(connection, request)
            } else if done || error != nil {
                connection.cancel()
            } else {
                self.read(connection, all)
            }
        }
    }

    private func parse(_ data: Data) -> Request? {
        guard let end = data.range(of: Data("\r\n\r\n".utf8)) else { return nil }
        let head = String(decoding: data[..<end.lowerBound], as: UTF8.self).components(separatedBy: "\r\n")
        let first = head[0].split(separator: " ")
        var headers: [String: String] = [:]
        for line in head.dropFirst() {
            let parts = line.split(separator: ":", maxSplits: 1)
            if parts.count == 2 { headers[parts[0].lowercased()] = parts[1].trimmingCharacters(in: .whitespaces) }
        }
        let body = data[end.upperBound...]
        if body.count < Int(headers["content-length"] ?? "0")! { return nil }
        return Request(method: String(first[0]), path: String(first[1]), headers: headers, body: Data(body))
    }

    private func answer(_ connection: NWConnection, _ request: Request) {
        let route = locked { () -> ((Request) -> Response)? in
            asked.append(request)
            return routes[request.path]
        }
        let response = route?(request) ?? Response(status: 404)
        if response.drop {
            connection.cancel()
            return
        }
        if response.trickle || response.trickleBody {
            let head = response.trickleBody ? "HTTP/1.1 200 OK\r\nContent-Length: 1000\r\n\r\n" : "HTTP/1.1 200 OK\r\nX-Slow: "
            connection.send(content: Data(head.utf8), completion: .contentProcessed { _ in })
            trickle(connection, 100)
            return
        }
        var head = "HTTP/1.1 \(response.status) Test\r\nContent-Length: \(response.body.count)\r\nConnection: close\r\n"
        for (name, value) in response.headers { head += "\(name): \(value)\r\n" }
        connection.send(content: Data((head + "\r\n").utf8) + response.body, contentContext: .finalMessage, isComplete: true, completion: .contentProcessed { _ in
            connection.cancel()
        })
    }

    private func trickle(_ connection: NWConnection, _ left: Int) {
        if left == 0 { return connection.cancel() }
        queue.asyncAfter(deadline: .now() + .milliseconds(100)) { [weak self] in
            connection.send(content: Data("x".utf8), completion: .contentProcessed { error in
                if error == nil { self?.trickle(connection, left - 1) }
            })
        }
    }

    // the identity of `made`, its key and certificate, in memory alone
    private static func identity(_ made: TestCerts.Made) throws -> SecIdentity {
        guard #available(macOS 15, *) else { throw XCTSkip("an identity in memory needs macOS 15") }
        let directory = try TestCerts.directory()
        defer { try? FileManager.default.removeItem(at: directory) }
        var error: Unmanaged<CFError>?
        let raw = [UInt8](try XCTUnwrap(SecKeyCopyExternalRepresentation(made.key, &error)) as Data) // 04 X Y K
        let point = Array(raw[0..<65])
        let sec1 = TestCerts.sequence(
            TestCerts.value(0x02, [1]) + TestCerts.value(0x04, Array(raw[65...]))
                + TestCerts.value(0xA0, TestCerts.value(0x06, [0x2A, 0x86, 0x48, 0xCE, 0x3D, 0x03, 0x01, 0x07]))
                + TestCerts.value(0xA1, TestCerts.value(0x03, [0] + point))
        )
        func pem(_ label: String, _ der: Data) -> String {
            "-----BEGIN \(label)-----\n\(der.base64EncodedString(options: .lineLength64Characters))\n-----END \(label)-----\n"
        }
        let keyFile = directory.appendingPathComponent("key.pem")
        let certFile = directory.appendingPathComponent("cert.pem")
        let bundle = directory.appendingPathComponent("identity.p12")
        try pem("EC PRIVATE KEY", Data(sec1)).write(to: keyFile, atomically: true, encoding: .ascii)
        try pem("CERTIFICATE", made.der).write(to: certFile, atomically: true, encoding: .ascii)
        let openssl = Process()
        openssl.executableURL = URL(fileURLWithPath: "/usr/bin/openssl")
        openssl.arguments = ["pkcs12", "-export", "-inkey", keyFile.path, "-in", certFile.path, "-passout", "pass:test", "-out", bundle.path]
        try openssl.run()
        openssl.waitUntilExit()
        XCTAssertEqual(openssl.terminationStatus, 0, "openssl writes the identity")
        let options: [CFString: Any] = [kSecImportExportPassphrase: "test", kSecImportToMemoryOnly: true]
        let data = try Data(contentsOf: bundle)
        // an import now and then gives no item without saying so: asked again
        var first: [String: Any]?
        for _ in 0..<5 where first == nil {
            var items: CFArray?
            XCTAssertEqual(SecPKCS12Import(data as CFData, options as CFDictionary, &items), errSecSuccess)
            first = (items as? [[String: Any]])?.first
            if first == nil { print("DEBUG: a PKCS#12 import gave no item") }
        }
        let imported = try XCTUnwrap(first)
        return imported[kSecImportItemIdentity as String] as! SecIdentity
    }
}
