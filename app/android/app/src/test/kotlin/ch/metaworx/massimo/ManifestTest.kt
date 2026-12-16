// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.w3c.dom.Element
import java.io.File
import java.util.Properties
import javax.xml.parsers.DocumentBuilderFactory

/**
 * ManifestTest reads the manifest the build merged from the app's and its
 * libraries', as the APK carries it: the Android Gradle plugin names it in
 * the JVM tests' com/android/tools/test_config.properties
 * (unitTests.isIncludeAndroidResources in build.gradle.kts).
 */
class ManifestTest {
    private val android = "http://schemas.android.com/apk/res/android"

    private fun merged(): Element {
        val props = Properties()
        val config = javaClass.classLoader!!.getResourceAsStream("com/android/tools/test_config.properties")
            ?: error("no test_config.properties: the JVM tests need unitTests.isIncludeAndroidResources")
        config.use { props.load(it) }
        val file = File(props.getProperty("android_merged_manifest") ?: error("no android_merged_manifest in test_config.properties"))
        assertTrue("the merged manifest $file", file.isFile)
        val factory = DocumentBuilderFactory.newInstance().apply { isNamespaceAware = true }
        return factory.newDocumentBuilder().parse(file).documentElement
    }

    private fun Element.children(tag: String): List<Element> {
        val nodes = getElementsByTagName(tag)
        return (0 until nodes.length).map { nodes.item(it) as Element }
    }

    private fun Element.name(): String = getAttributeNS(android, "name")

    // androidx.emoji2's initializer, which appcompat brings, loads the
    // emoji font from the font provider of Google Play services' persistent
    // process, and Android ends the app when that process dies (AP
    // MobileApp, D120-A); androidx.startup's provider stays, with its
    // other initializers, exactly these: one a library update adds runs at
    // every start too, and is looked at before this list takes it.
    @Test
    fun noInitializerLoadsTheEmojiFont() {
        val manifest = merged()
        val names = manifest.children("meta-data").map { it.name() }
        assertFalse("EmojiCompatInitializer in the merged manifest: $names", "androidx.emoji2.text.EmojiCompatInitializer" in names)
        val startup = manifest.children("provider").filter { it.name() == "androidx.startup.InitializationProvider" }
        assertEquals("androidx.startup's provider", 1, startup.size)
        val initializers = startup[0].children("meta-data").map { it.name() }.toSet()
        assertEquals(
            "the start-up initializers left",
            setOf("androidx.lifecycle.ProcessLifecycleInitializer", "androidx.profileinstaller.ProfileInstallerInitializer"),
            initializers,
        )
    }

    // The app takes the link that adds a server (AP ServerTrust, Block 10): the app's host over https, verified, for
    // every path, and the scheme of the page's button, each from a browser.
    @Test
    fun theLinkThatAddsAServer() {
        val activity = merged().children("activity").single { it.name() == "ch.metaworx.massimo.MainActivity" }
        val links = activity.children("intent-filter").filter { f -> f.children("action").any { it.name() == "android.intent.action.VIEW" } }
        fun Element.data(attribute: String) = children("data").map { it.getAttributeNS(android, attribute) }.filter { it.isNotEmpty() }
        assertEquals("https and massimo", listOf(listOf("https"), listOf("massimo")), links.map { it.data("scheme") })
        assertEquals(listOf(Link.HOST), links[0].data("host"))
        assertEquals("every path", emptyList<String>(), links[0].data("path") + links[0].data("pathPrefix") + links[0].data("pathPattern"))
        assertEquals("true", links[0].getAttributeNS(android, "autoVerify"))
        for (f in links) {
            assertEquals(
                setOf("android.intent.category.DEFAULT", "android.intent.category.BROWSABLE"),
                f.children("category").map { it.name() }.toSet(),
            )
        }
    }

    // No font asked of a provider at the start either: no preloaded fonts,
    // which the system would fetch for the app as it starts.
    @Test
    fun noFontIsPreloaded() {
        val names = merged().children("meta-data").map { it.name() }
        assertFalse("preloaded_fonts in the merged manifest: $names", "preloaded_fonts" in names)
    }
}
