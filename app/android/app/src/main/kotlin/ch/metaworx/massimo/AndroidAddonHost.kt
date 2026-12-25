// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.content.ActivityNotFoundException
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.ServiceConnection
import android.content.pm.PackageManager
import android.os.IBinder
import ch.metaworx.massimo.link.IMassimoServer
import ch.metaworx.massimo.link.IMassimoServerListener
import ch.metaworx.massimo.link.Link as ServerLink

/**
 * AndroidAddonHost is the phone's side of [AddonHost]: the add-on is the app's own id with `.server`
 * (`ch.metaworx.massimo.server`, and `ch.metaworx.massimo.nightly.server` for the nightly app), and its service and screen
 * are started by their class names, which no other app can claim. Android 11 and later show the app that package alone,
 * by the manifest's `<queries>`.
 */
class AndroidAddonHost(context: Context) : AddonHost {
    private val context = context.applicationContext
    private val addon = ServerLink.addonOf(this.context.packageName)
    private var connection: ServiceConnection? = null

    override fun installed(): Boolean = try {
        context.packageManager.getApplicationInfo(addon, 0)
        true
    } catch (e: PackageManager.NameNotFoundException) {
        false
    }

    override fun signatures(): Int = context.packageManager.checkSignatures(context.packageName, addon)

    override fun bind(connection: AddonConnection): Boolean {
        val c = object : ServiceConnection {
            override fun onServiceConnected(name: ComponentName, service: IBinder) =
                connection.connected(IMassimoServer.Stub.asInterface(service))

            override fun onServiceDisconnected(name: ComponentName) = connection.disconnected()

            override fun onBindingDied(name: ComponentName) = connection.died()

            override fun onNullBinding(name: ComponentName) = connection.unusable()
        }
        this.connection = c
        val intent = Intent().setClassName(addon, ServerLink.SERVICE)
        return try {
            context.bindService(intent, c, Context.BIND_AUTO_CREATE)
        } catch (e: SecurityException) {
            false
        }
    }

    override fun unbind() {
        val c = connection ?: return
        connection = null
        try {
            context.unbindService(c)
        } catch (e: IllegalArgumentException) {
            // Android let it go already
        }
    }

    override fun listener(onStatus: (String) -> Unit): IMassimoServerListener = object : IMassimoServerListener.Stub() {
        override fun onStatus(json: String?) {
            json?.let(onStatus)
        }
    }

    /**
     * setup opens the add-on's screen asking for what the mode Always needs (`setup`), on the main thread; false where it is
     * not installed, not signed with the app's key or not there to start. Checked again here: the screen is told something.
     */
    fun setup(activity: Context): Boolean {
        if (AddonRule.trust(installed(), signatures()) != null) return false
        return try {
            activity.startActivity(Intent().setClassName(addon, ServerLink.SETUP).putExtra(ServerLink.EXTRA_SETUP, true))
            true
        } catch (e: ActivityNotFoundException) {
            false
        } catch (e: SecurityException) {
            false
        }
    }
}
