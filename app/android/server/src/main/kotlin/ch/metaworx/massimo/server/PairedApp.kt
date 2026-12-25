// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Process
import ch.metaworx.massimo.link.Link

/**
 * CallerCheck says who may use the link: the app that is this add-on's own, [app] by its application id, signed as the add-on
 * is, and nobody else. It is the security of the add-on: the service is exported, so that any app on the phone can bind it, and
 * every call is checked by it ([LinkEndpoint]). No permission of the manifest's does this, whose grant would depend on which of
 * the two apps was installed first.
 */
class CallerCheck(
    private val app: String,
    private val myUid: Int,
    private val packagesOf: (Int) -> Array<out String>?,
    private val signatures: (Int, Int) -> Int,
) {
    /** allows reports whether the caller of [uid] is the app, signed as the add-on is. */
    fun allows(uid: Int): Boolean = allows(packagesOf(uid), app, signatures(myUid, uid))

    companion object {
        /**
         * allows is the rule, pure: the caller's uid belongs to the paired package ([app] among its [packages]) and its
         * signature is the add-on's ([signatures] is what `PackageManager.checkSignatures` of the two uids answered).
         */
        fun allows(packages: Array<out String>?, app: String, signatures: Int): Boolean =
            packages != null && app in packages && signatures == PackageManager.SIGNATURE_MATCH

        /** of is the check of the add-on of [context]: the app is its own id without `.server`. */
        fun of(context: Context): CallerCheck {
            val pm = context.packageManager
            return CallerCheck(PairedApp.of(context), Process.myUid(), pm::getPackagesForUid, pm::checkSignatures)
        }
    }
}

/** PairedApp is the app this add-on belongs to. */
object PairedApp {
    /** of is the app's application id: the add-on's without `.server`. */
    fun of(context: Context): String = Link.appOf(context.packageName)

    /**
     * launch is the intent that opens the app, or null where it is not installed or is not signed as the add-on is: the
     * notification's tap and the screen's button open nothing else in its name.
     */
    fun launch(context: Context): Intent? {
        val app = of(context)
        val pm = context.packageManager
        if (pm.checkSignatures(context.packageName, app) != PackageManager.SIGNATURE_MATCH) return null
        return pm.getLaunchIntentForPackage(app)
    }
}
