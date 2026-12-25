// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.content.pm.PackageManager
import ch.metaworx.massimo.link.Link
import org.junit.Assert.assertEquals
import org.junit.Test

/**
 * CallerCheckTest holds the add-on's own security (AP MobileApp v2.0, Block 7): a call is answered for the app's own package,
 * signed as the add-on is, and for nobody else.
 */
class CallerCheckTest {
    private val app = "ch.metaworx.massimo"
    private val match = PackageManager.SIGNATURE_MATCH

    @Test
    fun theCallerIsTheAppAndSignedAsTheAddonIs() {
        // the packages of the caller's uid, what checkSignatures of the two uids answered -> allowed
        val table = listOf(
            Triple(arrayOf(app), match, true),
            // a uid that the app shares with another package still belongs to the app
            Triple(arrayOf("org.example.other", app), match, true),
            // another signature, whatever the package says of itself
            Triple(arrayOf(app), PackageManager.SIGNATURE_NO_MATCH, false),
            Triple(arrayOf(app), PackageManager.SIGNATURE_NEITHER_SIGNED, false),
            Triple(arrayOf(app), PackageManager.SIGNATURE_FIRST_NOT_SIGNED, false),
            Triple(arrayOf(app), PackageManager.SIGNATURE_SECOND_NOT_SIGNED, false),
            Triple(arrayOf(app), PackageManager.SIGNATURE_UNKNOWN_PACKAGE, false),
            // the signature alone is not enough: another app signed with the same key is not the add-on's app
            Triple(arrayOf("ch.metaworx.massimo.nightly"), match, false),
            Triple(arrayOf("org.example.other"), match, false),
            Triple(arrayOf("$app.server"), match, false),
            Triple(emptyArray<String>(), match, false),
            Triple(null, match, false),
        )
        for ((packages, signatures, allowed) in table) {
            assertEquals("${packages?.joinToString()} $signatures", allowed, CallerCheck.allows(packages, app, signatures))
        }
    }

    // The instance asks Android for the caller's uid and compares it with the add-on's own: the order of the two does not
    // matter to Android, what matters is that the uid asked is the caller's.
    @Test
    fun theCheckAsksForTheCallersOwnUid() {
        val asked = mutableListOf<String>()
        val check = CallerCheck(
            app = app,
            myUid = 10001,
            packagesOf = { uid ->
                asked += "packages $uid"
                if (uid == 10002) arrayOf(app) else arrayOf("org.example.other")
            },
            signatures = { a, b ->
                asked += "signatures $a $b"
                if (b == 10002) match else PackageManager.SIGNATURE_NO_MATCH
            },
        )
        assertEquals(true, check.allows(10002))
        assertEquals(false, check.allows(10003))
        assertEquals(listOf("packages 10002", "signatures 10001 10002", "packages 10003", "signatures 10001 10003"), asked)
    }

    // The app of the add-on is its own id without `.server`, and the add-on of the app is its id with it: each flavour's own.
    @Test
    fun theAppAndTheAddonAreEachOthers() {
        for (app in listOf("ch.metaworx.massimo", "ch.metaworx.massimo.nightly")) {
            assertEquals("$app.server", Link.addonOf(app))
            assertEquals(app, Link.appOf(Link.addonOf(app)))
        }
    }
}
