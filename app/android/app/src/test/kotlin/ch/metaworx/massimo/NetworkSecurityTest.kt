// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.w3c.dom.Element
import java.io.File
import javax.xml.parsers.DocumentBuilderFactory

/**
 * NetworkSecurityTest reads the network security configs of the source sets
 * (the JVM tests run in the app module's directory): only the debug build
 * type's trusts anything but the system's authorities, so no release build
 * does (AP ServerTrust, Block 13).
 */
class NetworkSecurityTest {
    private val configs: Map<String, Element> = File("src").listFiles().orEmpty()
        .associate { it.name to File(it, "res/xml/network_security_config.xml") }
        .filterValues { it.isFile }
        .mapValues { DocumentBuilderFactory.newInstance().newDocumentBuilder().parse(it.value).documentElement }

    private fun Element.all(tag: String): List<Element> = getElementsByTagName(tag).let { n -> (0 until n.length).map { n.item(it) as Element } }

    @Test
    fun onlyTheDebugBuildTrustsMoreThanTheSystem() {
        assertEquals(setOf("main", "debug"), configs.keys)
        val main = configs.getValue("main")
        assertTrue(main.all("debug-overrides").isEmpty())
        assertEquals(listOf("system"), main.all("certificates").map { it.getAttribute("src") })
        val debug = configs.getValue("debug")
        assertEquals(1, debug.all("debug-overrides").size)
        assertEquals(listOf("system", "user"), debug.all("certificates").map { it.getAttribute("src") })
    }
}
