// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Test
import java.net.Authenticator
import java.net.Authenticator.RequestorType
import java.net.InetAddress
import java.net.PasswordAuthentication
import java.net.URL

/**
 * The process's own Authenticator (AP ServerTrust, Block 16, D66-A): it is
 * process-wide, so it answers the in-app proxy's challenge and nothing else:
 * not another host, port or realm, and never a server's own 401.
 */
class DialerTest {
    private val dialer = Dialer(realm = "massimo-app-test", password = "secret")
    private val publicUrl = "https://massimo.example.invalid/"

    @After
    fun close() = dialer.clear()

    // port is the port of the proxy the dialer opened for the public name: take and open once register it.
    private fun port(): Int {
        dialer.take(publicUrl, "https://192.0.2.9/")
        dialer.open(URL(publicUrl + "api/v1/me"))
        return dialer.ports.single()
    }

    // asked is what the process's Authenticator answers for a request, as the HTTP stack asks it.
    private fun asked(
        host: String = "127.0.0.1",
        port: Int,
        prompt: String = "massimo-app-test",
        type: RequestorType = RequestorType.PROXY,
    ): PasswordAuthentication? {
        // a name is not resolved: the stack passes the address only where it has it
        val site = if (host.all { it.isDigit() || it == '.' }) InetAddress.getByName(host) else null
        return Authenticator.requestPasswordAuthentication(host, site, port, "http", prompt, "basic", URL(publicUrl), type)
    }

    @Test
    fun theProcessAuthenticatorAnswersTheInAppProxyAlone() {
        val port = port()
        val got = asked(port = port)
        assertNotNull("the proxy's own challenge is answered", got)
        assertEquals(RouteProxy.USER, got!!.userName)
        assertEquals("secret", String(got.password))
        assertNotNull("by the loopback site alone, with no host text", asked(host = "", port = port))
        assertNull("another host", asked(host = "192.0.2.9", port = port))
        assertNull("a name that is not the loopback", asked(host = "massimo.example.invalid", port = port))
        assertNull("another realm", asked(port = port, prompt = "another-realm"))
        assertNull("no realm", asked(port = port, prompt = ""))
        assertNull("another port", asked(port = if (port == 65535) 65534 else port + 1))
        assertNull("a port that is no proxy's", asked(port = 0))
        assertNull("a server's own 401", asked(port = port, type = RequestorType.SERVER))
        dialer.clear()
        assertNull("a proxy that ended", asked(port = port))
    }
}
