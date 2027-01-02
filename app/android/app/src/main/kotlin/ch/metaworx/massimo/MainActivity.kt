// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import android.annotation.SuppressLint
import android.app.AlertDialog
import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.content.pm.ApplicationInfo
import android.net.ConnectivityManager
import android.net.Network
import android.net.Uri
import android.net.http.SslCertificate
import android.net.http.SslError
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.util.Log
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.webkit.HttpAuthHandler
import android.webkit.RenderProcessGoneDetail
import android.webkit.SslErrorHandler
import android.webkit.ValueCallback
import android.webkit.WebChromeClient
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebSettings
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Button
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.ProgressBar
import android.widget.TextView
import android.widget.Toast
import androidx.activity.OnBackPressedCallback
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.appcompat.app.AppCompatDelegate
import androidx.core.net.toUri
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.swiperefreshlayout.widget.SwipeRefreshLayout
import androidx.webkit.ScriptHandler
import androidx.webkit.WebViewAssetLoader
import androidx.webkit.WebViewCompat
import androidx.webkit.WebViewFeature
import org.json.JSONObject
import java.io.ByteArrayInputStream
import java.io.File
import java.text.DateFormat
import java.time.Instant
import java.util.Date
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors
import java.util.concurrent.RejectedExecutionException
import java.util.concurrent.atomic.AtomicBoolean

/**
 * MainActivity is the shell: one WebView that shows the connect page from
 * the app's own copy of the web UI, then the page of the server the user
 * chose, with the bridge (docs/app.md) in both; at its start the server
 * marked "Open at start" in place of the list, where it answers (D43-A). A
 * server whose login by fingerprint is asked at each return has its page
 * covered while the app is hidden, until the prompt is passed, and kept out
 * of Recents' pictures. An AppCompat activity, so that the app's appearance
 * (App settings, D53-A) is AppCompat's night mode, which the theme's
 * android:isLightTheme hands on to the WebView's prefers-color-scheme. The
 * list pulled down checks every server again (the event `refresh`), and its
 * ☰'s Exit ends the task (AP MobileApp, Block 19), and a server's page that
 * fails to load gives way to the list, which says the server does not
 * answer (D108-A). The page of a server with a public address and an
 * address known at home, the box's or its reverse proxy's, is at the public
 * address at home and away, the app's proxy taking it there (AP
 * ServerTrust, Block 13; Routes), and moving it with the network, the page
 * staying.
 */
class MainActivity : AppCompatActivity() {
    private val main = Handler(Looper.getMainLooper())
    private val io: ExecutorService = Executors.newCachedThreadPool()

    // The activity's calls into the system that its pause must not wait
    // for (D121-A): the network callback's and discovery's, one after the
    // other in the order they were asked for, a stop after its start.
    private val calls = Discovery.worker("massimo-calls")
    private lateinit var web: WebView
    private lateinit var swipe: SwipeRefreshLayout
    private lateinit var bridge: Bridge
    private lateinit var prober: Prober
    private lateinit var discovery: Discovery
    private lateinit var back: OnBackPressedCallback
    private lateinit var biometric: Biometric
    private lateinit var cover: View
    private lateinit var busy: View // the sign of work while the server to open at start is looked for
    private var covered = false
    private val returnAsk = ReturnAsk()
    private var shown: String? = null // the origin of the page the WebView shows
    private var listLoading = false // the list's own load started, not yet finished (onPageFinished)
    private var listOpen = false // what the list's page last said is open (Bridge.Host.backOpen), closed at each page start
    internal val serverBack = ServerBack() // the Back on a server's page (AP AppPages v1.4, Block 15)
    private var backToast: Toast? = null
    private var serverScript: ScriptHandler? = null
    private var scriptFor: String? = null
    private var warned = false
    private var tellingKey = false
    @Volatile private var networkSince = 0L
    private var checkingWay = false // a way is being chosen for the page shown (recheck)
    private var wayAgain = false // the network changed meanwhile: chosen once more
    private var wayChecked = 0L // when the last one was chosen
    private var refusal: Refusal? = null // a certificate refused on a way at home, its way being chosen anew
    private var files: ValueCallback<Array<Uri>>? = null

