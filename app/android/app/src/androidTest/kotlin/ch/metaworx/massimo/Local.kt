// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.content.pm.PackageManager
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.ProcessLifecycleOwner
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.uiautomator.By
import androidx.test.uiautomator.Until
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import java.io.IOException
import java.net.Inet4Address
import java.net.InetSocketAddress
import java.net.NetworkInterface
import java.net.Proxy
import java.net.Socket
import java.net.URL
import java.security.GeneralSecurityException
import java.security.KeyStore
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate
import java.util.regex.Pattern
import java.util.zip.ZipFile
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLSocket
import javax.net.ssl.TrustManagerFactory
import ch.metaworx.massimo.link.Link as ServerLink

/**
 * Local is what the tests of the server on the phone (AP MobileApp v2.0, Block 7; docs/app.md, "The server on the phone")
 * look at beyond the page: the add-on "Massimo Server" that holds the server, as the system shows it (its package, its
 * process, its services, notification and Wi-Fi lock, the library of the core mapped into its process), the server at
 * `127.0.0.1:8099` as a client of it, and the app's being in front as the process's lifecycle says it. The tests run in the
 * app's process, so what they read of the add-on they read from outside it: by the shell, and as root where the shell may
 * not (the add-on's files and its process's maps).
 */
object Local {
    /** PORT is the port of the phone's own server, the add-on's. */
    const val PORT = ServerLink.PORT

    private const val SETTINGS = "com.android.settings"
    private const val LIBRARY = "libgojni.so"
    private const val CORE_LOG = "GoLog"
    private const val CHANNEL = "massimo_core"
    private const val WIFI_LOCK = "massimo:core"
    private const val CORE_SERVICE = "CoreService"
    private const val LINK_SERVICE = "LinkService"
    private const val CONNECT_MS = 1000
    private const val HTTP_MS = 5000
    private const val SETTLE_MS = 15_000L
    private const val SHADE_MS = 3000L

    /** STOPPED_MS is how long a core takes to stop at most: the core's own limit of 30 s, and some for the pass that asks it. */
    const val STOPPED_MS = 40_000L

    /**
     * NOTHING_MS is how long a test waits before it says that nothing came, where nothing ends the time the thing would
     * take (tools/app-emulator/README.md, "How a test waits"): a pass of the add-on's controller is on its worker as soon
     * as a mode changes or the app comes in front, and starts the core within a second on this emulator.
     */
    const val NOTHING_MS = 3000L

    /** ADDON is the add-on's application id, the app's own with `.server`. */
    val ADDON: String get() = ServerLink.addonOf(Rig.app.packageName)

    /** app is the app's process object, which the tests share with the app. */
    val app: MassimoApp get() = Rig.app.applicationContext as MassimoApp

    /** given reports whether the suite was given the add-on's APKs (tools/app-emulator/run.sh pushes them). */
    val given: Boolean get() = !InstrumentationRegistry.getArguments().getString("massimoServerApk").isNullOrEmpty()

    /** status is the app's own reading of the add-on, as the bridge's `core.status()` gives it. */
    fun status(): JSONObject = app.addon.status()

    /** root runs [command] on the emulator as root, which the image allows, as `su 0` does. */
    fun root(command: String): String = Rig.device.executeShellCommand("su 0 $command")

    /** kept is the choices as the add-on's settings file has them, `{}` where it has none yet. */
    fun kept(): JSONObject {
        assertTrue("the emulator's image gives no root (su 0), which the add-on's files are read with", root("id").contains("uid=0"))
        val said = root("cat /data/data/$ADDON/files/core_settings.json").trim()
        return if (said.isEmpty()) JSONObject() else JSONObject(said)
    }

    /** keptMode is the mode the settings file has, `off` where it has none. */
    fun keptMode(): String = kept().optString(ServerLink.MODE, ServerLink.MODE_OFF)

    /** installed reports whether a package of the add-on's id is installed. */
    fun installed(): Boolean = Rig.device.executeShellCommand("pm path $ADDON").startsWith("package:")

    /** signedAsApp reports whether that package is signed with the app's own key. */
    fun signedAsApp(): Boolean = Rig.app.packageManager.checkSignatures(Rig.app.packageName, ADDON) == PackageManager.SIGNATURE_MATCH

    /** install installs the APK on the emulator at [apk] as the add-on. */
    fun install(apk: String) {
        val said = Rig.device.executeShellCommand("pm install -r $apk").trim()
        assertTrue("pm install of $apk: $said", said.startsWith("Success"))
    }

    /** uninstall removes the add-on. */
    fun uninstall() {
        assertEquals("pm uninstall of the add-on", "Success", Rig.device.executeShellCommand("pm uninstall $ADDON").trim())
    }

