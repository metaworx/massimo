// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.os.Parcel
import androidx.test.platform.app.InstrumentationRegistry
import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.File
import java.time.LocalDateTime
import java.time.format.DateTimeFormatter

/**
 * A guest joins a server by an invitation's link (AP Apartments v1.6,
 * Blocks 15 and 16, D70-A): the server is proven as for any link, a code is
 * taken to the server's sign-in page without the password sheet, a link with
 * the name alone asks for the password, and the code stays nowhere. The
 * invitation is made through the server's API by its maker, the unscoped
 * owner that tools/app-emulator/servers.sh adds, whose guest and apartment
 * each test puts away again.
 */
class InvitationTest : EmulatorTest() {
    @Test
    fun aNewServerJoinsByTheCodeAndTheGuestsKeyIsMadeAndRevoked() {
        val t = Rig.a
        val ca = caOf(t)
        val node = nodeOf(t)
        invited("new") { guest, apartment, code ->
            assertEquals("no server before the link", 0, servers().length())
            Rig.say(FROM)
            open(link(t, node, ca, "invite=$code&user=$guest"))
            asked(guest)
            page.click("#link-add")
            // the guest has no password yet: the last question alone, no password sheet (D70-A)
            question("t('connect.invite.linkOnly')")
            assertEquals("no password sheet", "false", page.eval("!!document.getElementById('signin-dialog') && document.getElementById('signin-dialog').open", "the password sheet"))
            assertEquals("nothing added before the answer", 0, servers().length())
            page.click("#move-yes")

            val there = Target(at(t), t.fp)
            atCard(there, guest, code)
            assertEquals("the address is clean", "", page.eval("location.hash", "the fragment").trim('"'))
            notSaved(code, there, "while the sign-in page stands")
            page.eval("document.getElementById('login-code-form').requestSubmit(); 1", "the code's submit")
            // the password step says to which apartments the guest is invited
            page.waitFor("!!document.querySelector('.second-invited') && !!document.getElementById('login-code-again')", "the password step")
            assertTrue("the apartment at the password step", page.text(".second-invited").contains(apartment.getString("name")))
            choosePassword()
            page.waitFor(
                "!!state.me && !!state.me.user && state.me.user.name === ${q(guest)} && !document.getElementById('login-dialog').open",
                "the guest signed in",
            )
            page.waitFor("document.body.innerText.includes(${q(apartment.getString("name"))})", "the guest's apartment shown")
            assertEquals(
                "the guest sees its apartment alone",
                apartment.getString("key"),
                page.eval("state.me.scope.apartments.map((a) => a.key).join()", "the scope").trim('"'),
            )
            notSaved(code, there, "after the sign-in")
            nowhere(code, node)

            // the key made after the join, by the fingerprint's prompt, and revoked by Remove: a scoped user's token calls
            toList()
            val id = servers().getJSONObject(0).getString("id")
            val host = Host(t)
            val mark = host.mark()
            openSettings(id)
            section(id, "login")
            val store = row(id) + " .server-store-login"
            page.waitFor("!!document.querySelector(${q(store)}) && !document.querySelector(${q(store)}).disabled", "Store login, on")
            page.click(store)
            Prompt.pass(Prompt.keep(LINKED))
            page.waitFor("conn.servers.length === 1 && !!conn.servers[0].login", "the login kept")
            val key = server(id).getLong("login_key")
            assertTrue("the kept login's key has no id", key > 0)
            val made = host.since(mark, anyone = true)
            assertTrue("no key $key made at the server: $made", made.any { it.action == "token.add" && it.target == "token:$key" && it.result == "ok" })

            menuItem(id, "remove")
            confirm()
            page.waitFor("conn.servers.length === 0 && !document.querySelector('.float.confirm-box')", "the server removed, its question gone")
            val revoked = host.since(mark, anyone = true)
            assertTrue("the key $key not revoked: $revoked", revoked.any { it.action == "token.revoke" && it.target == "token:$key" && it.result == "ok" })
        }
    }

