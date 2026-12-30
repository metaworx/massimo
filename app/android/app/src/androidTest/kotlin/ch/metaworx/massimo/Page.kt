// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.view.View
import android.webkit.WebView
import androidx.test.core.app.ActivityScenario
import org.json.JSONArray
import org.json.JSONObject
import org.json.JSONTokener
import org.junit.Assert.fail
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

/**
 * Page drives the app's one WebView from a test, as a user's taps would
 * reach the page: a script evaluated in the page shown, the connect page
 * or a server's, its answer as JSON; a wait for a script to come true,
 * through [Wait]; a click; and what the activity shows around it. A test
 * that launches its own activity takes it too (`Page(sc)`), and keeps no
 * copy of its waits (tools/app-emulator/README.md, "How a test waits").
 */
class Page(private val sc: ActivityScenario<MainActivity>) {
    private var seq = 0

    /**
     * eval runs [js] in the page shown and returns its value as
     * evaluateJavascript gives it, JSON; a page that does not answer within
     * [seconds], one navigating away, fails the test, its failure naming
     * the step [what] and never the script, which may hold the password.
     */
    fun eval(js: String, what: String, seconds: Long = EVAL_S): String {
        var out = "null"
        val done = CountDownLatch(1)
        sc.onActivity { a ->
            a.findViewById<WebView>(R.id.web).evaluateJavascript(js) { r ->
                out = r ?: "null"
                done.countDown()
            }
        }
        if (!done.await(seconds, TimeUnit.SECONDS)) fail("no answer within $seconds s to the page's script: $what")
        return out
    }

    /**
     * waitFor waits until [js] is true in the page, [what] naming it in the
     * failure, and returns its value. Each try is an [eval] given
     * [POLL_EVAL_S]; a try the page does not answer in time is asked
     * again, not failed: a page navigating meanwhile may never answer it,
     * and the main thread held up, as at the WebView's first start, answers
     * it late. Only [ms] in all, [Wait.WAIT_MS] unless given, fails the test.
     */
    fun waitFor(js: String, what: String, ms: Long = Wait.WAIT_MS): String {
        var last = ""
        val held = Wait.within(ms) {
            last = runCatching { eval("(() => { try { return ($js); } catch (e) { return null; } })()", what, POLL_EVAL_S) }.getOrDefault("null")
            truthy(last)
        }
        if (!held) fail("never true within ${ms / 1000} s: $what (the page at ${url()})")
        return last
    }

    /**
     * waitConnectPage waits until the connect page is loaded and [and] is
     * true in it. It is the first wait after a launch: until the connect
     * page comes, the WebView shows a blank document, which is complete too
     * and has the app's channel, and a script run in it is lost when the
     * page replaces it.
     */
    fun waitConnectPage(what: String = "the connect page", and: String = "true") {
        val url = JSONObject.quote(Origins.CONNECT_URL)
        waitFor("location.href.startsWith($url) && document.readyState === 'complete' && ($and)", what)
    }

    /**
     * run runs [body], the body of an async function, in the page and
     * waits for its promise: the value it resolves, as JSON, or the
     * failure of [what] with the error it rejects with. A page replaced
     * while the body runs takes the answer with it, and fails at once.
     */
    fun run(body: String, what: String, ms: Long = Wait.WAIT_MS): Any? {
        seq += 1
        val key = "__massimoEmu$seq"
        eval(
            """
            window.$key = undefined;
            (async () => { $body })().then(
              (v) => { window.$key = JSON.stringify({ ok: v === undefined ? null : v }); },
              (e) => { window.$key = JSON.stringify({ err: String((e && e.message) || e) }); });
            1
            """.trimIndent(),
            what,
        )
        val raw = waitFor("('$key' in window) ? window.$key : '$REPLACED'", what, ms)
        val answer = JSONTokener(raw).nextValue() as String
        if (answer == REPLACED) fail("$what: the page was replaced while the script ran (now at ${url()})")
        val o = JSONObject(answer)
        if (o.has("err")) fail("$what: ${o.getString("err")}")
        return o.opt("ok")
    }

    /** click clicks the element [selector] names in the page. */
    fun click(selector: String) {
        val q = JSONObject.quote(selector)
        if (eval("(() => { const e = document.querySelector($q); if (!e) return false; e.click(); return true; })()", "a click at $selector") != "true") fail("nothing to click at $selector (the page at ${url()})")
    }

