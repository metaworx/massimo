// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.content.Intent
import android.net.Uri
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * A link adds a server without a fingerprint to compare, after asking (AP
 * ServerTrust, Block 10; the password then confirms it, AP AppPages v2.2,
 * Block 31): the app's own component is started with the link,
 * as the app's host, not verified here, would hand it over. A link holds no
 * loopback address, so it names the servers at 10.0.2.2, the emulator's name
 * for the host's loopback (tools/app-emulator/servers.sh).
 */
class AddLinkTest : EmulatorTest() {
    @Test
    fun aLinkThatStartsTheAppAsksThenAddsWithoutAFingerprint() {
        val t = Rig.a
        val ca = caOf(t)
        relaunch(view(link(t, nodeOf(t), ca)))
        asked(t)
        assertEquals("no server before the answer", 0, servers().length())

        page.click("#link-add")
        confirmByPassword()
        signedIn(Target(at(t), t.fp))
        toList()
        val s = servers().getJSONObject(0)
        assertEquals(at(t), s.getString("lan"))
        assertEquals("the CA pinned, from the link's fingerprint and the certificate shown", ca, s.getString("ca_fingerprint"))
        assertEquals("no fingerprint asked", "false", page.eval("document.getElementById('fp-dialog').open", "the trust question's sheet"))
        ready(s.getString("id"))
    }

    @Test
    fun aLinkOfAnotherCaOrAnotherNodeAddsNothing() {
        val t = Rig.a
        val cases = listOf(
            Triple("another CA", link(t, nodeOf(t), caOf(Rig.b)), "t('connect.link.caOther', { address: new URL(${q(at(t))}).host })"),
            Triple("another node", link(t, nodeOf(Rig.b), caOf(t)), "t('connect.link.unshown')"),
        )
        for ((what, link, said) in cases) {
            open(link)
            asked(t)
            page.click("#link-add")
            page.waitFor(page.message(said, error = true), "the refusal of $what")
            assertEquals("no trust question, of $what", "false", page.eval("document.getElementById('fp-dialog').open", "the trust question's sheet"))
            assertEquals("nothing added, of $what", 0, servers().length())
        }
    }

    @Test
    fun aLinkOfASavedServerChangesNothingAndANewerOneSaysSo() {
        val t = Rig.a
        val id = add(t, A)
        ready(id)
        val before = server(id).toString()

        // at another address of the server than the one saved
        open(link(t, nodeOf(t), caOf(t)))
        toast("connect.knownNotChanged", JSONObject(before).getString("lan"))
        assertEquals("no question", "false", page.eval("document.getElementById('link-dialog').open", "the link's question"))
        assertEquals(1, servers().length())
        assertEquals("nothing of the server changed", JSONObject(before).getString("lan"), server(id).getString("lan"))
        assertEquals(JSONObject(before).optString("ca_fingerprint"), server(id).optString("ca_fingerprint"))
        assertEquals("", server(id).getString("remote"))

        open("massimo:add?v=2&n=${nodeOf(t)}")
        toast("connect.link.newer")
    }

    // A server's page brings up no question by itself: a link of the app's host that it navigates to with no tap goes
    // nowhere, neither into the app nor into the browser.
    @Test
    fun aServersPageThatNavigatesToALinkByItselfGoesNowhere() {
        val t = Rig.a
        val id = add(t, A)
        tap(id)
        card(t)
        val link = link(t, OTHER_NODE, caOf(t))
        page.eval("setTimeout(() => { location.href = ${q(link)}; }, 0); 1", "the page's own navigation")
        // long enough for Android to have put another window in front
        assertFalse("another app came to the front", Wait.within(LOOK_MS) { Rig.device.currentPackageName != Rig.app.packageName })
        assertTrue(page.url(), page.url().startsWith(t.origin))
    }

    // An otpauth: link is the authenticator's, which the app hands to Android on a tap alone (AP AppPages v1.4, Block 19):
    // the test APK declares a handler (OtpauthStub), so that a leak of the page's own navigation shows. A tap, which
    // takes a real click's gesture, and the toast where no app takes the link are the phone check's.
    @Test
    fun aServersPageThatNavigatesToAnAuthenticatorLinkByItselfGoesNowhere() {
        val t = Rig.a
        val id = add(t, A)
        tap(id)
        card(t)
        page.eval("setTimeout(() => { location.href = 'otpauth://totp/Massimo:KEQ0000000?secret=JBSWY3DPEHPK3PXP&issuer=Massimo'; }, 0); 1", "the page's own navigation")
        assertFalse("another app came to the front", Wait.within(LOOK_MS) { Rig.device.currentPackageName != Rig.app.packageName })
        assertTrue(page.url(), page.url().startsWith(t.origin))
    }

    private fun nodeOf(t: Target): String {
        val (code, body) = Host(t).get("healthz", Rig.auditKey)
        assertEquals("GET /healthz at ${t.url}", 200, code)
        return JSONObject(body).getString("node_id")
    }

    // the link of [t] as its server writes one: the CA's fingerprint in the base64 of the URL's alphabet
    private fun link(t: Target, node: String, ca: String): String {
        val hash = ca.removePrefix("SHA256:").replace('+', '-').replace('/', '_')
        return "https://${Link.HOST}/add#v=1&n=$node&ca=$hash&a=${at(t)}&name=Linked"
    }

    // the address of [t] as a link names it
    private fun at(t: Target): String = t.url.replace("127.0.0.1", "10.0.2.2")

    private fun view(link: String): Intent =
        Intent(Intent.ACTION_VIEW, Uri.parse(link), Rig.app, MainActivity::class.java)

    // open hands the link to the app that runs, as a tap in another app does (onNewIntent); am splits its line at spaces
    // alone, and a link holds none
    private fun open(link: String) {
        Rig.device.executeShellCommand("am start -a android.intent.action.VIEW -d $link -n ${Rig.app.packageName}/${MainActivity::class.java.name}")
    }

    // asked waits for the question of the link of [t], with the name and the address as the link gives them
    private fun asked(t: Target) {
        page.waitFor("!!document.getElementById('link-dialog') && document.getElementById('link-dialog').open", "the question of the link")
        assertEquals("Linked", page.text("#link-name"))
        assertEquals(at(t), page.text("#link-addresses li"))
    }

    // toast waits for the message of [key], with the saved server's name and the address it is saved at
    private fun toast(key: String, address: String = "") {
        page.waitFor(page.message("t(${q(key)}, { name: ${q(A)}, address: ${q(address)} })"), "the toast of $key")
    }

    private companion object {
        const val LOOK_MS = 5_000L
        const val OTHER_NODE = "01999999-0000-7000-8000-000000000001"
    }
}
