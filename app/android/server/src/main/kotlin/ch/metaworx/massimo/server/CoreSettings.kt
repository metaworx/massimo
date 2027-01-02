// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.os.Build
import ch.metaworx.massimo.link.Link
import org.json.JSONException
import org.json.JSONObject
import java.io.File
import java.io.IOException

/**
 * CoreMode is what the user chose for the server on the phone (AP MobileApp
 * v2.0, Block 7; docs/app.md, "The server on the phone"): [OFF], the app is a
 * client alone and nothing of the core is ever started or loaded, [FOREGROUND],
 * the core runs while the app is open, [PERMANENT], a foreground service runs it
 * around the clock. [wire] is the name the page and the app use ([Link]).
 */
enum class CoreMode(val wire: String) {
    OFF(Link.MODE_OFF),
    FOREGROUND(Link.MODE_FOREGROUND),
    PERMANENT(Link.MODE_PERMANENT),
    ;

    companion object {
        /** of is the mode the page's [wire] names, null for any other text. */
        fun of(wire: Any?): CoreMode? = entries.firstOrNull { it.wire == wire }
    }
}

/**
 * CoreSettings are the add-on's own choices about the server on the phone,
 * never the core's: the [mode], whether other devices may connect ([lan], which
 * counts in [CoreMode.FOREGROUND] and [CoreMode.PERMANENT]) and whether the
 * service starts with the phone ([boot], which counts in [CoreMode.PERMANENT]
 * alone).
 */
data class CoreSettings(val mode: CoreMode = CoreMode.OFF, val lan: Boolean = false, val boot: Boolean = false) {
    fun toJson(): JSONObject = JSONObject().put(Link.MODE, mode.wire).put(Link.LAN, lan).put(Link.BOOT, boot)
}

/**
 * CoreSettingsStore keeps [CoreSettings] in one JSON file of the add-on's own:
 * written at each change through a file beside it renamed over it; a file it
 * cannot read, a key of the wrong kind or a mode it does not know is the
 * default for that key.
 */
class CoreSettingsStore(private val file: File) {
    /** get is the settings as kept. */
    @Synchronized
    fun get(): CoreSettings {
        val o = try {
            if (file.isFile) JSONObject(file.readText()) else JSONObject()
        } catch (e: JSONException) {
            JSONObject()
        } catch (e: IOException) {
            JSONObject()
        }
        return CoreSettings(
            mode = CoreMode.of(o.opt(Link.MODE)) ?: CoreMode.OFF,
            lan = o.opt(Link.LAN) == true,
            boot = o.opt(Link.BOOT) == true,
        )
    }

    /** save keeps [settings], and throws where the phone could not write them. */
    @Synchronized
    fun save(settings: CoreSettings) {
        val tmp = File(file.path + ".new")
        tmp.writeText(settings.toJson().toString())
        if (!tmp.renameTo(file)) throw IOException("cannot replace ${file.name}")
    }
}

/**
 * OwnerMark is the add-on's note, beside the store, that the server has an owner: an empty file in the core's data
 * directory, so that it goes with the data and with no backup. It spares a status and the phone's start the loading of
 * the core's library to ask. The core is the judge: a Start without a user is refused and takes the note away, and a
 * write that finds an owner makes it. An owner, once made, stays: the server refuses to remove, disable or demote the
 * last one, and a restore of users that would leave none.
 */
object OwnerMark {
    fun file(dataDir: File): File = File(dataDir, "owner")

    fun isSet(dataDir: File): Boolean = file(dataDir).isFile

    /** set makes or removes the note; a note that cannot be written is left to the next call, which the core answers. */
    fun set(dataDir: File, has: Boolean) {
        try {
            if (has) {
                dataDir.mkdirs()
                file(dataDir).createNewFile()
            } else {
                file(dataDir).delete()
            }
        } catch (e: IOException) {
            // the next write or Start says it again
        }
    }
}

/**
 * CaMark is the add-on's note, beside the store, of the public key of the server's certificate authority
 * ([CoreHost.ca]), which the app pins the server by: one line in the core's data directory, as [OwnerMark] is, so that a
 * status asks nothing of the library. It is written where an owner is made and at each start of the server. It holds no
 * secret: the key is the one every client is shown with the authority's certificate.
 */
object CaMark {
    fun file(dataDir: File): File = File(dataDir, "ca")

    /** get is the key noted, "" for none. */
    fun get(dataDir: File): String = try {
        if (file(dataDir).isFile) file(dataDir).readText().trim() else ""
    } catch (e: IOException) {
        ""
    }

    /** set keeps [key], "" takes the note away; a note that cannot be written is left to the next owner or start. */
    @Synchronized
    fun set(dataDir: File, key: String) {
        try {
            if (key.isNotEmpty()) {
                dataDir.mkdirs()
                val tmp = File.createTempFile("ca-", ".tmp", dataDir)
                tmp.writeText(key)
                if (!tmp.renameTo(file(dataDir))) tmp.delete()
            } else {
                file(dataDir).delete()
            }
        } catch (e: IOException) {
            // the next owner or Start says it again
        }
    }
}

/**
 * MaintenanceMark is the add-on's note, beside the store, that the server is in maintenance mode: an empty file in the
 * core's data directory, as [OwnerMark] is, so that a status asks nothing of the library. The add-on alone switches the
 * mode on a phone ([CoreController.setMaintenance]); it notes what the core answers, and reads it anew at each start of
 * the server.
 */
object MaintenanceMark {
    fun file(dataDir: File): File = File(dataDir, "maintenance")

    fun isSet(dataDir: File): Boolean = file(dataDir).isFile

