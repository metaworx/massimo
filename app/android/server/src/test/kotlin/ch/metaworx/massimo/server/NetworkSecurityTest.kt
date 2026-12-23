// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import org.junit.Assert.assertEquals
import org.junit.Test
import org.w3c.dom.Element
import java.io.File
import javax.xml.parsers.DocumentBuilderFactory

/**
 * The add-on's plain HTTP goes to 127.0.0.1 alone (the JVM tests run in the module's directory): the one request it makes of
 * Android's own is KeepOpen's, to the phone's own server.
 */
class NetworkSecurityTest {
    private fun Element.all(tag: String): List<Element> = getElementsByTagName(tag).let { n -> (0 until n.length).map { n.item(it) as Element } }

    @Test
    fun plainHttpGoesToTheLoopbackAlone() {
        val configs = File("src").listFiles().orEmpty().filter { File(it, "res/xml/network_security_config.xml").isFile }.map { it.name }
        assertEquals(listOf("main"), configs)
        val config = DocumentBuilderFactory.newInstance().newDocumentBuilder()
            .parse(File("src/main/res/xml/network_security_config.xml")).documentElement
        assertEquals("false", config.all("base-config").single().getAttribute("cleartextTrafficPermitted"))
        val domain = config.all("domain-config").single()
        assertEquals("true", domain.getAttribute("cleartextTrafficPermitted"))
        assertEquals(listOf("127.0.0.1"), domain.all("domain").map { it.textContent })
        assertEquals("false", domain.all("domain").single().getAttribute("includeSubdomains"))
        assertEquals("no certificates trusted beyond the system's", 0, config.all("certificates").size)
    }
}
