// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.content.Intent
import androidx.test.core.app.ActivityScenario
import androidx.test.uiautomator.By
import androidx.test.uiautomator.Until
import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Assume.assumeTrue
import org.junit.Before
import org.junit.Rule

/**
 * EmulatorTest is a test of the emulator suite (tools/app-emulator/README.md):
 * the app as installed anew (the orchestrator clears its data before each
 * test), the finger enrolled before the suite ([EnrollTest]), and the
 * connect page shown; then the steps a user takes, on the list and on a
 * server's page, by the helpers below. Skipped where the suite was given
 * no servers, as on a phone by hand. A failure leaves the screen
 * ([Rig.SHOTS], which run.sh takes home), the window's hierarchy and the
 * page's text in the log under [Rig.TAG].
 */
abstract class EmulatorTest {
    private var scenario: ActivityScenario<MainActivity>? = null

    // the intent the scenario was launched with
    private var launched: Intent? = null

    /** sc is the activity the test drives. */
    protected val sc: ActivityScenario<MainActivity> get() = scenario ?: throw AssertionError("the activity was not launched")

    /** page is its WebView. */
    protected lateinit var page: Page

    /**
     * capture keeps what a failure showed, the page's text with it, then
     * closes the activity and takes the app's tasks out of recents
     * ([Rig.removeTasks]), whatever the test came to, so that the
     * orchestrator's clear before the next test kills nothing of it.
     */
    @get:Rule
    val capture = KeepOnFailure(
        more = { name -> Rig.chunks("$name: the page at ${page.url()}", page.text("body").take(PAGE_TEXT)) },
        after = {
            try {
                closeScenario()
            } finally {
                Rig.removeTasks()
            }
        },
    )

    @Before
    fun start() {
        assumeTrue("the emulator suite runs from tools/app-emulator/run.sh, which gives it its servers", Rig.given)
        Rig.quiet()
        Fingers.check()
        scenario = ActivityScenario.launch(MainActivity::class.java)
        sc.onActivity { launched = it.intent }
        page = Page(sc)
        list()
    }

    // closeScenario closes the activity. The scenario follows the activity by the intent it was launched with, and a new
    // one (onNewIntent) leaves it waiting 45 s for an end it does not see, so the launch's is put back first.
    private fun closeScenario() {
        launched?.let { intent -> runCatching { scenario?.onActivity { it.intent = intent } } }
        scenario?.close()
    }

    /**
     * relaunch closes the activity and launches it anew, its tasks taken out
     * of recents between: the app started again, at the list or at the
     * server marked to open at start, which the first server added is; with
     * [intent], as that intent starts it.
     */
    protected fun relaunch(intent: Intent? = null) {
        closeScenario()
        Rig.removeTasks()
        scenario = if (intent == null) ActivityScenario.launch(MainActivity::class.java) else ActivityScenario.launch(intent)
        if (intent == null) sc.onActivity { launched = it.intent } else launched = intent
        page = Page(sc)
    }

    /** list waits for the connect page with its list read. */
    protected fun list() {
        page.waitConnectPage("the list of servers", LIST_READY)
    }

    /** reloadList loads the connect page again, as the app does at its start, and waits for its list. */
    protected fun reloadList() {
        // the reload after the answer, which a page navigating away may not give
        page.eval("window.__massimoEmuOld = true; setTimeout(() => location.reload(), 0); 1", "the list's reload")
        page.waitFor("!window.__massimoEmuOld && $LIST_READY", "the list of servers, read again")
    }

    /**
     * add keeps the server [t] in the app under [name], asked [ask], as
     * the Add card keeps one once its certificate is trusted (the case
     * aServerIsAddedAndItsCertificateConfirmedByThePassword goes through the card), not
     * opened at start, and reads the list again; it returns the server's id.
     */
    protected fun add(t: Target, name: String, ask: String = "start"): String {
        val id = page.run(
            """
            const [r] = (await massimo.probe([${q(t.url)}], ${q(t.fp)})) || [];
            if (!r || !r.ok) throw new Error("the probe found " + JSON.stringify(r));
            const s = await massimo.save({ name: ${q(name)}, node: r.node || "", lan: ${q(t.url)}, remote: "", fp: "", ask: ${q(ask)}, push: false, start: false });
            await massimo.trust(s.id, ${q(t.fp)});
            return s.id;
            """.trimIndent(),
            "adding $name",
        ) as String
        reloadList()
        return id
    }

    /** caOf is the fingerprint of the key of [t]'s CA, as its `/healthz` names it. */
    protected fun caOf(t: Target): String {
        val (code, body) = Host(t).get("healthz", Rig.auditKey)
        assertEquals("GET /healthz at ${t.url}", 200, code)
        return JSONObject(body).getJSONObject("tls").getString("ca_fingerprint")
    }

    /** servers are the servers as the app gives them to the list. */
    protected fun servers(): JSONArray = page.run("return await massimo.servers();", "the list's servers") as JSONArray

