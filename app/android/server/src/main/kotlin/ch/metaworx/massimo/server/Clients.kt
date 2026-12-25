// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.os.IBinder
import android.os.RemoteException
import android.util.Log
import ch.metaworx.massimo.link.IMassimoServerListener

/**
 * Clients are who holds the link to the add-on: each listener, told the status while it is attached, and whether it says the app
 * is in front. "The app is in front" is what a client says with `foreground`, counted for that listener, and dropped when the
 * listener's binder dies (`linkToDeath`): an app that Android killed, or that the user swiped away, holds the server up no
 * longer. [front] is told whether any client is in front, after each change; the controller's rule for "While the app is open"
 * follows it.
 */
class Clients(private val front: (Boolean) -> Unit) {
    private class Client(val listener: IMassimoServerListener, val death: IBinder.DeathRecipient) {
        var attached = false
        var front = false
    }

    private val clients = LinkedHashMap<IBinder, Client>()

    /** attach has [listener] told the status at each change. */
    @Synchronized
    fun attach(listener: IMassimoServerListener) {
        of(listener)?.attached = true
    }

    /** detach forgets [listener], its being in front with it. */
    @Synchronized
    fun detach(listener: IMassimoServerListener) {
        remove(listener.asBinder())
        publish()
    }

    /** foreground is what [listener] says of the app being in front. */
    @Synchronized
    fun foreground(listener: IMassimoServerListener, on: Boolean) {
        val client = if (on) of(listener) else clients[listener.asBinder()]
        client?.front = on
        if (client != null && !client.front && !client.attached) remove(listener.asBinder())
        publish()
    }

    /** tell sends [json], the status, to every attached listener; a listener that is gone is skipped. */
    fun tell(json: String) {
        val told = synchronized(this) { clients.values.filter { it.attached }.map { it.listener } }
        for (listener in told) {
            try {
                listener.onStatus(json)
            } catch (e: RemoteException) {
                // its death is told to the recipient, which forgets it
                Log.w(ServerApp.LOG_TAG, "link: the status could not be told")
            }
        }
    }

    /** clear forgets every client: the last one unbound, or the service ends. */
    @Synchronized
    fun clear() {
        for (binder in clients.keys.toList()) remove(binder)
        publish()
    }

    // of is the client of [listener], made and watched for its death at the first word of it; null where it is dead already.
    private fun of(listener: IMassimoServerListener): Client? {
        val binder = listener.asBinder()
        clients[binder]?.let { return it }
        val death = IBinder.DeathRecipient { died(binder) }
        try {
            binder.linkToDeath(death, 0)
        } catch (e: RemoteException) {
            return null
        }
        return Client(listener, death).also { clients[binder] = it }
    }

    @Synchronized
    private fun died(binder: IBinder) {
        clients.remove(binder)
        publish()
    }

    private fun remove(binder: IBinder) {
        val client = clients.remove(binder) ?: return
        try {
            binder.unlinkToDeath(client.death, 0)
        } catch (e: NoSuchElementException) {
            // it died meanwhile
        }
    }

    // called with the lock held, so that what two threads learn reaches the controller in the order it was learnt
    private fun publish() = front(clients.values.any { it.front })
}
