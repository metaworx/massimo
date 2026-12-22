// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.content.Intent
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.ProcessLifecycleOwner
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.uiautomator.By
import androidx.test.uiautomator.Until
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.fail
import java.io.File
import java.io.IOException
import java.net.Inet4Address
import java.net.InetSocketAddress
import java.net.NetworkInterface
import java.net.Proxy
import java.net.Socket
import java.net.URL
import java.security.SecureRandom
import java.security.cert.X509Certificate
import java.util.regex.Pattern
import javax.net.ssl.HostnameVerifier
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLContext
import javax.net.ssl.X509TrustManager

/**
 * Local is what the tests of the server on the phone (AP MobileApp v2.0, Block 7; docs/app.md, "The server on the phone")
 * look at beyond the page: the phone's own server at `127.0.0.1:8099` as a client of it, the foreground service and its
 * notification and Wi-Fi lock as the system shows them, the library of the core as the process maps it, and the app's
 * being in front as the process's lifecycle says it. The tests run in the app's process, so the controller they read is
 * the app's own.
 */
object Local {
    /** PORT is the port of the phone's own server. */
    const val PORT = CoreRule.PORT

    private const val PACKAGE = "ch.metaworx.massimo"
    private const val SETTINGS = "com.android.settings"
    private const val LIBRARY = "libgojni.so"
    private const val CHANNEL = "massimo_core"
    private const val WIFI_LOCK = "massimo:core"
    private const val CONNECT_MS = 1000
    private const val HTTP_MS = 5000
    private const val SETTLE_MS = 15_000L
    private const val SHADE_MS = 3000L

    /** STOPPED_MS is how long a core takes to stop at most: the core's own limit of 30 s, and some for the pass that asks it. */
    const val STOPPED_MS = 40_000L

    /**
     * NOTHING_MS is how long a test waits before it says that nothing came, where nothing ends the time the thing would
     * take (tools/app-emulator/README.md, "How a test waits"): a pass of the controller is on its worker as soon as a mode
     * changes or the app comes in front, and starts the core within a second on this emulator.
     */
    const val NOTHING_MS = 3000L

    /** app is the app's process object, which the tests share with the app. */
    val app: MassimoApp get() = Rig.app.applicationContext as MassimoApp

    /** built reports whether the app has the server on the phone here: this APK carries the core (`core.aar` was there when it was made) and the phone can run it. */
    val built: Boolean get() = CoreOnPhone.factory != null

    /** controller is the app's one controller of the server on the phone. */
    val controller: CoreController get() = app.core ?: throw AssertionError("this app has no core here: app/android/core/core.aar was not there when it was made, or the phone cannot run it")

    /** status is the controller's status, as the bridge's `core.status()` gives it. */
    fun status(): CoreStatus = controller.status()

    /** kept is the choices as the settings file has them, read anew as the boot receiver reads them. */
    fun kept(): CoreSettings = CoreSettingsStore(CoreFiles.settings(app)).get()

