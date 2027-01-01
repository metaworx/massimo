// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File

class ServerStoreTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private fun file() = File(tmp.root, "servers.json")

    private fun input(vararg kv: Pair<String, Any>) = JSONObject().apply { kv.forEach { (k, v) -> put(k, v) } }

    private fun refused(text: Int, block: () -> Unit) {
        try {
            block()
            fail("not refused")
        } catch (e: BridgeException) {
            assertEquals(text, e.text)
        }
    }

    @Test
    fun saveAddsInOrderWithAnId() {
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "node" to "node-a", "lan" to "http://192.168.1.20:8099/", "ask" to "return"))
        val b = st.save(input("name" to "Cabin", "remote" to "https://massimo.example.net/"))
        assertTrue(a.id.isNotEmpty())
        assertNotEquals(a.id, b.id)
        assertEquals(listOf("Home", "Cabin"), st.list().map { it.name })
        assertEquals("node-a", a.node)
        assertEquals(Server.ASK_RETURN, a.ask)
        assertEquals(Server.ASK_START, b.ask) // the choice until the user makes one
        assertEquals("", a.fp)
    }

    @Test
    fun saveReplacesInPlaceAndKeepsThePin() {
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "lan" to "http://192.168.1.20:8099/"))
        st.save(input("name" to "Cabin", "lan" to "http://192.168.1.21:8099/"))
        val fp = Fingerprint.of(byteArrayOf(7))
        st.trust(a.id, fp)
        val again = st.save(input("id" to a.id, "name" to "House", "lan" to "https://192.168.1.20:8443/", "fp" to "ignored"))
        assertEquals(a.id, again.id)
        assertEquals(fp, again.fp)
        assertEquals(listOf("House", "Cabin"), st.list().map { it.name })
    }

    @Test
    fun saveOfAnUnknownIdIsRefused() {
        refused(R.string.err_no_server) { ServerStore(file()).save(input("id" to "nope", "lan" to "http://192.168.1.20/")) }
    }

    @Test
    fun addressesAreChecked() {
        val st = ServerStore(file())
        refused(R.string.err_no_address) { st.save(input("name" to "x")) }
        for (bad in listOf(
            "http://192.168.1.20:8099",
            "https://user@massimo.example.net/",
            "https://massimo.example.net/?x=1",
            "https://massimo.example.net/#top",
            "ftp://massimo.example.net/",
            "https://appassets.androidplatform.net/",
            "massimo.example.net/",
        )) {
            refused(R.string.err_bad_address) { st.save(input("lan" to bad)) }
        }
        assertEquals("https://massimo.example.net/massimo/", ServerStore.address(" https://massimo.example.net/massimo/ "))
        assertEquals("", ServerStore.address(""))
    }

    @Test
    fun aServerWithoutANameIsNamedByItsHost() {
        val s = ServerStore(file()).save(input("name" to "  ", "remote" to "https://massimo.example.net/"))
        assertEquals("massimo.example.net", s.name)
    }

    @Test
    fun valuesOfTheWrongTypeAreNone() {
        val st = ServerStore(file())
        val s = st.save(input("name" to 3, "lan" to "http://192.168.1.20/", "ask" to "sometimes", "node" to JSONObject.NULL))
        assertEquals("192.168.1.20", s.name)
        assertEquals("", s.node)
        assertEquals(Server.ASK_START, s.ask)
        // A choice the page sends that is none keeps the one saved.
        val r = st.save(input("id" to s.id, "lan" to "http://192.168.1.20/", "ask" to "logout"))
        assertEquals(Server.ASK_LOGOUT, st.save(input("id" to r.id, "lan" to "http://192.168.1.20/", "ask" to 7)).ask)
    }

    @Test
    fun removeForgets() {
        val st = ServerStore(file())
        val a = st.save(input("lan" to "http://192.168.1.20/"))
        st.remove(a.id)
        st.remove("never-there")
        assertTrue(st.list().isEmpty())
        assertNull(st.get(a.id))
    }

    @Test
    fun trustTakesFingerprintsAlone() {
        val st = ServerStore(file())
        val a = st.save(input("lan" to "https://192.168.1.20:8443/"))
        refused(R.string.err_bad_fp) { st.trust(a.id, "not one") }
        refused(R.string.err_no_server) { st.trust("nope", Fingerprint.of(byteArrayOf(1))) }
        val fp = Fingerprint.of(byteArrayOf(1))
        st.trust(a.id, fp.removePrefix("SHA256:").lowercase().replace(":", ""))
        assertEquals(fp, st.get(a.id)?.fp)
    }

    @Test
    fun theFileKeepsThemAcrossStarts() {
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "lan" to "http://192.168.1.20:8099/", "push" to true))
        st.trust(a.id, Fingerprint.of(byteArrayOf(3)))
        assertEquals(st.list(), ServerStore(file()).list())
        assertFalse(File(file().path + ".new").exists())
    }

    @Test
    fun aFileItCannotReadIsKeptAside() {
        file().writeText("{ not json")
        val st = ServerStore(file())
        assertTrue(st.list().isEmpty())
        assertTrue(File(file().path + ".bad").isFile)
    }

    @Test
    fun oneServerAtMostOpensAtStart() {
        val st = ServerStore(file())
        assertNull("an empty list opens the list", st.atStart())
        val a = st.save(input("name" to "Home", "lan" to "http://192.168.1.20:8099/"))
        assertTrue("the first server added opens at start (D43-A)", a.start)
        val b = st.save(input("name" to "Cabin", "lan" to "http://192.168.1.21:8099/", "start" to false))
        assertFalse(b.start)
        assertEquals(a.id, st.atStart()?.id)
        // Turning it on at one turns it off at the other.
        st.save(input("id" to b.id, "name" to "Cabin", "lan" to "http://192.168.1.21:8099/", "start" to true))
        assertEquals(listOf(false, true), st.list().map { it.start })
        assertEquals(b.id, ServerStore(file()).atStart()?.id)
        // A save without it turns it off: the page sends the whole server.
        st.save(input("id" to b.id, "name" to "Cabin", "lan" to "http://192.168.1.21:8099/"))
        assertNull(st.atStart())
        // A file with two marked keeps the first.
        file().writeText(
            "[{\"id\":\"a\",\"lan\":\"http://192.168.1.20/\",\"start\":true},{\"id\":\"b\",\"lan\":\"http://192.168.1.21/\",\"start\":true}]",
        )
        assertEquals(listOf(true, false), ServerStore(file()).list().map { it.start })
    }

    @Test
    fun trustNotesWhen() {
        var now = "2026-11-20T12:00:00Z"
        val st = ServerStore(file()) { now }
        val a = st.save(input("lan" to "https://192.168.1.20:8443/"))
        assertEquals("", a.trustedAt)
        st.trust(a.id, Fingerprint.of(byteArrayOf(1)))
        assertEquals("2026-11-20T12:00:00Z", st.get(a.id)?.trustedAt)
        now = "2026-11-21T08:30:00Z"
        st.trust(a.id, Fingerprint.of(byteArrayOf(2)))
        assertEquals("a new certificate trusted, a new time", "2026-11-21T08:30:00Z", st.get(a.id)?.trustedAt)
        // kept across a save, which the page cannot change it by, and a start
        st.save(input("id" to a.id, "lan" to "https://192.168.1.20:8443/", "trusted_at" to "never"))
        assertEquals("2026-11-21T08:30:00Z", ServerStore(file()).get(a.id)?.trustedAt)
        assertTrue(Regex("""^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$""").matches(ServerStore.nowUtc()))
    }

    @Test
    fun thePageSeesTheSessionTheFileDoesNot() {
        val st = ServerStore(file())
        // a page that sent the field with a save: it is not kept (`capabilities` is read only)
        val a = st.save(input("name" to "Home", "lan" to "http://192.168.1.20:8099/", "capabilities" to JSONArray(listOf("read"))))
        val page = a.toJson("anna", "bob", 46)
        assertEquals("anna", page.getString("login"))
        assertEquals("the kept login's key (contract version 5)", 46L, page.getLong("login_key"))
        assertEquals("bob", page.getString("session"))
        assertEquals(true, page.get("start"))
        assertEquals("", page.getString("trusted_at"))
        assertTrue("no session checked is null", a.toJson().isNull("session"))
        assertEquals("no login kept, no key", 0L, a.toJson("", null, 46).getLong("login_key"))
        assertEquals("a key not known", 0L, a.toJson("anna").getLong("login_key"))
        // how a tap opens it (`opening`, within bridge version 10): given by the bridge, never kept in the file
        assertFalse("none unless given", a.toJson().has("opening"))
        assertEquals("ask", a.toJson("anna", "bob", 46, true, "ask").getString("opening"))
        // what the checked session may do (`capabilities`, AP AppPages v1.4, Block 20): read only, absent for none checked, never kept
        assertFalse("absent for a session not checked", a.toJson("anna", "bob").has("capabilities"))
        assertEquals(listOf("read", "log"), a.toJson("anna", "bob", 0, false, "", listOf("read", "log")).getJSONArray("capabilities").let { j -> (0 until j.length()).map { j.getString(it) } })
        assertEquals("an empty list is still checked", 0, a.toJson("anna", "bob", 0, false, "", emptyList()).getJSONArray("capabilities").length())
        val kept = file().readText()
        assertFalse(kept.contains("opening"))
        assertFalse(kept.contains("capabilities"))
        assertFalse("nor after a re-read", ServerStore(file()).get(a.id)!!.toJson().has("capabilities"))
        assertFalse(kept.contains("session"))
        assertFalse(kept.contains("login"))
        assertTrue(kept.contains("\"start\":true"))
    }

    @Test
    fun versionOnesSwitchIsTakenOnce() {
        // A file of version 1, one server with "Ask for my fingerprint or PIN" on.
        file().writeText(
            "[{\"id\":\"a\",\"name\":\"Home\",\"lan\":\"http://192.168.1.20/\",\"biometric\":true}," +
                "{\"id\":\"b\",\"name\":\"Cabin\",\"lan\":\"http://192.168.1.21/\",\"biometric\":false}]",
        )
        val st = ServerStore(file())
        assertEquals(setOf("a"), st.takeLegacy())
        assertEquals(emptySet<String>(), st.takeLegacy())
        assertEquals(Server.ASK_START, st.get("a")!!.ask)
        assertFalse(file().readText().contains("biometric"))
        assertEquals(emptySet<String>(), ServerStore(file()).takeLegacy())
        val json = st.get("a")!!.toJson("anna")
        assertEquals("anna", json.getString("login"))
        assertEquals("start", json.getString("ask"))
        assertFalse(json.has("biometric"))
    }

    @Test
    fun keysLeftAreKeptUntilRevoked() {
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "lan" to "http://192.168.1.20:8099/"))
        assertTrue(a.unrevoked.isEmpty())
        assertEquals("[]", a.toJson().getJSONArray("unrevoked").toString())
        assertTrue(st.leave(a.id, "anna", 42))
        assertTrue("noted already, once", st.leave(a.id, "anna", 42))
        assertTrue(st.leave(a.id, "bob", 7))
        assertFalse("no id", st.leave(a.id, "anna", 0))
        assertFalse("no user", st.leave(a.id, "", 9))
        assertFalse("no server", st.leave("gone", "anna", 5))
        assertEquals(listOf(KeyLeft("anna", 42), KeyLeft("bob", 7)), st.get(a.id)!!.unrevoked)
        val page = st.get(a.id)!!.toJson()
        val shown = page.getJSONArray("unrevoked")
        assertEquals(listOf("anna" to 42L, "bob" to 7L), (0 until shown.length()).map { shown.getJSONObject(it).let { k -> k.getString("user") to k.getLong("id") } })
        // kept across a start and by a save from the page, which cannot set them
        assertEquals(listOf(KeyLeft("anna", 42), KeyLeft("bob", 7)), ServerStore(file()).get(a.id)!!.unrevoked)
        val saved = st.save(input("id" to a.id, "name" to "House", "lan" to "http://192.168.1.20:8099/", "unrevoked" to org.json.JSONArray()))
        assertEquals(2, saved.unrevoked.size)
        st.revoked(a.id, listOf(KeyLeft("anna", 42), KeyLeft("anna", 99)))
        assertEquals(listOf(KeyLeft("bob", 7)), ServerStore(file()).get(a.id)!!.unrevoked)
        // another node: those keys are another server's
        val moved = st.save(input("id" to a.id, "name" to "House", "node" to "node-b", "lan" to "http://192.168.1.20:8099/"))
        assertTrue(moved.unrevoked.isEmpty())
        // a file's key that is no key is left out
        file().writeText("""[{"id":"a","name":"Home","lan":"http://192.168.1.20/","unrevoked":[{"user":"anna","id":3},{"user":"","id":4},{"id":5},"x"]}]""")
        assertEquals(listOf(KeyLeft("anna", 3)), ServerStore(file()).get("a")!!.unrevoked)
    }

    @Test
    fun sessionsLeftAreKeptUntilEnded() {
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "lan" to "http://192.168.1.20:8099/"))
        assertTrue(a.unended.isEmpty())
        assertEquals("[]", a.toJson().getJSONArray("unended").toString())
        assertTrue(st.leaveSession(a.id, "anna", 7))
        assertTrue("noted already, once", st.leaveSession(a.id, "anna", 7))
        assertTrue(st.leaveSession(a.id, "bob", 9))
        assertFalse("no id, never learnt", st.leaveSession(a.id, "anna", 0))
        assertFalse("no user", st.leaveSession(a.id, "", 8))
        assertFalse("no server", st.leaveSession("gone", "anna", 5))
        assertEquals(listOf(SessionLeft("anna", 7), SessionLeft("bob", 9)), st.get(a.id)!!.unended)
        // when it was made, kept beside it across a start
        assertTrue(st.leaveSession(a.id, "carl", 11, "2026-11-20T10:00:11Z"))
        assertEquals(SessionLeft("carl", 11, "2026-11-20T10:00:11Z"), ServerStore(file()).get(a.id)!!.unended.last())
        assertEquals("2026-11-20T10:00:11Z", st.get(a.id)!!.toJson().getJSONArray("unended").getJSONObject(2).getString("created_at"))
        st.ended(a.id, listOf(SessionLeft("carl", 11, "2026-11-20T10:00:11Z")))
        assertTrue("apart from the keys left", st.get(a.id)!!.unrevoked.isEmpty())
        val shown = st.get(a.id)!!.toJson().getJSONArray("unended")
        assertEquals(listOf("anna" to 7L, "bob" to 9L), (0 until shown.length()).map { shown.getJSONObject(it).let { k -> k.getString("user") to k.getLong("id") } })
        // kept across a start and by a save from the page, which cannot set them
        assertEquals(listOf(SessionLeft("anna", 7), SessionLeft("bob", 9)), ServerStore(file()).get(a.id)!!.unended)
        val saved = st.save(input("id" to a.id, "name" to "House", "lan" to "http://192.168.1.20:8099/", "unended" to org.json.JSONArray()))
        assertEquals(2, saved.unended.size)
        st.ended(a.id, listOf(SessionLeft("anna", 7), SessionLeft("anna", 99)))
        assertEquals(listOf(SessionLeft("bob", 9)), ServerStore(file()).get(a.id)!!.unended)
        // another node: those sessions are another server's
        val moved = st.save(input("id" to a.id, "name" to "House", "node" to "node-b", "lan" to "http://192.168.1.20:8099/"))
        assertTrue(moved.unended.isEmpty())
        // a file's session that is no session is left out
        file().writeText("""[{"id":"a","name":"Home","lan":"http://192.168.1.20/","unended":[{"user":"anna","id":3,"created_at":"2026-11-20T10:00:03Z"},{"user":"","id":4},{"id":5},"x"]}]""")
        assertEquals(listOf(SessionLeft("anna", 3, "2026-11-20T10:00:03Z")), ServerStore(file()).get("a")!!.unended)
    }

    @Test
    fun openTakesAnAddressAndMyProfilesKey() {
        val s = Server("a", "Home", "node-a", "http://192.168.1.20:8099/", "https://home.example.net/", "", Server.ASK_START, false)
        assertEquals("http://192.168.1.20:8099/", s.opening("http://192.168.1.20:8099/"))
        assertEquals("https://home.example.net/", s.opening("https://home.example.net/#profile?key=42"))
        // the pages of the server's ☰ (AP AppPages v1.4, Block 20; AP HouseSettings, Block 9)
        for (page in listOf("log", "programmes", "roomsettings", "cube", "system", "maintenance", "info", "me")) {
            assertEquals(page, "https://home.example.net/", s.opening("https://home.example.net/#$page"))
        }
        for (bad in listOf(
            "https://home.example.net/#logs",
            "https://home.example.net/#me?x=1",
            "https://home.example.net/#profile",
            "https://home.example.net/#",
            "https://home.example.net/x#log",
            "https://other.example.net/#log",
            "https://home.example.net/#profile?key=0",
            "https://home.example.net/#profile?key=abc",
            "https://home.example.net/#profile?key=42&x=1",
            "https://home.example.net/x#profile?key=42",
            "https://other.example.net/#profile?key=42",
            "",
        )) {
            assertNull(bad, s.opening(bad))
        }
    }

    // the invitation's fragment as the connect page writes it, and nothing else of a fragment (AP Apartments v1.6, Block 16)
    @Test
    fun openTakesAnInvitationsFragmentAndNoOther() {
        val s = Server("a", "Home", "node-a", "http://192.168.1.20:8099/", "https://home.example.net/", "", Server.ASK_START, false)
        for (fragment in listOf(
            "invite=abcde-fgh23&user=anna",
            "invite=&user=anna",
            "user=anna",
            "invite=abcde-fgh23&user=a.b%2Bc%40example.invalid'x",
            "invite=&user=${"a".repeat(254)}",
        )) {
            assertEquals(fragment, "https://home.example.net/", s.opening("https://home.example.net/#$fragment"))
        }
        for (bad in listOf(
            "invite=abcde-fgh23",
            "invite=abcde-fgh23&user=",
            "invite=ABCDE-FGH23&user=anna",
            "invite=abcde&user=anna",
            "user=anna&invite=abcde-fgh23",
            "invite=abcde-fgh23&user=anna&x=1",
            "invite=abcde-fgh23&user=anna#log",
            "invite=&user=a+b",
            "invite=&user=a%20b",
            "invite=&user=Anna",
            "invite=&user=${"a".repeat(255)}",
            "oidc=1",
            "user=",
            "user=anna&x=1",
            "&user=anna",
        )) {
            assertNull(bad, s.opening("https://home.example.net/#$bad"))
        }
        assertNull("the server's address alone", s.opening("https://other.example.net/#invite=&user=anna"))
        assertNull("never over plain HTTP", s.opening("http://192.168.1.20:8099/#invite=abcde-fgh23&user=anna"))
        assertNull(s.opening("http://192.168.1.20:8099/#invite=&user=anna"))
        assertNull(s.opening("http://192.168.1.20:8099/#user=anna"))
    }

    // an invitation goes over plain HTTP to the phone's own server alone, at the address the add-on gives
    @Test
    fun openTakesAnInvitationAtThePhonesOwnLoopback() {
        val invitation = "#invite=abcde-fgh23&user=anna"
        fun at(url: String) = Server("a", "This phone", "node-a", url, "", "", Server.ASK_START, false).opening(url + invitation)
        assertEquals("http://127.0.0.1:8099/", at("http://127.0.0.1:8099/"))
        for (bad in listOf(
            "http://127.0.0.1:8100/",
            "http://127.0.0.1/",
            "http://localhost:8099/",
            "http://127.0.0.2:8099/",
            "http://0.0.0.0:8099/",
            "http://[::1]:8099/",
            "http://192.168.1.20:8099/",
            "http://home.example.net:8099/",
        )) {
            assertNull(bad, at(bad))
        }
    }

    // a link's CA key against the one the app holds, confirmed or learned, the page knowing no learned one
    @Test
    fun aLinkOfAnotherCaKeyThanTheOneHeld() {
        val s = Server("a", "Home", "node-a", "", "https://home.example.net/", "", Server.ASK_START, false)
        val key = java.util.Base64.getEncoder().encodeToString(ByteArray(64) { it.toByte() })
        val other = java.util.Base64.getEncoder().encodeToString(ByteArray(64) { 1 })
        val fingerprint = CaTrust.fingerprintOf(key)
        for (held in listOf(s.copy(ca = key), s.copy(learnedCa = key), s.copy(ca = key, learnedCa = other))) {
            assertFalse(held.otherCa(fingerprint))
            assertTrue(held.otherCa(CaTrust.fingerprintOf(other)))
            assertFalse("a link that names none", held.otherCa(""))
        }
        assertFalse("none held", s.otherCa(fingerprint))
    }

    @Test
    fun theSessionHeldIsKeptInTheFileAloneAndDroppedWithTheNode() {
        // D102-A: {user, id, created_at}, no secret, never to the page; save keeps it, a new node drops it
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "node" to "node-a", "lan" to "http://192.168.1.20:8099/"))
        st.hold(a.id, HeldSession("anna", 7, "2026-11-20T10:00:07Z"))
        assertEquals(HeldSession("anna", 7, "2026-11-20T10:00:07Z"), ServerStore(file()).get(a.id)!!.held)
        assertFalse(st.get(a.id)!!.toJson().has("held"))
        assertTrue(st.get(a.id)!!.fileJson().has("held"))
        st.save(input("id" to a.id, "name" to "House", "node" to "node-a", "lan" to "http://192.168.1.20:8099/"))
        assertEquals("kept by save", 7L, st.get(a.id)!!.held!!.id)
        st.save(input("id" to a.id, "name" to "House", "node" to "node-b", "lan" to "http://192.168.1.20:8099/"))
        assertNull("another node's", st.get(a.id)!!.held)
        st.hold(a.id, HeldSession("anna", 8, ""))
        st.unhold(a.id, 7)
        assertEquals("another session's record stays", 8L, st.get(a.id)!!.held!!.id)
        st.unhold(a.id, 8)
        assertNull(ServerStore(file()).get(a.id)!!.held)
        // moved into unended where the app holds it no more, once
        st.hold(a.id, HeldSession("anna", 9, "2026-11-20T10:00:09Z"))
        st.leaveHeld { true }
        assertEquals(9L, st.get(a.id)!!.held!!.id)
        st.leaveHeld { false }
        assertNull(st.get(a.id)!!.held)
        assertEquals(listOf(SessionLeft("anna", 9, "2026-11-20T10:00:09Z")), ServerStore(file()).get(a.id)!!.unended)
    }

    @Test
    fun aTradeOwedIsKeptInTheFileAloneAndGoesWithTheSession() {
        // D166-A: the key's id beside the session held, never to the page; save keeps it, a new node drops it, and it goes
        // where the app holds the session no more
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "node" to "node-a", "lan" to "http://192.168.1.20:8099/"))
        st.untrade(a.id, 56)
        assertEquals(56L, ServerStore(file()).get(a.id)!!.untraded)
        assertFalse(st.get(a.id)!!.toJson().has("untraded"))
        assertEquals(56L, st.get(a.id)!!.fileJson().optLong("untraded"))
        st.save(input("id" to a.id, "name" to "House", "node" to "node-a", "lan" to "http://192.168.1.20:8099/"))
        assertEquals("kept by save", 56L, st.get(a.id)!!.untraded)
        st.untrade(a.id, 0)
        assertEquals(0L, ServerStore(file()).get(a.id)!!.untraded)
        assertFalse("none written for none", st.get(a.id)!!.fileJson().has("untraded"))
        st.untrade(a.id, 56)
        st.save(input("id" to a.id, "name" to "House", "node" to "node-b", "lan" to "http://192.168.1.20:8099/"))
        assertEquals("another node's", 0L, st.get(a.id)!!.untraded)
        st.untrade(a.id, 56)
        st.hold(a.id, HeldSession("anna", 9, "2026-11-20T10:00:09Z"))
        st.leaveHeld { true }
        assertEquals("a session still held stays owed", 56L, st.get(a.id)!!.untraded)
        st.leaveHeld { false }
        assertEquals("gone with the session", 0L, ServerStore(file()).get(a.id)!!.untraded)
        st.untrade(a.id, 56)
        st.leaveHeld { false }
        assertEquals("with no record of it as held too", 0L, st.get(a.id)!!.untraded)
        // D168-A: a waiver, the key's id negative, is kept and goes as a note does
        st.untrade(a.id, -56)
        assertEquals(-56L, ServerStore(file()).get(a.id)!!.untraded)
        assertEquals(-56L, st.get(a.id)!!.fileJson().optLong("untraded"))
        assertFalse(st.get(a.id)!!.toJson().has("untraded"))
        st.leaveHeld { false }
        assertEquals("a waiver gone with the session", 0L, ServerStore(file()).get(a.id)!!.untraded)
    }

    @Test
    fun theCodesAreKeptInTheFileAloneAndDroppedWithTheNode() {
        // D112-A: an entry's code and taken in the file; the page sees pending, no code and no taken entry
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "node" to "node-a", "lan" to "http://192.168.1.20:8099/"))
        val key = RevokeCode.of("key")
        val session = RevokeCode.of("session")
        assertTrue(st.leave(a.id, "anna", 42, key))
        assertTrue(st.leaveSession(a.id, "anna", 7, "2026-11-20T10:00:07Z", session))
        assertTrue(st.leave(a.id, "anna", 43))
        assertTrue("noted again: once, its code taken where it had none", st.leave(a.id, "anna", 43, RevokeCode.of("late")))
        assertEquals(RevokeCode.of("late"), st.get(a.id)!!.unrevoked[1].code)
        assertTrue(st.took(a.id, key))
        st.hold(a.id, HeldSession("anna", 8, "2026-11-20T10:00:08Z", RevokeCode.of("held")))
        val again = ServerStore(file()).get(a.id)!!
        assertEquals(KeyLeft("anna", 42), again.unrevoked[0])
        assertTrue(again.unrevoked[0].taken && again.unrevoked[0].code.isEmpty())
        assertEquals(session, again.unended.single().code)
        assertTrue("left at a time", again.unended.single().leftAt.isNotEmpty())
        assertEquals(RevokeCode.of("held"), again.held!!.code)
        val page = again.toJson().toString()
        for (secretish in listOf(key, session, RevokeCode.of("late"), RevokeCode.of("held"), "\"taken\"", "\"held\"")) {
            assertFalse("the page sees no $secretish", page.contains(secretish))
        }
        assertEquals("the taken key not shown", 1, again.toJson().getJSONArray("unrevoked").length())
        assertTrue(again.toJson().getJSONArray("unended").getJSONObject(0).getBoolean("pending"))
        assertEquals(listOf(RevokeCode.of("late"), session), again.codes())
        // kept by save; dropped with the node
        st.save(input("id" to a.id, "name" to "House", "node" to "node-a", "lan" to "http://192.168.1.20:8099/"))
        assertEquals(session, st.get(a.id)!!.unended.single().code)
        st.save(input("id" to a.id, "name" to "House", "node" to "node-b", "lan" to "http://192.168.1.20:8099/"))
        assertTrue(st.get(a.id)!!.unrevoked.isEmpty() && st.get(a.id)!!.unended.isEmpty() && st.get(a.id)!!.held == null)
        // a held session left at Exit or a new process takes its code with it
        st.hold(a.id, HeldSession("anna", 9, "2026-11-20T10:00:09Z", RevokeCode.of("nine")))
        st.leaveHeld { false }
        assertEquals(RevokeCode.of("nine"), st.get(a.id)!!.unended.single().code)
        // dropped where a server takes none: the entry as before codes
        assertTrue(st.dropCode(a.id, RevokeCode.of("nine")))
        assertTrue(st.get(a.id)!!.unended.single().let { it.code.isEmpty() && !it.taken })
        // ended by its identity, whatever its code
        st.ended(a.id, listOf(SessionLeft("anna", 9, "2026-11-20T10:00:09Z")))
        assertTrue(st.get(a.id)!!.unended.isEmpty())
    }

    @Test
    fun theBoxsHomeAddressesAreKeptForTheirNodeAlone() {
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "node" to "node-a", "remote" to "https://massimo.example.invalid/"))
        st.home(a.id, "node-b", listOf("https://192.0.2.10:62910/"))
        assertEquals(emptyList<String>(), st.get(a.id)!!.home)
        st.home(
            a.id, "node-a",
            listOf("https://192.0.2.10:62910/", "http://192.0.2.10/", "not an address", "https://192.0.2.10:62910/"),
            listOf("https://192.0.2.5/", "http://192.0.2.5/", "https://192.0.2.5/a/path/"),
        )
        assertEquals(listOf("https://192.0.2.10:62910/"), st.get(a.id)!!.home)
        assertTrue(st.get(a.id)!!.has("https://192.0.2.10:62910/"))
        // the reverse proxy's is dialled alone: no address the app may load, and none with a path or over plain HTTP
        assertEquals(listOf("https://192.0.2.5/"), st.get(a.id)!!.homeProxy)
        assertFalse(st.get(a.id)!!.has("https://192.0.2.5/"))
        // kept in the file, not told to the page
        assertEquals(listOf("https://192.0.2.10:62910/"), ServerStore(file()).get(a.id)!!.home)
        assertEquals(listOf("https://192.0.2.5/"), ServerStore(file()).get(a.id)!!.homeProxy)
        assertFalse(st.get(a.id)!!.toJson().has("home"))
        assertFalse(st.get(a.id)!!.toJson().has("home_proxy"))
        st.save(input("id" to a.id, "name" to "House", "node" to "node-a", "remote" to "https://massimo.example.invalid/"))
        assertEquals(listOf("https://192.0.2.10:62910/"), st.get(a.id)!!.home)
    }

    @Test
    fun theNetworksAHomeWayAnsweredOnAreKeptPerServerAndBounded() {
        // AP ServerTrust, D54-D: by the server's node, the newest last, gone with the server and with its node
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "node" to "node-a", "remote" to "https://massimo.example.invalid/"))
        val other = st.save(input("name" to "Cabin", "node" to "node-b", "remote" to "https://cabin.example.invalid/"))
        fun key(i: Int) = "10.0.$i.0/24 10.0.$i.1"
        st.homeNet(a.id, "node-other", listOf(key(1)))
        assertEquals("another node's", emptyList<String>(), st.get(a.id)!!.homeNets)
        st.homeNet(a.id, "node-a", listOf(key(1), key(2)))
        st.homeNet(a.id, "node-a", listOf(key(1)))
        assertEquals("one seen again is the newest", listOf(key(2), key(1)), st.get(a.id)!!.homeNets)
        (3..40).forEach { st.homeNet(a.id, "node-a", listOf(key(it))) }
        assertEquals("bounded", ServerStore.MAX_NETS, st.get(a.id)!!.homeNets.size)
        assertEquals("the newest stay", key(40), st.get(a.id)!!.homeNets.last())
        // the network of every day is not the first to go: seen again, it outlives the one kept longer after it
        st.homeNet(a.id, "node-a", listOf(key(29)))
        st.homeNet(a.id, "node-a", listOf(key(41)))
        assertTrue(key(29) in st.get(a.id)!!.homeNets)
        assertFalse(key(30) in st.get(a.id)!!.homeNets)
        assertEquals(emptyList<String>(), st.get(other.id)!!.homeNets)
        assertFalse("the page is told nothing of it", st.get(a.id)!!.toJson().has("home_nets"))
        // read again, and kept through a save of the same node
        val again = ServerStore(file())
        assertEquals(ServerStore.MAX_NETS, again.get(a.id)!!.homeNets.size)
        again.save(input("id" to a.id, "name" to "House", "node" to "node-a", "remote" to "https://massimo.example.invalid/"))
        assertEquals(key(41), again.get(a.id)!!.homeNets.last())
        again.save(input("id" to a.id, "name" to "House", "node" to "node-c", "remote" to "https://massimo.example.invalid/"))
        assertEquals("another server", emptyList<String>(), again.get(a.id)!!.homeNets)
    }

    @Test
    fun aHomeWayThatAnswersHasItsNetworkKept() {
        val st = ServerStore(file())
        val public = "https://massimo.example.invalid/"
        val a = st.save(input("name" to "Home", "node" to "node-a", "lan" to "https://192.0.2.10:62910/", "remote" to public))
        st.pinned(a.id, "the CA's key")
        val net = object : Net {
            override val key: Any = "lan"
            override val facts = NetFacts(listOf(LinkRange(java.net.InetAddress.getByName("192.0.2.7"), 24)), listOf(java.net.InetAddress.getByName("192.0.2.1")))
            override fun addresses(host: String) = arrayOf(java.net.InetAddress.getByName(host))
            override fun socket() = java.net.Socket()
        }
        fun probe(vararg up: String) = { u: String, _: String? -> ProbeResult(u, ok = u in up, node = "node-a") }
        st.chooseWay(st.get(a.id)!!, net, probe(public))
        assertEquals("the public way says nothing of the network", emptyList<String>(), st.get(a.id)!!.homeNets)
        assertEquals(true, st.chooseWay(st.get(a.id)!!, net, probe("https://192.0.2.10:62910/"))?.home)
        assertEquals(net.facts.keys(), st.get(a.id)!!.homeNets)
    }

    @Test
    fun aWayThatHasProvenItselfHoldsWhereTheNetworkCannotBeKept() {
        // AP ServerTrust, D54-D: the memory of a home network is a help; a full disk takes it, and not the way
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "node" to "node-a", "lan" to "https://192.0.2.10:62910/", "remote" to "https://massimo.example.invalid/"))
        st.pinned(a.id, "the CA's key")
        val net = object : Net {
            override val key: Any = "lan"
            override val facts = NetFacts(listOf(LinkRange(java.net.InetAddress.getByName("192.0.2.7"), 24)), listOf(java.net.InetAddress.getByName("192.0.2.1")))
            override fun addresses(host: String) = arrayOf(java.net.InetAddress.getByName(host))
            override fun socket() = java.net.Socket()
        }
        // the store writes beside its file first: a folder in that place fails every write
        assertTrue(java.io.File(file().path + ".new").mkdir())
        val way = st.chooseWay(st.get(a.id)!!, net) { u, _ -> ProbeResult(u, ok = u == "https://192.0.2.10:62910/", node = "node-a") }
        assertEquals("https://192.0.2.10:62910/", way?.api)
    }

    // What one server tells as its address at home never stands for an address another server has: the app would take
    // that one's requests for the first's.
    @Test
    fun anAnnouncedAddressTakesNoOtherServersPlace() {
        val st = ServerStore(file())
        val a = st.save(input("name" to "A", "node" to "node-a", "remote" to "https://a.example.invalid/"))
        st.save(input("name" to "B", "node" to "node-b", "lan" to "https://192.0.2.20:62910/", "remote" to "https://b.example.invalid/"))
        st.home(a.id, "node-a", listOf("https://192.0.2.20:62910/", "https://b.example.invalid/", "https://192.0.2.10:62910/"))
        assertEquals(listOf("https://192.0.2.10:62910/"), st.get(a.id)!!.home)
        assertFalse(st.get(a.id)!!.has("https://192.0.2.20:62910/"))
        assertEquals(listOf("https://192.0.2.10:62910/"), st.list().first { it.id == a.id }.home)
        // nor one that a server saved later has
        st.save(input("name" to "C", "node" to "node-c", "lan" to "https://192.0.2.10:62910/"))
        assertEquals(emptyList<String>(), st.get(a.id)!!.home)
    }

    @Test
    fun declinedAddressesAreKeptWithTheNodeAndAreNoPageField() {
        // AP ServerTrust v1.4, Block 13, D57-B: No to the offer of a public address is kept in the file, per server and node
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "node" to "node-a", "lan" to "https://192.168.1.20:8099/"))
        val other = st.save(input("name" to "Cabin", "node" to "node-b", "lan" to "https://192.168.1.21:8099/"))
        st.decline(a.id, "https://box.example.invalid/")
        st.decline(a.id, "https://box.example.invalid/")
        st.decline(a.id, "http://plain.example.invalid/") // not an https:// address: not noted
        st.decline(a.id, "not an address")
        st.decline("gone", "https://box.example.invalid/") // no such server: nothing
        assertEquals(setOf("https://box.example.invalid/"), st.get(a.id)?.declined)
        assertEquals(emptySet<String>(), st.get(other.id)?.declined)
        assertFalse("the page is told nothing of it", st.get(a.id)!!.toJson().has("declined_remote"))
        assertEquals(1, st.get(a.id)!!.fileJson().getJSONArray("declined_remote").length())
        // another path of the same origin is the same No: it stays one, and is the newest
        st.decline(a.id, "https://BOX.example.invalid/other/")
        assertEquals(setOf("https://BOX.example.invalid/other/"), st.get(a.id)?.declined)
        st.decline(a.id, "https://box.example.invalid/")
        // read again from the file, and kept through a save of the same node, where an address from elsewhere is typed
        val again = ServerStore(file())
        assertEquals(setOf("https://box.example.invalid/"), again.get(a.id)?.declined)
        again.save(input("id" to a.id, "name" to "Home", "node" to "node-a", "lan" to "https://192.168.1.20:8099/", "remote" to "https://typed.example.invalid/"))
        assertEquals(setOf("https://box.example.invalid/"), again.get(a.id)?.declined)
        assertEquals("https://typed.example.invalid/", again.get(a.id)?.remote)
        // another node is another server: nothing declined
        again.save(input("id" to a.id, "name" to "Home", "node" to "node-c", "lan" to "https://192.168.1.20:8099/"))
        assertEquals(emptySet<String>(), again.get(a.id)?.declined)
    }

    @Test
    fun onlyTheNewestDeclinedAddressesAreKept() {
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "node" to "node-a", "lan" to "https://192.168.1.20:8099/"))
        for (i in 1..9) st.decline(a.id, "https://h$i.example.invalid/")
        assertEquals((4..9).map { "https://h$it.example.invalid/" }.toSet(), st.get(a.id)?.declined)
    }

    @Test
    fun anOriginDeclinedAgainIsTheNewest() {
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "node" to "node-a", "lan" to "https://192.168.1.20:8099/"))
        for (i in 1..6) st.decline(a.id, "https://h$i.example.invalid/")
        st.decline(a.id, "https://h1.example.invalid/again/") // h1 moves to the end
        st.decline(a.id, "https://h7.example.invalid/") // the oldest, h2, goes
        assertEquals(
            listOf("https://h3.example.invalid/", "https://h4.example.invalid/", "https://h5.example.invalid/", "https://h6.example.invalid/", "https://h1.example.invalid/again/", "https://h7.example.invalid/"),
            st.get(a.id)?.declined?.toList(),
        )
    }

    @Test
    fun aFileWithFullDeclinedAddressesStillReads() {
        val f = file()
        f.writeText(
            JSONArray().put(
                JSONObject().put("id", "s1").put("name", "Home").put("node", "node-a").put("lan", "https://192.168.1.20:8099/").put("remote", "")
                    .put("declined_remote", JSONArray().put("https://box.example.invalid/m/")),
            ).toString(),
        )
        val st = ServerStore(f)
        assertEquals(setOf("https://box.example.invalid/m/"), st.get("s1")?.declined)
        assertNull("the origin is declined at any path", PublicOffer.choose(st.get("s1")!!, listOf("https://box.example.invalid/")))
        st.decline("s1", "https://box.example.invalid/")
        assertEquals(setOf("https://box.example.invalid/"), st.get("s1")?.declined)
    }

    @Test
    fun setRemoteWritesOnlyWhereTheEntryIsAsOffered() {
        val st = ServerStore(file())
        val a = st.save(input("name" to "Home", "node" to "node-a", "lan" to "https://192.168.1.20:8099/"))
        val box = "https://box.example.invalid/"
        assertFalse("another node", st.setRemote(a.id, "node-b", box))
        assertFalse("no such server", st.setRemote("gone", "node-a", box))
        assertEquals("", st.get(a.id)?.remote)
        refused(R.string.err_bad_address) { st.setRemote(a.id, "node-a", "https://user@box.example.invalid/") }
        assertEquals("", st.get(a.id)?.remote)
        assertTrue(st.setRemote(a.id, "node-a", box))
        assertEquals(box, st.get(a.id)?.remote)
        assertEquals("kept in the file", box, ServerStore(file()).get(a.id)?.remote)
        assertFalse("an address from elsewhere stays", st.setRemote(a.id, "node-a", "https://other.example.invalid/"))
        assertEquals(box, st.get(a.id)?.remote)
        // the entry as it was but for the address
        assertEquals(a.copy(remote = box), st.get(a.id))
    }
}
