// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.content.pm.PackageManager
import ch.metaworx.massimo.link.IMassimoServer
import ch.metaworx.massimo.link.IMassimoServerListener
import org.json.JSONObject
import ch.metaworx.massimo.link.Link as ServerLink

/**
 * AddonState is what the app says of the add-on "Massimo Server", the server on the phone (AP MobileApp v2.0, Block 7;
 * docs/app.md, "The server on the phone"), in the status's `addon`: [OK], it answers; [ABSENT], it is not installed;
 * [UNTRUSTED], the package of its name is signed with another key, so the app never binds it nor sends it anything;
 * [UPDATE_ADDON] and [UPDATE_APP], the two speak different versions of the link and the older one is to be updated;
 * [UNREACHABLE], it is installed and signed as the app is and does not answer.
 */
enum class AddonState(val wire: String) {
    OK("ok"),
    ABSENT("absent"),
    UNTRUSTED("untrusted"),
    UPDATE_ADDON("update_addon"),
    UPDATE_APP("update_app"),
    UNREACHABLE("unreachable"),
}

/** AddonRule is what the app decides about the add-on, pure, so that tables of cases hold it. */
object AddonRule {
    /**
     * trust is the check before anything is said to the add-on: its package is installed and signed with the app's own key
     * ([signatures] is `PackageManager.checkSignatures` of the two packages). Null where it may be bound, else why not.
     */
    fun trust(installed: Boolean, signatures: Int): AddonState? = when {
        !installed -> AddonState.ABSENT
        signatures != PackageManager.SIGNATURE_MATCH -> AddonState.UNTRUSTED
        else -> null
    }

    /** protocol compares the version of the link the add-on speaks with the app's own: the older of the two is to be updated. */
    fun protocol(theirs: Int, ours: Int = ServerLink.PROTOCOL): AddonState = when {
        theirs < ours -> AddonState.UPDATE_ADDON
        theirs > ours -> AddonState.UPDATE_APP
        else -> AddonState.OK
    }

    /**
     * present says whether the connect page has the server on the phone (`window.massimo.core`): where the add-on is
     * installed, or where it could be: not a build of Google Play, which may not send its users to another place for it,
     * and a phone of 64-bit ARM, the one the add-on is published for.
     */
    fun present(installed: Boolean, play: Boolean, abis: Array<String>): Boolean = installed || (!play && "arm64-v8a" in abis)
}

/** AddonConnection is what Android says of the binding, as [AddonClient] takes it; on whatever thread Android says it. */
interface AddonConnection {
    /** connected is told the add-on's binder. */
    fun connected(server: IMassimoServer)

    /** disconnected is told that the add-on's process is gone; the binding stays and Android connects it again. */
    fun disconnected()

    /** died is told that the binding is dead, as after the add-on's update: it is unbound and bound anew. */
    fun died()

    /** unusable is told that the add-on answered the binding with nothing. */
    fun unusable()
}

/** AddonHost is what [AddonClient] needs of Android: the phone's facts about the add-on and the binding of its service. */
interface AddonHost {
    /** installed says whether a package of the add-on's id is installed. */
    fun installed(): Boolean

    /** signatures is `checkSignatures` of the app's package and the add-on's. */
    fun signatures(): Int

    /** bind binds the add-on's service, by its name and `BIND_AUTO_CREATE`; false where Android does not. */
    fun bind(connection: AddonConnection): Boolean

    /** unbind ends the binding made. */
    fun unbind()

    /** listener is the listener the app gives the add-on, which hands each status it is told to [onStatus]. */
    fun listener(onStatus: (String) -> Unit): IMassimoServerListener
}
