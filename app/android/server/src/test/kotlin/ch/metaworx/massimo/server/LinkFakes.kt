// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.os.IBinder
import android.os.IInterface
import android.os.Parcel
import ch.metaworx.massimo.link.IMassimoServerListener
import java.io.FileDescriptor
import java.util.Collections

/** FakeBinder is a client's binder for the JVM tests: it keeps who watches its death, and [die] tells them. */
class FakeBinder : IBinder {
    private val watchers = Collections.synchronizedList(mutableListOf<IBinder.DeathRecipient>())

    /** linked is how many watch this binder's death. */
    val linked: Int get() = watchers.size

    /** die is the client's process gone. */
    fun die() {
        val told = watchers.toList()
        watchers.clear()
        told.forEach { it.binderDied() }
    }

    override fun linkToDeath(recipient: IBinder.DeathRecipient, flags: Int) {
        watchers.add(recipient)
    }

    override fun unlinkToDeath(recipient: IBinder.DeathRecipient, flags: Int): Boolean = watchers.remove(recipient)

    override fun getInterfaceDescriptor(): String? = null

    override fun pingBinder(): Boolean = true

    override fun isBinderAlive(): Boolean = true

    override fun queryLocalInterface(descriptor: String): IInterface? = null

    override fun dump(fd: FileDescriptor, args: Array<out String>?) = Unit

    override fun dumpAsync(fd: FileDescriptor, args: Array<out String>?) = Unit

    override fun transact(code: Int, data: Parcel, reply: Parcel?, flags: Int): Boolean = false
}

/** FakeListener is a client's listener: it keeps what it was told. */
class FakeListener(val binder: FakeBinder = FakeBinder()) : IMassimoServerListener {
    val told: MutableList<String> = Collections.synchronizedList(mutableListOf())

    override fun onStatus(json: String?) {
        told += json.orEmpty()
    }

    override fun asBinder(): IBinder = binder
}
