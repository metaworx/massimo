// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

class OriginsTest {
    // A page hands a link the app takes on to Android by a tap alone (AP ServerTrust, "A link that moved"): the add
    // question never comes of a page's script or of a redirect; an `otpauth:` link of a second factor's setup is held to
    // the same tap (AP AppPages v1.4, Block 19).
    @Test
    fun aLinkThatAddsAServerNeedsATap() {
        for ((scheme, host) in listOf("https" to Link.HOST, "https" to "APP.Massimo.Metaworx.CH", "https" to Link.HOST + ".", "massimo" to null, "MASSIMO" to "add", "otpauth" to "totp", "OTPAUTH" to "totp")) {
            val at = "$scheme $host"
            assertEquals(at, true, Origins.handsOn(scheme, host, tapped = true, redirected = false))
            assertEquals("$at, by a script", false, Origins.handsOn(scheme, host, tapped = false, redirected = false))
            assertEquals("$at, by a redirect", false, Origins.handsOn(scheme, host, tapped = false, redirected = true))
            assertEquals("$at, by a redirect after a tap", false, Origins.handsOn(scheme, host, tapped = true, redirected = true))
        }
        // any other goes on as it did
        for ((scheme, host) in listOf("https" to "example.org", "https" to "massimo.metaworx.ch", "mailto" to null)) {
            assertEquals("$scheme $host", true, Origins.handsOn(scheme, host, tapped = false, redirected = true))
        }
    }

    // Android is handed the web, mail and the authenticator's link, and no other scheme.
    @Test
    fun externalSchemesAreTheWebMailAndOtpauth() {
        for (scheme in listOf("http", "https", "mailto", "otpauth", "OTPAUTH")) assertEquals(scheme, true, Origins.externalScheme(scheme))
        for (scheme in listOf("javascript", "intent", "file", "massimo", "content", "")) assertEquals(scheme, false, Origins.externalScheme(scheme))
        assertEquals("a missing scheme", false, Origins.externalScheme(null))
    }