    /** server is the server [id] as the app gives it to the list. */
    protected fun server(id: String): JSONObject {
        val all = servers()
        for (i in 0 until all.length()) if (all.getJSONObject(i).getString("id") == id) return all.getJSONObject(i)
        fail("no server $id in the list")
        return JSONObject()
    }

    /** ready waits until the list's probe found the server [id] at its address. */
    protected fun ready(id: String) {
        page.waitFor("!!conn.probes[${q(id)}] && conn.probes[${q(id)}].state === 'lan'", "the server's probe")
    }

    /**
     * tap taps the server [id] in the list, once its probe found it at [state]: lan, its address at home, remote, its
     * public one, or cert, a certificate that is not the one trusted. The app drops a tap while the row's probe runs
     * (the connect page's openServer) and the row shows the state of the probe before it, and a probe may start at any
     * time (the page's start, the app's network event, which comes a second after the default network's last change, a
     * refresh): so the state is read and the click made in one script, and the script is asked again until it clicked.
     * [ready] and a click in a second script leave the probe room to start between them. Each try of [Page.waitFor] has
     * 5 s for the page's answer, where the old page.click had 15 s: a click whose answer takes longer than 5 s after the
     * page navigated reads as a failure after the 30 s though the tap worked, which needs a stalled renderer.
     */
    protected fun tap(id: String, state: String = "lan") {
        Rig.say("tap $id")
        val probe = "conn.probes[${q(id)}]"
        page.waitFor(
            "(() => { if (!$probe || $probe.state !== ${q(state)}) return false; " +
                "const e = document.querySelector(${q(row(id) + " .server-open")}); if (!e) return false; e.click(); return true; })()",
            "the tap at the server's row, its probe having found it at $state",
        )
    }

    /**
     * menuItem chooses the item [item] of the server [id]'s row ⋯ (AP AppPages v1.2, Block 12): open, signin,
     * sign-out, forget, logins, info, settings or remove, as a user does: the ⋯ opened, then the item.
     */
    protected fun menuItem(id: String, item: String) {
        val button = row(id) + " .server-menu-btn"
        page.click(button)
        page.waitFor("document.querySelector(${q(button)}).parentElement.open && !!document.querySelector(${q(row(id) + " .server-menu-$item")})", "the ⋯ open at $item")
        page.click(row(id) + " .server-menu-$item")
    }

    /** openSettings opens the server [id]'s settings under its row, through its ⋯'s Settings. */
    protected fun openSettings(id: String) {
        ready(id)
        menuItem(id, "settings")
        page.waitFor("!!document.querySelector(${q(row(id) + " .server-panel")})", "the server's settings")
    }

    /**
     * confirm answers Yes to the question the page has just asked, in the floating box of the shared parts (AP AppPages
     * v1.1, Block 4): Remove server, Forget login, Forget all and Sign out of all all ask there.
     */
    protected fun confirm() {
        page.waitFor("!!document.querySelector('.float.confirm-box .confirm-yes')", "the page's question")
        page.click(".float.confirm-box .confirm-yes")
    }