    /** inFront reports whether the process is in front by its lifecycle, the rule of the mode "While the app is open" (STARTED). */
    fun inFront(): Boolean {
        var started = false
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            started = ProcessLifecycleOwner.get().lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED)
        }
        return started
    }

    /**
     * libraryLoaded reports whether the core's native library is mapped into this process: it is loaded at the first start
     * alone. The library is not extracted from the APK (minSdk 26 and later), so the process maps it out of the app's own
     * APK, as an executable mapping that nothing else of the app is, and its file name is not in the line; a library that is
     * extracted shows by its name.
     */
    fun libraryLoaded(): Boolean = File("/proc/self/maps").readLines().any { line ->
        val parts = line.trim().split(Regex("\\s+"))
        val path = parts.lastOrNull().orEmpty()
        path.endsWith(LIBRARY) || (parts.size >= MAPS_PATH && parts[1].length == MAPS_PERMS && parts[1][2] == 'x' && path.startsWith("/data/app/") && path.contains("/$PACKAGE-") && path.endsWith(".apk"))
    }

    /** listening reports whether something takes a connection at the loopback's [PORT]. */
    fun listening(): Boolean = connects("127.0.0.1")

    /** connects reports whether something takes a connection at [host]'s [PORT]. */
    fun connects(host: String): Boolean = try {
        Socket().use { it.connect(InetSocketAddress(host, PORT), CONNECT_MS) }
        true
    } catch (e: IOException) {
        false
    }

    /** get is `GET <path>` at the loopback, plain HTTP, as the page of the app asks the phone's server; it returns the status and the body. */
    fun get(path: String): Pair<Int, String> {
        val c = URL("http://127.0.0.1:$PORT/$path").openConnection(Proxy.NO_PROXY) as java.net.HttpURLConnection
        try {
            c.connectTimeout = HTTP_MS
            c.readTimeout = HTTP_MS
            val code = c.responseCode
            return code to ((if (code < HTTP_ERRORS) c.inputStream else c.errorStream)?.bufferedReader()?.use { it.readText() } ?: "")
        } finally {
            c.disconnect()
        }
    }

    /** answers reports whether the server answers `GET /healthz` at the loopback with its `ok`. */
    fun answers(): Boolean = try {
        val (code, body) = get("healthz")
        code == 200 && JSONObject(body).optBoolean("ok")
    } catch (e: IOException) {
        false
    } catch (e: org.json.JSONException) {
        false
    }

    /** me is what the open server says of its caller at the loopback (`GET /api/v1/me`, docs/api-v1.md). */
    fun me(): JSONObject {
        val (code, body) = get("api/v1/me")
        assertEquals("GET /api/v1/me at the phone's own server", 200, code)
        return JSONObject(body)
    }

    /** keptOpen reports whether the server is open on purpose (`kept_open`): its page then asks for no first owner. */
    fun keptOpen(): Boolean = me().optBoolean("kept_open")

    /** lanAddress is the phone's own address on its network, which the LAN listener answers at and the loopback's does not: null where it has none. */
    fun lanAddress(): String? = NetworkInterface.getNetworkInterfaces().toList()
        .filter { it.isUp && !it.isLoopback }
        .flatMap { it.inetAddresses.toList() }
        .filterIsInstance<Inet4Address>()
        .firstOrNull { !it.isLoopbackAddress }
        ?.hostAddress

    /**
     * tls is what `GET /healthz` over TLS at [host] answers, the certificate not judged (this is the box's own, signed by
     * its own CA, which the phone does not hold): the status and the body, or null where no TLS answered there.
     */
    fun tls(host: String): Pair<Int, String>? {
        val trustAll = object : X509TrustManager {
            override fun checkClientTrusted(chain: Array<X509Certificate>?, authType: String?) {}

            override fun checkServerTrusted(chain: Array<X509Certificate>?, authType: String?) {}

            override fun getAcceptedIssuers(): Array<X509Certificate> = emptyArray()
        }
        val ctx = SSLContext.getInstance("TLS").apply { init(null, arrayOf(trustAll), SecureRandom()) }
        val c = URL("https://$host:$PORT/healthz").openConnection(Proxy.NO_PROXY) as HttpsURLConnection
        return try {
            c.sslSocketFactory = ctx.socketFactory
            c.hostnameVerifier = HostnameVerifier { _, _ -> true }
            c.connectTimeout = HTTP_MS
            c.readTimeout = HTTP_MS
            c.responseCode to (c.inputStream.bufferedReader().use { it.readText() })
        } catch (e: IOException) {
            null
        } finally {
            c.disconnect()
        }
    }

    /**
     * serviceRecord is the system's record of [CoreService] as `dumpsys activity services` lists it, its lines, or null where
     * the service is not running (a record under "Restarting services" is not one; the WebView's sandboxed services are listed
     * under the app's package too, and are none of this).
     */
    fun serviceRecord(): List<String>? {
        val lines = Rig.device.executeShellCommand("dumpsys activity services $PACKAGE").lines()
        val head = Pattern.compile("^\\s*\\* ServiceRecord\\{\\S+ u0 $PACKAGE/\\.CoreService\\}\\s*$")
        val at = lines.indexOfFirst { head.matcher(it).matches() }
        if (at < 0) return null
        return lines.drop(at + 1).takeWhile { it.startsWith("    ") }
    }

    /** serviceUp reports whether [CoreService] runs. */
    fun serviceUp(): Boolean = serviceRecord() != null

    /** serviceForeground reports whether [CoreService] runs as a foreground service of the type `connectedDevice` (0x10). */
    fun serviceForeground(): Boolean = serviceRecord()?.any { it.contains("isForeground=true") && it.contains("types=00000010") } == true

    /** notified reports whether the service's notification is posted, in its channel: the system's own list of what the app has posted. */
    fun notified(): Boolean = notification() != null

    /** wifiLocked reports whether the service holds its Wi-Fi lock. */
    fun wifiLocked(): Boolean = Rig.device.executeShellCommand("dumpsys wifi").contains("WifiLock{$WIFI_LOCK ")

    /** grantNotifications gives the app the notification permission, so that no dialog asks for it. */
    fun grantNotifications() {
        Rig.device.executeShellCommand("pm grant $PACKAGE android.permission.POST_NOTIFICATIONS")
    }

    /** exemptApp puts the app on the phone's list of apps that battery optimisation leaves out, so that the system's list never opens; [exemptNot] takes it off. */
    fun exemptApp() {
        Rig.device.executeShellCommand("dumpsys deviceidle whitelist +$PACKAGE")
    }

    /** exemptNot takes the app off that list again. */
    fun exemptNot() {
        Rig.device.executeShellCommand("dumpsys deviceidle whitelist -$PACKAGE")
    }

    /** settingsShown reports whether the system's Settings is in front. */
    fun settingsShown(): Boolean = Rig.device.hasObject(By.pkg(SETTINGS))

    /** leaveSettings goes back from the system's Settings, which the mode Always opens at the battery list, until the app is in front again. */
    fun leaveSettings() {
        repeat(LEAVES) {
            if (!settingsShown()) return
            Rig.device.pressBack()
            Rig.device.wait(Until.gone(By.pkg(SETTINGS)), SETTLE_MS / LEAVES)
        }
        if (settingsShown()) fail("the system's Settings stays in front after Back")
    }

    /** home sends the app to the background by the Home button, and waits until the process's lifecycle has it out of the front. */
    fun home() {
        Rig.device.pressHome()
        Wait.until("the app out of the front") { !inFront() }
    }

    /** back brings the app to the front as its icon does, and waits until the process's lifecycle has it in front. */
    fun back() {
        Rig.bringBack()
        Wait.until("the app in front") { inFront() }
    }

    /** shade opens the notification shade. */
    fun shade() {
        Rig.device.executeShellCommand("cmd statusbar expand-notifications")
    }

    /** closeShade closes it. */
    fun closeShade() {
        Rig.device.executeShellCommand("cmd statusbar collapse")
    }

    /**
     * switchOff presses the notification's "Switch off" in the shade. The shade shows the notification collapsed where other
     * apps have notifications of their own, its actions out of sight, and expands it by its arrow first.
     */
    fun switchOff() {
        val label = Rig.app.getString(R.string.core_notif_off)
        val button = By.pkg(Rig.SYSTEM_UI).clazz("android.widget.Button").desc(label)
        shade()
        if (Rig.device.wait(Until.findObject(button), SHADE_MS) == null) {
            val row = Rig.device.wait(
                Until.findObject(By.pkg(Rig.SYSTEM_UI).res(Rig.SYSTEM_UI, "expandableNotificationRow").hasDescendant(By.text(Rig.app.getString(R.string.core_notif_title)))),
                SETTLE_MS,
            )
            if (row == null) fail("no notification of the server in the shade; the system shows: ${Prompt.systemTexts()}")
            row.findObject(By.res("android", "expand_button"))?.click()
        }
        val found = Rig.device.wait(Until.findObject(button), SETTLE_MS)
        if (found == null) fail("no \"$label\" in the notification shade; the system shows: ${Prompt.systemTexts()}")
        found.click()
    }

    /**
     * sendSwitchOff sends the notification's "Switch off" command to the service as the button's own PendingIntent does, with
     * no shade: the second of a double tap, which reaches a service that is no more and starts a new one.
     */
    fun sendSwitchOff() {
        Rig.app.startService(Intent(Rig.app, CoreService::class.java).setAction(CoreService.ACTION_OFF))
    }

    /**
     * stopAll brings everything a test started to an end, whatever it came to: the mode off through the controller, the
     * core and the service waited for, the shade closed, the system's Settings left, and the exemption and the
     * notification permission as the test found them (the orchestrator's clear takes the rest).
     */
    fun stopAll() {
        if (!built) return
        runCatching { closeShade() }
        runCatching { leaveSettings() }
        runCatching { controller.setMode(CoreMode.OFF) }
        runCatching { controller.setLan(false) }
        runCatching { Wait.within(STOPPED_MS) { !listening() && !serviceUp() } }
        runCatching { exemptNot() }
    }

    /** said is what a failed test's log keeps of the server: the status, and what the system shows of the service, its notification and its lock. */
    fun said(): String = runCatching {
        "status ${status().toJson()}; service ${if (serviceUp()) "up" else "none"}; listening ${listening()}; library ${libraryLoaded()}; " +
            "wifi lock ${wifiLocked()}; notification: ${notification() ?: "none"}"
    }.getOrElse { "no status: $it" }

    /** notification is the service's notification as `dumpsys notification` lists it (its record's first line), null for none. */
    fun notification(): String? = Rig.device.executeShellCommand("dumpsys notification --noredact").lines()
        .firstOrNull { it.contains("NotificationRecord(") && it.contains("pkg=$PACKAGE ") && it.contains("channel=$CHANNEL") }?.trim()

    private const val HTTP_ERRORS = 400
    private const val LEAVES = 5
    private const val MAPS_PATH = 6
    private const val MAPS_PERMS = 4
}
