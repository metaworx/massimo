// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import ch.metaworx.massimo.link.Link
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.w3c.dom.Element
import java.io.File
import java.util.Properties
import javax.xml.parsers.DocumentBuilderFactory

/**
 * ManifestTest reads the manifest the build merged from the add-on's and its libraries', as the APK carries it: the Android
 * Gradle plugin names it in the JVM tests' com/android/tools/test_config.properties (unitTests.isIncludeAndroidResources in
 * build.gradle.kts). What it holds is what the add-on's security rests on: what is exported, what is asked for and what the
 * add-on sees of the phone.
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

    private fun Element.exported(): String = getAttributeNS(android, "exported")

    private fun actions(e: Element) = e.children("intent-filter").flatMap { f -> f.children("action").map { it.name() } }

    // The link: exported, with no intent filter, so that it is bound by its component name alone, and with no permission of
    // ours, whose grant would depend on which app was installed first; every call is checked instead (CallerCheck).
    @Test
    fun theLinkIsExportedWithoutAnIntentFilterOrAPermission() {
        val link = merged().children("service").single { it.name() == Link.SERVICE }
        assertEquals("true", link.exported())
        assertEquals(emptyList<String>(), link.children("intent-filter").map { it.name() })
        assertEquals("", link.getAttributeNS(android, "permission"))
        assertEquals("no permission of the add-on's own", emptyList<String>(), merged().children("permission").map { it.name() }.filter { "DYNAMIC_RECEIVER" !in it })
    }

    // The server on the phone's service: a foreground service of the type that has no time limit and may start from the
    // phone's start, which only the add-on starts. The add-on has these two services and no other.
    @Test
    fun theServiceOfTheServerOnThePhone() {
        val service = merged().children("service").single { it.name() == "ch.metaworx.massimo.server.CoreService" }
        assertEquals("connectedDevice", service.getAttributeNS(android, "foregroundServiceType"))
        assertEquals("false", service.exported())
        assertEquals("no intent filter: only the add-on starts it", emptyList<String>(), service.children("intent-filter").map { it.name() })
        assertEquals(setOf(Link.SERVICE, "ch.metaworx.massimo.server.CoreService"), merged().children("service").map { it.name() }.toSet())
    }

    // The one screen, which is the launcher entry: the only activity, exported as a launcher entry is.
    @Test
    fun theScreenIsTheLauncherEntryAndTheOnlyOne() {
        val screen = merged().children("activity").single()
        assertEquals(Link.SETUP, screen.name())
        assertEquals("true", screen.exported())
        assertEquals(listOf("android.intent.action.MAIN"), actions(screen))
        assertEquals(
            listOf("android.intent.category.LAUNCHER"),
            screen.children("intent-filter").flatMap { f -> f.children("category").map { it.name() } },
        )
    }

    // The phone's start and the add-on's update: the system's actions alone, receivers that are not exported (only the system
    // sends them), and no other receiver of the add-on's.
    @Test
    fun theReceiversTakeTheSystemsActionsAlone() {
        val receivers = merged().children("receiver").filter { it.name().startsWith("ch.metaworx.massimo.") }
        assertEquals(
            setOf("ch.metaworx.massimo.server.BootReceiver", "ch.metaworx.massimo.server.UpdatedReceiver"),
            receivers.map { it.name() }.toSet(),
        )
        for (r in receivers) assertEquals(r.name(), "false", r.exported())
        assertEquals(listOf("android.intent.action.BOOT_COMPLETED"), actions(receivers.single { it.name().endsWith("BootReceiver") }))
        assertEquals(listOf("android.intent.action.MY_PACKAGE_REPLACED"), actions(receivers.single { it.name().endsWith("UpdatedReceiver") }))
        val exported = merged().children("receiver").filter { it.exported() != "false" }.map { it.name() }
        assertEquals("no receiver is exported", emptyList<String>(), exported - "androidx.profileinstaller.ProfileInstallReceiver")
        assertEquals("no provider is exported", emptyList<String>(), merged().children("provider").filter { it.exported() != "false" }.map { it.name() })
    }

    // The permissions the server on the phone asks for, and no other beyond the one androidx.core adds for the add-on's own
    // dynamic receivers: the battery exemption's is not among them, and it stays so, since Google Play lets an app ask for it
    // only where its core function needs it.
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
            ),
            names.filter { !it.endsWith(".DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION") }.toSet(),
        )
    }

    // The one other package the add-on sees is its app's: the one whose caller it checks and which it opens.
    @Test
    fun theAddonSeesItsAppAlone() {
        val packages = merged().children("queries").flatMap { it.children("package") }.map { it.name() }
        assertEquals(listOf(Link.appOf(BuildConfig.APPLICATION_ID)), packages)
        assertEquals("the add-on's id is the app's with .server", BuildConfig.APPLICATION_ID, Link.addonOf(packages.single()))
        assertEquals("no intent is queried for", 0, merged().children("queries").sumOf { it.children("intent").size })
    }

    // The core's data directory holds the store, identity.key and the box's CA: nothing of it goes to a backup or to a new
    // phone. It is in noBackupFilesDir, which Android never backs up, and the rules exclude every domain besides, as
    // allowBackup="false" does for the whole add-on.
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

    @Test
    fun noFontIsPreloadedAndNoInitializerStarts() {
        val names = merged().children("meta-data").map { it.name() }
        assertFalse("preloaded_fonts in the merged manifest: $names", "preloaded_fonts" in names)
        assertFalse("androidx.emoji2.text.EmojiCompatInitializer" in names)
    }
}