    @Test
    fun aSavedServerAsksFirstAndTheNameAloneAsksForThePassword() {
        val t = Rig.a
        val ca = caOf(t)
        val node = nodeOf(t)
        invited("old") { guest, _, code ->
            // a server the app has already: nothing is opened before the tap, then the same page at its own address
            val id = add(t, A)
            ready(id)
            open(link(t, node, ca, "invite=$code&user=$guest"))
            question("t('connect.invite.open', { name: ${q(A)}, user: ${q(guest)} })")
            assertFalse("opened without a tap", Wait.within(LOOK_MS) { !page.url().startsWith(Origins.CONNECT_URL) })
            page.click("#move-yes")
            atCard(t, guest, code)
            assertEquals("the address is clean", "", page.eval("location.hash", "the fragment").trim('"'))
            page.click("#login-code-cancel")
            list()
            forget(id)

            // the name alone, a guest who signs in already, at a server the app does not have: the password sheet, the name
            // filled in, and not the last question in its place; by a cold start of the app (onCreate)
            relaunch(view(link(t, node, ca, "user=$guest")))
            asked(guest)
            page.click("#link-add")
            page.waitFor(
                "!!document.getElementById('signin-dialog') && document.getElementById('signin-dialog').open && !!document.getElementById('login-user')",
                "the password sheet",
            )
            assertEquals("the name filled in", guest, page.eval("document.getElementById('login-user').value", "the name").trim('"'))
            assertEquals("no last question before the sheet", "false", page.eval("document.getElementById('move-dialog').open", "the question"))
            page.click("#signin-cancel")
            page.waitFor("!document.getElementById('signin-dialog').open", "the sheet closed")
            assertEquals("nothing saved", 0, servers().length())

            // the empty code, the code coming another way: no password sheet, and the page asks for the code
            open(link(t, node, ca, "invite=&user=$guest"))
            asked(guest)
            page.click("#link-add")
            question("t('connect.invite.linkOnly')")
            assertEquals("no password sheet", "false", page.eval("!!document.getElementById('signin-dialog') && document.getElementById('signin-dialog').open", "the password sheet"))
            page.click("#move-yes")
            atCard(Target(at(t), t.fp), guest, "")
        }
    }

    // invited makes an apartment with a room of the set's Cube and a guest invited to it, its stay running now, through
    // the server's API as the maker, and runs [body] with the guest's name, the apartment and the one-time code; both
    // are put away again, whatever the body came to. The maker's session is the app's only while it is taken.
    private fun invited(what: String, body: (guest: String, apartment: JSONObject, code: String) -> Unit) {
        val t = Rig.a
        val host = Host(t)
        val suffix = System.currentTimeMillis() % 100_000
        val guest = "emu-$what-$suffix"
        val key = "emu-$what-$suffix"
        val maker = makerSession()
        try {
            val name = "Emulator $what $suffix"
            call(host, maker, "POST", "api/v1/apartments", JSONObject().put("key", key).put("name", name))
            val (status, rooms) = host.get("api/v1/cubes/KEQ0000100/rooms", Rig.auditKey)
            assertEquals("GET the rooms", 200, status)
            val all = JSONArray(rooms)
            val uid = (0 until all.length()).map { all.getJSONObject(it).optString("room_uid") }.firstOrNull { it.isNotEmpty() }
                ?: throw AssertionError("the set's Cube has no room the server knows")
            call(host, maker, "PUT", "api/v1/apartments/$key/rooms/$uid", JSONObject())
            val zone = DateTimeFormatter.ofPattern("yyyy-MM-dd'T'HH:mm")
            val now = LocalDateTime.now()
            val stay = JSONObject().put("key", key).put("starts_local", now.minusDays(1).format(zone)).put("ends_local", now.plusDays(2).format(zone))
            val answer = call(host, maker, "POST", "api/v1/invitations", JSONObject().put("name", guest).put("apartments", JSONArray().put(stay)))
            assertEquals("made", answer.getString("state"))
            body(guest, JSONObject().put("key", key).put("name", name), answer.getString("setup_code"))
        } finally {
            runCatching { call(host, maker, "DELETE", "api/v1/users/$guest", JSONObject()) }.onFailure { Rig.say("the guest $guest stays: $it") }
            runCatching { call(host, maker, "DELETE", "api/v1/apartments/$key", JSONObject()) }.onFailure { Rig.say("the apartment $key stays: $it") }
            runCatching { call(host, maker, "POST", "api/v1/logout", JSONObject()) }
        }
    }

