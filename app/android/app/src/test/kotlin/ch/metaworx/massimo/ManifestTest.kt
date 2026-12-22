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

    // The server on the phone's service (AP MobileApp v2.0, Block 7): a foreground service of the type that has no time limit
    // and may start from the phone's start, which only the app starts.
    @Test
    fun theServiceOfTheServerOnThePhone() {
        val service = merged().children("service").single { it.name() == "ch.metaworx.massimo.CoreService" }
        assertEquals("connectedDevice", service.getAttributeNS(android, "foregroundServiceType"))
        assertEquals("false", service.getAttributeNS(android, "exported"))
        assertEquals("no intent filter: only the app starts it", emptyList<String>(), service.children("intent-filter").map { it.name() })
        // the only service the app has: a library's would be one more to look at
        assertEquals(listOf("ch.metaworx.massimo.CoreService"), merged().children("service").map { it.name() })
    }

    // The phone's start: the system's action alone, a receiver that is not exported (only the system sends BOOT_COMPLETED).
    @Test
    fun theBootReceiverTakesTheSystemsActionAlone() {
        val receiver = merged().children("receiver").single { it.name() == "ch.metaworx.massimo.BootReceiver" }
        assertEquals("false", receiver.getAttributeNS(android, "exported"))
        val actions = receiver.children("intent-filter").flatMap { f -> f.children("action").map { it.name() } }
        assertEquals(listOf("android.intent.action.BOOT_COMPLETED"), actions)
        // the one receiver of a library that is exported, the profile installer's, and no other
        val exported = merged().children("receiver").filter { it.getAttributeNS(android, "exported") != "false" }.map { it.name() }
        assertEquals(listOf("androidx.profileinstaller.ProfileInstallReceiver"), exported)
    }

    // The app's update: the system's action alone, a receiver that is not exported, and no other receiver of ours beside the boot's.
    @Test
    fun theUpdateReceiverTakesTheSystemsActionAlone() {
        val receiver = merged().children("receiver").single { it.name() == "ch.metaworx.massimo.UpdatedReceiver" }
        assertEquals("false", receiver.getAttributeNS(android, "exported"))
        val actions = receiver.children("intent-filter").flatMap { f -> f.children("action").map { it.name() } }
        assertEquals(listOf("android.intent.action.MY_PACKAGE_REPLACED"), actions)
        val ours = merged().children("receiver").map { it.name() }.filter { it.startsWith("ch.metaworx.massimo.") }
        assertEquals(setOf("ch.metaworx.massimo.BootReceiver", "ch.metaworx.massimo.UpdatedReceiver"), ours.toSet())
    }

    // The permissions the server on the phone asks for, and no other beyond the libraries' (the biometric prompt's two and
    // the one androidx.core adds for the app's own dynamic receivers): the battery exemption's is not among them, and it
    // stays so, since Google Play lets an app ask for it only where its core function needs it.
    @Test
    fun noPermissionBeyondTheList() {
        val names = merged().children("uses-permission").map { it.name() }.toSet()
        assertEquals(
            setOf(
                "android.permission.INTERNET",
                "android.permission.ACCESS_NETWORK_STATE",
                "android.permission.CHANGE_WIFI_MULTICAST_STATE",
                "android.permission.FOREGROUND_SERVICE",
                "android.permission.FOREGROUND_SERVICE_CONNECTED_DEVICE",
                "android.permission.WAKE_LOCK",
                "android.permission.RECEIVE_BOOT_COMPLETED",
                "android.permission.POST_NOTIFICATIONS",
                "android.permission.USE_BIOMETRIC",
                "android.permission.USE_FINGERPRINT",
                "ch.metaworx.massimo.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION",
            ),
            names,
        )
        assertFalse("android.permission.REQUEST_IGNORE_BATTERY_OPTIMIZATIONS" in names)
    }

    // The core's data directory holds the store, identity.key and the box's CA: nothing of it goes to a backup or to a
    // new phone. It is in noBackupFilesDir, which Android never backs up, and the rules exclude every domain besides, as
    // allowBackup="false" does for the whole app.
    @Test
    fun nothingOfTheCoresDataIsBackedUp() {
        val app = merged().children("application").single()
        assertEquals("false", app.getAttributeNS(android, "allowBackup"))
        assertEquals("@xml/data_extraction_rules", app.getAttributeNS(android, "dataExtractionRules"))
        assertEquals("@xml/backup_rules", app.getAttributeNS(android, "fullBackupContent"))
        val domains = setOf("root", "file", "database", "sharedpref", "external")
        fun excluded(part: Element) = part.children("exclude").map { it.getAttribute("domain") to it.getAttribute("path") }.toSet()
        val factory = DocumentBuilderFactory.newInstance()
        val rules = factory.newDocumentBuilder().parse(File("src/main/res/xml/data_extraction_rules.xml")).documentElement
        for (part in listOf("cloud-backup", "device-transfer")) {
            assertEquals(part, domains.map { it to "." }.toSet(), excluded(rules.children(part).single()))
            assertEquals("$part takes no include", emptyList<String>(), rules.children(part).single().children("include").map { it.name() })
        }
        val full = factory.newDocumentBuilder().parse(File("src/main/res/xml/backup_rules.xml")).documentElement
        assertEquals("full-backup-content", domains.map { it to "." }.toSet(), excluded(full))
        assertEquals(emptyList<String>(), full.children("include").map { it.name() })
        assertEquals(File("/data/no_backup/core"), CoreFiles.dataIn(File("/data/no_backup")))
    }

    // No font asked of a provider at the start either: no preloaded fonts,
    // which the system would fetch for the app as it starts.
    @Test
    fun noFontIsPreloaded() {
        val names = merged().children("meta-data").map { it.name() }
        assertFalse("preloaded_fonts in the merged manifest: $names", "preloaded_fonts" in names)
    }
}
