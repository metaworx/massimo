// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import android.Manifest
import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.util.Log
import android.view.View
import android.widget.Button
import android.widget.TextView
import android.widget.Toast
import ch.metaworx.massimo.link.Link

/**
 * Setup is what [SetupActivity] does where it was asked to set the mode Always up, in its order, pure, so that a table of cases
 * holds it: the notification permission where Android asks for it and it lacks, then the foreground service, then the phone's
 * list of apps that battery optimisation leaves out where the add-on is not on it. Nothing where the kept mode is not Always:
 * another app that starts the screen can do no more than the user chose.
 */
object Setup {
    enum class Step { NOTIFICATIONS, SERVICE, BATTERY }

    fun steps(mode: CoreMode, sdkInt: Int, notifications: Boolean, battery: Boolean): List<Step> =
        if (mode != CoreMode.PERMANENT) {
            emptyList()
        } else {
            buildList {
                if (sdkInt >= Build.VERSION_CODES.TIRAMISU && !notifications) add(Step.NOTIFICATIONS)
                add(Step.SERVICE)
                if (!battery) add(Step.BATTERY)
            }
        }
}

/**
 * SetupActivity is the add-on's one screen and its launcher entry (AP MobileApp v2.0, Block 7; docs/app.md, "The server on
 * the phone"): the server's state in a line, "Switch off" while it runs and "Open Massimo". The app starts it with
 * [Link.EXTRA_SETUP] to have what the mode Always needs asked for ([Setup]), and it finishes once it has asked; a screen that
 * can, since Android lets an app with a visible activity start a foreground service, which the add-on has no other way to do
 * from the background. Exported, as a launcher entry is: another app may start it, and can do no more than have it ask the user
 * for these permissions and start the service where the user chose Always. No other extra is read and none changes a setting.
 */
class SetupActivity : Activity() {
    private lateinit var state: TextView
    private lateinit var off: Button
    private lateinit var open: Button
    private var unlisten: (() -> Unit)? = null

    private val core: CoreController? get() = (application as ServerApp).core

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_setup)
        state = findViewById(R.id.state)
        off = findViewById(R.id.off)
        open = findViewById(R.id.open)
        off.setOnClickListener {
            runCatching { core?.setMode(CoreMode.OFF) }
            render()
        }
        open.setOnClickListener { PairedApp.launch(this)?.let(::startActivity) }
        // made anew while the permission is asked, the answer comes to the new one: it is not asked a second time
        if (savedInstanceState == null && wantsSetup(intent)) setUp()
    }

    override fun onNewIntent(intent: Intent?) {
        super.onNewIntent(intent)
        if (wantsSetup(intent)) setUp()
    }

    override fun onStart() {
        super.onStart()
        unlisten = core?.listen { runOnUiThread(::render) }
    }

    override fun onResume() {
        super.onResume()
        core?.phoneChanged()
        render()
    }

    override fun onStop() {
        unlisten?.invoke()
        unlisten = null
        super.onStop()
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, grantResults: IntArray) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode != ASK_NOTIFICATIONS) return
        core?.phoneChanged()
        // whatever the answer, the service and the battery list come next, and the status says what was granted
        start()
    }

    // wantsSetup reads the one extra, of an intent another app may have made up.
    private fun wantsSetup(intent: Intent?): Boolean = try {
        intent?.getBooleanExtra(Link.EXTRA_SETUP, false) == true
    } catch (e: RuntimeException) {
        false
    }

    private fun steps(): List<Setup.Step> {
        val c = core ?: return emptyList()
        val status = c.status()
        return Setup.steps(c.settings().mode, Build.VERSION.SDK_INT, status.notifications, status.battery)
    }

    private fun setUp() {
        // the steps name the permission only from Android 13, which has it; lint is told too
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU && Setup.Step.NOTIFICATIONS in steps()) {
            requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS), ASK_NOTIFICATIONS)
        } else {
            start()
        }
    }

    // start starts the service and shows the battery list where the add-on is not on it, and is done: the screen finishes,
    // the list staying on top. Where the mode is not Always (any more) there is nothing to do and the screen stays.
    private fun start() {
        val steps = steps()
        if (Setup.Step.SERVICE !in steps) return
        if (!CoreServiceAndroid(this).start()) Log.w(ServerApp.LOG_TAG, "setup: Android would not start the service")
        if (Setup.Step.BATTERY in steps) askBattery()
        finish()
    }

    // askBattery shows the phone's list of apps that it leaves out of its battery optimisation, a screen that needs no
    // permission of the add-on's (REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, which Google Play lets an app ask only where its core
    // function needs it, is not in the manifest), with a word on what to choose there.
    private fun askBattery() {
        Toast.makeText(this, getString(R.string.core_battery_hint, getString(R.string.server_name)), Toast.LENGTH_LONG).show()
        try {
            startActivity(Intent(Settings.ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS))
        } catch (e: ActivityNotFoundException) {
            // a phone without that screen: the status's `battery` stays false, which the page says
        }
    }

    private fun render() {
        val c = core
        val status = c?.status()
        state.text = if (status == null) getString(R.string.core_err_cannot_run) else ServerText.of(this, status)
        // "while it runs": the core up or being started, or the service of Always on
        val runs = status != null && (status.running || status.starting || (status.mode == CoreMode.PERMANENT && !status.needsSetup))
        off.visibility = if (runs) View.VISIBLE else View.GONE
        open.visibility = if (PairedApp.launch(this) != null) View.VISIBLE else View.GONE
    }

    private companion object {
        const val ASK_NOTIFICATIONS = 1
    }
}
