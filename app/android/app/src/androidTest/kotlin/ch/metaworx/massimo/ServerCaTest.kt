// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Test

/**
 * A server is trusted by the key of its CA (AP ServerTrust, Block 7): a
 * renewed certificate and another address of the same server ask nothing,
 * and another CA's certificate asks.
 */
class ServerCaTest : EmulatorTest() {
    @Test
    fun aRenewalAndANewAddressAskNothingAndAnotherCaAsks() {
        val t = Rig.a
        val id = add(t, A)
        ready(id)
        val ca = caOf(t)
        assertEquals("the CA pinned at the first contact", ca, server(id).getString("ca_fingerprint"))

        // stands in for a renewal: the certificate the app kept is not the one the server shows, which the CA signed
        val servers = (Rig.app.applicationContext as MassimoApp).servers
        servers.trust(id, OTHER, servers.get(id)!!.ca)
        reloadList()
        ready(id)

        // another address of the same server
        at(id, t.url.replace("127.0.0.1", "localhost"))
        ready(id)
        assertEquals(ca, server(id).getString("ca_fingerprint"))
        openSettings(id)
        section(id, "info")
        page.waitFor("!!document.querySelector(${q(row(id) + " .server-certificate .cert-ca")})", "the CA in Server info")
        assertEquals(ca, page.text(row(id) + " .server-certificate .cert-ca"))

        // the other server's address: another CA signed what it shows
        at(id, Rig.b.url)
        page.waitFor("!!conn.probes[${q(id)}] && conn.probes[${q(id)}].state === 'cert'", "the other CA's certificate refused")
        page.click(row(id) + " .server-open")
        page.waitFor("document.getElementById('fp-dialog').open", "the trust question")
        assertEquals("the CA trusted until now", ca, page.text("#fp-old"))
        assertEquals("the other server's CA", caOf(Rig.b), page.text("#fp-new"))
        page.click("#fp-cancel")
        assertEquals("Cancel keeps the CA", ca, server(id).getString("ca_fingerprint"))
    }

    // at saves [url] as the server's LAN address, and reads the list again.
    private fun at(id: String, url: String) {
        page.run(
            "const s = (await massimo.servers()).find((x) => x.id === ${q(id)}); await massimo.save(Object.assign({}, s, { lan: ${q(url)} })); return 1;",
            "the address saved",
        )
        reloadList()
    }

    private companion object {
        val OTHER = "SHA256:" + List(32) { "00" }.joinToString(":")
    }
}