    /** restore has the add-on as run.sh installed it, where a test took it away or put one signed with another key in its place. */
    fun restore() {
        if (installed() && signedAsApp()) return
        if (installed()) uninstall()
        install(Rig.serverApk)
    }

    /**
     * fresh makes the add-on as installed anew: its data cleared, which ends its process and takes the permissions it was
     * given, and it off the phone's list of apps that battery optimisation leaves out.
     */
    fun fresh() {
        exemptNot()
        assertEquals("pm clear of the add-on", "Success", Rig.device.executeShellCommand("pm clear $ADDON").trim())
    }

    /** built reports whether the add-on carries the core: `core.aar` was there when its APK was made. */
    val built: Boolean
        get() = ZipFile(Rig.app.packageManager.getApplicationInfo(ADDON, 0).sourceDir).use { z ->
            z.entries().asSequence().any { it.name.startsWith("lib/") && it.name.endsWith("/$LIBRARY") }
        }

    /** pid is the add-on's process, null where it is not running. */
    fun pid(): Int? = Rig.device.executeShellCommand("pidof $ADDON").trim().split(' ').firstOrNull()?.toIntOrNull()

    /** words is a text of the add-on's own resources, which its notification and screen show. */
    private fun words(name: String): String {
        val resources = Rig.app.createPackageContext(ADDON, 0).resources
        val id = resources.getIdentifier(name, "string", ADDON)
        assertTrue("the add-on has no string $name", id != 0)
        return resources.getString(id)
    }

    /**
     * libraryLoaded reports whether the core's native library is mapped into the add-on's process: it is loaded at the first
     * start alone. The library is not extracted from the APK (minSdk 26 and later), so the process maps it out of its own
     * APK, as an executable mapping that nothing else of the add-on is, and its file name is not in the line; a library that
     * is extracted shows by its name.
     */
    fun libraryLoaded(): Boolean {
        val pid = pid() ?: return false
        val maps = root("cat /proc/$pid/maps")
        assertTrue("the maps of the add-on's process $pid could not be read", maps.isNotBlank())
        return maps.lines().any { line ->
            val parts = line.trim().split(Regex("\\s+"))
            val path = parts.lastOrNull().orEmpty()
            path.endsWith(LIBRARY) || (parts.size >= MAPS_PATH && parts[1].length == MAPS_PERMS && parts[1][2] == 'x' && path.startsWith("/data/app/") && path.contains("/$ADDON-") && path.endsWith(".apk"))
        }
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

    /** lanAddress is the phone's own address on its network, which another device would call it at. */
    fun lanAddress(): String = NetworkInterface.getNetworkInterfaces().toList()
        .filter { it.isUp && !it.isLoopback }.flatMap { it.inetAddresses.toList() }
        .first { it is Inet4Address && !it.isLoopbackAddress && !it.isLinkLocalAddress }.hostAddress!!

    /**
     * tls is `GET /<path>` at [host] in TLS, trusting no authority but [ca], a certificate in PEM: the status of the answer.
     * The certificate's chain is checked, and not the names in it, which [certificateNames] gives.
     */
    fun tls(host: String, path: String, ca: String): Int = secured(host, ca) { statusLine(it, host, path).first }

    /** certificateNames are the DNS names and addresses of the certificate the server presents at [host], chained to [ca]. */
    fun certificateNames(host: String, ca: String): List<String> = secured(host, ca) { s ->
        (s.session.peerCertificates.first() as X509Certificate).subjectAlternativeNames.orEmpty().map { it[1].toString() }
    }

    // context is a TLS context that trusts no authority but [ca], a certificate in PEM.
    private fun context(ca: String): SSLContext {
        val trusted = KeyStore.getInstance(KeyStore.getDefaultType()).apply {
            load(null, null)
            setCertificateEntry("ca", CertificateFactory.getInstance("X.509").generateCertificate(ca.byteInputStream()))
        }
        val trust = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm()).apply { init(trusted) }
        return SSLContext.getInstance("TLS").apply { init(null, trust.trustManagers, null) }
    }

    // secured runs [on] over a TLS connection to [host] whose chain ends at [ca]; a socket of the factory checks the chain
    // alone, where HttpsURLConnection would check the name too.
    private fun <T> secured(host: String, ca: String, on: (SSLSocket) -> T): T {
        (context(ca).socketFactory.createSocket() as SSLSocket).use { s ->
            s.connect(InetSocketAddress(host, PORT), CONNECT_MS)
            s.soTimeout = HTTP_MS
            return on(s)
        }
    }

