// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import ch.metaworx.massimo.link.IMassimoServerListener
import ch.metaworx.massimo.link.Link
import java.io.IOException

/**
 * LinkEndpoint is what the calls of `IMassimoServer` do, one method for each of them and every one behind the caller check:
 * [LinkService]'s binder hands each call here on the binder thread, so that the caller's uid ([callingUid]) is read and checked
 * ([allowed]) before anything is handed to another thread. A caller that is not the add-on's own app gets a
 * [SecurityException] and nothing happens. What the calls throw beyond it is one of the exceptions a binder carries: the
 * argument that is none of a mode's, the phone that cannot run the server or could not keep a choice, a mode that needs
 * an owner the server has not ([NoOwnerException]), or a call on the users that failed. Nothing it logs holds a password.
 */
class LinkEndpoint(
    private val allowed: (Int) -> Boolean,
    private val callingUid: () -> Int,
    private val core: CoreController?,
    private val clients: Clients,
    private val cannotRun: () -> String,
    private val log: Logger,
) {
    fun protocol(): Int {
        check()
        return Link.PROTOCOL
    }

    fun status(): String {
        check()
        return (core?.status() ?: CoreStatus.none(cannotRun())).toJson().toString()
    }

    fun setMode(mode: String?): String {
        check()
        val chosen = CoreMode.of(mode) ?: throw IllegalArgumentException("not a mode")
        return change { it.setMode(chosen) }
    }

    fun setLan(on: Boolean): String {
        check()
        return change { it.setLan(on) }
    }

    fun setBoot(on: Boolean): String {
        check()
        return change { it.setBoot(on) }
    }

    fun createOwner(name: String?, password: String?): String {
        check()
        val n = name ?: throw IllegalArgumentException("no name")
        val p = password ?: throw IllegalArgumentException("no password")
        return users { it.createOwner(n, p) }
    }

    fun setPassword(name: String?, password: String?, secondFactorOff: Boolean): String {
        check()
        val n = name ?: throw IllegalArgumentException("no name")
        val p = password ?: throw IllegalArgumentException("no password")
        return users { it.setPassword(n, p, secondFactorOff) }
    }

    fun users(): String {
        check()
        return users { it.users() }
    }

    // a switch the core did not make is a choice that could not be kept, in the app's words; the core's own go to the log
    // by their class alone
    fun setMaintenance(on: Boolean): String {
        check()
        val c = core ?: throw IllegalStateException(Link.CANNOT_RUN)
        return try {
            c.setMaintenance(on)
        } catch (e: Exception) {
            log.warn("link: the maintenance mode could not be switched: ${e.javaClass.simpleName}")
            throw IllegalStateException(Link.NOT_KEPT)
        }
    }

    // the data removed; a server that is not off and data left behind keep their words, any other failure is a choice not kept
    fun deleteData(): String {
        check()
        val c = core ?: throw IllegalStateException(Link.CANNOT_RUN)
        return try {
            c.deleteData().toJson().toString()
        } catch (e: NotOffException) {
            throw e
        } catch (e: NotDeletedException) {
            throw e
        } catch (e: Exception) {
            log.warn("link: the data could not be deleted: ${e.javaClass.simpleName}")
            throw IllegalStateException(Link.NOT_KEPT)
        }
    }

    fun attach(listener: IMassimoServerListener?) {
        check()
        listener?.let(clients::attach)
    }

    fun detach(listener: IMassimoServerListener?) {
        check()
        listener?.let(clients::detach)
    }

    fun foreground(listener: IMassimoServerListener?, on: Boolean) {
        check()
        listener?.let { clients.foreground(it, on) }
        // the app in front again after a permission or a battery screen: what the phone grants may have changed
        if (on) core?.phoneChanged()
    }

    private fun check() {
        val uid = callingUid()
        if (!allowed(uid)) {
            log.warn("link: a call from uid $uid was refused")
            throw SecurityException("Massimo Server answers its own app alone")
        }
    }

    // users is a call on the users of the store, which throws whatever the core threw: the binder carries only a few
    // kinds, so it goes to the log by its class, and no other words of it cross to the app.
    private fun users(call: (CoreController) -> String): String {
        val c = core ?: throw IllegalStateException(Link.CANNOT_RUN)
        return try {
            call(c)
        } catch (e: Exception) {
            log.warn("link: a call on the users failed: ${e.javaClass.simpleName}")
            throw IllegalStateException(Link.USERS_FAILED)
        }
    }

    private fun change(edit: (CoreController) -> CoreStatus): String {
        val c = core ?: throw IllegalStateException(Link.CANNOT_RUN)
        return try {
            edit(c).toJson().toString()
        } catch (e: IOException) {
            log.warn("link: the choice could not be kept: ${e.javaClass.simpleName}")
            throw IllegalStateException(Link.NOT_KEPT)
        }
    }
}
