// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.content.pm.PackageManager
import org.junit.Assert.assertEquals
import org.junit.Test
import ch.metaworx.massimo.link.Link as ServerLink

/** AddonRuleTest holds what the app decides about the add-on (AP MobileApp v2.0, Block 7), row for row. */
class AddonRuleTest {
    // Only a package of the add-on's name that is installed and signed with the app's key may be bound; a package that is
    // signed otherwise is untrusted whatever it says.
    @Test
    fun onlyTheAppsOwnSignatureIsTrusted() {
        val table = listOf(
            Triple(true, PackageManager.SIGNATURE_MATCH, null),
            Triple(true, PackageManager.SIGNATURE_NO_MATCH, AddonState.UNTRUSTED),
            Triple(true, PackageManager.SIGNATURE_NEITHER_SIGNED, AddonState.UNTRUSTED),
            Triple(true, PackageManager.SIGNATURE_FIRST_NOT_SIGNED, AddonState.UNTRUSTED),
            Triple(true, PackageManager.SIGNATURE_SECOND_NOT_SIGNED, AddonState.UNTRUSTED),
            Triple(true, PackageManager.SIGNATURE_UNKNOWN_PACKAGE, AddonState.UNTRUSTED),
            Triple(false, PackageManager.SIGNATURE_UNKNOWN_PACKAGE, AddonState.ABSENT),
            Triple(false, PackageManager.SIGNATURE_MATCH, AddonState.ABSENT),
        )
        for ((installed, signatures, expected) in table) {
            assertEquals("installed $installed, signatures $signatures", expected, AddonRule.trust(installed, signatures))
        }
    }

    // An older add-on is to be updated, or an older app; the same version goes on.
    @Test
    fun theOlderOfTheTwoProtocolsIsUpdated() {
        assertEquals(AddonState.UPDATE_ADDON, AddonRule.protocol(0))
        assertEquals(AddonState.OK, AddonRule.protocol(ServerLink.PROTOCOL))
        assertEquals(AddonState.UPDATE_APP, AddonRule.protocol(ServerLink.PROTOCOL + 1))
        assertEquals(AddonState.UPDATE_ADDON, AddonRule.protocol(2, ours = 3))
        assertEquals(AddonState.UPDATE_APP, AddonRule.protocol(4, ours = 3))
    }

    @Test
    fun theCardIsThereWhereTheAddonIsOrCanBe() {
        val arm64 = arrayOf("arm64-v8a", "armeabi-v7a")
        val arm = arrayOf("armeabi-v7a", "armeabi")
        val x86 = arrayOf("x86_64", "x86")
        // installed, a build of Google Play, the phone's ABIs -> the connect page has `core`
        val table = listOf(
            Triple(true, false, arm) to true,
            Triple(true, true, x86) to true,
            Triple(false, false, arm64) to true,
            Triple(false, false, arm) to false,
            Triple(false, false, x86) to false,
            Triple(false, true, arm64) to false,
            Triple(false, false, emptyArray<String>()) to false,
        )
        for ((given, present) in table) {
            val (installed, play, abis) = given
            assertEquals("installed $installed, play $play, ${abis.joinToString()}", present, AddonRule.present(installed, play, abis))
        }
    }

    // The page the add-on is got from is the build's: the release's repository, the rolling one for the nightly, none in the
    // Google Play build.
    @Test
    fun theDownloadPageIsEachBuildsOwn() {
        val pages = mapOf(
            "foss" to "https://massimo.metaworx.ch/fdroid/repo/",
            "nightly" to "https://massimo.metaworx.ch/fdroid/rolling/repo/",
            "play" to "",
        )
        assertEquals(pages.getValue(BuildConfig.FLAVOR), BuildConfig.ADDON_PAGE)
    }

    @Test
    fun theStatesAreThePagesWords() {
        assertEquals(
            listOf("ok", "absent", "untrusted", "update_addon", "update_app", "unreachable"),
            AddonState.entries.map { it.wire },
        )
    }
}
