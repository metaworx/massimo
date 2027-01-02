// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.app.Service
import android.content.Intent
import android.os.Binder
import android.os.IBinder
import android.util.Log
import ch.metaworx.massimo.link.IMassimoServer
import ch.metaworx.massimo.link.IMassimoServerListener

/**
 * LinkService is the add-on's side of the link (AP MobileApp v2.0, Block 7; docs/app.md, "The server on the phone"): a bound
 * service, exported, with no intent filter, which the app binds by its component name. Any app can bind it, so every call is
 * checked ([LinkEndpoint], [CallerCheck]). Its clients ([Clients]) say whether the app is in front, and are told the status at
 * each change; when the last one has unbound, none is in front.
 */
class LinkService : Service() {
    private lateinit var clients: Clients
    private lateinit var endpoint: LinkEndpoint
    private var unlisten: (() -> Unit)? = null

    private val binder = object : IMassimoServer.Stub() {
        override fun protocol(): Int = endpoint.protocol()

        override fun status(): String = endpoint.status()

        override fun setMode(mode: String?): String = endpoint.setMode(mode)

        override fun setLan(on: Boolean): String = endpoint.setLan(on)

        override fun setBoot(on: Boolean): String = endpoint.setBoot(on)

        override fun attach(listener: IMassimoServerListener?) = endpoint.attach(listener)

        override fun detach(listener: IMassimoServerListener?) = endpoint.detach(listener)

        override fun foreground(listener: IMassimoServerListener?, on: Boolean) = endpoint.foreground(listener, on)

        override fun createOwner(name: String?, password: String?): String = endpoint.createOwner(name, password)

        override fun setPassword(name: String?, password: String?, secondFactorOff: Boolean): String =
            endpoint.setPassword(name, password, secondFactorOff)

        override fun users(): String = endpoint.users()

        override fun setMaintenance(on: Boolean): String = endpoint.setMaintenance(on)

        override fun deleteData(): String = endpoint.deleteData()
    }

    override fun onCreate() {
        super.onCreate()
        val core = (application as ServerApp).core
        clients = Clients { front -> core?.appForeground(front) }
        val check = CallerCheck.of(this)
        endpoint = LinkEndpoint(
            allowed = check::allows,
            callingUid = Binder::getCallingUid,
            core = core,
            clients = clients,
            cannotRun = { getString(R.string.core_err_cannot_run) },
            log = Logger { Log.w(ServerApp.LOG_TAG, it) },
        )
        unlisten = core?.listen { clients.tell(it.toJson().toString()) }
    }

    override fun onBind(intent: Intent?): IBinder = binder

    override fun onUnbind(intent: Intent?): Boolean {
        clients.clear()
        return false
    }

    override fun onDestroy() {
        unlisten?.invoke()
        clients.clear()
        super.onDestroy()
    }
}
