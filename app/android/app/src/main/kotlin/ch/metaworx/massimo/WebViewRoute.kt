// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.annotation.SuppressLint
import android.content.Context
import android.net.ConnectivityManager
import android.net.Network
import androidx.core.content.ContextCompat
import androidx.webkit.ProxyConfig
import androidx.webkit.ProxyController
import androidx.webkit.WebViewFeature
import java.net.InetAddress
import java.net.Socket

/**
 * WebViewOverride points the app's WebViews at a proxy of the app's on the
 * loopback (AP ServerTrust, Block 13), for the page's host alone where the
 * WebView can limit it (a reverse bypass list), else for all of it, the
 * proxy refusing every other place. It holds for the process, and the app's
 * own requests take no notice of it. A WebView without it has no ways.
 */
class WebViewOverride(private val context: Context) : ProxyOverride {
    override val supported: Boolean
        get() = runCatching { WebViewFeature.isFeatureSupported(WebViewFeature.PROXY_OVERRIDE) }.getOrDefault(false)

    @SuppressLint("RequiresFeature") // asked by supported, before a proxy is made
    override fun set(port: Int, host: String, done: () -> Unit) {
        // every scheme: a WebSocket of a page's to 127.0.0.1 is one the app sees no request of
        val config = ProxyConfig.Builder().addProxyRule("${RouteProxy.LOOPBACK}:$port")
        if (WebViewFeature.isFeatureSupported(WebViewFeature.PROXY_OVERRIDE_REVERSE_BYPASS)) {
            // what goes through the proxy: the server's host, and 127.0.0.1, which the WebView reaches directly unasked
            config.setReverseBypassEnabled(true)
            config.addBypassRule(host)
            config.addBypassRule(RouteProxy.LOOPBACK)
        } else {
            config.removeImplicitRules() // all goes through the proxy, 127.0.0.1 among it
        }
        ProxyController.getInstance().setProxyOverride(config.build(), ContextCompat.getMainExecutor(context)) { done() }
    }

    @SuppressLint("RequiresFeature")
    override fun clear(done: () -> Unit) {
        ProxyController.getInstance().clearProxyOverride(ContextCompat.getMainExecutor(context)) { done() }
    }
}

/** DeviceNet is a network of the phone's, whose names it resolves and whose sockets end with it. */
class DeviceNet(private val network: Network, private val manager: ConnectivityManager) : Net {
    override val key: Any get() = network

    override val facts: NetFacts
        get() {
            val links = runCatching { manager.getLinkProperties(network) }.getOrNull() ?: return NetFacts()
            val ranges = links.linkAddresses.map { LinkRange(it.address, it.prefixLength) }
            return NetFacts(ranges, links.routes.filter { it.isDefaultRoute }.mapNotNull { it.gateway })
        }

    override fun addresses(host: String): Array<InetAddress> = network.getAllByName(host)

    override fun socket(): Socket = network.socketFactory.createSocket()

    companion object {
        /** current is the phone's default network, null for none. */
        fun current(context: Context): DeviceNet? = runCatching {
            context.getSystemService(ConnectivityManager::class.java)?.let { m -> m.activeNetwork?.let { DeviceNet(it, m) } }
        }.getOrNull()
    }
}
