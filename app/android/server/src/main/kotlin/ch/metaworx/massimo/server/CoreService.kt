// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.content.pm.ServiceInfo
import android.net.wifi.WifiManager
import android.os.Build
import android.os.IBinder
import androidx.core.app.NotificationCompat
import androidx.core.app.ServiceCompat

/**
 * CoreService is the foreground service of [CoreMode.PERMANENT] (AP MobileApp
 * v2.0, Block 7; type `connectedDevice`, which has no time limit and may start
 * from `BOOT_COMPLETED`): the container that keeps the process alive and the
 * Wi-Fi awake while the core runs around the clock, with its ongoing
 * notification, the address, a "Switch off" action and a tap that opens the app
 * ([PairedApp.launch]), else the add-on's own screen ([SetupActivity]).
 * It starts and stops nothing of the core: [CoreController] does, and starts and
 * stops this service with the mode. Sticky, so that Android starts it again with
 * the process after it was ended; the controller then brings the core up.
 * What it does at a start command is [CoreRule.startPlan]'s: it stays for the
 * mode Always alone, and only while the server has an owner. It is the one that
 * stops itself where it is not wanted before it runs: the controller stops it
 * only once it has said that it runs. Not exported: only the add-on starts it.
 */
class CoreService : Service() {
    private var lock: WifiManager.WifiLock? = null
    private var unlisten: (() -> Unit)? = null

    // alive says that the service may still post its notification, and gate makes the post and the end exclude one
    // another: the controller's worker tells its listeners on its own thread, and a status told as the service ends
    // (the system takes the foreground notification away when the service is stopped, before onDestroy runs) must not
    // post it again, as an ongoing notification of a service that is gone, whose "Switch off" then starts a new one.
    private val gate = Any()
    private var alive = false

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val core = (application as ServerApp).core
        // What to do is [CoreRule.startPlan]'s, from the command, the kept mode, whether this build has the core and whether
        // the server has an owner; nothing is held, and nothing posted by listener, before it is known that the service stays.
        val plan = CoreRule.startPlan(
            off = intent?.action == ACTION_OFF,
            mode = core?.settings()?.mode ?: CoreMode.OFF,
            built = core != null,
            owned = core?.status()?.owner == true,
        )
        // The notification first and always, also where the service is to stop at once: a service started with
        // startForegroundService promises to call startForeground within seconds, and one that stops without keeping the
        // promise ends the app (Android's "Troubleshoot foreground services" names the exception). So the service keeps it
        // and then takes the foreground state back, notification included.
        if (plan.foreground) {
            channel()
            ServiceCompat.startForeground(
                this,
                NOTIFICATION,
                notification(core?.status()),
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) ServiceInfo.FOREGROUND_SERVICE_TYPE_CONNECTED_DEVICE else 0,
            )
        }
        if (plan.switchOff) {
            // the user's word from the notification: off, kept as the page's own call keeps it
            runCatching { core?.setMode(CoreMode.OFF) }
        }
        if (!plan.keep || core == null) {
            // no service wanted: a "Switch off" that reached a service the controller does not count (a second tap, a new
            // process), a stale start after the user chose another mode, a build without the core
            stopForeground(STOP_FOREGROUND_REMOVE)
            release()
            stopSelf(startId)
            return START_NOT_STICKY
        }
        synchronized(gate) { alive = true }
        if (unlisten == null) {
            unlisten = core.listen { status ->
                synchronized(gate) { if (alive) getSystemService(NotificationManager::class.java)?.notify(NOTIFICATION, notification(status)) }
            }
        }
        hold()
        core.serviceStarted()
        return START_STICKY
    }

    override fun onDestroy() {
        release()
        super.onDestroy()
    }

    // release ends what the service keeps: its notification, which nothing posts again once it is cancelled (the gate), the
    // controller's listener and the Wi-Fi lock. Safe to call twice.
    private fun release() {
        synchronized(gate) {
            alive = false
            getSystemService(NotificationManager::class.java)?.cancel(NOTIFICATION)
        }
        unlisten?.invoke()
        unlisten = null
        lock?.takeIf { it.isHeld }?.release()
        lock = null
    }

    // hold keeps the Wi-Fi from sleeping while the service runs: the Cube's one connection lives on it.
    @Suppress("DEPRECATION") // FULL_HIGH_PERF is the mode before Android 14, whose own is FULL_LOW_LATENCY
    private fun hold() {
        if (lock?.isHeld == true) return
        val mode = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) WifiManager.WIFI_MODE_FULL_LOW_LATENCY else WifiManager.WIFI_MODE_FULL_HIGH_PERF
        lock = applicationContext.getSystemService(WifiManager::class.java)?.createWifiLock(mode, "massimo:core")?.apply {
            setReferenceCounted(false)
            acquire()
        }
    }

    private fun channel() {
        val manager = getSystemService(NotificationManager::class.java) ?: return
        // Quiet: the notification is a state, not an event.
        manager.createNotificationChannel(NotificationChannel(CHANNEL, getString(R.string.core_channel_name), NotificationManager.IMPORTANCE_LOW))
    }

    private fun notification(status: CoreStatus?): Notification {
        val text = ServerText.of(this, status)
        // the app, where there is one signed as the add-on is, else the add-on's own screen
        val tap = PairedApp.launch(this) ?: Intent(this, SetupActivity::class.java)
        val open = PendingIntent.getActivity(this, 0, tap, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        val off = PendingIntent.getService(
            this,
            1,
            Intent(this, CoreService::class.java).setAction(ACTION_OFF),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )
        return NotificationCompat.Builder(this, CHANNEL)
            .setSmallIcon(R.drawable.ic_launcher_monochrome)
            .setContentTitle(getString(R.string.core_notif_title))
            .setContentText(text)
            .setStyle(NotificationCompat.BigTextStyle().bigText(text))
            .setOngoing(true)
            .setOnlyAlertOnce(true)
            .setCategory(NotificationCompat.CATEGORY_SERVICE)
            .setForegroundServiceBehavior(NotificationCompat.FOREGROUND_SERVICE_IMMEDIATE)
            .setContentIntent(open)
            .addAction(0, getString(R.string.core_notif_off), off)
            .build()
    }

    companion object {
        const val CHANNEL = "massimo_core"
        const val NOTIFICATION = 1
        const val ACTION_OFF = "ch.metaworx.massimo.core.OFF"
    }
}
