// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import org.junit.Assert.fail

/**
 * Wifi is the emulator's Wi-Fi as a test turns it off and on to change the
 * phone's network (RouteTest). The app hears of the default network alone
 * (MainActivity's default network callback, and Routes.changedNetwork's
 * comparison of the network's handle), so the turn changes what it sees only
 * where Wi-Fi is the default network: not where the phone's Wi-Fi is not
 * connected, or not yet checked and its mobile data goes first, where
 * turning it off changes nothing and no wait for it to go can come true.
 * A test takes the network only through [settled], which waits for Wi-Fi to
 * be the default, and a wait that fails says what the device's networks were
 * ([state]), not only that one did not come. The lengths are the caller's.
 * `svc wifi` drives the framework's own Wi-Fi, as a user's switch does.
 */
object Wifi {
    private val manager: ConnectivityManager get() = Rig.app.getSystemService(ConnectivityManager::class.java)

    private val TRANSPORTS = mapOf(
        NetworkCapabilities.TRANSPORT_WIFI to "Wi-Fi",
        NetworkCapabilities.TRANSPORT_CELLULAR to "cellular",
        NetworkCapabilities.TRANSPORT_ETHERNET to "Ethernet",
        NetworkCapabilities.TRANSPORT_VPN to "VPN",
        NetworkCapabilities.TRANSPORT_BLUETOOTH to "Bluetooth",
    )

    private val CAPABILITIES = mapOf(
        NetworkCapabilities.NET_CAPABILITY_INTERNET to "internet",
        NetworkCapabilities.NET_CAPABILITY_VALIDATED to "validated",
        NetworkCapabilities.NET_CAPABILITY_CAPTIVE_PORTAL to "captive portal",
    )

    /** current is the default network where it is a Wi-Fi network, and null where it is of another kind, or there is none. */
    fun current(): Network? {
        val m = manager
        val network = m.activeNetwork ?: return null
        return network.takeIf { m.getNetworkCapabilities(it)?.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) == true }
    }

    /** settled waits up to [ms] until the default network is a Wi-Fi network, and returns it; it fails, saying what the device's networks are, where it is none by then. */
    fun settled(ms: Long): Network {
        var wifi: Network? = null
        if (!Wait.within(ms) { wifi = current(); wifi != null }) {
            fail("Wi-Fi is not the default network within ${ms / 1000} s, so that turning it off would change nothing the app hears: ${state()}")
        }
        return checkNotNull(wifi)
    }

    /**
     * cycle turns Wi-Fi off and on again, as a phone leaves a network and
     * comes to one, and returns once Wi-Fi is the default network again, a
     * network of its own handle: the app was told of the loss and of the
     * coming and chooses its way anew. It waits up to [ms] for each step.
     * Where Wi-Fi does not go, it is turned on again before the failure goes
     * on, so that the next test has its network.
     */
    fun cycle(ms: Long) {
        val wifi = settled(ms)
        try {
            off(wifi, ms)
        } catch (e: Throwable) {
            runCatching { on(ms) }
            throw e
        }
        on(ms)
    }

    /** off turns Wi-Fi off, and waits up to [ms] until the default network is another than [wifi], or none. */
    fun off(wifi: Network, ms: Long) {
        Rig.say("Wi-Fi off: ${state()}")
        Rig.device.executeShellCommand("svc wifi disable")
        if (!Wait.within(ms) { manager.activeNetwork != wifi }) {
            fail("Wi-Fi stayed the default network within ${ms / 1000} s of svc wifi disable: ${state()}")
        }
    }

    /** on turns Wi-Fi on, and waits up to [ms] until it is the default network again. */
    fun on(ms: Long) {
        Rig.say("Wi-Fi on: ${state()}")
        Rig.device.executeShellCommand("svc wifi enable")
        if (!Wait.within(ms) { current() != null }) {
            fail("Wi-Fi is not the default network again within ${ms / 1000} s of svc wifi enable: ${state()}")
        }
    }

    /**
     * state says what the device's networks are, as a failure names them:
     * the default one, each network's transports and the capabilities that
     * say whether it carries traffic and was checked, and the framework's
     * word on Wi-Fi, read as the shell does. No wait depends on it, and it
     * fails nothing: a failure's message is no place for another.
     */
    fun state(): String = try {
        val m = manager
        val default = m.activeNetwork
        @Suppress("DEPRECATION")
        val all = m.allNetworks.joinToString("; ") { "$it ${describe(m.getNetworkCapabilities(it))}" }.ifEmpty { "none" }
        val first = default?.let { "$it ${describe(m.getNetworkCapabilities(it))}" } ?: "none"
        "the default network is $first; the device's networks are $all; the framework says of Wi-Fi: ${framework()}"
    } catch (e: RuntimeException) {
        "the device's networks were not read: $e"
    }

    private fun describe(c: NetworkCapabilities?): String {
        if (c == null) return "(gone)"
        val transports = TRANSPORTS.filterKeys { c.hasTransport(it) }.values.joinToString("+").ifEmpty { "no transport" }
        val capabilities = CAPABILITIES.entries.joinToString(" ") { (capability, name) -> if (c.hasCapability(capability)) name else "not $name" }
        return "($transports, $capabilities)"
    }

    private fun framework(): String = runCatching {
        Rig.device.executeShellCommand("cmd wifi status").lineSequence().map { it.trim() }.filter { it.isNotEmpty() }.take(2).joinToString("; ")
    }.getOrNull().orEmpty().ifEmpty { "nothing" }
}