    /**
     * fromAnotherAddress is `GET /<path>` at [host] in plain HTTP, sent from an address that is neither the loopback nor the
     * phone's own, as a request of another device is to the server: the status of the answer and its `Location`. The address,
     * of the range for documentation, is added to the loopback interface as root for the one request.
     */
    fun fromAnotherAddress(host: String, path: String): Pair<Int, String> {
        root("ip addr add $OTHER/32 dev lo")
        try {
            Socket().use { s ->
                s.bind(InetSocketAddress(OTHER, 0))
                s.connect(InetSocketAddress(host, PORT), CONNECT_MS)
                s.soTimeout = HTTP_MS
                return statusLine(s, host, path)
            }
        } finally {
            root("ip addr del $OTHER/32 dev lo")
        }
    }

    /** plain is `GET /<path>` at [host] in plain HTTP, sent as the system sends it: the status of the answer and its `Location`. */
    fun plain(host: String, path: String): Pair<Int, String> = Socket().use { s ->
        s.connect(InetSocketAddress(host, PORT), CONNECT_MS)
        s.soTimeout = HTTP_MS
        statusLine(s, host, path)
    }

    // statusLine sends `GET /<path>` on the socket and reads the status of the answer and its Location, "" for none.
    private fun statusLine(s: Socket, host: String, path: String): Pair<Int, String> {
        s.getOutputStream().write("GET /$path HTTP/1.1\r\nHost: $host:$PORT\r\nConnection: close\r\n\r\n".toByteArray())
        val lines = s.getInputStream().bufferedReader().lineSequence().takeWhile { it.isNotEmpty() }.toList()
        val status = lines.firstOrNull()?.split(' ')?.getOrNull(1)?.toIntOrNull() ?: throw IOException("no status line: $lines")
        return status to lines.firstOrNull { it.startsWith("Location:", ignoreCase = true) }?.substringAfter(':')?.trim().orEmpty()
    }

    /** caFile is the certificate authority of the server on the phone, in PEM, read as root from the add-on's files. */
    fun caFile(): String = root("cat /data/data/$ADDON/no_backup/core/tls/ca.pem")

    /**
     * get is `GET <path>` at the loopback over TLS, as the page of the app asks the phone's server, trusting the server's own
     * certificate authority ([caFile]) and no other, its names checked; it returns the status and the body.
     */
    fun get(path: String, token: String = ""): Pair<Int, String> {
        val c = URL("https://127.0.0.1:$PORT/$path").openConnection(Proxy.NO_PROXY) as HttpsURLConnection
        c.sslSocketFactory = context(caFile()).socketFactory
        try {
            c.connectTimeout = HTTP_MS
            c.readTimeout = HTTP_MS
            if (token.isNotEmpty()) c.setRequestProperty("Authorization", "Bearer $token")
            val code = c.responseCode
            return code to ((if (code < HTTP_ERRORS) c.inputStream else c.errorStream)?.bufferedReader()?.use { it.readText() } ?: "")
        } finally {
            c.disconnect()
        }
    }

    /**
     * answers reports whether the server answers `GET /healthz` at the loopback with its `ok`; false while the server has
     * not made its certificate authority, as at its first start.
     */
    fun answers(): Boolean = try {
        if (caFile().isBlank()) {
            false
        } else {
            val (code, body) = get("healthz")
            code == 200 && JSONObject(body).optBoolean("ok")
        }
    } catch (e: GeneralSecurityException) {
        false
    } catch (e: IOException) {
        false
    } catch (e: org.json.JSONException) {
        false
    }

    /**
     * record is the system's record of the add-on's service [name] as `dumpsys activity services` lists it, its lines, or
     * null where it is not running (a record under "Restarting services" is not one).
     */
    fun record(name: String = CORE_SERVICE): List<String>? {
        val lines = Rig.device.executeShellCommand("dumpsys activity services $ADDON").lines()
        val head = Pattern.compile("^\\s*\\* ServiceRecord\\{\\S+ u0 ${Pattern.quote(ADDON)}/\\.$name\\}\\s*$")
        val at = lines.indexOfFirst { head.matcher(it).matches() }
        if (at < 0) return null
        return lines.drop(at + 1).takeWhile { it.startsWith("    ") }
    }

    /** serviceUp reports whether `CoreService` runs. */
    fun serviceUp(): Boolean = record() != null

    /** linkUp reports whether `LinkService`, the add-on's side of the link, is up: the app has bound it. */
    fun linkUp(): Boolean = record(LINK_SERVICE) != null

    /** serviceForeground reports whether `CoreService` runs as a foreground service of the type `connectedDevice` (0x10). */
    fun serviceForeground(): Boolean = record()?.any { it.contains("isForeground=true") && it.contains("types=00000010") } == true

    /** notification is the service's notification as `dumpsys notification` lists it (its record's first line), null for none. */
    fun notification(): String? = Rig.device.executeShellCommand("dumpsys notification --noredact").lines()
        .firstOrNull { it.contains("NotificationRecord(") && it.contains("pkg=$ADDON ") && it.contains("channel=$CHANNEL") }?.trim()