    // The bridge's script defines the calls Origins lets each page make, no more and no fewer: a call in the list alone
    // passes every test of the pages, whose fake bridge defines its own, and does nothing in the app. "hello" is the
    // script's own message, no call of window.massimo.
    @Test
    fun theScriptDefinesTheCallsOfEachPage() {
        val script = File("src/main/res/raw/bridge.js").readText()
        val connect = script.substringAfter("if (kind === \"connect\") {").substringBefore("} else {")
        val server = script.substringAfter("if (kind === \"connect\") {").substringAfter("} else {").substringBefore("Object.defineProperty")
        fun calls(part: String) = Regex("""call\("([A-Za-z.]+)"""").findAll(part).map { it.groupValues[1] }.toSortedSet()
        assertEquals((Origins.connectCalls - "hello").toSortedSet(), calls(connect))
        assertEquals((Origins.serverCalls - "hello").toSortedSet(), calls(server))
    }

    @Test
    fun originOfAUrl() {
        assertEquals("https://massimo.example.net", Origins.of("https://Massimo.Example.net/"))
        assertEquals("https://massimo.example.net", Origins.of("https://massimo.example.net:443/ui/"))
        assertEquals("http://massimo.example.net", Origins.of("http://massimo.example.net:80/"))
        assertEquals("http://192.168.1.20:8099", Origins.of("http://192.168.1.20:8099/"))
        assertEquals("https://[fd00::20]:8443", Origins.of("https://[fd00::20]:8443/"))
        assertEquals(Origins.APP, Origins.of(Origins.CONNECT_URL))
    }

    @Test
    fun plainHttpIsNeverContactedByItself() {
        // AP ServerTrust, Block 1: the one rule of what the app sends without the user's act
        for (u in listOf("http://massimo.example.net/", "http://192.168.1.20:8099/", "http://10.0.0.5/massimo/", "http://[fd00::20]:8099/", "HTTP://Massimo.Example.net/", "http://massimo.local/")) {
            assertTrue(u, Origins.plain(u))
            assertFalse(u, Origins.byItself(u))
        }
        for (u in listOf("https://massimo.example.net/", "https://192.168.1.20:8099/", "https://[fd00::20]:8443/", "HTTPS://Massimo.Example.net/")) {
            assertFalse(u, Origins.plain(u))
            assertTrue(u, Origins.byItself(u))
        }
        // an address that cannot be read counts as plain, as for plainOutside
        for (u in listOf("", "massimo.example.net", "ftp://massimo.example.net/", "http://", "https://[bad")) {
            assertTrue(u, Origins.plain(u))
            assertFalse(u, Origins.byItself(u))
        }
    }

    @Test
    fun noOriginButOfHttp() {
        assertNull(Origins.of("ftp://massimo.example.net/"))
        assertNull(Origins.of("file:///data/local/tmp/x.html"))
        assertNull(Origins.of("about:blank"))
        assertNull(Origins.of("not a url"))
        assertNull(Origins.of("http:///nohost"))
    }

    @Test
    fun callerByOrigin() {
        val opened = "http://192.168.1.20:8099"
        assertEquals(Caller.CONNECT, Origins.caller(Origins.APP, true, opened))
        assertEquals(Caller.SERVER, Origins.caller(opened, true, opened))
        assertEquals(Caller.SERVER, Origins.caller("http://192.168.1.20:8099/", true, opened))
        assertEquals(Caller.NONE, Origins.caller("http://192.168.1.21:8099", true, opened))
        assertEquals(Caller.NONE, Origins.caller("http://192.168.1.20:8099", true, null))
        // A frame inside a page is nobody, the shell's own included.
        assertEquals(Caller.NONE, Origins.caller(Origins.APP, false, opened))
        assertEquals(Caller.NONE, Origins.caller(opened, false, opened))
        assertEquals(Caller.NONE, Origins.caller("null", true, opened))
    }

    @Test
    fun whoMayCallWhat() {
        val connect = listOf("servers", "save", "remove", "discover", "probe", "trust", "open", "forget", "forgetAll")
        // contract version 3: the sessions the app holds, and its settings
        val v3 = listOf("session", "signOut", "signOutAll", "settings", "saveSettings")
        // contract version 7: the app's version, Exit and Store login (AP MobileApp, Block 19), with the two messages of the
        // password's proof Store login may ask for (D162-A, within version 7 on 0.18 and 9 on 0.19), the connect page's alone
        val v7 = listOf("about", "exit", "keep", "proofStart", "proofFinish")
        // contract version 9: the take-on of another server at a server's addresses (AP MobileApp, D164-C)
        val v9 = listOf("takeNode")
        // contract version 10: whether the list's page has anything open, which the app's Back follows (AP AppPages v1.1, Block 3)
        val v10 = listOf("backOpen")
        // within version 10: the code of the second factor of a proof's step, and the one-time code's way (AP AppPages v1.1, Block 5)
        val second = listOf("proofSecond", "secondFactor", "oneTimeCode")
        // contract version 12: the link that adds a server (AP ServerTrust, Block 10)
        val v12 = listOf("readLink", "followLink", "takeLink", "appLink")
        // version 13: the sign-in by which the password confirms a new server's CA (AP AppPages v2.2, Block 31)
        val signIn = listOf("signInStart", "signInFinish", "signInDrop", "signInSecond")
        for (call in connect + v3 + v7 + v9 + v10 + second + v12 + signIn) {
            assertTrue(call, Origins.allowed(Caller.CONNECT, call))
            assertFalse(call, Origins.allowed(Caller.SERVER, call))
        }
        // contract version 5: the server's page hands over to this server's settings and the app's, on the connect page
        // contract version 12: the codes the server took from this phone, the server's page's alone (AP AppPages v1.4, Block 17, D31-D)
        for (call in listOf("token", "setToken", "login.status", "login.keep", "login.fingerprint", "connect", "openServerSettings", "openAppSettings", "codeTaken", "codeWasTaken")) {
            assertFalse(call, Origins.allowed(Caller.CONNECT, call))
            assertTrue(call, Origins.allowed(Caller.SERVER, call))
        }
        // the switch of the phone's server's maintenance mode: the connect page's alone
        assertTrue(Origins.allowed(Caller.CONNECT, "core.setMaintenance"))
        assertFalse(Origins.allowed(Caller.SERVER, "core.setMaintenance"))
        assertFalse(Origins.allowed(Caller.NONE, "core.setMaintenance"))
        assertTrue(Origins.allowed(Caller.CONNECT, "front"))
        assertFalse(Origins.allowed(Caller.SERVER, "front"))
        assertTrue(Origins.allowed(Caller.CONNECT, "core.deleteData"))
        assertFalse(Origins.allowed(Caller.SERVER, "core.deleteData"))
        assertFalse(Origins.allowed(Caller.NONE, "core.deleteData"))
        assertTrue(Origins.allowed(Caller.CONNECT, "hello"))
        assertTrue(Origins.allowed(Caller.SERVER, "hello"))
        for (call in listOf("hello", "servers", "token", "anything")) assertFalse(call, Origins.allowed(Caller.NONE, call))
        assertFalse(Origins.allowed(Caller.CONNECT, "anything"))
    }

    @Test
    fun theConnectPagesFragments() {
        // what the connect page opens at its start (src/connect/): a server's settings by its id, and App settings
        assertEquals("#settings=0123456789abcdef01234567", Origins.settingsOf("0123456789abcdef01234567"))
        assertEquals("#settings=a%26b%23c", Origins.settingsOf("a&b#c"))
        assertEquals("#app-settings", Origins.APP_SETTINGS)
        // contract version 7: the server whose page failed to load (AP MobileApp, D108-A)
        assertEquals("#unreachable=0123456789abcdef01234567", Origins.unreachableOf("0123456789abcdef01234567"))
        assertEquals("#unreachable=a%26b%23c", Origins.unreachableOf("a&b#c"))
    }

    @Test
    fun aPagesOwnWayToTheListCarriesNoFragment() {
        // the settings the list opens at its start are the bridge's handover alone
        assertEquals(Origins.CONNECT_URL, Origins.byPage(Origins.CONNECT_URL + "#settings=0123456789abcdef01234567"))
        assertEquals(Origins.CONNECT_URL, Origins.byPage(Origins.CONNECT_URL + Origins.APP_SETTINGS))
        assertEquals(Origins.CONNECT_URL, Origins.byPage(Origins.CONNECT_URL + Origins.unreachableOf("0123456789abcdef01234567")))
        assertNull("the list alone goes as it is", Origins.byPage(Origins.CONNECT_URL))
        assertNull("another origin is not the shell's", Origins.byPage("https://massimo.example.net/#settings=x"))
        // a form posted to the list keeps its fragment past shouldOverrideUrlLoading: the shell serves GET alone
        assertTrue(Origins.appServes("GET"))
        for (m in listOf("POST", "PUT", "DELETE", "HEAD", "OPTIONS", "get")) assertFalse(m, Origins.appServes(m))
    }

    @Test
    fun theHomeNetwork() {
        for (h in listOf("192.168.1.20", "10.0.0.5", "172.16.0.1", "172.31.255.1", "127.0.0.1", "169.254.1.1", "localhost", "massimo.local", "box",
            "[::1]", "fd00::1", "[fe80::1]")) {
            assertTrue(h, Origins.isPrivateHost(h))
        }
        for (h in listOf("172.32.0.1", "8.8.8.8", "massimo.example.net", "2001:db8::1")) assertFalse(h, Origins.isPrivateHost(h))
    }

    @Test
    fun theKeyGoesOverHttpsAlone() {
        // AP ServerTrust, D26-A: the home network's private ranges are no exception
        for (u in listOf("http://massimo.example.net/", "http://8.8.8.8:8099/", "http://192.168.1.20:8099/", "http://10.0.0.5/massimo/",
            "http://[fd00::20]:8099/", "http://127.0.0.1:8099/", "http://massimo.local/", "http://box/", "", "http://bad host/")) {
            assertFalse(u, Origins.keyAllowed(u))
        }
        for (u in listOf("https://massimo.example.net/", "https://192.168.1.20:8099/", "https://[fd00::20]:8443/", "HTTPS://Massimo.Example.net/")) {
            assertTrue(u, Origins.keyAllowed(u))
        }
    }

    @Test
    fun theProofsRuleIsPlainHttpOutsideTheHomeNetwork() {
        assertTrue(Origins.plainOutside("http://massimo.example.net/"))
        assertTrue(Origins.plainOutside("http://8.8.8.8:8099/"))
        assertFalse(Origins.plainOutside("http://192.168.1.20:8099/"))
        assertFalse(Origins.plainOutside("https://massimo.example.net/"))
        assertFalse(Origins.plainOutside("http://[fd00::1]:8099/"))
        assertTrue(Origins.plainOutside("http://bad host/"))
    }

    @Test
    fun anAddressWrittenAsANumberIsTold() {
        for (url in listOf(
            "https://192.168.1.20:8099/", "https://192.168.1.20./", "https://[2001:db8::1]/", "https://[::1]:8099/",
            "https://2130706433/", "https://0x7f.0.0.0x1/", "not an address",
        )) {
            assertTrue(url, Origins.numbered(url))
        }
        for (url in listOf("https://massimo.example.net/", "https://massimo.local:8099/", "https://localhost/", "https://box7/", "https://1.massimo.home.arpa/")) {
            assertFalse(url, Origins.numbered(url))
        }
    }
}
