// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.Manifest
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import android.os.PowerManager
import android.os.Process
import android.util.Log
import androidx.core.content.ContextCompat
import java.io.File

/** CorePhoneAndroid is [CorePhone] over the phone's own answers. */
internal class CorePhoneAndroid(private val context: Context) : CorePhone {
    // The model, not the name the user gave the phone, which may be a person's: it goes on the LAN where the switch is on.
    override fun name(): String = Build.MODEL

    override fun version(): String = BuildConfig.VERSION_NAME

    override fun notifications(): Boolean =
        Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU ||
            context.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED

    override fun battery(): Boolean =
        context.getSystemService(PowerManager::class.java)?.isIgnoringBatteryOptimizations(context.packageName) == true
}

/** CoreServiceAndroid is [CoreServiceControl] over Android's calls for [CoreService]. */
internal class CoreServiceAndroid(private val context: Context) : CoreServiceControl {
    override fun start(): Boolean = try {
        ContextCompat.startForegroundService(context, Intent(context, CoreService::class.java))
        true
    } catch (e: RuntimeException) {
        // Android refused a foreground service from here (ForegroundServiceStartNotAllowedException, or a phone that limits it)
        false
    }

    override fun stop() {
        context.stopService(Intent(context, CoreService::class.java))
    }
}

/**
 * CoreOnPhone is where the app decides that it has the server on the phone: the build carries the core ([CoreLib]) and this phone can run
 * it ([CoreRule.phoneCanRun]). Everything that depends on having it asks here and nowhere else: the controller ([MassimoApp.core], whose
 * absence takes the card and the page's `core` object away, answers the calls `err_no_core` and makes the service stop at once), the
 * observer of the app's being in front and the receivers of the phone's start and update. Where it is null the core's library is never
 * loaded.
 */
internal object CoreOnPhone {
    /** of is [carried], the build's host factory, where a phone with [is64Bit] and [sdkInt] can run the core, and null where it cannot. */
    fun of(carried: (() -> CoreHost)?, is64Bit: Boolean, sdkInt: Int): (() -> CoreHost)? = carried?.takeIf { CoreRule.phoneCanRun(is64Bit, sdkInt) }

    /** factory is the host factory of the core on this phone, or null where the app has no server on the phone. */
    val factory: (() -> CoreHost)? by lazy { of(CoreLib.factory, Process.is64Bit(), Build.VERSION.SDK_INT) }
}

/** CoreFiles are where the app keeps what is the server's: the adapter's choices, and the core's own data. */
internal object CoreFiles {
    private const val SETTINGS = "core_settings.json"

    /** settings is the file of the adapter's choices ([CoreSettingsStore]), in the app's files, outside the core's own directory. */
    fun settings(context: Context): File = File(context.filesDir, SETTINGS)

    /**
     * data is the core's data directory: the store and `identity.key` and the box's CA with it. In the
     * directory Android keeps out of every backup and device transfer by its nature, `noBackupFilesDir`, and
     * not in `filesDir`, which only the backup rules (all of it excluded) and `allowBackup="false"` keep out.
     */
    fun data(context: Context): File = dataIn(context.noBackupFilesDir)

    /** dataIn is the core's data directory in [noBackup], the app's `noBackupFilesDir`. */
    internal fun dataIn(noBackup: File): File = File(noBackup, "core")
}

/**
 * Boot is what the phone's start does: [CoreService] starts for [CoreMode.PERMANENT] with the switch on, and for no
 * other choice. A function of its own, so that a table of cases holds it.
 */
object Boot {
    /** receive starts the service through [start] for the system's boot action, where this build has the core and [settings] want it. */
    fun receive(action: String?, settings: CoreSettings, built: Boolean, start: () -> Unit) {
        if (action == Intent.ACTION_BOOT_COMPLETED && built && CoreRule.startsAtBoot(settings)) start()
    }
}

/**
 * BootReceiver is the phone's start, `BOOT_COMPLETED`, which only the system sends (a protected broadcast), so that it
 * is not exported. It reads the choices from their file alone: the process is as new as the phone's start.
 */
class BootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val app = context.applicationContext
        Boot.receive(intent.action, CoreSettingsStore(CoreFiles.settings(app)).get(), CoreOnPhone.factory != null) { CoreServiceAndroid(app).start() }
    }
}

/**
 * Updated is what the app's own update does: the update ends the process and the service with it, and [CoreService] starts
 * again for [CoreMode.PERMANENT], whatever the boot switch says (an update is no boot), and for no other choice. A function of its own,
 * as [Boot] is, so that a table of cases holds it.
 */
object Updated {
    /** receive starts the service through [start] for the system's `MY_PACKAGE_REPLACED`, where this build has the core and [settings] want it. */
    fun receive(action: String?, settings: CoreSettings, built: Boolean, start: () -> Unit) {
        if (action == Intent.ACTION_MY_PACKAGE_REPLACED && built && CoreRule.startsAfterUpdate(settings)) start()
    }
}

/**
 * UpdatedReceiver is the app's update, `MY_PACKAGE_REPLACED`, which only the system sends (a protected broadcast), so that it is
 * not exported. Android lists a receiver of this action among those that may start a foreground service from the background
 * ("Restrictions on starting a foreground service from the background"); a phone that refuses it all the same leaves the
 * service unstarted and the log says so, and the app opened starts it (no phone has been tried, docs/app.md).
 */
class UpdatedReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val app = context.applicationContext
        Updated.receive(intent.action, CoreSettingsStore(CoreFiles.settings(app)).get(), CoreOnPhone.factory != null) {
            if (!CoreServiceAndroid(app).start()) Log.w("Massimo", "core: Android would not start the service after the app's update")
        }
    }
}