    /**
     * touch taps the element [selector] names with a finger, as a user does: a click that [click] runs in the page has
     * no user activation, and a page that adds a history entry from one has the WebView's Back skip the entry before it
     * (Chromium's history manipulation intervention), where a user's tap does not. The element is taken at its middle,
     * the page's pixels scaled by its device pixel ratio from the WebView's place on the screen, once it has stood
     * still for [STILL_FRAMES] frames in a row: a box that opens is placed after its toggle, a frame later, and the
     * page is scrolled to make room for it, so that a finger put where it was read lands on what is not there any more,
     * or is taken for a scroll and its click is lost (AP AppPages v1.4, Block 15; the menu's Log row).
     */
    fun touch(selector: String) {
        val q = JSONObject.quote(selector)
        val box = run(
            """
            const el = () => document.querySelector($q);
            const at = () => { const e = el(); if (!e) return null; const r = e.getBoundingClientRect(); return [r.left, r.top, r.right, r.bottom].join(); };
            let last = at(), still = 0;
            while (still < $STILL_FRAMES) {
              await new Promise((done) => requestAnimationFrame(() => done()));
              const now = at();
              still = now !== null && now === last ? still + 1 : 0;
              last = now;
            }
            const r = el().getBoundingClientRect();
            return [(r.left + r.right) / 2 * devicePixelRatio, (r.top + r.bottom) / 2 * devicePixelRatio];
            """.trimIndent(),
            "a touch at $selector, once it stands still",
        ) as? JSONArray
        if (box == null) {
            fail("nothing to touch at $selector (the page at ${url()})")
            return
        }
        val origin = onWeb { w -> IntArray(2).also { w.getLocationOnScreen(it) } }
        if (!Rig.device.click(origin[0] + box.getDouble(0).toInt(), origin[1] + box.getDouble(1).toInt())) fail("the touch at $selector was not delivered")
    }

    /** text is the text of the element [selector] names, "" for none. */
    fun text(selector: String): String {
        val q = JSONObject.quote(selector)
        return JSONTokener(eval("(() => { const e = document.querySelector($q); return e ? e.textContent : ''; })()", "the text at $selector")).nextValue() as? String ?: ""
    }

    // message is a script for whether a message at the foot of the page shown says [said], a script of a string, an error
    // where [error] (docs/use/web-basics.md, "Toasts"): the messages stack, so that any of them counts.
    fun message(said: String, error: Boolean = false): String {
        val kind = if (error) "c.dataset.kind === 'error' && " else ""
        return "[...document.querySelectorAll('#toasts .toast-card')].some((c) => ${kind}c.textContent.includes($said))"
    }

    /** url is the address the WebView shows. */
    fun url(): String = onWeb { it.url ?: "" }

    /** canGoBack reports whether the WebView has a page to go back to. */
    fun canGoBack(): Boolean = onWeb { it.canGoBack() }

    /** covered reports whether the app's cover is shown over the page (MainActivity, a server asked at each return). */
    fun covered(): Boolean {
        val text = Rig.app.getString(R.string.cover_text)
        var shown = false
        sc.onActivity { a ->
            val found = ArrayList<View>()
            a.window.decorView.findViewsWithText(found, text, View.FIND_VIEWS_WITH_TEXT)
            shown = found.any { (it.parent as? View)?.visibility == View.VISIBLE }
        }
        return shown
    }

    /** waitCovered waits until the cover is shown, or [shown] false, gone. */
    fun waitCovered(shown: Boolean) {
        if (!Wait.within { covered() == shown }) fail(if (shown) "the page was not covered" else "the cover stayed")
    }

    private fun <T> onWeb(f: (WebView) -> T): T {
        var out: T? = null
        sc.onActivity { a -> out = f(a.findViewById(R.id.web)) }
        @Suppress("UNCHECKED_CAST")
        return out as T
    }

    private companion object {
        const val EVAL_S = 15L
        const val POLL_EVAL_S = 5L
        const val REPLACED = "replaced"
        const val STILL_FRAMES = 12

        fun truthy(r: String): Boolean = r != "null" && r != "false" && r != "\"\"" && r != "0" && r != "undefined"
    }
}