    /**
     * section shows the section [key] (connection, login or certificate) of
     * the server [id]'s open settings by its tab, as a user does (AP
     * MobileApp, D111-A).
     */
    protected fun section(id: String, key: String) {
        page.click(row(id) + " .server-tab[data-tab=\"$key\"]")
        page.waitFor("!!document.querySelector(${q(row(id) + " .server-section[data-section=\"$key\"]:not(.hidden)")})", "the $key section")
    }

    /** card waits for the sign-in card on the page of [t]. */
    protected fun card(t: Target) {
        page.waitFor(
            "${on(t)} && document.readyState === 'complete' && !!document.getElementById('login-dialog') && document.getElementById('login-dialog').open && !!document.getElementById('login-user')",
            "the sign-in card at ${t.url}",
        )
    }

    /** cardWithFingerprint waits for the card of [t] with its fingerprint button, a login being kept. */
    protected fun cardWithFingerprint(t: Target) {
        card(t)
        page.waitFor("!document.getElementById('login-way-fp').classList.contains('hidden')", "the card's fingerprint button")
    }

    /** signedIn waits until the page of [t] is signed in as the suite's user, the card closed. */
    protected fun signedIn(t: Target) {
        page.waitFor(
            "${on(t)} && typeof state === 'object' && !!state.me && !!state.me.user && state.me.user.name === ${q(Rig.user)} && !document.getElementById('login-dialog').open",
            "signed in at ${t.url}",
        )
    }

    /**
     * confirmByPassword answers the connect page's sheet that confirms a new server by the suite's user and password,
     * which adds it and opens its page.
     */
    protected fun confirmByPassword() {
        page.waitFor("!!document.getElementById('signin-dialog') && document.getElementById('signin-dialog').open && !!document.getElementById('login-user')", "the sign-in that confirms the server")
        // named, never shown: the script holds the password
        page.eval(
            "document.getElementById('login-user').value = ${q(Rig.user)}; document.getElementById('login-password').value = ${q(Rig.password)}; " +
                "document.getElementById('login-form').requestSubmit(); 1",
            "the sheet's submit",
        )
    }

    /**
     * signIn signs in on the card of [t], named [name], with the
     * password; with [keep] the switch keeps the login by fingerprint, and
     * the finger passes its prompt.
     */
    protected fun signIn(t: Target, name: String, keep: Boolean) {
        card(t)
        if (keep) {
            page.waitFor("!document.getElementById('login-keep-row').classList.contains('hidden')", "the switch that keeps the login")
            page.click("#login-keep")
            page.waitFor("document.getElementById('login-keep').checked", "the switch on")
        }
        // named, never shown: the script holds the password
        page.eval(
            "document.getElementById('login-user').value = ${q(Rig.user)}; document.getElementById('login-password').value = ${q(Rig.password)}; " +
                "document.getElementById('login-form').requestSubmit(); 1",
            "the sign-in form's submit",
        )
        if (keep) Prompt.pass(Prompt.keep(name))
        signedIn(t)
    }

    /**
     * addByPassword adds the server at [url] under [A] by [user] and the suite's password, the OPAQUE client the page's
     * own, without the sheet, and gives what `signInFinish` answers, or `{code}` where it refuses. The session is the
     * app's then, as any it holds.
     */
    protected fun addByPassword(url: String, user: String = Rig.user): Any? = page.run(
        """
        const password = ${q(Rig.password)};
        const opaque = await opaqueModule();
        const start = opaque.client.startLogin({ password });
        const s = await massimo.signInStart(${q(url)}, ${q(user)}, start.startLoginRequest, "", "");
        const done = opaque.client.finishLogin({ clientLoginState: start.clientLoginState, loginResponse: s.ke2,
          password, keyStretching: keyStretching(s.ksf) });
        if (!done) throw new Error("KE2 did not open");
        try {
          return await massimo.signInFinish(s.handle, done.finishLoginRequest, ${q(A)}, []);
        } catch (e) {
          return { code: e.code, message: e.message };
        }
        """.trimIndent(),
        "the sign-in at $url",
    )

    /** toList goes back to the list from a server's page, by ☰'s Select server. */
    protected fun toList() {
        page.click("#menu-servers")
        list()
    }

    /**
     * keepLogin opens the server [id], [t] named [name], from the list,
     * signs in keeping the login by fingerprint, with its one prompt, and
     * goes back to the list; it returns the kept key's id.
     */
    protected fun keepLogin(t: Target, name: String, id: String): Long {
        tap(id)
        signIn(t, name, keep = true)
        toList()
        val key = server(id).optLong("login_key")
        assertTrue("the kept login's key has no id", key > 0)
        return key
    }

    /** signOut signs the app out of the server [id] at [t], as its settings' Sign out does, and reads the list again. */
    protected fun signOut(id: String, t: Target) {
        page.run("return await massimo.signOut(${q(id)}, ${q(t.url)});", "signing out of ${t.url}")
        reloadList()
    }

    /** activity is the activity shown now, by its identity. */
    protected fun activity(): Int {
        var a = 0
        sc.onActivity { a = System.identityHashCode(it) }
        return a
    }

    /** anew waits until the activity shown is another than [before]: made anew. */
    protected fun anew(before: Int) = Wait.until("the activity made anew") { activity() != before }

    /** gone waits until no window of the app is shown. */
    protected fun gone() {
        if (!Rig.device.wait(Until.gone(By.pkg(Rig.app.packageName)), GONE_MS)) fail("the app is still shown")
    }

    /** row is the selector of the server [id]'s row in the list. */
    protected fun row(id: String): String = ".server-row[data-id=\"$id\"]"

    /** on is the page's test that it is the page of [t]. */
    protected fun on(t: Target): String = "location.origin === ${q(t.origin)}"

    /** q quotes [s] as a JavaScript string. */
    protected fun q(s: String): String = JSONObject.quote(s)

    companion object {
        /** A and B are the names the tests give the two servers. */
        const val A = "Server A"
        const val B = "Server B"

        /** NO_MORE_MS is how long a test waits for a prompt that must not come. */
        const val NO_MORE_MS = 4000L

        private const val GONE_MS = 10_000L
        private const val PAGE_TEXT = 4000

        /**
         * LIST_READY is true once the connect page has started and drawn
         * the list it read (init of src/connect/start.ts, followList): a row per
         * server, or the Add card where there is none, which the markup
         * hides until then.
         */
        const val LIST_READY =
            "document.readyState === 'complete' && typeof conn === 'object' && !!conn.bridge && " +
                "((conn.servers.length === 0 && !document.getElementById('add').classList.contains('hidden')) || " +
                "(conn.servers.length > 0 && document.querySelectorAll('#server-list .server-row').length === conn.servers.length))"
    }
}
