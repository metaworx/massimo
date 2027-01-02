// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import java.net.URI
import java.net.URISyntaxException
import java.net.URLEncoder

/** Who sent a message over the bridge (docs/app.md, "Where the bridge exists, and with what"). */
enum class Caller { CONNECT, SERVER, NONE }

/** Origins of the pages the shell shows, and what each may ask of the bridge. */
object Origins {
    /** The shell's own origin, WebViewAssetLoader's: the connect page's. */
    const val APP = "https://appassets.androidplatform.net"
    const val APP_HOST = "appassets.androidplatform.net"
    const val CONNECT_URL = "$APP/ui/connect.html"

    /** The connect page's fragment that opens App settings at its start (APP_HASH of src/connect/state.ts). */
    const val APP_SETTINGS = "#app-settings"

    /** settingsOf is the connect page's fragment that opens the settings of the server [id] at its start (openFromAddress of src/connect/fragment.ts). */
    fun settingsOf(id: String): String = "#settings=" + URLEncoder.encode(id, "UTF-8")

    /**
     * unreachableOf is the connect page's fragment of the server [id] whose
     * page failed to load (contract version 7; AP MobileApp, D108-A): the
     * list probes it at its start and says it does not answer, with the
     * probe's reason (unreachableFromAddress of src/connect/fragment.ts).
     */
    fun unreachableOf(id: String): String = "#unreachable=" + URLEncoder.encode(id, "UTF-8")

    /**
     * appServes reports whether the shell serves a request of [method] on
     * its own origin: GET alone. A form a page posts there would keep its
     * fragment, since shouldOverrideUrlLoading is not called for a POST
     * (byPage), so anything else is answered 405 (AP MobileApp, D73-A).
     */
    fun appServes(method: String): Boolean = method == "GET"

    /**
     * byPage is where a page's own navigation to [url] on the shell's
     * origin goes instead, or null where it goes as it is: without its
     * fragment, since what the connect page opens at its start (a server's
     * settings, App settings) is the bridge's handover alone
     * (openServerSettings, openAppSettings), never a page's own link or
     * script (AP MobileApp, D73-A). The shell's own loads, and the page
     * the WebView restores after a new appearance, are no such navigation.
     */
    fun byPage(url: String): String? {
        val at = url.indexOf('#')
        if (at < 0 || of(url) != APP) return null
        return url.substring(0, at)
    }

    /**
     * handsOn reports whether a page's navigation to another origin goes on to
     * Android. A link the app itself takes, of [Link.HOST] or `massimo:`, asks
     * to add a server, which the app does on the user's own act alone (AP
     * ServerTrust, "A link that moved"): it goes on by a tap, never by the
     * page's script alone, nor by a redirect. A server's page is not trusted to
     * keep to that. [scheme] and [host] are as Android reads the address, which
     * its intent filters match. An `otpauth:` link (a second factor's setup,
     * AP AppPages v1.4, Block 19) starts an app of the phone,
     * so it too goes on by a tap alone.
     */
    fun handsOn(scheme: String?, host: String?, tapped: Boolean, redirected: Boolean): Boolean {
        val ours = scheme.equals("massimo", ignoreCase = true) || scheme.equals("otpauth", ignoreCase = true) ||
            host?.trimEnd('.').equals(Link.HOST, ignoreCase = true)
        return !ours || (tapped && !redirected)
    }

    /** externalScheme reports whether Android is handed a link of this scheme: the web, mail and the authenticator's `otpauth:`. */
    fun externalScheme(scheme: String?): Boolean = scheme?.lowercase() in setOf("http", "https", "mailto", "otpauth")

    // about, exit and keep (contract version 7): the app's version, Exit, and Store login in a server's settings (AP MobileApp, Block 19);
    // proofStart and proofFinish, within version 7 on 0.18 and 9 on 0.19, the two messages of the password's proof Store login asks for
    // (D162-A); takeNode (version 9): the take-on of another server at a server's addresses (AP MobileApp, D164-C); backOpen
    // (version 10): whether the list's page has anything open, which its Back closes (AP AppPages v1.1, Block 3); proofSecond, secondFactor and
    // oneTimeCode, within version 10: the code of the second factor of a proof's step and the calls of the one-time code's way (Block 5)
    internal val connectCalls = setOf(
        "hello", "servers", "save", "remove", "discover", "probe", "trust", "open", "forget", "forgetAll",
        "session", "signOut", "signOutAll", "settings", "saveSettings", "about", "exit", "keep", "proofStart", "proofFinish", "takeNode", "backOpen",
        "proofSecond", "secondFactor", "oneTimeCode", "readLink", "followLink", "takeLink", "appLink",
        // within version 12 (AP ServerTrust v1.4, Block 13, D57-B): the public address a server added from the LAN may be asked to use
        "remoteOffer", "remoteAnswer",
        // within version 12 (AP ServerTrust, the link's `ca`): whether the signed answer at a link's address carries the key the link names
        "linkKey",
        // version 13 (AP AppPages v2.2, Block 31, D55-A): the sign-in by which the password confirms a new server's CA
        "signInStart", "signInFinish", "signInDrop", "signInSecond",
        // within version 13 (AP MobileApp v2.0, Block 7): the server on the phone, in the add-on "Massimo Server": the connect page alone
        "core.status", "core.setMode", "core.setLan", "core.setBoot", "core.install", "core.setup",
        "core.users", "core.createOwner", "core.setPassword", "core.setMaintenance",
        // within version 14 (AP MobileApp v2.7, Block 29): the phone server's data deleted
        "core.deleteData",
        // within version 14 (AP MobileApp v2.7, Block 27): answered once the app is in front
        "front",
    )
    // openServerSettings and openAppSettings (contract version 5) hand over to the connect page, as connect does: the server's
    // page passes no id and reads nothing of them (AP MobileApp, D73-A)
    internal val serverCalls = setOf(
        "hello", "token", "setToken", "login.status", "login.keep", "login.fingerprint", "login.off", "proof", "connect", "openServerSettings", "openAppSettings",
        // contract version 12: the codes the server took from this phone (AP AppPages v1.4, Block 17, D31-D)
        "codeTaken", "codeWasTaken",
    )