    private val pickFile = registerForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        files?.onReceiveValue(uri?.let { arrayOf(it) })
        files = null
    }

    // A path handler is handed the path after the prefix it is registered
    // at: /ui/connect.html reaches it as connect.html, the asset
    // ui/connect.html.
    private val assets by lazy {
        val files = WebViewAssetLoader.AssetsPathHandler(this)
        WebViewAssetLoader.Builder()
            .addPathHandler("/ui/") { path -> files.handle("ui/$path") }
            .build()
    }

    // The app's appearance before AppCompat sets the activity's
    // configuration up from it, so that the theme, the first frame and the
    // WebView have it; a mode that is the one set already changes nothing.
    override fun attachBaseContext(newBase: Context) {
        AppCompatDelegate.setDefaultNightMode(AppSettings.nightMode(AppSettings(File(newBase.filesDir, SETTINGS)).get().appearance))
        super.attachBaseContext(newBase)
    }

    // The features the bridge needs are checked first; nothing of
    // WebViewCompat runs without them.
    @SuppressLint("RequiresFeature")
    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        val supported = try {
            WebViewFeature.isFeatureSupported(WebViewFeature.WEB_MESSAGE_LISTENER) &&
                WebViewFeature.isFeatureSupported(WebViewFeature.DOCUMENT_START_SCRIPT)
        } catch (e: RuntimeException) {
            false // no WebView installed, or one being updated
        }
        if (!supported) {
            outdated()
            return
        }
        val texts = Texts { id, args -> getString(id, *args) }
        val agent = agent()
        discovery = Discovery(this, main, calls)
        biometric = Biometric(this, getString(android.R.string.cancel))
        // The servers, the sessions held and what was checked of them are
        // the process's (MassimoApp), so that an activity made anew keeps them.
        val process = application as MassimoApp
        val servers = process.servers
        val settings = AppSettings(File(filesDir, SETTINGS))
        val log = Logger { Log.w(LOG_TAG, it) }
        val keeper = process.keeper
        val logins = LoginStore(File(filesDir, "logins.json"))
        // set by the list's Exit (D91-A): nothing more of this activity's goes to a server;
        // made before the requests' two choke points, which test it (D134-A)
        val exited = AtomicBoolean(false)
        // the phone's signing keys of the bound logins, and their signature on every request (AP MobileApp v1.7, Block 22)
        val bindKeys = process.bindKeys
        val proofs = LoginProofs(servers, logins, process.keyProof, bindKeys)
        // what a probe or a request finds of a server is kept in its record; a new key ends the session held, which
        // never goes to the new one, and is told (AP ServerTrust, D21-D)
        lateinit var sessions: Sessions
        val learnt = object : Learnt by servers {
            override fun pinned(id: String, ca: String) {
                servers.pinned(id, ca)
                process.gone.pinned(id, ca)
            }

            override fun newKey(id: String, ca: String) {
                process.gone.pinned(id, ca)
                if (servers.get(id) == null) return
                sessions.forget(id)
                servers.newKey(id, ca)
                main.post { tellNewKeys() }
            }
        }
        val api = ServerApi(
            agent,
            stopped = exited::get,
            proofs = proofs,
            proven = process.proven,
            learnt = learnt,
            dialer = process.dialer,
            phoneServes = { runCatching { process.addon.serves() }.getOrDefault(false) },
        )
        prober = Prober(agent, texts, stopped = exited::get, proven = process.proven, learnt = learnt, dialer = process.dialer)
        // the question about a refused key at the next sign-in (D142-A): a dialog on the main thread, one at a time, its
        // answer carried out on io; none once the list's Exit is pressed (D134-A); one dismissed without a choice is
        // put again at the next sign-in (KeysLeft). On a destroyed activity nothing is touched, io being shut down
        // by then: the note stays for the next check of the activity made anew.
        val waiting = ArrayDeque<Pair<RefusedKey, (Choice) -> Unit>>()
        var showing = false
        lateinit var showNext: () -> Unit
        showNext = {
            val w = waiting.removeFirstOrNull()
            if (w == null) {
                showing = false
            } else if (exited.get()) {
                w.second(Choice.LATER) // no thread needed: it only frees the question
                showNext()
            } else if (isFinishing || isDestroyed) {
                waiting.clear()
                showing = false
            } else {
                showing = true
                askRevoke(w.first) { c ->
                    runCatching { io.execute { w.second(c) } }
                    showNext()
                }
            }
        }
        val ask = Ask { q, answer ->
            if (exited.get()) {
                answer(Choice.LATER)
            } else {
                main.post {
                    waiting.addLast(q to answer)
                    if (!showing) showNext()
                }
            }
        }
        val left = KeysLeft(servers, logins, api, log, process.checks.leaving, ask)
        val codes = Codes(servers, process.gone, api, prober::probe, log, exited::get, leaving = process.checks.leaving)
        sessions = Sessions(keeper, logins, api, prober::probe, left, log, process.checks, exited::get, post = codes::post)
        bridge = Bridge(
            host = object : Bridge.Host {
                override fun open(url: String) = process.route.leave { openUnlessEnded(url) }

                override fun base(o: Bridge.Opened): String = process.route.base(o.id) ?: o.url

                override fun take(publicUrl: String, way: Route?) = process.dialer.take(publicUrl, way?.via)

                override fun routes(s: Server): Boolean = this@MainActivity.routes(s)

                override fun network(): Net? = DeviceNet.current(applicationContext)

                override fun load(s: Server, publicUrl: String, route: Route, url: String) = loadBy(s, publicUrl, route, url)

                override fun unroute(id: String, publicUrl: String) {
                    process.route.forget(id)
                    process.dialer.forget(publicUrl)
                }

                override fun connectPage(fragment: String) = web.loadUrl(Origins.CONNECT_URL + fragment)

                override fun privacy() = this@MainActivity.privacy()

                override fun addonSetup(): Boolean = process.addonHost.setup(this@MainActivity)

                override fun openPage(url: String): Boolean = browse(url.toUri())

                // Another night mode makes AppCompat create the activity
                // anew, the WebView's state and the page's address kept.
                override fun appearance(appearance: String) = AppCompatDelegate.setDefaultNightMode(AppSettings.nightMode(appearance))

                // Exit (D91-A): the process's sessions dropped as its end
                // drops them, off the main thread, then the task ended.
                override fun exit() {
                    process.route.leave()
                    io.execute {
                        runCatching { process.exit() }
                        main.post { finishAndRemoveTask() }
                    }
                }

                // Back on the list (contract version 10): the callback follows what the page says is open. A stale
                // true from the old list, arriving after a list-to-list load's onPageStarted, holds only until the
                // new page's first word, which each load sends.
                override fun backOpen(open: Boolean) {
                    listOpen = open
                    followBack()
                }
            },
            servers = servers,
            keeper = keeper,
            sessions = sessions,
            left = left,
            codes = codes,
            gone = process.gone,
            logins = logins,
            keys = LoginKey(),
            bindKeys = bindKeys,
            proofs = proofs,
            api = api,
            prober = prober,
            discovery = discovery,
            biometric = biometric,
            settings = settings,
            texts = texts,
            log = log,
            keyLabel = getString(R.string.login_key_label, Build.MODEL),
            version = BuildConfig.VERSION_NAME,
            exited = exited,
            io = io,
            main = main,
            proven = process.proven,
            addon = process.addon,
            addonPage = BuildConfig.ADDON_PAGE,
        )
        // a way that reaches nothing any more: another is looked for, not more often than every RECHECK_MS
        process.route.failed = { main.post { if (SystemClock.elapsedRealtime() - wayChecked >= RECHECK_MS) recheck() } }
        web = WebView(this)
        web.id = R.id.web
        setUp(web, agent)
        listen() // once for this WebView, before any page loads or is restored
        swipe = pullDown(web)
        cover = coverView()
        busy = busyView()
        setContentView(insetted(swipe, busy, cover))

        back = object : OnBackPressedCallback(false) {
            // on the list, the page closes its top layer (the event back); on a server's page, the page is asked to
            // close its top layer, and else ServerBack decides (the WebView goes back, or a leaving Back asks twice)
            override fun handleOnBackPressed() {
                if (shown == Origins.APP) bridge.event(JSONObject().put("type", "back")) else backOnServer()
            }
        }
        onBackPressedDispatcher.addCallback(this, back)

        WebViewCompat.addDocumentStartJavaScript(web, script("connect"), setOf(Origins.APP))
        val id = savedInstanceState?.getString(KEY_ID)
        val origin = savedInstanceState?.getString(KEY_ORIGIN)
        val url = savedInstanceState?.getString(KEY_URL)
        // a page opened at its card stays there when the activity is made anew (a new appearance), its session still withheld
        val withheld = savedInstanceState?.getBoolean(KEY_WITHHELD) == true
        val saved = if (id != null && origin != null && url != null) Bridge.Opened(id, origin, url, withheld) else null
        // a page is brought back only where its server is still kept and, for one with a CA, this run has proven its
        // address (Addresses.restores), and the server on this phone only where the add-on said it runs (another app may
        // listen at its port): else the list, whose probe asks anew
        // a page loaded by a way was proven at the way's address, which the app's requests go to
        val brought = saved?.let { o ->
            (!Addresses.phoneServer(o.url) || process.addon.served) && Addresses.restores(bridge.server(o.id), o.url) { process.proven.pass(it.pin, Origins.of(process.route.base(o.id) ?: o.url) ?: o.origin) != null }
        } ?: true
        bridge.opened = saved.takeIf { brought }
        serverScriptFor(bridge.opened?.origin)
        // The WebView's state is restored first: a cover is kept only over the
        // page it covered. Where the state is gone (a renderer crash, then
        // recreate()), the list loads and nothing is covered.
        val restored = brought && savedInstanceState != null && web.restoreState(savedInstanceState) != null
        // A page covered when the activity was made anew stays covered where
        // its server still covers it (D129-A); onStart then arms the prompt.
        // Bridge.covers is told the opened server's origin: nothing is shown yet.
        if (restored && savedInstanceState?.getBoolean(KEY_COVERED) == true && bridge.covers(bridge.opened?.origin)) {
            covered = true
            cover.visibility = View.VISIBLE
            // The prompt showing at the rebuild stays up (androidx.biometric keeps
            // it in the activity's ViewModel, and BiometricFragment shows no second
            // one while one is up): asked for here, this activity's callback is the
            // one it answers to, and onStart arms no ask over it.
            if (savedInstanceState?.getBoolean(KEY_ASKING) == true) unlock()
        }
        // a link that opened the app is the list's to ask about, in place of a server opened at start
        val linked = savedInstanceState == null && offerLink(intent)
        if (!restored) {
            val first = if (savedInstanceState == null && !linked) servers.atStart() else null
            if (first == null) {
                val page = savedInstanceState?.getString(KEY_PAGE)?.takeIf { Origins.of(it) == Origins.APP }
                web.loadUrl(page ?: Origins.CONNECT_URL)
            } else {
                openAtStart(first)
                bridge.postGone() // the app's start, the list not shown
            }
        }
    }

    // A link while the app runs (singleTask): the list takes it, told by an
    // event where it is shown, loaded in place of a server's page otherwise.
    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        if (offerLink(intent) && shown != Origins.APP) web.loadUrl(Origins.CONNECT_URL)
    }

    // offerLink hands the link [intent] carries to the bridge, which the
    // connect page takes it from; false where it carries none, or where the
    // recent apps bring an old one again.
    private fun offerLink(intent: Intent?): Boolean {
        if (!::bridge.isInitialized) return false // no WebView the app can use (outdated)
        if (intent?.action != Intent.ACTION_VIEW || intent.flags and Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY != 0) return false
        val link = intent.dataString ?: return false
        bridge.offerLink(link)
        // an invitation's link holds its one-time code: the bridge has it until the page takes it, the activity no longer
        if (Link.holdsCode(link)) intent.data = null
        return true
    }

    // openAtStart opens the server marked "Open at start" at the address
    // it answers at, by its ways or the LAN one first (Routes.atStart), in
    // place of the list; the list where nothing answers, as a changed
    // certificate does not. Only an https:// address is asked: a server with a
    // plain address alone is not opened by itself and waits for a tap (AP
    // ServerTrust, Block 1). The window shows a sign of work from its first
    // frame while it asks. A session held there owed a trade for one of the
    // kept login's key is traded first, behind the login's prompt, as a tap
    // does (Bridge.retrade, AP MobileApp D166-A); its prompt cancelled, the
    // page opens at its card.
    private fun openAtStart(first: Server) {
        busy.visibility = View.VISIBLE
        io.execute {
            val probe = { u: String, via: String? -> prober.probe(listOf(u), first.pin, via).first() }
            // by its ways where it has them (Routes): the page at its public address, the app's requests at the way's
            val (way, url) = Routes.atStart(first, routes(first), probe) { ask ->
                (application as MassimoApp).servers.chooseWay(first, DeviceNet.current(applicationContext), ask)
            }
            val api = way?.api ?: url
            if (way != null && url != null) (application as MassimoApp).dialer.take(url, way.via)
            // as the probe left it: a CA pinned, an address a redirect led to
            val s = bridge.server(first.id) ?: first
            val owed = api != null && runCatching { bridge.owes(s, api) }.getOrDefault(false)
            main.post {
                if (isFinishing || isDestroyed) return@post
                val origin = url?.let(Origins::of)
                if (url == null || origin == null) {
                    web.loadUrl(Origins.CONNECT_URL)
                    return@post
                }
                val open = { withheld: Boolean ->
                    if (!isFinishing && !isDestroyed) {
                        bridge.opened = Bridge.Opened(s.id, origin, url, withheld)
                        if (way != null) loadBy(s, url, way, url) else (application as MassimoApp).route.leave { openUnlessEnded(url) }
                        bridge.postCodes(s.id, api ?: url)
                    }
                }
                if (owed) bridge.retrade(s, api ?: url, open) else open(false)
            }
        }
    }

    // The network callback is registered and unregistered on [calls], as
    // discovery's calls are: binder calls into the system, which a busy
    // phone answers late, and which the main thread does not wait for.
    override fun onStart() {
        super.onStart()
        // the page's timers run again: a bound login's requests can be signed only while the phone is unlocked
        if (::web.isInitialized) web.resumeTimers()
        if (!::bridge.isInitialized) return
        later {
            networkSince = SystemClock.elapsedRealtime()
            runCatching { applicationContext.getSystemService(ConnectivityManager::class.java)?.registerDefaultNetworkCallback(network) }
        }
        // The prompt waits for the resume and the window's focus (D125-A):
        // asked here, with the launcher's task still on top, the system
        // evicts it and goes on drawing it, and the touches reach nothing.
        returnAsk.returned(covered && !biometric.asking)
        tellNewKeys()
        // what the user answered in the add-on's screens while the app was away shows in the status
        (application as MassimoApp).addon.refresh()
        // the network may have changed while nothing listened
        if ((application as MassimoApp).route.changedNetwork()) recheck()
    }

    // Below API 29 the resume is the activity at the front; from API 29 it
    // is onTopResumedActivityChanged, the system's word that it is the
    // focused app.
    override fun onResume() {
        super.onResume()
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q) ask(returnAsk.resumed(true))
    }

    override fun onPause() {
        super.onPause()
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q) returnAsk.resumed(false)
    }

    override fun onTopResumedActivityChanged(isTopResumedActivity: Boolean) {
        super.onTopResumedActivityChanged(isTopResumedActivity)
        ask(returnAsk.resumed(isTopResumedActivity))
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        ask(returnAsk.focus(hasFocus))
    }

    private fun ask(now: Boolean) {
        if (now && ::bridge.isInitialized) unlock()
    }

    override fun onStop() {
        super.onStop()
        // out of sight, or the phone locked: no timer of the page sends a request the Keystore could not sign (Block 22)
        if (::web.isInitialized) web.pauseTimers()
        returnAsk.hidden()
        if (!::bridge.isInitialized) return
        later { runCatching { applicationContext.getSystemService(ConnectivityManager::class.java)?.unregisterNetworkCallback(network) } }
        discovery.stop()
        if (hides()) {
            covered = true
            cover.visibility = View.VISIBLE
        }
    }

    // hides says whether the app's going out of sight covers its page: one
    // asked at each return is covered but for the app's own prompt and file
    // chooser, which hide nothing, and for the activity made anew while it is
    // shown (the phone's dark theme switched from the quick settings, or
    // recreate() after a renderer crash), which hides nothing either. A cover
    // already shown stays (D129-A).
    private fun hides() = !isChangingConfigurations && !biometric.asking && files == null && bridge.covers(shown)

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        if (!::web.isInitialized) return
        // The WebView's state holds what a page's fields hold, a password shown with the eye too: the app's own page, whose
        // dialogs take the passwords of the server on the phone, is kept by its address alone, which says whether App
        // settings are open. A history that still holds an invitation's fragment, its page not having taken it, is not saved
        // either: the one-time code would be in the saved state. The list loads in such a page's place (the restore fails).
        if (shown == Origins.APP) {
            outState.putString(KEY_PAGE, web.url)
        } else {
            val history = web.copyBackForwardList()
            val pages = (0 until history.size).map { history.getItemAtIndex(it) }
            if (pages.none { Link.atInvitation(it.url) || Link.atInvitation(it.originalUrl) }) web.saveState(outState)
        }
        // Below Android 9 the state is saved before onStop covers the page, so
        // the cover onStop is about to make is saved too.
        outState.putBoolean(KEY_COVERED, covered || hides())
        outState.putBoolean(KEY_ASKING, biometric.asking)
        bridge.opened?.let {
            outState.putString(KEY_ID, it.id)
            outState.putString(KEY_ORIGIN, it.origin)
            outState.putString(KEY_URL, it.url)
            outState.putBoolean(KEY_WITHHELD, it.withheld)
        }
    }

    override fun onDestroy() {
        (application as MassimoApp).route.failed = {}
        main.removeCallbacks(fireNetwork)
        if (::biometric.isInitialized) biometric.close()
        if (::bridge.isInitialized) bridge.close()
        if (::web.isInitialized) web.destroy()
        // What was asked of [calls] before still runs, the stops among it,
        // and the thread ends after it.
        if (::discovery.isInitialized) discovery.stop()
        calls.shutdown()
        io.shutdownNow()
        super.onDestroy()
    }

    // later hands [task] to [calls]; after onDestroy nothing more is taken.
    private fun later(task: () -> Unit) {
        try {
            calls.execute { task() }
        } catch (e: RejectedExecutionException) {
            // the activity has ended
        }
    }

    // setUp gives the WebView what the pages need and nothing more: no
    // files, no windows of its own, no Safe Browsing or metrics (the
    // manifest), the debugger in a debug build only.
    @SuppressLint("SetJavaScriptEnabled") // the web UI is JavaScript
    private fun setUp(web: WebView, agent: String) {
        web.settings.apply {
            javaScriptEnabled = true
            domStorageEnabled = true
            allowFileAccess = false
            allowContentAccess = false
            javaScriptCanOpenWindowsAutomatically = false
            setSupportMultipleWindows(false)
            mixedContentMode = WebSettings.MIXED_CONTENT_NEVER_ALLOW
            setGeolocationEnabled(false)
            userAgentString = agent + " " + WebSettings.getDefaultUserAgent(this@MainActivity)
        }
        if (applicationInfo.flags and ApplicationInfo.FLAG_DEBUGGABLE != 0) WebView.setWebContentsDebuggingEnabled(true)
        web.setBackgroundColor(getColor(R.color.background))
        web.webViewClient = Client()
        web.webChromeClient = Chrome()
        web.setDownloadListener { _, _, _, _, _ ->
            Toast.makeText(this, R.string.download_unsupported, Toast.LENGTH_LONG).show()
        }
    }

    // followBack sets the back callback and the list's pull down, which both follow what the page shown has open. The
    // callback: while the list is shown, on exactly while its page says something is open, never from the WebView's
    // history (the page keeps no entry of its own, and the pages before the list are forgotten); on every server's
    // page, also where nothing is behind it (a server opened at the start), so that its ☰ closes on Back and a leaving
    // Back asks twice (AP AppPages v1.4, Block 15); off where no page is shown yet. The pull down: on for the list with
    // nothing open alone (PullDown). Turned off, it is first told that nothing refreshes: a pull released just before is
    // refreshing already and its listener runs only after a short animation, which setEnabled(false) stops, so that the
    // layout would stay refreshing and take no later pull (swiperefreshlayout 1.2.0).
    private fun followBack() {
        back.isEnabled = if (shown == Origins.APP) listOpen else shown != null
        val pull = PullDown.on(shown, listOpen)
        if (!pull) swipe.isRefreshing = false
        swipe.isEnabled = pull
    }

    // backOnServer is the system's Back on a server's page: the page is asked to close its top layer (ServerBack.ASK, a
    // boolean), one ask at a time, and where it closes nothing, answers otherwise or does not answer within BACK_ASK_MS,
    // ServerBack takes the step: back in the server's history, or a leaving Back's toast and, within BACK_AGAIN_MS, its
    // second, which leaves for the list.
    private fun backOnServer() {
        when (val p = serverBack.press(SystemClock.elapsedRealtime())) {
            ServerBack.Press.Dropped -> {}
            ServerBack.Press.Skip -> backStep(serverBack.skipped(leavesServer(), SystemClock.elapsedRealtime()))
            is ServerBack.Press.Ask -> {
                web.evaluateJavascript(ServerBack.ASK) { r -> backStep(serverBack.answered(p.seq, r == "true", leavesServer(), SystemClock.elapsedRealtime())) }
                main.postDelayed({ backStep(serverBack.answered(p.seq, false, leavesServer(), SystemClock.elapsedRealtime())) }, ServerBack.BACK_ASK_MS)
            }
        }
    }

    // leavesServer says whether a Back from the page shown leaves the server: no page of the history before it, or one
    // that is not of the opened server's origin.
    private fun leavesServer(): Boolean {
        val history = web.copyBackForwardList()
        val i = history.currentIndex
        return ServerBack.leaves(if (i > 0) history.getItemAtIndex(i - 1).url else null, bridge.opened?.origin)
    }

    private fun backStep(o: ServerBack.Outcome) {
        if (isFinishing || isDestroyed) return
        when (o) {
            ServerBack.Outcome.Dropped, ServerBack.Outcome.Closed -> {}
            // one entry back, the one leavesServer read
            ServerBack.Outcome.Back -> web.goBackOrForward(-1)
            ServerBack.Outcome.Toast -> {
                backToast?.cancel()
                backToast = Toast.makeText(this, R.string.back_again, Toast.LENGTH_SHORT).also { it.show() }
            }
            // back into the list where it is behind the page, else the list loaded in its place (as certificateRefused does)
            ServerBack.Outcome.Leave -> {
                backToast?.cancel()
                if (web.copyBackForwardList().currentIndex > 0) web.goBackOrForward(-1) else web.loadUrl(Origins.CONNECT_URL)
            }
        }
    }

    // pullDown is [web] in a SwipeRefreshLayout: pulled down while the
    // connect page is shown at its top with nothing open on it (on and off
    // in followBack, PullDown; SwipeRefreshLayout takes the pull only where the page cannot
    // scroll up), it sends the page the event `refresh` (contract version 7),
    // which checks every server again as ↻ does, and the spinner stops as
    // it is sent: the page's ↻ turns meanwhile.
    private fun pullDown(web: WebView): SwipeRefreshLayout = SwipeRefreshLayout(this).apply {
        addView(web, ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT)
        isEnabled = false
        setOnRefreshListener {
            isRefreshing = false
            bridge.event(JSONObject().put("type", "refresh"))
        }
    }

    // listen adds the bridge's channel to this WebView, once for each
    // WebView, when the activity makes it, for every origin. A listener
    // added or removed while a page it matches is live leaves a reply proxy
    // with no native side, and the page's next post crashes the app
    // (WebView up to at least 160, where Chromium 161 guards it; from 147
    // on the crash comes at the page's own post, before the app answers;
    // AP MobileApp, D128-A). So the rule is "*" and the listener is never
    // touched again: the bridge itself refuses every caller but the list
    // and the opened server's main frame (Origins.caller). A new WebView,
    // as after onRenderProcessGone, comes with a new activity and gets its
    // own listener here.
    @SuppressLint("RequiresFeature")
    private fun listen() {
        WebViewCompat.addWebMessageListener(web, CHANNEL, setOf("*")) { _, message, source, isMainFrame, proxy ->
            val data = message.data ?: return@addWebMessageListener
            bridge.onMessage(data, source.toString(), isMainFrame) { proxy.postMessage(it) }
        }
    }

    // serverScriptFor swaps the server's script for the one of the server
    // opened, for its origin alone; onCreate made sure the WebView has the
    // feature.
    @SuppressLint("RequiresFeature")
    private fun serverScriptFor(serverOrigin: String?) {
        if (scriptFor == serverOrigin) return
        serverScript?.remove()
        serverScript = serverOrigin?.let { WebViewCompat.addDocumentStartJavaScript(web, script("server"), setOf(it)) }
        scriptFor = serverOrigin
    }

    // routes says whether [s] is opened by one of its ways (Routes): a public address, an address at home known, and a
    // WebView that can be told to use a proxy.
    private fun routes(s: Server): Boolean = Routes.has(s) && (application as MassimoApp).route.supported

    // loadBy loads [url], the page of [s] at its public address, by [route], once the WebView is told of it.
    private fun loadBy(s: Server, publicUrl: String, route: Route, url: String) {
        fresh(route)
        (application as MassimoApp).route.enter(s.id, publicUrl, route, routes(s)) {
            if (!isFinishing && !isDestroyed && bridge.opened?.id == s.id) openServer(url)
        }
    }

    // recheck chooses the way to the server whose page is shown anew, after the network changed or the way taken failed,
    // and moves the page to it where another holds now: silently, the page kept (D44-A). Where none holds, the way stays
    // and the page says that the server cannot be reached.
    // It reports whether a check is under way or asked for.
    private fun recheck(): Boolean {
        if (!::bridge.isInitialized || isDestroyed) return false
        val o = bridge.opened ?: return false
        val s = bridge.server(o.id) ?: return false
        val publicUrl = Routes.publicUrl(s) ?: return false
        if (shown != o.origin || Origins.of(publicUrl) != o.origin || !routes(s)) return false
        if (checkingWay) {
            wayAgain = true
            return true
        }
        checkingWay = true
        try {
            io.execute {
                val way = runCatching {
                    (application as MassimoApp).servers.chooseWay(s, DeviceNet.current(applicationContext)) { u, via -> prober.probe(listOf(u), s.pin, via).single() }
                }.getOrNull()
                main.post {
                    checkingWay = false
                    wayChecked = SystemClock.elapsedRealtime()
                    if (isFinishing || isDestroyed) return@post
                    if (wayAgain) {
                        wayAgain = false
                        if (!recheck()) tellRefusal()
                        return@post
                    }
                    val here = bridge.opened?.id == o.id && shown == o.origin
                    val refused = refusal?.takeIf { here && it.id == o.id }
                    // told where no other way holds
                    if (refused != null && tellRefusal(refused.way, refused.late, way)) return@post tellRefusal()
                    refusal = null
                    if (way != null && here) {
                        (application as MassimoApp).route.move(s.id, publicUrl, way) {
                            moved(way, it)
                            // the page itself, not loaded for the certificate, is loaded by the way that holds now
                            if (refused?.page == true && it != RouteSwitch.Move.RELOAD && !isDestroyed) web.reload()
                        }
                    }
                }
            }
        } catch (e: RejectedExecutionException) {
            checkingWay = false // the activity has ended
            return false
        }
        return true
    }

    // Refusal is the certificate refused to the page of the server [id] on the way [way], at home: what the user is told
    // of it where no other way holds; [page] where the page itself was not loaded for it.
    // [late] where the word came from a way left a moment ago.
    private data class Refusal(val id: String, val way: Route?, val page: Boolean, val late: Boolean, val title: String?, val message: String)

    private fun tellRefusal() {
        val r = refusal ?: return
        refusal = null
        if (bridge.opened?.id == r.id) certificateRefused(r.title, r.message)
    }

    // fresh makes the WebView ready for the way [route]: nothing cached of another way serves one at home, which
    // WebView 145 fails on the box's, and on a way whose certificate is the public one, the public address's or the
    // reverse proxy's at home, nothing the WebView took of the box's certificate is kept.
    private fun fresh(route: Route) {
        if (route.home) web.clearCache(true)
        if (!route.box) web.clearSslPreferences()
    }

    // moved makes the WebView take the way [route] the page was moved to.
    private fun moved(route: Route, move: RouteSwitch.Move) {
        if (isFinishing || isDestroyed || move == RouteSwitch.Move.NONE) return
        fresh(route)
        if (move == RouteSwitch.Move.RELOAD) web.reload()
    }

    // openUnlessEnded is openServer after a way left, which the activity may not outlive.
    private fun openUnlessEnded(url: String) {
        if (!isFinishing && !isDestroyed) openServer(url)
    }

    private fun openServer(url: String) {
        serverScriptFor(Origins.of(url))
        // what the WebView was told to take of a certificate before is asked again: the server's pin may have changed
        web.clearSslPreferences()
        web.loadUrl(url)
    }

    // tellNewKeys tells of each server that took a new key, once: a notice,
    // not a question (AP ServerTrust, "A stolen key"). One whose notice was
    // not seen is told at the next start of the activity.
    private fun tellNewKeys() {
        if (tellingKey || isFinishing || isDestroyed) return
        val servers = (application as MassimoApp).servers
        val s = servers.list().firstOrNull { it.newKey } ?: return
        tellingKey = true
        AlertDialog.Builder(this)
            .setTitle(R.string.new_key_title)
            .setMessage(getString(R.string.new_key_text, s.name))
            .setPositiveButton(android.R.string.ok, null)
            .setOnDismissListener {
                tellingKey = false
                servers.toldNewKey(s.id)
                tellNewKeys()
            }
            .show()
    }

    // privacy keeps the page out of Recents' pictures while it is guarded
    // (Bridge.guarded): from Android 13 by setRecentsScreenshotEnabled,
    // which leaves screenshots allowed, before it by FLAG_SECURE, which
    // forbids them too.
    private fun privacy() {
        val guard = bridge.guarded(shown)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            setRecentsScreenshotEnabled(!guard)
        } else if (guard) {
            window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        } else {
            window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
        }
    }

    // unlock asks for the fingerprint to take the cover away; dismissed,
    // the cover stays, with its button to ask again.
    private fun unlock() {
        val name = bridge.opened?.let { bridge.server(it.id)?.name } ?: getString(R.string.app_name)
        biometric.unlock(getString(R.string.unlock_title, name)) { ok ->
            if (!ok) return@unlock
            covered = false
            cover.visibility = View.GONE
        }
    }

    // busyView is a spinner in the middle of the window, hidden until something is looked for.
    private fun busyView(): View = FrameLayout(this).apply {
        visibility = View.GONE
        addView(ProgressBar(this@MainActivity), FrameLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT, Gravity.CENTER))
    }

    // coverView is what covers a page asked at each return while the app
    // is hidden: the app's background, a line, and Unlock.
    private fun coverView(): View {
        val pad = (24 * resources.displayMetrics.density).toInt()
        return LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER
            setPadding(pad, pad, pad, pad)
            setBackgroundColor(getColor(R.color.background))
            isClickable = true // nothing reaches the page beneath
            visibility = View.GONE
            addView(TextView(this@MainActivity).apply {
                setText(R.string.cover_text)
                textSize = 18f
                gravity = Gravity.CENTER
                setPadding(0, 0, 0, pad)
            })
            addView(Button(this@MainActivity).apply {
                setText(R.string.cover_unlock)
                setOnClickListener { unlock() }
            })
        }
    }

    // the connect page gets the server on the phone where the add-on is installed or can be (AddonRule.present)
    private fun script(kind: String): String =
        BridgeScript.build(resources.openRawResource(R.raw.bridge).bufferedReader().use { it.readText() }, kind, kind == "connect" && (application as MassimoApp).corePresent)

    private inner class Client : WebViewClient() {
        override fun shouldInterceptRequest(view: WebView, request: WebResourceRequest): WebResourceResponse? {
            if (request.url.host != Origins.APP_HOST) return null
            // GET alone: a form a page posts to the list would keep its fragment (Origins.appServes).
            if (!Origins.appServes(request.method)) {
                return WebResourceResponse("text/plain", "utf-8", 405, "Method Not Allowed", mapOf("Allow" to "GET"), ByteArrayInputStream(ByteArray(0)))
            }
            // Nothing of the app's own origin goes to the network.
            // A file the app does not have is answered as not found, where
            // the handler's empty answer is one the WebView calls invalid.
            return assets.shouldInterceptRequest(request.url)?.takeIf { it.data != null }
                ?: WebResourceResponse("text/plain", "utf-8", 404, "Not Found", null, ByteArrayInputStream(ByteArray(0)))
        }

        // A page's own way to the list carries no fragment: what the list
        // opens at its start is the bridge's handover alone (Origins.byPage).
        override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
            if (!request.isForMainFrame) return false
            val origin = Origins.of(request.url.toString())
            if (origin == Origins.APP) {
                val plain = Origins.byPage(request.url.toString()) ?: return false
                view.loadUrl(plain)
                return true
            }
            if (origin != null && origin == bridge.opened?.origin) return false
            // a link the app itself takes goes on by the user's tap alone
            if (Origins.handsOn(request.url.scheme, request.url.host, request.hasGesture(), request.isRedirect)) external(request.url)
            return true
        }

        override fun doUpdateVisitedHistory(view: WebView, url: String?, isReload: Boolean) {
            serverBack.history()
            followBack()
        }

        // what was looked for at the start is on the screen
        override fun onPageCommitVisible(view: WebView, url: String?) {
            busy.visibility = View.GONE
        }

        // The page shown decides whether Recents may keep its picture. The
        // list in a server's page's place withholds the session of a server
        // asked at each return, so that its page reached again without a
        // tap shows its card (Bridge.leaving, D72-B).
        override fun onPageStarted(view: WebView, url: String?, favicon: android.graphics.Bitmap?) {
            shown = url?.let(Origins::of)
            serverBack.page()
            bridge.pageStarted() // a sign-in the page before began is dropped
            backToast?.cancel()
            listLoading = shown == Origins.APP
            listOpen = false // the page says what it has open again once it has loaded
            followBack()
            if (shown == Origins.APP) {
                refusal = null
                bridge.leaving()
                (application as MassimoApp).route.leave()
            }
            privacy()
        }

        // The list is the app's first page: once it has loaded, the pages
        // before it are forgotten, so that Back from it leaves the app, never
        // back into a server's page past its prompt. Its own load alone, an
        // onPageStarted's: the WebView may tell the end of a page's own
        // history entry too (replaceState, the list's App settings), which
        // starts no load. The list's back callback is the page's state's,
        // never canGoBack()'s (followBack).
        override fun onPageFinished(view: WebView, url: String?) {
            busy.visibility = View.GONE
            if (url?.let(Origins::of) != Origins.APP || !listLoading) return
            listLoading = false
            view.clearHistory()
            followBack()
            // the list shown: a removed server's revoke codes where the probe finds it (D112-A)
            bridge.postGone()
        }

        // A main frame of the opened server's origin that fails to load (the
        // server gone since the list's probe, a page's own link to it) shows
        // the list, not the WebView's own error page: the opening dropped,
        // the list given the server's id (#unreachable=<id>), which it probes
        // and says it does not answer (D108-A). A certificate refused says so
        // in its own dialog first (onReceivedSslError), which loads the list;
        // a load given up for the list's own (ERR_ABORTED) is no failure. The
        // origin alone says whose load failed (Bridge.failed), whatever the
        // WebView has told of the page's start by then.
        override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
            if (!request.isForMainFrame || warned) return
            if (error.description?.toString()?.contains("ERR_ABORTED") == true) return
            val id = bridge.failed(Origins.of(request.url.toString())) ?: return
            main.post { if (!isFinishing && !isDestroyed) web.loadUrl(Origins.CONNECT_URL + Origins.unreachableOf(id)) }
        }

        // The app's proxy asks its password of the WebView, for the loopback and its realm alone (RouteSwitch.answers);
        // any other request for one is refused.
        override fun onReceivedHttpAuthRequest(view: WebView, handler: HttpAuthHandler, host: String, realm: String) {
            val answer = (application as MassimoApp).route.answers(host, realm)
            if (answer == null) handler.cancel() else handler.proceed(answer.first, answer.second)
        }

        // A certificate the system does not trust is the server's of the one
        // opened where its pinned CA signed it, or a signed answer proved it
        // for this address, and for a server without a CA where it is the one
        // the user pinned (ServerTrust); any other is refused, and a changed
        // one of the server's says so, or one of its CA outside its dates.
        @SuppressLint("WebViewClientOnReceivedSslError") // proceeds for the server's own certificate alone
        override fun onReceivedSslError(view: WebView, handler: SslErrorHandler, error: SslError) {
            val now = bridge.opened
            val app = application as MassimoApp
            val way = now?.let { app.route.route(it.id) }
            val server = now?.let { bridge.server(it.id) }
            val ours = now != null && Origins.of(error.url) == now.origin
            val der = der(error.certificate)
            // on a way at home, a signed answer's certificate is the one proven at the box's address
            val at = now?.let { app.route.base(it.id) }?.let(Origins::of) ?: now?.origin
            // at the reverse proxy's address at home only the public certificate counts: nothing the app pinned opens it
            val pinned = way?.via == null
            if (pinned && ours && server != null && der != null && CaTrust.opens(server.pin, der, now!!.origin, app.proven.pass(server.pin, at!!), Date())) {
                handler.proceed()
                return
            }
            handler.cancel()
            if (!ours) return
            val outdated = if (server != null && der != null) CaTrust.outdated(server.pin.ca, der, Date()) else null
            val title = if (outdated == null) getString(R.string.cert_changed_title) else null
            val message = if (outdated == null) {
                getString(R.string.cert_changed_text, server?.name ?: error.url.substringBefore('#'))
            } else {
                val (from, until, clock) = Prober.dates(outdated, Date())
                getString(R.string.err_cert_dates, from, until, clock)
            }
            // At home, or just come from there, the address may be another host's now, as where the network changed: the
            // way is chosen anew first, and the certificate told where none holds.
            if (app.route.atHome(now!!.id)) {
                val page = error.url.substringBefore('#') == view.url?.substringBefore('#')
                val first = refusal == null
                val late = way?.home != true
                refusal = refusal?.let { it.copy(page = it.page || page, late = it.late && late) } ?: Refusal(now.id, way, page, late, title, message)
                if (first && !recheck()) tellRefusal()
                return
            }
            if (way != null) app.route.failed()
            certificateRefused(title, message)
        }

        override fun onRenderProcessGone(view: WebView, detail: RenderProcessGoneDetail): Boolean {
            (view.parent as? ViewGroup)?.removeView(view)
            view.destroy()
            recreate()
            return true
        }
    }

    private inner class Chrome : WebChromeClient() {
        // The server's page restores a backup from a file the user picks.
        override fun onShowFileChooser(view: WebView, callback: ValueCallback<Array<Uri>>, params: FileChooserParams): Boolean {
            files?.onReceiveValue(null)
            files = callback
            val types = params.acceptTypes.filter { it.contains('/') }.ifEmpty { listOf("*/*") }
            return try {
                pickFile.launch(types.toTypedArray())
                true
            } catch (e: ActivityNotFoundException) {
                files = null
                false
            }
        }
    }

    // askRevoke asks whether to revoke the key [q] of this phone that still works (D142-A), with the facts of its new secret
    // where the server gives them; the buttons are Revoke and Keep, a dismissal is no choice.
    private fun askRevoke(q: RefusedKey, answer: (Choice) -> Unit) {
        var chosen = false
        val choose = { c: Choice ->
            if (!chosen) {
                chosen = true
                answer(c)
            }
        }
        val date = q.secretAt.takeIf { it.isNotEmpty() }?.let {
            runCatching { DateFormat.getDateTimeInstance(DateFormat.MEDIUM, DateFormat.SHORT).format(Date.from(Instant.parse(it))) }.getOrNull()
        }
        val question = when {
            date != null && q.secretBy.isNotEmpty() && q.secretFrom.isNotEmpty() ->
                getString(R.string.ask_revoke_full, q.id, q.server, q.secretBy, date, q.secretFrom)
            date != null -> getString(R.string.ask_revoke_date, q.id, q.server, date)
            else -> getString(R.string.ask_revoke_none, q.id, q.server)
        }
        try {
            AlertDialog.Builder(this)
                .setMessage(question + "\n\n" + getString(R.string.ask_revoke_later))
                .setPositiveButton(R.string.ask_revoke_yes) { _, _ -> choose(Choice.REVOKE) }
                .setNegativeButton(R.string.ask_revoke_no) { _, _ -> choose(Choice.KEEP) }
                .setOnDismissListener { choose(Choice.LATER) }
                .show()
        } catch (e: RuntimeException) {
            choose(Choice.LATER) // no window to show it in
        }
    }

    // certificateRefused says why the page was not loaded, once, and goes back
    // to the list.
    private fun certificateRefused(title: String?, message: String) {
        if (warned) return
        warned = true
        AlertDialog.Builder(this)
            .setTitle(title)
            .setMessage(message)
            .setPositiveButton(android.R.string.ok, null)
            .setOnDismissListener {
                warned = false
                web.loadUrl(Origins.CONNECT_URL)
            }
            .show()
    }

    private fun external(uri: Uri) {
        if (!Origins.externalScheme(uri.scheme)) return
        // no app takes the link; the link is never logged. Only the authenticator's link has the app's own toast say what to do.
        if (!browse(uri) && uri.scheme.equals("otpauth", ignoreCase = true)) Toast.makeText(this, R.string.link_unhandled, Toast.LENGTH_LONG).show()
    }

    // browse hands [uri] to the phone's app for it; false where no app takes it (ActivityNotFoundException) or none may be
    // started (SecurityException).
    private fun browse(uri: Uri): Boolean = try {
        startActivity(Intent(Intent.ACTION_VIEW, uri).addCategory(Intent.CATEGORY_BROWSABLE))
        true
    } catch (e: RuntimeException) {
        false
    }

    private val network = object : ConnectivityManager.NetworkCallback() {
        override fun onAvailable(n: Network) = changed()

        override fun onLost(n: Network) = changed()
    }

    private val fireNetwork = Runnable {
        bridge.event(JSONObject().put("type", "network"))
        recheck()
    }

    // changed tells the connect page that the network changed, once it
    // settled, and not for the callback's first word at registration.
    private fun changed() {
        main.post {
            if (SystemClock.elapsedRealtime() - networkSince < SETTLE_MS) return@post
            main.removeCallbacks(fireNetwork)
            main.postDelayed(fireNetwork, SETTLE_MS / 2)
        }
    }

    private fun outdated() {
        val text = TextView(this).apply {
            setText(R.string.webview_outdated)
            textSize = 18f
            val pad = (24 * resources.displayMetrics.density).toInt()
            setPadding(pad, pad, pad, pad)
        }
        setContentView(insetted(text))
    }

    // insetted keeps views clear of the system bars, the cut-out and the
    // keyboard, as edge-to-edge requires from Android 15, the later ones
    // over the earlier.
    private fun insetted(vararg views: View): View {
        val root = FrameLayout(this)
        root.setBackgroundColor(getColor(R.color.background))
        for (view in views) root.addView(view, FrameLayout.LayoutParams.MATCH_PARENT, FrameLayout.LayoutParams.MATCH_PARENT)
        ViewCompat.setOnApplyWindowInsetsListener(root) { v, insets ->
            val i = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout() or WindowInsetsCompat.Type.ime(),
            )
            v.setPadding(i.left, i.top, i.right, i.bottom)
            WindowInsetsCompat.CONSUMED
        }
        return root
    }

    private companion object {
        const val LOG_TAG = "Massimo"
        const val SETTINGS = "settings.json"
        const val CHANNEL = "massimoChannel"
        const val KEY_ID = "massimo.opened.id"
        const val KEY_ORIGIN = "massimo.opened.origin"
        const val KEY_URL = "massimo.opened.url"
        const val KEY_WITHHELD = "massimo.opened.withheld"
        const val KEY_COVERED = "massimo.opened.covered"
        const val KEY_ASKING = "massimo.opened.asking"
        // the address of the app's own page, where it is shown: its fragment is the one thing kept of it
        const val KEY_PAGE = "massimo.page"
        const val SETTLE_MS = 2000L
        const val RECHECK_MS = 10_000L

        // agent names the app and the phone first. It is the label of a
        // session of the app: the login by fingerprint sends it, and the
        // page's password and code sign-ins send the part of the
        // User-Agent before the WebView's own (login.js appLabel), as the
        // server would cut a longer User-Agent at 64 bytes (AP MobileApp, D190-B).
        fun agent(): String {
            val s = "Massimo/${BuildConfig.VERSION_NAME} (Android ${Build.VERSION.RELEASE}; ${Build.MODEL})"
            return s.map { if (it in ' '..'~') it else '?' }.joinToString("")
        }

        @Suppress("DEPRECATION")
        fun der(cert: SslCertificate?): ByteArray? {
            if (cert == null) return null
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) return cert.x509Certificate?.encoded
            // Before Android 10 the certificate is only in the saved state.
            return SslCertificate.saveState(cert)?.getByteArray("x509-certificate")
        }
    }
}