    // makerSession signs the maker in by the app's own sign-in, takes the session and takes the server out of the app
    // again, so that the test starts with none.
    private fun makerSession(): String {
        val done = addByPassword(Rig.a.url, "${Rig.user}-maker") as JSONObject
        val id = done.getJSONObject("server").getString("id")
        val app = Rig.app.applicationContext as MassimoApp
        val token = app.keeper.get(id, false) ?: throw AssertionError("no session of the maker's held: $done")
        forget(id)
        return token
    }

    // forget takes the server [id] and its session out of the app, not the server's, and reads the list again.
    private fun forget(id: String) {
        val app = Rig.app.applicationContext as MassimoApp
        app.servers.remove(id)
        app.keeper.forget(id)
        reloadList()
    }

    // call sends the request as the session [bearer] and gives the answer, failing on a refusal.
    private fun call(host: Host, bearer: String, method: String, path: String, body: JSONObject): JSONObject {
        val (status, answer, _) = host.send(method, path, body, bearer)
        if (status >= 300) fail("$method /$path: $status ${answer.optString("code")}")
        return answer
    }

    // atCard waits for the sign-in card on the page of [t] on the one-time code's way, and reads that it holds [guest]
    // and [code], nothing sent; the code never in a failure's words.
    private fun atCard(t: Target, guest: String, code: String) {
        card(t)
        page.waitFor("document.querySelector(\"#login-ways [data-way='code']\").getAttribute('aria-pressed') === 'true'", "the way by a one-time code")
        assertEquals("the name filled in", guest, page.eval("document.getElementById('login-code-user').value", "the name").trim('"'))
        assertTrue("the code filled in", page.eval("document.getElementById('login-one-time').value === ${q(code)}", "the code") == "true")
    }

    // choosePassword gives the password step the suite's password, twice, as typed, and sends it in a second script,
    // the page having drawn what was typed between the two.
    private fun choosePassword() {
        page.eval(
            "for (const id of ['login-code', 'login-code-again']) { const field = document.getElementById(id); " +
                "field.value = ${q(Rig.password)}; field.dispatchEvent(new Event('input', { bubbles: true })); } 1",
            "the new password",
        )
        page.eval("document.getElementById('login-code').closest('form').requestSubmit(); 1", "the new password's submit")
    }

    // notSaved fails where the activity's state, saved as Android saves it, holds the code, as it is or percent-encoded;
    // that the search reads the state is shown by the origin of the page of [t], which the app saves in it.
    private fun notSaved(code: String, t: Target, whenSaved: String) {
        var bytes = ByteArray(0)
        sc.onActivity { activity ->
            val state = Bundle()
            InstrumentationRegistry.getInstrumentation().callActivityOnSaveInstanceState(activity, state)
            // the activity goes on as before: with its state taken for saved, the app would show no prompt
            activity.onStateNotSaved()
            val parcel = Parcel.obtain()
            try {
                parcel.writeBundle(state)
                bytes = parcel.marshall()
            } finally {
                parcel.recycle()
            }
        }
        assertTrue("the saved state was not read $whenSaved", anyOf(bytes, t.origin))
        assertFalse("the code is in the saved state $whenSaved", anyOf(bytes, code, Uri.encode(code), code.replace("-", "%2D")))
    }