    private val ipv4 = Regex("""^(\d+)\.(\d+)\.\d+\.\d+$""")

    /**
     * of is the origin of an http or https URL, `scheme://host[:port]` with
     * the scheme's own port left out and an IPv6 address in brackets, as the
     * WebView writes one; null for any other URL.
     */
    fun of(url: String): String? {
        val u = try {
            URI(url.trim())
        } catch (e: URISyntaxException) {
            return null
        }
        val scheme = u.scheme?.lowercase() ?: return null
        if (scheme != "http" && scheme != "https") return null
        val host = u.host?.lowercase()
        if (host.isNullOrEmpty()) return null
        val port = u.port
        val usual = if (scheme == "https") 443 else 80
        return if (port == -1 || port == usual) "$scheme://$host" else "$scheme://$host:$port"
    }

    /**
     * caller is who a message from [origin] is: the connect page from the
     * shell's own origin, the opened server's page from [opened]'s; a
     * frame inside a page is nobody.
     */
    fun caller(origin: String, isMainFrame: Boolean, opened: String?): Caller {
        if (!isMainFrame) return Caller.NONE
        val o = of(origin) ?: return Caller.NONE
        return when (o) {
            APP -> Caller.CONNECT
            opened -> Caller.SERVER
            else -> Caller.NONE
        }
    }

    /**
     * isPrivateHost reports whether [host] is on the home network, as the
     * connect page's warning counts it (isPrivateHost of src/connect/addresses.ts): the
     * private IPv4 ranges (RFC 1918), loopback, link-local, IPv6 unique
     * local and link-local addresses, a .local name or a name without a dot.
     */
    fun isPrivateHost(host: String): Boolean {
        val h = host.lowercase().removePrefix("[").removeSuffix("]")
        if (h == "localhost" || h.endsWith(".local") || ('.' !in h && ':' !in h)) return true
        ipv4.matchEntire(h)?.let { m ->
            val a = m.groupValues[1].toInt()
            val b = m.groupValues[2].toInt()
            return a == 10 || a == 127 || (a == 172 && b in 16..31) || (a == 192 && b == 168) || (a == 169 && b == 254)
        }
        if (':' in h) return h == "::1" || h.startsWith("fc") || h.startsWith("fd") || Regex("^fe[89ab]").containsMatchIn(h)
        return false
    }

    /**
     * plain reports whether [url] is an address of plain HTTP, whatever its
     * host: the one rule of what the app sends to a server by itself, that is
     * without the user's own act (a tap on the server, docs/app.md, "Over
     * plain HTTP"). An address it cannot read counts as plain.
     */
    fun plain(url: String): Boolean = of(url)?.startsWith("http://") ?: true

    /**
     * numbered reports whether [url] names its host by a number, an IPv4 or
     * an IPv6 address, and not by a name; true where it has no host that
     * [URI] takes for either. A name's last label starts with no digit.
     */
    fun numbered(url: String): Boolean {
        val host = try {
            URI(url.trim()).host
        } catch (e: URISyntaxException) {
            null
        }?.lowercase()?.removeSuffix(".")
        if (host.isNullOrEmpty() || host.contains(':')) return true
        return host.substringAfterLast('.').firstOrNull()?.isDigit() != false
    }

    /**
     * byItself reports whether the app may contact the server at [url]
     * without the user's act: an `https://` address alone, never a plain
     * one, in the home network or out of it.
     */
    fun byItself(url: String): Boolean = !plain(url)

    /**
     * keyAllowed reports whether the app may send the kept key (the long-lived
     * one, not a session) to [url]: an `https://` address alone, never a plain
     * one, in the home network or out of it, whether the user's tap or the
     * page starts the login (AP ServerTrust, D26-A; docs/app.md, "The login
     * by fingerprint"). The same for making a key (AP ServerTrust, D27-A: it
     * would arrive in the clear): the one rule of every making and send of
     * the key ([ServerApi.createKey], [ServerApi.loginKey],
     * [ServerApi.revokeSelf]) and of the sign-in card's notice.
     */
    fun keyAllowed(url: String): Boolean = !plain(url)

    /**
     * plainOutside reports a plain-HTTP [url] outside the home network,
     * where the app relays the password's proof (proofStart, proofFinish);
     * an address it cannot read counts as one. It says nothing of the key:
     * that is [keyAllowed].
     */
    fun plainOutside(url: String): Boolean {
        val u = try {
            URI(url.trim())
        } catch (e: URISyntaxException) {
            return true
        }
        if (u.scheme?.lowercase() != "http") return false
        return !isPrivateHost(u.host ?: return true)
    }

    /** allowed reports whether [caller] may make [call]. */
    fun allowed(caller: Caller, call: String): Boolean = when (caller) {
        Caller.CONNECT -> call in connectCalls
        Caller.SERVER -> call in serverCalls
        Caller.NONE -> false
    }
}