    /** set makes or removes the note; a note that cannot be written is left to the next switch or start. */
    fun set(dataDir: File, on: Boolean) {
        try {
            if (on) {
                dataDir.mkdirs()
                file(dataDir).createNewFile()
            } else {
                file(dataDir).delete()
            }
        } catch (e: IOException) {
            // the next switch or Start says it again
        }
    }
}

/**
 * StartPlan is what [CoreService] does at one start command ([CoreRule.startPlan]): [foreground], whether it calls
 * `startForeground` (always: the promise of `startForegroundService`, which a service that stops without keeping it ends
 * the app for); [keep], whether it stays, with its Wi-Fi lock, its listener and its notification, or takes the
 * foreground state back and stops itself, holding nothing; [switchOff], whether the start command is the user's
 * "Switch off", which sets the mode to `off` first.
 */
data class StartPlan(val foreground: Boolean, val keep: Boolean, val switchOff: Boolean)

/** CoreRule is the rule of the three modes, pure, so that a table of cases holds every combination (docs/app.md, "The server on the phone"). */
object CoreRule {
    /** The port of the phone's own server, the one the app opens it at ([Link.PORT]). */
    const val PORT = Link.PORT

    /** wantRunning says whether the core is to run: always in [CoreMode.PERMANENT], with the app in front in [CoreMode.FOREGROUND], never in [CoreMode.OFF]. */
    fun wantRunning(mode: CoreMode, appInForeground: Boolean): Boolean =
        mode == CoreMode.PERMANENT || (mode == CoreMode.FOREGROUND && appInForeground)

    /**
     * phoneCanRun says whether this phone can run the core at all: its process is 64-bit ([is64Bit]), or Android is 11 ([sdkInt] at
     * `Build.VERSION_CODES.R`) or later. The core's SQLite library (`modernc.org/libc`) makes the system calls `statx` and
     * `clock_gettime64` at every Start on 32-bit ARM and x86, which Android's seccomp policy for apps allows from Android 11 only:
     * on Android 8 to 10 the add-on would be ended by SIGSYS at the first start. (From a reading of the policy files and an strace of
     * the 32-bit build under QEMU, not seen on a phone; 64-bit ARM is fine on 8 to 15.) Where it cannot, the add-on has no server:
     * no controller, no library loaded ([CoreOnPhone]).
     */
    fun phoneCanRun(is64Bit: Boolean, sdkInt: Int): Boolean = is64Bit || sdkInt >= Build.VERSION_CODES.R

    /** wantService says whether the foreground service is to run: in [CoreMode.PERMANENT] alone. */
    fun wantService(mode: CoreMode): Boolean = mode == CoreMode.PERMANENT

    /**
     * mayRun says whether the core may run now ([wantRunning], and in [CoreMode.PERMANENT] only while the service is on, [serviceOn]):
     * a core run without its foreground service sits in a process that Android may freeze once the app leaves the front, the
     * Cube's connection still held and nobody served.
     */
    fun mayRun(mode: CoreMode, appInForeground: Boolean, serviceOn: Boolean): Boolean =
        wantRunning(mode, appInForeground) && (!wantService(mode) || serviceOn)

    /**
     * startPlan is what the service does at a start command, given whether the command is the notification's
     * "Switch off" ([off]), the kept [mode], whether this build has the core ([built]) and whether the server has an owner
     * ([owned], without which it never runs): it stays for [CoreMode.PERMANENT] with one alone, and does not hold the Wi-Fi
     * lock or the notification until it knows that. Where it does not stay it still calls `startForeground`, as Android's
     * rule for a service started as a foreground one asks, and takes the state back.
     */
    fun startPlan(off: Boolean, mode: CoreMode, built: Boolean, owned: Boolean): StartPlan = when {
        !built -> StartPlan(foreground = true, keep = false, switchOff = false)
        off -> StartPlan(foreground = true, keep = false, switchOff = true)
        mode == CoreMode.PERMANENT && owned -> StartPlan(foreground = true, keep = true, switchOff = false)
        else -> StartPlan(foreground = true, keep = false, switchOff = false)
    }

    /** wantLan says whether the core is to listen beyond the loopback: where it runs and the switch is on. */
    fun wantLan(settings: CoreSettings): Boolean = settings.mode != CoreMode.OFF && settings.lan

    /** startsAtBoot says whether the phone's start starts the service: in [CoreMode.PERMANENT] with the switch on, and in no other. */
    fun startsAtBoot(settings: CoreSettings): Boolean = settings.mode == CoreMode.PERMANENT && settings.boot

    /**
     * startsAfterUpdate says whether the app's update starts the service: in [CoreMode.PERMANENT], whatever the boot switch says,
     * since an update is no boot, and in no other mode. An update ends the app's process and its service with it.
     */
    fun startsAfterUpdate(settings: CoreSettings): Boolean = settings.mode == CoreMode.PERMANENT

    /** listen is the address the core serves on: the loopback, or every interface where the LAN is open. */
    fun listen(lan: Boolean): String = if (lan) ":$PORT" else "127.0.0.1:$PORT"

    /**
     * options is the core's options (docs/app.md, "The core"): the announcement
     * on the LAN where [lan] is on, under [name], and the app's [version] as the
     * server names it, with its `v`. No proxy, no other key: the loopback answers
     * plain HTTP to this phone alone, and the LAN speaks TLS with the box's own CA.
     */
    fun options(lan: Boolean, name: String, version: String): String =
        JSONObject().put("announce", lan).put("name", name).put("version", if (version.startsWith("v")) version else "v$version").toString()
}