    /** notified reports whether the service's notification is posted, in its channel: the system's own list of what the add-on has posted. */
    fun notified(): Boolean = notification() != null

    /** wifiLocked reports whether the service holds its Wi-Fi lock. */
    fun wifiLocked(): Boolean = Rig.device.executeShellCommand("dumpsys wifi").contains("WifiLock{$WIFI_LOCK ")

    /** grantNotifications gives the add-on the notification permission, so that no dialog asks for it. */
    fun grantNotifications() {
        Rig.device.executeShellCommand("pm grant $ADDON android.permission.POST_NOTIFICATIONS")
    }

    /** exempt puts the add-on on the phone's list of apps that battery optimisation leaves out, so that the system's list never opens; [exemptNot] takes it off. */
    fun exempt() {
        Rig.device.executeShellCommand("dumpsys deviceidle whitelist +$ADDON")
    }

    /** exemptNot takes the add-on off that list again. */
    fun exemptNot() {
        Rig.device.executeShellCommand("dumpsys deviceidle whitelist -$ADDON")
    }

    /** settingsShown reports whether the system's Settings is in front. */
    fun settingsShown(): Boolean = Rig.device.hasObject(By.pkg(SETTINGS))

    /** addonShown reports whether a screen of the add-on's is in front, its setup's among them. */
    fun addonShown(): Boolean = Rig.device.hasObject(By.pkg(ADDON))

    /** inFront reports whether the app's process is in front by its lifecycle, the rule of the mode "While the app is open" (STARTED). */
    fun inFront(): Boolean {
        var started = false
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            started = ProcessLifecycleOwner.get().lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED)
        }
        return started
    }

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
        val label = words("core_notif_off")
        val button = By.pkg(Rig.SYSTEM_UI).clazz("android.widget.Button").desc(label)
        shade()
        if (Rig.device.wait(Until.findObject(button), SHADE_MS) == null) {
            val row = Rig.device.wait(
                Until.findObject(By.pkg(Rig.SYSTEM_UI).res(Rig.SYSTEM_UI, "expandableNotificationRow").hasDescendant(By.text(words("core_notif_title")))),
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
     * no shade: the second of a double tap, which reaches a service that is no more and starts a new one. As root, since the
     * service is the add-on's alone.
     */
    fun sendSwitchOff() {
        val said = root("am startservice -n $ADDON/.$CORE_SERVICE -a ch.metaworx.massimo.core.OFF")
        assertTrue("am startservice of the add-on's service: $said", !said.contains("Error"))
    }

    /** show opens the add-on's own app as the test's stranger or the launcher would: a [component] of package and class, with extras. */
    fun show(component: String, extras: String = "") {
        val said = Rig.device.executeShellCommand("am start -W -n $component $extras".trim())
        assertTrue("am start of $component: $said", !said.contains("Error"))
    }

    /** logged is what the log holds under [tag], of the process [pid] alone where one is given. */
    fun logged(tag: String, pid: Int? = null): String = Rig.device.executeShellCommand("logcat -d ${pid?.let { "--pid=$it " }.orEmpty()}-s $tag:*")

    /** coreLog is what the server in the add-on's process has logged: the core's own log goes to the log under `GoLog`. */
    fun coreLog(): String = pid()?.let { logged(CORE_LOG, it) }.orEmpty()

    /**
     * stopAll brings everything a test started to an end, whatever it came to: the mode off through the link, the core and
     * the service waited for, the shade closed, the system's Settings left, and the exemption as the test found it (the
     * next test's [fresh] takes the rest).
     */
    fun stopAll() {
        runCatching { closeShade() }
        runCatching { leaveSettings() }
        runCatching { app.addon.setMode(ServerLink.MODE_OFF) }
        runCatching { app.addon.setLan(false) }
        runCatching { Wait.within(STOPPED_MS) { !listening() && !serviceUp() } }
        runCatching { exemptNot() }
    }

    /** said is what a failed test's log keeps of the server: the app's reading of the add-on, and what the system shows of it. */
    fun said(): String = runCatching {
        "installed ${installed()}; process ${pid()}; status ${status()}; service ${if (serviceUp()) "up" else "none"}; " +
            "link ${if (linkUp()) "up" else "none"}; listening ${listening()}; wifi lock ${wifiLocked()}; notification: ${notification() ?: "none"}"
    }.getOrElse { "no status: $it" }

    private const val HTTP_ERRORS = 400
    private const val OTHER = "192.0.2.7"
    private const val LEAVES = 5
    private const val MAPS_PATH = 6
    private const val MAPS_PERMS = 4
}