    // anyOf says whether [bytes] hold one of [texts], in UTF-8 or UTF-16.
    private fun anyOf(bytes: ByteArray, vararg texts: String): Boolean =
        texts.any { holds(bytes, it.toByteArray()) || holds(bytes, it.toByteArray(Charsets.UTF_16LE)) }

    // nowhere fails where the code is in a line the app's process logged since the link was opened, or in a file the app
    // keeps (the saved servers and the WebView's storage among them). That the search looks where the app stores is shown
    // by the server's node id, [node], which its saved servers hold.
    private fun nowhere(code: String, node: String) {
        assertFalse("the code in the page's address", page.url().contains(code))
        Rig.say(MARK)
        val log = Rig.device.executeShellCommand("logcat -d --pid=${android.os.Process.myPid()}")
        assertTrue("the app's log was not read from the link on", log.contains(FROM) && log.contains(MARK))
        assertEquals("lines of the app's log with the code", 0, log.lineSequence().count { it.contains(code) })
        val dir = File(Rig.app.applicationInfo.dataDir)
        val files = dir.walkTopDown().filter { it.isFile }.map { it to runCatching { it.readBytes() }.getOrDefault(ByteArray(0)) }.toList()
        assertTrue("no file of the app's holds the server's node id", files.any { anyOf(it.second, node) })
        assertEquals("the app's files with the code", emptyList<String>(), files.filter { anyOf(it.second, code) }.map { it.first.relativeTo(dir).path })
    }

    private fun holds(bytes: ByteArray, part: ByteArray): Boolean =
        (0..bytes.size - part.size).any { i -> part.indices.all { bytes[i + it] == part[it] } }

    private fun nodeOf(t: Target): String {
        val (code, body) = Host(t).get("healthz", Rig.auditKey)
        assertEquals("GET /healthz at ${t.url}", 200, code)
        return JSONObject(body).getString("node_id")
    }

    // the address of [t] as a link names it, the emulator's name for the host's loopback (AddLinkTest)
    private fun at(t: Target): String = t.url.replace("127.0.0.1", "10.0.2.2")

    // the link of [t] as an invitation of its server writes one, [keys] its invite and user
    private fun link(t: Target, node: String, ca: String, keys: String): String {
        val hash = ca.removePrefix("SHA256:").replace('+', '-').replace('/', '_')
        return "https://${Link.HOST}/add#v=1&n=$node&ca=$hash&a=${at(t)}&name=$LINKED&$keys"
    }

    private fun view(link: String): Intent = Intent(Intent.ACTION_VIEW, Uri.parse(link), Rig.app, MainActivity::class.java)

    // open hands the link to the app that runs, as a tap in another app does (onNewIntent), started by the app itself:
    // a shell command would stand, the link and its code with it, in UiAutomator's line in the app's own log
    private fun open(link: String) {
        sc.onActivity { it.startActivity(view(link)) }
    }

    // asked waits for the question of the link, which names who is invited
    private fun asked(guest: String) {
        page.waitFor("!!document.getElementById('link-dialog') && document.getElementById('link-dialog').open", "the question of the link")
        page.waitFor("document.getElementById('link-text').textContent === t('connect.invite.text', { user: ${q(guest)} })", "who is invited")
    }

    // question waits for the question the move sheet asks, its text the script [said]
    private fun question(said: String) {
        page.waitFor("!!document.getElementById('move-dialog') && document.getElementById('move-dialog').open && document.getElementById('move-text').textContent === $said", "the question $said")
    }

    private companion object {
        const val LINKED = "Linked"
        const val FROM = "InvitationTest opens the link here"
        const val MARK = "InvitationTest reads the log here"
        const val LOOK_MS = 5_000L
    }
}
